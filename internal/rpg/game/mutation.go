package game

import (
	"slices"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Mutationen: Wer einen Herrn erschlägt, atmet sein Salz. Drei Veränderungen
// stehen zur Wahl, jede mit Gewinn und Preis und für immer am Körper zu sehen.
// Wer ablehnt, bekommt reines Salz. Priester können die jüngste austreiben.

const (
	ScrMut    = "mutate"
	MaxMuts   = 3
	MutLate   = 7 // ab dieser Stufe gilt der zweite Wert
	EvMutate  = "mutate"
	EvMutWait = "mut_wait" // eine Wahl steht an
	EvMutNo   = "mut_no"   // Arg: Salz
	EvMutCure = "mut_cure" // Arg: Mutation, Arg2: Salz

	mutConfirm = "mutate"
)

// MutEffect: Wirkung k einer Mutation auf Stufe lvl.
func MutEffect(m content.Mutation, k string, lvl int) int {
	i := 0
	if lvl >= MutLate {
		i = 1
	}
	return m.Plus[k][i] + m.Minus[k][i]
}

func (h *Hero) mutEffect(k string) int {
	n := 0
	for _, id := range h.Muts {
		if m, ok := content.Get().Mutation(id); ok {
			n += MutEffect(m, k, h.Level)
		}
	}
	return n
}

// fitsHero: lohnt die Mutation für diesen Helden überhaupt?
func (h *Hero) fitsHero(m content.Mutation) bool {
	if slices.Contains(h.Muts, m.ID) {
		return false
	}
	_, spell := m.Plus["spell_dmg"]
	_, dmg := m.Plus["dmg"]
	return !spell || dmg || h.MaxMP() > 0
}

// offerMutation: nach dem Tod eines Herrn.
func (g *Game) offerMutation() {
	h := &g.S.Hero
	if len(h.Muts) >= MaxMuts || len(h.MutOffer) > 0 {
		return
	}
	r := g.leadRng(0x307a)
	var pool []string
	for _, m := range content.Get().Mutations {
		if h.fitsHero(m) {
			pool = append(pool, m.ID)
		}
	}
	for len(h.MutOffer) < 3 && len(pool) > 0 {
		i := pick(r, len(pool))
		h.MutOffer = append(h.MutOffer, pool[i])
		pool = slices.Delete(pool, i, i+1)
	}
	if len(h.MutOffer) > 0 {
		g.log(EvMutWait, "", "")
	}
}

// PureSalt: Lohn fürs Ablehnen.
func (g *Game) PureSalt() int { return 30 + 15*g.S.Hero.Level }

// CureCost: Preis des Priesters.
func (g *Game) CureCost() int { return 60 + 30*g.S.Hero.Level }

// mutKey: Wahl zwischen den Angeboten, letzte Zeile lehnt ab. Endgültig ist
// sie erst beim zweiten Enter; Esc verschiebt sie.
func (g *Game) mutKey(k string) bool {
	ui, h := &g.S.UI, &g.S.Hero
	confirm := ui.Confirm
	ui.Confirm = ""
	n := len(h.MutOffer)
	if n == 0 {
		ui.Screen = ""
		return true
	}
	switch k {
	case "enter", "space":
		if confirm != mutConfirm {
			ui.Confirm = mutConfirm
			return true
		}
		if ui.Sel >= n {
			v := g.PureSalt()
			h.Salt += v
			g.log(EvMutNo, strconv.Itoa(v), "")
		} else {
			id := h.MutOffer[max(0, ui.Sel)]
			h.Muts = append(h.Muts, id)
			g.log(EvMutate, id, "")
			g.clampPools()
		}
		h.MutOffer = nil
		ui.Screen = ""
		return true
	}
	return g.listKey(k, "M", n+1) || confirm != ""
}

// cureMutation: der Priester treibt die jüngste aus.
func (g *Game) cureMutation(pay func(int) bool) {
	h := &g.S.Hero
	n := len(h.Muts)
	if n == 0 {
		g.say("none")
		return
	}
	cost := g.CureCost()
	if !pay(cost) {
		return
	}
	id := h.Muts[n-1]
	h.Muts = h.Muts[:n-1]
	g.clampPools()
	g.log(EvMutCure, id, strconv.Itoa(cost))
	g.say("cure", id)
}

func (g *Game) sanitizeMutations() {
	h := &g.S.Hero
	good := func(ids []string, not []string, n int) []string {
		var out []string
		for _, id := range ids {
			if _, ok := content.Get().Mutation(id); ok && !slices.Contains(out, id) && !slices.Contains(not, id) && len(out) < n {
				out = append(out, id)
			}
		}
		return out
	}
	h.Muts = good(h.Muts, nil, MaxMuts)
	h.MutOffer = good(h.MutOffer, h.Muts, 3)
}
