package sshx

import (
	"errors"
	"fmt"
	"testing"

	"golang.org/x/crypto/ssh"
)

func TestParseAlgoMismatch(t *testing.T) {
	ane := &ssh.AlgorithmNegotiationError{What: "client to server cipher", SupportedAlgorithms: []string{"aes128-ctr", "aes256-gcm@openssh.com"}, RequestedAlgorithms: []string{"3des-cbc"}}
	wrapped := fmt.Errorf("ssh: handshake failed: %w", ane)
	m, ok := ParseAlgoMismatch(wrapped)
	if !ok || m.Stage != "cipher" || len(m.Theirs) != 1 || m.Theirs[0] != "3des-cbc" {
		t.Fatalf("errors.As: %+v %v", m, ok)
	}
	// Nur Text (z. B. über Jump-Host mit %v weitergereicht)
	flat := errors.New("dial: " + wrapped.Error())
	m, ok = ParseAlgoMismatch(flat)
	if !ok || m.Stage != "cipher" || len(m.Ours) != 2 || m.Theirs[0] != "3des-cbc" {
		t.Fatalf("Text: %+v %v", m, ok)
	}
	m, ok = ParseAlgoMismatch(errors.New(`ssh: no common algorithm for key exchange; we offered: ["curve25519-sha256"], peer offered: ["diffie-hellman-group1-sha1"]`))
	if !ok || m.Stage != "kex" || m.Theirs[0] != "diffie-hellman-group1-sha1" {
		t.Fatalf("kex: %+v", m)
	}
	if got := m.Insecure(m.Theirs); len(got) != 1 {
		t.Fatalf("Insecure: %v", got)
	}
	if _, ok := ParseAlgoMismatch(errors.New("connection refused")); ok {
		t.Fatal("falsch erkannt")
	}
}
