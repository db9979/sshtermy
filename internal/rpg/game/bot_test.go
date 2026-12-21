package game

import (
	"context"
	"fmt"
	"math/rand/v2"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// botRun: ein Testspieler spielt einen ganzen Lauf: zieht durchs Land,
// kämpft wie simBot, rastet bei wenig Leben oder Mana. Ergebnis: Tod (oder
// nil) und ob er unfair war (aus mindestens 60 % Leben mit einem Zug tot).
type botResult struct {
	class, cause, arg string
	level, turns      int
	dead, unfair      bool
}

func botRun(t *testing.T, sd seed.Seed, class string, steps int) botResult {
	t.Helper()
	g, err := New(context.Background(), sd, Normal, world.Small, t0)
	if err != nil {
		t.Fatal(err)
	}
	cl, _ := content.Get().Class(class)
	base := [6]int{10, 10, 12, 10, 10, 10}
	for i, a := range cl.Primary {
		base[AttrIndex(a)] = []int{15, 14}[min(i, 1)]
	}
	h, err := NewHero("Testa", "mensch", class, "koehlerkind", base, true)
	if err != nil || !g.SetHero(h, Lenient) {
		t.Fatal(class, err)
	}
	r := rand.New(rand.NewPCG(sd.Value(), 0xb07))
	keys := []string{"h", "j", "k", "l", "y", "u", "b", "n"}
	res := botResult{class: class}
	dir := keys[r.IntN(len(keys))]
	for step := range steps {
		hero := &g.S.Hero
		before := hero.HP * 100 / max(1, hero.MaxHP())
		switch {
		case g.S.UI.Screen != "" && g.S.UI.Screen != ScrMap || g.S.UI.Help:
			g.Key("esc")
		case g.S.Town != nil:
			g.Key("esc")
		case g.InBattle():
			simBot(g)
		case hero.HP*2 < hero.MaxHP() || hero.MaxMP() > 0 && hero.MP*3 < hero.MaxMP():
			g.Key(".")
		default:
			if r.IntN(8) == 0 {
				dir = keys[r.IntN(len(keys))]
			}
			if !g.Key(dir) {
				dir = keys[r.IntN(len(keys))]
			}
			if g.S.UI.Confirm != "" { // gefährliches Gelände: lieber nicht
				g.S.UI.Confirm = ""
				dir = keys[r.IntN(len(keys))]
			}
		}
		if g.S.Death != nil {
			d := g.S.Death
			res.dead, res.cause, res.arg, res.level, res.turns = true, d.Cause, d.CauseArg, d.Level, step
			res.unfair = before >= 60
			if res.unfair && testing.Verbose() {
				for _, e := range g.S.Log[max(0, len(g.S.Log)-12):] {
					t.Logf("  %s %s %s", e.Kind, e.Arg, e.Arg2)
				}
				t.Logf("  vorher %d %% von %d", before, hero.MaxHP())
			}
			return res
		}
	}
	res.level, res.turns = g.S.Hero.Level, steps
	return res
}

// TestBotRuns: viele Testläufe über alle Klassen. Kein Held darf aus vollem
// Leben mit einem Zug sterben (unfaire Tode), und die frühen Stufen sollen
// überlebbar sein: höchstens ein Drittel der Läufe endet vor Stufe 3.
func TestBotRuns(t *testing.T) {
	if testing.Short() || raceBuild {
		t.Skip()
	}
	const seeds, steps = 4, 1500
	var all []botResult
	sr := rand.New(rand.NewPCG(7, 7))
	for _, cl := range content.Get().Classes {
		for range seeds {
			all = append(all, botRun(t, seed.Random(sr), cl.ID, steps))
		}
	}
	causes := map[string]int{}
	var sb strings.Builder
	early, unfair := 0, 0
	for _, r := range all {
		if r.dead {
			causes[r.cause+" "+r.arg]++
			if r.level < 3 {
				early++
				fmt.Fprintf(&sb, "früh: %s Stufe %d durch %s (Zug %d)\n", r.class, r.level, r.arg, r.turns)
			}
		}
		if r.unfair {
			unfair++
			t.Errorf("unfairer Tod: %s Stufe %d durch %s %s (Zug %d)", r.class, r.level, r.cause, r.arg, r.turns)
		}
	}
	keys := make([]string, 0, len(causes))
	for k := range causes {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return causes[keys[i]] > causes[keys[j]] })
	for _, k := range keys {
		fmt.Fprintf(&sb, "%3d× %s\n", causes[k], k)
	}
	lv := make([]int, len(all))
	for i, r := range all {
		lv[i] = r.level
	}
	slices.Sort(lv)
	fmt.Fprintf(&sb, "Läufe %d, Stufe Median %d, früh gestorben %d, unfair %d\n", len(all), lv[len(lv)/2], early, unfair)
	t.Log("\n" + sb.String())
	if early*3 > len(all) {
		t.Errorf("%d von %d Läufen enden vor Stufe 3", early, len(all))
	}
}
