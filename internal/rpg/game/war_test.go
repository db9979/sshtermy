package game

import (
	"math/rand/v2"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

func TestWar(t *testing.T) {
	g := taleGame(t, s1, TaleWar, HardNormal)
	w := g.War()
	if w == nil || len(w.Own) != warPlaces || g.Act() != "n_ruf" || g.StoryGoal() != -1 || g.WarGoal() != WarNeed {
		t.Fatalf("%+v, Akt %s", w, g.Act())
	}
	for _, f := range Banners {
		if n := g.Held(f); n != 4 {
			t.Errorf("%s hält %d Siedlungen", f, n)
		}
	}
	g.pass(30 * 24 * 60)
	if w.Moves != 0 || g.Storm() {
		t.Error("Krieg ohne Banner")
	}
	g.Key("g")
	g.Key("enter")
	if g.Banner() != "" {
		t.Fatal("Wahl ohne Rückfrage")
	}
	g.Key("enter")
	if g.Banner() != "salzgilde" || g.Act() != "n_krieg" {
		t.Fatalf("Banner %q, Akt %s", g.Banner(), g.Act())
	}
	g.S.UI.Screen = ""
	goal := g.StoryGoal()
	k := g.WarIndex(goal)
	if k < 0 || w.Own[k] == g.Banner() {
		t.Fatal("Ziel ist keine fremde Siedlung")
	}
	g.goTo(goal)
	n := g.garrisonN(k)
	g.Key("g")
	g.Key("enter")
	if g.S.Battle == nil || len(g.S.Battle.Units) != n+1 || enemyOf(g.S.Battle.Units[1]).Level != g.GarrisonLevel(k) {
		t.Fatal("kein Sturm")
	}
	g.S.Hero.HP = g.S.Hero.MaxHP()
	for i := 1; g.S.Battle != nil; i++ {
		g.S.Battle.Units[i].HP = 0
		g.kill(i)
	}
	g.closeAfter()
	g.S.UI.Screen = ""
	if w.Own[k] != g.Banner() || w.Battles != 1 || g.PlaceFaction(goal) != "salzgilde" {
		t.Fatalf("nicht erobert: %+v", w)
	}
	g.S.Hero.Salt = 1000
	g.Key("g")
	if !g.Key("enter") || !w.Forts[k] || g.Key("enter") {
		t.Error("keine Palisaden")
	}
	g = reload(t, g)
	if w = g.War(); w.Own[k] != g.Banner() || !w.Forts[k] || g.Banner() != "salzgilde" {
		t.Fatalf("nach dem Laden: %+v", w)
	}
	// verhandeln, bis es klappt
	k = g.WarIndex(g.StoryGoal())
	g.goTo(g.StoryGoal())
	for range 200 {
		if w.Talks > 0 {
			break
		}
		w.Next = g.Day() + warEvery
		if g.ParleyState(k) == "" && !g.Parley() {
			t.Fatal("Verhandlung geht nicht")
		}
		g.pass(24 * 60)
	}
	if w.Talks != 1 || w.Own[k] != g.Banner() {
		t.Fatalf("nie überzeugt: %+v, Aussicht %d", w, g.ParleyChance(k))
	}
	// Turm
	g.goTo(g.FinalTower())
	if g.enterCrypt(); g.InCrypt() {
		t.Error("Turm offen")
	}
	for k := range w.Own {
		if g.Held(g.Banner()) < g.WarGoal() && w.Own[k] != g.Banner() {
			g.take(k, "talked")
		}
	}
	if g.Act() != "n_turm" || g.StoryGoal() != g.FinalTower() {
		t.Error("Turm bleibt zu", g.Act())
	}
	w.Talks, w.Battles = 0, 3
	if g.warEnding() != "n_banner" {
		t.Error(g.warEnding())
	}
	w.Battles = WarAshes
	if g.warEnding() != "n_asche" {
		t.Error(g.warEnding())
	}
	w.Talks = 4
	if g.warEnding() != "n_tisch" {
		t.Error(g.warEnding())
	}
}

// TestWarPace: wer gar nichts tut, verliert langsam, und wer alle vier Tage
// eine Siedlung nimmt, kommt sicher ans Ziel.
func TestWarPace(t *testing.T) {
	for run := range 12 {
		s := s1
		s.Number = run
		idle := taleGame(t, s, TaleWar, HardNormal)
		idle.ChooseBanner(Banners[run%3])
		idle.pass(20 * 24 * 60)
		if n := idle.Held(idle.Banner()); n < 1 || n > 6 {
			t.Errorf("Lauf %d: nach 20 Tagen ohne Zutun %d Siedlungen", run, n)
		}
		g := taleGame(t, s, TaleWar, HardNormal)
		g.ChooseBanner(Banners[run%3])
		d := 0
		for ; !g.War().Open && d < 80; d += 3 {
			g.take(g.WarIndex(g.warGoal()), "won")
			g.War().Battles++
			g.S.Pos = g.W.Start
			g.pass(3 * 24 * 60)
		}
		if d > 60 {
			t.Errorf("Lauf %d: %d Tage bis zum Turm", run, d)
		}
		t.Logf("Lauf %d: ohne Zutun %d, Turm nach %d Tagen, %d Schlachten", run, idle.Held(idle.Banner()), d, g.War().Battles)
	}
}

// TestGarrisonBalance: jede Besatzung ist auf ihrer Stufe zu schlagen.
func TestGarrisonBalance(t *testing.T) {
	if raceBuild {
		t.Skip("lange Simulation")
	}
	for _, l := range []int{2, 4, 6, 8, 10} {
		for _, f := range Banners {
			won, n := 0, 0
			for _, cl := range content.Get().Classes {
				for r := range 5 {
					g := classGame(t, cl.ID, l)
					gearHero(g, uint64(r))
					g.rng = rand.NewPCG(uint64(r), uint64(l))
					g.S.Hero.Restore()
					pot := newItem("heiltrank", 0, 3)
					pot.N = 2
					g.S.Hero.Inv = []Item{pot}
					e, _ := content.Get().Enemy(garrisons[f])
					g.stormNext = l
					g.battleWith("wiese", e, 1+min(1, l/4))
					for i := 0; g.S.Battle != nil && i < 300; i++ {
						bossBot(g)
					}
					n++
					if g.S.Battle == nil && g.S.Death == nil {
						won++
					}
				}
			}
			p := won * 100 / n
			t.Logf("Stufe %d gegen %s: %d %%", l, f, p)
			// Stufe 2 ist der Einstieg: Dort darf fast nichts schiefgehen.
			if p < 55 || p > 98 && l > 2 {
				t.Errorf("Besatzung %s auf Stufe %d unausgewogen: %d %%", f, l, p)
			}
		}
	}
}
