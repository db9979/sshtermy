package game

import (
	"context"
	"slices"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

func ownWorld(t *testing.T) *world.World {
	t.Helper()
	w, err := world.Generate(context.Background(), s1.Value(), world.Small)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// ownGame: Held in einem eigenen Abenteuer mit der Geschichte s.
func ownGame(t *testing.T, w *world.World, s *adventure.Story) *Game {
	t.Helper()
	raw, err := (&adventure.Adventure{ID: "test-geschichte", Title: "Der leere Krug", Author: "Ada", Hard: 2, Land: adventure.FromWorld(s1, w), Story: s}).Encode()
	if err != nil {
		t.Fatal(err)
	}
	a, err := adventure.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	g, err := NewModule(a, Normal, t0)
	if err != nil {
		t.Fatal(err)
	}
	if g.ChooseTale(TaleWinter, HardNormal) || !g.ChooseTale(TaleOwn, HardNormal) {
		t.Fatal("nur die eigene Geschichte darf wählbar sein")
	}
	h, err := NewHero("Ilsa Sturmfels", "zwerg", "krieger", "koehlerkind", [6]int{15, 13, 14, 8, 12, 10}, false)
	if err != nil || !g.SetHero(h, Normal) {
		t.Fatal("SetHero", err)
	}
	g.S.Calm = 1 << 30
	return g
}

func pointOf(w *world.World, not world.Point, kinds ...world.PlaceKind) world.Point {
	for _, p := range w.Places {
		if at := (world.Point{X: p.X, Y: p.Y}); at != not && at != w.Start && slices.Contains(kinds, p.Kind) {
			return at
		}
	}
	return world.Point{}
}

// TestOwnStory: jedes Ziel der Reihe nach, eine Entscheidung überspringt
// einen Schritt und legt das Ende fest; der Turm öffnet sich erst zum Finale.
func TestOwnStory(t *testing.T) {
	w := ownWorld(t)
	s := adventure.NewStory(w, "Anfang", "Finale", "Ein Ende")
	fin := s.Final.At
	town := pointOf(w, fin, world.Village, world.Town)
	lair := pointOf(w, fin, world.Ruin, world.Tower)
	prey := adventure.Prey()[0]
	s.Steps = []adventure.Step{
		{Title: "Hin", Goal: adventure.GoalVisit, At: town},
		{Title: "Jagd", Goal: adventure.GoalHunt, Enemy: prey.ID, N: 2},
		{Title: "Salz", Goal: adventure.GoalDeliver, At: town, N: 30},
		{Title: "Herr", Goal: adventure.GoalLord, At: lair},
		{Title: "Wahl", Goal: adventure.GoalChoose, Options: []adventure.Option{{Text: "links"}, {Text: "rechts", Skip: 1, End: 2}}},
		{Title: "Umweg", Goal: adventure.GoalVisit, At: lair},
	}
	s.Endings = append(s.Endings, adventure.Ending{Title: "Das andere Ende", Text: "Der Krug ist voll."})
	g := ownGame(t, w, s)
	want := func(n int) {
		t.Helper()
		g = reload(t, g)
		if got, _ := g.OwnPos(); got != n {
			t.Fatalf("Schritt %d, erwartet %d", got, n)
		}
	}
	want(1)
	tower := g.FinalTower()
	if g.W.Places[tower].X != fin.X || g.gateOpen(tower) {
		t.Fatal("Turm falsch oder schon offen")
	}
	g.S.Pos = town
	g.storyPass(0)
	want(2)
	g.ownKill(content.Enemy{ID: "anders"})
	g.ownKill(prey)
	want(2)
	if g.OwnHave() != 1 {
		t.Fatal("Fortschritt der Jagd")
	}
	g.ownKill(prey)
	want(3)
	g.S.UI.Screen = ScrStory
	g.S.Hero.Salt = 29
	if g.OwnCanGive() || g.ownKey("enter", "") {
		t.Fatal("zu wenig Salz")
	}
	g.S.Hero.Salt = 31
	if !g.storyKey("enter") || g.S.Hero.Salt != 1 {
		t.Fatal("Salz nicht übergeben")
	}
	want(4)
	g.S.World.Bosses = append(g.S.World.Bosses, g.W.PlaceAt(lair.X, lair.Y))
	g.storyPass(0)
	want(5)
	g.S.UI.Screen, g.S.UI.Sel = ScrStory, 0
	g.storyKey("down")
	g.storyKey("enter")
	want(5) // erst die Rückfrage
	g.S.UI.Screen, g.S.UI.Sel, g.S.UI.Confirm = ScrStory, 1, "own1"
	g.storyKey("enter")
	want(7)
	if !g.OwnFinal() || !g.gateOpen(tower) || g.OwnEnd().Title != "Das andere Ende" {
		t.Fatal("Finale nicht offen oder falsches Ende")
	}
	g.goTo(tower)
	g.enterCrypt()
	g.newFloor(g.CryptDepth(tower)-1, false)
	k := slices.IndexFunc(g.S.Crypt.Mobs, func(m Mob) bool { return m.Boss && m.Enemy == s.Final.Boss })
	if k < 0 {
		t.Fatal("gewählter Endgegner fehlt")
	}
	g.S.Crypt.Fight = k
	g.cryptBattleOver(true)
	d := g.S.Death
	if d == nil || d.End != EndVictory || d.Own == nil || d.Own.Text != "Der Krug ist voll." || d.Own.Story != "Der leere Krug" {
		t.Fatalf("Bericht %+v", d)
	}
	// für die Bestenliste des Abenteuers, nicht für die Hallen (ui.rpgOwnRuns)
	if h := g.S.HallPending; len(h) != 1 || h[0].Module != g.S.Module.ID || h[0].Module == "" {
		t.Fatalf("Lauf ohne Abenteuer gemeldet: %+v", h)
	}
}

// TestOwnReward: auch 20 geschenkte Schritte machen keinen Helden stark:
// Der Lohn bringt höchstens ein paar Stufen.
func TestOwnReward(t *testing.T) {
	w := ownWorld(t)
	s := adventure.NewStory(w, "a", "b", "c")
	s.Steps = nil
	for range adventure.MaxSteps {
		s.Steps = append(s.Steps, adventure.Step{Title: "x", Goal: adventure.GoalChoose, Options: []adventure.Option{{Text: "ja"}, {Text: "nein"}}})
	}
	g := ownGame(t, w, s)
	for range adventure.MaxSteps {
		g.S.UI.Sel = 0
		g.ownKey("enter", "own0")
	}
	if !g.OwnFinal() {
		t.Fatal("nicht am Finale")
	}
	t.Logf("Stufe %d", g.S.Hero.Level)
	if g.S.Hero.Level > 6 {
		t.Errorf("20 Klicks heben auf Stufe %d", g.S.Hero.Level)
	}
}
