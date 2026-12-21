package sshx

import (
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"golang.org/x/crypto/ssh"
)

func TestHostKeyEntriesRemove(t *testing.T) {
	h, err := NewHostKeyStore(filepath.Join(t.TempDir(), "known_hosts"))
	if err != nil {
		t.Fatal(err)
	}
	mk := func() ssh.PublicKey {
		pub, _, _ := ed25519.GenerateKey(rand.Reader)
		k, _ := ssh.NewPublicKey(pub)
		return k
	}
	if err := h.add("sw1:22", &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 22}, mk()); err != nil {
		t.Fatal(err)
	}
	if err := h.add("web:2222", nil, mk()); err != nil {
		t.Fatal(err)
	}
	es := h.Entries()
	if len(es) != 2 || es[0].Hosts[0] != "sw1" || es[0].Hosts[1] != "10.0.0.1" || es[1].Hosts[0] != "[web]:2222" || es[0].Type != "ssh-ed25519" {
		t.Fatalf("%+v", es)
	}
	if err := h.Remove(es[0].Line); err != nil {
		t.Fatal(err)
	}
	if es2 := h.Entries(); len(es2) != 1 || es2[0].Line != es[1].Line {
		t.Fatalf("nach Löschen: %+v", es2)
	}
	if h.Remove("gibt es nicht") == nil {
		t.Fatal("Fehler erwartet")
	}
}

// Löschen und Ersetzen schreiben known_hosts atomar (neue Datei, Umbenennen)
// und lassen keine Zwischendatei liegen.
func TestHostKeysWriteAtomic(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "known_hosts")
	h, err := NewHostKeyStore(p)
	if err != nil {
		t.Fatal(err)
	}
	mk := func() ssh.PublicKey {
		pub, _, _ := ed25519.GenerateKey(rand.Reader)
		k, _ := ssh.NewPublicKey(pub)
		return k
	}
	remote := &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 22}
	_ = h.add("sw1:22", remote, mk())
	_ = h.add("web:22", nil, mk())
	replaced := func(do func()) {
		t.Helper()
		before, _ := os.Stat(p)
		do()
		after, _ := os.Stat(p)
		if runtime.GOOS != "windows" && os.SameFile(before, after) { // Windows: Dateinummer bleibt beim Ersetzen
			t.Fatal("an Ort und Stelle geschrieben statt ersetzt")
		}
		if es, _ := os.ReadDir(dir); len(es) != 1 {
			t.Fatalf("Zwischendateien: %v", es)
		}
	}
	fresh := mk()
	replaced(func() {
		if n, err := h.Replace("sw1:22", "10.0.0.1:22", fresh); err != nil || n != 1 {
			t.Fatalf("Replace: %d %v", n, err)
		}
	})
	if err := h.Callback(nil)("sw1:22", remote, fresh); err != nil {
		t.Fatalf("neuer Schlüssel fehlt: %v", err)
	}
	replaced(func() {
		if err := h.Remove(h.Entries()[0].Line); err != nil {
			t.Fatal(err)
		}
	})
	if len(h.Entries()) != 1 {
		t.Fatalf("%+v", h.Entries())
	}
}
