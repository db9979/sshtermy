package sshx

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

func khLineFor(hosts string, k ssh.PublicKey) string {
	return hosts + " " + strings.TrimSpace(string(ssh.MarshalAuthorizedKey(k)))
}

// TestKHMatchesXCrypto: die eigene Prüfung entscheidet wie knownhosts.New.
func TestKHMatchesXCrypto(t *testing.T) {
	k1, k2, k3 := testKey(t), testKey(t), testKey(t)
	content := strings.Join([]string{
		"# Kommentar",
		khLineFor("sw1,10.0.0.1", k1),
		khLineFor("[nas]:2222", k2),
		khLineFor("*.lab,!bad.lab", k3),
		khLineFor(knownhosts.HashHostname("geheim"), k2),
		"@revoked " + khLineFor("*.old", k3),
		"kaputt zeile",
	}, "\n") + "\n"
	// @revoked sperrt k3 überall, auch für *.lab
	file := filepath.Join(t.TempDir(), "kh")
	os.WriteFile(file, []byte(content), 0o600)
	ref, err := knownhosts.New(file)
	if err != nil {
		t.Fatal(err)
	}
	own := parseKH([]byte(content)).callback()
	ip := &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 22}
	cases := []struct {
		host string
		key  ssh.PublicKey
	}{
		{"sw1:22", k1}, {"sw1:22", k2}, {"10.0.0.1:22", k1}, {"nas:2222", k2}, {"nas:22", k2},
		{"x.lab:22", k3}, {"bad.lab:22", k3}, {"geheim:22", k2}, {"geheim:22", k1}, {"neu:22", k1},
	}
	kind := func(err error) string {
		var ke *knownhosts.KeyError
		var re *knownhosts.RevokedError
		switch {
		case err == nil:
			return "ok"
		case errors.As(err, &re):
			return "revoked"
		case errors.As(err, &ke):
			return fmt.Sprintf("keyerr want=%d", len(ke.Want))
		}
		return "err " + err.Error()
	}
	for _, c := range cases {
		want, got := kind(ref(c.host, ip, c.key)), kind(own(c.host, ip, c.key))
		if want != got {
			t.Errorf("%s: x/crypto %q, eigene %q", c.host, want, got)
		}
	}
}

type testSealer struct{ aead cipher.AEAD }

func newTestSealer() *testSealer {
	b, _ := aes.NewCipher(bytes.Repeat([]byte{7}, 32))
	g, _ := cipher.NewGCM(b)
	return &testSealer{g}
}

func (s *testSealer) SealFile(aad string, p []byte) ([]byte, error) {
	n := make([]byte, 12)
	rand.Read(n)
	return s.aead.Seal(n, n, p, []byte(aad)), nil
}

func (s *testSealer) OpenFile(aad string, b []byte) ([]byte, error) {
	return s.aead.Open(nil, b[:12], b[12:], []byte(aad))
}

// TestHostKeysSealed: vorhandener Klartext wird übernommen und gelöscht,
// danach steht kein Hostname mehr lesbar auf der Platte.
func TestHostKeysSealed(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "known_hosts")
	k1, k2 := testKey(t), testKey(t)
	os.WriteFile(p, []byte(khLineFor("alt-server", k1)+"\n"), 0o600)
	h, _ := NewHostKeyStore(p)
	s := newTestSealer()
	if err := h.EnableSeal(s); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatal("Klartextdatei nicht gelöscht")
	}
	cb := h.Callback(func(string, string, string) bool { return true })
	addr := &net.TCPAddr{IP: net.IPv4(10, 1, 1, 1), Port: 22}
	if err := cb("alt-server:22", addr, k1); err != nil {
		t.Fatalf("übernommener Eintrag fehlt: %v", err)
	}
	if err := cb("neu-server:22", addr, k2); err != nil { // TOFU: wird gemerkt
		t.Fatal(err)
	}
	enc, _ := os.ReadFile(p + ".enc")
	if bytes.Contains(enc, []byte("server")) || bytes.Contains(enc, []byte("10.1.1.1")) {
		t.Fatal("Hostname im Klartext")
	}
	// neu laden: beide Einträge da, fremder Schlüssel abgelehnt
	h2, _ := NewHostKeyStore(p)
	if err := h2.EnableSeal(s); err != nil {
		t.Fatal(err)
	}
	if len(h2.Lines()) != 2 {
		t.Fatalf("Einträge: %v", h2.Lines())
	}
	if err := h2.Callback(nil)("neu-server:22", addr, k1); !errors.Is(err, ErrHostKeyChanged) {
		t.Fatalf("geänderter Schlüssel nicht erkannt: %v", err)
	}
	// falscher Schlüssel zum Entschlüsseln: Fehler, nichts gelöscht/überschrieben
	h3, _ := NewHostKeyStore(p)
	bad := &testSealer{}
	b, _ := aes.NewCipher(bytes.Repeat([]byte{8}, 32))
	bad.aead, _ = cipher.NewGCM(b)
	if h3.EnableSeal(bad) == nil {
		t.Fatal("fremder Schlüssel angenommen")
	}
	if after, _ := os.ReadFile(p + ".enc"); !bytes.Equal(after, enc) {
		t.Fatal("verschlüsselte Datei beschädigt")
	}
}
