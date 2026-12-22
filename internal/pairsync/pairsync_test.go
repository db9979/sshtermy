package pairsync

import (
	"context"
	"errors"
	"net"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"filippo.io/cpace"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/sharewire"
)

func startHost(t *testing.T, c Code) (*Host, string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	u, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	h := &Host{Code: c, ln: ln, udp: u}
	t.Cleanup(h.Close)
	return h, "127.0.0.1:" + strconv.Itoa(h.port())
}

func TestPairRoundTrip(t *testing.T) {
	c := NewCode()
	h, addr := startHost(t, c)
	offer := Offer{From: "pc", OS: "windows", Cfg: domain.SyncConfig{Backend: domain.SyncFolder, Folder: "~/OneDrive/sshtermy", Key: "SCHLUESSEL"}}
	res := make(chan Hello, 1)
	go func() {
		hello, err := h.Serve(context.Background(), offer)
		if err != nil {
			t.Error(err)
		}
		res <- hello
	}()
	parsed, err := ParseCode(c.String())
	if err != nil {
		t.Fatal(err)
	}
	o, err := JoinAddr(context.Background(), addr, parsed, Hello{Device: "macbook", OS: "darwin"})
	if err != nil {
		t.Fatal(err)
	}
	if o.Cfg.Key != "SCHLUESSEL" || o.From != "pc" || o.Cfg.Folder != "~/OneDrive/sshtermy" {
		t.Fatalf("%+v", o)
	}
	select {
	case hello := <-res:
		if hello.Device != "macbook" {
			t.Fatalf("%+v", hello)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Host wartet noch")
	}
}

// Falscher Code: kein Angebot, und der Host nimmt keinen zweiten Versuch.
func TestPairWrongCodeOneTry(t *testing.T) {
	c := NewCode()
	h, addr := startHost(t, c)
	done := make(chan error, 1)
	go func() {
		_, err := h.Serve(context.Background(), Offer{Cfg: domain.SyncConfig{Backend: domain.SyncFolder, Key: "K"}})
		done <- err
	}()
	wrong := c
	wrong.Words[0], wrong.Words[1] = c.Words[1], c.Words[0]
	if wrong.Words == c.Words {
		wrong.Words[2] = "zwerg"
		if c.Words[2] == "zwerg" {
			wrong.Words[2] = "abend"
		}
	}
	if _, err := JoinAddr(context.Background(), addr, wrong, Hello{}); !errors.Is(err, ErrWrongCode) {
		t.Fatalf("falscher Code: %v", err)
	}
	if err := <-done; !errors.Is(err, ErrWrongCode) {
		t.Fatalf("Host: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, err := JoinAddr(ctx, addr, c, Hello{}); err == nil {
		t.Fatal("zweiter Versuch angenommen")
	}
}

func TestParseCode(t *testing.T) {
	if _, err := ParseCode("42 taube kompass ofen"); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"", "taube-kompass-ofen", "42-taube-kompass-xyz", "x-taube-kompass-ofen"} {
		if _, err := ParseCode(s); err == nil {
			t.Errorf("%q angenommen", s)
		}
	}
}

func TestPortable(t *testing.T) {
	home := t.TempDir()
	c := domain.SyncConfig{Backend: domain.SyncFolder, Folder: filepath.Join(home, "OneDrive", "s"), Key: "K", ProfileSig: "x",
		KeychainSeen: map[string]string{"a": "b"}, LastError: "e"}
	p := Portable(c, home)
	if p.Folder != "~/OneDrive/s" || p.ProfileSig != "" || p.KeychainSeen != nil || p.LastError != "" || p.Key != "K" {
		t.Fatalf("%+v", p)
	}
}

// Finden per Rundruf (127.0.0.1 wird immer mitgefragt).
func TestPairFindLocal(t *testing.T) {
	c := NewCode()
	h, err := Listen(c)
	if err != nil {
		t.Skip(err)
	}
	go func() {
		_, _ = h.Serve(context.Background(), Offer{From: "pc", Cfg: domain.SyncConfig{Backend: domain.SyncFolder, Key: "K"}})
	}()
	o, err := Join(context.Background(), c, Hello{Device: "neu"})
	if err != nil {
		t.Fatal(err)
	}
	if o.From != "pc" {
		t.Fatalf("%+v", o)
	}
}

// Version 1 (nur CPace, nicht quantensicher) wird abgelehnt, statt auf sie
// herunterzuhandeln.
func TestPairRejectsV1(t *testing.T) {
	c := NewCode()
	h, addr := startHost(t, c)
	res := make(chan error, 1)
	go func() {
		_, err := h.Serve(context.Background(), Offer{Cfg: domain.SyncConfig{Backend: domain.SyncFolder, Key: "K"}})
		res <- err
	}()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	msgA, _, err := cpace.Start(password(c), pakeCtx(c.N))
	if err != nil {
		t.Fatal(err)
	}
	_ = writeMsg(conn, msgA) // erste Nachricht wie Version 1
	select {
	case err := <-res:
		if !errors.Is(err, ErrOldPeer) {
			t.Fatalf("%v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Host wartet noch")
	}
}

// Der Sitzungsschlüssel hängt vom ML-KEM-Geheimnis ab: mit gleichem
// CPace-Geheimnis, aber anderem KEM-Teil kommt etwas anderes heraus.
func TestHybridSecretUsesKEM(t *testing.T) {
	a, _ := sharewire.HybridSecret(ctxName, []byte("cpace"), []byte("kem-1"), []byte("x"))
	b, _ := sharewire.HybridSecret(ctxName, []byte("cpace"), []byte("kem-2"), []byte("x"))
	c, _ := sharewire.HybridSecret(ctxName, []byte("cpace"), []byte("kem-1"), []byte("y"))
	if string(a) == string(b) || string(a) == string(c) || len(a) != 32 {
		t.Fatal("Hybridgeheimnis ignoriert KEM oder Verlauf")
	}
}
