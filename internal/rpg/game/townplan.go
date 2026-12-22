package game

import (
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Ortsplan einer Siedlung: ein Platz mit Brunnen, eine gewundene Hauptstraße,
// Gassen und Häuser, zu deren Türen Pfade führen. Dazwischen Gärten, Zäune,
// Teiche und Bäume. Jedes Haus hat eine Stube, die man betreten kann.

// TTile: Feld eines Ortsplans, draußen wie drinnen. Wird nie gespeichert.
type TTile uint8

const (
	OGrass TTile = iota
	ORoad
	OWall
	ODoor
	OTree
	OBoard // Anschlag
	OWell
	OFloor
	OFence
	OGarden // Beet
	OStall
	OLamp
	OHay
	OWood
	OCart
	OPond
	// Möbel
	ITable
	IBench
	ICounter
	IHearth
	IShelf
	IBooks
	IBed
	IRug
	ILoom
	ISacks
	IRack
	ICandle
	IBanner
	IChest
	IKettle
	IAnvil
	IForge
	IAltar
	IBarrel
)

// walkable: begehbar.
func walkable(t TTile) bool {
	switch t {
	case OGrass, ORoad, ODoor, OBoard, OFloor, IRug:
		return true
	}
	return false
}

// Building: Haus im Ortsplan.
type Building struct {
	Kind       string
	X, Y, W, H int
	Door       Point
	In         *TownPlan // Stube
}

// Spot: Platz in der Siedlung, House wie TownVisit.House.
type TownSpot struct {
	House int
	Point
}

// NPC: eine Person. X, Y und House gelten für die laufende Stunde (settle).
type NPC struct {
	Name, Role string
	X, Y       int
	House      int
	Night      bool // auch nachts wach (Wache, Wirt, Barde, Hehler)
	day, eve   TownSpot
}

// Walker: Dorfbewohner oder Tier auf seinem Weg hin und her.
type Walker struct {
	Look  string // Bild
	Beast bool
	Path  []Point
	Phase int
	Slow  int // Takte je Schritt
}

// TownPlan: Plan einer Siedlung oder einer Stube (House > 0).
type TownPlan struct {
	Place              int
	House              int
	Kind               string // Art des Hauses
	W, H               int
	Tiles              []TTile
	Buildings          []Building
	NPCs               []NPC
	Folk               []Walker
	Saint, Taboo, Dish int
	Board              Point
	Entry              Point
	guests             []Point // Plätze am Abend (Taverne)
	host               Point
}

// At: Feld im Plan (außerhalb: Gras, im Haus Wand).
func (p *TownPlan) At(x, y int) TTile {
	if x < 0 || y < 0 || x >= p.W || y >= p.H {
		if p.House > 0 {
			return OWall
		}
		return OGrass
	}
	return p.Tiles[y*p.W+x]
}

func (p *TownPlan) set(x, y int, t TTile) {
	if x >= 0 && y >= 0 && x < p.W && y < p.H {
		p.Tiles[y*p.W+x] = t
	}
}

// builder: Baustelle eines Ortsplans.
type builder struct {
	*TownPlan
	r      *rand.PCG
	town   bool
	center Point
	keep   map[Point]bool // muss frei bleiben
}

func buildPlan(r *rand.PCG, place int, town bool) *TownPlan {
	c := content.Get().Towns
	w, h := 44, 24
	if town {
		w, h = 58, 30
	}
	b := &builder{TownPlan: &TownPlan{Place: place, W: w, H: h, Tiles: make([]TTile, w*h)}, r: r, town: town, keep: map[Point]bool{}}
	b.Saint, b.Taboo, b.Dish = pick(r, len(c.Saints)), pick(r, len(c.Taboos)), pick(r, len(c.Dishes))
	b.streets()
	b.houses()
	b.square()
	b.yards()
	b.trees()
	b.people(c)
	b.folk()
	return b.TownPlan
}

// between: Zahl von lo bis hi.
func (b *builder) between(lo, hi int) int { return lo + pick(b.r, hi-lo+1) }

// streets: Platz, Hauptstraße von West nach Ost, Gassen nach Norden und Süden.
func (b *builder) streets() {
	c := Point{X: b.W/2 + b.between(-5, 5), Y: b.H/2 + b.between(-2, 2)}
	b.center = c
	west, east := b.between(b.H/3, b.H*2/3), b.between(b.H/3, b.H*2/3)
	b.Entry = Point{X: 0, Y: west}
	b.lane(b.Entry, c, true)
	b.lane(Point{X: b.W - 1, Y: east}, c, true)
	north, south := Point{X: c.X + b.between(-9, 9), Y: 0}, Point{X: c.X + b.between(-9, 9), Y: b.H - 1}
	first := pick(b.r, 2) == 0
	if b.town || first {
		b.lane(north, c, b.town)
	}
	if b.town || !first || pick(b.r, 2) == 0 {
		b.lane(south, c, false)
	}
	rx, ry := 4, 2
	if b.town {
		rx, ry = 6, 3
	}
	for y := -ry; y <= ry; y++ {
		for x := -rx; x <= rx; x++ {
			if x*x*ry*ry+y*y*rx*rx <= rx*rx*ry*ry+ry*rx {
				b.set(c.X+x, c.Y+y, ORoad)
			}
		}
	}
}

// lane: gewundener Weg vom Rand zum Platz.
func (b *builder) lane(from, to Point, wide bool) {
	p := from
	put := func() {
		b.set(p.X, p.Y, ORoad)
		if wide {
			b.set(p.X, p.Y+1, ORoad)
		}
	}
	put()
	drift := 0
	for n := 0; p != to && n < 400; n++ {
		dx, dy := to.X-p.X, to.Y-p.Y
		long := abs(dx) >= abs(dy)
		if n%4 == 0 {
			drift = b.between(-1, 1)
		}
		switch {
		case long && abs(dx) > 7 && drift != 0 && pick(b.r, 2) == 0 && p.Y+drift > 3 && p.Y+drift < b.H-5:
			p.Y += drift // Bogen
			drift = 0
		case !long && abs(dy) > 5 && drift != 0 && pick(b.r, 2) == 0:
			p.X += drift
			drift = 0
		case long && dx != 0 && (abs(dy) == 0 || pick(b.r, abs(dx)+abs(dy)) < abs(dx)):
			p.X += sign(dx)
		case dy != 0:
			p.Y += sign(dy)
		default:
			p.X += sign(dx)
		}
		put()
	}
}

// HomeKinds: so viele Bauweisen von Wohnhäusern wechseln sich ab.
const HomeKinds = 6

// Centered: Wohnhaus i hat die Tür in der Mitte, so sind sie gemalt.
func Centered(i int) bool { return i%HomeKinds < 2 }

// plotW: so breit baut man, je Hausart.
var plotW = map[string][2]int{"haus": {4, 6}, "taverne": {6, 7}, "schmiede": {5, 6}, "laden": {4, 5}, "tempel": {5, 6}, "turm": {4, 4}, "gildenhaus": {6, 7}}

// houses: erst die Häuser mit Aufgabe nah am Platz, dann die Wohnhäuser.
func (b *builder) houses() {
	kinds := []string{"taverne", "schmiede", "laden", "tempel"}
	n := b.between(4, 6)
	if b.town {
		kinds, n = append(kinds, "turm", "gildenhaus"), b.between(9, 12)
	}
	for range n {
		kinds = append(kinds, "haus")
	}
	for _, kind := range kinds {
		public := kind != "haus"
		best, score := Building{}, 1<<30
		for try := range 900 {
			if try > 220 && score < 1<<30 {
				break
			}
			w := b.between(plotW[kind][0], plotW[kind][1])
			q := Building{Kind: kind, X: b.between(1, b.W-w-2), Y: b.between(2, b.H-6), W: w, H: 3}
			if !b.vacant(q.X-1, q.Y-2, q.W+2, q.H+3) {
				continue
			}
			q.Door = Point{X: q.X + 1 + pick(b.r, q.W-2), Y: q.Y + 2}
			if q.W >= 7 {
				q.Door.X = q.X + 2 + pick(b.r, q.W-4)
			}
			if public || Centered(len(b.Buildings)) {
				q.Door.X = q.X + q.W/2
			}
			s := b.toRoad(Point{X: q.Door.X, Y: q.Door.Y + 1}, false)
			if s < 0 || s > 6 {
				continue
			}
			if s = s * 3; public {
				s += 2 * Dist(q.Door, b.center)
			} else {
				s += pick(b.r, 24)
			}
			if s < score {
				best, score = q, s
			}
		}
		if score == 1<<30 {
			continue // kein Platz mehr
		}
		for y := best.Y; y < best.Y+best.H; y++ {
			for x := best.X; x < best.X+best.W; x++ {
				b.set(x, y, OWall)
			}
		}
		b.set(best.Door.X, best.Door.Y, ODoor)
		front := Point{X: best.Door.X, Y: best.Door.Y + 1}
		b.toRoad(front, true)
		for y := range 3 { // Blick auf die Tür
			b.keep[Point{X: front.X, Y: front.Y + y}] = true
		}
		best.In = b.room(kind, len(b.Buildings)+1)
		b.Buildings = append(b.Buildings, best)
	}
}

// vacant: nur Gras in diesem Rechteck.
func (b *builder) vacant(x, y, w, h int) bool {
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			if i < 0 || j < 0 || i >= b.W || j >= b.H || b.At(i, j) != OGrass || b.keep[Point{X: i, Y: j}] {
				return false
			}
		}
	}
	return true
}

// toRoad: Schritte von from über Gras zur nächsten Straße (−1: keine). pave
// legt den Pfad an.
func (b *builder) toRoad(from Point, pave bool) int {
	if b.At(from.X, from.Y) == ORoad {
		return 0
	}
	prev := map[Point]Point{from: from}
	queue := []Point{from}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		for _, d := range dirs4 {
			n := Point{X: c.X + d.X, Y: c.Y + d.Y}
			if _, ok := prev[n]; ok || n.X < 0 || n.Y < 0 || n.X >= b.W || n.Y >= b.H {
				continue
			}
			t := b.At(n.X, n.Y)
			if t != OGrass && t != ORoad {
				continue
			}
			prev[n] = c
			if t == OGrass {
				queue = append(queue, n)
				continue
			}
			steps := 0
			for q := c; ; q = prev[q] {
				steps++
				if pave {
					b.set(q.X, q.Y, ORoad)
				}
				if q == from {
					return steps
				}
			}
		}
	}
	return -1
}

// square: Brunnen, Anschlag und Marktstände.
func (b *builder) square() {
	c := b.center
	b.block(c, OWell)
	for d := range b.W {
		done := false
		for _, x := range []int{c.X + d, c.X - d} {
			for y := c.Y; y > 1 && !done; y-- {
				q := Point{X: x, Y: y - 1}
				if b.At(x, y) == ORoad && b.At(q.X, q.Y) == OGrass && !b.keep[q] {
					b.Board, done = q, true
				}
			}
		}
		if done {
			break
		}
	}
	b.set(b.Board.X, b.Board.Y, OBoard)
	b.keep[Point{X: b.Board.X, Y: b.Board.Y + 1}] = true
	stalls := []Point{{X: -3, Y: -1}, {X: 3, Y: 1}}
	if b.town {
		stalls = []Point{{X: -4, Y: -1}, {X: 4, Y: -1}, {X: -4, Y: 2}, {X: 4, Y: 2}}
	}
	for _, d := range stalls {
		b.block(Point{X: c.X + d.X, Y: c.Y + d.Y}, OStall)
	}
	// Laternen am Wegrand
	last := -9
	for x := 3; x < b.W-2; x++ {
		if x-last < 7 {
			continue
		}
		for y := 1; y < b.H-1; y++ {
			q := Point{X: x, Y: y}
			if b.At(x, y) == OGrass && b.At(x, y+1) == ORoad && b.At(x-1, y+1) == ORoad && b.At(x+1, y+1) == ORoad && !b.keep[q] && pick(b.r, 2) == 0 {
				b.set(x, y, OLamp)
				last = x
				break
			}
		}
	}
}

// block: Hindernis auf die Straße stellen, wenn alles erreichbar bleibt.
func (b *builder) block(q Point, t TTile) {
	old := b.At(q.X, q.Y)
	if old != ORoad || b.keep[q] {
		return
	}
	b.set(q.X, q.Y, t)
	seen := map[Point]bool{b.Entry: true}
	queue := []Point{b.Entry}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		for _, d := range dirs4 {
			n := Point{X: c.X + d.X, Y: c.Y + d.Y}
			if n.X < 0 || n.Y < 0 || n.X >= b.W || n.Y >= b.H || seen[n] || b.At(n.X, n.Y) != ORoad {
				continue
			}
			seen[n] = true
			queue = append(queue, n)
		}
	}
	for y := range b.H {
		for x := range b.W {
			if b.At(x, y) == ORoad && !seen[Point{X: x, Y: y}] {
				b.set(q.X, q.Y, old)
				return
			}
		}
	}
}

// yards: Gärten mit Zaun, Holz, Heu und Karren neben den Häusern, ein Teich.
func (b *builder) yards() {
	for _, h := range b.Buildings {
		sides := []int{h.X + h.W, h.X - 3}
		if pick(b.r, 2) == 0 {
			sides[0], sides[1] = sides[1], sides[0]
		}
		if h.Kind == "haus" && pick(b.r, 4) > 0 {
			for _, x := range sides {
				if !b.vacant(x, h.Y+1, 3, 3) {
					continue
				}
				for i := range 3 {
					b.set(x+i, h.Y+1, OGarden)
					if pick(b.r, 3) > 0 {
						b.set(x+i, h.Y+2, OGarden)
					}
					b.set(x+i, h.Y+3, OFence)
				}
				break
			}
		}
		thing := []TTile{OWood, OHay, OCart, OWood}[pick(b.r, 4)]
		switch h.Kind {
		case "schmiede", "taverne":
			thing = OWood
		case "laden", "gildenhaus":
			thing = OCart
		case "tempel", "turm":
			continue
		}
		for _, x := range []int{h.X - 1, h.X + h.W} {
			if q := (Point{X: x, Y: h.Y + 2}); b.At(x, q.Y) == OGrass && !b.keep[q] {
				b.set(x, q.Y, thing)
				break
			}
		}
	}
	if pick(b.r, 3) == 0 {
		return
	}
	for range 200 {
		x, y := b.between(2, b.W-8), b.between(2, b.H-5)
		if !b.vacant(x-1, y-1, 7, 5) {
			continue
		}
		for j := range 3 {
			for i := range 5 {
				if (i == 0 || i == 4) && j != 1 {
					continue
				}
				b.set(x+i, y+j, OPond)
			}
		}
		return
	}
}

// trees: Baumgruppen, am Rand dichter.
func (b *builder) trees() {
	for y := range b.H {
		for x := range b.W {
			q := Point{X: x, Y: y}
			if b.At(x, y) != OGrass || b.keep[q] {
				continue
			}
			odds := 5
			if min(x, y, b.W-1-x, b.H-1-y) < 3 {
				odds = 26
			}
			for _, d := range dirs4 {
				if b.At(x+d.X, y+d.Y) == OTree {
					odds += 12
				}
			}
			if pick(b.r, 100) < odds && b.At(x, y-1) != ORoad {
				b.set(x, y, OTree)
			}
		}
	}
}

// roadside: freier Platz neben der Straße, nah an want, den niemand braucht.
func (b *builder) roadside(want Point, taken map[Point]bool) Point {
	best, bd := want, 1<<30
	for y := range b.H {
		for x := range b.W {
			q := Point{X: x, Y: y}
			d := Dist(q, want)
			if d >= bd || taken[q] || x == 0 || x == b.W-1 {
				continue
			}
			ok := false
			switch b.At(x, y) {
			case OGrass:
				if b.keep[q] {
					break
				}
				for _, s := range dirs4 {
					ok = ok || b.At(x+s.X, y+s.Y) == ORoad
				}
			case ORoad: // nur mitten auf dem Platz
				ok = true
				for _, s := range dirs8 {
					ok = ok && b.At(x+s.X, y+s.Y) == ORoad
				}
			}
			if ok {
				best, bd = q, d
			}
		}
	}
	taken[best] = true
	return best
}

// people: jede Rolle an ihrem Arbeitsplatz, am Abend sitzen einige in der
// Taverne.
func (b *builder) people(c content.Towns) {
	used := map[string]bool{}
	name := func(sex string) string {
		for {
			n := c.FirstFor(pick(b.r, len(c.First)), sex) + " " + c.Last[pick(b.r, len(c.Last))]
			if !used[n] {
				used[n] = true
				return n
			}
		}
	}
	taken := map[Point]bool{}
	home := func(kind string) int { // Haus dieser Art mit freiem Platz
		for i, h := range b.Buildings {
			if h.Kind == kind && h.In.host != (Point{}) && !taken[Point{X: -1 - i}] {
				taken[Point{X: -1 - i}] = true
				return i + 1
			}
		}
		return 0
	}
	inn, seats := 0, []Point(nil)
	for i, h := range b.Buildings {
		if h.Kind == "taverne" {
			inn, seats = i+1, h.In.guests
		}
	}
	for _, ro := range c.Roles {
		if ro.Town && !b.town {
			continue
		}
		n := NPC{Name: name(ro.Sex), Role: ro.ID, Night: ro.ID == "wache" || ro.ID == "wirt" || ro.ID == "barde" || ro.ID == "hehler"}
		out := func(want Point) TownSpot { return TownSpot{Point: b.roadside(want, taken)} }
		in := func(kind string) bool {
			i := home(kind)
			if i > 0 {
				n.day = TownSpot{House: i, Point: b.Buildings[i-1].In.host}
			}
			return i > 0
		}
		evening := false
		switch ro.ID {
		case "wache":
			n.day = out(Point{X: 3, Y: b.Entry.Y})
		case "barde":
			n.day, evening = out(Point{X: b.center.X - 2, Y: b.center.Y + 1}), true
		case "bauer":
			want := Point{X: b.center.X, Y: b.H - 4}
			for _, h := range b.Buildings {
				if b.At(h.X+h.W, h.Y+1) == OGarden {
					want = Point{X: h.X + h.W + 1, Y: h.Y + 4}
					break
				}
			}
			n.day, evening = out(want), true
		case "hehler":
			n.day = out(Point{X: b.W - 6, Y: b.H - 4})
		case "gelehrter":
			if !in("gildenhaus") && !in("haus") {
				n.day = out(b.center)
			}
			evening = true
		default:
			if ro.Building == "" || !in(ro.Building) {
				n.day = out(b.center)
			}
		}
		if n.eve = n.day; evening && len(seats) > 0 {
			n.eve, seats = TownSpot{House: inn, Point: seats[0]}, seats[1:]
		}
		n.X, n.Y, n.House = n.day.X, n.day.Y, n.day.House
		b.NPCs = append(b.NPCs, n)
	}
	for i := range b.Buildings {
		b.Buildings[i].In.NPCs = slices.Clone(b.NPCs)
		b.Buildings[i].In.Buildings = b.Buildings
	}
}

// folk: Leute und Tiere unterwegs, und wer zu Hause sitzt.
func (b *builder) folk() {
	looks := []string{"c/schild", "c/jaeger", "c/heiler", "c/dieb", "p/bauer", "p/gelehrter"}
	first := pick(b.r, len(looks))
	path := func(from Point, steps int, road bool) []Point {
		out := []Point{from}
		for range steps {
			p := out[len(out)-1]
			var next []Point
			for _, d := range dirs4 {
				q := Point{X: p.X + d.X, Y: p.Y + d.Y}
				t := b.At(q.X, q.Y)
				if q.X < 1 || q.Y < 1 || q.X >= b.W-1 || q.Y >= b.H-1 || slices.Contains(out, q) || t != ORoad && (road || t != OGrass) {
					continue
				}
				next = append(next, q)
			}
			if len(next) == 0 {
				break
			}
			out = append(out, next[pick(b.r, len(next))])
		}
		return out
	}
	stroll := func(at []Point, steps int, road bool) []Point { // der längste von vier Versuchen
		var best []Point
		for range 4 {
			if q := path(at[pick(b.r, len(at))], steps, road); len(q) > len(best) {
				best = q
			}
		}
		return best
	}
	n, beasts := 4, 4
	if b.town {
		n, beasts = 8, 5
	}
	var roads, grass []Point
	for y := 1; y < b.H-1; y++ {
		for x := 1; x < b.W-1; x++ {
			switch b.At(x, y) {
			case ORoad:
				roads = append(roads, Point{X: x, Y: y})
			case OGrass:
				grass = append(grass, Point{X: x, Y: y})
			}
		}
	}
	for i := range n {
		b.Folk = append(b.Folk, Walker{Look: looks[(first+i)%len(looks)], Path: stroll(roads, b.between(12, 26), true), Phase: pick(b.r, 40), Slow: 1 + pick(b.r, 2)})
	}
	for i := range beasts {
		look := []string{"huhn", "hund", "huhn", "katze", "schaf"}[i%5]
		if len(grass) > 0 {
			b.Folk = append(b.Folk, Walker{Look: look, Beast: true, Path: stroll(grass, b.between(4, 9), false), Phase: pick(b.r, 40), Slow: 2 + pick(b.r, 3)})
		}
	}
	for i := range b.Buildings { // jemand ist zu Hause
		in := b.Buildings[i].In
		busy := slices.ContainsFunc(b.NPCs, func(n NPC) bool { return n.day.House == i+1 })
		if in.Kind == "haus" && !busy && pick(b.r, 4) > 0 {
			in.Folk = []Walker{{Look: looks[pick(b.r, len(looks))], Path: []Point{in.host}, Slow: 1}}
		}
	}
}

// ---------------------------------------------------------------- Stuben

// rooms: Grundrisse je Hausart. @ Platz der Person, 1 bis 3 Gäste am Abend.
var rooms = map[string][]string{
	"taverne": {`
###############
#FFR..H..I.RFF#
#..@C.......T.#
#CC.C..T.1....#
#......T....T.#
#.T.2.....3...#
#.....GGG...T.#
#N....GGG....N#
#######+#######`},
	"schmiede": {`
###########
#E.A.W.W.F#
#..@.....F#
#........F#
#MM....T..#
#M........#
#.........#
#####+#####`},
	"laden": {`
###########
#RR.RR.RRX#
#....@...R#
#CCCC.CCC.#
#.........#
#FF..G..MM#
#F..GGG..M#
#####+#####`},
	"tempel": {`
###########
#I.N.Y.N.I#
#....@...O#
#...GGG...#
#BB.GGG.BB#
#...GGG...#
#BB.GGG.BB#
#....G....#
#####+#####`},
	"turm": {`
#########
#KKK.IKK#
#..@....#
#.....T.#
#O.GGG..#
#X.GGG.I#
#...G...#
####+####`},
	"gildenhaus": {`
#############
#KK.N.H.N.KK#
#.....@....X#
#..T.....T..#
#..T.GGG.T..#
#..T.GGG.T..#
#R...GGG...R#
######+######`},
	"haus": {`
#########
#S.R.H.X#
#S..@...#
#....T..#
#L..GG.F#
#...GG..#
####+####`, `
#########
#H.R..SS#
#..@....#
#.T....X#
#.T.GGG.#
#M..GGG.#
####+####`, `
##########
#KR.H..SX#
#.....@S.#
#.T......#
#..GGG..F#
#..GGG..L#
####+#####`},
}

var roomTiles = map[rune]TTile{
	'#': OWall, '+': ODoor, '.': OFloor, '@': OFloor, '1': OFloor, '2': OFloor, '3': OFloor,
	'T': ITable, 'B': IBench, 'C': ICounter, 'H': IHearth, 'R': IShelf, 'K': IBooks, 'S': IBed, 'G': IRug, 'L': ILoom,
	'M': ISacks, 'W': IRack, 'I': ICandle, 'N': IBanner, 'X': IChest, 'O': IKettle, 'A': IAnvil, 'E': IForge, 'Y': IAltar, 'F': IBarrel,
}

// room: Stube eines Hauses, manchmal gespiegelt.
func (b *builder) room(kind string, house int) *TownPlan {
	set := rooms[kind]
	rows := strings.Split(strings.TrimSpace(set[pick(b.r, len(set))]), "\n")
	flip := pick(b.r, 2) == 0
	w := len(rows[0])
	p := &TownPlan{Place: b.Place, House: house, Kind: kind, W: w, H: len(rows), Tiles: make([]TTile, w*len(rows)), Saint: b.Saint, Taboo: b.Taboo, Dish: b.Dish}
	for y, row := range rows {
		for x, c := range row {
			if flip {
				x = w - 1 - x
			}
			p.set(x, y, roomTiles[c])
			switch c {
			case '+':
				p.Entry = Point{X: x, Y: y - 1}
			case '@':
				p.host = Point{X: x, Y: y}
			case '1', '2', '3':
				p.guests = append(p.guests, Point{X: x, Y: y})
			}
		}
	}
	return p
}
