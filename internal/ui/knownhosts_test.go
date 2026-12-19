package ui

import (
	"crypto/ed25519"
	"crypto/rand"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"github.com/db9979/sshtermy/internal/domain"
)

// Netrix-Idee 5: Liste der vertrauten Host-Keys, Name der Verbindung vorn,
// Entf löscht nach Rückfrage.
func TestKnownHostsList(t *testing.T) {
	a := dangerApp(t)
	mk := func() ssh.PublicKey {
		pub, _, _ := ed25519.GenerateKey(rand.Reader)
		k, _ := ssh.NewPublicKey(pub)
		return k
	}
	if _, err := a.hostKeys.AddLines([]string{
		knownhosts.Line([]string{"10.1.1.5"}, mk()),
		knownhosts.Line([]string{"[web.lan]:2222"}, mk()),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.st.UpsertConnection(domain.Connection{ID: "c1", Alias: "core-sw", Host: "10.1.1.5", Port: 22, Username: "admin", Auth: domain.AuthAgent}); err != nil {
		t.Fatal(err)
	}
	a.openKnownHosts()
	if a.pick == nil || len(a.pick.items) != 2 {
		t.Fatalf("Liste: %+v", a.pick)
	}
	if a.pick.items[0].label != "core-sw" || a.pick.items[1].label != "web.lan:2222" {
		t.Fatalf("Namen: %q %q", a.pick.items[0].label, a.pick.items[1].label)
	}
	if v := a.viewPicker(); !strings.Contains(v, "core-sw") {
		t.Fatalf("Ansicht:\n%s", v)
	}
	a.pickerKey(tea.KeyPressMsg{Code: tea.KeyDelete})
	if a.modal == nil || a.modal.onYes == nil {
		t.Fatal("keine Rückfrage")
	}
	a.modal.onYes()
	if es := a.hostKeys.Entries(); len(es) != 1 || es[0].Hosts[0] != "[web.lan]:2222" {
		t.Fatalf("nach Löschen: %+v", es)
	}
	if len(a.pick.items) != 1 {
		t.Fatalf("Liste nicht neu: %d", len(a.pick.items))
	}
}
