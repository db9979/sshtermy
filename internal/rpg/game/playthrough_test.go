package game

import (
	"context"
	"maps"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Durchspiel-Prüfung: Ein Testspieler spielt jede Hauptgeschichte bis zum
// Ende, mit Wegen, Aufträgen, Ausrüstung, Tränken und Rückzügen, wie es ein
// geduldiger Mensch täte. So fallen Strecken auf, die zu schwer sind oder in
// denen lange nichts geschieht.

func play(t testing.TB, sd seed.Seed, tale, class string, hard, most int) playResult {
	g, err := New(context.Background(), sd, Lenient, world.Medium, t0)
	if err != nil {
		t.Fatal(err)
	}
	if !g.ChooseTale(tale, hard) {
		t.Fatal("ChooseTale", tale)
	}
	p, err := newPilot(g, class, sd.Value())
	if err != nil {
		t.Fatal(err)
	}
	return p.run(context.Background(), most)
}

// TestPlaythrough: jede Geschichte ist mit jeder Art Held zu Ende zu bringen,
// ohne Todesserien, ohne dass die Kraft in Grüften ausgeht und ohne lange
// Strecken, auf denen nichts geschieht. PLAY=2 spielt jede Klasse zweimal und
// zeigt jeden Lauf, TALE=hinab nur diese Geschichte,
// CLASS=krieger,barde nur diese Klassen.
func TestPlaythrough(t *testing.T) {
	if testing.Short() || raceBuild {
		t.Skip("lange Simulation")
	}
	n, _ := strconv.Atoi(os.Getenv("PLAY"))
	only, who := os.Getenv("TALE"), os.Getenv("CLASS")
	var jobs []func() playResult
	sr := rand.New(rand.NewPCG(5, 5))
	for k, tl := range []string{TaleSalt, TaleWinter, TaleCrime, TaleWar, TaleDeep, TaleBlood} {
		for i, cl := range content.Get().Classes {
			for range max(1, n) {
				sd := seed.Random(sr)
				if only != "" && only != tl || who != "" && !strings.Contains(who, cl.ID) || n == 0 && (i+k)%3 != 0 {
					continue
				}
				jobs = append(jobs, func() playResult { return play(t, sd, tl, cl.ID, HardNormal, 40000) })
			}
		}
	}
	out := make([]playResult, len(jobs))
	var wg sync.WaitGroup
	gate := make(chan struct{}, 4)
	for i, j := range jobs {
		wg.Go(func() { gate <- struct{}{}; out[i] = j(); <-gate })
	}
	wg.Wait()
	type total struct {
		runs, deaths, keys, level int
		low                       [6]int
	}
	sum := map[string]total{}
	for _, r := range out {
		for _, k := range []string{r.class, "= " + r.tale} {
			s := sum[k]
			s.runs, s.deaths, s.keys, s.level = s.runs+1, s.deaths+r.deaths, s.keys+r.keys, s.level+r.level
			for i, n := range r.low {
				s.low[i] += n
			}
			sum[k] = s
		}
		if !r.won {
			t.Errorf("%s mit %s nicht zu Ende: Stufe %d, Tag %d, %d Tode %v, %s", r.tale, r.class, r.level, r.day, r.deaths, r.killers, r.stuck)
		}
		if r.dry > 600 {
			t.Errorf("%s mit %s: %d Tasten ohne Ereignis %s", r.tale, r.class, r.dry, r.dryAt)
		}
		if n > 0 {
			t.Logf("%-7s %-12s Tag %3d Stufe %2d Tasten %5d Kämpfe %3d Tode %2d Aufträge %2d öde %4d %s %v | %s", r.tale, r.class, r.day, r.level, r.keys, r.fights, r.deaths, r.quests, r.dry, r.dryAt, r.killers, strings.Join(r.marks, " "))
		}
	}
	for _, k := range slices.Sorted(maps.Keys(sum)) {
		s := sum[k]
		t.Logf("%-14s je Lauf %.1f Tode, %d Tasten, Stufe %d; Tode Gruft/frei %d/%d, wenig Kraft/wenig Leben/sonst/Endgegner %v",
			k, float64(s.deaths)/float64(s.runs), s.keys/s.runs, s.level/s.runs, s.low[0], s.low[1], s.low[2:])
		if k[0] != '=' {
			continue
		}
		if s.deaths > 7*s.runs {
			t.Errorf("%s: %d Tode in %d Läufen", k, s.deaths, s.runs)
		}
		if s.low[2] > s.runs {
			t.Errorf("%s: %d Tode, weil Mana fehlte", k, s.low[2])
		}
	}
}

// TestCryptRest: Rasten im Gewölbe bringt Leben und Mana zurück, solange
// niemand zusieht, und kostet Zeit und Fackel.
func TestCryptRest(t *testing.T) {
	g := taleGame(t, s1, TaleSalt, HardNormal)
	for i := range g.W.Places {
		if g.W.Places[i].Kind == world.Ruin {
			g.goTo(i)
			break
		}
	}
	if g.Key(">"); !g.InCrypt() {
		t.Fatal("keine Gruft")
	}
	c, h := g.S.Crypt, &g.S.Hero
	mob := Mob{Enemy: "ratte", X: c.Pos.X + 2, Y: c.Pos.Y}
	c.Mobs = nil
	h.HP, h.SP, g.S.Light = 3, 1, 10
	m := g.S.Minute
	g.Key(".")
	if h.HP != 4 || h.SP != 3 || g.S.Light != 9 || g.S.Minute != m+10 {
		t.Errorf("nach dem Rasten: Leben %d, Ausdauer %d, Licht %d, %d Minuten", h.HP, h.SP, g.S.Light, g.S.Minute-m)
	}
	c.Mobs, c.Calm = []Mob{mob}, 5
	if !g.CryptVisible(mob.X, mob.Y) {
		t.Skip("kein Platz neben der Treppe")
	}
	g.Key(".")
	if h.HP != 4 {
		t.Error("Rasten vor den Augen eines Gegners")
	}
}
