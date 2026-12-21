package content

import (
	"strings"
	"testing"
)

func both(t *testing.T, where string, x Text) {
	t.Helper()
	if strings.TrimSpace(x.De) == "" || strings.TrimSpace(x.En) == "" {
		t.Errorf("%s: Text fehlt in einer Sprache: %+v", where, x)
	}
}

// TestContentComplete: jede Kennung einmalig, jeder Text zweisprachig,
// Bezüge stimmen, Umfang wie im Konzept.
func TestContentComplete(t *testing.T) {
	s := Get()
	if len(s.Races) != 12 {
		t.Errorf("%d Völker, Konzept: 12", len(s.Races))
	}
	normal, hybrid := 0, 0
	for _, c := range s.Classes {
		if c.Hybrid {
			hybrid++
		} else {
			normal++
		}
	}
	if normal != 12 || hybrid != 2 {
		t.Errorf("Klassen %d + %d Hybride, Konzept: 12 + 2", normal, hybrid)
	}
	ids := map[string]bool{}
	uniq := func(kind, id string) {
		if id == "" || ids[kind+id] || strings.ToLower(id) != id || strings.ContainsAny(id, "äöüß ") {
			t.Errorf("%s: Kennung %q leer, doppelt oder nicht klein/ASCII", kind, id)
		}
		ids[kind+id] = true
	}
	attr := map[string]bool{}
	for _, a := range Attrs {
		attr[a] = true
	}
	for _, r := range s.Races {
		uniq("race", r.ID)
		both(t, r.ID, r.Name)
		both(t, r.ID, r.Desc)
		both(t, r.ID, r.Trait)
		for a := range r.Attrs {
			if !attr[a] {
				t.Errorf("%s: unbekanntes Attribut %s", r.ID, a)
			}
		}
	}
	for _, b := range s.Backgrounds {
		uniq("bg", b.ID)
		both(t, b.ID, b.Name)
		both(t, b.ID, b.Desc)
		both(t, b.ID, b.Consequence)
	}
	for _, c := range s.Classes {
		uniq("class", c.ID)
		both(t, c.ID, c.Name)
		both(t, c.ID, c.Desc)
		if c.HD < 6 || c.HD > 12 || (c.Res != "ma" && c.Res != "au") || len(c.Trees) != 2 || len(c.Primary) == 0 {
			t.Errorf("Klasse %s unvollständig", c.ID)
		}
		for _, tr := range c.Trees {
			if x, ok := s.Tree(tr); !ok || x.Class != c.ID {
				t.Errorf("Klasse %s: Baum %s fehlt", c.ID, tr)
			}
			tt := s.TreeTalents(tr)
			if len(tt) != 6 {
				t.Errorf("Baum %s: %d Talente", tr, len(tt))
			}
			for i, x := range tt {
				if x.Tier != i {
					t.Errorf("Baum %s: Stufe %d an Stelle %d", tr, x.Tier, i)
				}
			}
		}
	}
	for _, x := range s.Talents {
		uniq("talent", x.ID)
		both(t, x.ID, x.Name)
		both(t, x.ID, x.Desc)
		if len(x.Effects) == 0 {
			t.Errorf("Talent %s ohne Wirkung", x.ID)
		}
	}
}

// TestEnemies: Gegner vollständig, jedes begehbare Gelände hat welche.
func TestEnemies(t *testing.T) {
	c := Get()
	if len(c.Enemies) < 12 {
		t.Fatalf("%d Gegner", len(c.Enemies))
	}
	ids := map[string]bool{}
	biomes := map[string]bool{}
	for _, e := range c.Enemies {
		if ids[e.ID] || e.Name.De == "" || e.Name.En == "" || len([]rune(e.Glyph)) != 1 || e.HP <= 0 || e.Dmg.Die <= 0 || e.Dmg.N <= 0 || e.Speed <= 0 || e.Range <= 0 || e.Level <= 0 {
			t.Errorf("Gegner %q unvollständig", e.ID)
		}
		ids[e.ID] = true
		for _, b := range e.Biomes {
			biomes[b] = true
		}
		if tg := e.Telegraph; tg != nil && (tg.Name.De == "" || tg.Name.En == "" || tg.Len <= 0) {
			t.Errorf("Ansage von %q unvollständig", e.ID)
		}
	}
	for _, b := range []string{"sand", "wiese", "heide", "wald", "moor", "huegel", "fels"} {
		if !biomes[b] {
			t.Errorf("keine Gegner in %s", b)
		}
	}
	for _, cl := range c.Classes {
		a := cl.Attack
		if a.Melee.Die <= 0 || a.Ranged.Die <= 0 || a.Ranged.Range <= 0 {
			t.Errorf("Klasse %s ohne Angriff", cl.ID)
		}
	}
}
