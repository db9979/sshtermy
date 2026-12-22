package game

import (
	"math/rand/v2"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Glücksspiel beim Händler (G): Salz auf den Tisch, ein verdecktes Stück für
// den gewählten Platz. Meist ein schlechtes Geschäft, selten ein großes.

// ScrGamble: Tisch mit den verdeckten Stücken.
const ScrGamble = "gamble"

// EvGamble: gespielt. Arg: Gegenstand, Arg2: Preis.
const EvGamble = "gamble"

// GambleSlots: wofür man spielen kann.
var GambleSlots = []string{content.SlotWeapon, content.SlotOffhand, content.SlotHead, content.SlotBody, content.SlotHands, content.SlotFeet, content.SlotNeck, content.SlotRing}

// GamblePrice: Einsatz für einen Platz.
func (g *Game) GamblePrice(slot string) int {
	p := 20 + 9*g.S.Hero.Level
	switch slot {
	case content.SlotWeapon, content.SlotBody:
		p = p * 5 / 4
	case content.SlotNeck, content.SlotRing:
		p = p * 3 / 2
	}
	return max(1, p*(100-g.deal()/2)/100)
}

// Gamble: ein verdecktes Stück ziehen.
func (g *Game) Gamble(slot string) bool {
	h := &g.S.Hero
	p := g.GamblePrice(slot)
	if h.Salt < p {
		g.log(EvNoSalt, strconv.Itoa(p), "")
		return true
	}
	it := g.gambleItem(slot, uint64(h.Stats.Gambles))
	if !h.addItem(it) {
		g.log(EvInvFull, "", "")
		return true
	}
	h.Salt -= p
	h.Stats.Gambles++
	if it.Mythic() {
		g.log(EvMythic, it.Key(), "")
	}
	g.log(EvGamble, it.Key(), strconv.Itoa(p))
	return true
}

// gambleItem: gleiche Seltenheiten wie bei Beute, nur auf einen Platz
// beschränkt. Besonderes ist gleich erkannt, sonst wäre der Reiz weg.
func (g *Game) gambleItem(slot string, n uint64) Item {
	r := rand.NewPCG(splitmix(g.S.Seed.Value()^n<<8^g.S.Turn<<24), 0x6a3b)
	if g.S.Hero.Level >= mythLvl && pick(r, 1000) < 2 {
		for range 20 {
			if it := g.newMythic(r); it.BaseOf().Slot == slot {
				return it
			}
		}
	}
	var it Item
	for range 400 {
		if it = rollItem(r, g.S.Hero.Level+pick(r, 2), 0, content.RarSet); it.BaseOf().Slot == slot {
			break
		}
	}
	it.Unknown = false
	return it
}

// LastGamble: das zuletzt gezogene Stück, solange nichts anderes geschah.
func (g *Game) LastGamble() (Item, bool) {
	for i := len(g.S.Log) - 1; i >= 0; i-- {
		switch e := g.S.Log[i]; e.Kind {
		case EvGamble:
			return ItemOfKey(e.Arg)
		case EvNoSalt, EvInvFull, EvMythic, EvFind:
		default:
			return Item{}, false
		}
	}
	return Item{}, false
}

// gambleKey: Tasten am Tisch.
func (g *Game) gambleKey(k string) bool {
	ui := &g.S.UI
	if g.S.Shop == nil || g.ShopHere() != g.S.Shop.Place {
		ui.Screen = ""
		return true
	}
	switch k {
	case "esc", "q", "G":
		ui.Screen, ui.Sel, ui.Side = ScrShop, 0, 0
	case "up", "k":
		ui.Sel = max(0, ui.Sel-1)
	case "down", "j":
		ui.Sel = min(len(GambleSlots)-1, ui.Sel+1)
	case "enter", "space":
		return g.Gamble(GambleSlots[min(max(ui.Sel, 0), len(GambleSlots)-1)])
	default:
		return false
	}
	return true
}
