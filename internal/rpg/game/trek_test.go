package game

import (
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

func TestSeasons(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	if g.Season() != Autumn || g.SeasonLeft() != SeasonDays {
		t.Fatal("die Welt beginnt im Herbst")
	}
	sight := g.SightRange()
	plain := g.StepCost(world.Plain)
	for s := range NumSeasons {
		g.S.Minute = int64(s*SeasonDays)*24*60 + 12*60
		if g.Season() != s {
			t.Fatalf("Tag %d: %d", g.Day(), g.Season())
		}
	}
	// Winter: Schnee bremst, Eis trägt
	g.S.Minute = int64(SeasonDays)*24*60 + 12*60
	if c := g.StepCost(world.Plain); c <= plain {
		t.Errorf("Schnee bremst nicht: %d", c)
	}
	shore, water := shoreOf(t, g)
	g.S.Pos = shore
	if !g.canStep(water) {
		t.Error("Eis trägt nicht")
	}
	g.S.Minute = 12 * 60
	if g.canStep(water) {
		t.Error("ohne Boot im Herbst aufs Wasser")
	}
	g.S.Pos = water // das Eis ist geschmolzen
	if !g.canStep(shore) || g.StepCost(world.Water) != swimCost {
		t.Error("gefangen im Wasser")
	}
	g.S.Minute = int64(3*SeasonDays)*24*60 + 12*60
	g.S.Pos = g.W.Start
	if g.Weather() != WFog && g.SightRange() < sight {
		t.Error("im Sommer weniger Sicht")
	}
	// Wechsel im Protokoll, im langen Winter nicht
	g.S.Minute = int64(SeasonDays)*24*60 - 5
	g.pass(10)
	if g.S.Log[len(g.S.Log)-1].Kind != EvSeason && !hasLog(g, EvSeason) {
		t.Error("kein Wechsel im Protokoll")
	}
	g.S.World.Story.ID = TaleWinter
	if g.Season() != Autumn || g.SeasonLeft() != 0 {
		t.Error("Der lange Winter hat eigene Regeln")
	}
}

func hasLog(g *Game, kind string) bool {
	for _, e := range g.S.Log {
		if e.Kind == kind {
			return true
		}
	}
	return false
}

// shoreOf: ein Landfeld neben flachem Wasser.
func shoreOf(t *testing.T, g *Game) (land, water Point) {
	t.Helper()
	for y := range g.W.H {
		for x := range g.W.W {
			if g.W.At(x, y).Biome == world.Water && g.W.In(x+1, y) && world.Passable(g.W.At(x+1, y).Biome) && g.W.At(x+1, y).Biome != world.Mount {
				return Point{X: x + 1, Y: y}, Point{X: x, Y: y}
			}
		}
	}
	t.Skip("kein Wasser")
	return
}

func TestMounts(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	settlement(t, g, "")
	h := &g.S.Hero
	h.Salt = 1000
	walk, carry := g.StepCost(world.Forest)+g.StepCost(world.Plain)*3, h.Carry()
	for _, id := range []string{TrekPony, TrekMule, TrekHorse} {
		if !g.buyTrek(id) || h.Mount != id {
			t.Fatalf("%s nicht gekauft: %s", id, g.TrekBlock(id))
		}
		if c := g.StepCost(world.Forest) + g.StepCost(world.Plain)*3; c >= walk || c*2 < walk {
			t.Errorf("%s: %d statt %d Minuten", id, c, walk)
		}
		if h.Carry() <= carry {
			t.Errorf("%s trägt nichts", id)
		}
	}
	// Futter, danach läuft es davon
	salt := h.Salt
	g.pass(fodderDays * 24 * 60)
	if h.Salt >= salt || h.Mount == "" {
		t.Fatalf("kein Futter: %d von %d", h.Salt, salt)
	}
	h.Salt = 0
	g.pass(fodderDays * 24 * 60)
	if h.Mount != "" || h.Salt != 0 {
		t.Fatal("hungriges Tier bleibt")
	}
	// Verkauf nur mit Bestätigung
	h.Salt = 200
	g.buyTrek(TrekPony)
	g.Key("Z")
	g.Key("down")
	g.Key("enter")
	if h.Mount != TrekPony {
		t.Fatal("ohne Nachfrage verkauft")
	}
	g.Key("enter")
	if h.Mount != "" {
		t.Fatal("nicht verkauft")
	}
}

func TestBoat(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	land, water := shoreOf(t, g)
	g.S.Pos, g.S.Hero.Boat = land, true
	for g.Weather() == WStorm {
		g.S.Minute += 6 * 60
	}
	g.step(Point{X: water.X - land.X}, false)
	if g.S.Pos != water || g.S.Battle != nil {
		t.Fatal("nicht abgelegt")
	}
	if g.StepCost(world.Water) != boatCost {
		t.Fatal("rudern kostet falsch")
	}
	g.S.Pos = land
	for g.Weather() != WStorm {
		g.S.Minute += 6 * 60
	}
	if g.Season() != Winter && g.canStep(water) {
		t.Fatal("bei Sturm abgelegt")
	}
}

func TestCamp(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	h := &g.S.Hero
	settlement(t, g, "")
	h.Salt = 1000
	if g.TrekBlock(TrekCamp) != "wild" || g.TrekBlock(TrekChest) != "camp" {
		t.Fatal("Lager im Ort")
	}
	outside(t, g)
	for _, id := range []string{TrekCamp, TrekChest, TrekGarden, TrekHearth} {
		if !g.buyTrek(id) || !g.HasTrek(id) {
			t.Fatalf("%s nicht gebaut: %q", id, g.TrekBlock(id))
		}
	}
	h.HP = 1
	g.S.Minute += 7 * 24 * 60
	food := 0
	for _, n := range h.Food {
		food += n
	}
	g.Key("enter")
	if h.HP != h.MaxHP() || g.Night() || g.GardenReady() != 0 {
		t.Fatal("nicht ausgeschlafen")
	}
	for _, n := range h.Food {
		food -= n
	}
	if food != -2 {
		t.Errorf("Ernte: %d", -food)
	}
	// Truhe
	g.Key("Z")
	g.Key("tab")
	n, load := len(h.Inv), h.Load()
	g.Key("enter")
	if len(h.Inv) != n-1 || len(h.Camp.Stashed) != 1 || h.Load() > load {
		t.Fatal("nicht eingelagert")
	}
	raw, _ := g.Marshal()
	g2, err := Load(raw, false)
	if err != nil || g2.S.Hero.Camp == nil || len(g2.S.Hero.Camp.Stashed) != 1 {
		t.Fatal("Lager nach dem Laden weg", err)
	}
	g.Key("tab")
	g.Key("enter")
	if len(h.Inv) != n || len(h.Camp.Stashed) != 0 {
		t.Fatal("nicht herausgenommen")
	}
	g.Key("esc")
	// Gericht am eigenen Feuer
	d := content.Get().Kitchen.Dishes[0]
	for id, n := range d.In {
		if id == "kraut" {
			h.addMat(id, n)
		} else {
			h.addFood(id, n)
		}
	}
	for _, x := range content.Get().Kitchen.Dishes {
		if x.Start {
			for id, n := range x.In {
				if id == "kraut" {
					h.addMat(id, n)
				} else {
					h.addFood(id, n)
				}
			}
			g.Cook(x.ID)
			break
		}
	}
	if h.Meal == nil || h.Meal.Left != mealFights+hearthMeals {
		t.Fatalf("Feuerstelle wirkt nicht: %+v", h.Meal)
	}
}

// TestTrekBalance: Reittiere kosten so viel, dass man sie sich verdienen
// muss, und lohnen sich dann; der Unterhalt bleibt klein gegen die Einnahmen
// aus Aufträgen.
func TestTrekBalance(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	i := settlement(t, g, "")
	quests := func(lvl int) int { // Salz aus einem mittleren Auftrag
		g.S.Hero.Level = lvl
		q, _ := g.makeQuest(g.rng, i, g.PlaceFaction(i), "bounty", "", "freie_klingen", 0)
		return q.Salt
	}
	for _, x := range []struct {
		id       string
		lvl      int
		low, top int // so viele Aufträge kostet es
	}{{TrekPony, 2, 3, 6}, {TrekMule, 4, 3, 7}, {TrekBoat, 5, 3, 8}, {TrekHorse, 6, 5, 10}, {TrekCamp, 2, 2, 4}, {TrekChest, 3, 2, 5}, {TrekGarden, 3, 2, 5}, {TrekHearth, 4, 2, 6}} {
		n := (g.TrekPrice(x.id) + quests(x.lvl) - 1) / quests(x.lvl)
		t.Logf("%-9s %3d Salz = %d Aufträge auf Stufe %d", x.id, g.TrekPrice(x.id), n, x.lvl)
		if n < x.low || n > x.top {
			t.Errorf("%s kostet %d Aufträge auf Stufe %d", x.id, n, x.lvl)
		}
	}
	for id, b := range Beasts {
		if b.Fodder*2 > quests(4) {
			t.Errorf("%s frisst zu viel", id)
		}
	}
}
