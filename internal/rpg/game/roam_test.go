package game

import (
	"math/rand/v2"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// TestZones: um Siedlungen Geleit, am Anfang nichts Übles, weit draußen ein
// spürbarer, aber nicht erdrückender Anteil Unland und Totenland.
func TestZones(t *testing.T) {
	for _, s := range []seed.Seed{s1, {Nature: 5, Figure: 2, Number: 412, Sky: 4}} {
		g := newGame(t, s, world.Medium)
		n, all := [ZoneCount]int{}, 0
		for y := range g.W.H {
			for x := range g.W.W {
				z := g.Zone(x, y)
				if d := Dist(Point{X: x, Y: y}, Point(g.S.World.Start)); d < badFrom && z >= ZoneBad || d < deadFrom && z == ZoneDead {
					t.Fatalf("Zone %d nur %d Felder vom Anfang", z, d)
				}
				if world.Passable(g.W.At(x, y).Biome) {
					n[z]++
					all++
				}
			}
		}
		for i, pl := range g.W.Places {
			if (pl.Kind == world.Village || pl.Kind == world.Town) && g.Zone(pl.X, pl.Y) != ZoneSafe {
				t.Errorf("Siedlung %d ohne Geleit", i)
			}
		}
		bad, dead := n[ZoneBad]*100/all, n[ZoneDead]*100/all
		t.Logf("%v: Geleit %d %%, Unland %d %%, Totenland %d %%", s, n[ZoneSafe]*100/all, bad, dead)
		if bad < 10 || bad > 40 || dead < 2 || dead > 20 {
			t.Error("Anteile aus dem Rahmen")
		}
	}
}

// TestZoneLevels: im Unland sind Gegner ebenbürtig, im Totenland überlegen;
// auch ein Held weit über den gewöhnlichen Gegnern findet dort Arbeit.
func TestZoneLevels(t *testing.T) {
	g := classGame(t, "krieger", 25)
	for z, want := range map[int][2]int{ZoneBad: {26, 26}, ZoneDead: {28, 28}} {
		p := zonePoint(t, g, z)
		g.S.Pos, g.S.Battle = p, nil
		if !g.startBattle(g.W.At(p.X, p.Y).Biome) {
			t.Fatal("kein Kampf")
		}
		if e := enemyOf(g.S.Battle.Units[1]); e.Level < want[0] || e.Level > want[1]+1 || g.S.Battle.Units[1].HP < e.HP {
			t.Errorf("Zone %d: Stufe %d, %d von %d Lebenspunkten", z, e.Level, g.S.Battle.Units[1].HP, e.HP)
		}
	}
}

// zonePoint: ein begehbares Feld der Zone z ohne Ort.
func zonePoint(t *testing.T, g *Game, z int) Point {
	t.Helper()
	for y := range g.W.H {
		for x := range g.W.W {
			if b := g.W.At(x, y).Biome; g.Zone(x, y) == z && (b == world.Plain || b == world.Forest || b == world.Hill) && g.W.PlaceAt(x, y) < 0 {
				return Point{X: x, Y: y}
			}
		}
	}
	t.Skip("Zone fehlt in dieser Welt")
	return Point{}
}

// TestZoneBalance: Siegquote aller Klassen je Zone. Unland ist zu schaffen,
// Totenland ein Wagnis.
func TestZoneBalance(t *testing.T) {
	if raceBuild {
		t.Skip("lange Simulation")
	}
	for _, lvl := range []int{4, 8, 14} {
		rate := [ZoneCount]int{}
		for z := range ZoneCount {
			wins, all := 0, 0
			for _, cl := range content.Get().Classes {
				g := classGame(t, cl.ID, lvl)
				typicalHero(g)
				p := zonePoint(t, g, z)
				for f := range uint64(12) {
					g.rng = rand.NewPCG(f, 9)
					g.S.Turn++
					g.S.Pos = p
					g.S.Hero.Restore()
					if !g.startBattle(g.W.At(p.X, p.Y).Biome) {
						t.Fatal("kein Kampf")
					}
					all++
					for k := 0; g.S.Battle != nil && k < 300; k++ {
						simBot(g)
					}
					if g.S.Battle == nil && g.S.Death == nil {
						wins++
					}
					g.S.Battle, g.S.Death, g.S.UI.Screen, g.S.Hero.Level = nil, nil, "", lvl
				}
			}
			rate[z] = wins * 100 / all
		}
		t.Logf("Stufe %d: Geleit %d %%, Wildnis %d %%, Unland %d %%, Totenland %d %%", lvl, rate[0], rate[1], rate[2], rate[3])
		if rate[ZoneBad] < 65 || rate[ZoneDead] < 45 || rate[ZoneDead] > rate[ZoneSafe] {
			t.Error("aus dem Rahmen")
		}
	}
}

// TestRoamRate: mit den sichtbaren Wesen bleibt die Zahl der Kämpfe je Weg
// etwa wie vorher (um 55 ‰ je Schritt), wer nicht ausweicht.
func TestRoamRate(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	g.S.Hero.Level = 5
	r := rand.NewPCG(3, 3)
	steps, fights, met, seen := 0, 0, 0, 0
	for range 200 { // kurze Märsche von zufälligen Feldern der Wildnis
		p := Point{X: int(r.Uint64() % uint64(g.W.W)), Y: int(r.Uint64() % uint64(g.W.H))}
		if !g.roamFits(p) || g.Zone(p.X, p.Y) != ZoneWild {
			continue
		}
		g.S.Pos, g.S.Roam, g.S.Calm = p, nil, 0
		d := dirs8[r.Uint64()%8]
		for range 40 {
			from := g.S.Pos
			g.S.Hero.Restore()
			g.S.UI.Screen, g.S.Death, g.S.Calm = "", nil, 0
			known := len(g.S.Roam)
			g.step(d, true)
			if g.S.Pos == from {
				d = dirs8[r.Uint64()%8]
				continue
			}
			if g.W.At(g.S.Pos.X, g.S.Pos.Y).Biome == world.Water {
				continue // auf dem Eis ist es ruhig
			}
			steps++
			for _, m := range g.S.Roam {
				if g.Visible(m.X, m.Y) {
					seen++
					break
				}
			}
			if g.S.Battle != nil {
				fights++
				if len(g.S.Roam) < known {
					met++
				}
				g.S.Battle = nil
			}
		}
	}
	rate := fights * 1000 / steps
	t.Logf("%d Schritte: %d ‰ Kämpfe, davon %d %% mit sichtbaren Wesen; in %d %% der Schritte ist eines zu sehen", steps, rate, met*100/max(1, fights), seen*100/steps)
	if rate < 40 || rate > 75 {
		t.Error("Zahl der Begegnungen aus dem Rahmen")
	}
}

// TestRoamMoods: Jäger kommen, Schwache fliehen, am Feuer ist Ruhe, und wer
// zuschlägt, bevor er gewittert wird, ist zuerst dran.
func TestRoamMoods(t *testing.T) {
	put := func(id string, lvl, dx int) *Game {
		g := newGame(t, s1, world.Small)
		g.S.Hero.Level, g.S.Calm = lvl, 0
		p := zonePoint(t, g, ZoneWild)
		for y := p.Y; y < g.W.H; y++ { // ebene Strecke
			for x := 6; x < g.W.W-12; x++ {
				ok := true
				for k := -1; k <= dx+4; k++ {
					q := Point{X: x + k, Y: y}
					ok = ok && g.roamFits(q) && g.Zone(q.X, q.Y) == ZoneWild
				}
				if ok {
					g.S.Pos = Point{X: x, Y: y}
					g.S.Minute = 12 * 60
					g.S.Roam = []Roamer{{ID: id, X: x + dx, Y: y}}
					return g
				}
			}
		}
		t.Fatal("keine Strecke")
		return nil
	}
	g := put("keiler", 3, 3)
	for range 40 {
		if g.S.Battle != nil {
			break
		}
		g.S.Turn++
		g.roam(false)
	}
	if g.S.Battle == nil || g.S.Battle.Units[1].Enemy != "keiler" {
		t.Error("der Keiler kommt nicht")
	}
	g = put("wolf", 12, 2)
	for range 12 {
		g.S.Turn++
		g.roam(false)
	}
	if g.S.Battle != nil || len(g.S.Roam) > 0 && g.S.Roam[0].ID == "wolf" && Dist(g.S.Roam[0].pos(), g.S.Pos) <= 2 {
		t.Error("der Wolf flieht nicht vor einem starken Helden", g.S.Roam)
	}
	g = put("keiler", 3, 2)
	for range 40 {
		g.S.Turn++
		g.roam(true)
	}
	if g.S.Battle != nil {
		t.Error("am Feuer angegriffen")
	}
	g = put("keiler", 3, 1)
	g.Key("l")
	if g.S.Battle == nil || g.S.Battle.Order[0] != 0 || g.S.Battle.Ambush {
		t.Error("überraschter Gegner kommt dem Helden zuvor")
	}
	g = put(Deer, 3, 1)
	g.Key("l")
	if g.S.Battle != nil || g.S.Hero.Food["fleisch"] != 2 {
		t.Error("Reh nicht erlegt", g.S.Hero.Food)
	}
}
