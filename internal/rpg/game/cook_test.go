package game

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

func TestKitchenContent(t *testing.T) {
	c := content.Get()
	k := c.Kitchen
	if len(k.Dishes) != len(c.Towns.Dishes) {
		t.Fatal("je Leibspeise ein Rezept", len(k.Dishes))
	}
	src := map[string]bool{"kraut": true, "korn": true, "ruebe": true, "honig": true} // Bauer
	for b, fs := range k.Forage {
		if _, ok := BiomeOfKey(b); !ok {
			t.Error("Gelände", b)
		}
		for _, f := range fs {
			src[f] = true
		}
	}
	for e, m := range k.Kills {
		if _, ok := c.Enemy(e); !ok {
			t.Error("Gegner", e)
		}
		for f := range m {
			src[f] = true
		}
	}
	for _, f := range k.Foods {
		if !src[f.ID] {
			t.Error(f.ID, "gibt es nirgends")
		}
		if _, ok := c.Sprite("kf/" + f.ID); !ok && f.ID != "kraut" || f.Name.En == "" || f.From.En == "" {
			t.Error(f.ID, "Bild oder Text fehlt")
		}
	}
	for _, d := range k.Dishes {
		if _, ok := c.Sprite("kd/" + d.ID); !ok || d.Lore.En == "" || len(d.In) == 0 || len(d.Effects) == 0 {
			t.Error(d.ID, "unvollständig")
		}
		for f := range d.In {
			if !src[f] {
				t.Error(d.ID, "Zutat", f)
			}
		}
	}
}

func TestCook(t *testing.T) {
	g := classGame(t, "krieger", 5)
	h := &g.S.Hero
	h.Restore()
	g.S.Finds = nil
	d, _ := content.Get().Dish("hering")
	if g.CookBlock(d) != "known" {
		t.Fatal("Rezept schon bekannt")
	}
	b, _ := content.Get().Dish("graupen")
	if g.CookBlock(b) != "food" {
		t.Fatal(g.CookBlock(b))
	}
	h.addFood("korn", 3)
	h.addFood("ruebe", 1)
	atStation(t, g, StFire)
	hp, min := h.MaxHP(), g.S.Minute
	g.Key("K")
	g.S.UI.Sel = slices.IndexFunc(content.Get().Kitchen.Dishes, func(d content.Dish) bool { return d.ID == "graupen" })
	g.Key("enter")
	if h.Meal == nil || h.MaxHP() <= hp || h.HP != h.MaxHP() || h.Food["korn"] != 1 || h.Food["ruebe"] != 0 || g.S.Minute != min+cookTime {
		t.Fatalf("Kochen: %+v %v HP %d/%d", h.Meal, h.Food, h.HP, h.MaxHP())
	}
	for range mealFights {
		g.mealFight()
	}
	if h.Meal != nil || h.HP > h.MaxHP() {
		t.Fatal("Wirkung endet nicht")
	}
	// der Wirt verrät die Leibspeise seines Orts
	g, p := townGame(t, "krieger", world.Village)
	g.S.Hero.Salt = 500
	want, _ := g.TownDish()
	talkRole(t, g, p, "wirt")
	g.Talk("dish")
	if !g.KnowsDish(want) || g.S.Hero.Meal == nil || g.S.Hero.Meal.ID != want.ID {
		t.Fatal("Wirt")
	}
	talkRole(t, g, p, "bauer")
	g.Talk("basket")
	salt := g.S.Hero.Salt
	if g.Talk("basket"); g.S.Hero.Food["korn"] != 2 || g.S.Hero.Salt != salt {
		t.Fatal("Korb nur einmal am Tag", g.S.Hero.Food)
	}
}

// TestMealBalance: ein Gericht hilft ein wenig, keines ist Pflicht.
func TestMealBalance(t *testing.T) {
	if raceBuild {
		t.Skip("lange Simulation")
	}
	for _, lvl := range []int{5, 8} {
		base := toughFights(t, lvl, nil)
		for _, d := range content.Get().Kitchen.Dishes {
			t.Run(d.ID, func(t *testing.T) {
				t.Parallel()
				got := toughFights(t, lvl, func(g *Game) { g.S.Hero.Meal = &Meal{ID: d.ID, Left: 3} })
				t.Logf("Stufe %d %s: %d%% → %d%%", lvl, d.ID, base, got)
				if got > base+12 || got < base-10 {
					t.Error("aus dem Rahmen")
				}
			})
		}
	}
}

// TestPersuade: Reden spart Blut, bringt aber weniger ein.
func TestPersuade(t *testing.T) {
	yes, no := 0, 0
	var xpTalk, xpFight int64
	for ci, cl := range content.Get().Classes {
		for r := range 12 {
			g := classGame(t, cl.ID, 5)
			g.S.Hero.Restore()
			g.S.Hero.Salt = 100
			g.S.Turn = uint64(ci*100 + r)
			pool := g.candidates("wald")
			g.rng = rand.NewPCG(uint64(r), uint64(ci))
			g.battleWith("wald", pool[r%len(pool)], 1+r%2)
			p := g.PersuadeChance()
			if p > 60 || p > 0 && p < 5 {
				t.Fatal("Chance", p)
			}
			if p == 0 {
				continue
			}
			for _, u := range g.S.Battle.Units[1:] {
				xpFight += enemyOf(u).XP
			}
			g.Key("a")
			if g.S.Battle == nil && g.S.Death == nil {
				yes++
				xpTalk += g.S.After.XP
				if len(g.S.After.Loot) > 0 || g.S.After.Salt > 0 {
					t.Fatal("Beute fürs Reden")
				}
			} else if g.S.Battle != nil {
				no++
				n := len(g.S.Log)
				g.Key("a")
				if len(g.S.Log) == n && n < 60 || g.PersuadeChance() != 0 {
					t.Fatal("zweiter Versuch")
				}
			}
		}
	}
	t.Logf("überredet %d, nicht %d, EP %d von %d", yes, no, xpTalk, xpFight)
	if yes*100 < 20*(yes+no) || yes*100 > 60*(yes+no) || xpTalk*2 > xpFight {
		t.Error("Reden unausgewogen")
	}
	// mit einem Herrn nicht
	g := classGame(t, "barde", 9)
	e, _ := content.Get().Enemy("knochenfuerst")
	g.battleWith("gruft", e, 1)
	turn := g.S.Turn
	if g.Key("a"); g.S.Battle == nil || g.PersuadeChance() != 0 || g.S.Turn != turn {
		t.Error("Herr lässt mit sich reden")
	}
}

func TestSpeak(t *testing.T) {
	g := classGame(t, "krieger", 4)
	g.S.UI.Tour = 0
	got := 0
	for day := range 60 {
		g.S.Minute = int64(day)*24*60 + 600
		for range 5 {
			if !g.Key("a") {
				t.Fatal("niemand da")
			}
		}
		got = len(g.S.Hero.Secrets)
	}
	if got < 3 || got > MaxSecrets {
		t.Errorf("Geheimnisse nach 60 Tagen: %d", got)
	}
	data, _ := g.Marshal()
	g2, err := Load(data, false)
	if err != nil || len(g2.S.Hero.Secrets) != got {
		t.Fatal("Geheimnisse nicht gespeichert", err)
	}
}

func TestSecretTrade(t *testing.T) {
	g, p := townGame(t, "krieger", world.Town)
	h := &g.S.Hero
	h.Salt = 1000
	talkRole(t, g, p, "barde")
	g.Talk("hear")
	if len(h.Secrets) != 1 || h.Salt != 1000-g.HearCost() {
		t.Fatal("Barde", h.Secrets, h.Salt)
	}
	if g.Talk("hear"); len(h.Secrets) != 1 || g.S.Town.Say != "week" {
		t.Fatal("nur eines je Woche")
	}
	// kaufen und gleich verkaufen lohnt im Schnitt nicht, auch nicht beim Hehler
	r, sum, n := rand.NewPCG(3, 4), 0, 0
	for range 300 {
		h.Secrets = nil
		if g.learnSecret(r) {
			sum += g.SecretValue(h.Secrets[0]) * 5 / 4
			n++
		}
	}
	if sum/n >= g.HearCost() {
		t.Errorf("Geld aus dem Nichts: %d gegen %d", sum/n, g.HearCost())
	}
	// Klatsch über die eigenen Leute: Schweigen bringt Ruf
	f := g.PlaceFaction(g.S.Town.Place)
	h.Secrets = []Secret{{Kind: SecGossip, Faction: f}, {Kind: SecStash, X: g.S.Pos.X + 9, Y: g.S.Pos.Y}}
	rep, salt := g.Rep(f), h.Salt
	g.Talk("tell")
	g.Key("enter")
	if g.Rep(f) != rep+6 || h.Salt != salt || len(h.Secrets) != 1 {
		t.Fatal("Schweigen", g.Rep(f), h.Salt)
	}
	g.Key("enter")
	if h.Salt <= salt || len(h.Secrets) != 0 {
		t.Fatal("Verkauf")
	}
	// Versteck selbst ausgraben, Schwäche nutzen
	g.S.Town, g.S.UI.Screen = nil, ""
	h.Secrets = []Secret{{Kind: SecStash, X: g.S.Pos.X, Y: g.S.Pos.Y}}
	g.Key("G")
	g.Key("enter")
	if len(g.S.World.Pins) != 1 {
		t.Fatal("Wegmarke")
	}
	salt = h.Salt
	if g.dig(); h.Salt != salt+g.StashSalt() || len(h.Secrets) != 0 || len(g.S.World.Pins) != 0 {
		t.Fatal("graben")
	}
	for i := range g.W.Places {
		if e, ok := g.BossOf(i); ok && e.Boss {
			h.Secrets = []Secret{{Kind: SecWeak, Place: i}}
			g.battleWith("gruft", e, 1)
			if !g.S.Battle.Units[1].Known {
				t.Error("Schwäche wirkt nicht")
			}
			break
		}
	}
}
