package game

import (
	"slices"
	"strings"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/world"
)

func TestStoryActs(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	if g.Act() != "auftakt" || g.S.World.Story.Told != "auftakt" {
		t.Fatalf("Start: Akt %q, erzählt %q", g.Act(), g.S.World.Story.Told)
	}
	goal := g.StoryGoal()
	if goal < 0 || g.CryptDepth(goal) == 0 || goal == g.FinalTower() {
		t.Fatalf("Auftakt-Ziel %d ist keine Gruft", goal)
	}
	if g.SealsTotal() < SealsNeeded {
		t.Fatalf("nur %d Herren mit Siegel", g.SealsTotal())
	}
	// Herren fallen der Reihe nach (wie nach einem Kampf)
	down := func() {
		i := g.StoryGoal()
		g.S.World.Bosses = append(g.S.World.Bosses, i)
		g.findPage()
		g.storyCheck()
	}
	want := []string{"spur", "siegel", "siegel", "wahl"}
	for _, a := range want {
		down()
		if g.Act() != a || g.S.World.Story.Told != a {
			t.Fatalf("nach %d Siegeln: Akt %q", g.Seals(), g.Act())
		}
	}
	if len(g.S.World.Story.Pages) != 4 {
		t.Errorf("%d Chronikseiten", len(g.S.World.Story.Pages))
	}
	if g.StoryGoal() != -1 {
		t.Error("in der Wahl gibt es kein Ortsziel")
	}
	// Wahl: zweimal Enter in der Geschichte
	g.Key("g")
	if g.S.UI.Screen != ScrStory {
		t.Fatal("g öffnet die Geschichte nicht")
	}
	g.Key("down")
	before := g.Rep("grauer_orden")
	g.Key("enter")
	if g.S.World.Story.Side != "" {
		t.Fatal("eine Taste wählt schon")
	}
	g.Key("enter")
	if g.S.World.Story.Side != "grauer_orden" || g.Act() != "finale" {
		t.Fatalf("Seite %q, Akt %q", g.S.World.Story.Side, g.Act())
	}
	if g.Rep("grauer_orden") <= before {
		t.Error("Wahl bringt keinen Ruf")
	}
	if g.ChooseSide("salzgilde") {
		t.Error("Seite lässt sich wechseln")
	}
	if g.StoryGoal() != g.FinalTower() {
		t.Error("Finale zeigt nicht zum Turm des Königs")
	}
	// erwürfelt, aber fest je Welt
	h := newGame(t, s1, world.Medium)
	if g.Figure().ID != h.Figure().ID || g.KingName() != h.KingName() || g.KingHome() != h.KingHome() {
		t.Error("Vorgeschichte nicht fest je Welt")
	}
	// Stand übersteht Speichern und Laden
	data, err := g.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	l, err := Load(data, false)
	if err != nil {
		t.Fatal(err)
	}
	if l.S.World.Story.Side != "grauer_orden" || len(l.S.World.Story.Pages) != 4 {
		t.Errorf("geladen: %+v", l.S.World.Story)
	}
}

func TestFiguresDiffer(t *testing.T) {
	seen := map[string]bool{}
	for n := range 40 {
		s := s1
		s.Number = n
		g := newGame(t, s, world.Small)
		seen[g.Figure().ID] = true
	}
	if len(seen) < 4 {
		t.Errorf("nur %d verschiedene Vorgeschichten in 40 Welten", len(seen))
	}
}

// TestSealsPlausible: in jeder Weltgröße höchstens sieben Herren, jeder nur
// einmal, genug für das Tor; das erste Ziel ist ein schwacher Herr und die
// Ziele werden nie leichter.
func TestSealsPlausible(t *testing.T) {
	for _, size := range []world.Size{world.Small, world.Medium, world.Large} {
		for n := range 4 {
			s := s1
			s.Number = n
			g := newGame(t, s, size)
			seen := map[string]bool{}
			for i := range g.W.Places {
				if !g.SealPlace(i) {
					continue
				}
				e, _ := g.BossOf(i)
				if seen[e.ID] {
					t.Errorf("Größe %v Welt %d: %s doppelt", size, n, e.ID)
				}
				seen[e.ID] = true
			}
			if len(seen) != g.SealsTotal() || len(seen) > 7 || len(seen) < g.NeedSeals() || g.NeedSeals() < 2 {
				t.Errorf("Größe %v Welt %d: %d Siegel, nötig %d", size, n, len(seen), g.NeedSeals())
			}
			last := 0
			for k := 0; g.StoryGoal() >= 0; k++ {
				e, _ := g.BossOf(g.StoryGoal())
				if k == 0 && e.Level > 5 {
					t.Errorf("Größe %v Welt %d: der Traum führt zu %s, Stufe %d", size, n, e.ID, e.Level)
				}
				if e.Level < last {
					t.Errorf("Größe %v Welt %d: Ziel %s ist leichter als das vorige", size, n, e.ID)
				}
				last = e.Level
				g.S.World.Bosses = append(g.S.World.Bosses, g.StoryGoal())
			}
		}
	}
}

// TestOldSeals: ältere Stände kannten denselben Herrn mehrfach; ein besiegter
// zählt weiter als Siegel, auch wenn er nicht der nächste war.
func TestOldSeals(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	for i := range g.W.Places {
		if e, ok := g.lordOf(i); ok && !e.Final && !g.SealPlace(i) {
			g.S.World.Bosses, g.lords = []int{i}, nil
			if g.Seals() != 1 || !g.SealPlace(i) {
				t.Fatalf("Ort %d (%s): %d Siegel", i, e.ID, g.Seals())
			}
			return
		}
	}
	t.Skip("jeder Herr nur einmal")
}

// TestKingNameFits: der Vorname passt zur Vorgeschichte.
func TestKingNameFits(t *testing.T) {
	for n := range 60 {
		s := s1
		s.Number = n
		g := newGame(t, s, world.Small)
		first, _, _ := strings.Cut(g.KingName(), " ")
		switch g.Figure().Sex {
		case "m":
			if !slices.Contains(namesHe, first) {
				t.Errorf("%s heißt %s", g.Figure().ID, first)
			}
		case "f":
			if !slices.Contains(namesShe, first) {
				t.Errorf("%s heißt %s", g.Figure().ID, first)
			}
		}
	}
}
