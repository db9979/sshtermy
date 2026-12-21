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
	t.Cleanup(func() { gfx.SetOff(false); gfx.SetProseOff(true); gfx.Disable() })

	lines := brailleGraph([]float64{0.2, 0.5, 0.9, 0.4}, 4, 2)
	graphBlock([]float64{0.2, 0.5, 0.9, 0.4}, 4, 2, g.a.s.T.Accent, g.a.s.T.AI)
	c := gfx.GetChart(lines)
	if c == nil || len(c.Vals) != 4 || c.Slots != 4 { // junge Kurve füllt die Breite
		t.Fatalf("Kurve nicht gemeldet: %+v", c)
	}
	// Nur Kopf- und Fußzeile ändern sich im Fenster (ruhige Leiste, Tasten
	// wie „F1 Hilfe“); alles dazwischen bleibt Zeichen für Zeichen.
	body := func(s string) string {
		l := strings.Split(strings.TrimRight(s, "\n"), "\n")
		return strings.Join(l[1:len(l)-1], "\n")
	}
	if after := g.screen(); body(after) != body(before) {
		t.Fatal("Manager sieht mit Grafik anders aus")
	}
	g.keys("ctrl+space")
	g.a.View()
	found, prose := false, false
	for _, it := range g.a.palMenuItems() {
		found = found || strings.HasPrefix(it.label, "Fenster: echte Grafik")
		prose = prose || strings.HasPrefix(it.label, "Fenster: Menüschrift Inter")
	}
	if !found || !prose {
		t.Fatalf("Schalter fehlen in der Palette (Grafik %v, Inter %v)", found, prose)
	}
	// Overlay über dem Terminal wird gemeldet
	if l := gfx.CurrentLayout(); len(l.Over) == 0 {
		t.Fatal("Palette nicht als Overlay gemeldet")
	}
	if gfx.ProseOn() {
		t.Fatal("Inter sollte aus sein: eine Schrift für alles")
	}
	_ = g.a.toggleWinProse()
	if !gfx.ProseOn() || !g.a.winProseOn() {
		t.Fatal("Inter-Schalter wirkt nicht")
	}
	_ = g.a.toggleWinProse()
	_ = g.a.toggleWinGfx()
	if gfx.On() || g.a.winGfxOn() {
		t.Fatal("Schalter wirkt nicht")
	}
}

// Im eigenen Fenster bewegt das Fenster die Popups: die Oberfläche meldet
// das Popup mit neuer Nummer und blendet nicht selbst Zelle für Zelle.
func TestWinMotionPop(t *testing.T) {
	g := newGold(t, i18n.DE, 140, 40, true)
	t.Setenv("SSHTERMY_NO_ANIM", "") // newGold schaltet Bewegung ab
	gfx.Enable()
	gfx.SetOff(false)
	old := motionSetting
	motionSetting = motionVoll
	t.Cleanup(func() { motionSetting = old; gfx.SetMotion(0); gfx.Disable() })
	g.a.View()
	if l := gfx.CurrentLayout(); l.PopID != 0 || l.Pop.W != 0 {
		t.Fatalf("ohne Popup gemeldet: %+v", l)
	}
	g.keys("ctrl+space")
	g.a.View()
	l := gfx.CurrentLayout()
	if l.PopID == 0 || l.Pop.W == 0 {
		t.Fatalf("Palette nicht als Popup gemeldet: %+v", l)
	}
	if !g.a.fx.start.IsZero() {
		t.Fatal("Oberfläche blendet selbst, obwohl das Fenster bewegt")
	}
	if gfx.Motion() != 2 {
		t.Fatalf("Stufe nicht gemeldet: %d", gfx.Motion())
	}
	g.keys("esc")
	g.a.View()
	if l := gfx.CurrentLayout(); l.PopID != 0 {
		t.Fatalf("geschlossene Palette noch gemeldet: %+v", l)
	}
	if g.a.fx.ghost != "" {
		t.Fatal("Geisterbild der Palette bleibt")
	}
}
