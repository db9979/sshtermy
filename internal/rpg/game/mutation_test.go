package game

import (
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

func TestMutationContent(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	var code strings.Builder
	for _, f := range files {
		if b, _ := os.ReadFile(f); !strings.HasSuffix(f, "_test.go") {
			code.Write(b)
		}
	}
	c := content.Get()
	if len(c.Mutations) < 12 {
		t.Fatal("zu wenige Mutationen:", len(c.Mutations))
	}
	for _, m := range c.Mutations {
		if m.Name.De == "" || m.Name.En == "" || m.Lore.De == "" || m.Lore.En == "" {
			t.Error(m.ID, "Text fehlt")
		}
		if len(m.Plus) == 0 || len(m.Minus) == 0 {
			t.Error(m.ID, "braucht Gewinn und Preis")
		}
		for _, e := range []map[string][2]int{m.Plus, m.Minus} {
			for k := range e {
				if !strings.Contains(code.String(), `"`+k+`"`) && !strings.HasSuffix(k, "_res") && !slices.Contains(content.Attrs[:], k) {
					t.Errorf("%s: keine Regel liest %q", m.ID, k)
				}
			}
		}
		if len(m.Px) != content.FigureH {
			t.Error(m.ID, "Bildhöhe", len(m.Px))
		}
		a, b := c.Figure(content.Look{Race: "mensch", Class: "krieger"}), c.Figure(content.Look{Race: "mensch", Class: "krieger", Muts: []string{m.ID}})
		diff := 0
		for y := range a {
			for x := range a[y] {
				if a[y][x] != b[y][x] {
					diff++
				}
			}
		}
		if diff < 6 {
			t.Error(m.ID, "ist an der Figur kaum zu sehen:", diff)
		}
	}
}

// TestMutationFlow: Herr fällt, Wahl, zweimal Enter, Priester treibt aus.
func TestMutationFlow(t *testing.T) {
	g := classGame(t, "magier", 8)
	g.offerMutation()
	h := &g.S.Hero
	if len(h.MutOffer) != 3 {
		t.Fatal("Angebot", h.MutOffer)
	}
	first := h.MutOffer[0]
	g.offerMutation()
	if h.MutOffer[0] != first {
		t.Fatal("offene Wahl überschrieben")
	}
	g.Key("M")
	g.Key("esc")
	if g.S.UI.Screen != "" || len(h.MutOffer) != 3 {
		t.Fatal("Esc muss verschieben")
	}
	g.Key("M")
	g.Key("enter")
	if len(h.Muts) != 0 {
		t.Fatal("ohne Rückfrage verändert")
	}
	g.Key("down") // bricht ab
	g.Key("up")
	g.Key("enter")
	g.Key("enter")
	if len(h.Muts) != 1 || h.Muts[0] != first || len(h.MutOffer) != 0 || g.S.UI.Screen != "" {
		t.Fatal("Wahl", h.Muts, h.MutOffer, g.S.UI.Screen)
	}
	g.offerMutation()
	g.Key("M")
	for range 3 {
		g.Key("down")
	}
	salt := h.Salt
	g.Key("enter")
	g.Key("enter")
	if len(h.Muts) != 1 || h.Salt != salt+g.PureSalt() {
		t.Fatal("Ablehnen", h.Muts, h.Salt-salt)
	}
	h.Muts = append(h.Muts, "x", first)
	g.sanitizeMutations()
	if len(h.Muts) != 1 {
		t.Fatal("aufräumen", h.Muts)
	}
}

// TestMutationCure: der Priester treibt die jüngste aus, gegen Salz.
func TestMutationCure(t *testing.T) {
	g, p := townGame(t, "magier", world.Town)
	h := &g.S.Hero
	talkRole(t, g, p, "priester")
	if slices.Contains(g.TalkOptions(), "cure") {
		t.Fatal("nichts auszutreiben")
	}
	h.Muts, h.Salt = []string{"glut", "falke"}, 0
	if !slices.Contains(g.TalkOptions(), "cure") {
		t.Fatal("Priester bietet nichts an")
	}
	if g.Talk("cure"); len(h.Muts) != 2 {
		t.Fatal("ohne Salz geheilt")
	}
	h.Salt = 1000
	if g.Talk("cure"); len(h.Muts) != 1 || h.Muts[0] != "glut" || h.Salt != 1000-g.CureCost() || g.S.Town.Say != "cure" {
		t.Fatal(h.Muts, h.Salt, g.S.Town.Say)
	}
}

// toughFights: Siege in % gegen Gegner, die dem Helden zwei bis drei Stufen
// voraus sind (gegen ebenbürtige gewinnt fast jeder, da fiele nichts auf).
func toughFights(t *testing.T, lvl int, prep func(g *Game)) int {
	won, n := 0, 0
	var pool []content.Enemy
	for _, e := range content.Get().Enemies {
		if e.Tale == "" && e.Level >= lvl+2 && e.Level <= lvl+3 {
			pool = append(pool, e)
		}
	}
	for ci, cl := range content.Get().Classes {
		for r := range 12 {
			g := classGame(t, cl.ID, lvl)
			gearHero(g, uint64(r%6))
			if prep != nil {
				prep(g)
			}
			g.S.Hero.Restore()
			g.S.Hero.Inv = nil
			g.rng = rand.NewPCG(uint64(r), uint64(lvl*100+ci))
			g.battleWith("gruft", pool[(r+ci)%len(pool)], 1)
			for i := 0; g.S.Battle != nil && i < 300; i++ {
				bossBot(g)
			}
			n++
			if g.S.Battle == nil && g.S.Death == nil {
				won++
			}
		}
	}
	return won * 100 / n
}

// TestMutationBalance: keine Mutation ist ein Freilos und keine ruiniert.
func TestMutationBalance(t *testing.T) {
	if raceBuild {
		t.Skip("lange Simulation")
	}
	for _, lvl := range []int{5, 8} {
		t.Run(strconv.Itoa(lvl), func(t *testing.T) {
			t.Parallel()
			base := toughFights(t, lvl, nil)
			for _, m := range content.Get().Mutations {
				t.Run(m.ID, func(t *testing.T) {
					t.Parallel()
					got := toughFights(t, lvl, func(g *Game) { g.S.Hero.Muts = []string{m.ID} })
					t.Logf("Stufe %d %s: %d%% → %d%%", lvl, m.ID, base, got)
					if got > base+15 || got < base-10 {
						t.Errorf("aus dem Rahmen")
					}
				})
			}
		})
	}
}
