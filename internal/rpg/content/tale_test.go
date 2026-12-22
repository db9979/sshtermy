package content

import "testing"

// Jede Geschichte ist vollständig: Texte in beiden Sprachen, Tafel je Akt,
// drei Enden, eigener Endgegner.
func TestTales(t *testing.T) {
	c := Get()
	for _, x := range c.Tales.List {
		for _, s := range []Text{x.Title, x.Lead, x.Feel, x.Length, x.Ask} {
			both(t, x.ID, s)
		}
		if x.Hard < 1 || x.Hard > 3 {
			t.Errorf("%s: Schwierigkeit %d", x.ID, x.Hard)
		}
		if c.Panel(x.ID) == nil {
			t.Errorf("%s ohne Tafel", x.ID)
		}
		if n := len(c.TaleEnds(x.ID)); n != 3 {
			t.Errorf("%s: %d Enden", x.ID, n)
		}
		for _, e := range c.TaleEnds(x.ID) {
			both(t, e.ID, e.Title)
			both(t, e.ID, e.Text)
		}
		if x.Pages != nil && len(x.Pages) != StoryPages {
			t.Errorf("%s: %d Seiten", x.ID, len(x.Pages))
		}
		for _, p := range x.Pages {
			both(t, x.ID, p)
		}
		for _, a := range x.Acts {
			for _, s := range []Text{a.Title, a.Text, a.Goal, a.Talk} {
				both(t, a.ID, s)
			}
			if c.Panel(a.ID) == nil {
				t.Errorf("Akt %s ohne Tafel", a.ID)
			}
		}
		finals := 0
		for _, e := range c.Enemies {
			if e.Final && (e.Tale == x.ID || e.Tale == "" && x.ID == TaleSalt) {
				finals++
			}
		}
		if want := map[string]int{"blut": 3}[x.ID]; finals != max(1, want) { // Klinge, Bogen, Zauber
			t.Errorf("%s: %d Endgegner", x.ID, finals)
		}
	}
	for id, p := range c.Panels {
		if len(p.Px) != PanelH {
			t.Errorf("%s: %d Zeilen", id, len(p.Px))
		}
		for _, row := range c.Panel(id) {
			if len(row) != PanelW {
				t.Errorf("%s: %d Spalten", id, len(row))
			}
			for _, col := range row {
				if len(col) != 7 {
					t.Errorf("%s: Farbe %q", id, col)
				}
			}
		}
	}
	if len(c.Tales.Crime.Traits) != StoryPages {
		t.Errorf("%d Merkmale, erwartet so viele wie Fundstücke (%d)", len(c.Tales.Crime.Traits), StoryPages)
	}
	for _, tr := range c.Tales.Crime.Traits {
		if len(tr.Values) != len(tr.Clues) || len(tr.Values) < 2 {
			t.Errorf("%s: %d Werte, %d Spuren", tr.ID, len(tr.Values), len(tr.Clues))
		}
	}
}
