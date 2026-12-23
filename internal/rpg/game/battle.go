package game

import (
	"slices"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/dice"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Kampf (Meilenstein 5): rundenbasiert auf einem kleinen Feld, das aus dem
// Gelände der Begegnung entsteht. Reihenfolge nach Initiative, der Held
// handelt mit einer Taste je Zug: gehen, angreifen (Gegner anrempeln),
// Fernangriff f auf das Ziel (Tab wechselt), warten. Wer über den Rand
// geht, flieht; Gegner daneben bekommen vorher einen freien Schlag.
//
// Gelände wirkt zusammen: Feuer entzündet Gras und Bäume und breitet sich
// aus, Kälte friert Wasser (und wer darin steht), ein Blitz springt durch
// zusammenhängendes Wasser auf alle, die darin stehen, auch den Helden.
// Bäume decken gegen Fernangriffe und versperren die Sicht, Schlamm und Eis
// machen verwundbar. Große Angriffe werden eine Runde vorher angesagt, die
// Felder stehen auf der Karte; wer sie verlässt, ist sicher.

// Größe des Kampffelds.
const (
	ArenaW = 15
	ArenaH = 9
)

// Terrain: ein Feld im Kampf.
type Terrain uint8

const (
	TFloor Terrain = iota // fester Boden
	TGrass
	TTree  // Deckung gegen Fernangriffe, versperrt die Sicht
	TRock  // nicht begehbar, versperrt die Sicht
	TWater // leitet Blitze, gefriert
	TMud   // −2 Rüstung
	TFire  // brennt: 1W6 Feuer am Zuganfang
	TIce   // −2 Rüstung, taut wieder
	TSand
	TAsh   // abgebrannt
	TOil   // Öl: −2 Rüstung, brennt auf einen Schlag
	TKeg   // Ölfass: rollt, wenn man dagegen geht, Feuer sprengt es
	TSpore // Giftpilze
	NumTerrain
)

// Unit: eine Figur im Kampf. Units[0] ist der Held (seine Lebenspunkte
// stehen im Helden).
type Unit struct {
	Enemy  string         `json:"enemy,omitempty"`
	N      int            `json:"n,omitempty"` // Nummer in der Anzeige (W1, W2 …)
	X      int            `json:"x"`
	Y      int            `json:"y"`
	HP     int            `json:"hp,omitempty"`
	Init   int            `json:"init"`
	Frozen int            `json:"frozen,omitempty"` // Runden festgefroren
	Wind   bool           `json:"wind,omitempty"`   // Ansage läuft: schlägt im nächsten Zug zu
	Area   []Point        `json:"area,omitempty"`   // Felder der Ansage
	Cool   int            `json:"cool,omitempty"`   // Runden bis zur nächsten Ansage
	Called bool           `json:"called,omitempty"` // Boss hat Hilfe gerufen
	Known  bool           `json:"known,omitempty"`  // Bestiarium: Lücken in der Deckung bekannt
	Weak   int            `json:"weak,omitempty"`   // Rüstung weniger (Zauber)
	WeakT  int            `json:"weak_t,omitempty"` // Restrunden davon
	Nem    int            `json:"nem,omitempty"`    // Erzfeind (Rang)
	Guard  bool           `json:"guard,omitempty"`  // Wächter einer Gruft
	Cond   map[string]int `json:"cond,omitempty"`   // Zustände: Kennung → Restrunden
	Hard   int            `json:"hard,omitempty"`   // Schwierigkeit des Laufs
	Pct    int            `json:"pct,omitempty"`    // Lebenspunkte in Prozent mehr (Geschichte)
	Lvl    int            `json:"lvl,omitempty"`    // Besatzung einer Siedlung auf dieser Stufe
	Echo   int            `json:"echo,omitempty"`   // Wiedergänger im Zweikampf (der wievielte)
	Deep   int            `json:"deep,omitempty"`   // von der Tiefe auf diese Stufe gehoben
	Struck bool           `json:"struck,omitempty"` // hat schon einmal zugeschlagen
	Gone   bool           `json:"gone,omitempty"`   // über den Rand entkommen
	Panic  bool           `json:"panic,omitempty"`  // läuft davon
	Traits []string       `json:"traits,omitempty"` // Anführer mit diesen Eigenschaften
	Phase  int            `json:"phase,omitempty"`  // Herr: Züge seit dem Phasenwechsel
	Moved  bool           `json:"moved,omitempty"`  // in diesem Zug gegangen (Blutung)
}

// Alive: Figur lebt noch (der Held: Lebenspunkte im Helden).
func (u Unit) Alive() bool { return u.Enemy == "" || u.HP > 0 }

// Battle: laufender Kampf (wird mitgespeichert, Parken mitten im Kampf geht).
type Battle struct {
	Talked  bool           `json:"talked,omitempty"` // schon geredet
	Shade   *Shade         `json:"shade,omitempty"`  // Geist eines Mitspielers
	Pal     *PalUnit       `json:"pal,omitempty"`    // Platz des Gefährten
	Biome   string         `json:"biome"`
	Cells   []Terrain      `json:"cells"`
	Timer   []uint8        `json:"timer"` // Restrunden für Feuer und Eis
	Units   []Unit         `json:"units"`
	Order   []int          `json:"order"` // Indizes in Units nach Initiative
	Cur     int            `json:"cur"`   // wer gerade dran ist (Index in Order)
	Round   int            `json:"round"`
	Target  int            `json:"target"` // Ziel für f (Index in Units)
	XP      int64          `json:"xp,omitempty"`
	Salt    int            `json:"salt,omitempty"`
	Loot    []Item         `json:"loot,omitempty"`     // Beute der Besiegten, kommt beim Sieg ins Gepäck
	Weather string         `json:"weather,omitempty"`  // Wetter beim Kampfbeginn
	Mats    map[string]int `json:"mats,omitempty"`     // Werkstoffe der Besiegten
	Shield  int            `json:"shield,omitempty"`   // Rüstung durch einen Schildzauber
	ShieldT int            `json:"shield_t,omitempty"` // Restrunden des Schilds
	Cool    map[string]int `json:"cool,omitempty"`     // Abklingzeit je Zauber in Runden
	Ambush  bool           `json:"ambush,omitempty"`   // Hinterhalt: Gegner stehen schon nah
	Tally   Tally          `json:"tally"`              // Zahlen für den Abschluss
	// mythische Kräfte (mythic.go)
	Casts  int  `json:"casts,omitempty"`  // gewirkte Zauber und Kniffe
	Struck bool `json:"struck,omitempty"` // erster Treffer schon gelandet
	Rose   bool `json:"rose,omitempty"`   // schon einmal wieder aufgestanden
	Gust   bool `json:"gust,omitempty"`   // zusätzlicher Zug schon gehabt
	// Talente (talents.go)
	Ally    string `json:"ally,omitempty"`    // Kniff, der den Helfer rief
	Riposte int    `json:"riposte,omitempty"` // Runde des letzten Gegenschlags
	Caught  int    `json:"caught,omitempty"`  // Runde des letzten gefangenen Pfeils
	// Fx: Treffer und Fehlschläge seit der letzten Eingabe (Schadenszahlen,
	// Aufblitzen); wird nicht gespeichert
	Fx []Fx `json:"-"`
	// Acts: wer das ausgelöst hat (für die Bewegung im Fenster); Seq zählt
	// die Eingaben, damit jede nur einmal gezeigt wird.
	Acts []Act  `json:"-"`
	Seq  uint64 `json:"-"`
	// Before: Leben zu Beginn dieses Zugs (siehe hurtHero)
	Before int `json:"-"`
}

// gritLevel: bis zu dieser Stufe stirbt niemand in einem Zug aus fast vollem
// Leben.
const gritLevel = 4

// Fx: ein sichtbarer Treffer im Kampf.
type Fx struct {
	Unit int    // Index in Units
	Dmg  int    // Schaden (0 bei Fehlschlag)
	Kind string // FxHit (Gegner getroffen), FxHurt (Held getroffen), FxMiss
	Act  int    // Nummer der Aktion dazu (Index in Acts + 1, 0 = keine)
}

// ByPal: eine Aktion des Gefährten (Act.By).
const ByPal = -1

// Act: wer etwas getan hat und wie es aussieht. Nur für die Anzeige, ändert
// nie etwas am Kampf.
type Act struct {
	By       int // Index in Units oder ByPal
	From, To Point
	Kind     string // ActMelee, ActShot oder die Art des Zaubers (Spell.Kind)
	Spell    string // Kennung des Zaubers
	El       string // Element
	Radius   int
}

// Arten der Aktionen ohne Zauber.
const (
	ActMelee = "melee" // Hieb, Biss
	ActShot  = "shot"  // Pfeil, Stein, Wurf
	ActThrow = "throw" // Flasche, Kugel
	ActMend  = "heal"  // ein Gegner oder der Gefährte heilt
	ActWave  = "wave"  // großer angesagter Angriff
	ActBlast = "blast" // Fass
	ActBolt  = "bolt"  // Zauber ohne Kennung (Stab, Gegner)
)

// Arten der Kampfeffekte.
const (
	FxHit  = "hit"
	FxHeal = "heal"
	FxHurt = "hurt"
	FxMiss = "miss"
)

// fx: Effekt für die Anzeige merken.
func (g *Game) fx(unit, dmg int, kind string) {
	b := g.S.Battle
	if b == nil {
		return
	}
	b.Tally.count(unit, dmg, kind)
	if len(b.Fx) < 32 {
		b.Fx = append(b.Fx, Fx{Unit: unit, Dmg: dmg, Kind: kind, Act: len(b.Acts)})
	}
}

// act: Aktion für die Anzeige merken; Treffer danach gehören dazu.
func (g *Game) act(a Act) {
	b := g.S.Battle
	if b == nil || len(b.Acts) >= 32 {
		return
	}
	if a.By >= 0 && a.By < len(b.Units) {
		a.From = b.Units[a.By].pos()
	} else if b.Pal != nil {
		a.From = b.Pal.pos()
	}
	b.Acts = append(b.Acts, a)
}

// At: Gelände eines Feldes (außerhalb: Fels).
func (b *Battle) At(x, y int) Terrain {
	if x < 0 || y < 0 || x >= ArenaW || y >= ArenaH {
		return TRock
	}
	return b.Cells[y*ArenaW+x]
}

func (b *Battle) set(x, y int, t Terrain, timer uint8) {
	if x < 0 || y < 0 || x >= ArenaW || y >= ArenaH {
		return
	}
	b.Cells[y*ArenaW+x], b.Timer[y*ArenaW+x] = t, timer
}

// UnitAt: Figur auf dem Feld (−1: keine).
func (b *Battle) UnitAt(x, y int) int {
	for i, u := range b.Units {
		if u.Alive() && u.X == x && u.Y == y {
			return i
		}
	}
	return -1
}

// Passable: Feld begehbar? Wasser nur für Schwimmer (Eis trägt alle).
func Passable(t Terrain) bool { return t != TRock && t != TWater && t != TKeg }

// passFor: begehbar für eine Figur, die schwimmen kann oder nicht.
func passFor(t Terrain, swim bool) bool { return Passable(t) || swim && t == TWater }

// reach: Weg von a nach b ohne Wasser und Fels (Figuren zählen nicht).
func (b *Battle) reach(a, to Point) bool {
	seen := make([]bool, ArenaW*ArenaH)
	q := []Point{a}
	seen[a.Y*ArenaW+a.X] = true
	for len(q) > 0 {
		p := q[0]
		q = q[1:]
		if p == to {
			return true
		}
		for _, d := range dirs8 {
			n := Point{X: p.X + d.X, Y: p.Y + d.Y}
			if n.X < 0 || n.Y < 0 || n.X >= ArenaW || n.Y >= ArenaH || seen[n.Y*ArenaW+n.X] {
				continue
			}
			if n != to && !Passable(b.At(n.X, n.Y)) {
				continue
			}
			seen[n.Y*ArenaW+n.X] = true
			q = append(q, n)
		}
	}
	return false
}

// Line: Felder zwischen a und b (ohne a, mit b), Bresenham.
func Line(a, b Point) []Point {
	var out []Point
	dx, dy := abs(b.X-a.X), -abs(b.Y-a.Y)
	sx, sy := sign(b.X-a.X), sign(b.Y-a.Y)
	e := dx + dy
	x, y := a.X, a.Y
	for x != b.X || y != b.Y {
		e2 := 2 * e
		if e2 >= dy {
			e += dy
			x += sx
		}
		if e2 <= dx {
			e += dx
			y += sy
		}
		out = append(out, Point{X: x, Y: y})
	}
	return out
}

// Sight: freie Schusslinie von a nach b (Bäume und Fels versperren sie)?
func (b *Battle) Sight(a, c Point) bool { return b.sight(a, c, false) }

// SpellSight: Zauber gehen durch Bäume, nur Fels hält sie auf.
func (b *Battle) SpellSight(a, c Point) bool { return b.sight(a, c, true) }

func (b *Battle) sight(a, c Point, spell bool) bool {
	l := Line(a, c)
	for _, p := range l[:max(0, len(l)-1)] {
		if t := b.At(p.X, p.Y); t == TRock || t == TTree && !spell {
			return false
		}
	}
	return true
}

// HeroSight: kann der Held mit f von a nach c treffen?
func (g *Game) HeroSight(a, c Point) bool {
	if g.S.Hero.class().Attack.Ranged.Kind == "spell" {
		return g.S.Battle.SpellSight(a, c)
	}
	return g.S.Battle.Sight(a, c)
}

// Dist: Abstand in Zügen (Diagonalen zählen eins).
func Dist(a, b Point) int { return max(abs(a.X-b.X), abs(a.Y-b.Y)) }

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func sign(x int) int {
	switch {
	case x > 0:
		return 1
	case x < 0:
		return -1
	}
	return 0
}

func (u Unit) pos() Point { return Point{X: u.X, Y: u.Y} }

// ---------------------------------------------------------------- Begegnung

// Ereignisse im Kampf.
const (
	EvEncounter = "encounter" // Arg: Gegner, Arg2: Anzahl
	EvAmbush    = "ambush"    // Arg: Gegner
	EvGrit      = "grit"      // ein Treffer hätte aus mehr als halbem Leben getötet
	EvHit       = "hit"       // Arg: Ziel, Arg2: Schaden; Wurf in roll
	EvMiss      = "miss"      // Arg: Ziel, Arg2: "Wurf/RK"
	EvHurt      = "hurt"      // Arg: Gegner, Arg2: Schaden
	EvDodge     = "dodge"     // Arg: Gegner
	EvKill      = "kill"      // Arg: Gegner
	EvVictory   = "victory"   // Arg: Erfahrung, Arg2: Salz
	EvFlee      = "flee"      //
	EvWindup    = "windup"    // Arg: Gegner, Arg2: Angriff
	EvSmash     = "smash"     // Arg: Gegner, Arg2: Schaden (0: ausgewichen)
	EvBurn      = "burn"      // Arg: Ziel ("" Held), Arg2: Schaden
	EvIgnite    = "ignite"    //
	EvFreeze    = "freeze"    // Arg: Zahl der Felder
	EvChain     = "chain"     // Arg: Zahl der Getroffenen
	EvNoRange   = "no_range"  // Arg: Reichweite
	EvNoSight   = "no_sight"  //
	EvNoMana    = "no_mana"   // Arg: Kosten
	EvFrozenHit = "frozen"    // Arg: Gegner
	EvNoTarget  = "no_target" //
)

// CauseCombat: im Kampf gefallen (CauseArg: Gegner).
const CauseCombat = "kampf"

// calmAfter: so viele Schritte nach Kampf, Flucht oder Siedlung ist Ruhe.
const calmAfter = 8

// encounterChance in Promille je Schritt.
func (g *Game) encounterChance(b world.Biome) int {
	c := 50
	if g.Night() {
		c += 40
	}
	if b == world.Forest || b == world.Swamp {
		c += 20
	}
	if g.Grade() >= 6 {
		c += c / 4
	}
	c = c * zoneChance[g.HeroZone()] * roamShare / 10000 // der Rest zieht sichtbar umher
	return c * (100 - min(10*g.S.Hero.Effect("stealth"), 50)) / 100
}

// maybeEncounter: nach einem Schritt in der Wildnis.
func (g *Game) maybeEncounter(b world.Biome) {
	if g.Deep() || b == world.Water {
		return // am Lager ist es ruhig, und auf dem Wasser auch
	}
	if g.S.Calm > 0 {
		g.S.Calm--
		return
	}
	if int(g.rng.Uint64()%1000) >= g.trackChance(g.encounterChance(b)) {
		return
	}
	g.startBattle(b)
}

// candidates: Gegner, die hier und jetzt passen.
func (g *Game) candidates(bk string) []content.Enemy { return g.candidatesIn(bk, g.HeroZone()) }

// wildKey: Gelände b als Kampffeld.
func wildKey(b world.Biome) string {
	if b == world.Mount {
		return "fels"
	}
	return biomeKey(b)
}

// startBattle: Begegnung im Gelände b.
func (g *Game) startBattle(b world.Biome) bool {
	bk := wildKey(b)
	cs := g.candidates(bk)
	if len(cs) == 0 {
		return false
	}
	if g.nemesisBattle(bk) {
		return true
	}
	e := cs[pick(g.rng, len(cs))]
	if id := g.TrackEnemy(g.S.Pos.X, g.S.Pos.Y); id != "" {
		for _, c := range cs {
			if c.ID == id {
				e = c // auf Spuren: der, der sie hinterließ
			}
		}
	}
	return g.wildBattle(bk, e, cs, true)
}

// wildBattle: Kampf im Freien gegen e und vielleicht andere aus cs. sneak: ein
// Hinterhalt ist möglich.
func (g *Game) wildBattle(bk string, e content.Enemy, cs []content.Enemy, sneak bool) bool {
	g.ambushNext = sneak && g.rollAmbush(bk)
	g.wildNext = g.WildLevel(e, g.S.Pos.X, g.S.Pos.Y)
	g.leadNext = g.wildLeader(g.wildNext)
	n := 1
	if g.wildNext < g.S.Hero.Level {
		n += pick(g.rng, 2)
	}
	if g.wildNext+2 < g.S.Hero.Level {
		n += pick(g.rng, 2)
	}
	if z := g.HeroZone(); z == ZoneDead && pick(g.rng, 100) < deadPairs || z == ZoneBad && pick(g.rng, 100) < badPairs {
		n = 2
	}
	if g.leadNext != nil {
		n = 1 // er kommt allein
	}
	if n > 1 {
		g.mateNext = g.mateFor(e, cs)
	}
	return g.battleWith(bk, e, n)
}

// summon: ein Boss ruft bei halben Lebenspunkten zwei Helfer.
func (g *Game) summon(i int, e content.Enemy) {
	b := g.S.Battle
	b.Units[i].Called = true
	add, ok := content.Get().Enemy(e.Summon)
	if !ok {
		return
	}
	n := 0
	for _, d := range dirs8 {
		p := Point{X: b.Units[i].X + d.X, Y: b.Units[i].Y + d.Y}
		if n == 2 || len(b.Units) >= 8 {
			break
		}
		if p.X < 0 || p.Y < 0 || p.X >= ArenaW || p.Y >= ArenaH || !passFor(b.At(p.X, p.Y), add.Swim) || b.busy(p.X, p.Y) {
			continue
		}
		b.Units = append(b.Units, Unit{Enemy: add.ID, N: len(b.Units), X: p.X, Y: p.Y, HP: add.HP})
		g.tuneUnits(b.Units[len(b.Units)-1:])
		b.Order = append(b.Order, len(b.Units)-1)
		n++
	}
	g.log(EvSummon, e.ID, strconv.Itoa(n))
}

// battleWith: Kampf gegen n Gegner der Art e auf Gelände bk.
func (g *Game) battleWith(bk string, e content.Enemy, n int) bool {
	n = min(max(n, 1), 3)
	if a := g.S.After; a != nil && a.Open {
		g.closeAfter()
	}
	if g.S.UI.Screen == ScrRise {
		g.S.UI.Screen = "" // kommt nach dem Kampf wieder
	}
	bt := g.arena(bk)
	bt.Weather = g.Weather()
	bt.Units = []Unit{{X: 1, Y: ArenaH / 2}}
	spots := []Point{{X: ArenaW - 2, Y: ArenaH / 2}, {X: ArenaW - 3, Y: ArenaH/2 - 2}, {X: ArenaW - 3, Y: ArenaH/2 + 2}}
	for i := range n {
		p := spots[i]
		if !e.Swim && bt.At(p.X, p.Y) == TWater {
			bt.set(p.X, p.Y, TFloor, 0)
		}
		bt.Units = append(bt.Units, Unit{Enemy: e.ID, N: i + 1, X: p.X, Y: p.Y, HP: e.HP})
	}
	mate := g.mateNext
	if g.mateNext = ""; mate != "" && n > 1 {
		u := &bt.Units[n]
		if m, _ := content.Get().Enemy(mate); m.Swim || bt.At(u.X, u.Y) != TWater {
			u.Enemy, u.N, u.HP = m.ID, 1, m.HP
		} else {
			mate = ""
		}
	}
	if g.stormNext > 0 {
		for i := 1; i < len(bt.Units); i++ {
			bt.Units[i].Lvl = g.stormNext
		}
		g.stormNext, e = 0, enemyOf(bt.Units[1])
	}
	if g.wildNext > e.Level { // Unland und Totenland heben schwache Gegner an
		for i := 1; i < len(bt.Units); i++ {
			bt.Units[i].Deep = g.wildNext
		}
		e = enemyOf(bt.Units[1])
	}
	g.wildNext = 0
	lead := g.leadNext
	if g.leadNext = nil; len(lead) > 0 {
		bt.Units[1].Traits = lead
	}
	if g.echoNext > 0 {
		bt.Units[1].Echo, g.echoNext = g.echoNext, 0
		e = enemyOf(bt.Units[1])
	}
	if g.ambushNext {
		g.ambushNext = false
		bt.Ambush = true
		for i := 1; i < len(bt.Units); i++ {
			u := &bt.Units[i]
			u.X -= AmbushShift
			if t := bt.At(u.X, u.Y); t == TRock || t == TTree || t == TWater && !e.Swim {
				bt.set(u.X, u.Y, TFloor, 0)
			}
		}
	}
	if !e.Boss { // Kämpfe gegen Herren bleiben frei von Zufällen
		g.furnish(bt, bk)
	}
	// Wasser trägt nur Schwimmer: der Held braucht zu jedem Gegner eine
	// Furt (Schlamm auf der geraden Linie), sonst stünde man getrennt
	for _, u := range bt.Units[1:] {
		if !bt.reach(bt.Units[0].pos(), u.pos()) {
			for _, p := range Line(bt.Units[0].pos(), u.pos()) {
				switch bt.At(p.X, p.Y) {
				case TWater:
					bt.set(p.X, p.Y, TMud, 0)
				case TRock, TKeg: // Fels neben Wasser: auch hier durch
					bt.set(p.X, p.Y, TFloor, 0)
				}
			}
		}
	}
	// Initiative: W20 + Geschick (Held mit Talent)
	h := &g.S.Hero
	bt.Units[0].Init = dice.D(g.rng, 20) + h.mod("dex") + h.Effect("initiative")
	for i := 1; i < len(bt.Units); i++ {
		bt.Units[i].Init = dice.D(g.rng, 20) + e.Level/2
	}
	if g.surpriseNext {
		g.surpriseNext = false
		if !e.Boss {
			bt.Units[0].Init = 99 // der Held hat sie kommen sehen, sie ihn nicht
			g.surprised = true
		}
	}
	bt.Order = make([]int, len(bt.Units))
	for i := range bt.Order {
		bt.Order[i] = i
	}
	slices.SortStableFunc(bt.Order, func(a, c int) int { return bt.Units[c].Init - bt.Units[a].Init })
	bt.Target = 1
	bt.Round = 1
	g.joinBattle(bt)
	if bt.Pal != nil {
		g.palNext = true
	}
	g.tuneUnits(bt.Units)
	g.palNext = false
	bt.Tally = Tally{StartHP: h.HP, StartMP: h.MP, StartSP: h.SP}
	g.S.Battle = bt
	if mate != "" && n > 1 {
		g.log(EvEncounter, e.ID, strconv.Itoa(n-1))
		g.log(EvMate, mate, "")
	} else {
		g.log(EvEncounter, e.ID, strconv.Itoa(n))
	}
	if len(lead) > 0 {
		g.log(EvLeader, e.ID, joinTraits(lead))
	}
	if bt.Ambush {
		g.log(EvAmbush, e.ID, "")
	}
	if g.surprised {
		g.surprised = false
		g.log(EvSurprise, e.ID, "")
	}
	g.battleTalents()
	g.advance()
	return true
}

// arena: Kampffeld aus dem Gelände.
func (g *Game) arena(bk string) *Battle {
	type mix struct {
		t Terrain
		p int // Promille
	}
	base := TGrass
	var extra []mix
	switch bk {
	case "wiese":
		extra = []mix{{TTree, 50}, {TRock, 20}, {TFloor, 120}}
	case "heide":
		base = TFloor
		extra = []mix{{TGrass, 350}, {TRock, 60}, {TTree, 40}}
	case "wald":
		extra = []mix{{TTree, 240}, {TFloor, 80}, {TMud, 30}}
	case "moor":
		base = TMud
		extra = []mix{{TWater, 260}, {TGrass, 200}, {TTree, 50}}
	case "sand":
		base = TSand
		extra = []mix{{TWater, 140}, {TRock, 40}, {TGrass, 40}}
	case "huegel":
		extra = []mix{{TRock, 120}, {TFloor, 200}}
	case "gruft":
		base = TFloor
		extra = []mix{{TRock, 90}, {TMud, 40}, {TAsh, 60}}
	default: // fels
		base = TFloor
		extra = []mix{{TRock, 170}, {TSand, 80}}
	}
	bt := &Battle{Biome: bk, Cells: make([]Terrain, ArenaW*ArenaH), Timer: make([]uint8, ArenaW*ArenaH)}
	for i := range bt.Cells {
		bt.Cells[i] = base
		r := int(g.rng.Uint64() % 1000)
		for _, m := range extra {
			if r < m.p {
				bt.Cells[i] = m.t
				break
			}
			r -= m.p
		}
	}
	// Wasser zusammenhängend: einzelne Pfützen wachsen zu Tümpeln
	for range 2 {
		next := slices.Clone(bt.Cells)
		for y := range ArenaH {
			for x := range ArenaW {
				w := 0
				for _, d := range dirs4 {
					if bt.At(x+d.X, y+d.Y) == TWater {
						w++
					}
				}
				if w >= 2 && bt.At(x, y) != TRock {
					next[y*ArenaW+x] = TWater
				}
			}
		}
		bt.Cells = next
	}
	// Start- und Gegnerfelder frei, Weg dazwischen sicher
	for y := ArenaH/2 - 1; y <= ArenaH/2+1; y++ {
		for x := range 3 {
			bt.set(x, y, base, 0)
		}
	}
	if base == TMud {
		bt.set(1, ArenaH/2, TGrass, 0)
	}
	for _, p := range []Point{{X: ArenaW - 2, Y: ArenaH / 2}, {X: ArenaW - 3, Y: ArenaH/2 - 2}, {X: ArenaW - 3, Y: ArenaH/2 + 2}} {
		if bt.At(p.X, p.Y) == TRock {
			bt.set(p.X, p.Y, base, 0)
		}
	}
	for x := range ArenaW { // Mittelgang ohne Fels
		if bt.At(x, ArenaH/2) == TRock {
			bt.set(x, ArenaH/2, TFloor, 0)
		}
	}
	return bt
}

var dirs4 = []Point{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}}
var dirs8 = []Point{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}, {X: 1, Y: 1}, {X: 1, Y: -1}, {X: -1, Y: 1}, {X: -1, Y: -1}}

// ---------------------------------------------------------------- Ablauf

// InBattle: läuft ein Kampf?
func (g *Game) InBattle() bool { return g.S.Battle != nil }

// enemy: Daten des Gegners einer Figur.
func enemyOf(u Unit) content.Enemy {
	e, _ := content.Get().Enemy(u.Enemy)
	r := u.Nem
	if u.Guard {
		r = guardRank
	}
	return phased(tuned(echoed(levelled(led(boosted(deepened(e, u.Deep), r), u.Traits), u.Lvl), u.Echo), u.Hard, u.Pct), u)
}

// prof: Übungsbonus.
func (h *Hero) prof() int { return 2 + (h.Level-1)/4 }

// HeroAC: Rüstung im Kampf (Gelände, Deckung bei Fernangriffen).
func (g *Game) HeroAC(ranged bool) int {
	b := g.S.Battle
	ac := g.S.Hero.AC()
	if b != nil {
		ac += terrainAC(b.At(b.Units[0].X, b.Units[0].Y), ranged)
		if b.ShieldT > 0 {
			ac += b.Shield
		}
		ac += b.condAC()
	}
	return ac
}

func terrainAC(t Terrain, ranged bool) int {
	switch {
	case t == TMud || t == TIce || t == TOil:
		return -2
	case t == TTree && ranged:
		return 2
	}
	return 0
}

// UnitAC: Rüstung eines Gegners im Kampf.
func (b *Battle) UnitAC(i int, ranged bool) int {
	u := b.Units[i]
	ac := enemyOf(u).AC + terrainAC(b.At(u.X, u.Y), ranged)
	if u.Frozen > 0 {
		ac -= 2
	}
	if u.WeakT > 0 {
		ac -= u.Weak
	}
	if u.Known {
		ac--
	}
	if b.Guarded(i) {
		ac += shieldAC
	}
	return ac
}

// MeleeBonus und RangedBonus: Trefferbonus des Helden.
func (g *Game) MeleeBonus() int {
	h := &g.S.Hero
	_, _, attr := g.MeleeDice()
	return h.prof() + h.mod(attr) + h.Effect("hit") + g.condHit()
}

func (g *Game) RangedBonus() int {
	h := &g.S.Hero
	r := h.Ranged()
	return h.prof() + h.mod(r.Attr) + h.Effect("hit") + h.Effect("hit_ranged") + g.condHit() - g.battleWeatherHit()
}

// battleWeatherHit: Abzug für Fernangriffe durch das Wetter dieses Kampfes.
func (g *Game) battleWeatherHit() int {
	if b := g.S.Battle; b != nil && !g.InCrypt() {
		return weatherHit(b.Weather)
	}
	return 0
}

// RangedReach: Reichweite von f.
func (g *Game) RangedReach() int {
	return g.S.Hero.Ranged().Range + g.S.Hero.Effect("range")
}

// Chance: Trefferchance in Prozent gegen Figur i (Nahkampf, wenn daneben).
func (g *Game) Chance(i int) (pct int, ranged bool) {
	b := g.S.Battle
	if b == nil || i <= 0 || i >= len(b.Units) || !b.Units[i].Alive() {
		return 0, false
	}
	if Dist(b.Units[0].pos(), b.Units[i].pos()) <= 1 {
		return dice.Chance(g.MeleeBonus(), b.UnitAC(i, false), g.heroAdv(false)), false
	}
	return dice.Chance(g.RangedBonus(), b.UnitAC(i, true), g.heroAdv(true)), true
}

// battleKey: Taste im Kampf.
func (g *Game) battleKey(k string) bool {
	if k == KeyFlee {
		return g.flee()
	}
	b := g.S.Battle
	b.Fx = b.Fx[:0] // Effekte gelten bis zur nächsten Eingabe
	b.Acts = b.Acts[:0]
	b.Seq++
	b.Before = g.S.Hero.HP
	if d, ok := dirs[k]; ok {
		return g.heroMove(d)
	}
	switch k {
	case "tab", "shift+tab":
		step := 1
		if k == "shift+tab" {
			step = -1
		}
		n := len(b.Units)
		for i := 1; i < n; i++ {
			j := ((b.Target-1+step*i)%(n-1)+(n-1))%(n-1) + 1
			if b.Units[j].Alive() {
				b.Target = j
				return true
			}
		}
		return false
	case "f":
		if sp, ok := g.S.Hero.ActiveSpell(); ok {
			return g.Cast(sp.ID)
		}
		return g.heroRanged()
	case "C":
		return g.palMode()
	case "a":
		return g.persuade()
	case "z":
		g.S.UI.Screen, g.S.UI.Sel = ScrSpells, g.activeIndex()
		return true
	case "w":
		return g.CycleSpell(1)
	case "W":
		return g.CycleSpell(-1)
	case "i":
		g.S.UI.Screen, g.S.UI.Sel, g.S.UI.Filter = ScrInv, 0, 0
		return true
	case ".", "5", "space":
		g.log(EvWait, "", "")
		g.endHeroTurn()
		return true
	}
	if ok, changed := g.quickKey(k); ok {
		return changed
	}
	return false
}

// heroMove: gehen, anrempeln oder über den Rand fliehen.
func (g *Game) heroMove(d Point) bool {
	b := g.S.Battle
	hu := &b.Units[0]
	n := Point{X: hu.X + d.X, Y: hu.Y + d.Y}
	if n.X < 0 || n.Y < 0 || n.X >= ArenaW || n.Y >= ArenaH {
		// Flucht: sie kostet Hiebe und Salz (FleePrice)
		if !g.payFlight() {
			return true
		}
		g.log(EvFlee, "", "")
		if n := g.S.World.Nemesis; n != nil && g.NemesisHere() {
			n.Met, n.Taunt = MetFled, ""
		}
		g.endBattle(false)
		return true
	}
	if i := b.UnitAt(n.X, n.Y); i > 0 {
		b.Target = i
		for range g.strikes() {
			if g.S.Battle != nil && b.Units[i].Alive() {
				g.heroMelee(i)
			}
		}
		if g.S.Battle != nil {
			g.endHeroTurn()
		}
		return true
	}
	if b.At(n.X, n.Y) == TKeg {
		g.rollKeg(n, d)
		if g.S.Battle != nil {
			g.endHeroTurn()
		}
		return true
	}
	if t := b.At(n.X, n.Y); !Passable(t) {
		if t == TWater {
			g.log(EvBlocked, biomeKey(world.Water), "")
		}
		return false
	}
	if b.PalAt(n.X, n.Y) { // Platz tauschen
		b.Pal.X, b.Pal.Y = hu.X, hu.Y
	}
	hu.X, hu.Y, hu.Moved = n.X, n.Y, true
	g.endHeroTurn()
	return true
}

func (g *Game) heroMelee(i int) {
	b := g.S.Battle
	h := &g.S.Hero
	n, die, attr := g.MeleeDice()
	g.act(Act{To: b.Units[i].pos(), Kind: ActMelee})
	ac := b.UnitAC(i, false)
	r := g.check(g.MeleeBonus(), ac, g.heroAdv(false))
	if !r.OK {
		g.fx(i, 0, FxMiss)
		g.log(EvMiss, b.Units[i].Enemy, strconv.Itoa(r.Total())+"/"+strconv.Itoa(ac))
		return
	}
	dmg := dice.Roll(g.rng, n, die) + h.mod(attr) + h.Effect("dmg")
	if g.crit(r, viaMelee) {
		dmg += dice.Roll(g.rng, n, die)
	}
	g.wear(EqWeapon, 6)
	g.damageUnit(i, max(1, dmg), "", r, ac)
	g.onHit(i, viaMelee)
	g.cleave(i, dmg)
	if g.S.Battle == b {
		g.leadThorns(i)
	}
}

// maxCrit: um so viel sinkt die Schwelle höchstens (je Schritt 5 %).
const maxCrit = 4

// crit: natürliche 20 (Talente und Ausrüstung senken die Schwelle).
func (g *Game) crit(r dice.Result, via string) bool {
	b := g.S.Battle
	first := b != nil && !b.Struck
	if first {
		b.Struck = true
	}
	first = first && g.S.Hero.Blessed("erstschlag")
	if first {
		g.log(EvPower, "erstschlag", "")
	}
	if !first && r.Die < 20-g.S.Hero.critSteps(via) {
		return false
	}
	if b != nil {
		b.Tally.Crits++
	}
	return true
}

// heroRanged: Fernangriff bzw. Zauber auf das Ziel.
func (g *Game) heroRanged() bool {
	b := g.S.Battle
	h := &g.S.Hero
	i := b.Target
	if i <= 0 || i >= len(b.Units) || !b.Units[i].Alive() {
		g.log(EvNoTarget, "", "")
		return true
	}
	ra := h.Ranged()
	from, to := b.Units[0].pos(), b.Units[i].pos()
	if Dist(from, to) > g.RangedReach() {
		g.log(EvNoRange, strconv.Itoa(g.RangedReach()), "")
		return true
	}
	if !g.HeroSight(from, to) {
		g.log(EvNoSight, "", "")
		return true
	}
	if ra.Cost > 0 && h.MP < ra.Cost {
		g.log(EvNoMana, strconv.Itoa(ra.Cost), "")
		return true
	}
	h.MP -= ra.Cost
	el := ra.Element
	if el == "wild" {
		el = []string{"fire", "cold", "lightning"}[pick(g.rng, 3)]
	}
	shot := ActShot
	if ra.Kind == "spell" {
		shot = ActBolt
	}
	g.act(Act{To: to, Kind: shot, El: el})
	ac := b.UnitAC(i, true)
	r := g.check(g.RangedBonus(), ac, g.heroAdv(true))
	via := viaBow
	if ra.Kind == "spell" {
		via = viaSpell
	}
	if r.OK {
		dmg := dice.Roll(g.rng, ra.N, ra.Die) + h.mod(ra.Attr)
		if ra.Kind == "spell" {
			dmg += h.Effect("spell_dmg")
		} else {
			dmg += h.Effect("dmg")
		}
		if g.crit(r, via) {
			dmg += dice.Roll(g.rng, ra.N, ra.Die)
		}
		if ra.Kind == "bow" {
			g.wear(EqWeapon, 6)
		}
		g.damageUnit(i, max(1, dmg), el, r, ac)
		g.onHit(i, via)
	} else {
		g.fx(i, 0, FxMiss)
		g.log(EvMiss, b.Units[i].Enemy, strconv.Itoa(r.Total())+"/"+strconv.Itoa(ac))
	}
	if ra.Kind != "spell" {
		g.secondArrow(i, ra)
	}
	if g.S.Battle != nil {
		g.element(el, to, r.OK)
		g.endHeroTurn()
	}
	return true
}

// damageUnit: Schaden an Gegner i (Widerstand halbiert, Schwäche verdoppelt).
func (g *Game) damageUnit(i, dmg int, el string, r dice.Result, ac int) {
	b := g.S.Battle
	u := &b.Units[i]
	e := enemyOf(*u)
	dmg = scaled(g.bonusDmg(i, dmg, el), el, e)
	u.HP -= dmg
	g.fx(i, dmg, FxHit)
	g.log(EvHit, u.Enemy, strconv.Itoa(dmg)+"|"+strconv.Itoa(r.Total())+"/"+strconv.Itoa(ac))
	if l := g.S.Hero.Effect("leech"); l > 0 {
		g.S.Hero.HP = min(g.S.Hero.MaxHP(), g.S.Hero.HP+max(1, dmg*l/100))
	}
	if u.HP <= 0 {
		g.kill(i)
	}
	g.leap(i, dmg, el, r, ac)
}

func scaled(dmg int, el string, e content.Enemy) int {
	switch {
	case el == "":
	case slices.Contains(e.Resist, el):
		dmg = max(1, dmg/2)
	case slices.Contains(e.Vuln, el):
		dmg *= 2
	}
	return dmg
}

func (g *Game) kill(i int) {
	b := g.S.Battle
	u := &b.Units[i]
	u.HP, u.Wind, u.Area = 0, false, nil
	e := enemyOf(*u)
	b.XP += e.XP
	b.Salt += e.Salt
	if g.S.Hero.Effect("pickpocket") > 0 {
		b.Salt += e.Salt / 2
	}
	if b.has(0, CondFrenzy) { // Blutrausch: jeder Tote hält ihn wach
		b.Units[0].Cond[CondFrenzy] += 2
	}
	g.dropFrom(e)
	g.matDrop(e)
	g.foodDrop(e)
	if u.Nem > 0 {
		g.nemesisDown()
	}
	g.leadDown(*u)
	g.killRep(e)
	g.questKill(e)
	g.S.Hero.Stats.Kills++
	g.beast(e.ID, 1)
	g.log(EvKill, u.Enemy, "")
	if h := &g.S.Hero; h.Blessed("ernte") && h.HP < h.MaxHP() {
		v := max(1, h.MaxHP()*15/100)
		h.HP = min(h.MaxHP(), h.HP+v)
		g.log(EvPower, "ernte", strconv.Itoa(v))
	}
	g.fallen()
}

// retarget: nächstes lebendes Ziel, das nächste zuerst.
func (g *Game) retarget() {
	b := g.S.Battle
	best, bd := -1, 1<<30
	for i := 1; i < len(b.Units); i++ {
		if b.Units[i].Alive() {
			if d := Dist(b.Units[0].pos(), b.Units[i].pos()); d < bd {
				best, bd = i, d
			}
		}
	}
	if best > 0 {
		b.Target = best
	}
}

// element: Wirkung auf das Gelände am Ziel.
func (g *Game) element(el string, at Point, hit bool) {
	b := g.S.Battle
	switch el {
	case "fire":
		switch b.At(at.X, at.Y) {
		case TGrass:
			if b.Weather == WRain {
				break // nasses Gras brennt nicht
			}
			b.set(at.X, at.Y, TFire, 3)
			g.log(EvIgnite, "", "")
		case TSpore:
			b.set(at.X, at.Y, TFire, 3)
		case TTree:
			b.set(at.X, at.Y, TFire, 5)
			g.log(EvIgnite, "", "")
		case TIce:
			b.set(at.X, at.Y, TWater, 0)
		}
		g.heat(at)
	case "cold":
		n := 0
		for _, d := range append([]Point{{}}, dirs8...) {
			p := Point{X: at.X + d.X, Y: at.Y + d.Y}
			switch b.At(p.X, p.Y) {
			case TWater:
				b.set(p.X, p.Y, TIce, 4)
				n++
				if i := b.UnitAt(p.X, p.Y); i > 0 && !slices.Contains(enemyOf(b.Units[i]).Resist, "cold") {
					b.Units[i].Frozen = 2
					g.log(EvFrozenHit, b.Units[i].Enemy, "")
				}
			case TFire:
				b.set(p.X, p.Y, TAsh, 0)
			}
		}
		if n > 0 {
			g.log(EvFreeze, strconv.Itoa(n), "")
		}
	case "lightning":
		if !hit || b.At(at.X, at.Y) != TWater {
			return
		}
		g.chain(at, 0)
	}
}

// chain: Blitz springt durch das Wasser um at auf alle darin (außer skip
// wurde schon getroffen: Index der getroffenen Figur).
func (g *Game) chain(at Point, dmgOverride int) {
	b := g.S.Battle
	water := b.waterFrom(at)
	hit := 0
	for i := range b.Units {
		u := b.Units[i]
		if !u.Alive() || !water[u.Y*ArenaW+u.X] || (u.X == at.X && u.Y == at.Y) {
			continue
		}
		dmg := dice.D(g.rng, 6)
		if dmgOverride > 0 {
			dmg = dmgOverride
		}
		hit++
		if i == 0 {
			g.hurtHero(dmg, "", "lightning")
			continue
		}
		dmg = scaled(dmg, "lightning", enemyOf(u))
		b.Units[i].HP -= dmg
		g.fx(i, dmg, FxHit)
		if b.Units[i].HP <= 0 {
			g.kill(i)
			if g.S.Battle == nil {
				break
			}
		}
	}
	if hit > 0 {
		g.log(EvChain, strconv.Itoa(hit), "")
	}
}

// waterFrom: zusammenhängendes Wasser um at.
func (b *Battle) waterFrom(at Point) []bool {
	seen := make([]bool, ArenaW*ArenaH)
	if b.At(at.X, at.Y) != TWater {
		return seen
	}
	stack := []Point{at}
	seen[at.Y*ArenaW+at.X] = true
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, d := range dirs4 {
			n := Point{X: p.X + d.X, Y: p.Y + d.Y}
			if b.At(n.X, n.Y) == TWater && !seen[n.Y*ArenaW+n.X] {
				seen[n.Y*ArenaW+n.X] = true
				stack = append(stack, n)
			}
		}
	}
	return seen
}

// hurtHero: Schaden am Helden (Talente mindern), Tod beendet den Kampf.
func (g *Game) hurtHero(dmg int, by, el string) {
	h := &g.S.Hero
	dmg = h.resist(dmg, el)
	dmg = max(1, dmg-h.Effect("dmg_reduce"))
	if by != "" && h.Effect("rage_dmg") > 0 && g.S.Battle != nil {
		g.buff(CondRage, 4) // der laufende Zug zählt nicht
	}
	if by != "" {
		g.wearArmor()
	}
	healthy := h.HP*2 > h.MaxHP()
	if b := g.S.Battle; b != nil && h.Level <= gritLevel && b.Before*10 >= h.MaxHP()*6 {
		healthy = true // Anfänger sterben auch an mehreren Treffern nicht aus fast vollem Leben
	}
	h.HP -= dmg
	g.fx(0, dmg, FxHurt)
	switch {
	case by != "":
		g.log(EvHurt, by, strconv.Itoa(dmg))
	case el == CondPoison || el == CondBleed:
		g.log(EvDot, "", el+"|"+strconv.Itoa(dmg))
	default:
		g.log(EvBurn, "", strconv.Itoa(dmg))
	}
	if h.HP <= 0 && healthy && g.S.Battle != nil {
		// kein Tod aus mehr als halbem Leben mit einem einzigen Treffer
		// (Testspieler: ein Glückstreffer soll nicht aus heiterem Himmel
		// töten); mehrere Treffer in einer Runde können es weiter
		g.S.Battle.Tally.Taken -= 1 - h.HP // zählt nur, was wirklich traf
		h.HP = 1
		g.log(EvGrit, by, "")
	}
	if b := g.S.Battle; h.HP <= 0 && b != nil && !b.Rose && h.Blessed("phoenix") {
		b.Rose = true
		h.HP = max(1, h.MaxHP()/5)
		g.log(EvPower, "phoenix", strconv.Itoa(h.HP))
	}
	if h.HP <= 0 && g.S.Battle != nil && !g.deathDoor() {
		nem := false
		for _, u := range g.S.Battle.Units[1:] {
			nem = nem || u.Nem > 0 && u.Enemy == by
		}
		g.S.After = g.aftermath(g.S.Battle, false) // v zeigt ihn nach dem Erwachen
		g.S.Battle = nil
		cause := by
		if cause == "" {
			cause = el
		}
		g.die(CauseCombat, cause, g.lastRoll, g.lastAC)
		if by != "" {
			g.markNemesis(by, nem)
		}
	}
	g.lastRoll, g.lastAC = 0, 0
}

// endHeroTurn: Held fertig, die anderen ziehen bis er wieder dran ist.
func (g *Game) endHeroTurn() {
	g.S.Turn++
	if g.S.Battle == nil {
		return
	}
	g.allyBite()
	g.palTurn()
	if g.S.Battle == nil {
		return
	}
	if hu := &g.S.Battle.Units[0]; hu.Cond[CondTime] > 0 { // die Zeit steht für die anderen
		if hu.Cond[CondTime]--; hu.Cond[CondTime] == 0 {
			delete(hu.Cond, CondTime)
		}
		return
	}
	g.S.Battle.tickCond(0)
	if b := g.S.Battle; !b.Gust && g.S.Hero.Blessed("wind") {
		b.Gust = true
		g.log(EvPower, "wind", "")
		return // gleich noch ein Zug
	}
	g.S.Battle.Cur++
	g.advance()
}

// advance: Gegner ziehen, bis der Held dran ist (oder der Kampf endet).
func (g *Game) advance() {
	for guard := 0; guard < 200; guard++ {
		b := g.S.Battle
		if b == nil {
			return
		}
		if b.Cur >= len(b.Order) {
			b.Cur = 0
			b.Round++
			g.tickTerrain()
			if g.S.Battle == nil {
				return
			}
		}
		i := b.Order[b.Cur]
		u := &b.Units[i]
		if !u.Alive() {
			b.Cur++
			continue
		}
		g.spores(i)
		// Feuer unter den Füßen
		if b.At(u.X, u.Y) == TFire {
			dmg := dice.D(g.rng, 6)
			if i == 0 {
				g.hurtHero(dmg, "", "fire")
				if g.S.Battle == nil {
					return
				}
			} else {
				dmg = scaled(dmg, "fire", enemyOf(*u))
				u.HP -= dmg
				g.fx(i, dmg, FxHit)
				g.log(EvBurn, u.Enemy, strconv.Itoa(dmg))
				if u.HP <= 0 {
					g.kill(i)
					if g.S.Battle == nil {
						return
					}
					b.Cur++
					continue
				}
			}
		}
		if !g.dots(i) {
			if g.S.Battle == nil {
				return
			}
			b.Cur++
			continue
		}
		if i == 0 && !b.has(0, CondStun) {
			return // Held ist dran
		}
		switch {
		case i == 0:
			g.log(EvStuns, "", "")
			b.Units[0].setCond(CondSteady, 3)
		case b.has(i, CondStun):
		default:
			g.enemyTurn(i)
		}
		if g.S.Battle == nil {
			return
		}
		b.tickCond(i)
		b.Cur++
	}
}

// tickTerrain: Rundenende: Feuer breitet sich aus und brennt ab, Eis taut.
func (g *Game) tickTerrain() {
	b := g.S.Battle
	var spread []Point
	for y := range ArenaH { // Öl und Fässer neben Flammen
		for x := range ArenaW {
			if b.At(x, y) == TFire {
				if g.heat(Point{X: x, Y: y}); g.S.Battle != b {
					return
				}
			}
		}
	}
	for y := range ArenaH {
		for x := range ArenaW {
			k := y*ArenaW + x
			switch b.Cells[k] {
			case TFire:
				for _, d := range dirs4 {
					if t := b.At(x+d.X, y+d.Y); (t == TGrass || t == TTree || t == TSpore) && pick(g.rng, 3) == 0 {
						spread = append(spread, Point{X: x + d.X, Y: y + d.Y})
					}
				}
				if b.Timer[k]--; b.Timer[k] == 0 || b.Timer[k] > 10 {
					b.Cells[k], b.Timer[k] = TAsh, 0
				}
			case TIce:
				if b.Timer[k]--; b.Timer[k] == 0 || b.Timer[k] > 10 {
					// unter einer Figur taut es erst, wenn sie weg ist
					if b.PalAt(x, y) {
						b.Timer[k] = 1
						break
					}
					if u := b.UnitAt(x, y); u >= 0 && (u == 0 || !enemyOf(b.Units[u]).Swim) {
						b.Timer[k] = 1
						break
					}
					b.Cells[k], b.Timer[k] = TWater, 0
				}
			}
		}
	}
	for _, p := range spread {
		t := uint8(3)
		if b.At(p.X, p.Y) == TTree {
			t = 5
		}
		b.set(p.X, p.Y, TFire, t)
	}
	for i := range b.Units {
		if b.Units[i].Cool > 0 {
			b.Units[i].Cool--
		}
		if b.Units[i].WeakT > 0 {
			b.Units[i].WeakT--
		}
	}
	if b.ShieldT > 0 {
		b.ShieldT--
	}
	for id, n := range b.Cool {
		if n <= 1 {
			delete(b.Cool, id)
		} else {
			b.Cool[id] = n - 1
		}
	}
}

// enemyTurn: ein Gegner zieht.
func (g *Game) enemyTurn(i int) {
	b := g.S.Battle
	u := &b.Units[i]
	e := enemyOf(*u)
	if u.Frozen > 0 {
		u.Frozen--
		return
	}
	if len(u.Traits) > 0 && g.leadTurn(i, e) {
		return
	}
	if g.phaseTurn(i, e) {
		return
	}
	u = &b.Units[i]
	if e.Summon != "" && !u.Called && u.HP*2 <= e.HP {
		g.summon(i, e)
		return
	}
	hero := b.Units[0].pos()
	if u.Wind {
		// angesagter Angriff trifft, wer noch auf den Feldern steht
		u.Wind = false
		area := u.Area
		u.Area, u.Cool = nil, 3
		g.act(Act{By: i, To: b.Units[0].pos(), Kind: ActWave, El: enemyOf(*u).Element, Radius: 2})
		if p := b.Pal; p != nil && slices.Contains(area, p.pos()) {
			g.hurtPal(dice.Roll(g.rng, e.Telegraph.N, e.Telegraph.Die), u.Enemy)
		}
		if slices.Contains(area, hero) {
			dmg := dice.Roll(g.rng, e.Telegraph.N, e.Telegraph.Die)
			dmg = max(1, dmg*(10-min(g.S.Hero.Effect("save"), 5))/10)
			g.log(EvSmash, u.Enemy, strconv.Itoa(dmg))
			g.hurtHero(dmg, u.Enemy, "")
		} else {
			g.log(EvSmash, u.Enemy, "0")
		}
		return
	}
	if b.has(i, CondFear) && !e.Boss {
		g.stepAway(i, e)
		return
	}
	if g.roleTurn(i, e) {
		return
	}
	d := Dist(u.pos(), hero)
	if tg := e.Telegraph; tg != nil && u.Cool == 0 && d <= tg.Len && (pick(g.rng, 2) == 0 || u.Hard > 0) {
		u.Wind = true
		u.Area = shapeArea(tg.Shape, tg.Len, u.pos(), hero)
		g.log(EvWindup, u.Enemy, "")
		return
	}
	if u.Hard > 0 && e.Range > 1 && d <= 1 && !e.Boss && u.Frozen == 0 {
		g.stepAway(i, e) // kluge Schützen suchen Abstand
		d = Dist(u.pos(), hero)
	}
	if g.foePal(i, e) {
		return
	}
	if d <= e.Range && (d <= 1 || b.Sight(u.pos(), hero)) {
		g.enemyAttack(i)
		return
	}
	// näher heran (Fernkämpfer bis in Reichweite mit Sicht)
	speed := e.Speed
	if b.has(i, CondSlow) {
		speed = min(speed-1, 1) // wer nur ein Feld weit kommt, bleibt stehen
	}
	for range speed {
		next, ok := b.stepToward(*u, hero, e.Swim)
		if !ok {
			break
		}
		u.X, u.Y, u.Moved = next.X, next.Y, true
		if dd := Dist(u.pos(), hero); dd <= 1 || dd <= e.Range && b.Sight(u.pos(), hero) {
			break
		}
	}
}

// enemyAttack: Gegner i greift den Helden an.
func (g *Game) enemyAttack(i int) {
	b := g.S.Battle
	u := b.Units[i]
	ranged := Dist(u.pos(), b.Units[0].pos()) > 1
	e := b.foe(i, ranged)
	b.Units[i].Struck = true
	how := ActMelee
	switch {
	case ranged && e.Element != "":
		how = ActBolt
	case ranged:
		how = ActShot
	}
	g.act(Act{By: i, To: b.Units[0].pos(), Kind: how, El: e.Element})
	ac := g.HeroAC(ranged)
	hit := e.Hit
	if ranged {
		hit -= g.battleWeatherHit()
	}
	h := &g.S.Hero
	if ranged && h.Effect("arrow_catch") > 0 && b.Caught != b.Round {
		b.Caught = b.Round
		g.fx(0, 0, FxMiss)
		g.log(EvProc, "arrow_catch", u.Enemy)
		return
	}
	r := dice.Check(g.rng, hit, ac, g.enemyAdv(i, ranged))
	if !r.OK {
		g.fx(0, 0, FxMiss)
		g.log(EvMiss, "", u.Enemy+"|"+strconv.Itoa(r.Total())+"/"+strconv.Itoa(ac))
		g.riposte(i)
		return
	}
	if n := h.Effect("block"); n > 0 && !ranged && pick(g.rng, 100) < min(n, 40) {
		g.fx(0, 0, FxMiss)
		g.log(EvProc, "block", u.Enemy)
		return
	}
	if b.has(0, CondWard) {
		delete(b.Units[0].Cond, CondWard)
		g.fx(0, 0, FxMiss)
		g.log(EvProc, "ward", u.Enemy)
		return
	}
	if dg := g.S.Hero.Effect("dodge"); dg > 0 && int(g.rng.Uint64()%100) < min(dg, 40) {
		g.fx(0, 0, FxMiss)
		g.log(EvDodge, u.Enemy, "")
		return
	}
	dmg := dice.Roll(g.rng, e.Dmg.N, e.Dmg.Die) + e.Dmg.Bonus
	if r.Die == 20 {
		dmg += dice.Roll(g.rng, e.Dmg.N, e.Dmg.Die)
	}
	g.lastRoll, g.lastAC = r.Total(), ac
	g.hurtHero(max(1, dmg), u.Enemy, e.Element)
	g.leadDrain(i, dmg)
	g.phaseLeech(i, dmg)
	if n := h.Effect("thorns"); n > 0 && !ranged && g.S.Battle != nil {
		g.log(EvProc, "thorns", u.Enemy)
		if !g.hurtUnit(i, n, "") {
			return
		}
	}
	g.afflict(i)
	if !ranged {
		g.shove(i)
	}
	if g.S.Battle != nil && g.S.Hero.Blessed("spiegel") {
		back := max(1, dmg/6)
		g.log(EvPower, "spiegel", strconv.Itoa(back))
		b.Units[i].HP -= back
		g.fx(i, back, FxHit)
		if b.Units[i].HP <= 0 {
			g.kill(i)
			return
		}
	}
	if g.S.Battle != nil && e.Element != "" {
		hp := b.Units[0].pos()
		switch {
		case e.Element == "lightning" && b.At(hp.X, hp.Y) == TWater:
			g.chain(hp, 0)
		case e.Element == "fire":
			g.element("fire", hp, true)
		}
	}
}

// stepToward: ein Feld näher an das Ziel (Breitensuche, Figuren sind im Weg).
func (b *Battle) stepToward(u Unit, to Point, swim bool) (Point, bool) {
	start := u.pos()
	prev := make([]int, ArenaW*ArenaH)
	for i := range prev {
		prev[i] = -1
	}
	key := func(p Point) int { return p.Y*ArenaW + p.X }
	prev[key(start)] = key(start)
	q := []Point{start}
	found := false
	var end Point
	for len(q) > 0 && !found {
		p := q[0]
		q = q[1:]
		for _, d := range dirs8 {
			n := Point{X: p.X + d.X, Y: p.Y + d.Y}
			if n.X < 0 || n.Y < 0 || n.X >= ArenaW || n.Y >= ArenaH || prev[key(n)] >= 0 {
				continue
			}
			if Dist(n, to) == 0 {
				found, end = true, p
				break
			}
			t := b.At(n.X, n.Y)
			if !passFor(t, swim) || b.busy(n.X, n.Y) || t == TFire {
				continue
			}
			prev[key(n)] = key(p)
			q = append(q, n)
		}
	}
	if !found || end == start {
		return start, false
	}
	// zurück bis zum ersten Schritt
	k := key(end)
	for prev[k] != key(start) {
		k = prev[k]
	}
	return Point{X: k % ArenaW, Y: k / ArenaW}, true
}

// shapeArea: Felder eines angesagten Angriffs.
func shapeArea(shape string, n int, from, to Point) []Point {
	dx, dy := sign(to.X-from.X), sign(to.Y-from.Y)
	var out []Point
	add := func(p Point) {
		if p.X >= 0 && p.Y >= 0 && p.X < ArenaW && p.Y < ArenaH && !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	switch shape {
	case "ring":
		for y := -n; y <= n; y++ {
			for x := -n; x <= n; x++ {
				if x != 0 || y != 0 {
					add(Point{X: from.X + x, Y: from.Y + y})
				}
			}
		}
	case "cone":
		for s := 1; s <= n; s++ {
			c := Point{X: from.X + dx*s, Y: from.Y + dy*s}
			add(c)
			// quer zur Richtung verbreitern
			px, py := -dy, dx
			if dx != 0 && dy != 0 {
				px, py = dx, 0
				add(Point{X: c.X - dx, Y: c.Y})
				add(Point{X: c.X, Y: c.Y - dy})
				continue
			}
			for w := 1; w <= s; w++ {
				add(Point{X: c.X + px*w, Y: c.Y + py*w})
				add(Point{X: c.X - px*w, Y: c.Y - py*w})
			}
		}
	default: // line
		for s := 1; s <= n; s++ {
			add(Point{X: from.X + dx*s, Y: from.Y + dy*s})
		}
	}
	return out
}

// endBattle: Sieg (Erfahrung, Salz) oder Flucht.
func (g *Game) endBattle(won bool) {
	b := g.S.Battle
	a := g.aftermath(b, won)
	g.S.Battle = nil
	g.S.Calm = calmAfter
	known := len(g.S.Hero.Spells)
	g.looting = a
	if won {
		if g.Deep() {
			b.XP = b.XP * deepXP / 100
		}
		g.palWon(b)
		b.XP = g.boonXP(g.loreXP(b.XP))
		a.XP, a.Salt, a.Mats = b.XP, b.Salt, b.Mats
		g.S.Hero.Salt += b.Salt
		g.log(EvVictory, strconv.FormatInt(b.XP, 10), strconv.Itoa(b.Salt))
		if g.climbLevels(b.XP) > 0 {
			a.Level = g.S.Hero.Level
		}
		for _, it := range b.Loot {
			g.gain(it)
		}
		g.takeBattleMats(b.Mats)
		g.identifyWorn()
	}
	g.boonFight()
	g.mealFight()
	g.cryptBattleOver(won)
	switch {
	case !won:
	case b.Shade != nil:
		g.shadeWon(b.Shade)
	case b.Units[1].Echo > 0:
		g.duelWon()
	}
	if won && b.Units[1].Lvl > 0 {
		g.stormWon()
	}
	g.looting = nil
	if g.NeedsHero() || g.S.Death != nil {
		return // der König ist gefallen: dort steht der Bericht
	}
	if n := len(g.S.Hero.Spells); n > known {
		a.Learnt = slices.Clone(g.S.Hero.Spells[known:])
	}
	g.showAfter(a)
}

// Fight: Kampf von Hand auslösen (Tests, später Ruinen/Grüfte).
func (g *Game) Fight() bool {
	if g.InBattle() || g.NeedsHero() {
		return false
	}
	return g.startBattle(g.W.At(g.S.Pos.X, g.S.Pos.Y).Biome)
}

// pick: Zufallszahl 0 … n−1 (nur PCG.Uint64, fest über Go-Versionen).
func pick(r interface{ Uint64() uint64 }, n int) int { return int(r.Uint64() % uint64(n)) }

// valid: geladener Kampf passt zusammen (sonst wird er verworfen).
func (b *Battle) valid() bool {
	if len(b.Cells) != ArenaW*ArenaH || len(b.Timer) != ArenaW*ArenaH || len(b.Units) < 2 || len(b.Units) > 8 || len(b.Order) != len(b.Units) {
		return false
	}
	if b.Units[0].Enemy != "" {
		return false
	}
	for i, u := range b.Units {
		if u.X < 0 || u.Y < 0 || u.X >= ArenaW || u.Y >= ArenaH {
			return false
		}
		if i > 0 {
			if _, ok := content.Get().Enemy(u.Enemy); !ok {
				return false
			}
		}
	}
	for _, t := range b.Cells {
		if t >= NumTerrain {
			return false
		}
	}
	for i := range b.Units {
		b.Units[i].sanitizeConds()
	}
	loot := b.Loot[:0:0]
	for _, it := range b.Loot {
		if it.valid() {
			loot = append(loot, it)
		}
	}
	b.Loot = loot
	for id, n := range b.Mats {
		if !content.Get().Pouch(id) || n <= 0 {
			delete(b.Mats, id)
		}
	}
	seen := map[int]bool{}
	for _, o := range b.Order {
		if o < 0 || o >= len(b.Units) || seen[o] {
			return false
		}
		seen[o] = true
	}
	b.Cur = min(max(b.Cur, 0), len(b.Order))
	if b.Target <= 0 || b.Target >= len(b.Units) {
		b.Target = 1
	}
	return true
}
