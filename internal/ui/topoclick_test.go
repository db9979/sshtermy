package ui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/netmap"
)

// Netrix-Idee 2: Kästen der Topologie sind klickbar (Menü, Doppelklick
// verbindet) und tragen den Online-Punkt.
func TestTopologyClickable(t *testing.T) {
	a := dangerApp(t)
	a.scr = scrManager
	a.intro = nil
	for _, c := range []domain.Connection{
		{ID: "c1", Alias: "core", Host: "10.0.0.1", Port: 22, Username: "admin", Auth: domain.AuthAgent},
		{ID: "c2", Alias: "etage1", Host: "10.0.0.11", Port: 22, Username: "admin", Auth: domain.AuthAgent},
	} {
		if _, err := a.st.UpsertConnection(c); err != nil {
			t.Fatal(err)
		}
	}
	nb := func(local, name, remote string) netmap.Neighbor {
		return netmap.Neighbor{LocalPort: local, RemoteName: name, RemotePort: remote}
	}
	devs := []netmap.Device{
		{Alias: "core", Host: "10.0.0.1", Neigh: []netmap.Neighbor{nb("1/1/47", "etage1", "49")}},
		{Alias: "etage1", Host: "10.0.0.11", Neigh: []netmap.Neighbor{nb("49", "core", "1/1/47")}},
	}
	a.showTopology(netCache{devs: devs, at: time.Now(), lldp: true})
	if a.modal == nil || a.modal.relines == nil {
		t.Fatal("keine klickbare Karte")
	}
	view := ansi.Strip(a.View().Content)
	if !strings.Contains(view, "○ etage1") && !strings.Contains(view, "● etage1") {
		t.Fatalf("Online-Punkt fehlt:\n%s", view)
	}
	x, y := -1, -1
	for i, l := range strings.Split(view, "\n") {
		if j := strings.Index(l, "○ etage1"); j >= 0 {
			x, y = ansi.StringWidth(l[:j])+1, i
			break
		}
	}
	if y < 0 {
		t.Fatalf("Kasten nicht gefunden:\n%s", view)
	}
	a.mouse(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	if a.modal == nil || a.modal.kind != mMenu || !strings.Contains(a.modal.title, "etage1") {
		t.Fatalf("kein Menü nach Klick: %+v", a.modal)
	}
	// Zurück zur Karte
	last := a.modal.items[len(a.modal.items)-1]
	last.run()
	if a.modal == nil || a.modal.kind != mText {
		t.Fatal("Karte nicht zurück")
	}
}
