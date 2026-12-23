package ui

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/scene"
	"github.com/db9979/sshtermy/internal/rpg/view"
)

// rpgFind: Spalte und Zeile von s im Bild (Zellen, nicht Bytes).
func rpgFind(a *App, s string) (int, int, bool) {
	for y, l := range strings.Split(ansi.Strip(a.View().Content), "\n") {
		if i := strings.Index(l, s); i >= 0 {
			return ansi.StringWidth(l[:i]), y, true
		}
	}
	return 0, 0, false
}

// rpgRun: Befehle (Schritte eines Weges) abarbeiten wie die Laufzeit.
func rpgRun(a *App, cmd tea.Cmd) {
	for n := 0; cmd != nil && n < 500; n++ {
		msg := cmd()
		if msg == nil {
			return
		}
		_, cmd = a.update(msg)
	}
}

// TestRPGMouse: Knöpfe im Bild drücken ihre Taste, ein Klick auf die Karte
// läuft hin, eine Taste hält den Weg an.
func TestRPGMouse(t *testing.T) {
	a := rpgTestApp(t)
	a.rpgPress(t, "alt+r")
	if a.scr != scrRPG {
		t.Fatal("nicht geöffnet")
	}
	x, y, ok := rpgFind(a, "Held ·  c ")
	if !ok {
		t.Fatal("Knopf c am Heldenkasten fehlt")
	}
	a.mouse(tea.MouseClickMsg{X: x + ansi.StringWidth("Held ·  "), Y: y, Button: tea.MouseLeft})
	if a.rpg.g.S.UI.Screen != game.ScrSheet {
		t.Fatalf("Klick auf c: Bildschirm %q", a.rpg.g.S.UI.Screen)
	}
	x, y, ok = rpgFind(a, "Esc")
	if !ok {
		t.Fatal("Knopf Esc fehlt")
	}
	a.mouse(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	if a.rpg.g.S.UI.Screen != "" {
		t.Fatal("Klick auf Esc schließt den Heldenbogen nicht")
	}
	// Klick auf ein Feld einige Schritte entfernt
	g := a.rpg.g
	hx, hy, ok := rpgFind(a, "@")
	if !ok {
		t.Fatal("Held nicht auf der Karte")
	}
	var to game.Point
	var dx, dy int
	found := false
	for _, d := range [][2]int{{4, 0}, {-4, 0}, {0, 3}, {0, -3}, {3, 2}, {-3, -2}, {3, -2}, {-3, 2}} {
		p := game.Point{X: g.S.Pos.X + d[0], Y: g.S.Pos.Y + d[1]}
		if len(g.Route(p)) > 1 {
			to, dx, dy, found = p, d[0], d[1], true
			break
		}
	}
	if !found {
		t.Fatal("kein erreichbares Feld um den Start")
	}
	cmd := a.mouse(tea.MouseClickMsg{X: hx + dx, Y: hy + dy, Button: tea.MouseLeft})
	if len(a.rpg.walk) == 0 && g.S.Pos != to {
		t.Fatal("Klick plant keinen Weg")
	}
	rpgRun(a, cmd)
	if a.rpg.g.S.Pos != to {
		t.Fatalf("angekommen bei %v statt %v", a.rpg.g.S.Pos, to)
	}
	// Weg und Taste: die Taste hält an
	back := game.Point{X: to.X - dx, Y: to.Y - dy}
	if keys := a.rpg.g.Route(back); len(keys) > 1 {
		a.rpgClickCell("welt", back, false)
		a.rpgPress(t, ".")
		if len(a.rpg.walk) != 0 {
			t.Fatal("Taste hält den Weg nicht an")
		}
	}
}

// TestRPGPoints: freie Punkte stehen als pulsierender Knopf im Heldenkasten,
// ein Klick darauf öffnet die Talente.
func TestRPGPoints(t *testing.T) {
	a := rpgTestApp(t)
	a.rpgPress(t, "alt+r")
	if a.rpg.g.S.Hero.TalentPts == 0 {
		t.Fatal("Testheld ohne Talentpunkte")
	}
	x, y, ok := rpgFind(a, "Talentpunkte frei")
	if !ok {
		t.Fatal("Zeile mit freien Punkten fehlt")
	}
	a.mouse(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	if a.rpg.g.S.UI.Screen != game.ScrTalents {
		t.Fatalf("Klick: Bildschirm %q", a.rpg.g.S.UI.Screen)
	}
	a.rpgPress(t, "esc")
	if motionLevel() == 0 {
		t.Skip("Bewegung aus")
	}
	a.rpg.pulsing = false
	cmd := a.rpgPulseTick()
	if cmd == nil {
		t.Fatal("kein Takt trotz freier Punkte")
	}
	before := a.rpg.pulse
	a.update(rpgPulseMsg{})
	if a.rpg.pulse == before {
		t.Fatal("Phase wechselt nicht")
	}
}

// TestRPGPixelsRaw: im eigenen Fenster bleiben Karte und Pixelbilder echte
// Pixel; das Fenster bekommt sie als unberührte Flächen gemeldet.
func TestRPGPixelsRaw(t *testing.T) {
	a := rpgTestApp(t)
	gfx.Enable()
	gfx.SetOff(false)
	t.Cleanup(func() { gfx.SetOff(false); gfx.Disable() })
	a.rpgPress(t, "alt+r")
	if img := a.View().Content; !strings.ContainsRune(img, 0x10E000) || !gfx.HasScenes() {
		t.Fatal("Gegend ist keine Szene")
	}
	a.rpgPress(t, "m") // die Übersicht ist eine gemalte Karte
	if img := a.View().Content; !strings.ContainsFunc(img, func(r rune) bool { return r > 0x10E000 && r < 0x10E000+gfx.MaxSlots }) || !gfx.HasScenes() {
		t.Fatal("Übersicht ist nicht gemalt")
	}
	if _, _, ok := rpgFind(a, "@"); !ok {
		t.Fatal("der Held fehlt auf der Übersicht")
	}
	gfx.SetOff(true) // ohne Grafik: Zeichen und Halbblöcke
	a.View()
	if gfx.HasScenes() {
		t.Fatal("Szene noch gemeldet, obwohl sie nicht zu sehen ist")
	}
}

// TestRPGTravelClick: in der Übersicht wählt der erste Klick ein Ziel, der
// zweite reist hin.
func TestRPGTravelClick(t *testing.T) {
	a := rpgTestApp(t)
	a.rpgPress(t, "alt+r")
	g := a.rpg.g
	a.rpgPress(t, "p") // Wegmarke am Start
	start := g.S.Pos
	for _, k := range []string{"l", "h", "j", "k"} {
		if a.rpgPress(t, k); g.S.Pos != start {
			break
		}
	}
	from := g.S.Pos
	a.rpgPress(t, "m")
	for i, tg := range g.TravelTargets() {
		if tg.P == from {
			continue
		}
		g.S.UI.Sel = (i + 1) % max(2, len(g.TravelTargets()))
		gr := view.Grid{Plane: "ziele"}
		a.rpgClickTarget(gr, 2, i, false)
		if g.S.UI.Sel != i || g.S.Pos != from {
			t.Fatalf("erster Klick: Auswahl %d statt %d, Ort %v", g.S.UI.Sel, i, g.S.Pos)
		}
		a.rpgClickTarget(gr, 2, i, false)
		if g.S.Pos == from {
			t.Fatal("zweiter Klick reist nicht")
		}
		return
	}
	t.Fatal("kein Ziel in der Liste")
}

// TestRPGMouseOnly: alles geht ohne Tastatur: Zeile wählen, noch einmal
// klicken = Enter, Reiter, Mausrad, Platz an der Figur, Rechtsklick zurück,
// Flucht aus dem Kampf.
func TestRPGMouseOnly(t *testing.T) {
	a := rpgTestApp(t)
	a.w, a.h = 150, 48
	a.rpgPress(t, "alt+r")
	g := a.rpg.g
	click := func(s string, off int) {
		t.Helper()
		x, y, ok := rpgFind(a, s)
		if !ok {
			t.Fatalf("%q nicht im Bild:\n%s", s, ansi.Strip(a.View().Content))
		}
		a.mouse(tea.MouseClickMsg{X: x + off, Y: y, Button: tea.MouseLeft})
	}
	right := func() { a.mouse(tea.MouseClickMsg{X: 40, Y: 20, Button: tea.MouseRight}) }

	click("Inventar", 1) // Beschriftung neben dem Knopf
	if g.S.UI.Screen != game.ScrInv {
		t.Fatalf("Bildschirm %q", g.S.UI.Screen)
	}
	click("Verbrauch", 1)
	if g.S.UI.Filter != game.FilterUse {
		t.Errorf("Reiter: Filter %d", g.S.UI.Filter)
	}
	click("Alle", 1)
	click("Kopf ", 1)
	if g.S.UI.Sel != game.EqHead {
		t.Errorf("Zeile: Auswahl %d", g.S.UI.Sel)
	}
	a.View()
	a.mouse(tea.MouseWheelMsg{X: 5, Y: 40, Button: tea.MouseWheelDown})
	if g.S.UI.Sel != game.EqHead+1 {
		t.Errorf("Mausrad: Auswahl %d", g.S.UI.Sel)
	}
	right()
	if g.S.UI.Screen != "" {
		t.Fatal("Rechtsklick schließt nicht")
	}
	right() // auf der Karte ohne Wirkung
	if a.scr != scrRPG {
		t.Fatal("Rechtsklick verlässt das Spiel")
	}

	// Attribut: erster Klick wählt, zweiter gibt den Punkt aus
	g.S.Hero.AttrPts = 1
	g.S.UI.Screen, g.S.UI.Sel = game.ScrSheet, 0
	before := g.S.Hero.Attr(2)
	click("Konstitution", 2)
	if g.S.UI.Sel != 2 || g.S.Hero.AttrPts != 1 {
		t.Fatalf("erster Klick: Auswahl %d, Punkte %d", g.S.UI.Sel, g.S.Hero.AttrPts)
	}
	click("Konstitution", 2)
	if g.S.Hero.Attr(2) != before+1 {
		t.Error("zweiter Klick gibt den Punkt nicht aus")
	}
	// Talent lernen
	g.S.UI.Screen, g.S.UI.Sel, g.S.UI.Tree = game.ScrTalents, 0, 0
	g.S.Hero.TalentPts, g.S.Hero.Talents = 1, nil
	tr := content.Get().TreeTalents(content.Get().Classes[slices.IndexFunc(content.Get().Classes, func(c content.Class) bool { return c.ID == g.S.Hero.Class })].Trees[1])
	click(tr[0].Name.S(), 1)
	click(tr[0].Name.S(), 1)
	if len(g.S.Hero.Talents) != 1 || g.S.Hero.Talents[0] != tr[0].ID {
		t.Errorf("Talent per Maus: %v", g.S.Hero.Talents)
	}
	g.S.UI.Screen = ""

	// Flucht: jeder Klick ein Schritt zum Rand
	for n := 0; n < 200 && g.S.Battle == nil; n++ {
		g.S.Calm = 0
		k := []string{"l", "h"}[n%2]
		a.rpgGameKey(k)
		if g.S.UI.Screen != "" {
			a.rpgGameKey("esc")
		}
	}
	if g.S.Battle == nil {
		t.Skip("keine Begegnung")
	}
	for n := 0; n < 12 && g.S.Battle != nil; n++ {
		click("fliehen", 1)
	}
	if g.S.Battle != nil {
		t.Error("Flucht per Maus geht nicht")
	}
}

// TestStillSlots: große Bilder bekommen je einen Platz, behalten ihn und
// geben ihn frei; reichen die Plätze nicht, bleibt das Pixelbild.
func TestStillSlots(t *testing.T) {
	gfx.Enable()
	t.Cleanup(gfx.Disable)
	var r rpgStills
	t.Cleanup(r.clear)
	spec := func(i int) scene.StillSpec { return scene.StillSpec{ID: "wolf", Base: [3]uint8{uint8(i)}} }
	r.begin()
	a := r.plate(spec(0), 16, 8)
	r.end()
	if len(a) != 8 {
		t.Fatalf("%d Zeilen", len(a))
	}
	first, _, _ := gfx.GetScene(1)
	r.begin()
	b := r.plate(spec(0), 16, 8)
	r.end()
	if again, _, _ := gfx.GetScene(1); a[0] != b[0] || again != first {
		t.Error("dasselbe Bild hat den Platz gewechselt")
	}
	r.begin()
	n := 0
	for i := range 80 {
		if r.plate(spec(i), 16, 8) != nil {
			n++
		}
	}
	r.end()
	if n != gfx.MaxSlots-1 {
		t.Errorf("%d Plätze vergeben", n)
	}
	r.clear()
	if gfx.HasScenes() {
		t.Error("Plätze nicht geräumt")
	}
}
