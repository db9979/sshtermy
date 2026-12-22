package game

import (
	"slices"
	"strings"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Runenworte: stecken in allen Sockeln eines Stücks genau die richtigen
// Steine in der richtigen Reihenfolge, wirkt zusätzlich ein Wort. Bekannte
// Worte stehen auf der Werkbank; Tafeln in den Grüften und eigenes Probieren
// verraten neue. Sie bleiben über alle Helden erhalten (Fundbuch).
//
// Kräfte: der Schmied zieht aus einem Stück die stärkste Kraft (das Stück
// ist danach hin) und prägt sie einem anderen ein, je Stück einmal.

// EvWord: Runenwort geformt, Arg: Wort, Arg2: Gegenstand.
// EvWordHint: Tafel gefunden, Arg: Wort.
// EvExtract: Kraft gezogen, Arg: Gegenstand. EvImprint: eingeprägt, Arg: Gegenstand.
const (
	EvWord     = "word"
	EvWordHint = "word_hint"
	EvExtract  = "extract"
	EvImprint  = "imprint"

	wordPrefix = "wort:"
)

func isWord(id string) bool {
	w, ok := strings.CutPrefix(id, wordPrefix)
	if !ok {
		return false
	}
	_, ok = content.Get().Word(w)
	return ok
}

// WordFits: passt das Wort in diesen Grundgegenstand?
func WordFits(w content.Word, b content.ItemBase) bool {
	return content.GemGroup(b.Slot) == w.Group && MaxSockets(b) >= len(w.Gems)
}

// Word: Runenwort dieses Gegenstands und seine Güte (1 bis 3).
func (it Item) Word() (content.Word, int, bool) {
	if it.Sock < 2 || len(it.Gems) != it.Sock {
		return content.Word{}, 0, false
	}
	for _, w := range content.Get().Craft.Words {
		if len(w.Gems) != len(it.Gems) || w.Group != content.GemGroup(it.BaseOf().Slot) {
			continue
		}
		grade := content.GemGrades
		for i, id := range it.Gems {
			gm, n, ok := content.Get().GemOf(id)
			if !ok || gm.ID != w.Gems[i] {
				grade = 0
				break
			}
			grade = min(grade, n)
		}
		if grade > 0 {
			return w, grade, true
		}
	}
	return content.Word{}, 0, false
}

func (it Item) wordEffect(k string) int {
	if w, grade, ok := it.Word(); ok && w.Effects[k] != nil {
		return w.Effects[k][grade-1]
	}
	return 0
}

func wordKeys(w content.Word) []string {
	keys := make([]string, 0, len(w.Effects))
	for k := range w.Effects {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// KnowsWord: Runenwort bekannt?
func (g *Game) KnowsWord(id string) bool {
	_, ok := g.S.Finds[wordPrefix+id]
	return ok
}

// learnWord: false, wenn schon bekannt.
func (g *Game) learnWord(id string) bool {
	if g.KnowsWord(id) {
		return false
	}
	if g.S.Finds == nil {
		g.S.Finds = map[string]Find{}
	}
	g.S.Finds[wordPrefix+id] = Find{Hero: g.S.Hero.Name, Day: g.Day(), Lvl: g.S.Hero.Level}
	return true
}

// formWord: nach dem Einsetzen eines Steins.
func (g *Game) formWord(it *Item) {
	if w, _, ok := it.Word(); ok {
		g.learnWord(w.ID)
		g.log(EvWord, w.ID, it.Key())
	}
}

// findWord: in jeder dritten Gruft-Truhe liegt eine Tafel mit einem Wort.
func (g *Game) findWord() {
	r := g.leadRng(0x71)
	var pool []content.Word
	for _, w := range content.Get().Craft.Words {
		if !g.KnowsWord(w.ID) {
			pool = append(pool, w)
		}
	}
	if len(pool) == 0 || pick(r, 3) != 0 {
		return
	}
	w := pool[pick(r, len(pool))]
	g.learnWord(w.ID)
	g.log(EvWordHint, w.ID, "")
}

// ---------------------------------------------------------------- Kräfte

// Vial: Fläschchen mit einer herausgezogenen Kraft.
type Vial struct {
	Aff Aff `json:"a"`
	Lvl int `json:"l"`
}

// bestAff: die stärkste Kraft eines Stücks, gemessen an ihren Stufen.
func (it *Item) bestAff() (Aff, bool) {
	if it.Unknown || it.Uniq != "" || it.Rar < content.RarRare {
		return Aff{}, false
	}
	best, score := Aff{}, -1.0
	for _, a := range it.Aff {
		x, ok := content.Get().Affix(a.ID)
		if !ok || len(x.Tiers) == 0 {
			continue
		}
		if s := float64(a.V) / float64(max(1, x.Tiers[0][2])); s > score {
			best, score = a, s
		}
	}
	return best, score >= 0
}

// BestAff: welche Kraft der Schmied aus dem Stück ziehen würde.
func (it Item) BestAff() (Aff, bool) { return it.bestAff() }

// wears: trägt der Held genau dieses Stück?
func (h *Hero) wears(it *Item) bool { return slices.Contains(h.Equip[:], it) }

// canImprint: nimmt das Stück die Kraft im Fläschchen an? Eine Kraft
// derselben Gruppe wird ersetzt.
func (h *Hero) canImprint(it *Item) bool {
	if h.Vial == nil || it.Imp || it.Unknown || it.Mythic() || it.BaseOf().IsUse() {
		return false
	}
	x, ok := content.Get().Affix(h.Vial.Aff.ID)
	return ok && x.Fits(it.BaseOf().Slot)
}

// Extract: Kraft herausziehen, das Stück zerfällt.
func (g *Game) Extract(it *Item) bool {
	if why := g.ServiceBlock("ziehen", it); why != "" {
		g.log(EvCraftNo, why, "ziehen")
		return true
	}
	h := &g.S.Hero
	i := -1
	for k := range h.Inv {
		if &h.Inv[k] == it {
			i = k
		}
	}
	a, ok := it.bestAff()
	if i < 0 || !ok || !g.service("ziehen") {
		return true
	}
	old := *it
	for _, gm := range old.Gems {
		h.addMat(gm, 1)
	}
	h.Vial = &Vial{Aff: a, Lvl: old.Lvl}
	h.Inv = slices.Delete(h.Inv, i, i+1)
	g.S.UI.Sel = max(0, min(g.S.UI.Sel, len(g.GearRows())-1))
	g.log(EvExtract, old.Key(), "")
	return true
}

// Imprint: Kraft einprägen, das Fläschchen ist danach leer.
func (g *Game) Imprint(it *Item) bool {
	if why := g.ServiceBlock("praegen", it); why != "" {
		g.log(EvCraftNo, why, "praegen")
		return true
	}
	if !g.service("praegen") {
		return true
	}
	h := &g.S.Hero
	c := content.Get()
	x, _ := c.Affix(h.Vial.Aff.ID)
	it.Aff = slices.DeleteFunc(slices.Clone(it.Aff), func(a Aff) bool {
		o, _ := c.Affix(a.ID)
		return o.Group == x.Group
	})
	it.Aff = append(it.Aff, h.Vial.Aff)
	it.Imp, h.Vial = true, nil
	h.Stats.Crafted++
	g.clampPools()
	g.log(EvImprint, it.Key(), "")
	return true
}

// sanitizeVial: nach dem Laden.
func (h *Hero) sanitizeVial() {
	if h.Vial == nil {
		return
	}
	if _, ok := content.Get().Affix(h.Vial.Aff.ID); !ok {
		h.Vial = nil
	}
}
