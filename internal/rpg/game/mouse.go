package game

// Maus: die Ansicht meldet, welche Zeile angeklickt wurde.

const (
	// PickSlot: statt eines Reiters ein Platz im Ausrüstungsdiagramm.
	PickSlot = 100
	// KeyFlee: Klick auf „über den Rand: fliehen“, ein Schritt zum Rand.
	KeyFlee = "flee"
)

// Pick wählt Zeile i auf Reiter tab (tab < 0: Reiter bleibt, i < 0: nur der
// Reiter). again: sie war schon gewählt, der Klick gilt dann wie Enter.
func (g *Game) Pick(tab, i int) (again bool) {
	ui := &g.S.UI
	if ui.Screen == "" {
		if t := g.S.Town; t != nil && t.NPC >= 0 && i >= 0 && i < len(g.TalkOptions()) {
			again, t.Sel = t.Sel == i, i
		}
		return again
	}
	cur := &ui.Side
	switch ui.Screen {
	case ScrInv:
		cur = &ui.Filter
	case ScrTalents:
		cur = &ui.Tree
	}
	if tab == PickSlot { // Platz an der Figur: im Inventar zeigen
		if i < 0 || i >= NumEquip || g.S.Battle != nil {
			return false
		}
		again = ui.Screen == ScrInv && ui.Filter == FilterAll && ui.Sel == i
		ui.Screen, ui.Filter, ui.Sel, ui.Confirm = ScrInv, FilterAll, i, ""
		return again
	}
	if tab >= 0 && *cur != tab {
		*cur, ui.Pick, ui.Confirm = tab, 0, ""
		ui.Sel = max(0, i)
		return false
	}
	if i < 0 {
		return false
	}
	if ui.Sel == i {
		return true
	}
	ui.Sel, ui.Pick, ui.Confirm = i, 0, ""
	return false
}

// At: Feld des Helden auf der gezeigten Ebene.
func (g *Game) At() Point {
	from, _ := g.routeRules(Point{X: -1, Y: -1})
	return from
}

// HereKey: Taste für das Feld unter dem Helden (eintreten, Treppe, sonst
// warten bzw. rasten).
func (g *Game) HereKey() string {
	switch g.Plane() {
	case "gruft":
		switch c := g.S.Crypt; g.CryptAt(c.Pos.X, c.Pos.Y) {
		case CDown:
			return ">"
		case CUp:
			return "<"
		}
	case "welt":
		if g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y) >= 0 || g.AtCamp() || g.SpotAt(g.S.Pos.X, g.S.Pos.Y) >= 0 {
			return "enter"
		}
	}
	return "."
}

// flee: ein Schritt zum nächsten freien Rand, am Rand hinaus.
func (g *Game) flee() bool {
	b := g.S.Battle
	h := b.Units[0].pos()
	var best []string
	try := func(edge, out Point) {
		var keys []string
		if edge != h {
			if keys = g.Route(edge); keys == nil || b.busy(edge.X, edge.Y) {
				return
			}
		}
		keys = append(keys, stepKeys[out])
		if best == nil || len(keys) < len(best) {
			best = keys
		}
	}
	for x := range ArenaW {
		try(Point{X: x}, Point{Y: -1})
		try(Point{X: x, Y: ArenaH - 1}, Point{Y: 1})
	}
	for y := range ArenaH {
		try(Point{Y: y}, Point{X: -1})
		try(Point{X: ArenaW - 1, Y: y}, Point{X: 1})
	}
	if best == nil {
		return false
	}
	return g.battleKey(best[0])
}
