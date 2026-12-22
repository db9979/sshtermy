package content

import (
	"slices"
	"testing"
)

// TestTownContent: jede Rolle mit Bild, Begrüßungen und Handlung, alle
// Gerüchte und Akte in beiden Sprachen.
func TestTownContent(t *testing.T) {
	s := Get()
	c := s.Towns
	if len(c.First) < 30 || len(c.Last) < 15 || len(c.Roles) < 10 {
		t.Fatal("zu wenig Namen oder Rollen")
	}
	both := func(where string, x Text) {
		if x.De == "" || x.En == "" {
			t.Errorf("%s: %+v", where, x)
		}
	}
	for _, r := range c.Roles {
		if _, ok := s.Sprite("p/" + r.ID); !ok {
			t.Errorf("Rolle %s ohne Bild", r.ID)
		}
		if len(r.Greet) != 3 || len([]rune(r.Glyph)) != 1 {
			t.Errorf("Rolle %s", r.ID)
		}
		for _, x := range append(r.Greet, r.Name, r.About) {
			both("Rolle "+r.ID, x)
		}
		if _, ok := c.Acts[r.Act]; !ok {
			t.Errorf("Rolle %s: Handlung %s", r.ID, r.Act)
		}
		if r.Building != "" {
			if _, ok := c.Buildings[r.Building]; !ok {
				t.Errorf("Rolle %s: Haus %s", r.ID, r.Building)
			}
		}
	}
	for _, k := range []string{"news", "king", "bye", "dice"} {
		both("Antwort "+k, c.Acts[k])
	}
	if len(c.Titles) != 8 {
		t.Errorf("%d Beinamen (game.NemesisTitles = 8)", len(c.Titles))
	}
	for _, x := range c.Titles {
		both("Beiname", x)
	}
	for _, k := range []string{"place", "crypt", "cleared", "grave", "none", "fail", "nemesis", "war"} {
		if len(c.Rumors[k]) < 2 {
			t.Errorf("Gerücht %s", k)
		}
		for _, x := range c.Rumors[k] {
			both("Gerücht "+k, x)
		}
	}
	for _, a := range s.Saga.Acts {
		both("König "+a.ID, c.King[a.ID])
	}
	for _, list := range [][]Text{c.Saints, c.Taboos, c.Dishes} {
		if len(list) < 10 {
			t.Error("zu wenig Eigenheiten")
		}
		for _, x := range list {
			both("Eigenheit", x)
		}
	}
	for _, k := range []string{"o/dorf", "o/stadt"} {
		if _, ok := s.Sprite(k); !ok {
			t.Errorf("%s fehlt", k)
		}
	}
}

// TestNamesFitRole: der Vorname passt zur Rolle (Priesterin, Wirt).
func TestNamesFitRole(t *testing.T) {
	c := &Get().Towns
	for _, n := range c.Women {
		if !slices.Contains(c.First, n) {
			t.Errorf("%s fehlt in den Vornamen", n)
		}
	}
	for _, r := range c.Roles {
		for i := range c.First {
			if n := c.FirstFor(i, r.Sex); r.Sex != "" && slices.Contains(c.Women, n) != (r.Sex == "f") {
				t.Errorf("%s: %s", r.ID, n)
			}
		}
	}
}
