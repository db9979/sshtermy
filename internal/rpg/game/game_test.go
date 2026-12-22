package game

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

var t0 = time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)

var s1 = seed.Seed{Nature: 3, Figure: 7, Number: 137, Sky: 11}

func newGame(t *testing.T, s seed.Seed, size world.Size) *Game {
	t.Helper()
	g, err := New(context.Background(), s, Normal, size, t0)
	if err != nil {
		t.Fatal(err)
	}
	h, err := NewHero("Ilsa Sturmfels", "zwerg", "krieger", "koehlerkind", [6]int{15, 13, 14, 8, 12, 10}, false)
	if err != nil {
		t.Fatal(err)
	}
	if !g.SetHero(h, Normal) {
		t.Fatal("SetHero")
	}
	g.S.Calm = 1 << 30 // Begegnungen nur in den Kampftests
	return g
}

func worldHash(g *Game) string {
	h := sha256.New()
	for y := 0; y < g.W.H; y++ {
		for x := 0; x < g.W.W; x++ {
			c := g.W.At(x, y)
			h.Write([]byte{byte(c.Biome), c.Elev, c.Shade, c.Var})
		}
	}
	for _, p := range g.W.Places {
		fmt.Fprintf(h, "%s|%s|%d|%d;", p.Name, p.Kind, p.X, p.Y)
	}
	fmt.Fprintf(h, "%d,%d", g.W.Start.X, g.W.Start.Y)
	return hex.EncodeToString(h.Sum(nil))
}

// TestDeterministic: Gleicher Seed + gleiche Fassung ⇒ bitgenau gleiche
// Welt, auf jedem Rechner (Festkomma). Der Wert ist festgeschrieben: ändert
// er sich, braucht der Generator eine neue Fassung statt einer Änderung.
func TestDeterministic(t *testing.T) {
	a, b := newGame(t, s1, world.Small), newGame(t, s1, world.Small)
	if worldHash(a) != worldHash(b) {
		t.Fatal("gleicher Seed, andere Welt")
	}
	if got := worldHash(a)[:16]; got != "06a0f9a4c855ba09" {
		t.Fatalf("Welt der Fassung 1 hat sich geändert: %s", got)
	}
	c := newGame(t, seed.Seed{Nature: 4, Figure: 7, Number: 137, Sky: 11}, world.Small)
	if worldHash(a) == worldHash(c) {
		t.Fatal("anderer Seed, gleiche Welt")
	}
}

// TestWorldSanity: Start auf begehbarem Land in einem Dorf, Orte auf Land,
// genug Orte für jede Größe, Ränder sind Meer.
func TestWorldSanity(t *testing.T) {
	for i, size := range world.Sizes {
		g := newGame(t, seed.Seed{Nature: i, Figure: i * 3, Number: i * 41, Sky: i + 5}, size)
		w := g.W
		if !world.Passable(w.At(g.S.Pos.X, g.S.Pos.Y).Biome) {
			t.Fatalf("%s: Start im Wasser", size)
		}
		if p := w.PlaceAt(g.S.Pos.X, g.S.Pos.Y); p < 0 || w.Places[p].Kind != world.Village {
			t.Fatalf("%s: Start nicht in einem Dorf", size)
		}
		if len(w.Places) < 15 {
			t.Fatalf("%s: nur %d Orte", size, len(w.Places))
		}
		for _, p := range w.Places {
			if !world.Passable(w.At(p.X, p.Y).Biome) || p.Name == "" {
				t.Fatalf("%s: Ort %+v unbrauchbar", size, p)
			}
		}
		for x := 0; x < w.W; x += 7 {
			if b := w.At(x, 0).Biome; b != world.Deep && b != world.Water {
				t.Fatalf("%s: Land am Rand (%d,0)", size, x)
			}
		}
		if len(g.S.World.Found) == 0 {
			t.Fatalf("%s: Startort nicht entdeckt", size)
		}
	}
}

func TestSizesGrow(t *testing.T) {
	prev := 0
	for _, s := range world.Sizes {
		w, h := world.Dims(s)
		if w*h <= prev {
			t.Fatalf("%s nicht größer", s)
		}
		prev = w * h
	}
	lw, lh := world.Dims(world.Large)
	hw, hh := world.Dims(world.Huge)
	if r := float64(hw*hh) / float64(lw*lh); r < 1.95 || r > 2.05 {
		t.Fatalf("Riesig = %.2f × Groß, soll doppelt sein", r)
	}
}

// walk: geht ein paar hundert Schritte kreuz und quer.
func walk(g *Game, n int) {
	keys := []string{"l", "l", "j", "n", "l", "u", "k", "h", "y", "b", "j", "j", "l"}
	for i := range n {
		g.Key(keys[i%len(keys)])
	}
}

func TestMoveSaveLoadExact(t *testing.T) {
	g := newGame(t, s1, world.Small)
	walk(g, 300)
	g.Key("m")
	g.AddPlay(90 * time.Second)
	g.Key("x") // keine Wirkung
	g.Key(".") // Würfel weiter, Zustand des Würfels muss mit
	data, err := g.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	h, err := Load(data, false)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g.S, h.S) {
		t.Fatalf("Rundlauf verändert den Zustand")
	}
	if worldHash(g) != worldHash(h) {
		t.Fatal("Welt nach dem Laden anders")
	}
}

func TestTamperedStaysDesecrated(t *testing.T) {
	g := newGame(t, s1, world.Small)
	data, _ := g.Marshal()
	h, err := Load(data, true)
	if err != nil || !h.S.Desecrated {
		t.Fatal("Marke fehlt")
	}
	data, _ = h.Marshal()
	k, _ := Load(data, false)
	if !k.S.Desecrated {
		t.Fatal("Marke verschwand")
	}
}

func TestLoadRejectsGarbage(t *testing.T) {
	for _, s := range []string{`{`, `{"seed":{"nature":99},"generator_version":1,"mode":"normal"}`,
		`{"seed":{},"generator_version":2,"mode":"normal"}`, `{"seed":{},"generator_version":1,"mode":"gott"}`} {
		if _, err := Load([]byte(s), false); err == nil {
			t.Errorf("angenommen: %s", s)
		}
	}
	// Position im Meer, kaputtes Bitfeld, Orte außerhalb: wird repariert
	g := newGame(t, s1, world.Small)
	g.S.Pos = world.Point{X: 0, Y: 0}
	g.S.World.Seen = []byte{1, 2}
	g.S.World.Found = []int{-1, 999, 0, 0}
	data, _ := json.Marshal(g.S)
	h, err := Load(data, false)
	if err != nil {
		t.Fatal(err)
	}
	if h.S.Pos != h.W.Start || len(h.S.World.Seen) != (h.W.W*h.W.H+7)/8 || len(h.S.World.Found) < 1 {
		t.Fatalf("nicht repariert: %+v found=%v", h.S.Pos, h.S.World.Found)
	}
}

// TestScaffoldSaveMigrates: Spielstand aus Meilenstein 1 (Feld ohne Welt)
// lädt als Welt aus demselben Seed.
func TestScaffoldSaveMigrates(t *testing.T) {
	old := `{"generator_version":1,"seed":{"nature":3,"figure":7,"number":137,"sky":11},"mode":"normal","turn":42,"play_seconds":600,"pos":{"x":3,"y":3},"ui":{}}`
	g, err := Load([]byte(old), false)
	if err != nil {
		t.Fatal(err)
	}
	if g.S.Turn != 42 || g.S.PlaySeconds != 600 || g.W.Size != world.Medium || g.S.Pos != g.W.Start {
		t.Fatalf("Umzug: %+v", g.S)
	}
}

// TestSingleHeroModel: Weder Zustand noch Welt kennen eine Gruppe.
func TestSingleHeroModel(t *testing.T) {
	allowed := map[string]bool{"Log": true, "Places": true, "Patch": true, "Seen": true, "Found": true, "Visited": true, "RNG": true, "Talents": true, "Chronicle": true, "HallPending": true, "Graves": true, "Inv": true, "Quests": true, "QuestsDone": true, "StoryDone": true, "Bosses": true, "BossSeen": true, "Guards": true, "Chests": true, "Spells": true, "Pages": true, "Pins": true, "Heirs": true, "Gifts": true, "Recipes": true, "Saved": true, "Asked": true, "Dead": true, "Wrong": true, "Shrines": true, "Life": true, "Muts": true, "MutOffer": true, "Secrets": true, "Roam": true, "Riddles": true, "Picks": true, "Fates": true, "Stashed": true, "Met": true, "Given": true}
	if reflect.TypeOf(State{}.Hero).Kind() != reflect.Struct {
		t.Fatal("State.Hero ist kein einzelner Held")
	}
	for _, typ := range []reflect.Type{reflect.TypeOf(State{}), reflect.TypeOf(WorldState{}), reflect.TypeOf(Hero{})} {
		for i := range typ.NumField() {
			f := typ.Field(i)
			if f.Type.Kind() == reflect.Slice && !allowed[f.Name] {
				t.Errorf("%s.%s ist eine Liste: Gruppen sind nicht vorgesehen", typ.Name(), f.Name)
			}
			if n := strings.ToLower(f.Name); strings.Contains(n, "hero") && strings.Contains(n, "s") && f.Type.Kind() == reflect.Slice {
				t.Errorf("%s.%s: mehrere Helden", typ.Name(), f.Name)
			}
		}
	}
}

func TestWalkingTimeAndDiscovery(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	turn, minute, found := g.S.Turn, g.S.Minute, len(g.S.World.Found)
	walk(g, 3000)
	if g.S.Turn <= turn || g.S.Minute <= minute || len(g.S.Log) > maxLog {
		t.Fatalf("Turn=%d Minute=%d Log=%d", g.S.Turn, g.S.Minute, len(g.S.Log))
	}
	if !world.Passable(g.W.At(g.S.Pos.X, g.S.Pos.Y).Biome) {
		t.Fatal("steht im Wasser")
	}
	if !g.Seen(g.S.Pos.X, g.S.Pos.Y) {
		t.Fatal("eigenes Feld nicht erkundet")
	}
	_ = found
	// Warten bis in die Nacht: Sicht wird kleiner, Dämmerung im Protokoll
	g.S.Battle, g.S.After, g.S.Roam = nil, nil, nil // ein Kampf unterwegs hält die Uhr an
	day := g.SightRange()
	for !g.Night() {
		g.Key(".")
	}
	if g.SightRange() >= day && day > 2 {
		t.Fatal("Nacht ändert die Sicht nicht")
	}
	dusk := false
	for _, e := range g.S.Log {
		dusk = dusk || e.Kind == EvDusk
	}
	if !dusk {
		t.Fatal("Dämmerung fehlt im Protokoll")
	}
}

func TestMapAndHelpKeys(t *testing.T) {
	g := newGame(t, s1, world.Small)
	pos := g.S.Pos
	g.Key("m")
	if g.S.UI.Screen != ScrMap {
		t.Fatal("m öffnet die Übersicht nicht")
	}
	g.Key("l") // in der Übersicht kein Schritt
	if g.S.Pos != pos {
		t.Fatal("Schritt in der Übersicht")
	}
	g.Key("esc")
	if g.S.UI.Screen != "" {
		t.Fatal("Esc schließt die Übersicht nicht")
	}
}

func BenchmarkNewMedium(b *testing.B) {
	for b.Loop() {
		_, _ = New(context.Background(), s1, Normal, world.Medium, t0)
	}
}

func TestLegendFolds(t *testing.T) {
	g := newGame(t, s1, world.Small)
	if !g.LegendShown() {
		t.Fatal("neues Spiel: Zeichenerklärung soll offen sein")
	}
	g.S.PlaySeconds = LegendAuto
	if g.LegendShown() {
		t.Fatal("nach der ersten Stunde: eingeklappt")
	}
	g.Key("o")
	if !g.LegendShown() {
		t.Fatal("o klappt wieder auf")
	}
	g.Key("o")
	if g.LegendShown() || g.S.UI.Legend != 2 {
		t.Fatal("o klappt zu")
	}
}

// TestTour: der erste Held einer Welt bekommt den Rundgang; die Karten
// gehen weiter, sobald man tut, was sie zeigen, Esc beendet ihn.
func TestTour(t *testing.T) {
	g := newGame(t, s1, world.Small)
	if g.S.UI.Tour != 1 {
		t.Fatalf("Rundgang startet nicht: %d", g.S.UI.Tour)
	}
	for _, k := range []string{"l", "h", "l", "h"} {
		g.Key(k)
	}
	if g.S.UI.Tour != 2 {
		t.Fatalf("nach drei Schritten Karte %d", g.S.UI.Tour)
	}
	g.Key("g")
	if g.S.UI.Tour != 3 {
		t.Fatalf("nach der Geschichte Karte %d", g.S.UI.Tour)
	}
	g.Key("esc")
	g.Key("esc")
	if g.S.UI.Tour != 0 {
		t.Fatal("Esc beendet den Rundgang nicht")
	}
}
