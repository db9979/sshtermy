package game

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// fateWorth: grober Wert einer Wirkung in Salz-Einheiten.
func fateWorth(o content.Outcome) float64 {
	v := float64(o.Salt) + 6*float64(o.Item)
	for _, r := range o.Rep {
		v += 0.5 * float64(r.N)
	}
	if o.Foes != "" {
		v -= 2 // gefährlich, bringt aber auch Beute
	}
	if o.Secret {
		v += 3
	}
	if o.Quest != "" {
		v += 2
	}
	return v
}

// TestFateContent: jede Entscheidung vollständig und keine Wahl klar besser
// als die anderen; wer sofort mehr nimmt, zahlt später.
func TestFateContent(t *testing.T) {
	c := content.Get()
	if len(c.Fates) < 12 {
		t.Fatalf("nur %d Entscheidungen", len(c.Fates))
	}
	quests := map[string]bool{}
	text := func(x content.Text, what string) {
		if x.De == "" || x.En == "" {
			t.Errorf("%s: Text fehlt", what)
		}
	}
	for _, f := range c.Fates {
		if _, ok := c.Story(f.Story); !ok || len(f.Opts) < 2 || len(f.Opts) > 3 {
			t.Errorf("%s: Auftrag oder Zahl der Möglichkeiten", f.Story)
		}
		text(f.Text, f.Story)
		lo, hi := 1e9, -1e9
		for _, o := range f.Opts {
			text(o.Name, f.Story)
			text(o.Say, f.Story)
			text(o.Later.Text, f.Story)
			for _, x := range []content.Outcome{o.Now, o.Later} {
				for _, r := range x.Rep {
					if _, ok := c.Faction(r.F); !ok {
						t.Errorf("%s: Fraktion %q", f.Story, r.F)
					}
				}
				if x.Quest != "" {
					quests[f.Story+":"+o.ID] = true
					if s, ok := c.Story(x.Quest); !ok || s.Needs != f.Story+":"+o.ID {
						t.Errorf("%s: Folgeauftrag %q", f.Story, x.Quest)
					}
				}
			}
			v := fateWorth(o.Now) + fateWorth(o.Later)
			t.Logf("%-24s %-14s sofort %5.1f später %5.1f gesamt %5.1f", f.Story, o.ID, fateWorth(o.Now), fateWorth(o.Later), v)
			lo, hi = min(lo, v), max(hi, v)
		}
		if lo < 2 || hi > 14 || hi-lo > 3 {
			t.Errorf("%s: unausgewogen, %.1f bis %.1f", f.Story, lo, hi)
		}
	}
	for _, s := range c.Quests.Stories {
		if s.Needs != "" && !quests[s.Needs] {
			t.Errorf("%s: niemand schaltet %q frei", s.ID, s.Needs)
		}
	}
}

func TestFateRun(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	g.S.Hero.Level = 5
	g.S.Hero.Restore()
	i := settlement(t, g, "grauer_orden")
	g.S.Quests = []Quest{{ID: "s-salz_der_toten", Story: "salz_der_toten", Tpl: "bounty", Target: "rabenkult", Giver: i, Faction: "grauer_orden", Place: -1, N: 4, Have: 4, Stage: 1}}
	g.questArrive(i)
	if g.S.UI.Screen != ScrFate {
		t.Fatal("keine Entscheidung")
	}
	g.Key("esc")
	if len(g.S.Picks) != 1 || g.S.UI.Screen != "" {
		t.Fatal("aufschieben geht nicht")
	}
	g.Key("q")
	g.Key("2")
	rep, cult := g.Rep("grauer_orden"), g.Rep("haintreue")
	g.Key("enter")
	if len(g.S.Fates) != 1 || g.S.Fates[0].Opt != 1 || g.Rep("grauer_orden") >= rep || g.Rep("haintreue") <= cult {
		t.Fatalf("Wahl ohne Wirkung: %+v %v", g.S.Fates, g.S.World.Rep)
	}
	g.Key("enter")
	if g.chosen("salz_der_toten:frei") {
		t.Fatal("Folgeauftrag zu früh")
	}
	g.offerFate("salz_der_toten")
	if len(g.S.Picks) != 0 {
		t.Fatal("zweimal gefragt")
	}
	// ins Freie, ein paar Tage später
	outside(t, g)
	if g.echo() {
		t.Fatal("Folge am selben Tag")
	}
	g.S.Minute += 7 * 24 * 60
	inv := len(g.S.Hero.Inv)
	if !g.echo() || g.S.UI.Screen != ScrEcho || !g.S.Fates[0].Told || len(g.S.Hero.Inv) != inv+1 || g.S.Fates[0].Item == "" {
		t.Fatalf("keine Folge: %+v", g.S.Fates)
	}
	g.Key("enter")
	if g.echo() || !g.chosen("salz_der_toten:frei") || g.S.Battle != nil {
		t.Fatal("Folge zweimal oder ohne Auftrag")
	}
	// Der Folgeauftrag hängt beim Hain als Erstes am Brett
	for j := range g.W.Places {
		if g.PlaceFaction(j) == "haintreue" {
			g.S.Board = nil
			if b := g.board(j); len(b.Offers) == 0 || b.Offers[0].Story != "nest_der_raben" {
				t.Fatalf("Brett: %+v", b.Offers)
			}
		}
	}
	// Spielstand
	raw, _ := g.Marshal()
	g2, err := Load(raw, false)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(g.S.Fates)
	b, _ := json.Marshal(g2.S.Fates)
	if string(a) != string(b) {
		t.Fatalf("%s\n%s", a, b)
	}
}

// outside: Held auf ein begehbares Feld in der Wildnis, weit weg vom Unland.
func outside(t *testing.T, g *Game) {
	t.Helper()
	for y := range g.W.H {
		for x := range g.W.W {
			if b := g.W.At(x, y).Biome; world.Passable(b) && b != world.Mount && g.W.PlaceAt(x, y) < 0 && g.Zone(x, y) == ZoneWild {
				g.S.Pos = Point{X: x, Y: y}
				return
			}
		}
	}
	t.Fatal("keine Wildnis")
}

// TestFateAmbush: Hinterhalte als Folge sind zu gewinnen, aber nicht
// geschenkt.
func TestFateAmbush(t *testing.T) {
	for _, faction := range []string{"rabenkult", "freie_klingen", "moorschwestern"} {
		for _, lvl := range []int{3, 6, 10, 14} {
			won, n := 0, 0
			for i, cl := range content.Get().Classes {
				for k := range 3 {
					g := classGame(t, cl.ID, lvl)
					g.rng = rand.NewPCG(uint64(i), uint64(k*100+lvl))
					outside(t, g)
					cs := g.fateFoes(faction)
					if len(cs) == 0 {
						t.Fatalf("%s Stufe %d: keine Gegner", faction, lvl)
					}
					if slices.ContainsFunc(cs, func(e content.Enemy) bool { return e.Boss || e.Level > lvl }) {
						t.Fatal("zu starke Gegner")
					}
					g.S.Fates = []Fate{{Story: "weisser_waechter", Told: true}}
					if !g.wildBattle("ebene", cs[pick(g.rng, len(cs))], cs, false) {
						t.Fatal("kein Kampf")
					}
					for turn := 0; g.S.Battle != nil && g.S.Death == nil && turn < 400; turn++ {
						simBot(g)
					}
					n++
					if g.S.Death == nil && g.S.Battle == nil {
						won++
					}
				}
			}
			t.Logf("%-15s Stufe %2d: %d von %d gewonnen", faction, lvl, won, n)
			if won*100 < 75*n {
				t.Errorf("%s Stufe %d: nur %d von %d gewonnen", faction, lvl, won, n)
			}
		}
	}
}
