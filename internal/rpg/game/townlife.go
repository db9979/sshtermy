package game

import "strconv"

// Leben im Ort: Türen, Tagesablauf, Leute auf der Straße und was man in den
// Stuben findet.

const (
	EvPilfer = "pilfer" // Arg: Salz aus einer fremden Kiste

	pilferRep  = -4
	eveningAt  = 18
	FolkLines  = 14 // Sätze der Leute auf der Straße (view)
	noteFolk   = "leute"
	noteBeast  = "tier"
	noteLocked = "zu"
	noteChest  = "kiste"
	noteTaken  = "leer"
)

// lookNotes: was man über ein Möbel denkt, wenn man davorsteht.
var lookNotes = map[TTile]string{
	OWell: "brunnen", OStall: "stand", OHay: "heu", OPond: "teich", OGarden: "beet",
	ITable: "tisch", ICounter: "theke", IHearth: "kamin", IShelf: "regal", IBooks: "buecher", IBed: "bett",
	ILoom: "webstuhl", ISacks: "saecke", IRack: "waffen", ICandle: "kerzen", IBanner: "banner", IKettle: "kessel",
	IAnvil: "amboss", IForge: "esse", IAltar: "altar", IBarrel: "fass", IBench: "bank",
}

// settle: alle stehen dort, wo sie um diese Zeit hingehören.
func (g *Game) settle(p *TownPlan) {
	eve := g.Hour() >= eveningAt || g.Night()
	for i := range p.NPCs {
		n := &p.NPCs[i]
		s := n.day
		if eve {
			s = n.eve
		}
		n.X, n.Y, n.House = s.X, s.Y, s.House
	}
	for i := range p.Buildings {
		copy(p.Buildings[i].In.NPCs, p.NPCs)
	}
}

// FolkSpot: wo Walker i gerade ist (ok = false: schläft).
func (g *Game) FolkSpot(p *TownPlan, i int) (Point, bool) {
	f := p.Folk[i]
	if g.Night() && !f.Beast || len(f.Path) == 0 {
		return Point{}, false
	}
	if len(f.Path) == 1 {
		return f.Path[0], true
	}
	round := 2 * (len(f.Path) - 1)
	n := ((int(g.S.Minute)+g.Stroll)/max(1, f.Slow) + f.Phase) % round
	if n >= len(f.Path) {
		n = round - n
	}
	for _, k := range []int{n, n - 1, n + 1} { // steht jemand im Weg, wartet er daneben
		if k < 0 || k >= len(f.Path) {
			continue
		}
		at := f.Path[k]
		if t := g.S.Town; (t == nil || at != Point{X: t.X, Y: t.Y}) && g.NPCAt(p, at.X, at.Y) < 0 {
			return at, true
		}
	}
	return Point{}, false
}

// FolkAt: Walker an dieser Stelle (−1: niemand).
func (g *Game) FolkAt(p *TownPlan, x, y int) int {
	for i := range p.Folk {
		if q, ok := g.FolkSpot(p, i); ok && q == (Point{X: x, Y: y}) {
			return i
		}
	}
	return -1
}

// folkSay: ein Satz im Vorbeigehen.
func (g *Game) folkSay(p *TownPlan, i int) {
	t := g.S.Town
	t.Folk, t.Note = i+1, noteFolk+":"+strconv.Itoa(pick(g.talkRng(uint64(i)+0xf01c), FolkLines))
	if p.Folk[i].Beast {
		t.Note = noteBeast + ":" + p.Folk[i].Look
	}
}

// useDoor: durch die Tür an dieser Stelle, hinein oder hinaus.
func (g *Game) useDoor(p *TownPlan, at Point) bool {
	t := g.S.Town
	if p.House > 0 {
		return g.leaveHouse()
	}
	for i, b := range p.Buildings {
		if b.Door != at {
			continue
		}
		if g.HouseShut(b.Kind) {
			t.Note = noteLocked
			return true
		}
		t.House, t.X, t.Y = i+1, b.In.Entry.X, b.In.Entry.Y
		return true
	}
	return false
}

// HouseShut: nachts sind nur Taverne und Tempel offen.
func (g *Game) HouseShut(kind string) bool {
	return g.Night() && kind != "taverne" && kind != "tempel"
}

func (g *Game) leaveHouse() bool {
	t := g.S.Town
	p := g.Plan(t.Place)
	if t.House > 0 && t.House <= len(p.Buildings) {
		d := p.Buildings[t.House-1].Door
		t.X, t.Y = d.X, d.Y+1
	}
	t.House, t.NPC, t.Note, t.Folk = 0, -1, "", 0
	return true
}

// lookAt: gegen ein Möbel oder Ding gelaufen. Eine fremde Kiste öffnet sich
// erst beim zweiten Versuch, denn das merkt der ganze Ort.
func (g *Game) lookAt(p *TownPlan, tile TTile) bool {
	t := g.S.Town
	if tile == IChest {
		key := "k" + strconv.Itoa(p.Place) + ":" + strconv.Itoa(p.House)
		_, taken := g.S.World.Talked[key]
		switch {
		case taken:
			t.Note = noteTaken
		case t.Note != noteChest:
			t.Note = noteChest
		default:
			salt := g.FateSalt(2)
			g.S.Hero.Salt += salt
			g.talked(key, g.Day())
			g.addRep(g.PlaceFaction(p.Place), pilferRep)
			g.log(EvPilfer, strconv.Itoa(salt), "")
			t.Note = noteTaken
		}
		t.Folk = 0
		return true
	}
	n, ok := lookNotes[tile]
	if !ok || t.Note == n {
		return false
	}
	t.Note, t.Folk = n, 0
	return true
}

// VisitKeys: Weg zu Person n, auch durch Türen. Geht es erst in ein anderes
// Haus, endet er an dessen Tür; danach fragt man noch einmal.
func (g *Game) VisitKeys(n int) []string {
	p := g.TownPlanNow()
	if p == nil || n < 0 || n >= len(p.NPCs) || !g.NPCOut(p.NPCs[n]) {
		return nil
	}
	who, to := p.NPCs[n], Point{}
	switch {
	case who.House == p.House:
		to = Point{X: who.X, Y: who.Y}
	case p.House > 0:
		to = Point{X: p.Entry.X, Y: p.Entry.Y + 1}
	default:
		to = p.Buildings[who.House-1].Door
	}
	return g.route(to, RouteMax)
}

// doorOf: ein Klick auf ein Haus meint seine Tür.
func (g *Game) doorOf(to Point) Point {
	if g.Plane() != "ort" || g.S.Town.House > 0 {
		return to
	}
	for _, b := range g.TownPlanNow().Buildings {
		if to.X >= b.X && to.X < b.X+b.W && to.Y >= b.Y && to.Y < b.Y+b.H {
			return b.Door
		}
	}
	return to
}
