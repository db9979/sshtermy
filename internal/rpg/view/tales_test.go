package view

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

func taleGame(tale string) *game.Game {
	g, _ := game.New(context.Background(), seed.Seed{Nature: 5}, game.Normal, world.Medium, time.Unix(0, 0))
	g.ChooseTale(tale, game.HardNormal)
	h, _ := game.NewHero("Ilsa Sturmfels", "zwerg", "krieger", "koehlerkind", [6]int{15, 13, 14, 8, 12, 10}, false)
	g.SetHero(h, game.Normal)
	g.S.Calm = 1 << 30
	return g
}

// goTo: Held an Ort i.
func goTo(g *game.Game, i int) { g.S.Pos = world.Point{X: g.W.Places[i].X, Y: g.W.Places[i].Y} }

// winterGame: Tag 24, zwei Glutkerne geholt, einer entzündet.
func winterGame() *game.Game {
	g := taleGame(game.TaleWinter)
	for i := range g.W.Places {
		if i%4 != 3 {
			g.S.World.Found = append(g.S.World.Found, i)
		}
	}
	slices.Sort(g.S.World.Found)
	g.S.World.Found = slices.Compact(g.S.World.Found)
	for range 3 {
		g.S.World.Bosses = append(g.S.World.Bosses, g.StoryGoal())
	}
	goTo(g, g.FrostList()[1])
	g.LightEmber()
	goTo(g, g.FrostList()[0])
	g.S.Minute = 20*24*60 + 12*60
	for y := range g.W.H {
		for x := range g.W.W {
			i := y*g.W.W + x
			g.S.World.Seen[i/8] |= 1 << (i % 8)
		}
	}
	return g
}

// bloodGame: ein Zweikampf gewonnen, der Wiedergänger wartet hier.
func bloodGame() *game.Game {
	g := taleGame(game.TaleBlood)
	b := g.Echo()
	b.Name, b.Race, b.Class, b.Level, b.Place = "Runa Eibe", "elf", "magier", 9, "Salzfurt"
	b.Won, b.Taken = 1, 1
	g.S.World.Story.Pages = []int{0, 1, 2}
	goTo(g, b.At)
	return g
}

// deepGame: auf Ebene 7, das erste Seil hängt.
func deepGame() *game.Game {
	g := taleGame(game.TaleDeep)
	g.S.World.Story.Best, g.S.World.Story.Downs, g.S.World.Story.Pages = 6, []int{3}, []int{0, 1, 2}
	return g
}

// warGame: Banner gewählt, sechs Siedlungen, der Held steht vor einer fremden.
func warGame() *game.Game {
	g := taleGame(game.TaleWar)
	g.ChooseBanner("salzgilde")
	w := g.War()
	for k := range w.Own {
		if g.Held("salzgilde") < 6 {
			w.Own[k] = "salzgilde"
		}
	}
	w.Forts[0], w.Talks = true, 2
	g.S.World.Found = append(g.S.World.Found, g.WarPlaces()...)
	slices.Sort(g.S.World.Found)
	g.S.World.Found = slices.Compact(g.S.World.Found)
	g.S.Hero.Salt = 200
	goTo(g, g.StoryGoal())
	return g
}

// crimeGame: drei Verhöre, drei Spuren, ein Toter.
func crimeGame() *game.Game {
	g := taleGame(game.TaleCrime)
	c := g.Crime()
	g.S.World.Story.Asked = []int{0, 1, c.Culprit, 3}
	slices.Sort(g.S.World.Story.Asked)
	g.S.World.Story.Asked = slices.Compact(g.S.World.Story.Asked)
	g.S.World.Story.Clues = 3
	for i := range c.People {
		if i != c.Culprit && i != 0 {
			g.S.World.Story.Dead = []int{i}
			break
		}
	}
	goTo(g, c.People[c.Culprit].Home)
	g.S.UI.Sel = c.Culprit
	return g
}

var taleSizes = [][2]int{{80, 22}, {80, 24}, {100, 30}, {120, 40}, {200, 60}, {44, 12}, {19, 5}}

func TestTaleScreens(t *testing.T) {
	check := func(name string, g *game.Game) {
		t.Helper()
		for _, sz := range taleSizes {
			var outs []string
			for sel := range 6 {
				g.S.UI.Sel = sel
				for _, o := range []Options{{}, {Plain: true}, {Square: true, English: true}} {
					checkFit(t, name, Render(g, sz[0], sz[1], pal, o), sz[0], sz[1], o)
				}
				outs = append(outs, outer(Render(g, sz[0], sz[1], pal, Options{})))
			}
			steadyCheck(t, fmt.Sprint(name, sz), outs)
		}
	}
	want := func(g *game.Game, w, h int, ss ...string) {
		t.Helper()
		out := strings.Join(strings.Fields(ansi.Strip(Render(g, w, h, pal, Options{}))), " ")
		for _, s := range ss {
			if !strings.Contains(out, s) {
				t.Errorf("%d×%d: %q fehlt\n%s", w, h, s, ansi.Strip(Render(g, w, h, pal, Options{})))
			}
		}
		if strings.ContainsAny(out, "{}") {
			t.Errorf("Platzhalter übrig\n%s", out)
		}
	}
	g := winterGame()
	g.Key("g")
	want(g, 132, 40, "Der lange Winter", "Glut für die Lebenden", "gerettet", "verstummt", "Frostkönigin", "entzünden")
	want(g, 80, 24, "Glutkerne in der Hand: 2", "noch")
	check("winter", g)
	g.S.UI.Screen = ""
	want(g, 160, 50, "◎", "Glutkern")

	g = crimeGame()
	sel := g.S.UI.Sel
	g.Key("g")
	g.S.UI.Sel = sel
	want(g, 132, 40, "Der Mörder von Eisbrück", "Sechs Lügen", "Motiv", "ermordet", "a anklagen", "passt zur Spur")
	want(g, 80, 24, "Spuren", "Mantel")
	g.Key("a")
	want(g, 132, 40, "Noch einmal a")
	check("mord", g)
	g.S.UI.Sel = sel
	g.Key("a")
	g.Key("a")
	want(g, 132, 40, "Die Maske fällt", "enttarnt und geflohen")
	check("jagd", g)

	g = bloodGame()
	want(g, 160, 50, "Zweikampf fordern")
	g.Key("g")
	want(g, 132, 40, "Das eigene Blut", "Runa Eibe", "Zweikämpfe ◆◇◇", "Erinnerungen 3 von 5", "Enter Zweikampf", "Heimgesuchte Orte: 1")
	want(g, 80, 24, "Runa Eibe", "Zweikampf 2")
	check("blut", g)
	g.S.UI.Screen = ""
	g.Duel()
	want(g, 132, 40, "Runa Eibe, wiedergekehrt")

	g = deepGame()
	want(g, 160, 50, "Hinab in den Schacht, ab")
	g.Key("g")
	want(g, 132, 40, "Hinab", "Seil ins Lager", "der Schlund", "Zettel 3 von 5", "besiegt")
	check("hinab", g)

	g = taleGame(game.TaleWar)
	g.Key("g")
	want(g, 132, 40, "Krieg der drei Banner", "Unter welchem Banner", "Salzgilde", "Haintreue", "für immer")
	want(g, 80, 24, "Unter welchem Banner", "Haintreue")
	check("bannerwahl", g)
	g = warGame()
	want(g, 160, 50, "Stürmen oder verhandeln")
	g.Key("g")
	want(g, 132, 40, "Banner 6 von 8", "Nächster Gegenschlag", "Kriegstreiber", "Verteidiger", "v verhandelt", "Enter stürmen")
	want(g, 80, 24, "Enter stürmt", "v verhandelt")
	check("banner", g)

	// jeder Akt füllt seine Platzhalter
	for _, id := range []string{game.TaleWinter, game.TaleCrime, game.TaleBlood, game.TaleDeep, game.TaleWar} {
		tl, _ := content.Get().Tale(id)
		for _, a := range tl.Acts {
			if a.ID == "k_jagd" {
				continue // der Name steht erst nach der Enttarnung fest
			}
			if s := taleFill(taleGame(id), a.Text.S()+a.Goal.S()+a.Talk.S()); strings.ContainsAny(s, "{}") {
				t.Errorf("%s: %s", a.ID, s)
			}
		}
	}
	for _, e := range []game.Entry{{Kind: game.EvFrozen, Arg: "A"}, {Kind: game.EvEmber, Arg: "1"}, {Kind: game.EvEmberLit, Arg: "A"}, {Kind: game.EvSilent, Arg: "A"}, {Kind: game.EvCold},
		{Kind: game.EvGateIce, Arg: "1", Arg2: "4"}, {Kind: game.EvClue, Arg: "1", Arg2: "2"}, {Kind: game.EvAsked, Arg: "A"}, {Kind: game.EvAskedNo, Arg: "A"}, {Kind: game.EvMurder, Arg: "A"},
		{Kind: game.EvHanged, Arg: "A"}, {Kind: game.EvUnmasked, Arg: "A", Arg2: "B"}, {Kind: game.EvAccuseNo},
		{Kind: game.EvHaunt, Arg: "A", Arg2: "B"}, {Kind: game.EvDuel, Arg: "A", Arg2: "1"}, {Kind: game.EvDuelWon, Arg: "A", Arg2: "1"}, {Kind: game.EvDuelWon, Arg: "A", Arg2: "3"}, {Kind: game.EvMemory, Arg: "0"},
		{Kind: game.EvGateBlood, Arg: "A"}, {Kind: game.EvMist}, {Kind: game.EvDeepLord, Arg: "rattenkoenig", Arg2: "4"}, {Kind: game.EvNote, Arg: "0"},
		{Kind: game.EvBanner, Arg: "salzgilde"}, {Kind: game.EvTaken, Arg: "A", Arg2: "won"}, {Kind: game.EvTaken, Arg: "A", Arg2: "talked"}, {Kind: game.EvParleyNo, Arg: "A"}, {Kind: game.EvLost, Arg: "A", Arg2: "salzgilde"},
		{Kind: game.EvWallHeld, Arg: "A", Arg2: "salzgilde"}, {Kind: game.EvFort, Arg: "A"}, {Kind: game.EvRaid, Arg: "A", Arg2: "salzgilde"}, {Kind: game.EvWarOpen}, {Kind: game.EvGateWar, Arg: "1", Arg2: "8"}, {Kind: game.EvSiege, Arg: "A"}} {
		if s := entryText(e); s == "…" || s == "" || strings.Contains(s, "—") {
			t.Errorf("kein Text für %+v: %q", e, s)
		}
	}
}

// TestTalesChoice: die Geschichtenwahl passt in jedes Fenster, springt nicht
// und zeigt Schwierigkeit und erlebte Enden.
func TestTalesChoice(t *testing.T) {
	for _, sz := range taleSizes {
		for _, o := range []Options{{}, {Plain: true}, {Square: true, English: true}} {
			var outs []string
			for sel := range NewTales(nil, 0, true).Count() {
				for _, hd := range []int{game.HardTale, game.HardNormal, game.HardHard, game.HardHard + 1, game.HardMax} {
					c := Tales{Sel: sel, Hard: hd, Back: true, Seen: []string{"w_frueh", "w_still"}, Grades: max(0, hd-1)}
					out := RenderTales(c, sz[0], sz[1], pal, o)
					checkFit(t, "wahl", out, sz[0], sz[1], o)
					outs = append(outs, out)
				}
			}
			if !o.Plain {
				steadyCheck(t, fmt.Sprint("Geschichtenwahl ", sz), outs)
			}
		}
	}
	c := NewTales([]string{"haintreue"}, game.HardHard, true)
	if c.Sel != 1 {
		t.Errorf("Vorauswahl %d, erwartet die erste ohne Ende", c.Sel)
	}
	c.Seen = append(c.Seen, "w_still")
	lock := NewTales(nil, 0, true)
	lock.Select(game.TaleBlood)
	if !lock.SelLocked() || !strings.Contains(ansi.Strip(RenderTales(*lock, 132, 40, pal, Options{})), "Noch verschlossen") {
		t.Error("Das eigene Blut ist ohne Vorgänger offen")
	}
	lock.Blood = &game.Blood{Name: "Runa Eibe", Race: "elf", Class: "magier"}
	if lock.SelLocked() || !strings.Contains(ansi.Strip(RenderTales(*lock, 132, 40, pal, Options{})), "Es ist Runa Eibe") {
		t.Error("Das eigene Blut bleibt verschlossen")
	}
	for _, sz := range [][2]int{{132, 40}, {80, 24}} {
		out := strings.Join(strings.Fields(ansi.Strip(RenderTales(*c, sz[0], sz[1], pal, Options{}))), " ")
		for _, s := range []string{"Der lange Winter", "Überrasch mich", "● Schwer", "Esc zurück"} {
			if !strings.Contains(out, s) {
				t.Errorf("%v: %q fehlt\n%s", sz, s, ansi.Strip(RenderTales(*c, sz[0], sz[1], pal, Options{})))
			}
		}
	}
	c.Sel = c.Count() - 1
	if id := c.Choice(func(int) int { return 0 }); id != "mord" {
		t.Errorf("Überraschung %s, erwartet die erste ohne Ende", id)
	}
}

func BenchmarkFrostMap(b *testing.B) {
	for _, id := range []string{game.TaleSalt, game.TaleWinter} {
		b.Run(id, func(b *testing.B) {
			g := winterGame()
			g.S.World.Story.ID = id
			for b.Loop() {
				Render(g, 200, 60, pal, Options{})
			}
		})
	}
}
