package ui

import (
	"testing"

	"github.com/db9979/sshtermy/internal/domain"
)

// Vermittler aus dem Sync: gleiche Adresse → gleiche ID, damit gesyncte
// Verbindungen (RelayID) passen.
func TestRelayIDFromSync(t *testing.T) {
	a := dangerApp(t)
	_ = a.st.Update(func(d *domain.Data) {
		d.RelayInfos = []domain.RelayInfo{{ID: "r1", Name: "Büro", Base: "https://relay.example/"}}
	})
	if id := a.relayIDFor("https://relay.example"); id != "r1" {
		t.Fatalf("%q", id)
	}
	if id := a.relayIDFor("https://other.example"); id != "" {
		t.Fatalf("%q", id)
	}
	r, err := a.st.UpsertRelay(domain.Relay{ID: "r1", Name: "Büro", Base: "https://relay.example", Key: "k"})
	if err != nil || r.ID != "r1" {
		t.Fatal(err)
	}
	if len(a.st.RelayInfos()) != 0 || len(a.st.Relays()) != 1 {
		t.Fatal("nach dem Koppeln noch als bekannt gelistet")
	}
}

// Team-Ordner: veröffentlichen tut nur der eingetragene Rechner.
func TestTeamLinkPublisher(t *testing.T) {
	a := dangerApp(t)
	dn := deviceName
	defer func() { deviceName = dn }()
	deviceName = func() string { return "pc" }
	_, _ = a.st.UpsertTeamLink(domain.TeamLink{Role: domain.TeamPublish, Name: "t", Path: "/tmp/x.sshteam"})
	a.claimTeamLinks()
	l := a.st.TeamLinks()[0]
	if l.Publisher != "pc" || !a.isPublisher(l) {
		t.Fatalf("%+v", l)
	}
	deviceName = func() string { return "mac" }
	if a.isPublisher(l) {
		t.Fatal("zweiter Rechner veröffentlicht auch")
	}
	osk := domain.ThisOS
	defer func() { domain.ThisOS = osk }()
	domain.ThisOS = func() string { return "darwin" }
	l.PathOS = map[string]string{"darwin": "/Users/x/t.sshteam"}
	if l.PathNow() != "/Users/x/t.sshteam" {
		t.Fatal(l.PathNow())
	}
}
