package game

import "slices"

// Schnellleiste im Kampf: Zauber und Kniffe, danach Tränke und Würfe, jeder
// Platz mit eigener Taste. Sie kostet nicht mehr als der Weg über Buch und
// Gepäck, sie ist nur kürzer.

// QuickKeys: Tasten der Zauber, QuickItemKeys: Tasten der Gegenstände.
var (
	QuickKeys     = []string{"q", "e", "r", "t", "s", "d", "x", "v"}
	QuickItemKeys = []string{"p", "o", "P", "O"}
)

// Quick: ein Platz der Leiste.
type Quick struct {
	Key   string
	Spell string // Kennung des Zaubers
	Item  *Item  // oder ein Gegenstand im Gepäck
	idx   int
	Cool  int    // Runden Pause
	Why   string // leer = geht; sonst cost, cool, rest
}

// QuickBar: was der Held im Kampf bereit hat. Wer mehr Zauber kennt, als
// Plätze da sind, hat die zuletzt gelernten hier und den Rest im Buch.
func (g *Game) QuickBar() []Quick {
	h := &g.S.Hero
	var out []Quick
	var ids []string
	for _, sp := range h.KnownSpells() {
		if sp.InBattle() {
			ids = append(ids, sp.ID)
		}
	}
	if n := len(ids) - len(QuickKeys); n > 0 {
		ids = ids[n:]
	}
	for i, id := range ids {
		sp, _ := spellOf(id)
		q := Quick{Key: QuickKeys[i], Spell: id, Cool: g.SpellCool(id)}
		switch {
		case q.Cool > 0:
			q.Why = "cool"
		case sp.Rest && g.RestLeft(id) > 0:
			q.Why = "rest"
		case !h.CanPay(sp) && !g.free():
			q.Why = "cost"
		}
		out = append(out, q)
	}
	var kinds []string
	for _, kind := range []string{"heal", "mana", "throw"} {
		for i := range h.Inv {
			it := &h.Inv[i]
			u := it.BaseOf().Use
			if u == nil || u.Kind != kind || slices.Contains(kinds, it.Base) || len(kinds) == len(QuickItemKeys) {
				continue
			}
			out = append(out, Quick{Key: QuickItemKeys[len(kinds)], Item: it, idx: i})
			kinds = append(kinds, it.Base)
		}
	}
	return out
}

// quickKey: Taste der Leiste. Ein gewirkter Zauber liegt danach auch auf f.
func (g *Game) quickKey(k string) (ok, changed bool) {
	for _, q := range g.QuickBar() {
		if q.Key != k {
			continue
		}
		if q.Item != nil {
			return true, g.Use(q.idx)
		}
		if g.S.Hero.IsCaster() {
			g.S.Hero.setActive(q.Spell)
		}
		return true, g.Cast(q.Spell)
	}
	return false, false
}
