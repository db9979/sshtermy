package game

import (
	"math/rand/v2"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/dice"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Händler in Dörfern und Städten (e auf dem Ort). Die Ware wechselt jede
// Woche und hängt nur vom Seed, dem Ort und der Woche ab. Charisma macht
// die Preise; Feilschen (f) gelingt oder verärgert, einmal am Tag.

// Shop: Händler, bei dem der Held gerade ist (bzw. zuletzt war).
type Shop struct {
	Place   int    `json:"place"`
	Week    int    `json:"week"`
	Stock   []Item `json:"stock,omitempty"`
	Deal    int    `json:"deal,omitempty"`     // Prozent nach dem Feilschen (+ billiger, − teurer)
	DealDay int    `json:"deal_day,omitempty"` // Tag des letzten Feilschens
}

// Feilschen: Schwierigkeit und Wirkung.
const (
	HaggleDC = 13
	haggle   = 10
)

// ShopHere: Händler am Standort (−1: keiner).
func (g *Game) ShopHere() int {
	i := g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y)
	if i < 0 {
		return -1
	}
	if k := g.W.Places[i].Kind; k != world.Village && k != world.Town {
		return -1
	}
	return i
}

// openShop: e im Dorf oder in der Stadt.
func (g *Game) openShop() bool {
	i := g.ShopHere()
	if i < 0 {
		g.log(EvNoShop, "", "")
		return true
	}
	if g.silent(i) {
		return true
	}
	if g.Shunned(i) {
		g.log(EvShunned, g.PlaceFaction(i), "")
		return true
	}
	week := (g.Day() - 1) / 7
	if s := g.S.Shop; s == nil || s.Place != i || s.Week != week {
		g.S.Shop = &Shop{Place: i, Week: week, Stock: g.stock(i, week)}
	}
	g.S.UI.Screen, g.S.UI.Sel, g.S.UI.Side, g.S.UI.Confirm = ScrShop, 0, 0, ""
	return true
}

// stock: Ware eines Händlers in einer Woche (fest aus Seed, Ort und Woche).
func (g *Game) stock(place, week int) []Item {
	r := rand.NewPCG(splitmix(g.S.Seed.Value()^uint64(place)<<24^uint64(week)), 0x5a17)
	n, uses := 6, 3
	if g.W.Places[place].Kind == world.Town {
		n, uses = 10, 4
	}
	lvl := g.S.Hero.Level
	var out []Item
	for range n {
		out = append(out, rollItem(r, lvl+pick(r, 2), 0, content.RarRare))
	}
	for range 1 + pick(r, 2) {
		out = append(out, scrollItem(r, lvl+1, false, g.S.Hero.Class))
	}
	if g.W.Places[place].Kind == world.Town {
		out = append(out, scrollItem(r, lvl+2, true, g.S.Hero.Class))
	}
	for _, id := range []string{"heiltrank", "manatrank", "rolle_erkennen", "wetzstein", "feuerflasche", "grosser_heiltrank", "eisphiole"}[:uses+min(lvl/5, 3)] {
		it := newItem(id, 0, lvl)
		it.N = 5
		out = append(out, it)
	}
	return out
}

func (g *Game) deal() int {
	if s := g.S.Shop; s != nil && s.DealDay == g.Day() {
		return s.Deal
	}
	return 0
}

// BuyPrice: Preis beim Händler für ein Stück.
func (g *Game) BuyPrice(it Item) int {
	it.N = 1
	return max(1, g.dearer(it.Value()*(115-4*g.S.Hero.mod("cha")-g.S.Hero.Effect("barter")-g.deal()-g.repDeal())/100))
}

// talk: Bonus auf Proben mit Worten.
func (h *Hero) talk() int { return h.mod("cha") + h.Effect("all_checks") }

// SellPrice: was der Händler für ein Stück zahlt.
func (g *Game) SellPrice(it Item) int {
	it.N = 1
	return max(1, it.Value()*(35+3*g.S.Hero.mod("cha")+g.S.Hero.Effect("barter")+(g.deal()+g.repDeal())/2)/100)
}

// RepairCost: Salz, um alles Angelegte und das Gepäck heil zu machen.
func (g *Game) RepairCost() int {
	t := 0
	each := func(it *Item) {
		if it.MaxDur > 0 && it.Dur < it.MaxDur {
			t += max(1, (it.MaxDur-it.Dur)*it.Value()/(it.MaxDur*4))
		}
	}
	for _, it := range g.S.Hero.Equip {
		if it != nil {
			each(it)
		}
	}
	for i := range g.S.Hero.Inv {
		each(&g.S.Hero.Inv[i])
	}
	return t
}

// IdentifyCost: Salz je unbekanntem Gegenstand.
const IdentifyCost = 15

// Unknowns: Zahl der unbekannten Gegenstände.
func (g *Game) Unknowns() int {
	n := 0
	for _, it := range g.S.Hero.Equip {
		if it != nil && it.Unknown {
			n++
		}
	}
	for _, it := range g.S.Hero.Inv {
		if it.Unknown {
			n++
		}
	}
	return n
}

// HaggleChance: Chance beim Feilschen in Prozent (−1: heute schon versucht).
func (g *Game) HaggleChance() int {
	if s := g.S.Shop; s != nil && s.DealDay == g.Day() {
		return -1
	}
	return dice.Chance(g.S.Hero.talk()+g.S.Hero.Effect("haggle"), HaggleDC, dice.Plain)
}

// shopKey: Tasten beim Händler. Seite 0 = Ware, 1 = eigenes Gepäck,
// 2 = Rückkauf.
func (g *Game) shopKey(k string) bool {
	ui := &g.S.UI
	s := g.S.Shop
	h := &g.S.Hero
	if s == nil || g.ShopHere() != s.Place {
		ui.Screen = ""
		return true
	}
	n := len(s.Stock)
	switch ui.Side {
	case 1:
		n = len(h.Inv)
	case 2:
		back, _ := g.SoldHere()
		n = len(back)
	}
	switch k {
	case "esc", "q", "e":
		ui.Screen, ui.Sel = "", 0
		return true
	case "tab": // Ware, Gepäck, Rückkauf
		ui.Side, ui.Sel = (ui.Side+1)%3, 0
		return true
	case "left", "right", "h", "l":
		if ui.Side == 1 { // links Ware oder Rückkauf, rechts das Gepäck
			ui.Side = 0
		} else {
			ui.Side = 1
		}
		ui.Sel = 0
		return true
	case "z":
		ui.Side, ui.Sel = 2, 0
		return true
	case "up", "k":
		ui.Sel = max(0, ui.Sel-1)
		return true
	case "down", "j":
		ui.Sel = min(max(0, n-1), ui.Sel+1)
		return true
	case "enter", "space":
		if ui.Sel < 0 || ui.Sel >= n {
			return false
		}
		if ui.Side == 2 {
			return g.buyBack(ui.Sel)
		}
		if ui.Side == 0 {
			it := s.Stock[ui.Sel]
			one := it
			if it.BaseOf().IsUse() {
				one.N = 1
			}
			p := g.BuyPrice(it)
			switch {
			case h.Salt < p:
				g.log(EvNoSalt, strconv.Itoa(p), "")
			case !h.addItem(one):
				g.log(EvInvFull, "", "")
			default:
				h.Salt -= p
				if it.Count() > 1 {
					s.Stock[ui.Sel].N--
				} else {
					s.Stock = append(s.Stock[:ui.Sel:ui.Sel], s.Stock[ui.Sel+1:]...)
					ui.Sel = min(ui.Sel, max(0, len(s.Stock)-1))
				}
				g.log(EvBuy, one.Key(), strconv.Itoa(p))
			}
			return true
		}
		it := h.Inv[ui.Sel]
		if h.Locked(it) {
			return g.lockedNote(it)
		}
		p := g.SellPrice(it)
		one := h.takeOne(ui.Sel)
		h.Salt += p
		g.keepSold(one, p)
		g.log(EvSell, one.Key(), strconv.Itoa(p))
		ui.Sel = min(ui.Sel, max(0, len(h.Inv)-1))
		return true
	case "G":
		ui.Screen, ui.Sel = ScrGamble, 0
		return true
	case "r":
		c := g.RepairCost()
		switch {
		case c == 0:
			g.log(EvRepair, "0", "")
		case h.Salt < c:
			g.log(EvNoSalt, strconv.Itoa(c), "")
		default:
			h.Salt -= c
			for _, it := range h.Equip {
				if it != nil {
					it.Dur = it.MaxDur
				}
			}
			for i := range h.Inv {
				h.Inv[i].Dur = h.Inv[i].MaxDur
			}
			g.log(EvRepair, strconv.Itoa(c), "")
		}
		return true
	case "E":
		n := g.Unknowns()
		switch {
		case n == 0:
			g.log(EvUseNo, "rolle_erkennen", "nothing")
		case h.Salt < IdentifyCost*n:
			g.log(EvNoSalt, strconv.Itoa(IdentifyCost*n), "")
		default:
			h.Salt -= IdentifyCost * n
			for x := g.firstUnknown(); x != nil; x = g.firstUnknown() {
				x.Unknown = false
				g.log(EvIdent, x.Key(), "")
			}
		}
		return true
	case "f":
		if g.HaggleChance() < 0 {
			g.log(EvHaggle, "again", "")
			return true
		}
		r := g.check(h.talk()+h.Effect("haggle"), HaggleDC, dice.Plain)
		s.DealDay = g.Day()
		if r.OK {
			s.Deal = haggle
			g.log(EvHaggle, "ok", strconv.Itoa(r.Total()))
		} else {
			s.Deal = -haggle
			g.log(EvHaggle, "fail", strconv.Itoa(r.Total()))
		}
		return true
	}
	return false
}
