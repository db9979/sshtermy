package game

import (
	"slices"
	"testing"
)

// TestQuickBar: jede Taste der Leiste ist frei, der Zauber kostet wie über
// das Buch, der Trank kostet den Zug.
func TestQuickBar(t *testing.T) {
	g := classGame(t, "magier", 9)
	h := &g.S.Hero
	h.Inv = append(h.Inv, newItem("heiltrank", 0, 1), newItem("manatrank", 0, 1), newItem("feuerflasche", 0, 1))
	arenaWith(t, g, "wolf", 4, 4)
	used := []string{"f", "C", "a", "z", "w", "W", "i", ".", "5", "space", "tab", "?"}
	bar := g.QuickBar()
	spells, items := 0, 0
	var keys []string
	for _, q := range bar {
		if _, ok := dirs[q.Key]; ok || slices.Contains(used, q.Key) || slices.Contains(keys, q.Key) {
			t.Errorf("Taste %s ist doppelt belegt", q.Key)
		}
		keys = append(keys, q.Key)
		if q.Item != nil {
			items++
		} else {
			spells++
		}
	}
	if spells == 0 || spells > len(QuickKeys) || items < 3 {
		t.Fatalf("%d Zauber, %d Gegenstände", spells, items)
	}
	for _, q := range bar {
		if q.Spell == "" {
			continue
		}
		sp, _ := spellOf(q.Spell)
		if sp.Kind != "bolt" {
			continue
		}
		h.MP = h.MaxMP()
		mp := h.MP
		g.Key(q.Key)
		if h.MP != mp-sp.Cost || h.Active != q.Spell {
			t.Errorf("%s: Mana %d statt %d, auf f liegt %s", q.Spell, h.MP, mp-sp.Cost, h.Active)
		}
		break
	}
	if g.S.Battle == nil {
		return
	}
	h.HP = 1
	n := len(h.Inv)
	for _, q := range g.QuickBar() {
		if q.Item != nil && q.Item.Base == "heiltrank" {
			had := max(1, q.Item.N)
			round := g.S.Battle.Seq
			g.Key(q.Key)
			if len(h.Inv) == n && h.Inv[q.idx].N == had || g.S.Battle != nil && g.S.Battle.Seq == round {
				t.Error("der Trank ist nicht getrunken")
			}
			return
		}
	}
	t.Error("kein Heiltrank in der Leiste")
}
