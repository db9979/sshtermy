package game

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/dice"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// fight: Kampf auf einer Wiese bzw. im Gelände des Helden.
func fight(t *testing.T, g *Game) *Battle {
	t.Helper()
	if !g.startBattle(world.Plain) {
		t.Fatal("kein Kampf")
	}
	if g.S.Battle == nil { // Gegner hat schon gewonnen? (sehr unwahrscheinlich)
		t.Fatal("Kampf sofort vorbei")
	}
	return g.S.Battle
}

// botTurn: einfacher Spieler: Fernkampf, wenn möglich, sonst hin und zuschlagen.
func botTurn(g *Game) {
	b := g.S.Battle
	g.retarget()
	tg := b.Units[b.Target]
	hero := b.Units[0].pos()
	if Dist(hero, tg.pos()) > 1 && Dist(hero, tg.pos()) <= g.RangedReach() && g.HeroSight(hero, tg.pos()) && g.S.Hero.MP >= g.S.Hero.class().Attack.Ranged.Cost {
		g.Key("f")
		return
	}
	next, ok := b.stepToward(b.Units[0], tg.pos(), false)
	if Dist(hero, tg.pos()) <= 1 {
		next, ok = tg.pos(), true
	}
	if !ok {
		g.Key(".")
		return
	}
	for k, d := range dirs {
		if len(k) == 1 && d == (Point{X: next.X - hero.X, Y: next.Y - hero.Y}) {
			g.Key(k)
			return
		}
	}
	g.Key(".")
}

// TestBattlesEnd: hunderte Kämpfe enden (Sieg, Flucht oder Tod), nie Endlosschleife,
// und gleicher Seed ergibt den gleichen Verlauf.
func TestBattlesEnd(t *testing.T) {
	outcome := func(stream uint64) []int {
		var res []int
		g := newGame(t, s1, world.Small)
		g.S.Mode = Lenient
		if stream > 0 {
			g.rng = rand.NewPCG(stream, 7)
		}
		for range 150 {
			b := fight(t, g)
			if len(b.Order) != len(b.Units) || b.Units[0].X != 1 {
				t.Fatal("Aufstellung falsch")
			}
			turns := 0
			for g.S.Battle != nil {
				botTurn(g)
				if turns++; turns > 400 {
					t.Fatal("Kampf endet nicht")
				}
			}
			if g.S.Death != nil {
				res = append(res, -1)
				g.Key("enter")
			} else {
				res = append(res, turns)
			}
			g.S.Hero.Restore()
		}
		return res
	}
	a, b := outcome(0), outcome(0)
	if !slices.Equal(a, b) {
		t.Fatal("gleicher Seed, anderer Kampfverlauf")
	}
	// Ein einzelner Würfelverlauf schwankt um etliche Kämpfe, daher vier.
	for stream := range uint64(3) {
		a = append(a, outcome(stream+1)...)
	}
	wins := 0
	for _, r := range a {
		if r >= 0 {
			wins++
		}
	}
	t.Logf("%d von %d gewonnen", wins, len(a))
	if wins < len(a)/2 {
		t.Fatalf("nur %d von %d Kämpfen gewonnen: zu schwer für einen schlichten Spieler ohne Ausrüstung", wins, len(a))
	}
}

func TestFleeAndSaveMidBattle(t *testing.T) {
	g := newGame(t, s1, world.Small)
	fight(t, g)
	data, _ := g.Marshal()
	g2, err := Load(data, false)
	if err != nil || g2.S.Battle == nil || !slices.Equal(g2.S.Battle.Cells, g.S.Battle.Cells) {
		t.Fatal("Kampf nach dem Laden weg", err)
	}
	// nach links aus dem Feld: Flucht
	for range 5 {
		if g.S.Battle == nil {
			break
		}
		g.Key("h")
	}
	if g.S.Battle != nil && g.S.Death == nil {
		t.Fatal("Flucht nicht möglich")
	}
	if g.S.Death == nil && g.S.Calm != calmAfter {
		t.Fatal("nach der Flucht keine Ruhe")
	}
}

// arenaWith: leeres Feld mit einem Gegner neben dem Helden.
func arenaWith(t *testing.T, g *Game, enemy string, ex, ey int) *Battle {
	t.Helper()
	b := &Battle{Biome: "wiese", Cells: make([]Terrain, ArenaW*ArenaH), Timer: make([]uint8, ArenaW*ArenaH), Round: 1, Target: 1}
	for i := range b.Cells {
		b.Cells[i] = TFloor
	}
	b.Units = []Unit{{X: 1, Y: 4}, {Enemy: enemy, N: 1, X: ex, Y: ey, HP: 99}}
	b.Order = []int{0, 1}
	g.S.Battle = b
	return b
}

func TestTerrainInteraction(t *testing.T) {
	g := newGame(t, s1, world.Small)
	// Feuer: Gras brennt, breitet sich aus und brennt ab
	b := arenaWith(t, g, "wolf", 10, 4)
	for x := 5; x < 9; x++ {
		b.set(x, 2, TGrass, 0)
	}
	g.element("fire", Point{X: 5, Y: 2}, true)
	if b.At(5, 2) != TFire {
		t.Fatal("Gras brennt nicht")
	}
	for range 30 {
		g.tickTerrain()
	}
	if b.At(5, 2) != TAsh || b.At(8, 2) == TGrass && b.At(7, 2) == TGrass && b.At(6, 2) == TGrass {
		t.Fatalf("Feuer: %v %v", b.At(5, 2), b.At(6, 2))
	}
	// Kälte: Wasser gefriert, der Gegner darin auch
	b = arenaWith(t, g, "wolf", 6, 4)
	b.set(6, 4, TWater, 0)
	b.set(7, 4, TWater, 0)
	g.element("cold", Point{X: 6, Y: 4}, true)
	if b.At(6, 4) != TIce || b.At(7, 4) != TIce || b.Units[1].Frozen == 0 {
		t.Fatal("Kälte friert nicht")
	}
	// Blitz: springt durchs Wasser auch auf den Helden
	b = arenaWith(t, g, "wolf", 6, 4)
	for x := 1; x <= 6; x++ {
		b.set(x, 4, TWater, 0)
	}
	hp := g.S.Hero.HP
	g.element("lightning", Point{X: 6, Y: 4}, true)
	if g.S.Hero.HP >= hp && g.S.Death == nil {
		t.Fatal("Blitz springt nicht durchs Wasser")
	}
	// Bäume: Deckung und keine Sicht
	g = newGame(t, s1, world.Small)
	b = arenaWith(t, g, "armbruster", 8, 4)
	b.set(4, 4, TTree, 0)
	if b.Sight(Point{X: 1, Y: 4}, Point{X: 8, Y: 4}) {
		t.Fatal("Baum versperrt die Sicht nicht")
	}
	b.set(1, 4, TTree, 0)
	if g.HeroAC(true) != g.S.Hero.AC()+2 || g.HeroAC(false) != g.S.Hero.AC() {
		t.Fatal("Baum deckt nicht gegen Fernangriffe")
	}
}

func TestTelegraphDodge(t *testing.T) {
	g := newGame(t, s1, world.Small)
	b := arenaWith(t, g, "steinoger", 3, 4)
	b.Units[1].Wind = true
	b.Units[1].Area = shapeArea("cone", 2, Point{X: 3, Y: 4}, Point{X: 1, Y: 4})
	if !slices.Contains(b.Units[1].Area, Point{X: 1, Y: 4}) {
		t.Fatalf("Held steht nicht in der Ansage: %v", b.Units[1].Area)
	}
	hp := g.S.Hero.HP
	g.Key("h") // aus dem Kegel heraus
	if g.S.Hero.HP < hp-11 {
		t.Fatal("Ansage trifft trotz Ausweichen")
	}
	last := ""
	for _, e := range g.S.Log {
		if e.Kind == EvSmash {
			last = e.Arg2
		}
	}
	if last != "0" {
		t.Fatalf("Ansage hätte ins Leere gehen sollen: %q", last)
	}
}

func TestEncountersHappen(t *testing.T) {
	g := newGame(t, s1, world.Small)
	g.S.Calm = 0
	n := 0
	keys := []string{"l", "l", "j", "n", "l", "u", "k", "h", "y", "b", "j", "j", "l"}
	for i := range 3000 {
		if g.S.Battle != nil {
			n++
			g.S.Battle = nil
			g.S.Calm = 0
		}
		g.Key(keys[i%len(keys)])
		g.S.Hero.Restore()
	}
	if n == 0 {
		t.Fatal("keine Begegnung in 3000 Schritten")
	}
}

// TestWaterOnlyForSwimmers: Ratten und Wölfe laufen nicht übers Wasser
// (Dominik: „eine Ratte lief im Kampf über das Wasser“), Schwimmer schon,
// und der Held kommt immer an jeden Gegner heran.
func TestWaterOnlyForSwimmers(t *testing.T) {
	g := newGame(t, s1, world.Small)
	b := arenaWith(t, g, "ratte", 6, 4)
	for y := range ArenaH {
		b.set(4, y, TWater, 0)
	}
	for range 6 {
		g.enemyTurn(1)
		if b.At(b.Units[1].X, b.Units[1].Y) == TWater {
			t.Fatal("Ratte steht im Wasser")
		}
	}
	if b.Units[1].X < 5 {
		t.Fatal("Ratte hat das Wasser überquert")
	}
	b2 := arenaWith(t, g, "kuestenkrebs", 6, 4)
	for y := range ArenaH {
		b2.set(4, y, TWater, 0)
	}
	for range 6 {
		g.enemyTurn(1)
	}
	if b2.Units[1].X > 4 && Dist(b2.Units[0].pos(), b2.Units[1].pos()) > 1 {
		t.Fatal("Krebs schwimmt nicht")
	}
	// echte Kämpfe im Moor und am Wasser: nie ein Landtier im Wasser
	g = newGame(t, s1, world.Small)
	g.S.Mode = Lenient
	for _, bm := range []world.Biome{world.Swamp, world.Sand, world.Plain, world.Forest} {
		for range 40 {
			if !g.startBattle(bm) || g.S.Battle == nil {
				continue
			}
			bt := g.S.Battle
			for i, u := range bt.Units[1:] {
				if enemyOf(u).Swim && bt.At(u.X, u.Y) == TWater {
					continue // war schneller und schwimmt dem Helden schon entgegen
				}
				if !bt.reach(bt.Units[0].pos(), u.pos()) {
					t.Fatalf("%v: Gegner %d unerreichbar", bm, i+1)
				}
			}
			for turns := 0; g.S.Battle != nil && turns < 300; turns++ {
				for _, u := range bt.Units[1:] {
					e := enemyOf(u)
					if u.Alive() && !e.Swim && bt.At(u.X, u.Y) == TWater {
						t.Fatalf("%v: %s im Wasser", bm, e.ID)
					}
				}
				botTurn(g)
			}
			if g.S.Death != nil {
				g.Key("enter")
			}
			g.S.Battle = nil
			g.S.Hero.Restore()
		}
	}
}

// TestFx: Treffer und Fehlschläge stehen für die Anzeige bereit und gelten
// bis zur nächsten Eingabe.
func TestFx(t *testing.T) {
	g := newGame(t, s1, world.Small)
	b := fight(t, g)
	b.Fx = nil
	g.damageUnit(1, 3, "", dice.Result{}, 10)
	g.hurtHero(2, b.Units[1].Enemy, "")
	if len(b.Fx) != 2 || b.Fx[0] != (Fx{Unit: 1, Dmg: 3, Kind: FxHit}) || b.Fx[1].Kind != FxHurt || b.Fx[1].Unit != 0 {
		t.Fatalf("Effekte: %+v", b.Fx)
	}
	g.Key(".")
	for _, f := range b.Fx {
		if f.Dmg == 3 && f.Kind == FxHit {
			t.Fatal("alte Effekte nach der Eingabe")
		}
	}
}
