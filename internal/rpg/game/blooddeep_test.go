package game

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

func winDuel(t *testing.T, g *Game) {
	t.Helper()
	g.goTo(g.Echo().At)
	g.Key("g")
	if !g.Key("enter") || g.S.Battle == nil || g.S.Battle.Units[1].Echo != g.Echo().Won+1 {
		t.Fatal("kein Zweikampf")
	}
	g.S.Hero.HP = g.S.Hero.MaxHP()
	g.S.Battle.Units[1].HP = 0
	g.kill(1)
	g.closeAfter()
	g.S.UI.Screen = ""
}

func TestBlood(t *testing.T) {
	g, h := newGame(t, s1, world.Medium), Hero{}
	h, g.S.Hero = g.S.Hero, Hero{}
	if !g.ChooseTale(TaleBlood, HardNormal) {
		t.Fatal("ChooseTale")
	}
	g.SetBlood(BloodOf(Report{Name: "Runa Eibe", Race: "elf", Class: "magier", Level: 9, Place: "Salzfurt"}))
	if !g.SetHero(h, Normal) {
		t.Fatal("SetHero")
	}
	g.S.Calm = 1 << 30
	b := g.Echo()
	if b == nil || b.Name != "Runa Eibe" || g.Act() != "b_ruf" || g.StoryGoal() != b.At || !g.Found(b.At) {
		t.Fatalf("%+v, Akt %s", b, g.Act())
	}
	if e, _ := g.BossOf(g.FinalTower()); e.ID != "blut_zauber" {
		t.Errorf("im Turm sitzt %s", e.ID)
	}
	g.goTo(g.FinalTower())
	if g.enterCrypt(); g.InCrypt() || g.Duel() {
		t.Error("Turm offen oder Zweikampf am falschen Ort")
	}
	// wer wartet, macht ihn stärker
	at := b.At
	g.pass(echoStays * 24 * 60)
	if b.Taken != 1 || b.At == at || g.EchoPct() != 5 {
		t.Errorf("nicht weitergezogen: %+v", b)
	}
	for range Duels {
		winDuel(t, g)
		g = reload(t, g)
	}
	if b = g.Echo(); b.Won != Duels || len(g.S.World.Story.Pages) != Duels || g.Act() != "b_grab" || g.StoryGoal() != g.FinalTower() {
		t.Fatalf("%+v, Akt %s", b, g.Act())
	}
	if g.bloodEnding() != "b_kreis" {
		t.Error(g.bloodEnding())
	}
	g.findPage()
	g.findPage()
	if g.bloodEnding() != "b_frieden" || g.EchoPct() >= 0 {
		t.Error(g.bloodEnding(), g.EchoPct())
	}
	g.goTo(g.FinalTower())
	if g.enterCrypt(); !g.InCrypt() {
		t.Error("Turm bleibt zu")
	}
}

// TestDuelBalance: jeder Zweikampf ist auf seiner Stufe eng, aber machbar.
func TestDuelBalance(t *testing.T) {
	if raceBuild {
		t.Skip("lange Simulation")
	}
	for k := 1; k <= Duels; k++ {
		for _, id := range []string{"blut_klinge", "blut_bogen", "blut_zauber"} {
			won, n := 0, 0
			for _, cl := range content.Get().Classes {
				for f := range 6 {
					g := classGame(t, cl.ID, DuelLevel(k))
					gearHero(g, uint64(f))
					g.rng = rand.NewPCG(uint64(f), uint64(k))
					g.S.Hero.Restore()
					pot := newItem("heiltrank", 0, 3)
					pot.N = 2
					g.S.Hero.Inv = []Item{pot}
					e, _ := content.Get().Enemy(id)
					g.echoNext = k
					g.battleWith("wiese", e, 1)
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
			t.Logf("Zweikampf %d gegen %s: %d %%", k, id, p)
			if p < 50 || p > 95 {
				t.Errorf("Zweikampf %d gegen %s unausgewogen: %d %%", k, id, p)
			}
		}
	}
}

func TestDeep(t *testing.T) {
	g := taleGame(t, s1, TaleDeep, HardNormal)
	camp := g.Camp()
	if camp < 0 || g.CryptDepth(camp) != ShaftDepth || g.CurrentBoard() != nil || len(g.TravelTargets()) != 0 || g.Act() != "h_rand" {
		t.Fatal("Lager falsch angelegt")
	}
	for range 40 { // ringsum nur Nebel
		g.step(Point{X: 1}, true)
		g.step(Point{X: 1, Y: 1}, true)
	}
	if Dist(g.S.Pos, g.W.Start) > campRange || len(g.S.World.Found) > 1 {
		t.Errorf("aus dem Lager gelaufen: %v, %d Orte", g.S.Pos, len(g.S.World.Found))
	}
	g.goTo(camp)
	if g.Key("enter"); g.S.Town == nil {
		t.Error("Enter führt nicht ins Lager")
	}
	g.S.Town = nil
	g.Key(">")
	for f := range ShaftDepth - 1 {
		if g.S.Crypt == nil || g.S.Crypt.Floor != f {
			t.Fatalf("nicht auf Ebene %d", f+1)
		}
		lord := slices.IndexFunc(g.S.Crypt.Mobs, func(m Mob) bool { return m.Boss })
		if want, ok := g.DeepLord(f); ok != (lord >= 0) || ok && want.ID != g.S.Crypt.Mobs[lord].Enemy {
			t.Fatalf("Ebene %d: Herr %v", f+1, lord)
		}
		if lord >= 0 {
			if m := g.S.Crypt.Mobs[lord]; g.CryptAt(m.X, m.Y) != CDown {
				t.Error("Herr steht nicht auf der Treppe")
			}
			g.S.Crypt.Fight = lord
			g.cryptBattleOver(true)
			if !g.DeepLordDown(f) || g.S.Death != nil {
				t.Fatal("Herr zählt nicht")
			}
		}
		g.cryptStairs(CDown)
	}
	if g.Act() != "h_grund" || g.Anchor() != 8 {
		t.Errorf("Akt %s, Seil %d", g.Act(), g.Anchor())
	}
	// Tod im Schacht: das Grab bleibt unten
	g.S.Hero.Salt = 77
	g.die(CauseFall, "fels", 0, 0)
	g.S.Death, g.S.UI.Screen = nil, ""
	g = reload(t, g)
	g.takeGrave()
	if g.S.Hero.Salt != 0 || g.deepEnding() != "h_narben" {
		t.Error("Grab liegt im Lager")
	}
	g.enterCrypt()
	if g.S.Crypt.Floor != 8 {
		t.Fatalf("Seil führt auf Ebene %d", g.S.Crypt.Floor+1)
	}
	for range 3 {
		g.cryptStairs(CDown)
	}
	if g.S.Hero.Salt != 77 {
		t.Error("Grab nicht geborgen")
	}
	for g.S.Crypt != nil {
		g.cryptStairs(CUp)
	}
	if g.S.Pos != g.W.Start {
		t.Error("nicht im Lager")
	}
}

// TestDeepLevels: wer jede Ebene leert, ist beim Abstieg weder weit
// überlegen noch chancenlos.
func TestDeepLevels(t *testing.T) {
	if raceBuild {
		t.Skip("lange Simulation")
	}
	runs, wins, falls := 0, 0, 0
	var lv, at [ShaftDepth]int
	hard := map[string]int{}
	for ci, cl := range content.Get().Classes {
		g := classGame(t, cl.ID, 1)
		g.S.World.Story.ID = TaleDeep
		g.S.Mode = Lenient
		g.rng = rand.NewPCG(uint64(ci), 5)
		runs++
		g.goTo(g.Camp())
		clear := func() bool { // Ebene leeren, true: überlebt
			for len(g.S.Crypt.Mobs) > 0 {
				if h := &g.S.Hero; h.HP*3 < h.MaxHP()*2 { // zurück ins Lager und wieder herab
					h.Restore()
				}
				g.cryptFight(0)
				for i := 0; g.S.Battle != nil && i < 300; i++ {
					bossBot(g)
				}
				if g.S.Death != nil {
					g.S.Death, g.S.UI.Screen, g.S.Battle = nil, "", nil
					return false
				}
				if g.S.After != nil {
					g.closeAfter()
				}
				if g.S.Battle != nil {
					g.S.Battle = nil
					return false
				}
			}
			return true
		}
		for f := 0; f < ShaftDepth; {
			g.S.Crypt = &Crypt{Place: g.Camp(), Fight: -1}
			g.newFloor(f, false)
			if f+1 == ShaftDepth {
				gearHero(g, uint64(ci))
				g.S.Hero.Restore()
				g.S.Crypt.Mobs = slices.DeleteFunc(g.S.Crypt.Mobs, func(m Mob) bool { return !m.Boss })
				lv[f] += g.S.Hero.Level
				g.cryptFight(0)
				for i := 0; g.S.Battle != nil && i < 300; i++ {
					bossBot(g)
				}
				if g.S.Death != nil && g.S.Death.End == EndVictory {
					wins++
				}
				break
			}
			// wer scheitert, kommt mit anderer Ausrüstung wieder
			gearHero(g, uint64(ci*20+f+1000*hard[cl.ID+strconv.Itoa(f)]))
			if n := g.S.Turn; !clear() {
				falls++
				at[f]++
				hard[cl.ID+strconv.Itoa(f)]++
				g.S.Turn = n + 1
				if falls > 60*runs {
					t.Fatalf("%s kommt nicht über Ebene %d", cl.ID, f+1)
				}
				continue
			}
			lv[f] += g.S.Hero.Level
			f++
		}
	}
	for f := range lv {
		lv[f] = lv[f] * 10 / runs
	}
	for k, n := range hard {
		if n > 15 {
			t.Logf("schwer: %s %d Tode", k, n)
		}
	}
	t.Logf("Stufe ×10 nach jeder Ebene: %v, Siege %d von %d, Tode je Lauf %d,%d, je Ebene %v", lv, wins, runs, falls/runs, falls*10/runs%10, at)
	if falls > 12*runs || falls < runs || wins*3 < runs || lv[ShaftDepth-1] < 80 || lv[ShaftDepth-1] > 130 {
		t.Error("Abstieg unausgewogen")
	}
}
