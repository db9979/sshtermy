package seed

import (
	"math/rand/v2"
	"testing"
)

// Jede Liste: keine Doppel innerhalb einer Sprache, ein Wort meint nie zwei
// Stellen (auch nicht über die Sprachen hinweg), nur a–z.
func TestListsUnique(t *testing.T) {
	for name, list := range map[string][]word{"nature": nature, "figure": figure, "sky": sky} {
		seen := map[string]int{}
		for i, w := range list {
			for _, s := range []string{w.de, w.en} {
				for _, r := range s {
					if r < 'a' || r > 'z' {
						t.Errorf("%s: %q enthält %q", name, s, r)
					}
				}
				if j, ok := seen[s]; ok && j != i {
					t.Errorf("%s: %q steht an %d und %d", name, s, j, i)
				}
				seen[s] = i
			}
		}
	}
}

func TestRoundTripBothLanguages(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 500 {
		s := Random(r)
		for _, en := range []bool{false, true} {
			p, err := Parse(s.Text(en))
			if err != nil || p != s {
				t.Fatalf("%q → %v, %v", s.Text(en), p, err)
			}
		}
	}
}

func TestSameWorldAcrossLanguages(t *testing.T) {
	de, err := Parse("Eiche-Zwerg-137-Blitz")
	if err != nil {
		t.Fatal(err)
	}
	en, err := Parse("oak dwarf 137 lightning")
	if err != nil {
		t.Fatal(err)
	}
	if de != en || de.Value() != en.Value() {
		t.Fatalf("%v != %v", de, en)
	}
	if got := de.Text(false); got != "eiche-zwerg-137-blitz" {
		t.Fatalf("Text = %q", got)
	}
}

// Value ist fest: ändert sich der Wert, ändern sich alle bestehenden Welten.
func TestValueStable(t *testing.T) {
	s := Seed{Nature: 0, Figure: 0, Number: 137, Sky: 0}
	if got, want := s.Value(), uint64(0xb6e4fb79d9693b73); got != want {
		t.Fatalf("Value() = %#x, festgeschrieben %#x", got, want)
	}
}

func TestParseRejects(t *testing.T) {
	for _, s := range []string{"", "eiche", "eiche-zwerg-blitz", "eiche-zwerg-1000-blitz", "eiche-zwerg--1-blitz", "x-zwerg-1-blitz", "eiche-zwerg-1-blitz-noch"} {
		if _, err := Parse(s); err == nil {
			t.Errorf("Parse(%q) ohne Fehler", s)
		}
	}
}
