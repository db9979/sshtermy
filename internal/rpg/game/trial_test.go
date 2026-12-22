package game

import (
	"context"
	"strings"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// TestTrial: der Testspieler bringt eine eigene Geschichte mit jeder Art Ziel
// zu Ende, zweimal gleich, und nennt eine Welt, in der es nicht weitergeht.
func TestTrial(t *testing.T) {
	w := ownWorld(t)
	s := adventure.NewStory(w, "Anfang", "Finale", "Ein Ende")
	lair := pointOf(w, s.Final.At, world.Ruin)
	town := pointOf(w, s.Final.At, world.Town, world.Village)
	s.Steps = []adventure.Step{
		{Title: "Hin", Goal: adventure.GoalVisit, At: town},
		{Title: "Jagd", Goal: adventure.GoalHunt, Enemy: "w1", N: 2},
		{Title: "Wahl", Goal: adventure.GoalChoose, Options: []adventure.Option{{Text: "ja"}, {Text: "nein"}}},
		{Title: "Salz", Goal: adventure.GoalDeliver, At: town, N: 60},
		{Title: "Grab", Goal: adventure.GoalHunt, Enemy: "w2", N: 1},
		{Title: "Herr", Goal: adventure.GoalLord, At: lair},
	}
	a := &adventure.Adventure{ID: "probe", Title: "Probe", Land: adventure.FromWorld(s1, w), Story: s, Cast: adventure.Cast{Beasts: []adventure.Beast{
		{Ref: "w1", Design: design("Blutwolf", "wolf", "rudel", 2, "wiese")},
		{Ref: "w2", Design: design("Aschenmönch", "kultist", "heiler", 3, "gruft")}}}}
	run := func(class string) Trial {
		r, err := Try(context.Background(), a, class)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	classes := TrialClasses
	if testing.Short() || raceBuild {
		classes = classes[:1]
	}
	for _, cl := range classes {
		t.Run(cl, func(t *testing.T) {
			t.Parallel()
			r := run(cl)
			keys, dead := 0, 0
			for _, p := range r.Parts {
				keys, dead = keys+p.Keys, dead+p.Deaths
				t.Logf("%-10s Stufe %2d, Herr %2d: %d Tode, %d Tasten %s", p.Act, p.Level, p.Need, p.Deaths, p.Keys, p.Killer)
			}
			if !r.Won || r.Stuck != "" || len(r.Parts) < len(s.Steps)+1 || dead != r.Deaths || keys == 0 {
				t.Errorf("%+v", r)
			}
			if q := run(cl); q.Deaths != r.Deaths || q.Fights != r.Fights || q.Days != r.Days {
				t.Error("zweimal gespielt, zweimal verschieden")
			}
		})
	}
	ctx, stop := context.WithCancel(context.Background())
	stop()
	if _, err := Try(ctx, a, "krieger"); err == nil {
		t.Error("Abbruch ohne Wirkung")
	}
	// Ohne eigene Geschichte wird „Das verlorene Salz“ gespielt.
	if b := *a; true {
		b.Story, b.Cast = nil, adventure.Cast{}
		r, err := Try(context.Background(), &b, "krieger")
		if err != nil || len(r.Parts) == 0 || strings.HasPrefix(r.Parts[0].Act, "eigen") {
			t.Errorf("%v %+v", err, r)
		}
	}
	for _, id := range TrialClasses {
		if _, ok := content.Get().Class(id); !ok {
			t.Errorf("Klasse %s fehlt", id)
		}
	}
}

// TestTrialNotes: Zusammenfassung und Hinweise aus festen Läufen.
func TestTrialNotes(t *testing.T) {
	a := Trial{Class: "krieger", Won: true, Deaths: 4, Parts: []TrialPart{{Act: "a", Level: 1}, {Act: "b", Level: 3, Need: 9, Deaths: 4, Killer: "wolf"}, {Act: "d", Level: 9, Need: 9}}}
	b := Trial{Class: "magier", Stuck: "Turm", Parts: []TrialPart{{Act: "a", Level: 1}, {Act: "c", Level: 3}, {Act: "d", Level: 7, Need: 9}}}
	s := TrialSums([]Trial{a, b})
	order := ""
	for _, x := range s {
		order += x.Act
	}
	if order != "acbd" && order != "abcd" || s[0].Runs != 2 {
		t.Errorf("%+v", s)
	}
	kinds := ""
	for _, n := range TrialNotes([]Trial{a, b}) {
		kinds += n.Kind + " "
	}
	if kinds != "stuck deadly gap " {
		t.Error(kinds)
	}
	if n := TrialNotes([]Trial{{Won: true}}); len(n) != 1 || n[0].Kind != TrialEasy || TrialHard([]Trial{{Won: true}}) != 1 || TrialHard([]Trial{{Deaths: 9}}) != 3 {
		t.Error("leicht und schwer")
	}
}
