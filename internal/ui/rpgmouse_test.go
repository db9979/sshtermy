package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/rpg/game"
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
	a.View()
	l := gfx.CurrentLayout()
	if l == nil || len(l.Raw) == 0 {
		t.Fatal("keine Pixelflächen gemeldet")
	}
	// der Held (Mitte der Karte) liegt in einer Pixelfläche
	hx, hy, ok := rpgFind(a, "@")
	if !ok || !l.IsRaw(hx, hy) {
		t.Fatalf("Karte bei %d/%d nicht als Pixelfläche gemeldet", hx, hy)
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
