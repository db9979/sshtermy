package game

import (
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/dice"
)

// Mythische Gegenstände (Dominik 2026-12-22: „dass sich Looten lohnt und man
// das Beste und Legendärste sammelt“): vierzehn Stücke mit eigener Kraft,
// die mit der Stufe des Helden wachsen. Sie kommen von starken Gegnern, und
// jede Quelle ohne Fund macht den nächsten wahrscheinlicher.

// Chancen je Quelle in Promille.
const (
	mythFoe     = 4
	mythChest   = 15
	mythCrypt   = 25
	mythGuard   = 60
	mythNemesis = 80
	mythLord    = 150
	mythKing    = 600

	mythLvl = 5 // vorher gibt es keine
)

// EvMythic: mythischer Fund. Arg: Gegenstand.
// EvPower: eine mythische Kraft wirkt. Arg: Kraft, Arg2: Wert.
// EvFind: neu im Fundbuch. Arg: Gegenstand.
const (
	EvMythic = "mythic"
	EvPower  = "power"
	EvFind   = "find"
)

// mythRng: eigener Zufall, damit Kampf und übrige Beute gleich bleiben.
func (g *Game) mythRng(salt uint64) *rand.PCG {
	return rand.NewPCG(splitmix(g.S.Seed.Value()^g.S.Turn<<18^uint64(g.S.Minute)<<38^salt), uint64(g.S.Hero.Luck)+0x3717)
}

// mythChance: Promille nach w für die Quelle und dem aufgelaufenen Glück.
func mythChance(w, luck int) int { return min(900, w+w*luck/300) }

// mythic: Wurf auf ein mythisches Stück. Ohne Fund steigt das Glück.
func (g *Game) mythic(w int, salt uint64) (Item, bool) {
	h := &g.S.Hero
	if h.Level < mythLvl {
		return Item{}, false
	}
	r := g.mythRng(salt)
	if pick(r, 1000) >= mythChance(w, h.Luck) {
		h.Luck += w
		return Item{}, false
	}
	h.Luck = 0
	return g.newMythic(r), true
}

// newMythic: ein Stück, das zum Helden passt. Was noch nicht im Fundbuch
// steht, kommt zuerst.
func (g *Game) newMythic(r *rand.PCG) Item {
	h := &g.S.Hero
	var fresh, fit, any []Item
	for _, u := range content.Get().Items.Uniques {
		if !u.Mythic {
			continue
		}
		it := newItem(u.Base, content.RarMythic, max(h.Level, u.Level))
		it.Uniq = u.ID
		any = append(any, it)
		if v, ok := g.Judge(it); ok && v.Attack < -10 {
			continue // Axt für den Magier
		}
		fit = append(fit, it)
		if _, seen := g.S.Finds[u.ID]; !seen {
			fresh = append(fresh, it)
		}
	}
	for _, list := range [][]Item{fresh, fit, any} {
		if len(list) > 0 {
			return list[pick(r, len(list))]
		}
	}
	return Item{}
}

// Mythic: Gegenstand ist mythisch.
func (it Item) Mythic() bool { return it.Rar == content.RarMythic }

// grown: mythische Wirkung v wächst mit der Stufe, in zehn Stufen um den
// Ausgangswert. Was schon in kleinen Schritten viel bringt (Rüstung,
// kritische Treffer …), wächst halb so schnell.
func grown(k string, v, lvl, base int) int {
	per := 10
	switch k {
	case "ac", "crit", "dmg_reduce", "range", "hit", "hit_ranged", "initiative", "sight", "night_sight", "travel":
		per = 20
	}
	return v + v*max(0, lvl-base)/per
}

// Blessed: der Held trägt ein (heiles) Stück mit der mythischen Kraft k.
func (h *Hero) Blessed(k string) bool {
	for _, it := range h.Equip {
		if it != nil && it.Mythic() && !it.Broken() {
			if u, ok := content.Get().Unique(it.Uniq); ok && u.Power == k {
				return true
			}
		}
	}
	return false
}

// leap: Kraft „sprung“, der Treffer auf i springt weiter.
func (g *Game) leap(i, dmg int, el string, r dice.Result, ac int) {
	b := g.S.Battle
	if b == nil || g.leaping || !g.S.Hero.Blessed("sprung") {
		return
	}
	for j := 1; j < len(b.Units); j++ {
		if j != i && b.Units[j].Alive() && Dist(b.Units[i].pos(), b.Units[j].pos()) <= 3 {
			g.leaping = true
			g.log(EvPower, "sprung", "")
			g.damageUnit(j, max(1, dmg/2), el, r, ac)
			g.leaping = false
			return
		}
	}
}

// free: Kraft „quell“, jeder dritte Zauber im Kampf kostet nichts.
func (g *Game) free() bool {
	b := g.S.Battle
	return b != nil && b.Casts%3 == 2 && g.S.Hero.Blessed("quell")
}

// keepsakes: nach jeder Eingabe. Mythisches wächst mit dem Helden, und
// Besonderes kommt ins Fundbuch, sobald man weiß, was es ist.
func (g *Game) keepsakes() {
	if g.NeedsHero() {
		return
	}
	g.meetBeasts()
	h := &g.S.Hero
	see := func(it *Item) {
		if it == nil || it.Uniq == "" || it.Unknown {
			return
		}
		if it.Mythic() && it.Lvl < h.Level {
			it.Lvl = h.Level
		}
		if _, ok := g.S.Finds[it.Uniq]; ok {
			return
		}
		if g.S.Finds == nil {
			g.S.Finds = map[string]Find{}
		}
		g.S.Finds[it.Uniq] = Find{Hero: h.Name, Day: g.Day(), Lvl: h.Level}
		g.log(EvFind, it.Key(), "")
	}
	for _, it := range h.Equip {
		see(it)
	}
	for i := range h.Inv {
		see(&h.Inv[i])
	}
	g.trophies()
}

// Find: Eintrag im Fundbuch. Er bleibt über den Tod des Helden hinaus.
type Find struct {
	Hero string `json:"h,omitempty"`
	Day  int    `json:"d,omitempty"`
	Lvl  int    `json:"l,omitempty"`
	N    int    `json:"n,omitempty"` // Bestiarium: Siege
}

// KeepFinds: das Fundbuch einer früheren Welt kommt mit in die neue.
func (g *Game) KeepFinds(old map[string]Find) {
	for id, f := range old {
		if content.IsOwn(id) || content.IsOwn(strings.TrimPrefix(id, beastPrefix)) {
			continue // gehört nur in seine Welt
		}
		if _, ok := content.Get().Unique(id); !ok && !isWord(id) && !isBeast(id) && !isDish(id) && !isTrophy(id) && !isDay(id) {
			continue
		}
		if g.S.Finds == nil {
			g.S.Finds = map[string]Find{}
		}
		if have, ok := g.S.Finds[id]; !ok || f.N > have.N {
			g.S.Finds[id] = f
		}
	}
}

// VaultRow: ein Fach der Vitrine.
type VaultRow struct {
	Unique content.Unique
	Find   Find
	Found  bool
}

// Vault: alle besonderen Stücke, Mythisches zuerst, dann Einzigartige, dann Sets.
func (g *Game) Vault() []VaultRow {
	var myth, uniq, set []VaultRow
	all := content.Get().Items.Uniques
	if m := g.S.Module; m != nil {
		all = slices.Clone(all)
		for _, r := range m.Relics {
			all = append(all, r.Unique())
		}
	}
	for _, u := range all {
		f, ok := g.S.Finds[u.ID]
		row := VaultRow{u, f, ok}
		switch {
		case u.Mythic:
			myth = append(myth, row)
		case u.Set != "":
			set = append(set, row)
		default:
			uniq = append(uniq, row)
		}
	}
	return append(append(myth, uniq...), set...)
}

// VaultCols: Fächer je Reihe (die Ansicht stellt genauso viele dar).
const VaultCols = 5

// vaultKey: Tasten in der Vitrine.
func (g *Game) vaultKey(k string) bool { return g.gridKey(k, "F", len(g.Vault())) }

// gridKey: Tasten eines Regals mit n Fächern, open schließt es auch.
func (g *Game) gridKey(k, open string, n int) bool { return g.colsKey(k, open, n, VaultCols) }

// colsKey: Raster mit cols Fächern je Reihe.
func (g *Game) colsKey(k, open string, n, cols int) bool {
	ui := &g.S.UI
	switch k {
	case "esc", "q", open:
		ui.Screen = ""
	case "left", "h":
		ui.Sel = max(0, ui.Sel-1)
	case "right", "l":
		ui.Sel = min(n-1, ui.Sel+1)
	case "up", "k":
		if ui.Sel >= cols {
			ui.Sel -= cols
		}
	case "down", "j":
		ui.Sel = min(n-1, ui.Sel+cols)
	default:
		return false
	}
	return true
}
