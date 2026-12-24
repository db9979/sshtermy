package game

import (
	"cmp"
	"math/rand/v2"
	"slices"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/cellar"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Grüfte und Bosse (Meilenstein 8). Ruinen und Türme haben Gewölbe unter
// bzw. in sich: mehrere Ebenen aus Räumen und Gängen, Gegner, eine Truhe je
// Ebene und ganz unten (im Turm: oben) der Herr des Ortes. Die Ebenen
// entstehen fest aus Seed, Ort und Ebene; mitgespeichert wird nur, wo der
// Held steht, was er gesehen hat und wer noch lebt. Wer eine Gruft verlässt,
// findet beim nächsten Mal neue Wächter, aber geöffnete Truhen bleiben offen
// und ein besiegter Herr bleibt tot.

// Größe und Felder einer Ebene (Paket cellar).
const (
	CryptW = cellar.W
	CryptH = cellar.H

	CWall     = cellar.Wall
	CFloor    = cellar.Floor
	CUp       = cellar.Up
	CDown     = cellar.Down
	CChest    = cellar.Chest
	CAltar    = cellar.Altar
	CBones    = cellar.Bones
	CShrine   = cellar.Shrine
	CRiddle   = cellar.Riddle
	CForge    = cellar.Forge
	CPlinth   = cellar.Plinth
	NumCTiles = cellar.NumTiles
)

// CTile: Feld in einer Gruft.
type CTile = cellar.Tile

type room = cellar.Room

// Mob: Gegner in der Gruft.
type Mob struct {
	Enemy string `json:"enemy"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
	N     int    `json:"n,omitempty"` // Zahl der Gegner im Kampf
	Boss  bool   `json:"boss,omitempty"`
	Lead  string `json:"lead,omitempty"`  // Anführer: Eigenschaften mit Komma
	Awake bool   `json:"awake,omitempty"` // vom Lärm geweckt, sucht den Helden
}

// Crypt: der Held ist in einer Gruft.
type Crypt struct {
	Place   int      `json:"place"`
	Floor   int      `json:"floor"` // 0 = erste Ebene
	Pos     Point    `json:"pos"`
	Seen    []bool   `json:"seen"`
	Mobs    []Mob    `json:"mobs"`
	Fight   int      `json:"fight"` // Mob im laufenden Kampf (−1: keiner)
	Calm    int      `json:"calm,omitempty"`
	Riddles []Riddle `json:"riddles,omitempty"` // angefangene Rätsel dieses Besuchs
	cells   []CTile
}

// CryptDepth: Zahl der Ebenen eines Ortes (0: keine Gruft).
func (g *Game) CryptDepth(i int) int {
	if i < 0 || i >= len(g.W.Places) {
		return 0
	}
	if g.Deep() {
		if i == g.Camp() {
			return ShaftDepth
		}
		return 0
	}
	if p := g.planOf(i); p != nil && (g.W.Places[i].Kind == world.Ruin || g.W.Places[i].Kind == world.Tower) {
		return len(p.Levels)
	}
	switch g.W.Places[i].Kind {
	case world.Ruin:
		return 2
	case world.Tower:
		if i == g.FinalTower() {
			return 4
		}
		return 3
	}
	return 0
}

// FinalTower: der Turm des Salzlosen Königs (am weitesten vom Start).
func (g *Game) FinalTower() int {
	if g.Deep() {
		return g.Camp() // der Grund des Schachts
	}
	if s := g.Story(); s != nil && g.Tale() == TaleOwn {
		if i := g.W.PlaceAt(s.Final.At.X, s.Final.At.Y); i >= 0 && g.W.Places[i].Kind == world.Tower {
			return i
		}
	}
	best, bd := -1, -1
	for i, pl := range g.W.Places {
		if pl.Kind != world.Tower {
			continue
		}
		if d := Dist(g.W.Start, Point{X: pl.X, Y: pl.Y}); d > bd {
			best, bd = i, d
		}
	}
	return best
}

// lordOf: Art des Herrn, der dem Rang des Ortes entspricht. Je weiter der Ort
// vom Start liegt, desto stärker der Herr; der fernste Turm gehört dem
// Endgegner.
func (g *Game) lordOf(i int) (content.Enemy, bool) {
	if g.CryptDepth(i) == 0 {
		return content.Enemy{}, false
	}
	kind := "ruin"
	if g.W.Places[i].Kind == world.Tower {
		kind = "tower"
	}
	final := g.FinalTower()
	if e, ok := g.builtLord(i); ok && e.Boss {
		return e, true
	}
	var pool []content.Enemy
	for _, e := range g.wildlife() {
		if e.Boss && e.Home == kind && !e.Final {
			pool = append(pool, e)
		}
		if g.Tale() == TaleOwn {
			if i == final && e.ID == g.Story().Final.Boss {
				return e, true
			}
			continue
		}
		if e.Final && i == final && cmp.Or(e.Tale, TaleSalt) == g.Tale() && (g.Echo() == nil || e.ID == echoKind(g.Echo().Class)) {
			return e, true
		}
		if e.Final && e.Tale == TaleCrime && i == g.DenPlace() {
			return e, true
		}
	}
	if len(pool) == 0 {
		return content.Enemy{}, false
	}
	slices.SortStableFunc(pool, func(a, b content.Enemy) int { return a.Level - b.Level })
	// Rang des Ortes unter seinesgleichen nach Entfernung vom Start
	me := g.startDist(i)
	rank, n := 0, 0
	for j, pl := range g.W.Places {
		if pl.Kind != g.W.Places[i].Kind || j == final {
			continue
		}
		n++
		if d := g.startDist(j); d < me || d == me && j < i {
			rank++
		}
	}
	return pool[min(len(pool)-1, rank*len(pool)/max(1, n))], true
}

// startDist: Entfernung eines Ortes vom Start.
func (g *Game) startDist(i int) int {
	return Dist(g.W.Start, Point{X: g.W.Places[i].X, Y: g.W.Places[i].Y})
}

// lordPlaces: Orte, an denen ein echter Herr mit Siegel sitzt (dazu der König).
// Jeden Herrn gibt es nur einmal, an seinem Ort am nächsten zum Start. In
// älteren Ständen, die mehrere gleiche Herren kannten, zählt der schon
// besiegte.
func (g *Game) lordPlaces() []int {
	if g.lords != nil {
		return g.lords
	}
	at := map[string]int{}
	for i := range g.W.Places {
		e, ok := g.lordOf(i)
		chosen, built := g.builtLord(i)
		if !ok || built && !chosen.Boss { // hier wacht eine eigene Figur
			continue
		}
		j, seen := at[e.ID]
		if seen && !g.lordDown(j) && !g.lordDown(i) { // wo der Verfasser ihn haben will, geht vor
			if _, other := g.builtLord(j); built != other {
				if built {
					at[e.ID] = i
				}
				continue
			}
		}
		if !seen || !g.lordDown(j) && (g.lordDown(i) || g.startDist(i) < g.startDist(j)) {
			at[e.ID] = i
		}
	}
	g.lords = make([]int, 0, len(at))
	for _, i := range at {
		g.lords = append(g.lords, i)
	}
	slices.Sort(g.lords)
	return g.lords
}

// SealPlace: sitzt hier ein Herr mit Siegel (nicht der König)?
func (g *Game) SealPlace(i int) bool {
	return i != g.FinalTower() && slices.Contains(g.lordPlaces(), i)
}

// BossOf: wer ganz unten wartet. An sieben Orten ein Herr mit Siegel, im
// fernsten Turm der König, sonst ein Wächter: ein gestärkter Gruftbewohner,
// etwas schwächer als der Herr, der dem Ort entspräche.
func (g *Game) BossOf(i int) (content.Enemy, bool) {
	if e, ok := g.builtLord(i); ok && !e.Boss {
		return e, true
	}
	lord, ok := g.lordOf(i)
	if !ok || lord.Final || slices.Contains(g.lordPlaces(), i) {
		return lord, ok
	}
	var pool []content.Enemy
	for _, e := range g.wildlife() {
		if !e.Boss && slices.Contains(e.Biomes, "gruft") && e.Level < lord.Level {
			pool = append(pool, e)
		}
	}
	if len(pool) == 0 {
		return lord, true
	}
	// aus den drei stärksten, fest je Ort
	slices.SortStableFunc(pool, func(a, b content.Enemy) int { return b.Level - a.Level })
	pool = pool[:min(3, len(pool))]
	return boosted(pool[pick(g.cryptRand(i, 0x77), len(pool))], guardRank), true
}

// guardRank: so sehr ist ein Wächter gestärkt (wie ein Erzfeind).
const guardRank = 1

// lordDown: Herr dieses Ortes schon besiegt?
func (g *Game) lordDown(i int) bool { return slices.Contains(g.S.World.Bosses, i) }

// BossDown: Herr oder Wächter dieses Ortes schon besiegt?
func (g *Game) BossDown(i int) bool {
	return g.lordDown(i) || slices.Contains(g.S.World.Guards, i)
}

// cryptRand: fester Zufall je Ort und Ebene.
func (g *Game) cryptRand(place, floor int) *rand.PCG {
	return rand.NewPCG(splitmix(g.S.Seed.Value()^uint64(place)<<20^uint64(floor+1)<<44), 0xc4a7)
}

// layout: Räume und Gänge einer Ebene (ohne Gegner).
func (g *Game) layout(place, floor int) ([]CTile, []room) {
	cells, rooms := cellar.Layout(g.cryptRand(place, floor))
	cellar.Dress(g.cryptRand(place, floor+600), vaultShape[g.VaultAt(place, floor)], cells, rooms)
	return cells, rooms
}

// cryptCells: Felder der aktuellen Ebene samt Treppen, Truhe und Altar.
func (g *Game) cryptCells() []CTile {
	c := g.S.Crypt
	if c.cells != nil {
		return c.cells
	}
	if l := g.built(c.Place, c.Floor); l != nil {
		c.cells = l.Cells()
		for k, t := range c.cells {
			switch {
			case t == CDown && c.Floor+1 == g.CryptDepth(c.Place):
				c.cells[k] = CAltar
			case t == CChest && slices.Contains(g.S.World.Chests, chestKey(c.Place, c.Floor)):
				c.cells[k] = CFloor
			}
		}
		return c.cells
	}
	cells, rooms := g.layout(c.Place, c.Floor)
	first, last := rooms[0], rooms[len(rooms)-1]
	put := func(p Point, t CTile) { cells[p.Y*CryptW+p.X] = t }
	put(first.Center(), CUp)
	if c.Floor+1 < g.CryptDepth(c.Place) || g.InAbyss() {
		put(last.Center(), CDown)
	} else {
		put(last.Center(), CAltar)
	}
	if !slices.Contains(g.S.World.Chests, chestKey(c.Place, c.Floor)) && len(rooms) > 2 {
		rm := rooms[1+int(g.cryptRand(c.Place, c.Floor+100).Uint64()%uint64(len(rooms)-2))]
		put(Point{X: rm.X, Y: rm.Y}, CChest)
	}
	g.putShrine(cells, rooms)
	g.putRiddle(cells, rooms)
	g.putForge(cells, rooms)
	g.putHoard(cells, rooms)
	c.cells = cells
	return cells
}

func chestKey(place, floor int) string { return strconv.Itoa(place) + ":" + strconv.Itoa(floor) }

// CryptAt: Feld (außerhalb: Wand).
func (g *Game) CryptAt(x, y int) CTile {
	if g.S.Crypt == nil || x < 0 || y < 0 || x >= CryptW || y >= CryptH {
		return CWall
	}
	return g.cryptCells()[y*CryptW+x]
}

// InCrypt: Held ist in einer Gruft.
func (g *Game) InCrypt() bool { return g.S.Crypt != nil }

// enterCrypt: an einer Ruine oder einem Turm hinab (bzw. hinauf).
func (g *Game) enterCrypt() bool {
	i := g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y)
	if g.AbyssHere(i) {
		g.enterAbyss()
		return true
	}
	if g.CryptDepth(i) == 0 {
		g.log(EvCryptNo, "", "")
		return true
	}
	if !g.gateOpen(i) {
		return true
	}
	g.S.Crypt = &Crypt{Place: i, Fight: -1}
	first := 0
	if g.Deep() {
		first = g.Anchor()
	}
	g.newFloor(first, false)
	g.log(EvCryptIn, g.W.Places[i].Name, strconv.Itoa(g.CryptDepth(i)))
	return true
}

// newFloor: Ebene betreten (von oben bzw. von unten).
func (g *Game) newFloor(floor int, fromBelow bool) {
	c := g.S.Crypt
	c.Floor, c.cells, c.Mobs, c.Seen, c.Fight = floor, nil, nil, make([]bool, CryptW*CryptH), -1
	cells := g.cryptCells()
	want := CUp
	if fromBelow {
		want = CDown
	}
	for k, t := range cells {
		if t == want {
			c.Pos = Point{X: k % CryptW, Y: k / CryptW}
		}
	}
	// Wächter: fest je Besuch (Zug und Ebene), nicht je Welt
	r := rand.NewPCG(splitmix(g.S.Seed.Value()^uint64(c.Place)<<20^uint64(floor)<<36^uint64(g.S.Turn)), 0x6b07)
	_, rooms := g.layout(c.Place, floor)
	lvl, low := g.S.Hero.Level+floor/2, 0
	if g.Deep() && !g.InAbyss() {
		lvl = deepLevel(floor)
		low = lvl - 4
		g.S.World.Story.Best = max(g.S.World.Story.Best, floor)
		defer g.storyCheck()
	}
	count, deep := 2+floor, g.InAbyss()
	if g.Grade() >= 8 {
		count++
	}
	if deep {
		n := g.AbyssFloor()
		count += g.abyssMobs(n) - 2 - floor
		lvl, low = abyssStart, 3
	}
	var pool []content.Enemy
	for _, e := range g.wildlife() {
		if slices.Contains(e.Biomes, "gruft") && e.Level <= lvl+1 && e.Level >= low {
			pool = append(pool, e)
		}
	}
	if len(pool) == 0 {
		for _, e := range g.wildlife() {
			if slices.Contains(e.Biomes, "gruft") {
				pool = append(pool, e)
				break
			}
		}
	}
	pool = ownTwice(pool)
	level, throne := g.built(c.Place, floor), rooms[len(rooms)-1].Center()
	if level != nil {
		count, throne = -9, slot(cells, CAltar)
		for _, f := range level.Foes {
			m := Mob{Enemy: f.Kind, X: f.X, Y: f.Y, N: max(1, f.N)}
			if m.Enemy == "" {
				e := pool[pick(r, len(pool))]
				if m.Enemy = e.ID; e.Level+1 < lvl {
					m.N = 2
				}
			}
			c.Mobs = append(c.Mobs, m)
		}
	}
	for k := 0; k < count+pick(r, 2) && len(rooms) > 2; k++ {
		rm := rooms[1+pick(r, len(rooms)-2)]
		p := Point{X: rm.X + pick(r, rm.W), Y: rm.Y + pick(r, rm.H)}
		if cells[p.Y*CryptW+p.X] != CFloor && cells[p.Y*CryptW+p.X] != CBones || g.mobAt(p) >= 0 {
			continue
		}
		e := pool[pick(r, len(pool))]
		n := 1
		if e.Level+1 < lvl && !deep || deep && e.Level <= 5 {
			n = 2
		}
		c.Mobs = append(c.Mobs, Mob{Enemy: e.ID, X: p.X, Y: p.Y, N: n})
	}
	if lr := g.leadRng(0x54 + uint64(floor)); g.S.Hero.Level >= leadLevel {
		for k := range c.Mobs {
			if pick(lr, 100) < g.leadChance(leadCrypt) {
				e, _ := content.Get().Enemy(c.Mobs[k].Enemy)
				c.Mobs[k].Lead, c.Mobs[k].N = joinTraits(rollTraits(lr, g.S.Hero.Level, e.Level)), 1
			}
		}
	}
	if floor+1 == g.CryptDepth(c.Place) && !g.BossDown(c.Place) {
		if b, ok := g.BossOf(c.Place); ok {
			c.Mobs = append(c.Mobs, Mob{Enemy: b.ID, X: throne.X, Y: throne.Y, N: 1, Boss: true})
		}
	}
	if b, ok := g.DeepLord(floor); ok && g.Deep() && !deep && !g.DeepLordDown(floor) {
		last := rooms[len(rooms)-1].Center()
		c.Mobs = append(c.Mobs, Mob{Enemy: b.ID, X: last.X, Y: last.Y, N: 1, Boss: true})
	}
	if n := floor - AbyssBase; deep && !g.AbyssLordDown(n) {
		if b, ok := g.AbyssLord(n); ok {
			last := rooms[len(rooms)-1].Center()
			c.Mobs = append(c.Mobs, Mob{Enemy: b.ID, X: last.X, Y: last.Y, N: 1, Boss: true})
		}
	}
	g.cryptLook()
	g.deepGraves()
}

// slot: erstes Feld der Art t.
func slot(cells []CTile, t CTile) Point {
	k := max(slices.Index(cells, t), 0)
	return Point{X: k % CryptW, Y: k / CryptW}
}

func (g *Game) mobAt(p Point) int {
	for i, m := range g.S.Crypt.Mobs {
		if m.X == p.X && m.Y == p.Y {
			return i
		}
	}
	return -1
}

// MobAt: Gegner auf einem Feld der Gruft (−1: keiner).
func (g *Game) MobAt(x, y int) int {
	if g.S.Crypt == nil {
		return -1
	}
	return g.mobAt(Point{X: x, Y: y})
}

// cryptTorch: Sichtweite in der Gruft mit der Fackel.
const cryptTorch = 6

// CryptLight: Sichtweite in der Gruft (Fackel, Fackellicht reicht weiter).
func (g *Game) CryptLight() int {
	if g.moodIs(MoodDark) {
		if g.S.Light > 0 {
			return cryptTorch
		}
		return cryptTorch / 2
	}
	if g.S.Light > 0 {
		return cryptTorch + lightBonus
	}
	return cryptTorch
}

// CryptVisible: Feld gerade im Licht (Wände halten es auf).
func (g *Game) CryptVisible(x, y int) bool {
	c := g.S.Crypt
	p := Point{X: x, Y: y}
	if c == nil || Dist(c.Pos, p) > g.CryptLight() {
		return false
	}
	for _, q := range Line(c.Pos, p) {
		if q == p {
			return true
		}
		if g.CryptAt(q.X, q.Y) == CWall {
			return false
		}
	}
	return true
}

func (g *Game) cryptLook() {
	c := g.S.Crypt
	for y := c.Pos.Y - g.CryptLight(); y <= c.Pos.Y+g.CryptLight(); y++ {
		for x := c.Pos.X - g.CryptLight(); x <= c.Pos.X+g.CryptLight(); x++ {
			if x >= 0 && y >= 0 && x < CryptW && y < CryptH && g.CryptVisible(x, y) {
				c.Seen[y*CryptW+x] = true
			}
		}
	}
	for _, m := range c.Mobs {
		if m.Boss && g.CryptVisible(m.X, m.Y) && !slices.Contains(g.S.World.BossSeen, c.Place) {
			g.S.World.BossSeen = append(g.S.World.BossSeen, c.Place)
			g.log(EvBossSeen, m.Enemy, "")
		}
	}
}

// CryptSeen: Feld schon gesehen?
func (g *Game) CryptSeen(x, y int) bool {
	c := g.S.Crypt
	return c != nil && x >= 0 && y >= 0 && x < CryptW && y < CryptH && c.Seen[y*CryptW+x]
}

// cryptKey: Tasten in der Gruft (außer Bildschirmen und Kampf).
func (g *Game) cryptKey(k string) (bool, bool) {
	c := g.S.Crypt
	if d, ok := dirs[k]; ok {
		return true, g.cryptStep(d)
	}
	switch k {
	case ".", "5", "space":
		g.cryptRest()
		return true, true
	case "o":
		g.S.UI.NoMini = !g.S.UI.NoMini
		return true, true
	case "enter":
		return true, g.openShrine() || g.openRiddle() || g.openForge() || g.openHoard()
	case "<", ">":
		t := g.CryptAt(c.Pos.X, c.Pos.Y)
		if k == "<" && t == CUp || k == ">" && t == CDown {
			return true, g.cryptStairs(t)
		}
		g.log(EvCryptStairs, "", "")
		return true, true
	}
	return false, false
}

// Nach einem Sieg im Gewölbe: ein Teil von 1/cryptBreath der Kraft und so viele
// Schritte Ruhe.
const (
	cryptBreath = 4
	cryptCalm   = 2
)

// restWake: Rasten im Gewölbe weckt mit 1 zu n einen Gegner der Ebene.
const restWake = 30

// cryptRest: Atem holen im Gewölbe. Ohne Gegner im Licht kommen Leben und
// Kraft zurück wie im Freien, aber es kostet Fackel und Zeit, und manchmal
// hört einer den Helden. Ohne das hatten Zauberklassen ab der zweiten Ebene
// kein Mana mehr und keinen Weg, welches zu bekommen.
func (g *Game) cryptRest() {
	c, h := g.S.Crypt, &g.S.Hero
	g.S.Turn++
	g.S.Light = max(0, g.S.Light-1)
	calm := true
	var asleep []int
	for i, m := range c.Mobs {
		if m.Awake || !m.Boss && g.CryptVisible(m.X, m.Y) {
			calm = false
		} else if !m.Boss {
			asleep = append(asleep, i)
		}
	}
	if !calm {
		g.pass(1)
		g.cryptMobs()
		return
	}
	g.pass(10)
	if last := len(g.S.Log) - 1; last >= 0 && g.S.Log[last].Kind == EvWait {
		g.S.Log = g.S.Log[:last]
	}
	g.log(EvWait, "", "")
	h.HP, h.MP, h.SP = min(h.HP+1, h.MaxHP()), min(h.MP+1, h.MaxMP()), min(h.SP+2, h.MaxSP())
	if len(asleep) > 0 && pick(g.rng, restWake) == 0 {
		c.Mobs[asleep[pick(g.rng, len(asleep))]].Awake = true
		g.log(EvCryptWoke, "", "")
	}
	g.cryptMobs()
}

// cryptStep: ein Schritt in der Gruft.
func (g *Game) cryptStep(d Point) bool {
	c := g.S.Crypt
	n := Point{X: c.Pos.X + d.X, Y: c.Pos.Y + d.Y}
	if i := g.mobAt(n); i >= 0 {
		return g.cryptFight(i)
	}
	t := g.CryptAt(n.X, n.Y)
	if t == CWall {
		return false
	}
	c.Pos = n
	g.S.Turn++
	g.S.Light = max(0, g.S.Light-1)
	g.S.Hero.Stats.Steps++
	g.pass(1)
	switch t {
	case CChest:
		g.openChest()
	case CUp, CDown:
		g.cryptStairs(t)
		return true
	}
	g.cryptLook()
	if t == CShrine && g.openShrine() || t == CRiddle && g.openRiddle() || t == CForge && g.openForge() || t == CPlinth && g.openHoard() {
		return true
	}
	g.cryptMobs()
	return true
}

// cryptStairs: Treppe nehmen (Ebene 1 hinauf = hinaus).
func (g *Game) cryptStairs(t CTile) bool {
	c := g.S.Crypt
	if g.InAbyss() {
		g.abyssStairs(t)
		return true
	}
	switch {
	case t == CDown:
		g.newFloor(c.Floor+1, false)
		g.log(EvCryptFloor, strconv.Itoa(c.Floor+1), strconv.Itoa(g.CryptDepth(c.Place)))
	case c.Floor == 0 || g.Deep() && c.Floor%RopeEvery == 0: // hinaus, im Schacht am Seil
		g.leaveCrypt()
	default:
		g.newFloor(c.Floor-1, true)
		g.log(EvCryptFloor, strconv.Itoa(c.Floor+1), strconv.Itoa(g.CryptDepth(c.Place)))
	}
	return true
}

func (g *Game) leaveCrypt() {
	name := g.W.Places[g.S.Crypt.Place].Name
	g.S.Crypt = nil
	g.S.Calm = calmAfter
	g.log(EvCryptOut, name, "")
}

// openChest: Truhe auf dieser Ebene (einmal je Welt).
func (g *Game) openChest() {
	c := g.S.Crypt
	g.S.World.Chests = append(g.S.World.Chests, chestKey(c.Place, c.Floor))
	c.cells[c.Pos.Y*CryptW+c.Pos.X] = CFloor
	lvl := g.S.Hero.Level + 1 + c.Floor
	if g.InAbyss() {
		lvl = max(g.S.Hero.Level, min(AbyssLevel(g.AbyssFloor()), g.S.Hero.Level+5))
	}
	salt := 10 + 6*lvl
	if g.moodIs(MoodSalt) {
		salt *= 4
	}
	locks := g.S.Hero.Effect("locks") > 0 // flinke Finger finden das Geheimfach
	if locks {
		salt += salt / 2
	}
	g.S.Hero.Salt += salt
	g.log(EvCryptChest, strconv.Itoa(salt), "")
	g.gain(g.ownLoot(rollItem(g.rng, lvl, content.RarUncommon, content.RarSet)))
	g.gainMythic(mythCrypt)
	if pick(g.rng, 2) == 0 || locks {
		g.gain(rollUse(g.rng, lvl))
	}
	if pick(g.rng, 3) == 0 {
		g.gain(scrollItem(g.rng, lvl, false, g.S.Hero.Class))
	}
	if pick(g.rng, 2) == 0 {
		g.findPage()
	}
	g.findWord()
}

// cryptMobs: Gegner im Licht kommen näher; wer den Helden erreicht, kämpft.
func (g *Game) cryptMobs() {
	c := g.S.Crypt
	if c == nil || g.S.Battle != nil {
		return
	}
	if c.Calm > 0 {
		c.Calm--
		return
	}
	for i := range c.Mobs {
		m := &c.Mobs[i]
		if m.Boss || !m.Awake && !g.CryptVisible(m.X, m.Y) {
			continue // der Herr wartet an seinem Platz
		}
		if Dist(Point{X: m.X, Y: m.Y}, c.Pos) <= 1 {
			g.cryptFight(i)
			return
		}
		if m.Awake {
			p := g.wakeStep(i)
			m.X, m.Y = p.X, p.Y
			continue
		}
		best, bd := Point{X: m.X, Y: m.Y}, Dist(Point{X: m.X, Y: m.Y}, c.Pos)
		for _, d := range dirs8 {
			p := Point{X: m.X + d.X, Y: m.Y + d.Y}
			if t := g.CryptAt(p.X, p.Y); t == CWall || g.mobAt(p) >= 0 || p == c.Pos {
				continue
			}
			if dd := Dist(p, c.Pos); dd < bd {
				best, bd = p, dd
			}
		}
		m.X, m.Y = best.X, best.Y
	}
}

// cryptFight: Kampf mit Mob i (auf dem Gewölbeboden).
func (g *Game) cryptFight(i int) bool {
	c := g.S.Crypt
	m := c.Mobs[i]
	e, ok := content.Get().Enemy(m.Enemy)
	if !ok {
		c.Mobs = slices.Delete(c.Mobs, i, i+1)
		return true
	}
	c.Fight = i
	if m.Boss {
		g.log(EvBossFight, e.ID, "")
	}
	g.leadNext = goodTraits(m.Traits())
	if m.N > 1 {
		var pool []content.Enemy
		for _, x := range g.wildlife() {
			if slices.Contains(x.Biomes, "gruft") {
				pool = append(pool, x)
			}
		}
		g.mateNext = g.mateFor(e, pool)
	}
	ok = g.battleWith("gruft", e, max(1, m.N))
	if b := g.S.Battle; b != nil && m.Boss && !e.Boss {
		b.Units[1].Guard = true
		b.Units[1].HP = enemyOf(b.Units[1]).HP
	}
	if b := g.S.Battle; b != nil && m.Boss && g.Deep() && !g.InAbyss() && c.Floor < RopeEvery {
		// der erste Herr im Schacht trägt noch alte Wunden: bis hierher gab
		// es kaum Stufen und noch kein Seil
		b.Units[1].HP = b.Units[1].HP * firstLordHP / 100
	}
	return ok
}

// cryptBattleOver: nach einem Kampf in der Gruft.
func (g *Game) cryptBattleOver(won bool) {
	c := g.S.Crypt
	if c == nil || c.Fight < 0 || c.Fight >= len(c.Mobs) {
		return
	}
	m := c.Mobs[c.Fight]
	c.Fight = -1
	if !won {
		c.Calm = 3 // nach der Flucht ein paar Schritte Luft
		return
	}
	c.Mobs = slices.DeleteFunc(c.Mobs, func(x Mob) bool { return x == m })
	// durchatmen: ein Teil der Kraft kommt nach jedem Sieg zurück, sonst
	// steht eine Zauberklasse vor der nächsten Gruppe mit leeren Händen
	h := &g.S.Hero
	h.MP = min(h.MaxMP(), h.MP+(h.MaxMP()+cryptBreath-1)/cryptBreath)
	h.SP = min(h.MaxSP(), h.SP+(h.MaxSP()+cryptBreath-1)/cryptBreath)
	c.Calm = max(c.Calm, cryptCalm)
	if !m.Boss {
		return
	}
	e, _ := content.Get().Enemy(m.Enemy)
	if g.InAbyss() {
		g.abyssLordFalls(e)
		return
	}
	if g.Deep() && !e.Final {
		g.deepLordFalls(e)
		return
	}
	if !e.Boss {
		// Wächter: Beute, aber kein Siegel
		g.S.World.Guards = append(g.S.World.Guards, c.Place)
		g.log(EvGuardDown, e.ID, g.W.Places[c.Place].Name)
		g.gain(g.hoard(rollItem(g.rng, g.S.Hero.Level+1, content.RarRare, content.RarEpic)))
		g.gainMythic(mythGuard)
		g.gain(scrollItem(g.rng, g.S.Hero.Level+1, false, g.S.Hero.Class))
		return
	}
	g.S.World.Bosses = append(g.S.World.Bosses, c.Place)
	g.S.Hero.Stats.Bosses++
	g.log(EvBossDown, e.ID, g.W.Places[c.Place].Name)
	g.chronicle(EvBossDown, e.ID, g.S.Hero.Name)
	g.lordLoot(e)
	if !e.Final {
		g.findPage()
		g.gotSeal()
	}
	g.storyCheck()
	if e.Final {
		g.victory(e)
	}
}

// lordLoot: was ein Herr hinterlässt.
func (g *Game) lordLoot(e content.Enemy) {
	lvl := g.S.Hero.Level + 2
	g.gain(g.hoard(rollItem(g.rng, lvl, content.RarLegendary, content.RarSet)))
	if e.Final {
		g.gainMythic(mythKing)
	} else {
		g.gainMythic(mythLord)
	}
	if !e.Final {
		g.offerMutation()
	}
	g.gain(scrollItem(g.rng, lvl+2, true, g.S.Hero.Class)) // jeder Herr hütet ein Zauberbuch
}

// victory: der Endgegner ist gefallen. Der Sieg steht in den Hallen, der Held
// zieht weiter, und unter dem Ort öffnet sich der Abgrund (abyss.go).
func (g *Game) victory(e content.Enemy) {
	h := &g.S.Hero
	g.log(EvVictoryRun, h.Name, e.ID)
	r := g.report(EndVictory, e.ID, g.ending(), 0, 0)
	r.Own = g.ownReport()
	g.toHalls(r)
	g.chronicle(EvVictoryRun, h.Name, e.ID)
	place := g.S.Crypt.Place
	g.S.Crypt = nil
	h.Restore()
	h.Run = g.runID() // was jetzt noch kommt, ist ein neuer Eintrag in den Hallen
	g.S.Snap, g.S.Calm = true, calmAfter
	g.openAbyss(place)
	g.S.Death = &r
	g.S.UI.Screen, g.S.UI.Help, g.S.UI.Confirm = ScrDeath, false, ""
}

// sanitizeCrypt: nach dem Laden.
func (g *Game) sanitizeCrypt() {
	c := g.S.Crypt
	if c == nil {
		return
	}
	if g.CryptDepth(c.Place) == 0 || c.Floor < 0 || c.Floor >= g.CryptDepth(c.Place) && !(g.InAbyss() && g.AbyssHere(c.Place) && g.AbyssFloor() <= abyssMax) || len(c.Seen) != CryptW*CryptH ||
		c.Pos.X < 0 || c.Pos.Y < 0 || c.Pos.X >= CryptW || c.Pos.Y >= CryptH || g.CryptAt(c.Pos.X, c.Pos.Y) == CWall {
		g.S.Crypt = nil
		return
	}
	c.Mobs = slices.DeleteFunc(c.Mobs, func(m Mob) bool {
		_, ok := content.Get().Enemy(m.Enemy)
		return !ok || m.X < 0 || m.Y < 0 || m.X >= CryptW || m.Y >= CryptH || g.CryptAt(m.X, m.Y) == CWall || m.N < 0 || m.N > 3
	})
	if c.Fight >= len(c.Mobs) || g.S.Battle == nil {
		c.Fight = -1
	}
}
