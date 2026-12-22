package game

import (
	"hash/fnv"
	"math/rand/v2"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Erbtruhe (T): jeder neue Held öffnet eine Truhe und nimmt eins von drei
// passenden Startstücken. In einer Siedlung legt er selbst bis zu drei
// Stücke hinein; jeder spätere Held derselben Welt nimmt sich eins davon.
// Damit niemand mit dem Schwert eines Halbgotts anfängt, trägt man ein
// Erbstück erst ab seiner Stufe, und so lange ist es auch nicht verkäuflich.

// ScrChest: Ansicht der Erbtruhe.
const ScrChest = "chest"

const (
	MaxHeirs  = 3 // Plätze in der Erbtruhe
	NumGifts  = 3 // Startstücke zur Wahl
	giftTries = 24
	giftMin   = 3  // so viel Prozent bringt ein Startstück mindestens …
	giftMax   = 25 // … und höchstens (sonst wären die ersten Stufen geschenkt)
)

// Ereignisse der Erbtruhe.
const (
	EvGift    = "gift"    // Startstück genommen
	EvInherit = "inherit" // Erbstück genommen
	EvBequest = "bequest" // hineingelegt
	EvNeedLvl = "needlvl" // Erbstück: noch nicht stark genug
)

// Heir: ein Stück in der Erbtruhe.
type Heir struct {
	Item Item   `json:"i"`
	From string `json:"f,omitempty"` // Name dessen, der es hineingelegt hat
	Run  string `json:"r,omitempty"` // sein Lauf: eigene Stücke darf er zurücknehmen
}

// heirLevel: ab dieser Stufe trägt ein späterer Held das Stück.
func heirLevel(it Item) int {
	if u, ok := content.Get().Unique(it.Uniq); ok && it.Mythic() {
		return min(max(1, u.Level), MaxLevel) // wächst danach mit dem neuen Träger
	}
	return min(max(1, it.Lvl), MaxLevel)
}

// Locked: Erbstück, für das der Held noch zu schwach ist.
func (h *Hero) Locked(it Item) bool { return it.Need > h.Level }

// GiveChest: der neue Held steht vor der Truhe (einmal je Held).
func (g *Game) GiveChest() {
	h := &g.S.Hero
	if g.NeedsHero() || h.Chest {
		return
	}
	h.Chest = true
	h.addItem(newItem("heiltrank", content.RarCommon, 1))
	h.Gifts = g.rollGifts()
	g.S.UI.Screen, g.S.UI.Sel, g.S.UI.Side = ScrChest, 0, 0
}

// rollGifts: Waffe, Rüstung und Schmuck, höchstens ungewöhnlich und
// passend zur Klasse. Eigener Würfel, damit der Weltwürfel unberührt bleibt.
func (g *Game) rollGifts() []Item {
	f := fnv.New64a()
	f.Write([]byte(g.S.Hero.Run + g.S.Hero.Class))
	r := rand.NewPCG(g.S.Seed.Value(), f.Sum64())
	h := &g.S.Hero
	bases := func(ok func(content.ItemBase) bool) []string {
		var ids []string
		for _, b := range content.Get().Items.Bases {
			if !b.IsUse() && b.Level <= 1 && ok(b) {
				ids = append(ids, b.ID)
			}
		}
		return ids
	}
	worn := func(slots ...int) []string {
		var ids []string
		for _, s := range slots {
			if it := h.Equip[s]; it != nil {
				ids = append(ids, it.Base)
			}
		}
		return ids
	}
	weapon := worn(EqWeapon)
	if len(weapon) == 0 {
		weapon = bases(func(b content.ItemBase) bool { return b.Slot == content.SlotHands })
	}
	armor := worn(EqBody, EqOffhand)
	if len(armor) == 0 {
		armor = bases(func(b content.ItemBase) bool { return b.Slot == content.SlotHead || b.Slot == content.SlotFeet })
	}
	jewel := bases(func(b content.ItemBase) bool { return b.Slot == content.SlotNeck || b.Slot == content.SlotRing })
	var out []Item
	for _, ids := range [][]string{weapon, armor, jewel} {
		if len(ids) == 0 {
			continue
		}
		// bis ein Stück dem Helden wirklich etwas bringt, sonst das beste
		var best Item
		bestV := -1 << 30
		for range giftTries {
			it := newItem(ids[pick(r, len(ids))], content.RarUncommon, 1)
			for range content.Get().Rarity(it.Rar).Affixes {
				it.addAffix(r)
			}
			v, _ := g.Judge(it)
			if v.Total >= giftMin && v.Total <= giftMax {
				best = it
				break
			}
			if v.Total <= giftMax && v.Total > bestV {
				best, bestV = it, v.Total
			}
		}
		if best.Base != "" {
			out = append(out, best)
		}
	}
	return out
}

// ChestRow: eine Zeile der Erbtruhe.
type ChestRow struct {
	Item Item
	Gift bool // Startstück
	Idx  int  // Stelle in Hero.Gifts bzw. World.Heirs
	From string
	Own  bool // selbst hineingelegt
}

// ChestRows: Startstücke zuerst, dann die Erbstücke.
func (g *Game) ChestRows() []ChestRow {
	var out []ChestRow
	for i, it := range g.S.Hero.Gifts {
		out = append(out, ChestRow{Item: it, Gift: true, Idx: i})
	}
	for i, x := range g.S.World.Heirs {
		it := x.Item
		own := x.Run == g.S.Hero.Run
		if !own {
			it = inherited(it)
		}
		out = append(out, ChestRow{Item: it, Idx: i, From: x.From, Own: own})
	}
	return out
}

// inherited: das Stück, wie es der nächste Held bekommt.
func inherited(it Item) Item {
	it.Need = heirLevel(it)
	if it.Mythic() {
		it.Lvl = it.Need
	}
	return it
}

// CanInherit: der Held hat sein Erbstück noch nicht genommen.
func (g *Game) CanInherit() bool { return !g.S.Hero.Inherited }

func (g *Game) takeChest(r ChestRow) {
	h, ui := &g.S.Hero, &g.S.UI
	if !r.Gift && !r.Own && h.Inherited {
		return
	}
	if !h.canTake(r.Item) {
		g.log(EvInvFull, "", "")
		return
	}
	switch {
	case r.Gift:
		h.Gifts = nil // eins von dreien, der Rest zerfällt zu Salz
		g.log(EvGift, r.Item.Key(), "")
	default:
		w := &g.S.World
		w.Heirs = append(w.Heirs[:r.Idx:r.Idx], w.Heirs[r.Idx+1:]...)
		if !r.Own {
			h.Inherited = true
		}
		g.log(EvInherit, r.Item.Key(), r.From)
	}
	h.addItem(r.Item)
	ui.Sel = min(ui.Sel, max(0, len(g.ChestRows())-1))
	if r.Gift {
		ui.Sel = 0
		// gleich anlegen: der erste Kampf soll es schon spüren
		if v, ok := g.Judge(r.Item); ok && v.Total > 0 {
			g.Equip(len(h.Inv) - 1)
		}
	}
}

// bequeath: Stück i aus dem Gepäck in die Truhe legen (nur in Siedlungen).
func (g *Game) bequeath(i int) bool {
	h, w := &g.S.Hero, &g.S.World
	if !g.InSettlement() || i < 0 || i >= len(h.Inv) || h.Inv[i].BaseOf().IsUse() || len(w.Heirs) >= MaxHeirs {
		return false
	}
	it := h.takeOne(i)
	w.Heirs = append(w.Heirs, Heir{Item: it, From: h.Name, Run: h.Run})
	g.log(EvBequest, it.Key(), "")
	g.S.UI.Sel = min(g.S.UI.Sel, max(0, len(h.Inv)-1))
	return true
}

// chestKey: Tasten an der Erbtruhe. Seite 0 = Truhe, 1 = Gepäck.
func (g *Game) chestKey(k string) bool {
	ui := &g.S.UI
	confirm := ui.Confirm
	ui.Confirm = ""
	rows := g.ChestRows()
	n := len(rows)
	if !g.InSettlement() {
		ui.Side = 0
	}
	if ui.Side == 1 {
		n = len(g.S.Hero.Inv)
	}
	switch k {
	case "esc", "q", "T":
		ui.Screen, ui.Sel, ui.Side = "", 0, 0
		return true
	case "up", "k":
		ui.Sel = max(0, ui.Sel-1)
		return true
	case "down", "j":
		ui.Sel = min(max(0, n-1), ui.Sel+1)
		return true
	case "tab", "left", "right", "h", "l":
		if g.InSettlement() {
			ui.Side, ui.Sel = 1-ui.Side, 0
			return true
		}
	case "enter", "space":
		if ui.Sel < 0 || ui.Sel >= n {
			return confirm != ""
		}
		if ui.Side == 1 {
			return g.bequeath(ui.Sel) || confirm != ""
		}
		g.takeChest(rows[ui.Sel])
		return true
	case "x": // altes Erbstück wegwerfen, um Platz zu machen
		if ui.Side == 0 && ui.Sel >= 0 && ui.Sel < n && !rows[ui.Sel].Gift {
			if confirm != "chest" {
				ui.Confirm = "chest"
				return true
			}
			w := &g.S.World
			r := rows[ui.Sel]
			w.Heirs = append(w.Heirs[:r.Idx:r.Idx], w.Heirs[r.Idx+1:]...)
			g.log(EvDrop, r.Item.Key(), "")
			ui.Sel = min(ui.Sel, max(0, n-2))
			return true
		}
	}
	return confirm != ""
}

// lockedNote: Erbstück lässt sich noch nicht nutzen (Protokoll).
func (g *Game) lockedNote(it Item) bool {
	g.log(EvNeedLvl, it.Key(), strconv.Itoa(it.Need))
	return true
}

// sanitizeChest: nach dem Laden.
func (g *Game) sanitizeChest() {
	keep := g.S.World.Heirs[:0:0]
	for _, x := range g.S.World.Heirs {
		if x.Item.valid() && !x.Item.BaseOf().IsUse() && len(keep) < MaxHeirs {
			keep = append(keep, x)
		}
	}
	g.S.World.Heirs = keep
	gifts := g.S.Hero.Gifts[:0:0]
	for _, it := range g.S.Hero.Gifts {
		if it.valid() && len(gifts) < NumGifts {
			gifts = append(gifts, it)
		}
	}
	g.S.Hero.Gifts = gifts
}
