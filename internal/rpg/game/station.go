package game

import (
	"math/rand/v2"
	"slices"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Stellen für Küche und Handwerk: Feuer (Kochen), Amboss (Schmieden, Sockel)
// und Kessel (Tränke). Im Ort stehen sie bei Wirt, Schmied und Tempel, im
// eigenen Lager lassen sie sich aufbauen, in der Wildnis gibt es Feuerstellen
// und wenige besondere Stellen, deren erstes Werk je Woche besser gerät. In
// manchen Grüften steht eine verlassene Schmiede: sie taugt für ein Werk, und
// der Lärm weckt die Ebene. Die Listen (w, K) gehen überall auf.

// Arten von Stellen.
const (
	StFire   = "feuer"
	StAnvil  = "amboss"
	StKettle = "kessel"
)

// Orte einer Stelle (StationHere).
const (
	AtTown  = "ort"
	AtCamp  = "lager"
	AtSpot  = "stelle"
	AtGrand = "besonders"
	AtCrypt = "gruft"
)

const (
	EvSpotSee   = "spot_see"   // Arg: Art der besonderen Stelle, Arg2: Richtung|Felder
	EvGlow      = "glow"       // Arg: Art, das besondere Werk dieser Woche
	EvForgeSee  = "forge_see"  // verlassene Schmiede
	EvClang     = "clang"      // sie ist hin, der Lärm hat alle geweckt
	EvStationNo = "station_no" // Arg: Art, Arg2: Grund (none, crypt)

	spotGrid   = 24 // je Quadrat dieser Größe höchstens eine Feuerstelle
	spotOdds   = 55 // Prozent
	grandWide  = 144
	grandApart = 14 // Mindestabstand besonderer Stellen
	glowDays   = 7
	forgeOdds  = 22 // Prozent der Gruftebenen
	reachIn    = 2  // so nah an der Tür oder der Person im Ort
	ovenMeals  = 3  // Kämpfe mehr vom alten Backofen
	potBrews   = 2  // Tränke mehr aus dem Hexenkessel
)

// Stations: alle Arten.
var Stations = []string{StFire, StAnvil, StKettle}

// stationHouse: Haus und Person im Ortsplan.
var stationHouse = map[string][2]string{
	StFire: {"taverne", "wirt"}, StAnvil: {"schmiede", "schmied"}, StKettle: {"tempel", "priester"},
}

// Spot: Stelle in der Wildnis. Grand: besonders (Backofen, Zwergenesse,
// Hexenkessel).
type Spot struct {
	P     Point
	Kind  string
	Grand bool
}

// Spots: alle Stellen dieser Welt, aus dem Seed, nie gespeichert.
func (g *Game) Spots() []Spot {
	if g.Deep() {
		return nil // ringsum nur Nebel
	}
	if g.spots == nil {
		g.spots = g.makeSpots()
	}
	return g.spots
}

func (g *Game) makeSpots() []Spot {
	out := []Spot{}
	r := rand.NewPCG(splitmix(g.S.Seed.Value()^0x57a7), 0xf1e5)
	free := func(p Point) bool {
		if !g.W.In(p.X, p.Y) || g.W.PlaceAt(p.X, p.Y) >= 0 || p == g.W.Start {
			return false
		}
		b := g.W.At(p.X, p.Y).Biome
		return world.Passable(b) && b != world.Mount
	}
	for range max(1, g.W.W/grandWide) {
		for _, kind := range Stations {
			for range 400 {
				p := Point{X: pick(r, g.W.W), Y: pick(r, g.W.H)}
				if !free(p) || Dist(p, g.W.Start) < grandApart || slices.ContainsFunc(out, func(s Spot) bool { return Dist(s.P, p) < grandApart }) {
					continue
				}
				out = append(out, Spot{P: p, Kind: kind, Grand: true})
				break
			}
		}
	}
	for y := 0; y < g.W.H; y += spotGrid {
		for x := 0; x < g.W.W; x += spotGrid {
			p := Point{X: x + pick(r, spotGrid), Y: y + pick(r, spotGrid)}
			if pick(r, 100) < spotOdds && free(p) && !slices.ContainsFunc(out, func(s Spot) bool { return s.P == p }) {
				out = append(out, Spot{P: p, Kind: StFire})
			}
		}
	}
	return out
}

// SpotAt: Stelle auf Feld x/y (-1: keine).
func (g *Game) SpotAt(x, y int) int {
	return slices.IndexFunc(g.Spots(), func(s Spot) bool { return s.P.X == x && s.P.Y == y })
}

// SpotHere: Stelle unter dem Helden auf der Weltkarte.
func (g *Game) SpotHere() (Spot, bool) {
	if g.Plane() != "welt" {
		return Spot{}, false
	}
	if i := g.SpotAt(g.S.Pos.X, g.S.Pos.Y); i >= 0 {
		return g.Spots()[i], true
	}
	return Spot{}, false
}

// lookSpots: besondere Stellen in Sicht kommen einmal ins Protokoll.
func (g *Game) lookSpots() {
	for i, s := range g.Spots() {
		if !s.Grand || !g.Visible(s.P.X, s.P.Y) {
			continue
		}
		key := "sah:" + strconv.Itoa(i)
		if _, ok := g.S.World.Talked[key]; ok {
			continue
		}
		g.talked(key, g.Day())
		g.log(EvSpotSee, s.Kind, DirKey(s.P.X-g.S.Pos.X, s.P.Y-g.S.Pos.Y)+"|"+strconv.Itoa(Dist(s.P, g.S.Pos)))
	}
}

func glowKey(i int) string { return "glut:" + strconv.Itoa(i) }

// GlowIn: Tage, bis die besondere Stelle hier wieder mehr kann (0: jetzt).
func (g *Game) GlowIn() int {
	d, ok := g.S.World.Talked[glowKey(g.SpotAt(g.S.Pos.X, g.S.Pos.Y))]
	if !ok {
		return 0
	}
	return max(0, d+glowDays-g.Day())
}

// Glowing: gelingt an der Stelle dieser Art jetzt ein besonderes Werk?
func (g *Game) Glowing(kind string) bool { return g.StationHere(kind) == AtGrand && g.GlowIn() == 0 }

// spendGlow: das besondere Werk dieser Woche ist getan.
func (g *Game) spendGlow(kind string) {
	g.talked(glowKey(g.SpotAt(g.S.Pos.X, g.S.Pos.Y)), g.Day())
	g.log(EvGlow, kind, "")
}

// StationHere: wo der Held gerade eine Stelle dieser Art nutzen kann ("" =
// keine in Reichweite).
func (g *Game) StationHere(kind string) string {
	switch g.Plane() {
	case "gruft":
		if kind == StAnvil && g.ForgeHere() {
			return AtCrypt
		}
	case "ort":
		t := g.S.Town
		if _, ok := g.houseOf(t.Place, kind); ok && !g.FrozenPlace(t.Place) && g.houseDist(kind, Point{X: t.X, Y: t.Y}) <= reachIn {
			return AtTown
		}
	case "welt":
		if s, ok := g.SpotHere(); ok && s.Kind == kind {
			if s.Grand {
				return AtGrand
			}
			return AtSpot
		}
		if g.AtCamp() && g.S.Hero.Camp.has(kind) {
			return AtCamp
		}
	}
	return ""
}

// has: steht diese Stelle im Lager? Ein Feuer brennt dort immer.
func (c *HeroCamp) has(kind string) bool {
	return kind == StFire || kind == StAnvil && c.Anvil || kind == StKettle && c.Kettle
}

// houseOf: Tür des Hauses mit dieser Stelle im Ortsplan.
func (g *Game) houseOf(place int, kind string) (Point, bool) {
	p := g.Plan(place)
	if p == nil {
		return Point{}, false
	}
	for _, b := range p.Buildings {
		if b.Kind == stationHouse[kind][0] {
			return b.Door, true
		}
	}
	return Point{}, false
}

// houseDist: Schritte im Ort bis zur Tür oder zur Person der Stelle.
func (g *Game) houseDist(kind string, from Point) int {
	best := 1 << 30
	p := g.TownPlanNow()
	if p.House > 0 {
		if g.Plan(g.S.Town.Place).Buildings[p.House-1].Kind == stationHouse[kind][0] {
			return 0
		}
		return best
	}
	if d, ok := g.houseOf(g.S.Town.Place, kind); ok {
		best = Dist(d, from)
	}
	for _, n := range p.NPCs {
		if n.Role == stationHouse[kind][1] && n.House == 0 && g.NPCOut(n) {
			best = min(best, Dist(Point{X: n.X, Y: n.Y}, from))
		}
	}
	return best
}

// Near: die nächste bekannte Stelle.
type Near struct {
	P     Point
	Where string // AtTown, AtCamp, AtSpot, AtGrand, AtCrypt
	Place int    // Ort (nur AtTown)
	Dist  int    // Felder, im selben Ort Schritte
}

// NearStation: nächste bekannte Stelle dieser Art. ok ist falsch, wenn der
// Held noch keine kennt.
func (g *Game) NearStation(kind string) (Near, bool) {
	best, ok := Near{Dist: 1 << 30, Place: -1}, false
	add := func(n Near) {
		if n.Dist < best.Dist {
			best, ok = n, true
		}
	}
	if c := g.S.Crypt; c != nil {
		if p, found := g.forgeOn(); found && kind == StAnvil && g.CryptSeen(p.X, p.Y) && !g.ForgeUsed() {
			return Near{P: p, Where: AtCrypt, Place: -1, Dist: Dist(p, c.Pos)}, true
		}
	}
	if t := g.S.Town; t != nil {
		if d, found := g.houseOf(t.Place, kind); found && !g.FrozenPlace(t.Place) {
			return Near{P: d, Where: AtTown, Place: t.Place, Dist: g.houseDist(kind, Point{X: t.X, Y: t.Y})}, true
		}
	}
	for _, i := range g.S.World.Found {
		if i < 0 || i >= len(g.W.Places) || g.FrozenPlace(i) {
			continue
		}
		pl := g.W.Places[i]
		if pl.Kind == world.Village || pl.Kind == world.Town {
			p := Point{X: pl.X, Y: pl.Y}
			add(Near{P: p, Where: AtTown, Place: i, Dist: Dist(p, g.S.Pos)})
		}
	}
	if c := g.S.Hero.Camp; c != nil && c.has(kind) && !g.Deep() {
		add(Near{P: c.at(), Where: AtCamp, Place: -1, Dist: Dist(c.at(), g.S.Pos)})
	}
	for _, s := range g.Spots() {
		if s.Kind != kind || !g.Seen(s.P.X, s.P.Y) {
			continue
		}
		w := AtSpot
		if s.Grand {
			w = AtGrand
		}
		add(Near{P: s.P, Where: w, Place: -1, Dist: Dist(s.P, g.S.Pos)})
	}
	return best, ok
}

// CanGo: führt ein Weg zur nächsten Stelle dieser Art (Taste r)?
func (g *Game) CanGo(kind string) bool {
	if g.S.Battle != nil || g.NeedsHero() || g.StationHere(kind) != "" {
		return false
	}
	n, ok := g.NearStation(kind)
	return ok && (g.S.Crypt == nil || n.Where == AtCrypt)
}

// GoStation: zur nächsten bekannten Stelle gehen, im Ort bis vor die Tür, und
// die Liste dort wieder öffnen. Unterwegs gilt alles wie beim Reisen.
func (g *Game) GoStation(kind string) bool {
	if g.StationHere(kind) != "" {
		return false
	}
	n, ok := g.NearStation(kind)
	switch {
	case !ok:
		g.log(EvStationNo, kind, "none")
		return true
	case g.S.Crypt != nil && n.Where != AtCrypt:
		g.log(EvStationNo, kind, "crypt")
		return true
	}
	ui := g.S.UI
	g.S.UI.Screen = ""
	switch g.Plane() {
	case "gruft":
		// Schritt für Schritt: Gegner im Licht unterbrechen den Weg
		for _, k := range g.Route(n.P) {
			hp, mobs := g.S.Hero.HP, nearFoes(g)
			g.cryptStep(dirs[k])
			if g.S.Battle != nil || g.S.UI.Screen != "" || g.S.Crypt == nil || g.S.Hero.HP < hp || nearFoes(g) > mobs {
				return true
			}
		}
		return true
	case "welt":
		if n.P != g.S.Pos {
			g.Travel(Target{P: n.P, Place: n.Place, Spot: n.Where + ":" + kind, Dist: n.Dist})
		}
		if g.S.Pos != n.P || g.Plane() != "welt" || g.S.UI.Screen != "" || g.S.UI.Confirm != "" || g.NeedsHero() {
			return true
		}
		if n.Where == AtTown && !g.enterTown() {
			return true
		}
	}
	if g.S.Town != nil {
		if g.S.Town.House > 0 {
			g.leaveHouse()
		}
		if d, found := g.houseOf(g.S.Town.Place, kind); found {
			for range RouteMax { // Schritt für Schritt neu: Leute laufen dazwischen
				if g.StationHere(kind) != "" || g.S.Town == nil {
					break
				}
				keys := g.townRoute(d)
				if len(keys) == 0 {
					break
				}
				g.townKey(keys[0])
			}
		}
	}
	if g.StationHere(kind) != "" && g.S.Battle == nil && g.S.UI.Screen == "" {
		g.S.UI.Screen, g.S.UI.Sel, g.S.UI.Side, g.S.UI.Pick = ui.Screen, ui.Sel, ui.Side, ui.Pick
	}
	return true
}

// townRoute: Weg im Ort bis neben die Tür d (davor steht oft jemand).
func (g *Game) townRoute(d Point) []string {
	if keys := g.Route(d); keys != nil {
		return keys
	}
	var best []string
	for dy := -reachIn; dy <= reachIn; dy++ {
		for dx := -reachIn; dx <= reachIn; dx++ {
			p := Point{X: d.X + dx, Y: d.Y + dy}
			if g.NPCAt(g.TownPlanNow(), p.X, p.Y) >= 0 {
				continue
			}
			if keys := g.Route(p); keys != nil && (best == nil || len(keys) < len(best)) {
				best = keys
			}
		}
	}
	return best
}

func nearFoes(g *Game) int {
	n := 0
	for _, m := range g.S.Crypt.Mobs {
		if g.CryptVisible(m.X, m.Y) {
			n++
		}
	}
	return n
}

// openSpot: Enter an einer Stelle in der Wildnis öffnet die passende Liste.
func (g *Game) openSpot() bool {
	s, ok := g.SpotHere()
	if !ok {
		return false
	}
	g.openStation(s.Kind)
	return true
}

// openStation: Liste zur Stelle. Der Amboss zeigt gleich Sockel und Dienste,
// der Kessel die Rezepte mit der Auswahl auf dem ersten Trank.
func (g *Game) openStation(kind string) {
	ui := &g.S.UI
	ui.Sel, ui.Side, ui.Pick, ui.Confirm = 0, 0, 0, ""
	switch kind {
	case StFire:
		ui.Screen = ScrCook // gleich auf etwas, das man kochen kann
		ds := content.Get().Kitchen.Dishes
		ui.Sel = slices.IndexFunc(ds, func(d content.Dish) bool { return g.CookBlock(d) == "" })
		if ui.Sel < 0 {
			ui.Sel = max(0, slices.IndexFunc(ds, g.KnowsDish))
		}
	case StAnvil:
		ui.Screen, ui.Side = ScrCraft, 1
	default:
		ui.Screen = ScrCraft
		ui.Sel = max(0, slices.IndexFunc(g.KnownRecipes(), func(r content.Recipe) bool { return r.Station == StKettle }))
	}
}

// CraftStation: welche Stelle die gewählte Zeile der Werkbank braucht.
func (g *Game) CraftStation() string {
	if g.S.UI.Side == 0 {
		if rs := g.KnownRecipes(); len(rs) > 0 {
			if s := rs[min(max(g.S.UI.Sel, 0), len(rs)-1)].Station; s != "" {
				return s
			}
		}
	}
	return StAnvil
}

// ---------------------------------------------------------------- verlassene Schmiede

func forgeKey(place, floor int) string { return chestKey(place, floor) + ":s" }

// putForge: verlassene Schmiede in die obere rechte Ecke eines Raums.
func (g *Game) putForge(cells []CTile, rooms []room) {
	c := g.S.Crypt
	r := g.cryptRand(c.Place, c.Floor+500)
	if len(rooms) < 4 || g.InAbyss() || pick(r, 100) >= forgeOdds {
		return
	}
	rm := rooms[1+pick(r, len(rooms)-2)]
	if k := rm.Y*CryptW + rm.X + rm.W - 1; cells[k] == CFloor || cells[k] == CBones {
		cells[k] = CForge
	}
}

// forgeOn: Feld der Schmiede auf dieser Ebene.
func (g *Game) forgeOn() (Point, bool) {
	k := slices.Index(g.cryptCells(), CForge)
	return Point{X: k % CryptW, Y: k / CryptW}, k >= 0
}

// ForgeUsed: die Schmiede dieser Ebene ist schon hin.
func (g *Game) ForgeUsed() bool {
	c := g.S.Crypt
	return c != nil && slices.Contains(g.S.World.Shrines, forgeKey(c.Place, c.Floor))
}

// ForgeHere: brauchbare Schmiede unter dem Helden.
func (g *Game) ForgeHere() bool {
	c := g.S.Crypt
	return c != nil && g.CryptAt(c.Pos.X, c.Pos.Y) == CForge && !g.ForgeUsed()
}

func (g *Game) openForge() bool {
	if !g.ForgeHere() {
		return false
	}
	g.log(EvForgeSee, "", "")
	g.openStation(StAnvil)
	return true
}

// worked: am Amboss wurde etwas getan. In der Gruft ist er danach hin, und
// alles auf der Ebene außer dem Herrn hat es gehört.
func (g *Game) worked() {
	if g.StationHere(StAnvil) != AtCrypt {
		return
	}
	c := g.S.Crypt
	g.S.World.Shrines = append(g.S.World.Shrines, forgeKey(c.Place, c.Floor))
	g.S.UI.Screen, g.S.UI.Side, g.S.UI.Sel = "", 0, 0
	g.rouse()
	g.log(EvClang, "", "")
}

// rouse: Lärm weckt alles auf der Ebene außer dem Herrn. Ist kaum noch jemand
// da, kommt einer die Treppe herunter.
func (g *Game) rouse() {
	c, left := g.S.Crypt, 0
	for i := range c.Mobs {
		if !c.Mobs[i].Boss {
			c.Mobs[i].Awake = true
			left++
		}
	}
	if pool := g.cryptPool(); left < 2 && len(pool) > 0 {
		if k := slices.Index(g.cryptCells(), CUp); k >= 0 {
			if p := (Point{X: k % CryptW, Y: k / CryptW}); g.mobAt(p) < 0 && p != c.Pos {
				c.Mobs = append(c.Mobs, Mob{Enemy: pool[pick(g.leadRng(0x63), len(pool))].ID, X: p.X, Y: p.Y, N: 1, Awake: true})
			}
		}
	}
}

// wakeStep: Schritt eines geweckten Gegners auf dem kürzesten Weg zum Helden.
func (g *Game) wakeStep(i int) Point {
	c := g.S.Crypt
	from := Point{X: c.Mobs[i].X, Y: c.Mobs[i].Y}
	prev := map[Point]Point{c.Pos: c.Pos}
	for queue := []Point{c.Pos}; len(queue) > 0; queue = queue[1:] {
		for _, d := range dirs8 {
			p := Point{X: queue[0].X + d.X, Y: queue[0].Y + d.Y}
			if p == from {
				if queue[0] == c.Pos {
					return from
				}
				return queue[0]
			}
			if _, seen := prev[p]; seen || g.CryptAt(p.X, p.Y) == CWall || g.mobAt(p) >= 0 {
				continue
			}
			prev[p] = queue[0]
			queue = append(queue, p)
		}
	}
	return from
}
