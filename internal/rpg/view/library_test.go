package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
)

// TestLibrarySteady: die Bibliothek behält ihre Größe in jeder Ansicht, und
// jede Taste ist ganz zu lesen.
func TestLibrarySteady(t *testing.T) {
	for _, size := range [][2]int{{190, 56}, {120, 36}, {80, 24}} {
		a := testEditor(t).Result()
		a.Note, a.Hard = strings.Repeat("Der Wind trägt Salz. ", 28), 2
		b := a.Branch("probe-2", "Mara", "Unbekannt")
		b.Title, b.Note = "Eisland", ""
		runs := []adventure.Run{{Hero: "Ilsa", Level: 9, Day: 21, Won: true}, {Hero: "Bero", Level: 5, Day: 9, Player: "Jonas"}}
		f := Forge{List: []ForgeItem{{A: a, Book: adventure.Book{ID: a.ID, Shared: true}, Stars: 9, Votes: 2}, {A: b, Table: runs, Book: adventure.Book{ID: b.ID, Got: true, Stars: 4}}}, Round: true,
			Offers: []Offer{{A: a, By: "Mara", Have: true}, {A: b, By: "Jonas"}}}
		var outs []string
		shot := func(want ...string) {
			t.Helper()
			v := RenderForge(f, func(_, iw, ih int) []string { return make([]string, ih) }, size[0], size[1], Palette{}, Options{})
			s := strings.Join(strings.Fields(ansi.Strip(v)), " ")
			for _, x := range want {
				if !strings.Contains(s, x) {
					t.Errorf("%v: %q fehlt\n%s", size, x, ansi.Strip(v))
				}
			}
			outs = append(outs, v)
		}
		shot("Titelbild", "e bearbeiten", "h holen")
		f.Sel = 1
		shot("Eisland", "●●●●○", "bewerten", "w weiterbauen", "löschen")
		if size[0] >= 120 {
			shot("Nach einer Vorlage von Unbekannt", "Ilsa", "Bero (Jonas)")
		}
		f.Sel, f.Mode = 0, ForgeShare
		for f.Row = range f.Acts() {
			shot("Als Datei speichern", "Als Code kopieren", "Aus der Runde nehmen")
		}
		f.Mode = ForgeFetch
		for f.Row = range f.Rows() {
			shot("Eisland", "✓")
		}
		f.Row, f.Input, f.Err = 0, strings.Repeat("abc", 4000), "Das ging nicht."
		shot("Das ging nicht.")
		f.Err, f.Busy = "", true
		shot("Einen Moment")
		steadyCheck(t, "Bibliothek", outs)
	}
}
