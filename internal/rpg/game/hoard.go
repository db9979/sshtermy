package game

import (
	"math/rand/v2"
	"slices"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Schatzkammern: in manchen Grüften stehen in einem Raum vier Podeste mit
// ganz verschiedenen Schätzen. Man darf sich alle ansehen, aber nur einen
// nehmen: dann fallen die Käfige über die anderen, und der Lärm weckt alles
// auf der Ebene. Alles ist erkannt, damit es eine echte Wahl ist.

// ScrHoard: Ansicht der vier Podeste.
const ScrHoard = "hoard"

const (
	EvHoardSee  = "hoard_see"  // Kammer entdeckt
	EvHoardTake = "hoard_take" // Arg: Gegenstand

	HoardSize  = 4
	hoardOdds  = 45 // Prozent der Grüfte mit einer Kammer (im Schacht: je hoardEvery Ebenen)
	hoardEvery = 5
	hoardTries = 40
	hoardMin   = 4  // so viel Prozent bringt ein Schatz mindestens …
	hoardMax   = 30 // … und höchstens, sonst wäre der Rest der Gruft geschenkt
)

// Arten von Schätzen, eine je Podest.
const (
	HoardWeapon = "waffe"
	HoardArmor  = "ruestung"
	HoardJewel  = "schmuck"
	HoardBook   = "buch"
)

// Hoard: eine entdeckte Kammer. Die Auswahl steht ab dem ersten Blick fest.
type Hoard struct {
	Key   string `json:"k"`           // Ort:Ebene
	Items []Item `json:"i,omitempty"` // leer, sobald einer genommen ist
	Took  int    `json:"t,omitempty"` // genommenes Podest ab 1, 0 = noch keins
}

// hoardOn: gibt es auf dieser Ebene eine Kammer (fest je Welt)?
func (g *Game) hoardOn(place, floor int) bool {
	if g.InAbyss() || g.built(place, floor) != nil {
		return false
	}
	span, from := g.CryptDepth(place), 0
	if g.Deep() {
		span, from = hoardEvery, floor/hoardEvery*hoardEvery
	}
	if span <= 0 {
		return false
	}
	r := g.cryptRand(place, from+800)
	return pick(r, 100) < hoardOdds && from+pick(r, span) == floor
}

// putHoard: die vier Podeste an die Rückwand eines mittleren Raums, mit
// Lücken dazwischen und ohne dem Gang in der Mitte im Weg zu stehen.
func (g *Game) putHoard(cells []CTile, rooms []room) {
	c := g.S.Crypt
	if len(rooms) < 4 || !g.hoardOn(c.Place, c.Floor) {
		return
	}
	mid := rooms[1 : len(rooms)-1]
	first := pick(g.cryptRand(c.Place, c.Floor+900), len(mid))
	for n := range mid {
		rm := mid[(first+n)%len(mid)]
		if rm.W < 2*HoardSize-1 {
			continue
		}
		var at []int
		for i := range HoardSize {
			k := rm.Y*CryptW + rm.X + (rm.W-6)/2 + 2*i
			if cells[k] == CFloor || cells[k] == CBones {
				at = append(at, k)
			}
		}
		if len(at) < HoardSize {
			continue
		}
		for _, k := range at {
			cells[k] = CPlinth
		}
		return
	}
}

// HoardKinds: was auf den vier Podesten liegt. Wer Mana hat, findet ein
// Zauberbuch, alle anderen ein zweites Rüstungsstück.
func (g *Game) HoardKinds() [HoardSize]string {
	last := HoardArmor
	if g.S.Hero.MaxMP() > 0 {
		last = HoardBook
	}
	return [HoardSize]string{HoardWeapon, HoardArmor, HoardJewel, last}
}

// Plinth: Nummer des Podests auf einem Feld (−1: keins).
func (g *Game) Plinth(x, y int) int {
	if g.CryptAt(x, y) != CPlinth {
		return -1
	}
	n := 0
	for _, t := range g.cryptCells()[:y*CryptW+x] {
		if t == CPlinth {
			n++
		}
	}
	return n
}

// Hoard: die entdeckte Kammer dieser Ebene (nil: noch nicht angesehen).
func (g *Game) Hoard() *Hoard {
	c := g.S.Crypt
	if c == nil {
		return nil
	}
	key := chestKey(c.Place, c.Floor)
	for i := range g.S.World.Hoards {
		if g.S.World.Hoards[i].Key == key {
			return &g.S.World.Hoards[i]
		}
	}
	return nil
}

// HoardDone: hier ist schon ein Schatz genommen worden.
func (g *Game) HoardDone() bool {
	h := g.Hoard()
	return h != nil && len(h.Items) == 0
}

// HoardHere: der Held steht an einem Podest, und die Käfige sind noch offen.
func (g *Game) HoardHere() bool {
	c := g.S.Crypt
	return c != nil && g.CryptAt(c.Pos.X, c.Pos.Y) == CPlinth && !g.HoardDone()
}

// openHoard: an ein Podest treten.
func (g *Game) openHoard() bool {
	if !g.HoardHere() {
		return false
	}
	c := g.S.Crypt
	if g.Hoard() == nil {
		g.S.World.Hoards = append(g.S.World.Hoards, Hoard{Key: chestKey(c.Place, c.Floor), Items: g.rollHoard()})
		g.log(EvHoardSee, "", "")
	}
	g.S.UI.Screen, g.S.UI.Side, g.S.UI.Sel = ScrHoard, 0, min(g.Plinth(c.Pos.X, c.Pos.Y), len(g.Hoard().Items)-1)
	return true
}

// rollHoard: vier Schätze, die dieser Held brauchen kann.
func (g *Game) rollHoard() []Item {
	c := g.S.Crypt
	r := g.cryptRand(c.Place, c.Floor+1000)
	lvl := g.S.Hero.Level + 1 + min(c.Floor, 3)
	var out []Item
	for _, kind := range g.HoardKinds() {
		it, ok := Item{}, false
		if kind == HoardBook {
			it, ok = g.hoardBook(r)
		}
		if !ok {
			it = g.hoardItem(r, lvl, kind, out)
		}
		out = append(out, it)
	}
	return out
}

func hoardSlots(kind string) []string {
	switch kind {
	case HoardWeapon:
		return []string{content.SlotWeapon, content.SlotOffhand}
	case HoardJewel:
		return []string{content.SlotNeck, content.SlotRing}
	}
	return []string{content.SlotHead, content.SlotBody, content.SlotHands, content.SlotFeet}
}

// hoardItem: das erste Stück, das dem Helden spürbar, aber nicht maßlos
// etwas bringt; sonst das beste darunter.
func (g *Game) hoardItem(r *rand.PCG, lvl int, kind string, have []Item) Item {
	slots := hoardSlots(kind)
	var best Item
	bestV := -1 << 30
	for n := 0; n < hoardTries || best.Base == "" && n < 50*hoardTries; {
		it := rollItem(r, lvl, content.RarRare, content.RarEpic)
		if !slices.Contains(slots, it.BaseOf().Slot) || slices.ContainsFunc(have, func(x Item) bool { return x.BaseOf().Slot == it.BaseOf().Slot }) {
			n++
			continue
		}
		n++
		it.Unknown = false
		v, ok := g.Judge(it)
		if ok && v.Total >= hoardMin && v.Total <= hoardMax {
			return it
		}
		if !ok {
			v.Total = -100
		}
		if v.Total > hoardMax { // zu gut: nur, wenn es gar nichts anderes gibt
			v.Total = -v.Total
		}
		if v.Total > bestV {
			best, bestV = it, v.Total
		}
	}
	return best
}

// hoardBook: ein Zauberbuch mit einem der stärksten Zauber, die der Held
// schon lernen könnte und noch nicht kennt.
func (g *Game) hoardBook(r *rand.PCG) (Item, bool) {
	h := &g.S.Hero
	var pool []content.Spell
	for _, sp := range content.Get().ClassSpells(h.Class) {
		if sp.Level <= h.Level && !sp.Granted() && !h.Knows(sp.ID) {
			pool = append(pool, sp)
		}
	}
	if len(pool) == 0 {
		return Item{}, false
	}
	slices.SortStableFunc(pool, func(a, b content.Spell) int { return b.Level - a.Level })
	sp := pool[pick(r, min(3, len(pool)))]
	it := newItem("zauberfibel", 0, sp.Level)
	it.Spell = sp.ID
	return it, true
}

// takeHoard: Podest i leeren, die anderen Käfige fallen zu.
func (g *Game) takeHoard(i int) bool {
	h := g.Hoard()
	if !g.HoardHere() || h == nil || i < 0 || i >= len(h.Items) {
		return false
	}
	it := h.Items[i]
	if !g.S.Hero.canTake(it) {
		g.log(EvInvFull, "", "")
		return true
	}
	h.Items, h.Took = nil, i+1
	g.S.UI.Screen, g.S.UI.Sel = "", 0
	g.S.Turn++
	g.gain(it)
	g.log(EvHoardTake, it.Key(), "")
	g.rouse()
	return true
}

// hoardKey: Tasten vor den Podesten.
func (g *Game) hoardKey(k string) bool {
	ui, h := &g.S.UI, g.Hoard()
	if h == nil || len(h.Items) == 0 {
		ui.Screen = ""
		return true
	}
	n := len(h.Items)
	switch k {
	case "esc", "q":
		ui.Screen, ui.Sel = "", 0
	case "left", "up", "h", "k":
		ui.Sel = (ui.Sel + n - 1) % n
	case "right", "down", "l", "j", "tab":
		ui.Sel = (ui.Sel + 1) % n
	case "1", "2", "3", "4":
		if i := int(k[0] - '1'); i < n {
			ui.Sel = i
		}
	case "enter", "space":
		return g.takeHoard(ui.Sel)
	default:
		return false
	}
	return true
}

// sanitizeHoards: nach dem Laden.
func (g *Game) sanitizeHoards() {
	keep := g.S.World.Hoards[:0:0]
	for _, h := range g.S.World.Hoards {
		ok := h.Key != "" && len(h.Items) <= HoardSize && !slices.ContainsFunc(keep, func(x Hoard) bool { return x.Key == h.Key })
		for _, it := range h.Items {
			ok = ok && it.valid()
		}
		if ok {
			keep = append(keep, h)
		}
	}
	g.S.World.Hoards = keep
	if h := g.Hoard(); g.S.UI.Screen == ScrHoard && (!g.HoardHere() || h == nil) {
		g.S.UI.Screen = ""
	} else if g.S.UI.Screen == ScrHoard {
		g.S.UI.Sel = min(max(g.S.UI.Sel, 0), len(h.Items)-1)
	}
}
