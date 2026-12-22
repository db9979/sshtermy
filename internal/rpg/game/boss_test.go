package game

import (
	"maps"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// bossBot spielt wie ein aufmerksamer Mensch: angesagten Angriffen ausweichen,
// bei wenig Leben einen Heiltrank trinken, sonst kämpfen wie simBot.
func bossBot(g *Game) {
	b := g.S.Battle
	h := &g.S.Hero
	hero := b.Units[0].pos()
	danger := map[Point]bool{}
	for _, u := range b.Units[1:] {
		if u.Alive() && u.Wind {
			for _, p := range u.Area {
				danger[p] = true
			}
		}
	}
	if danger[hero] {
		for _, k := range slices.Sorted(maps.Keys(dirs)) { // feste Reihenfolge, sonst würfelt der Test
			d := dirs[k]
			p := Point{X: hero.X + d.X, Y: hero.Y + d.Y}
			if len(k) == 1 && p.X >= 0 && p.Y >= 0 && p.X < ArenaW && p.Y < ArenaH && !danger[p] && Passable(b.At(p.X, p.Y)) && b.At(p.X, p.Y) != TFire && b.UnitAt(p.X, p.Y) < 0 {
				g.Key(k)
				return
			}
		}
	}
	if h.HP*5 < h.MaxHP()*2 {
		for i, it := range h.Inv {
			if it.Base == "heiltrank" {
				g.Use(i)
				return
			}
		}
	}
	simBot(g)
}

// bossRate: Siege in Prozent gegen e auf Stufe lvl, über alle Klassen, und die
// schwächste Klasse. Der Held kommt ausgeruht und mit drei Heiltränken.
// gradeHard: Schwierigkeit für bossRate.
var gradeHard int

func bossRate(t *testing.T, e content.Enemy, lvl, fights int) (all, worst int, who string) {
	worst = 101
	won, n := 0, 0
	for _, cl := range content.Get().Classes {
		w := 0
		for f := range fights {
			g := classGame(t, cl.ID, lvl)
			gearHero(g, uint64(f))
			g.rng = rand.NewPCG(uint64(f), uint64(lvl))
			g.S.Hero.Restore()
			pot := newItem("heiltrank", 0, lvl)
			pot.N = 3
			g.S.Hero.Inv = []Item{pot}
			g.S.Hard = gradeHard
			g.battleWith("gruft", e, 1)
			if !e.Boss {
				u := &g.S.Battle.Units[1]
				u.Guard = true
				u.HP = enemyOf(*u).HP
			}
			for k := 0; g.S.Battle != nil && k < 300; k++ {
				bossBot(g)
			}
			if g.S.Battle == nil && g.S.Death == nil {
				w++
			}
		}
		won, n = won+w, n+fights
		if p := w * 100 / fights; p < worst {
			worst, who = p, cl.ID
		}
	}
	return won * 100 / n, worst, who
}

// TestBossBalance: jeder Herr ist auf seiner Stufe eine echte Gefahr und wird
// mit ein, zwei Stufen mehr machbar, auch der König.
func TestBossBalance(t *testing.T) {
	if raceBuild {
		t.Skip("lange Simulation")
	}
	for _, e := range content.Get().Enemies {
		if !e.Boss {
			continue
		}
		t.Run(e.ID, func(t *testing.T) {
			t.Parallel()
			at, _, _ := bossRate(t, e, e.Level, 8)
			up, _, _ := bossRate(t, e, e.Level+2, 8)
			t.Logf("Stufe %d: %d %%, zwei Stufen höher: %d %%", e.Level, at, up)
			if at < 35 || at > 88 {
				t.Errorf("auf Stufe %d gewinnt der Testspieler %d %%, gewollt 35 bis 88", e.Level, at)
			}
			if up < 58 {
				t.Errorf("auf Stufe %d gewinnt der Testspieler nur %d %%", e.Level+2, up)
			}
		})
	}
}

// TestGuardBalance: Wächter sind leichter als die Herren, aber keine Dreingabe.
func TestGuardBalance(t *testing.T) {
	if raceBuild {
		t.Skip("lange Simulation")
	}
	seen := map[string]bool{}
	for n := range 3 {
		s := s1
		s.Number = n
		g := newGame(t, s, world.Large)
		for i := range g.W.Places {
			e, ok := g.BossOf(i)
			if !ok || e.Boss || seen[e.ID] {
				continue
			}
			seen[e.ID] = true
			base, _ := content.Get().Enemy(e.ID)
			t.Run(e.ID, func(t *testing.T) {
				t.Parallel()
				all, worst, who := bossRate(t, base, e.Level, 8)
				t.Logf("Stufe %d: %d %%, schwächste Klasse %s %d %%", e.Level, all, who, worst)
				if all < 45 {
					t.Errorf("Wächter zu stark: %d %%", all)
				}
			})
		}
	}
}

// TestGuards: neben den Herren gibt es Wächter ohne Siegel; einer fällt, die
// Siegel bleiben gleich, und er steht nicht wieder auf.
func TestGuards(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	at := -1
	for i, pl := range g.W.Places {
		if pl.Kind == world.Ruin && !g.SealPlace(i) {
			at = i
			break
		}
	}
	if at < 0 {
		t.Fatal("keine Ruine mit Wächter")
	}
	e, ok := g.BossOf(at)
	if !ok || e.Boss {
		t.Fatalf("%s ist kein Wächter", e.ID)
	}
	pl := g.W.Places[at]
	g.S.Pos = Point{X: pl.X, Y: pl.Y}
	g.Key(">")
	g.newFloor(g.CryptDepth(at)-1, false)
	k := slices.IndexFunc(g.S.Crypt.Mobs, func(m Mob) bool { return m.Boss })
	if k < 0 {
		t.Fatal("Wächter fehlt")
	}
	g.cryptFight(k)
	b := g.S.Battle
	if b == nil || !b.Units[1].Guard || b.Units[1].HP != e.HP {
		t.Fatalf("Wächter nicht gestärkt: %+v", b)
	}
	b.Units[1].HP = 0
	g.kill(1)
	if !g.BossDown(at) || g.Seals() != 0 || g.S.Hero.Stats.Bosses != 0 || g.Act() != "auftakt" {
		t.Fatalf("besiegt %v, Siegel %d, Akt %s", g.BossDown(at), g.Seals(), g.Act())
	}
	if d, err := g.Marshal(); err != nil {
		t.Fatal(err)
	} else if l, err := Load(d, false); err != nil || !l.BossDown(at) {
		t.Fatal("Wächter nach dem Laden wieder da", err)
	}
}
