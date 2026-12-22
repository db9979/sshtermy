package content

import (
	"strings"
	"testing"
)

// TestCraftContent: alle Kennungen im Handwerk passen zusammen, und alles
// hat ein Pixelbild (Dominik: Bilder bei allen Dingen).
func TestCraftContent(t *testing.T) {
	s := Get()
	c := s.Craft
	if len(c.Mats) < 10 || len(c.Gems) < 6 || len(c.Recipes) < 25 {
		t.Fatalf("zu wenig: %d Werkstoffe, %d Steine, %d Rezepte", len(c.Mats), len(c.Gems), len(c.Recipes))
	}
	for _, b := range s.Items.Bases {
		if _, ok := s.Sprite("i/" + b.ID); !ok {
			t.Errorf("Gegenstand %s ohne Bild", b.ID)
		}
		if b.ID == "zauberrolle" || b.ID == "zauberfibel" {
			continue
		}
		if len(c.Salvage[b.ID]) == 0 {
			t.Errorf("Gegenstand %s lässt sich nicht zerlegen", b.ID)
		}
	}
	for _, m := range c.Mats {
		if _, ok := s.Sprite("m/" + m.ID); !ok || m.Name.De == "" || m.Name.En == "" || m.Desc.En == "" || m.Tier < 1 || m.Tier > 5 {
			t.Errorf("Werkstoff %s unvollständig", m.ID)
		}
	}
	for _, g := range c.Gems {
		if len(g.Names) != GemGrades {
			t.Errorf("Stein %s: %d Namen", g.ID, len(g.Names))
		}
		for grade := 1; grade <= GemGrades; grade++ {
			id := g.ID + "_" + string(rune('0'+grade))
			if _, ok := s.Sprite("m/" + id); !ok || !s.Pouch(id) {
				t.Errorf("Stein %s ohne Bild", id)
			}
		}
		for _, grp := range []string{"w", "a", "j"} {
			e, ok := g.Effects[grp]
			if !ok || e.Key == "" || e.V[0] <= 0 || e.V[0] > e.V[1] || e.V[1] > e.V[2] {
				t.Errorf("Stein %s: Wirkung %s %+v", g.ID, grp, e)
			}
		}
	}
	pouch := func(where string, m map[string]int) {
		for id, n := range m {
			if !s.Pouch(id) || n <= 0 {
				t.Errorf("%s: %s × %d", where, id, n)
			}
		}
	}
	for id, m := range c.Salvage {
		if _, ok := s.Base(id); !ok {
			t.Errorf("Zerlegen: unbekannt %s", id)
		}
		pouch("Zerlegen "+id, m)
	}
	for id, m := range c.Drops {
		if _, ok := s.Enemy(id); !ok {
			t.Errorf("Beute: unbekannter Gegner %s", id)
		}
		pouch("Beute "+id, m)
	}
	seen := map[string]bool{}
	for _, r := range c.Recipes {
		if seen[r.ID] {
			t.Errorf("Rezept %s doppelt", r.ID)
		}
		seen[r.ID] = true
		pouch("Rezept "+r.ID, r.In)
		switch r.Kind {
		case "make":
			b, ok := s.Base(r.Out)
			if (r.Station == "kessel") != (b.Kind == "potion") {
				t.Errorf("Rezept %s: Tränke und nur sie am Kessel", r.ID)
			}
			if !ok || !b.IsUse() || r.N < 1 {
				t.Errorf("Rezept %s: Ausgabe %s", r.ID, r.Out)
			}
		case "gear":
			if r.Station != "amboss" || r.Name.En == "" {
				t.Errorf("Rezept %s: nur am Amboss, mit Namen", r.ID)
			}
			if _, ok := s.Sprite("i/" + r.Pic); !ok {
				t.Errorf("Rezept %s ohne Bild", r.ID)
			}
			for _, k := range strings.Split(r.Out, ",") {
				kind, slot, _ := strings.Cut(k, ":")
				n := 0
				for _, b := range s.Items.Bases {
					if b.Kind == kind && (slot == "" || b.Slot == slot) {
						n++
					}
				}
				if n == 0 {
					t.Errorf("Rezept %s: keine Gegenstände der Art %s", r.ID, k)
				}
			}
		case "gem":
			if _, g, ok := s.GemOf(r.Out); !ok || g < 2 {
				t.Errorf("Rezept %s: Stein %s", r.ID, r.Out)
			}
		default:
			t.Errorf("Rezept %s: Art %s", r.ID, r.Kind)
		}
	}
	for _, id := range []string{"bohren", "loesen", "umschmieden", "aufwerten"} {
		sv, ok := c.Services[id]
		if _, pic := s.Sprite("w/" + id); !ok || !pic || sv.Name.En == "" {
			t.Errorf("Dienst %s fehlt", id)
		}
		pouch("Dienst "+id, sv.In)
	}
}
