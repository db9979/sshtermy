package sharewire

import (
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/mlkem"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/url"
	"strconv"
	"strings"
	"sync"

	"filippo.io/cpace"
	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/hkdf"

	"github.com/db9979/sshtermy/internal/i18n"
)

// Einladungscode zum Zusehen (Teilen v3)
//
// Ein Code wie „7-taube-kompass-ofen“ besteht aus dem Platz (Nummer der
// Freigabe beim Vermittler oder im lokalen Netz) und drei Wörtern. Die Wörter
// sind kein Schlüssel: Gastgeber und Zuschauer leiten daraus mit CPace (einem
// PAKE) und zusätzlich ML-KEM-768 (pq.go) einen gemeinsamen Schlüssel ab. Wer
// mitliest, lernt daraus nichts, auch später mit einem Quantenrechner nicht;
// wer rät, hat genau einen Versuch, danach sperrt der Gastgeber die Einladung.
//
// Der Link sshtermy://zusehen/CODE@host:port?fp=… trägt zusätzlich, wo die
// Freigabe liegt. Der gesprochene Code allein reicht im lokalen Netz und bei
// Vermittlern, die der Zuschauer kennt.

var shareWords = [256]string{
	"abend", "achse", "adler", "affe", "ahorn", "akte", "alarm", "alpen", "ampel", "anker", "apfel", "arena", "arm", "atlas", "auge", "auto",
	"bach", "bad", "bahn", "ball", "band", "bank", "bart", "bau", "baum", "becher", "beere", "berg", "besen", "bett", "biene", "bild",
	"birne", "blatt", "blitz", "blume", "boden", "bogen", "boot", "brief", "brot", "buch", "burg", "busch", "butter", "dach", "damm", "dampf",
	"decke", "deich", "delfin", "dose", "drache", "draht", "duft", "dune", "eber", "echo", "efeu", "eiche", "eimer", "eis", "elch", "engel",
	"ente", "erbse", "erde", "esel", "eule", "falke", "farbe", "feder", "feld", "fels", "fenster", "fest", "feuer", "film", "finger", "fisch",
	"flagge", "flasche", "fleck", "flocke", "floh", "fluss", "flut", "form", "frosch", "fuchs", "funke", "gabel", "gans", "garten", "geige", "geist",
	"gipfel", "glas", "glocke", "gold", "gras", "gurke", "hafen", "hagel", "hahn", "haken", "halle", "hammer", "hand", "harfe", "hase", "haus",
	"hecke", "heft", "held", "helm", "hemd", "herd", "herz", "heu", "himmel", "hirsch", "hof", "honig", "horn", "hose", "huhn", "hund",
	"hut", "igel", "insel", "jacke", "jaguar", "joker", "kabel", "kaffee", "kahn", "kakao", "kamel", "kamm", "kanal", "kanne", "karte", "kasse",
	"katze", "kegel", "kerze", "kette", "kino", "kirsche", "kissen", "kiste", "klee", "knopf", "koala", "koch", "koffer", "komet", "kompass", "korb",
	"kran", "krebs", "kreis", "krone", "kuchen", "kugel", "lager", "lampe", "land", "laub", "lava", "leiter", "licht", "linde", "loch", "luchs",
	"luft", "lupe", "magnet", "mais", "mantel", "maus", "meer", "melone", "messer", "milch", "minze", "mond", "motor", "nadel", "nebel", "nest",
	"netz", "nudel", "ofen", "ohr", "olive", "onkel", "orgel", "otter", "paket", "palme", "panda", "papier", "pfanne", "pferd", "pilz", "pinsel",
	"pirat", "planet", "pony", "post", "puma", "quelle", "rabe", "radio", "rakete", "regen", "reh", "riese", "ring", "rose", "sack", "salz",
	"sand", "schaf", "schal", "schiff", "segel", "sessel", "sofa", "sonne", "spiegel", "stern", "stiefel", "strand", "tafel", "tanne", "taube", "teich",
	"tiger", "tisch", "tomate", "turm", "uhr", "vogel", "wagen", "wal", "wald", "welle", "wolke", "zebra", "zelt", "ziege", "zucker", "zwerg",
}

var wordIndex = func() map[string]int {
	m := make(map[string]int, len(shareWords))
	for i, w := range shareWords {
		m[w] = i
	}
	return m
}()

// Invite: Platz + drei Wörter, optional mit Ort (aus dem Link).
type Invite struct {
	Platz int
	Words [3]string
	Base  string // https://host:port[/pfad], "" = suchen
	FP    string
}

// Code: „7-taube-kompass-ofen“.
func (i Invite) Code() string {
	return strconv.Itoa(i.Platz) + "-" + strings.Join(i.Words[:], "-")
}

// Link: sshtermy://zusehen/CODE@host:port[/pfad]?fp=…
func (i Invite) Link() string {
	s := "sshtermy://zusehen/" + i.Code()
	if i.Base != "" {
		s += "@" + strings.TrimPrefix(i.Base, "https://")
		if i.FP != "" {
			s += "?fp=" + i.FP
		}
	}
	return s
}

// password: das Geheimnis für CPace (nur die Wörter, kleingeschrieben).
func (i Invite) password() string { return strings.Join(i.Words[:], "-") }

func RandN(n int) int {
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		panic(err)
	}
	return int(v.Int64())
}

// NewWords: drei zufällige Wörter (24 Bit, ein Rateversuch).
func NewWords() [3]string {
	var w [3]string
	for i := range w {
		w[i] = shareWords[RandN(len(shareWords))]
	}
	return w
}

// IsInvite: sieht s nach Code oder Link zum Zusehen aus?
func IsInvite(s string) bool {
	_, err := ParseInvite(s)
	return err == nil
}

// ParseInvite liest „7-taube-kompass-ofen“, „7 taube kompass ofen“ oder den Link.
func ParseInvite(s string) (Invite, error) {
	s = strings.Trim(strings.TrimSpace(s), "'\"<>")
	var inv Invite
	if i := strings.Index(s, "/zusehen/#"); i >= 0 && strings.Contains(s[:i], "https://") {
		// Browser-Link (https://host:port/zusehen/#CODE): sshTermy nimmt nur
		// den Code und sucht die Freigabe selbst (Fingerabdruck steht nicht drin).
		s = s[i+len("/zusehen/#"):]
	} else if i := strings.Index(s, "sshtermy://zusehen/"); i >= 0 {
		u, err := url.Parse(s[i:])
		if err != nil {
			return inv, i18n.NewError("Link zum Zusehen ungültig")
		}
		rest := strings.TrimPrefix(u.Path, "/")
		code, where, _ := strings.Cut(rest, "@")
		s = code
		if where != "" {
			if strings.Contains(where, "://") {
				return inv, i18n.NewError("Link zum Zusehen ungültig")
			}
			b, err := NormBase("https://" + where)
			if err != nil {
				return inv, err
			}
			inv.Base = b
			inv.FP = strings.ToLower(u.Query().Get("fp"))
			if inv.FP != "" && !IsFP(inv.FP) {
				return inv, i18n.NewError("Link zum Zusehen: Fingerabdruck ungültig")
			}
		}
	}
	f := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return r == '-' || r == ' ' || r == '·' || r == '_' || r == ',' })
	if len(f) != 4 {
		return inv, i18n.NewError("Code zum Zusehen: Zahl und drei Wörter, z. B. 7-taube-kompass-ofen")
	}
	n, err := strconv.Atoi(f[0])
	if err != nil || n < 1 || n > 9999 {
		return inv, i18n.NewError("Code zum Zusehen: beginnt mit einer Zahl")
	}
	inv.Platz = n
	for k := 0; k < 3; k++ {
		w := f[k+1]
		if _, ok := wordIndex[w]; !ok {
			return inv, fmt.Errorf(i18n.T("Code zum Zusehen: „%s“ ist kein Codewort"), w)
		}
		inv.Words[k] = w
	}
	return inv, nil
}

// ---------------------------------------------------------------- PAKE

// pakeLabel: Teilen v3 (CPace + ML-KEM-768, Schlüssel je Richtung, Zähler).
const pakeLabel = "sshtermy-teilen-v3"

func pakeCtx(platz int) *cpace.ContextInfo {
	return cpace.NewContextInfo("zuschauer", "gastgeber", []byte(pakeLabel+" platz="+strconv.Itoa(platz)))
}

// PakeKeys: was beide Seiten aus dem gemeinsamen Geheimnis ableiten.
type PakeKeys struct {
	H2G, G2H []byte    // je 32 Byte: Steuernachrichten Gastgeber→Zuschauer und zurück
	Host     []byte    // Bestätigung des Gastgebers
	Guest    []byte    // Bestätigung des Zuschauers
	Check    [3]string // Prüfwörter (beide Seiten zeigen sie an)
	label    string
}

// Ready: PAKE abgeschlossen?
func (k PakeKeys) Ready() bool { return k.H2G != nil }

func derive(secret []byte, platz int) PakeKeys {
	read := func(info string, n int) []byte {
		b := make([]byte, n)
		_, _ = io.ReadFull(hkdf.New(sha256.New, secret, nil, []byte(pakeLabel+" "+info)), b)
		return b
	}
	k := PakeKeys{H2G: read("schluessel gastgeber-zuschauer", chacha20poly1305.KeySize),
		G2H:  read("schluessel zuschauer-gastgeber", chacha20poly1305.KeySize),
		Host: read("gastgeber", 32), Guest: read("zuschauer", 32), label: "k" + strconv.Itoa(platz)}
	c := read("pruefwoerter", 3)
	for i := range k.Check {
		k.Check[i] = shareWords[c[i]]
	}
	return k
}

// GuestPake: Zuschauer beginnt.
type GuestPake struct {
	inv  Invite
	st   *cpace.State
	dk   *mlkem.DecapsulationKey768
	msgA []byte
	ek   []byte
}

// StartGuest: erste Nachricht des Zuschauers (CPace-Start und
// ML-KEM-Schlüssel, ohne Kennbyte).
func StartGuest(inv Invite) (*GuestPake, []byte, error) {
	msg, st, err := cpace.Start(inv.password(), pakeCtx(inv.Platz))
	if err != nil {
		return nil, nil, err
	}
	dk, ek, err := KEMStart()
	if err != nil {
		return nil, nil, err
	}
	out := binary.BigEndian.AppendUint16(nil, uint16(len(msg)))
	out = append(append(out, msg...), ek...)
	return &GuestPake{inv: inv, st: st, dk: dk, msgA: msg, ek: ek}, out, nil
}

// Finish: Antwort des Gastgebers prüfen (Code richtig?).
func (g *GuestPake) Finish(msgB, ct, hostTag []byte) (PakeKeys, error) {
	sec, err := g.st.Finish(msgB)
	if err != nil {
		return PakeKeys{}, ErrWrongCode
	}
	ss, err := g.dk.Decapsulate(ct)
	if err != nil {
		return PakeKeys{}, ErrWrongCode
	}
	secret, err := HybridSecret(pakeLabel, sec, ss, g.msgA, g.ek, msgB, ct)
	if err != nil {
		return PakeKeys{}, err
	}
	k := derive(secret, g.inv.Platz)
	if !hmac.Equal(k.Host, hostTag) {
		return PakeKeys{}, ErrWrongCode
	}
	return k, nil
}

var ErrWrongCode = i18n.NewError("Code passt nicht (vertippt oder abgelaufen?)")

// ErrOldVersion: Gastgeber und Zuschauer sprechen verschiedene Fassungen.
var ErrOldVersion = i18n.NewError("Gastgeber und Zuschauer haben verschiedene sshTermy-Versionen: bitte beide aktualisieren (F12)")

// HostPake: Antwort des Gastgebers auf die erste Nachricht (Inhalt von
// StartGuest). ct geht mit PakeB zurück.
func HostPake(words [3]string, platz int, first []byte) (msgB, ct []byte, k PakeKeys, err error) {
	if len(first) < 2 {
		return nil, nil, PakeKeys{}, ErrWrongCode
	}
	n := int(binary.BigEndian.Uint16(first))
	if len(first) != 2+n+KEMKeySize {
		return nil, nil, PakeKeys{}, ErrWrongCode
	}
	msgA, ek := first[2:2+n], first[2+n:]
	inv := Invite{Platz: platz, Words: words}
	msgB, sec, err := cpace.Exchange(inv.password(), pakeCtx(platz), msgA)
	if err != nil {
		return nil, nil, PakeKeys{}, err
	}
	ss, ct, err := KEMAnswer(ek)
	if err != nil {
		return nil, nil, PakeKeys{}, err
	}
	secret, err := HybridSecret(pakeLabel, sec, ss, msgA, ek, msgB, ct)
	if err != nil {
		return nil, nil, PakeKeys{}, err
	}
	return msgB, ct, derive(secret, platz), nil
}

// ---------------------------------------------------------------- Steuerkanal

// CtlChan: Steuernachrichten einer Seite. Eigener Schlüssel je Richtung
// (eine Nachricht lässt sich nicht an ihren Absender zurückspiegeln) und ein
// Zähler je Richtung in den Zusatzdaten (der Vermittler kann nichts
// wiederholen, umsortieren oder unbemerkt weglassen: danach passt nichts
// mehr). Die Leitung (WebSocket) liefert in Reihenfolge.
type CtlChan struct {
	mu        sync.Mutex
	out, in   []byte
	label     string
	sent, got uint64
}

// HostChan / GuestChan: Kanal aus Sicht des Gastgebers bzw. Zuschauers.
func (k PakeKeys) HostChan() *CtlChan  { return &CtlChan{out: k.H2G, in: k.G2H, label: k.label} }
func (k PakeKeys) GuestChan() *CtlChan { return &CtlChan{out: k.G2H, in: k.H2G, label: k.label} }

func (c *CtlChan) aad(n uint64) string { return c.label + "/" + strconv.FormatUint(n, 10) }

// Seal verschlüsselt die nächste Nachricht.
func (c *CtlChan) Seal(p []byte) ([]byte, error) {
	if c == nil {
		return nil, errors.New("sharewire: kein Steuerkanal")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sent++
	return Seal(c.out, c.aad(c.sent), 'c', p)
}

// Open entschlüsselt die nächste erwartete Nachricht.
func (c *CtlChan) Open(b []byte) ([]byte, error) {
	if c == nil {
		return nil, errors.New("sharewire: kein Steuerkanal")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	_, p, err := Open(c.in, c.aad(c.got+1), b)
	if err != nil {
		return nil, err
	}
	c.got++
	return p, nil
}

// ---------------------------------------------------------------- Nachrichten

// Erstes Byte jeder Nachricht zwischen Gastgeber und Zuschauer (v2).
const (
	MsgPakeA   = 'a' // Zuschauer → Gastgeber: CPace-Start + ML-KEM-Schlüssel (v3)
	MsgPakeB   = 'b' // Gastgeber → Zuschauer: CPace-Antwort + ML-KEM-Chiffrat + Bestätigung (v3)
	MsgPakeAv2 = 'A' // v2 (nur CPace): wird mit MsgNo "Version" abgelehnt
	MsgHello   = 'C' // Zuschauer → Gastgeber: Bestätigung + Hallo (verschlüsselt)
	MsgCtl     = 'K' // beide Richtungen: Steuernachricht (verschlüsselt mit PAKE-Schlüssel)
	MsgFrame   = 'R' // Gastgeber → Zuschauer: Bildschirm (v3: Zähler, Signatur, Freigabe-Schlüssel)
	MsgNo      = 'N' // Gastgeber → Zuschauer: abgelehnt / Code falsch (Klartext-Grund)
)

// Rahmenarten v2 (zusätzlich zu FrameData, FrameSize, FrameEnd).
const (
	FramePause  = 'p' // Gastgeber gibt gerade ein Passwort ein
	FrameResume = 'q' // weiter (danach kommt der Bildschirm)
	FrameInfo   = 'i' // JSON ShareInfo
)

// ---------------------------------------------------------------- Rahmen

// Bildschirmrahmen (v3): alle Zuschauer bekommen dasselbe Chiffrat mit dem
// Freigabe-Schlüssel. Jeder Rahmen trägt eine laufende Nummer (der Zuschauer
// nimmt nur größere an: keine Wiederholung, kein Umsortieren) und eine
// Ed25519-Signatur des Gastgebers über Kennung, Nummer und Chiffrat. Den
// öffentlichen Schlüssel bekommt der Zuschauer mit der Zulassung über den
// PAKE-Kanal. So kann auch ein zugelassener Zuschauer, der den
// Freigabe-Schlüssel kennt, den anderen keine Rahmen unterschieben.
//
//	'R' | Nummer (8) | Signatur (64) | XChaCha20-Poly1305(Typ | Inhalt)

const frameHead = 1 + 8 + ed25519.SignatureSize

// FrameSealer: Gastgeber-Seite.
type FrameSealer struct {
	mu   sync.Mutex
	key  []byte
	id   string
	priv ed25519.PrivateKey
	n    uint64
}

// NewFrameSealer: frischer Signaturschlüssel für diese Freigabe.
func NewFrameSealer(key []byte, id string) (*FrameSealer, error) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	return &FrameSealer{key: key, id: id, priv: priv}, nil
}

// Pub: öffentlicher Schlüssel für die Zulassung (Ctl.Pub).
func (f *FrameSealer) Pub() []byte { return f.priv.Public().(ed25519.PublicKey) }

func frameSigned(id string, n uint64, ct []byte) []byte {
	m := append([]byte(pakeLabel+" rahmen\x00"+id+"\x00"), binary.BigEndian.AppendUint64(nil, n)...)
	return append(m, ct...)
}

// SealAndSend verschlüsselt den nächsten Rahmen und gibt ihn an send, unter
// derselben Sperre: so kommen die Nummern in Reihenfolge an.
func (f *FrameSealer) SealAndSend(typ byte, p []byte, send func([]byte) error) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.n++
	ct, err := Seal(f.key, f.id+"/"+strconv.FormatUint(f.n, 10), typ, p)
	if err != nil {
		return err
	}
	out := make([]byte, 0, frameHead+len(ct))
	out = append(out, MsgFrame)
	out = binary.BigEndian.AppendUint64(out, f.n)
	out = append(out, ed25519.Sign(f.priv, frameSigned(f.id, f.n, ct))...)
	return send(append(out, ct...))
}

// FrameOpener: Zuschauer-Seite.
type FrameOpener struct {
	key  []byte
	id   string
	pub  ed25519.PublicKey
	last uint64
}

// NewFrameOpener aus der Zulassung.
func NewFrameOpener(key []byte, id string, pub []byte) (*FrameOpener, error) {
	if len(key) != chacha20poly1305.KeySize || len(pub) != ed25519.PublicKeySize {
		return nil, errors.New("sharewire: Zulassung unvollständig")
	}
	return &FrameOpener{key: key, id: id, pub: pub}, nil
}

// Open prüft Nummer und Signatur und entschlüsselt.
func (f *FrameOpener) Open(b []byte) (byte, []byte, error) {
	if len(b) < frameHead+1 || b[0] != MsgFrame {
		return 0, nil, errors.New("kein Rahmen")
	}
	n := binary.BigEndian.Uint64(b[1:9])
	sig, ct := b[9:frameHead], b[frameHead:]
	if n <= f.last {
		return 0, nil, i18n.NewError("Rahmen wiederholt oder vertauscht")
	}
	if !ed25519.Verify(f.pub, frameSigned(f.id, n, ct), sig) {
		return 0, nil, i18n.NewError("Rahmen nicht vom Gastgeber signiert")
	}
	t, p, err := Open(f.key, f.id+"/"+strconv.FormatUint(n, 10), ct)
	if err != nil {
		return 0, nil, err
	}
	f.last = n
	return t, p, nil
}

// PakeB: Antwort des Gastgebers zusammensetzen / lesen.
func PakeB(msgB, ct, tag []byte) []byte {
	out := make([]byte, 0, 3+len(msgB)+len(ct)+len(tag))
	out = append(out, MsgPakeB)
	out = binary.BigEndian.AppendUint16(out, uint16(len(msgB)))
	out = append(out, msgB...)
	out = append(out, ct...)
	return append(out, tag...)
}

func SplitPakeB(b []byte) (msgB, ct, tag []byte, ok bool) {
	if len(b) < 3 || b[0] != MsgPakeB {
		return nil, nil, nil, false
	}
	n := int(binary.BigEndian.Uint16(b[1:3]))
	if len(b) != 3+n+KEMCTSize+32 {
		return nil, nil, nil, false
	}
	return b[3 : 3+n], b[3+n : 3+n+KEMCTSize], b[3+n+KEMCTSize:], true
}
