package ui

import (
	"strings"
	"testing"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/i18n"
)

// Im eigenen Fenster meldet die Oberfläche zu jeder Kurve die Werte, und
// die Palette bekommt den Schalter. Das Bild selbst bleibt dasselbe.
func TestWinGfxHints(t *testing.T) {
	g := newGold(t, i18n.DE, 140, 40, true)
	before := g.screen()
	gfx.Enable()
	gfx.SetOff(false)
	t.Cleanup(func() { gfx.SetOff(false); gfx.Disable() })

	lines := brailleGraph([]float64{0.2, 0.5, 0.9, 0.4}, 4, 2)
	graphBlock([]float64{0.2, 0.5, 0.9, 0.4}, 4, 2, g.a.s.T.Accent, g.a.s.T.AI)
	c := gfx.GetChart(lines)
	if c == nil || len(c.Vals) != 4 || c.Slots != 8 {
		t.Fatalf("Kurve nicht gemeldet: %+v", c)
	}
	if after := g.screen(); after != before {
		t.Fatal("Manager sieht mit Grafik anders aus")
	}
	g.keys("ctrl+space")
	g.a.View()
	found := false
	for _, it := range g.a.palMenuItems() {
		if strings.HasPrefix(it.label, "Fenster: echte Grafik") {
			found = true
		}
	}
	if !found {
		t.Fatal("Schalter fehlt in der Palette")
	}
	// Overlay über dem Terminal wird gemeldet
	if l := gfx.CurrentLayout(); len(l.Over) == 0 {
		t.Fatal("Palette nicht als Overlay gemeldet")
	}
	_ = g.a.toggleWinGfx()
	if gfx.On() || g.a.winGfxOn() {
		t.Fatal("Schalter wirkt nicht")
	}
}
