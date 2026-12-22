package game

import "strconv"

// Aufstiegsfenster: was eine neue Stufe gebracht hat, vorher und nachher.
// Es öffnet sich, sobald kein anderer Bildschirm mehr offen ist, und der
// Attributpunkt lässt sich gleich dort vergeben.

// ScrRise: Ansicht nach einem Stufenaufstieg.
const ScrRise = "rise"

// Rise: der Aufstieg (mehrere auf einmal werden zusammengefasst).
type Rise struct {
	From, To         int
	HP, MP, SP, Prof [2]int   // vorher, nachher
	Learnt           []string `json:",omitempty"`
}

// climbLevels: Erfahrung geben und alles regeln, was ein Aufstieg bringt.
func (g *Game) climbLevels(xp int64) int {
	h := &g.S.Hero
	r := Rise{From: h.Level, HP: [2]int{h.MaxHP()}, MP: [2]int{h.MaxMP()}, SP: [2]int{h.MaxSP()}, Prof: [2]int{h.prof()}}
	known := len(h.Spells)
	ups := h.GainXP(xp)
	if ups == 0 {
		return 0
	}
	g.log(EvLevel, strconv.Itoa(h.Level), "")
	for range ups {
		g.learnOnLevel()
	}
	if old := g.S.Rise; old != nil { // noch nicht angesehen: zusammen zeigen
		old.Learnt = append(old.Learnt, h.Spells[known:]...)
		r.From, r.HP, r.MP, r.SP, r.Prof, r.Learnt = old.From, old.HP, old.MP, old.SP, old.Prof, old.Learnt
	} else {
		r.Learnt = append(r.Learnt, h.Spells[known:]...)
	}
	r.To = h.Level
	r.HP[1], r.MP[1], r.SP[1], r.Prof[1] = h.MaxHP(), h.MaxMP(), h.MaxSP(), h.prof()
	g.S.Rise = &r
	return ups
}

// showRise: Fenster öffnen, wenn gerade nichts anderes offen ist.
func (g *Game) showRise() {
	if g.S.Rise != nil && g.S.UI.Screen == "" && !g.S.UI.Help && g.S.Battle == nil && g.S.Death == nil && !g.NeedsHero() {
		g.S.UI.Screen, g.S.UI.Sel = ScrRise, 0
		for i := range 6 { // Zeiger auf das wichtigste Attribut der Klasse
			if k := g.S.Hero.KeyAttrs(); len(k) > 0 && AttrIndex(k[0]) == i {
				g.S.UI.Sel = i
			}
		}
	}
}

// riseKey: Tasten im Aufstiegsfenster.
func (g *Game) riseKey(k string) bool {
	ui, h := &g.S.UI, &g.S.Hero
	done := func() bool {
		g.S.Rise, ui.Screen, ui.Sel = nil, "", 0
		return true
	}
	if g.S.Rise == nil {
		return done()
	}
	switch k {
	case "up", "k":
		ui.Sel = (ui.Sel + 5) % 6
	case "down", "j":
		ui.Sel = (ui.Sel + 1) % 6
	case "enter", "space":
		if h.AttrPts > 0 {
			return h.SpendAttr(ui.Sel)
		}
		return done()
	case "t": // Esc führt hierher zurück
		ui.Screen, ui.Sel, ui.Tree = ScrTalents, 0, 0
	case "esc", "q":
		return done()
	default:
		return false
	}
	return true
}
