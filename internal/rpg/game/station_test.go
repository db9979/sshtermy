package game

import (
	"slices"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// atStation: in ein Dorf vor die Tür mit dieser Stelle.
func atStation(t *testing.T, g *Game, kind string) {
	t.Helper()
	i := atPlace(t, g, world.Village, false)
	d, ok := g.houseOf(i, kind)
	if !ok {
		t.Fatal(kind, "fehlt im Dorf")
	}
	g.S.Town = &TownVisit{Place: i, X: d.X, Y: d.Y, NPC: -1}
	if g.StationHere(kind) != AtTown {
		t.Fatal(kind, "nicht in Reichweite")
	}
}

// spotGame: auf der ersten besonderen Stelle dieser Art.
func spotGame(t *testing.T, class, kind string, lvl int) *Game {
	t.Helper()
	g := classGame(t, class, lvl)
	for _, s := range g.Spots() {
		if s.Grand && s.Kind == kind {
			g.S.Pos = s.P
			return g
		}
	}
	t.Fatal("keine besondere Stelle", kind)
	return nil
}

func TestSpots(t *testing.T) {
	for _, size := range world.Sizes {
		g := newGame(t, s1, size)
		ss := g.Spots()
		g.spots = nil
		if !slices.Equal(ss, g.Spots()) {
			t.Fatal("Stellen nicht fest je Welt")
		}
		n, grand := 0, map[string]int{}
		for i, s := range ss {
			b := g.W.At(s.P.X, s.P.Y).Biome
			if !world.Passable(b) || b == world.Mount || g.W.PlaceAt(s.P.X, s.P.Y) >= 0 || g.SpotAt(s.P.X, s.P.Y) != i {
				t.Errorf("%s: Stelle %+v liegt schlecht", size, s)
			}
			if s.Grand {
				grand[s.Kind]++
			} else {
				n++
			}
		}
		if n < 5 {
			t.Errorf("%s: nur %d Feuerstellen", size, n)
		}
		for _, k := range Stations {
			if grand[k] == 0 {
				t.Errorf("%s: %s fehlt", size, k)
			}
		}
		// jede Siedlung hat alle drei
		for i, pl := range g.W.Places {
			if pl.Kind != world.Village && pl.Kind != world.Town {
				continue
			}
			for _, k := range Stations {
				if _, ok := g.houseOf(i, k); !ok {
					t.Errorf("%s: %s ohne %s", size, pl.Name, k)
				}
			}
		}
	}
}

// TestGoStation: r führt aus der Wildnis bis vor den Amboss und öffnet die
// Werkbank dort wieder; vom Rand eines Orts aus zu jeder Stelle.
func TestGoStation(t *testing.T) {
	g := classGame(t, "krieger", 6)
	i := atPlace(t, g, world.Village, false)
	g.S.Minute = 10 * 60
	g.look()
	home := g.S.Pos
	for _, d := range dirs8 {
		if p := (Point{X: home.X + d.X, Y: home.Y + d.Y}); g.canStep(p) && g.W.At(p.X, p.Y).Biome != world.Mount {
			g.S.Pos = p
			break
		}
	}
	g.S.Roam, g.S.Calm = nil, 50
	g.Key("w")
	g.S.UI.Side = 1
	if n, ok := g.NearStation(StAnvil); !ok || n.Place != i || !g.CanGo(StAnvil) {
		t.Fatalf("Wegweiser %+v", n)
	}
	g.Key("r")
	if g.StationHere(StAnvil) != AtTown || g.S.UI.Screen != ScrCraft {
		t.Fatalf("nicht am Amboss: %+v %q", g.S.Town, g.S.UI.Screen)
	}
	for k, pl := range g.W.Places {
		if pl.Kind != world.Village && pl.Kind != world.Town {
			continue
		}
		for _, kind := range Stations {
			for _, hour := range []int64{12, 1} {
				g.S.Minute = hour * 60
				p := g.Plan(k)
				g.S.Pos, g.S.UI.Screen = Point{X: pl.X, Y: pl.Y}, ScrCook
				g.S.Town = &TownVisit{Place: k, X: p.Entry.X, Y: p.Entry.Y, NPC: -1}
				if g.StationHere(kind) == "" {
					g.GoStation(kind)
				}
				if g.StationHere(kind) == "" || g.S.UI.Screen == "" {
					t.Fatalf("%s: %s nicht erreicht (%d Uhr)", pl.Name, kind, hour)
				}
			}
		}
	}
	// Gespräche führen an die Stelle
	g, p := townGame(t, "krieger", world.Village)
	talkRole(t, g, p, "priester")
	if g.Talk("brew"); g.S.UI.Screen != ScrCraft || g.StationHere(StKettle) == "" || g.CraftStation() != StKettle {
		t.Error("Kessel im Tempel")
	}
	g.S.UI.Screen = ""
	talkRole(t, g, p, "wirt")
	if g.Talk("cook"); g.S.UI.Screen != ScrCook || g.MealFights() != mealFights {
		t.Error("Herd in der Taverne")
	}
}

func TestColdAndCamp(t *testing.T) {
	g := classGame(t, "krieger", 6)
	h := &g.S.Hero
	h.Salt = 5000
	for g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y) >= 0 || g.SpotAt(g.S.Pos.X, g.S.Pos.Y) >= 0 || !world.Passable(g.W.At(g.S.Pos.X, g.S.Pos.Y).Biome) || g.HeroZone() >= ZoneBad {
		g.S.Pos.X++
	}
	h.Food = map[string]int{"korn": 9, "ruebe": 9}
	at := g.S.Minute
	if g.Cook("graupen"); h.Meal == nil || h.Meal.Left != coldFights || g.S.Minute != at+coldTime {
		t.Fatalf("kalte Küche %+v", h.Meal)
	}
	for _, id := range []string{TrekCamp, TrekAnvil, TrekKettle} {
		if why := g.TrekBlock(id); why != "" {
			t.Fatal(id, why)
		}
		g.buyTrek(id)
		if !g.HasTrek(id) {
			t.Fatal(id)
		}
	}
	for _, k := range Stations {
		if g.StationHere(k) != AtCamp {
			t.Error(k, "fehlt im Lager")
		}
	}
	if g.Cook("graupen"); h.Meal.Left != mealFights {
		t.Error("Lagerfeuer", h.Meal.Left)
	}
	g.buyTrek(TrekHearth)
	if g.Cook("graupen"); h.Meal.Left != mealFights+hearthMeals {
		t.Error("Feuerstelle", h.Meal.Left)
	}
}

// TestGrandSpots: das erste Werk je Woche gerät besser, danach wie überall.
func TestGrandSpots(t *testing.T) {
	g := spotGame(t, "krieger", StFire, 6)
	h := &g.S.Hero
	h.Food = map[string]int{"korn": 9, "ruebe": 9}
	if g.Cook("graupen"); h.Meal.Left != mealFights+ovenMeals {
		t.Error("Backofen", h.Meal.Left)
	}
	if g.Cook("graupen"); h.Meal.Left != mealFights || g.GlowIn() != glowDays {
		t.Error("Backofen zweimal", h.Meal.Left, g.GlowIn())
	}
	g.S.Minute += glowDays * 24 * 60
	if g.GlowIn() != 0 {
		t.Error("ruht zu lange")
	}
	g = spotGame(t, "krieger", StKettle, 6)
	h = &g.S.Hero
	h.Inv, h.Mats = nil, map[string]int{"kraut": 8}
	if g.Craft("heiltrank"); h.Inv[0].Count() != 1+potBrews {
		t.Error("Hexenkessel", h.Inv[0].Count())
	}
	if g.Craft("heiltrank"); h.Inv[0].Count() != 2+potBrews {
		t.Error("Hexenkessel zweimal", h.Inv[0].Count())
	}
	for turn := range uint64(30) {
		g = spotGame(t, "krieger", StAnvil, 6)
		h = &g.S.Hero
		g.S.Turn = turn
		h.Inv, h.Salt, h.Mats = nil, 500, map[string]int{"eisen": 9, "holz": 9}
		g.LearnRecipe("klinge")
		if g.Craft("klinge"); len(h.Inv) != 1 || h.Inv[0].Rar < content.RarRare || g.Glowing(StAnvil) {
			t.Fatalf("Zwergenesse %+v", h.Inv)
		}
	}
	g.S.UI.Screen = ""
	if g.Key("enter"); g.S.UI.Screen != ScrCraft || g.S.UI.Side != 1 {
		t.Error("Enter öffnet die Werkbank nicht")
	}
}

// TestCryptForge: genau ein Werk, dann kommt alles außer dem Herrn.
func TestCryptForge(t *testing.T) {
	g := newGame(t, s1, world.Huge)
	g.S.Hero = classGame(t, "krieger", 6).S.Hero
	h := &g.S.Hero
	found, floors := 0, 0
	for i := range g.W.Places {
		if g.CryptDepth(i) == 0 {
			continue
		}
		for f := range g.CryptDepth(i) {
			floors++
			g.S.Battle = nil
			g.S.Crypt = &Crypt{Place: i, Fight: -1}
			g.newFloor(f, false)
			p, ok := g.forgeOn()
			if !ok {
				continue
			}
			found++
			if pathTo(g, CForge) == nil {
				t.Fatal("Schmiede unerreichbar")
			}
			g.S.Crypt.Pos = p
			h.Salt, h.Inv, h.Mats = 500, nil, map[string]int{"eisen": 9, "holz": 9, "runenstaub": 9}
			g.LearnRecipe("klinge")
			if !g.openForge() || g.S.UI.Side != 1 || g.StationHere(StAnvil) != AtCrypt {
				t.Fatal("Schmiede öffnet nicht")
			}
			g.Craft("klinge")
			if len(h.Inv) != 1 || !g.ForgeUsed() || g.AtForge() || g.S.UI.Screen != "" {
				t.Fatal("ein Werk, dann Schluss")
			}
			if g.Craft("klinge"); len(h.Inv) != 1 {
				t.Fatal("zweites Werk")
			}
			awake := 0
			for _, m := range g.S.Crypt.Mobs {
				if m.Boss && m.Awake {
					t.Error("der Herr bleibt an seinem Platz")
				}
				if m.Awake {
					awake++
				}
			}
			if awake == 0 {
				t.Error("niemand hört den Lärm")
			}
			g.S.Crypt.Calm = 0
			for range 80 {
				if g.S.Battle != nil {
					break
				}
				g.cryptMobs()
			}
			if g.S.Battle == nil {
				t.Errorf("Ort %d Ebene %d: niemand kommt", i, f)
			}
		}
	}
	if floors == 0 || found*100 < floors*8 || found*100 > floors*35 {
		t.Errorf("%d Schmieden auf %d Ebenen", found, floors)
	}
}

// TestStationBalance: Verband statt Trank aus der Tasche, Essen kalt statt
// warm. Die Regeln dürfen keine Klasse spürbar schwächen: eine Strecke von
// sechs Kämpfen mit Kochen am Feuer deckt mehr Kämpfe als früher mit einem
// Gericht, und Kräuter ergeben unterwegs noch gut die halbe Heilung.
func TestStationBalance(t *testing.T) {
	heal := func(id string) float64 {
		b, _ := content.Get().Base(id)
		return float64(b.Use.N)*float64(b.Use.Die+1)/2 + float64(b.Use.Bonus)
	}
	pot, band := heal("heiltrank"), heal("verband")
	if band*2 > pot*1.5 || band*2 < pot { // zwei Kräuter: zwei Verbände oder ein Trank
		t.Errorf("Verband %.1f, Trank %.1f", band, pot)
	}
	if mealFights <= 3 || coldFights >= 3 || mealFights+ovenMeals > 8 {
		t.Error("Dauer der Gerichte aus dem Rahmen")
	}
	// Verkauf: aus Werkstoffen darf kein Salz ohne Ende werden
	b, _ := content.Get().Base("verband")
	p, _ := content.Get().Base("heiltrank")
	if b.Value*2 > p.Value {
		t.Error("Verband ist zu viel wert")
	}
}
