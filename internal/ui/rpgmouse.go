package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/view"
	"github.com/db9979/sshtermy/internal/rpg/world"
	"github.com/db9979/sshtermy/internal/ui/clickzone"
)

// Deimelis mit der Maus: Klick auf ein Feld läuft dorthin (Schritt für
// Schritt, jede Taste hält an), Klick auf einen Gegner greift an bzw.
// zielt, Knöpfe im Bild drücken ihre Taste (view.MarkChips).

// rpgWalkStep: Abstand der Schritte eines Weges.
const rpgWalkStep = 70 * time.Millisecond

type rpgWalkMsg struct{ seq int }

// rpgCellZone: Kartenzeile r klickbar machen (view.Options.Cell).
func (a *App) rpgCellZone(row string, gr view.Grid, r int) string {
	return a.z.Mark(row, clickzone.Action{
		Click: func(tea.Mouse, bool) tea.Cmd { return nil },
		Wheel: func(up bool) tea.Cmd {
			switch {
			case (gr.Plane == view.PlaneEdit || gr.Plane == view.PlaneDig) && a.rpg != nil && a.rpg.edit != nil:
				if up {
					a.rpg.edit.Key("+")
				} else {
					a.rpg.edit.Key("-")
				}
			case a.rpg == nil || a.rpg.g == nil:
			case gr.Plane == "welt":
				k := "-"
				if up {
					k = "+"
				}
				a.rpgGameKey(k)
			case gr.Plane == "kampf": // nächstes Ziel
				a.rpgGameKey("tab")
			default:
				return a.rpgWheel(up)
			}
			return nil
		},
		Cell: func(dx int, double bool) tea.Cmd {
			if gr.Plane == view.PlaneEdit {
				return a.rpgEditClick(gr, dx, r)
			}
			if gr.Plane == view.PlaneDig {
				return a.rpgDigClick(gr, dx, r)
			}
			if gr.Plane == "uebersicht" || gr.Plane == "ziele" {
				return a.rpgClickTarget(gr, dx, r, double)
			}
			if gr.Plane == view.PlaneMini {
				if a.rpg == nil || a.rpg.g == nil || !a.rpg.g.InCrypt() {
					return nil
				}
				p, ok := view.MiniAt(a.rpg.g, gr, dx, r)
				if !ok {
					return nil
				}
				return a.rpgClickCell("gruft", p, double)
			}
			cw, ch := max(1, gr.CW), max(1, gr.CH)
			return a.rpgClickCell(gr.Plane, game.Point{X: gr.X0 + dx/cw, Y: gr.Y0 + r/ch}, double)
		},
	})
}

// rpgPressZone: Text, der beim Klick eine Taste drückt (view.Options.Press).
func (a *App) rpgPressZone(s, key string) string {
	if key == game.KeyFlee {
		return a.z.Click(s, func(tea.Mouse, bool) tea.Cmd {
			if r := a.rpg; r != nil && r.g != nil {
				a.rpgGameKey(key)
			}
			return nil
		})
	}
	return a.keyZone(key, s)
}

// rpgPickZone: Zeile einer Liste (view.Options.Pick). Der erste Klick wählt,
// ein Klick auf die gewählte Zeile wirkt wie Enter.
func (a *App) rpgPickZone(s string, tab, i int) string {
	return a.z.Click(s, func(tea.Mouse, bool) tea.Cmd {
		r := a.rpg
		switch {
		case r == nil, r.daily != nil:
		case r.saga != nil:
		case r.tells != nil:
			if r.tells.Sel == i {
				return a.pressKey("Enter")
			}
			r.tells.Sel = i
		case r.rounds != nil:
			return a.rpgRoundPick(tab, i)
		case r.edit != nil:
			if t := r.trial; t != nil && t.open {
				if tab == view.TrialTab && i >= 0 && i <= len(t.Runs) {
					t.Sel = i
				}
				return nil
			}
			if e := r.edit; e.Plot != nil {
				right := tab == view.PlotFieldTab
				if e.Field != adventure.NoField || !right && tab != view.PlotTab {
					return nil
				}
				if right && e.Plot.Right && e.Plot.Field == i {
					return a.pressKey("Enter")
				}
				e.PlotPick(right, i)
				return nil
			}
			if e := r.edit; e.Shop != nil {
				right := tab == view.ShopFieldTab
				if e.Field != adventure.NoField || !right && tab != view.ShopTab {
					return nil
				}
				if right && e.Shop.Right && e.Shop.Field == i {
					return a.pressKey("Enter")
				}
				e.ShopPick(right, i)
				return nil
			}
			if e := r.edit; e.Dig != nil {
				if e.Field == adventure.NoField {
					e.DigPick(tab == view.DigFloorTab, i)
				}
				return nil
			}
			if tab == view.ToolTab && r.edit.Field == adventure.NoField && i >= 0 && i < adventure.ToolCount {
				r.edit.Tool = adventure.Tool(i)
			}
		case r.forge != nil:
			at := &r.forge.Sel
			if r.forge.Mode != view.ForgeList {
				at = &r.forge.Row
			}
			if *at == i {
				return a.pressKey("Enter")
			}
			*at, r.forge.Confirm = i, false
		case r.worlds != nil:
			if r.worlds.Sel == i {
				return a.pressKey("Enter")
			}
			r.worlds.Sel, r.worlds.Confirm = i, false
		case r.tales != nil:
			t := r.tales
			switch {
			case tab == view.HardTab:
				t.PickHard(i)
			case t.Sel == i:
				return a.pressKey("Enter")
			default:
				t.Sel = i
			}
		case r.create != nil:
			if c := r.create; c.Focus != i {
				c.Focus = i
			} else if i != view.CrName {
				return a.pressKey("→")
			}
		case r.setup != nil:
			if !r.setup.Busy && i >= 0 && i < len(world.Sizes) {
				r.setup.Size = world.Sizes[i]
			}
		case r.halls != nil:
			r.halls.Sel = i
		case r.rewind != nil:
			if r.rewind.Sel == i {
				return a.pressKey("Enter")
			}
			r.rewind.Sel = i
		case r.g != nil:
			r.walk = nil
			if t := r.g.S.Town; t != nil && t.NPC < 0 && r.g.S.UI.Screen == "" {
				return a.rpgVisit(i)
			}
			if r.g.Pick(tab, i) {
				a.rpgGameKey("enter")
			}
		}
		return nil
	})
}

// rpgWheel: Mausrad außerhalb der Karte blättert in Listen.
func (a *App) rpgWheel(up bool) tea.Cmd {
	r := a.rpg
	if r == nil || r.g != nil && r.daily == nil && r.rounds == nil && r.tells == nil && r.saga == nil && r.worlds == nil && r.edit == nil && r.forge == nil && r.halls == nil && r.rewind == nil && r.create == nil && r.setup == nil &&
		r.g.S.UI.Screen == "" && (r.g.S.Town == nil || r.g.S.Town.NPC < 0) {
		return nil // auf der Karte wären ↑/↓ Schritte
	}
	return a.pressKey(wheelKey(up))
}

// rpgBack: Rechtsklick schließt Fenster und Gespräche, auf der Karte nichts.
func (a *App) rpgBack() tea.Cmd {
	r := a.rpg
	if r == nil || r.g != nil && r.daily == nil && r.rounds == nil && r.tells == nil && r.saga == nil && r.worlds == nil && r.edit == nil && r.forge == nil && r.halls == nil && r.rewind == nil && r.create == nil && r.setup == nil &&
		!r.g.S.UI.Help && r.g.S.UI.Screen == "" && (r.g.S.Town == nil || r.g.S.Town.NPC < 0) {
		return nil
	}
	return a.pressKey("Esc")
}

// rpgClickTarget: Klick in der Übersicht. Der erste wählt das Ziel (Zeile
// der Liste bzw. nächster Ort auf der Karte), der zweite reist hin.
func (a *App) rpgClickTarget(gr view.Grid, dx, row int, double bool) tea.Cmd {
	r := a.rpg
	if r == nil || r.g == nil || r.g.S.UI.Screen != game.ScrMap || r.g.S.UI.Help {
		return nil
	}
	ts := r.g.TravelTargets()
	pick := gr.Y0 + row
	if gr.Plane == "uebersicht" {
		x, y := gr.WorldAt(dx, row)
		best := int(3*gr.Scale) + 2 // so nah am Ort muss der Klick liegen
		pick = -1
		for i, t := range ts {
			if d := game.Dist(t.P, game.Point{X: x, Y: y}); d < best {
				pick, best = i, d
			}
		}
	}
	if pick < 0 || pick >= len(ts) {
		return nil
	}
	again := r.g.S.UI.Sel == pick
	r.g.S.UI.Sel = pick
	if again || double {
		a.rpgGameKey("enter")
	}
	return nil
}

// rpgClickCell: Klick auf das Feld p der Ebene plane.
func (a *App) rpgClickCell(plane string, p game.Point, double bool) tea.Cmd {
	r := a.rpg
	if r != nil && a.rpgFinaleSkip() {
		return nil
	}
	if r == nil || r.g == nil || r.g.Plane() != plane || r.g.S.UI.Screen != "" || r.g.S.UI.Help {
		return nil
	}
	g := r.g
	if p == g.At() { // auf den Helden: eintreten, Treppe nehmen oder warten
		a.rpgGameKey(g.HereKey())
		return nil
	}
	if plane == "kampf" {
		b := g.S.Battle
		if i := b.UnitAt(p.X, p.Y); i > 0 {
			hero := game.Point{X: b.Units[0].X, Y: b.Units[0].Y}
			switch {
			case game.Dist(hero, p) <= 1:
				// daneben: zuschlagen (Schritt auf den Gegner)
			case i != b.Target:
				b.Target = i // erster Klick zielt
				return nil
			default:
				a.rpgGameKey("f") // zweiter Klick schießt bzw. wirkt
				return nil
			}
		}
		// im Kampf zählt jeder Schritt: nur einen
		if keys := g.Route(p); len(keys) > 0 {
			a.rpgGameKey(keys[0])
		}
		return nil
	}
	keys := g.Route(p)
	if len(keys) == 0 {
		return nil
	}
	r.walk, r.goal = keys, rpgGoal{}
	if t := g.S.Town; t != nil {
		r.goal = rpgGoal{at: p, house: t.House, left: game.RouteMax}
	}
	r.walkSeq++
	return a.rpgWalkNext()
}

// rpgGoal: Ziel eines Wegs im Ort. Dort laufen Leute umher, deshalb wird der
// Weg nach jedem Schritt neu gesucht.
type rpgGoal struct {
	at    game.Point
	house int
	who   int // Person + 1, 0 = das Feld at
	left  int // höchstens so viele Schritte noch
}

func (q *rpgGoal) keys(g *game.Game) []string {
	t := g.S.Town
	if q.left--; q.left < 0 || t.NPC >= 0 {
		return nil
	}
	if q.who > 0 {
		return g.VisitKeys(q.who - 1)
	}
	if t.House != q.house || t.Note != "" && t.Folk == 0 {
		return nil
	}
	return g.Route(q.at)
}

// rpgVisit: zu Person i des Orts gehen und sie ansprechen.
func (a *App) rpgVisit(i int) tea.Cmd {
	r := a.rpg
	keys := r.g.VisitKeys(i)
	if len(keys) == 0 {
		return nil
	}
	r.walk, r.goal = keys, rpgGoal{who: i + 1, left: game.RouteMax}
	r.walkSeq++
	return a.rpgWalkNext()
}

// rpgStrollStep: Takt, in dem die Leute im Ort weitergehen.
const rpgStrollStep = 900 * time.Millisecond

type rpgStrollMsg struct{}

func (a *App) rpgStrollWanted() bool {
	r := a.rpg
	return r != nil && r.active && a.scr == scrRPG && r.g != nil && r.g.S.Town != nil && r.g.S.Town.House == 0 && r.g.S.UI.Screen == "" &&
		motionLevel() > 0 && !a.blurred && a.lock == nil
}

// rpgStrollTick: Takt starten, wenn nötig (nach jeder Nachricht).
func (a *App) rpgStrollTick() tea.Cmd {
	r := a.rpg
	if r == nil || r.strolling || !a.rpgStrollWanted() {
		return nil
	}
	r.strolling = true
	return tea.Tick(rpgStrollStep, func(time.Time) tea.Msg { return rpgStrollMsg{} })
}

func (a *App) rpgStrollMsg(msg tea.Msg) bool {
	if _, ok := msg.(rpgStrollMsg); !ok {
		return false
	}
	if r := a.rpg; r != nil {
		r.strolling = false
		if a.rpgStrollWanted() && r.g.S.Town.Folk == 0 { // wer gerade redet, bleibt stehen
			r.g.Stroll++
		}
	}
	return true
}

// rpgWalkNext: nächsten Schritt des Weges gehen.
func (a *App) rpgWalkNext() tea.Cmd {
	r := a.rpg
	if r == nil || r.g == nil || len(r.walk) == 0 || !r.active {
		return nil
	}
	g := r.g
	plane, screen := g.Plane(), g.S.UI.Screen
	log := len(g.S.Log)
	k := r.walk[0]
	r.walk = r.walk[1:]
	moved := a.rpgGameKey(k)
	if r.g == nil || !moved || r.g.Plane() != plane || r.g.S.UI.Screen != screen || r.g.S.UI.Confirm != "" || rpgWalkStop(r.g, log) {
		r.walk = nil // Kampf, Ort, Warnung oder etwas Neues: anhalten
		return nil
	}
	if r.g.S.Town != nil {
		r.walk = r.goal.keys(r.g)
	}
	if len(r.walk) == 0 {
		return nil
	}
	seq := r.walkSeq
	return tea.Tick(rpgWalkStep, func(time.Time) tea.Msg { return rpgWalkMsg{seq} })
}

// rpgWalkStop: hält ein neuer Protokolleintrag den Weg an? Bloßes Gehen
// nicht, aber alles, was der Spieler lesen sollte.
func rpgWalkStop(g *game.Game, from int) bool {
	for _, e := range g.S.Log[min(from, len(g.S.Log)):] {
		switch e.Kind {
		case game.EvDusk, game.EvDawn:
		default:
			return true
		}
	}
	return false
}

func (a *App) rpgWalkMsg(msg tea.Msg) (tea.Cmd, bool) {
	m, ok := msg.(rpgWalkMsg)
	if !ok {
		return nil, false
	}
	if r := a.rpg; r == nil || m.seq != r.walkSeq {
		return nil, true // angehalten oder überholt
	}
	return a.rpgWalkNext(), true
}

// rpgPulseStep: Takt, in dem freie Punkte pulsieren.
const rpgPulseStep = 700 * time.Millisecond

type rpgPulseMsg struct{}

// rpgPulseWanted: gibt es etwas, das pulsiert, und ist es zu sehen?
func (a *App) rpgPulseWanted() bool {
	r := a.rpg
	if r == nil || !r.active || a.scr != scrRPG || r.g == nil || r.g.NeedsHero() || motionLevel() == 0 || a.blurred || a.lock != nil {
		return false
	}
	h := &r.g.S.Hero
	return (h.AttrPts > 0 || h.TalentPts > 0) && r.g.S.UI.Screen == "" && r.g.S.Battle == nil
}

// rpgPulseTick: Takt starten, wenn nötig (nach jeder Nachricht).
func (a *App) rpgPulseTick() tea.Cmd {
	r := a.rpg
	if r == nil || r.pulsing || !a.rpgPulseWanted() {
		return nil
	}
	r.pulsing = true
	return tea.Tick(rpgPulseStep, func(time.Time) tea.Msg { return rpgPulseMsg{} })
}

func (a *App) rpgPulseMsg(msg tea.Msg) bool {
	if _, ok := msg.(rpgPulseMsg); !ok {
		return false
	}
	if r := a.rpg; r != nil {
		r.pulsing = false
		r.pulse = !r.pulse && a.rpgPulseWanted()
	}
	return true
}

// rpgFlashStep: so lange blitzen Getroffene auf.
const rpgFlashStep = 260 * time.Millisecond

type rpgFlashMsg struct{}

// rpgFlashTick: Aufblitzen nach kurzer Zeit wieder ausblenden.
func (a *App) rpgFlashTick() tea.Cmd {
	r := a.rpg
	if r == nil || !r.flash || r.flashing {
		return nil
	}
	r.flashing = true
	return tea.Tick(rpgFlashStep, func(time.Time) tea.Msg { return rpgFlashMsg{} })
}

func (a *App) rpgFlashMsg(msg tea.Msg) bool {
	if _, ok := msg.(rpgFlashMsg); !ok {
		return false
	}
	if r := a.rpg; r != nil {
		r.flash, r.flashing = false, false
	}
	return true
}
