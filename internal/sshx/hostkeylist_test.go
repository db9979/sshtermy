package sshx

import (
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"path/filepath"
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
