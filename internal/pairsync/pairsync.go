// Package pairsync koppelt einen neuen Rechner mit dem Sync per Code.
//
// Ein Rechner, auf dem der Sync läuft, zeigt einen Code wie
// „42-taube-kompass-ofen“. Am neuen Rechner tippt man ihn ein; beide leiten
// daraus mit CPace (einem PAKE) und zusätzlich ML-KEM-768 (quantensicher,
// sharewire/pq.go) einen gemeinsamen Schlüssel ab. Wer mitliest,
// lernt nichts; wer rät, hat genau einen Versuch, danach schließt der
// anbietende Rechner. Erst nach gegenseitiger Bestätigung schickt er die
// Sync-Einstellungen (Ort, Zugang, Sync-Schlüssel) verschlüsselt hinüber.
//
// Gefunden wird der anbietende Rechner im lokalen Netz per UDP-Rundruf mit
// der Zahl aus dem Code (Port QueryPort); verbunden wird per TCP.
package pairsync

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"filippo.io/cpace"
	"golang.org/x/crypto/hkdf"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/relay"
	"github.com/db9979/sshtermy/internal/safe"
	"github.com/db9979/sshtermy/internal/sharewire"
)

// QueryPort: UDP-Port für „Wer koppelt mit Zahl N?“.
const QueryPort = 47832

// TTL: so lange gilt ein Code.
const TTL = 10 * time.Minute

const (
	query   = "sshtermy-koppeln?"
	maxMsg  = 64 << 10
	ctxName = "sshtermy-koppeln-v2"
	// magic: erste Bytes der ersten Nachricht ab Version 2 (CPace + ML-KEM).
	// Version 1 (nur CPace) wird nicht mehr angenommen: ein Angreifer könnte
	// sonst auf die nicht quantensichere Fassung herunterhandeln.
	magic = "K2"
)

// ErrOldPeer: der andere Rechner spricht nur Version 1.
var ErrOldPeer = i18n.NewError("Der andere Rechner hat eine ältere sshTermy-Version: bitte dort zuerst aktualisieren (F12)")

// ErrWrongCode: Code falsch oder schon verbraucht.
var ErrWrongCode = i18n.NewError("Code passt nicht (vertippt, abgelaufen oder schon benutzt?)")

// Code: Zahl + drei Wörter.
type Code struct {
	N     int
	Words [3]string
}

func (c Code) String() string { return strconv.Itoa(c.N) + "-" + strings.Join(c.Words[:], "-") }

// NewCode: frischer Code (Zahl 10–99, drei zufällige Wörter).
func NewCode() Code { return Code{N: 10 + sharewire.RandN(90), Words: sharewire.NewWords()} }

// ParseCode liest „42-taube-kompass-ofen“ oder „42 taube kompass ofen“.
func ParseCode(s string) (Code, error) {
	f := strings.FieldsFunc(strings.ToLower(strings.TrimSpace(s)), func(r rune) bool {
		return r == '-' || r == ' ' || r == '·' || r == '_' || r == ','
	})
	if len(f) != 4 {
		return Code{}, i18n.NewError("Code: Zahl und drei Wörter, z. B. 42-taube-kompass-ofen")
	}
	n, err := strconv.Atoi(f[0])
	if err != nil || n < 1 || n > 9999 {
		return Code{}, i18n.NewError("Code: beginnt mit einer Zahl")
	}
	c := Code{N: n}
	for i := range c.Words {
		if !isWord(f[i+1]) {
			return Code{}, fmt.Errorf(i18n.T("Code: „%s“ ist kein Codewort"), f[i+1])
		}
		c.Words[i] = f[i+1]
	}
	return c, nil
}

// isWord: gehört w zur Wortliste (dieselbe wie beim Teilen)?
func isWord(w string) bool {
	_, err := sharewire.ParseInvite("1-" + w + "-" + w + "-" + w)
	return err == nil
}

// Offer: was der anbietende Rechner schickt.
type Offer struct {
	From string            `json:"from"` // Rechnername
	OS   string            `json:"os"`
	Cfg  domain.SyncConfig `json:"cfg"`
}

// Hello: was der neue Rechner nach der Bestätigung schickt.
type Hello struct {
	Device string `json:"device"`
	OS     string `json:"os"`
}

// Portable: der Teil der Sync-Einstellungen, der auf einen anderen Rechner
// passt (Ort, Zugang, Schlüssel, Schalter), ohne Stand dieses Rechners.
func Portable(c domain.SyncConfig, home string) domain.SyncConfig {
	out := domain.SyncConfig{
		Backend: c.Backend, Folder: c.Folder, Preset: c.Preset, Address: c.Address, URL: c.URL,
		User: c.User, Password: c.Password, Remote: c.Remote, CertPin: c.CertPin, Key: c.Key,
		HostKeys: c.HostKeys, Auto: c.Auto, Archive: c.Archive, ArchiveDays: c.ArchiveDays,
		ArchiveGoals: c.ArchiveGoals, ArchiveCasts: c.ArchiveCasts, CmdStats: c.CmdStats, Game: c.Game,
	}
	if out.Folder != "" && home != "" {
		out.Folder = domain.PortableKeyPath(out.Folder, home)
	}
	return out
}

// ---------------------------------------------------------------- Schlüssel

type keys struct {
	key, host, guest []byte
}

func pakeCtx(n int) *cpace.ContextInfo {
	return cpace.NewContextInfo("neuer-rechner", "sync-rechner", []byte(ctxName+" n="+strconv.Itoa(n)))
}

func password(c Code) string { return strings.Join(c.Words[:], "-") }

// putField / takeField: Feld mit 2-Byte-Länge davor.
func putField(b, f []byte) []byte {
	return append(binary.BigEndian.AppendUint16(b, uint16(len(f))), f...)
}

func takeField(b []byte) (f, rest []byte, ok bool) {
	if len(b) < 2 {
		return nil, nil, false
	}
	n := int(binary.BigEndian.Uint16(b))
	if len(b) < 2+n {
		return nil, nil, false
	}
	return b[2 : 2+n], b[2+n:], true
}

func derive(secret []byte) keys {
	read := func(info string) []byte {
		b := make([]byte, 32)
		_, _ = io.ReadFull(hkdf.New(sha256.New, secret, nil, []byte(ctxName+" "+info)), b)
		return b
	}
	return keys{key: read("schluessel"), host: read("sync-rechner"), guest: read("neuer-rechner")}
}

// ---------------------------------------------------------------- Leitung

func writeMsg(w io.Writer, b []byte) error {
	if len(b) > maxMsg {
		return errors.New("pairsync: Nachricht zu groß")
	}
	h := binary.BigEndian.AppendUint32(nil, uint32(len(b)))
	_, err := w.Write(append(h, b...))
	return err
}

func readMsg(r io.Reader) ([]byte, error) {
	var h [4]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return nil, err
	}
	n := binary.BigEndian.Uint32(h[:])
	if n > maxMsg {
		return nil, errors.New("pairsync: Nachricht zu groß")
	}
	b := make([]byte, n)
	_, err := io.ReadFull(r, b)
	return b, err
}

// ---------------------------------------------------------------- Anbieten

// Host: ein Rechner bietet den Sync an (ein Versuch, dann zu).
type Host struct {
	Code Code
	ln   net.Listener
	udp  *net.UDPConn
	once sync.Once
}

// Listen öffnet TCP (beliebiger Port) und den UDP-Rundruf. Ohne freien
// UDP-Port kann der neue Rechner den Code nicht finden: dann Fehler.
func Listen(c Code) (*Host, error) {
	ln, err := net.Listen("tcp", ":0")
	if err != nil {
		return nil, err
	}
	u, err := net.ListenUDP("udp4", &net.UDPAddr{Port: QueryPort})
	if err != nil {
		ln.Close()
		return nil, i18n.NewError("Koppeln: UDP-Port 47832 ist belegt (läuft das Koppeln schon in einem anderen Fenster?)")
	}
	h := &Host{Code: c, ln: ln, udp: u}
	safe.Go("pairsync/answer", h.answer)
	return h, nil
}

func (h *Host) port() int { return h.ln.Addr().(*net.TCPAddr).Port }

func (h *Host) answer() {
	buf := make([]byte, 128)
	want := query + strconv.Itoa(h.Code.N)
	for {
		n, from, err := h.udp.ReadFromUDP(buf)
		if err != nil {
			return
		}
		if string(buf[:n]) != want {
			continue
		}
		_, _ = h.udp.WriteToUDP([]byte(strconv.Itoa(h.port())), from)
	}
}

// Close schließt beide Ports.
func (h *Host) Close() {
	h.once.Do(func() {
		_ = h.ln.Close()
		_ = h.udp.Close()
	})
}

// Serve wartet auf genau einen Versuch und schickt offer, wenn der Code
// stimmt. Gibt zurück, wer sich gekoppelt hat. Danach ist der Host zu.
func (h *Host) Serve(ctx context.Context, offer Offer) (Hello, error) {
	defer h.Close()
	ctx, cancel := context.WithTimeout(ctx, TTL)
	defer cancel()
	go func() {
		<-ctx.Done()
		h.Close()
	}()
	conn, err := h.ln.Accept()
	if err != nil {
		if ctx.Err() != nil {
			return Hello{}, ctx.Err()
		}
		return Hello{}, err
	}
	defer conn.Close()
	h.Close() // nur dieser eine Versuch
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))

	m1, err := readMsg(conn)
	if err != nil {
		return Hello{}, err
	}
	if !strings.HasPrefix(string(m1), magic) {
		return Hello{}, ErrOldPeer
	}
	msgA, ek, ok := takeField(m1[len(magic):])
	if !ok || len(ek) != sharewire.KEMKeySize {
		return Hello{}, ErrWrongCode
	}
	msgB, sec, err := cpace.Exchange(password(h.Code), pakeCtx(h.Code.N), msgA)
	if err != nil {
		return Hello{}, ErrWrongCode
	}
	ss, ct, err := sharewire.KEMAnswer(ek)
	if err != nil {
		return Hello{}, ErrWrongCode
	}
	secret, err := sharewire.HybridSecret(ctxName, sec, ss, msgA, ek, msgB, ct)
	if err != nil {
		return Hello{}, err
	}
	k := derive(secret)
	if err := writeMsg(conn, append(putField(append([]byte(nil), k.host...), msgB), ct...)); err != nil {
		return Hello{}, err
	}
	b, err := readMsg(conn)
	if err != nil || len(b) < 32 || !hmac.Equal(b[:32], k.guest) {
		return Hello{}, ErrWrongCode
	}
	_, hb, err := sharewire.Open(k.key, ctxName+"/hallo", b[32:])
	if err != nil {
		return Hello{}, ErrWrongCode
	}
	var hello Hello
	_ = json.Unmarshal(hb, &hello)
	hello.Device = sharewire.Clean(hello.Device, 64)
	ob, _ := json.Marshal(offer)
	sealed, err := sharewire.Seal(k.key, ctxName+"/angebot", 'o', ob)
	if err != nil {
		return Hello{}, err
	}
	if err := writeMsg(conn, sealed); err != nil {
		return Hello{}, err
	}
	_, _ = readMsg(conn) // Quittung (oder Ende)
	return hello, nil
}

// ---------------------------------------------------------------- Koppeln

// findHosts: wer im Netz bietet Zahl n an (Adressen „ip:port“)?
var findHosts = func(ctx context.Context, n int, wait time.Duration) ([]string, error) {
	c, err := net.ListenUDP("udp4", &net.UDPAddr{})
	if err != nil {
		return nil, err
	}
	defer c.Close()
	q := []byte(query + strconv.Itoa(n))
	targets := append([]string{"255.255.255.255"}, relay.Broadcasts()...)
	targets = append(targets, "127.0.0.1") // zweites Fenster auf demselben Rechner
	for _, t := range targets {
		_, _ = c.WriteToUDP(q, &net.UDPAddr{IP: net.ParseIP(t), Port: QueryPort})
	}
	dl := time.Now().Add(wait)
	if d, ok := ctx.Deadline(); ok && d.Before(dl) {
		dl = d
	}
	_ = c.SetReadDeadline(dl)
	seen := map[string]bool{}
	var out []string
	buf := make([]byte, 64)
	for {
		k, from, err := c.ReadFromUDP(buf)
		if err != nil {
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				return out, nil
			}
			return out, err
		}
		p, err := strconv.Atoi(string(buf[:k]))
		if err != nil || p <= 0 || p > 65535 {
			continue
		}
		a := net.JoinHostPort(from.IP.String(), strconv.Itoa(p))
		if !seen[a] {
			seen[a] = true
			out = append(out, a)
		}
	}
}

// Join sucht den anbietenden Rechner im lokalen Netz und holt das Angebot.
func Join(ctx context.Context, c Code, hello Hello) (Offer, error) {
	addrs, err := findHosts(ctx, c.N, 2*time.Second)
	if err != nil {
		return Offer{}, err
	}
	if len(addrs) == 0 {
		return Offer{}, i18n.NewError("Kein Rechner im lokalen Netz bietet diesen Code an (gleiches Netz? Code noch offen?)")
	}
	return JoinAddr(ctx, addrs[0], c, hello)
}

// JoinAddr koppelt mit einem bekannten Rechner (ip:port).
func JoinAddr(ctx context.Context, addr string, c Code, hello Hello) (Offer, error) {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return Offer{}, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
	msgA, st, err := cpace.Start(password(c), pakeCtx(c.N))
	if err != nil {
		return Offer{}, err
	}
	dk, ek, err := sharewire.KEMStart()
	if err != nil {
		return Offer{}, err
	}
	if err := writeMsg(conn, append(putField([]byte(magic), msgA), ek...)); err != nil {
		return Offer{}, err
	}
	b, err := readMsg(conn)
	if err != nil {
		return Offer{}, ErrOldPeer // ältere Gegenstelle legt bei der neuen ersten Nachricht auf
	}
	if len(b) < 32 {
		return Offer{}, ErrWrongCode
	}
	msgB, ct, ok := takeField(b[32:])
	if !ok || len(ct) != sharewire.KEMCTSize {
		return Offer{}, ErrWrongCode
	}
	sec, err := st.Finish(msgB)
	if err != nil {
		return Offer{}, ErrWrongCode
	}
	ss, err := dk.Decapsulate(ct)
	if err != nil {
		return Offer{}, ErrWrongCode
	}
	secret, err := sharewire.HybridSecret(ctxName, sec, ss, msgA, ek, msgB, ct)
	if err != nil {
		return Offer{}, err
	}
	k := derive(secret)
	if !hmac.Equal(b[:32], k.host) {
		return Offer{}, ErrWrongCode
	}
	hb, _ := json.Marshal(hello)
	sealed, err := sharewire.Seal(k.key, ctxName+"/hallo", 'h', hb)
	if err != nil {
		return Offer{}, err
	}
	if err := writeMsg(conn, append(append([]byte(nil), k.guest...), sealed...)); err != nil {
		return Offer{}, err
	}
	ob, err := readMsg(conn)
	if err != nil {
		return Offer{}, err
	}
	_, plain, err := sharewire.Open(k.key, ctxName+"/angebot", ob)
	if err != nil {
		return Offer{}, ErrWrongCode
	}
	var o Offer
	if err := json.Unmarshal(plain, &o); err != nil {
		return Offer{}, err
	}
	_ = writeMsg(conn, []byte("ok"))
	o.From = sharewire.Clean(o.From, 64)
	if !o.Cfg.Key.IsSet() || o.Cfg.Backend == domain.SyncOff {
		return Offer{}, i18n.NewError("Der andere Rechner hat keinen Sync eingerichtet")
	}
	return o, nil
}
