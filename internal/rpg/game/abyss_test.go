package game

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// won: Held hat die Geschichte zu Ende gebracht.
func won(t *testing.T, g *Game) {
	t.Helper()
	at := g.FinalTower()
	g.goTo(at)
	g.S.Crypt = &Crypt{Place: at, Fight: -1}
	g.newFloor(g.CryptDepth(at)-1, false)
	k := slices.IndexFunc(g.S.Crypt.Mobs, func(m Mob) bool { return m.Boss })
	if k < 0 {
		t.Fatal("kein Endgegner")
	}
	g.S.Crypt.Fight = k
	g.cryptBattleOver(true)
	if !g.Won() || g.NeedsHero() || g.S.Death == nil {
		t.Fatal("Held zieht nicht weiter")
	}
	g.Key("enter")
	if g.S.Death != nil || g.S.UI.Screen == ScrDeath {
		t.Fatal("Bericht bleibt stehen")
	}
}

// TestAbyss: nach dem Sieg weiter, hinab, Herr versperrt die Treppe, Seil,
// Speichern und Laden mitten im Abgrund.
func TestAbyss(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	run := g.S.Hero.Run
	won(t, g)
	if g.S.Hero.Run == run || len(g.S.HallPending) != 1 || g.S.HallPending[0].Run != run {
		t.Fatal("Sieg und Weiterziehen teilen einen Eintrag")
	}
	if g.EndFromHall(Report{Run: g.S.Hero.Run, End: EndVictory}) {
		t.Fatal("ein Sieg beendet den Helden nicht")
	}
	g.Key(">")
	if !g.InAbyss() || g.AbyssFloor() != 0 {
		t.Fatal("nicht im Abgrund")
	}
	for n := range AbyssRope {
		if g.AbyssFloor() != n {
			t.Fatalf("Ebene %d statt %d", g.AbyssFloor(), n)
		}
		boss := slices.IndexFunc(g.S.Crypt.Mobs, func(m Mob) bool { return m.Boss })
		if (boss >= 0) != abyssLordFloor(n) {
			t.Fatalf("Ebene %d: Herr %d", n, boss)
		}
		if boss >= 0 {
			g.abyssStairs(CDown)
			if g.AbyssFloor() != n {
				t.Fatal("am Herrn vorbei")
			}
			g.cryptFight(boss)
			if u := g.S.Battle.Units[1]; enemyOf(u).Level != AbyssLevel(n)+1 || u.HP != enemyOf(u).HP {
				t.Fatalf("Herr nicht angehoben: %+v", u)
			}
			g.S.Battle = nil
			g.cryptBattleOver(true)
		}
		g.abyssStairs(CDown)
	}
	if a := g.S.World.Abyss; a.Rope != AbyssRope || a.Best != AbyssRope+1 || g.S.World.AbyssBest != a.Best {
		t.Fatalf("Seil: %+v", a)
	}
	data, err := g.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	h, err := Load(data, false)
	if err != nil || !h.InAbyss() || h.AbyssFloor() != AbyssRope {
		t.Fatal("Laden im Abgrund", err)
	}
	g.abyssStairs(CUp)
	if g.InCrypt() {
		t.Fatal("am Seil geht es hinaus")
	}
	g.enterCrypt()
	if g.AbyssFloor() != AbyssRope {
		t.Fatal("das Seil führt nicht zurück")
	}
}

// TestAfterVictory: in jeder Geschichte lässt sich nach dem Sieg weiterspielen.
func TestAfterVictory(t *testing.T) {
	for _, tale := range content.Get().Tales.List {
		g := newGame(t, s1, world.Medium)
		hero := g.S.Hero
		g.S.Hero = Hero{}
		if tale.ID == TaleBlood {
			g.SetBlood(&Blood{Name: "Alt", Race: "mensch", Class: "krieger", Level: 5})
		}
		if !g.ChooseTale(tale.ID, HardNormal) || !g.SetHero(hero, Normal) {
			t.Fatal(tale.ID)
		}
		won(t, g)
		if g.Deep() && !g.InSettlement() {
			t.Fatal("kein Ruhestand im Lager möglich")
		}
		for range 40 {
			g.pass(12 * 60)
			g.S.Hero.Restore()
		}
		if g.NeedsHero() || g.StoryGoal() != g.S.World.Abyss.Place {
			t.Fatal(tale.ID, "Held fort oder kein Ziel")
		}
		if !g.enterCrypt() || !g.InAbyss() {
			t.Fatal(tale.ID, "kein Abgrund")
		}
	}
}

// abyssRun: wie tief kommt ein Held der Stufe lvl auf einen Zug (mit drei
// Heiltränken, Rast an jedem Seil)?
func abyssRun(t *testing.T, cl string, lvl, hard int, seed uint64) (depth int, xp int64) {
	g := classGame(t, cl, lvl)
	gearHero(g, seed)
	g.S.Hard = hard
	g.rng = rand.NewPCG(seed, uint64(lvl))
	g.openAbyss(g.FinalTower())
	g.goTo(g.FinalTower())
	g.S.Hero.Restore()
	pot := newItem("heiltrank", 0, lvl)
	pot.N = 4
	g.S.Hero.Inv = []Item{pot}
	x0 := g.S.Hero.XP
	g.enterAbyss()
	for g.S.Death == nil && depth < 60 {
		for len(g.S.Crypt.Mobs) > 0 && g.S.Death == nil {
			g.cryptFight(0)
			for k := 0; g.S.Battle != nil && k < 400; k++ {
				bossBot(g)
			}
			if g.S.Battle != nil || g.S.Crypt == nil {
				return depth, g.S.Hero.XP - x0
			}
			h := &g.S.Hero
			h.HP = max(h.HP, min(h.MaxHP(), h.HP+h.MaxHP()/3)) // kurze Rast
			h.MP, h.SP = h.MaxMP(), h.MaxSP()
			g.S.UI.Screen = ""
		}
		if g.S.Death != nil || g.S.Crypt == nil {
			break
		}
		depth++
		g.abyssStairs(CDown)
		if g.AbyssFloor()%AbyssRope == 0 {
			g.S.Hero.Restore()
		}
	}
	return depth, g.S.Hero.XP - x0
}

// TestAbyssDepth: tiefer mit höherer Stufe, und nie ohne Ende.
func TestAbyssDepth(t *testing.T) {
	if raceBuild {
		t.Skip("lange Simulation")
	}
	prev := 0
	for _, lvl := range []int{12, 16, 22, 30} {
		sum, n, worst, best := 0, 0, 99, 0
		var xp int64
		for _, cl := range content.Get().Classes {
			for s := range uint64(3) {
				d, x := abyssRun(t, cl.ID, lvl, HardNormal, s)
				sum, n, worst, best, xp = sum+d, n+1, min(worst, d), max(best, d), xp+x
			}
		}
		t.Logf("Stufe %d: Ø %.1f Ebenen (%d–%d), %d Erfahrung", lvl, float64(sum)/float64(n), worst, best, xp/int64(n))
		if sum <= prev {
			t.Errorf("Stufe %d kommt nicht tiefer", lvl)
		}
		if best >= 60 {
			t.Errorf("Stufe %d findet kein Ende", lvl)
		}
		prev = sum
	}
}

// TestGrades: jeder Salzgrad macht es schwerer, der höchste bleibt schaffbar.
func TestGrades(t *testing.T) {
	if raceBuild {
		t.Skip("lange Simulation")
	}
	e, _ := content.Get().Enemy("eiswitwe")
	for _, hard := range []int{HardHard, HardHard + 3, HardHard + 5, HardHard + 10} {
		gradeHard = hard
		all, worst, who := bossRate(t, e, 13, 10)
		t.Logf("Härte %d: Ø %d %%, %s %d %%", hard, all, who, worst)
	}
	gradeHard = 0
}
