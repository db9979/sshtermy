package content

import (
	"maps"
	"testing"
)

// TestForm: Kennungen nennen Vorlage und Farbe, Bekanntes bleibt.
func TestForm(t *testing.T) {
	for id, want := range map[string][2]string{
		"wolf": {"wolf", ""}, "wolf~rot": {"wolf", "rot"}, "eigen~wolf~rot~1a": {"wolf", "rot"}, "eigen~wolf~-~1a": {"wolf", ""},
		"i/ring~blau": {"i/ring", "blau"}, "frei/gegner/wolf~rot": {"frei/gegner/wolf", "rot"}, "p/wirt": {"p/wirt", ""},
	} {
		if k, c := Form(id); k != want[0] || c != want[1] {
			t.Errorf("Form(%q) = %q, %q", id, k, c)
		}
	}
	if r, g, b := Dye("", 10, 20, 30, 1); r != 10 || g != 20 || b != 30 {
		t.Error("ohne Farbe muss alles bleiben")
	}
	for _, c := range Tints[1:] {
		if _, ok := dyes[c]; !ok {
			t.Errorf("Farbe %s fehlt", c)
		}
		if sp, ok := Get().Sprite("wolf~" + c); !ok || len(sp.Pal) == 0 || maps.Equal(sp.Pal, Get().Sprites["wolf"].Pal) {
			t.Errorf("Pixelbild in %s nicht umgefärbt", c)
		}
	}
}

// TestDesign: jede Gestalt in jeder Rolle ergibt eine brauchbare Figur, die
// mit der Stufe stärker wird; Unfug wird zurechtgerückt.
func TestDesign(t *testing.T) {
	for _, like := range Get().Enemies {
		for _, role := range OwnRoles {
			last := 0
			for lvl := 1; lvl <= OwnTop; lvl++ {
				d := Design{Name: "X", Like: like.ID, Tint: "rot", Level: lvl, Role: role, Homes: []string{"wald"}}
				if !d.Tidy() {
					if like.Tale == "blut" {
						continue
					}
					t.Fatalf("%s abgelehnt", like.ID)
				}
				e := d.Enemy()
				if e.HP < last*8/10 || e.HP < 3 || e.AC < 10 || e.Level != lvl || e.Glyph == "" || !IsOwn(e.ID) || Kind(e.ID) != like.ID {
					t.Fatalf("%s/%s Stufe %d: %+v", like.ID, role, lvl, e)
				}
				last = e.HP
			}
		}
	}
	d := Design{Name: "X", Like: "wolf", Tint: "pink", Final: true, Level: 99, Role: "rudel", Homes: []string{"wald", "mond"}}
	if !d.Tidy() || d.Tint != "" || d.Level != OwnBossHigh || d.Role != "" || d.Homes != nil {
		t.Errorf("nicht zurechtgerückt: %+v", d)
	}
	if e := d.Enemy(); !e.Boss || !e.Final || e.Telegraph == nil || e.Tale != TaleOwn {
		t.Errorf("Endgegner: %+v", e)
	}
	a, b := d, d
	b.Name = "Y"
	if a.Enemy().ID == b.Enemy().ID || a.Enemy().ID != d.Enemy().ID {
		t.Error("Kennung hängt nicht am Inhalt")
	}
}

// TestRelic: auf jedem Stück und jeder Stufe gibt es genug zu wählen, und
// keine Wirkung ist besser als der beste Wurf im Spiel.
func TestRelic(t *testing.T) {
	for _, b := range RelicBases() {
		for lvl := 1; lvl <= OwnTop; lvl++ {
			r := Relic{Name: "X", Base: b.ID, Level: lvl}
			r.Tidy()
			keys, worth := RelicChoice(b.ID, r.Level)
			if len(keys) < RelicEffects {
				t.Fatalf("%s Stufe %d: nur %d Wirkungen", b.ID, lvl, len(keys))
			}
			r.Effects = append([]string{"unsterblich", keys[0], keys[0]}, keys...)
			if r.Tidy(); len(r.Effects) != RelicEffects {
				t.Fatalf("%s: %v", b.ID, r.Effects)
			}
			for k, v := range r.Unique().Effects {
				if v < 1 || v != worth[k] {
					t.Errorf("%s: %s = %d", b.ID, k, v)
				}
			}
		}
	}
	if r := (Relic{Base: "heiltrank"}); r.Tidy() {
		t.Error("Trank darf kein eigener Gegenstand sein")
	}
}
