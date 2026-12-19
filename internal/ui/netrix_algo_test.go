package ui

import (
	"errors"
	"strings"
	"testing"

	"github.com/db9979/sshtermy/internal/domain"
)

// Netrix-Idee 4: Stufe und Serverangebot lesbar, c kopiert die Details.
func TestAlgoMismatchExplained(t *testing.T) {
	err := errors.New(`ssh: handshake failed: ssh: no common algorithm for key exchange; we offered: ["curve25519-sha256" "ecdh-sha2-nistp256"], peer offered: ["diffie-hellman-group1-sha1"]`)
	p := explainConnErr(err, domain.Connection{Host: "sw1", Port: 22, Device: domain.DeviceServer})
	if p.kind != "algo" || !strings.Contains(p.title, "KEX") || !strings.Contains(p.hint, "diffie-hellman-group1-sha1") {
		t.Fatalf("%+v", p)
	}
	if !strings.Contains(p.hint, "Netzwerkgerät") || !strings.Contains(p.hint, "unsicher") {
		t.Fatalf("Hinweis: %s", p.hint)
	}
	if !strings.Contains(p.copy, "Server offers: diffie-hellman-group1-sha1") || !strings.Contains(p.copy, "sw1:22") {
		t.Fatalf("Kopie: %s", p.copy)
	}
	p = explainConnErr(err, domain.Connection{Host: "sw1", Port: 22, Device: domain.DeviceNetwork})
	if strings.Contains(p.hint, "Netzwerkgerät") {
		t.Fatalf("Netzwerkgerät hat schon alte Verfahren probiert: %s", p.hint)
	}
}
