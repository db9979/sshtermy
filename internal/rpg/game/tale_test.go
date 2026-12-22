package game

import (
	"context"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// taleGame: neue Welt mit gewählter Geschichte.
func taleGame(t *testing.T, s seed.Seed, tale string, hard int) *Game {
	t.Helper()
	g, err := New(context.Background(), s, Normal, world.Medium, t0)
	if err != nil {
		t.Fatal(err)
	}
	if !g.ChooseTale(tale, hard) {
		t.Fatal("ChooseTale", tale)
	}
	h, err := NewHero("Ilsa Sturmfels", "zwerg", "krieger", "koehlerkind", [6]int{15, 13, 14, 8, 12, 10}, false)
	if err != nil || !g.SetHero(h, Normal) {
		t.Fatal("SetHero", err)
	}
	g.S.Calm = 1 << 30
	return g
}

func (g *Game) goTo(i int) { g.S.Pos = Point{X: g.W.Places[i].X, Y: g.W.Places[i].Y} }

func reload(t *testing.T, g *Game) *Game {
	t.Helper()
	b, err := g.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	l, err := Load(b, false)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestWinter(t *testing.T) {
	g := taleGame(t, s1, TaleWinter, HardNormal)
	if g.Act() != "w_auftakt" || g.StoryGoal() < 0 {
		t.Fatalf("Akt %s, Ziel %d", g.Act(), g.StoryGoal())
	}
	if b, _ := g.BossOf(g.FinalTower()); b.ID != "frostkoenigin" {
		t.Fatalf("im Turm sitzt %s", b.ID)
	}
	if _, _, f := g.Warmth(); f != 0 {
		t.Errorf("%d Siedlungen gleich eingefroren", f)
	}
	// der Frost wächst stetig und erreicht am Ende alles
	last := 0
	for d := range 9 {
		g.S.Minute = int64(d*6) * 24 * 60
		if _, _, f := g.Warmth(); f < last {
			t.Errorf("Tag %d: Frost geht zurück", d*6)
		} else {
			last = f
		}
		t.Logf("Tag %d: %d von %d eingefroren", g.Day(), last, len(g.settlements()))
	}
	if last != len(g.settlements()) {
		t.Errorf("am Ende nur %d von %d eingefroren", last, len(g.settlements()))
	}
	home := g.settlements()[0]
	g.goTo(home)
	if g.enterTown(); g.S.Town != nil || g.CurrentBoard() != nil {
		t.Error("eingefrorene Siedlung ist offen")
	}
	if g.LightEmber() {
		t.Error("Glut ohne Glutkern")
	}
	pct := g.QueenPct()
	g.S.World.Bosses = append(g.S.World.Bosses, g.weakestLord())
	if g.Embers() != 1 || g.Act() != "w_glut" || g.QueenPct() >= pct {
		t.Errorf("Glut %d, Akt %s, Königin %d → %d %%", g.Embers(), g.Act(), pct, g.QueenPct())
	}
	g.Key("g")
	if !g.Key("enter") || g.Embers() != 0 || g.FrozenPlace(home) || g.LightEmber() {
		t.Error("Glutkern taut die Siedlung nicht auf")
	}
	g = reload(t, g)
	if g.Tale() != TaleWinter || len(g.S.World.Story.Saved) != 1 {
		t.Errorf("geladen: %+v", g.S.World.Story)
	}
	g.goTo(g.FinalTower())
	if g.enterCrypt(); g.InCrypt() {
		t.Error("Tor offen ohne vier Glutkerne")
	}
	for g.Seals() < g.NeedSeals() {
		g.S.World.Bosses = append(g.S.World.Bosses, g.weakestLord())
	}
	if g.enterCrypt(); !g.InCrypt() || g.Act() != "w_finale" {
		t.Error("Tor bleibt zu")
	}
	if e := g.ending(); e != "w_still" {
		t.Errorf("Ende %s, obwohl fast alles eingefroren ist", e)
	}
	g.S.Minute = 5 * 24 * 60
	if e := g.ending(); e != "w_frueh" {
		t.Errorf("Ende %s am fünften Tag", e)
	}
}

// Jeder Fall ist lösbar: alle Spuren lassen genau eine Person übrig.
func TestCrimeSolvable(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	culprits := map[int]bool{}
	for range 40 {
		g := taleGame(t, seed.Random(r), TaleCrime, HardNormal)
		c := g.Crime()
		culprits[c.Culprit] = true
		if f := c.fit(content.StoryPages); len(f) != 1 || f[0] != c.Culprit {
			t.Fatalf("nicht lösbar: %v", f)
		}
		names := map[string]bool{}
		for _, p := range c.People {
			names[p.Name] = true
		}
		if len(names) != Suspects {
			t.Errorf("doppelte Namen: %v", names)
		}
		if g.S.World.Story.Clues != 1 {
			t.Errorf("%d Spuren am Tatort", g.S.World.Story.Clues)
		}
	}
	if len(culprits) < 4 {
		t.Errorf("immer dieselben Täter: %v", culprits)
	}
}

func TestCrime(t *testing.T) {
	g := taleGame(t, s1, TaleCrime, HardNormal)
	c := g.Crime()
	if g.Act() != "k_tat" || g.W.Places[g.crimeHomes()[0]].Name != crimeTown {
		t.Fatalf("Akt %s", g.Act())
	}
	g.goTo(c.People[c.Culprit].Home)
	if g.Accuse(c.Culprit); g.S.World.Story.Side != "" {
		t.Error("Anklage ohne Beweise zählt")
	}
	for range 60 { // Verhöre, bis alle geredet haben
		if i := g.NextSuspect(&c); i >= 0 {
			g.goTo(c.People[i].Home)
			g.Question(i)
			g.pass(24 * 60)
			g.S.World.Story.Day = g.Day() // die Frist ist hier egal
		}
	}
	if len(g.S.World.Story.Asked) != Suspects || g.Act() != "k_spuren" {
		t.Fatalf("verhört %v, Akt %s", g.S.World.Story.Asked, g.Act())
	}
	for g.findClue() {
	}
	// falsche Anklage kostet Ruf und ein Ende
	wrong := (c.Culprit + 1) % Suspects
	g.goTo(c.People[wrong].Home)
	rep := g.Rep(g.PlaceFaction(c.People[wrong].Home))
	g.S.UI.Screen, g.S.UI.Sel = ScrStory, wrong
	g.Key("a")
	if len(g.S.World.Story.Wrong) != 0 {
		t.Fatal("Anklage ohne Rückfrage")
	}
	g.Key("a")
	if !slices.Equal(g.S.World.Story.Wrong, []int{wrong}) || g.Rep(g.PlaceFaction(c.People[wrong].Home)) >= rep || g.crimeEnding() != "k_blut" {
		t.Errorf("falsche Anklage: %+v", g.S.World.Story)
	}
	g.S.World.Story.Day = g.Day() - murderEvery
	g.pass(10)
	if len(g.S.World.Story.Dead) != 1 || slices.Contains(g.S.World.Story.Dead, c.Culprit) {
		t.Errorf("kein zweiter Mord: %v", g.S.World.Story.Dead)
	}
	g.goTo(c.People[c.Culprit].Home)
	g.S.UI.Sel = c.Culprit
	g.Key("a")
	g.Key("a")
	den := g.DenPlace()
	if g.Act() != "k_jagd" || den < 0 || g.StoryGoal() != den {
		t.Fatalf("Akt %s, Versteck %d", g.Act(), den)
	}
	g = reload(t, g)
	if b, _ := g.BossOf(den); b.ID != "maskierter" || g.CryptDepth(den) == 0 {
		t.Errorf("im Versteck sitzt %s", b.ID)
	}
	if h := g.Crime(); h.Culprit != c.Culprit || h.People != c.People || !slices.Equal(h.Order, c.Order) {
		t.Error("Fall nach dem Laden anders")
	}
	g.S.World.Bosses = append(g.S.World.Bosses, den)
	if g.Act() != "k_ende" {
		t.Errorf("Akt %s nach dem Sieg", g.Act())
	}
}

// TestTaleVictory: der Sieg über den Endgegner jeder Geschichte beendet den
// Lauf mit einem ihrer Enden, danach geht eine andere Geschichte.
func TestTaleVictory(t *testing.T) {
	for _, tale := range content.Get().Tales.List {
		g := taleGame(t, s1, tale.ID, HardNormal)
		at := g.FinalTower()
		switch tale.ID {
		case TaleSalt:
			g.S.World.Story.Side = "haintreue"
		case TaleCrime:
			c := g.Crime()
			g.S.World.Story.Clues = 5
			g.goTo(c.People[c.Culprit].Home)
			g.Accuse(c.Culprit)
			at = g.DenPlace()
		case TaleWinter:
			for g.Seals() < g.NeedSeals() {
				g.S.World.Bosses = append(g.S.World.Bosses, g.weakestLord())
			}
		case TaleWar:
			g.ChooseBanner(Banners[0])
			g.War().Open = true
		case TaleBlood:
			g.Echo().Won = Duels
		}
		g.goTo(at)
		g.enterCrypt()
		if !g.InCrypt() {
			t.Fatal(tale.ID, "Tor zu")
		}
		g.newFloor(g.CryptDepth(at)-1, false)
		k := slices.IndexFunc(g.S.Crypt.Mobs, func(m Mob) bool { return m.Boss })
		if k < 0 {
			t.Fatal(tale.ID, "kein Endgegner")
		}
		g.S.Crypt.Fight = k
		g.cryptBattleOver(true)
		if g.S.Death == nil || g.S.Death.End != EndVictory {
			t.Fatalf("%s: kein Sieg", tale.ID)
		}
		if _, x, ok := content.Get().EndingOf(g.S.Death.CauseArg); !ok || x.ID != tale.ID {
			t.Errorf("%s: Ende %q gehört zu %q", tale.ID, g.S.Death.CauseArg, x.ID)
		}
		g.leaveWorld(*g.S.Death)
		if !g.ChooseTale(TaleWinter, HardHard) {
			t.Errorf("%s: keine neue Geschichte wählbar", tale.ID)
		}
	}
}

// TestDifficulty: Erzählung ist spürbar leichter, Schwer spürbar schwerer,
// aber auf der richtigen Stufe noch zu schaffen.
func TestDifficulty(t *testing.T) {
	if raceBuild {
		t.Skip("lange Simulation")
	}
	rate := func(hard, lvl int) int {
		won, n := 0, 0
		for _, cl := range content.Get().Classes {
			for f := range 4 {
				for _, id := range []string{"knochenfuerst", "kultpriester"} {
					e, _ := content.Get().Enemy(id)
					g := classGame(t, cl.ID, e.Level+lvl)
					gearHero(g, uint64(f))
					g.S.Hard = hard
					g.rng = rand.NewPCG(uint64(f), uint64(hard+5))
					g.S.Hero.Restore()
					g.battleWith("gruft", e, 1)
					for k := 0; g.S.Battle != nil && k < 300; k++ {
						bossBot(g)
					}
					n++
					if g.S.Battle == nil && g.S.Death == nil {
						won++
					}
				}
			}
		}
		return won * 100 / n
	}
	easy, normal, hard, hardUp := rate(HardTale, 0), rate(HardNormal, 0), rate(HardHard, 0), rate(HardHard, 2)
	t.Logf("Siege gegen Herren: Erzählung %d %%, Normal %d %%, Schwer %d %%, Schwer zwei Stufen höher %d %%", easy, normal, hard, hardUp)
	if easy < normal+8 || hard > normal-8 || hard < 15 || hardUp < 50 {
		t.Error("Schwierigkeit unausgewogen")
	}
}
