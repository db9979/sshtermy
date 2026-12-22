package game

import (
	"slices"
	"strconv"
)

// Schnellreise und Wegmarken: in der Übersicht (m) ein entdecktes Ziel
// wählen, Enter reist hin. Die Reise ist ehrliches Gehen im Zeitraffer:
// gleiche Zeit, gleiche Begegnungen, sie hält bei allem, was man lesen
// sollte. Wegmarken (n) merken sich ein Feld und sind ebenfalls Ziele.

const (
	EvTravel   = "travel"    // Arg: Ziel, Arg2: Felder
	EvTravelNo = "travel_no" // Arg: Ziel (kein bekannter Weg)
	EvPin      = "pin"       // Arg: Nummer
	EvUnpin    = "unpin"     // Arg: Nummer
	EvPinFull  = "pin_full"  // Arg: MaxPins
)

// MaxPins: so viele Wegmarken merkt sich ein Held.
const MaxPins = 12

// travelMax: längster Weg einer Reise (Felder).
const travelMax = 4000

// Pin: Wegmarke auf der Weltkarte.
type Pin struct {
	X   int `json:"x"`
	Y   int `json:"y"`
	N   int `json:"n"`   // Nummer, bleibt beim Löschen anderer
	Day int `json:"day"` // gesetzt am Tag
}

// Target: Reiseziel in der Übersicht.
type Target struct {
	P     Point
	Place int    // Ort (Index) oder -1 bei einer Wegmarke
	Pin   int    // Nummer der Wegmarke (0 bei Orten)
	Dist  int    // Luftlinie in Feldern
	Spot  string // „Wo:Art“ einer Stelle oder des Lagers (station.go), sonst leer
}

// TravelTargets: entdeckte Orte nach Entfernung, dann die Wegmarken, das
// Lager und besondere Stellen.
func (g *Game) TravelTargets() []Target {
	var out []Target
	if g.Deep() {
		return nil // ringsum nur Nebel
	}
	for _, i := range g.S.World.Found {
		pl := g.W.Places[i]
		p := Point{X: pl.X, Y: pl.Y}
		if p == g.S.Pos {
			continue
		}
		out = append(out, Target{P: p, Place: i, Dist: Dist(p, g.S.Pos)})
	}
	slices.SortStableFunc(out, func(a, b Target) int {
		if a.Dist != b.Dist {
			return a.Dist - b.Dist
		}
		return a.Place - b.Place
	})
	for _, pn := range g.S.World.Pins {
		p := Point{X: pn.X, Y: pn.Y}
		if p == g.S.Pos {
			continue
		}
		out = append(out, Target{P: p, Place: -1, Pin: pn.N, Dist: Dist(p, g.S.Pos)})
	}
	if c := g.S.Hero.Camp; c != nil && c.at() != g.S.Pos {
		out = append(out, Target{P: c.at(), Place: -1, Spot: AtCamp + ":" + StFire, Dist: Dist(c.at(), g.S.Pos)})
	}
	for _, s := range g.Spots() {
		if s.Grand && s.P != g.S.Pos && g.Seen(s.P.X, s.P.Y) {
			out = append(out, Target{P: s.P, Place: -1, Spot: AtGrand + ":" + s.Kind, Dist: Dist(s.P, g.S.Pos)})
		}
	}
	return out
}

// PinAt: Wegmarke auf Feld p (Nummer, 0 = keine).
func (g *Game) PinAt(x, y int) int {
	for _, pn := range g.S.World.Pins {
		if pn.X == x && pn.Y == y {
			return pn.N
		}
	}
	return 0
}

// TogglePin: Wegmarke auf dem Feld des Helden setzen bzw. entfernen.
func (g *Game) TogglePin() bool {
	if g.Plane() != "welt" || g.NeedsHero() {
		return false
	}
	w := &g.S.World
	for i, pn := range w.Pins {
		if pn.X == g.S.Pos.X && pn.Y == g.S.Pos.Y {
			w.Pins = slices.Delete(w.Pins, i, i+1)
			g.log(EvUnpin, strconv.Itoa(pn.N), "")
			return true
		}
	}
	if len(w.Pins) >= MaxPins {
		g.log(EvPinFull, strconv.Itoa(MaxPins), "")
		return true
	}
	n := 1
	for slices.ContainsFunc(w.Pins, func(p Pin) bool { return p.N == n }) {
		n++
	}
	w.Pins = append(w.Pins, Pin{X: g.S.Pos.X, Y: g.S.Pos.Y, N: n, Day: g.Day()})
	g.log(EvPin, strconv.Itoa(n), "")
	return true
}

// TravelPlan: Weg und Minuten zum Ziel t (nil: kein bekannter Weg).
func (g *Game) TravelPlan(t Target) ([]string, int) {
	keys := g.route(t.P, travelMax)
	if len(keys) == 0 {
		return nil, 0
	}
	p, mins := g.S.Pos, 0
	for _, k := range keys {
		p = Point{X: p.X + dirs[k].X, Y: p.Y + dirs[k].Y}
		mins += g.StepCost(g.W.At(p.X, p.Y).Biome)
	}
	return keys, mins
}

// TargetName: Name eines Reiseziels (Ort bzw. „Wegmarke n“ als Arg).
func (g *Game) targetArg(t Target) string {
	if t.Place >= 0 {
		return g.W.Places[t.Place].Name
	}
	if t.Spot != "" {
		return "@" + t.Spot
	}
	return "#" + strconv.Itoa(t.Pin)
}

// travelGoes: Protokolleinträge, die eine Reise nicht anhalten.
var travelGoes = map[string]bool{
	EvDusk: true, EvDawn: true, EvOverload: true, EvArrive: true, EvXP: true,
	EvDiscover: true, EvChest: true, EvGather: true, EvTravel: true, EvSeason: true, EvFodder: true, EvTrophy: true, EvStone: true, EvPalSay: true, EvSpotSee: true,
}

// Travel: zum Ziel t reisen. Hält bei Kampf, Warnung, Tod, Ortsplan oder
// jedem Eintrag, der nicht in travelGoes steht.
func (g *Game) Travel(t Target) bool {
	if g.Plane() != "welt" || g.NeedsHero() {
		return false
	}
	g.S.UI.Screen = ""
	keys, _ := g.TravelPlan(t)
	if keys == nil {
		g.log(EvTravelNo, g.targetArg(t), "")
		return true
	}
	g.log(EvTravel, g.targetArg(t), strconv.Itoa(len(keys)))
	for _, k := range keys {
		from := len(g.S.Log)
		g.step(dirs[k], false)
		if g.S.Battle != nil || g.S.UI.Confirm != "" || g.S.Town != nil || g.S.UI.Screen != "" || g.NeedsHero() || g.S.Death != nil {
			return true
		}
		for _, e := range g.S.Log[min(from, len(g.S.Log)):] {
			if !travelGoes[e.Kind] && !(e.Kind == EvZone && e.Arg != "3") {
				return true
			}
		}
	}
	return true
}

// Danger: Gefahr eines Gegners der Stufe level für den Helden:
// 0 leicht, 1 ebenbürtig, 2 gefährlich, 3 tödlich. Herren zählen zwei
// Stufen mehr.
func (g *Game) Danger(level int, boss bool) int {
	d := level - g.S.Hero.Level
	if boss {
		d += 2
	}
	switch {
	case d <= -2:
		return 0
	case d <= 0:
		return 1
	case d <= 2:
		return 2
	}
	return 3
}
