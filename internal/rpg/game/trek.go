package game

import (
	"slices"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Reise und Lager (Z): ein Reittier spart Zeit und trägt mit, frisst aber.
// Ein Faltboot bringt über flaches Wasser. Ein eigenes Lager in der Wildnis
// lässt sich ausbauen: Truhe, Garten, Feuerstelle, Amboss, Kessel.

const (
	ScrTrek = "trek"

	EvTrekBuy   = "trek_buy"   // Arg: Kennung, Arg2: Salz
	EvTrekSell  = "trek_sell"  // Arg: Kennung, Arg2: Salz
	EvTrekNo    = "trek_no"    // Arg: Grund
	EvFodder    = "fodder"     // Arg: Kennung, Arg2: Salz
	EvMountGone = "mount_gone" // Arg: Kennung
	EvCampPitch = "camp_pitch" // Arg: Salz
	EvCampSleep = "camp_sleep"
	EvHarvest   = "harvest" // Arg: Zutat, Arg2: Zahl
	EvStorm     = "storm"   // kein Ablegen bei Sturm

	TrekSeason = "jahr"
	TrekPony   = "pony"
	TrekMule   = "maultier"
	TrekHorse  = "pferd"
	TrekBoat   = "boot"
	TrekCamp   = "lager"
	TrekChest  = "truhe"
	TrekGarden = "garten"
	TrekHearth = "feuer"
	TrekAnvil  = "amboss"
	TrekKettle = "kessel"

	StashMax    = 20
	fodderDays  = 7
	boatCost    = 18 // Minuten je Feld
	swimCost    = 60
	campMove    = 30
	gardenDays  = 3 // eine Ernte braucht so lange
	gardenMost  = 4
	hearthMeals = 2 // Kämpfe, die ein Gericht vom eigenen Feuer länger wirkt
	travelCap   = 60
)

// TrekItems: Zeilen in fester Reihenfolge.
var TrekItems = []string{TrekSeason, TrekPony, TrekMule, TrekHorse, TrekBoat, TrekCamp, TrekChest, TrekGarden, TrekHearth, TrekAnvil, TrekKettle}

// Beast: Werte eines Reittiers.
type Beast struct {
	Speed  int // Prozent weniger Zeit auf offenem Land, im Gelände die Hälfte
	Carry  int // zusätzliche Traglast (Zehntelkilo)
	Fodder int // Salz je Woche
}

// Beasts: Reittiere.
var Beasts = map[string]Beast{
	TrekPony:  {Speed: 20, Carry: 40, Fodder: 8},
	TrekMule:  {Speed: 10, Carry: 160, Fodder: 10},
	TrekHorse: {Speed: 35, Carry: 60, Fodder: 15},
}

var trekPrice = map[string]int{TrekPony: 90, TrekMule: 160, TrekHorse: 340, TrekBoat: 220, TrekCamp: 60, TrekChest: 80, TrekGarden: 100, TrekHearth: 120, TrekAnvil: 220, TrekKettle: 110}

// HeroCamp: eigenes Lager des Helden.
type HeroCamp struct {
	X       int    `json:"x"`
	Y       int    `json:"y"`
	Chest   bool   `json:"chest,omitempty"`
	Garden  bool   `json:"garden,omitempty"`
	Hearth  bool   `json:"hearth,omitempty"`
	Anvil   bool   `json:"anvil,omitempty"`
	Kettle  bool   `json:"kettle,omitempty"`
	Reaped  int    `json:"reaped,omitempty"` // Tag der letzten Ernte
	Stashed []Item `json:"stashed,omitempty"`
}

func (c *HeroCamp) at() Point { return Point{X: c.X, Y: c.Y} }

// TrekPrice: Preis (Reittiere und Boot beim Händler, sonst Baukosten).
func (g *Game) TrekPrice(id string) int {
	if id == TrekCamp && g.S.Hero.Camp != nil {
		return campMove
	}
	return g.dearer(trekPrice[id])
}

// TrekBack: was der Händler für das eigene Tier gibt.
func TrekBack(id string) int { return trekPrice[id] / 2 }

// HasTrek: besitzt der Held das?
func (g *Game) HasTrek(id string) bool {
	h := &g.S.Hero
	switch id {
	case TrekPony, TrekMule, TrekHorse:
		return h.Mount == id
	case TrekBoat:
		return h.Boat
	case TrekCamp:
		return h.Camp != nil
	}
	c := h.Camp
	return c != nil && (id == TrekChest && c.Chest || id == TrekGarden && c.Garden || id == TrekHearth && c.Hearth || id == TrekAnvil && c.Anvil || id == TrekKettle && c.Kettle)
}

// AtCamp: steht der Held an seinem Lager?
func (g *Game) AtCamp() bool {
	c := g.S.Hero.Camp
	return c != nil && g.Plane() == "welt" && c.at() == g.S.Pos
}

// TrekBlock: warum es gerade nicht geht ("" = geht).
func (g *Game) TrekBlock(id string) string {
	h := &g.S.Hero
	inTown := g.ShopHere() >= 0 && !g.InCrypt()
	switch id {
	case TrekSeason:
		return "none"
	case TrekPony, TrekMule, TrekHorse, TrekBoat:
		switch {
		case g.Deep():
			return "deep"
		case !inTown:
			return "town"
		case g.Shunned(g.ShopHere()) || g.FrozenPlace(g.ShopHere()):
			return "shunned"
		case id == TrekBoat && h.Boat:
			return "have"
		case id == TrekBoat && !g.nearWater():
			return "shore"
		case h.Mount == id:
			return "" // verkaufen
		}
	case TrekCamp:
		b := g.W.At(g.S.Pos.X, g.S.Pos.Y).Biome
		switch {
		case g.Deep():
			return "deep"
		case g.Plane() != "welt" || g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y) >= 0 || !world.Passable(b) || b == world.Mount:
			return "wild"
		case g.HeroZone() >= ZoneBad:
			return "zone"
		case g.AtCamp():
			return "have"
		}
	default:
		switch {
		case g.HasTrek(id):
			return "have"
		case !g.AtCamp():
			return "camp"
		}
	}
	if h.Salt+g.trekRefund(id) < g.TrekPrice(id) {
		return "salt"
	}
	return ""
}

// trekRefund: das alte Tier wird in Zahlung genommen.
func (g *Game) trekRefund(id string) int {
	if m := g.S.Hero.Mount; m != "" && m != id && Beasts[id].Speed > 0 {
		return TrekBack(m)
	}
	return 0
}

// nearWater: liegt die Siedlung am Wasser?
func (g *Game) nearWater() bool {
	for dy := -3; dy <= 3; dy++ {
		for dx := -3; dx <= 3; dx++ {
			if g.W.At(g.S.Pos.X+dx, g.S.Pos.Y+dy).Biome == world.Water {
				return true
			}
		}
	}
	return false
}

// buyTrek: kaufen, bauen, versetzen oder das eigene Tier verkaufen.
func (g *Game) buyTrek(id string) bool {
	if why := g.TrekBlock(id); why != "" {
		if why == "none" {
			return false
		}
		g.log(EvTrekNo, why, "")
		return true
	}
	h := &g.S.Hero
	if h.Mount == id && id != "" {
		h.Salt += TrekBack(id)
		h.Mount = ""
		g.log(EvTrekSell, id, strconv.Itoa(TrekBack(id)))
		return true
	}
	cost := g.TrekPrice(id)
	h.Salt += g.trekRefund(id) - cost
	switch id {
	case TrekPony, TrekMule, TrekHorse:
		h.Mount, h.Fed = id, g.Day()+fodderDays
	case TrekBoat:
		h.Boat = true
	case TrekCamp:
		if h.Camp == nil {
			h.Camp = &HeroCamp{Reaped: g.Day()}
		}
		h.Camp.X, h.Camp.Y = g.S.Pos.X, g.S.Pos.Y
		g.log(EvCampPitch, strconv.Itoa(cost), "")
		return true
	case TrekChest:
		h.Camp.Chest = true
	case TrekGarden:
		h.Camp.Garden, h.Camp.Reaped = true, g.Day()
	case TrekHearth:
		h.Camp.Hearth = true
	case TrekAnvil:
		h.Camp.Anvil = true
	case TrekKettle:
		h.Camp.Kettle = true
	}
	g.log(EvTrekBuy, id, strconv.Itoa(cost))
	return true
}

// mountPass: jede Woche will das Tier fressen, sonst läuft es davon.
func (g *Game) mountPass() {
	h := &g.S.Hero
	for h.Mount != "" && g.Day() >= h.Fed {
		c := g.dearer(Beasts[h.Mount].Fodder)
		if h.Salt < c {
			g.log(EvMountGone, h.Mount, "")
			h.Mount = ""
			return
		}
		h.Salt -= c
		h.Fed += fodderDays
		g.log(EvFodder, h.Mount, strconv.Itoa(c))
	}
}

// mountSpeed: Zeitersparnis des Reittiers auf Gelände b in Prozent.
func (g *Game) mountSpeed(b world.Biome) int {
	v := Beasts[g.S.Hero.Mount].Speed
	switch b {
	case world.Water:
		return 0
	case world.Forest, world.Swamp, world.Hill, world.Mount:
		v /= 2
	}
	return v
}

// canStep: begehbar, auch mit Boot, über Eis oder, wenn man schon im Wasser
// ist (geschmolzenes Eis), schwimmend.
func (g *Game) canStep(n Point) bool {
	b := g.W.At(n.X, n.Y).Biome
	if b != world.Water {
		return world.Passable(b)
	}
	if g.Deep() {
		return false
	}
	if g.Ice(n.X, n.Y) || g.W.At(g.S.Pos.X, g.S.Pos.Y).Biome == world.Water {
		return true
	}
	return g.S.Hero.Boat && g.Weather() != WStorm
}

// waterCost: Minuten für das Wasserfeld n.
func (g *Game) waterCost() int {
	switch {
	case g.Season() == Winter || g.Ice(g.S.Pos.X, g.S.Pos.Y):
		return iceCost
	case g.S.Hero.Boat:
		return boatCost
	}
	return swimCost
}

// GardenReady: so viele Ernten warten im Lager.
func (g *Game) GardenReady() int {
	c := g.S.Hero.Camp
	if c == nil || !c.Garden || g.Season() == Winter {
		return 0
	}
	return min(gardenMost, (g.Day()-c.Reaped)/gardenDays)
}

// sleepCamp: Enter am eigenen Lager: schlafen bis zum Morgen, dann ernten.
func (g *Game) sleepCamp() bool {
	if !g.AtCamp() {
		return false
	}
	h := &g.S.Hero
	mins := 8 * 60
	if left := 24*60 + 7*60 - int(g.S.Minute%(24*60)); left%(24*60) > mins {
		mins = left % (24 * 60) // bis sieben Uhr früh, mindestens acht Stunden
	}
	g.S.Turn++
	g.pass(mins)
	h.Restore()
	g.S.Snap, g.S.Calm = true, calmAfter
	g.log(EvCampSleep, "", "")
	if n := g.GardenReady(); n > 0 {
		r := g.craftRng(0x6a2d)
		fs := content.Get().Kitchen.Forage["wiese"]
		got := map[string]int{}
		for range n {
			got[fs[pick(r, len(fs))]]++
		}
		h.addMat("kraut", (n+1)/2)
		g.log(EvGather, "kraut", "")
		for _, id := range fs {
			if got[id] > 0 {
				h.addFood(id, got[id])
				g.log(EvHarvest, id, strconv.Itoa(got[id]))
				got[id] = 0
			}
		}
		h.Camp.Reaped = g.Day()
	}
	return true
}

// StashOpen: Lagertruhe hier zugänglich?
func (g *Game) StashOpen() bool { return g.AtCamp() && g.S.Hero.Camp.Chest }

// stash: Stück i einlagern (in) oder herausnehmen.
func (g *Game) stash(in bool, i int) bool {
	h := &g.S.Hero
	c := h.Camp
	if in {
		if i < 0 || i >= len(h.Inv) {
			return false
		}
		if len(c.Stashed) >= StashMax {
			g.log(EvTrekNo, "full", "")
			return true
		}
		c.Stashed = append(c.Stashed, h.Inv[i])
		h.Inv = slices.Delete(h.Inv, i, i+1)
		return true
	}
	if i < 0 || i >= len(c.Stashed) {
		return false
	}
	if !h.addItem(c.Stashed[i]) {
		g.log(EvTrekNo, "bag", "")
		return true
	}
	c.Stashed = slices.Delete(c.Stashed, i, i+1)
	return true
}

func (g *Game) trekKey(k, confirm string) bool {
	ui := &g.S.UI
	h := &g.S.Hero
	n := len(TrekItems)
	if !g.StashOpen() {
		ui.Side = 0
	}
	switch ui.Side {
	case 1:
		n = len(h.Inv)
	case 2:
		n = len(h.Camp.Stashed)
	}
	ui.Sel = min(max(ui.Sel, 0), max(0, n-1))
	switch k {
	case "esc", "q", "Z":
		ui.Screen, ui.Sel, ui.Side = "", 0, 0
		return true
	case "up", "k":
		ui.Sel = max(0, ui.Sel-1)
		return true
	case "down", "j":
		ui.Sel = min(max(0, n-1), ui.Sel+1)
		return true
	case "tab", "left", "right", "h", "l":
		if g.StashOpen() {
			ui.Side, ui.Sel = (ui.Side+1)%3, 0
		}
		return true
	case "enter", "space":
		if ui.Side > 0 {
			return g.stash(ui.Side == 1, ui.Sel)
		}
		id := TrekItems[ui.Sel]
		if h.Mount == id && g.TrekBlock(id) == "" && confirm != "sell" {
			ui.Confirm = "sell"
			return true
		}
		return g.buyTrek(id)
	}
	return confirm != ""
}

// sanitizeTrek: nach dem Laden.
func (g *Game) sanitizeTrek() {
	h := &g.S.Hero
	if _, ok := Beasts[h.Mount]; !ok {
		h.Mount = ""
	}
	h.Fed = min(h.Fed, g.Day()+fodderDays)
	if c := h.Camp; c != nil {
		if !world.Passable(g.W.At(c.X, c.Y).Biome) {
			h.Camp = nil
			return
		}
		c.Stashed = slices.DeleteFunc(c.Stashed, func(it Item) bool { return !it.valid() })
		if len(c.Stashed) > StashMax {
			c.Stashed = c.Stashed[:StashMax]
		}
	}
}
