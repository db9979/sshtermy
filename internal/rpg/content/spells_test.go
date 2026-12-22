package content

import (
	"math"
	"testing"
)

func TestSpells(t *testing.T) {
	c := Get()
	if n := len(c.Spells.List); n < 80 {
		t.Errorf("nur %d Zauber", n)
	}
	kinds := map[string]bool{"bolt": true, "area": true, "chain": true, "drain": true, "heal": true, "shield": true,
		"hold": true, "weaken": true, "light": true, "reveal": true, "home": true, "calm": true,
		// nur aus Talenten und Volk
		"buff": true, "ally": true, "cleanse": true, "rain": true, "nova": true, "wall": true, "blink": true,
		"counter": true, "curse": true, "push": true, "leap": true, "flurry": true}
	seen := map[string]bool{}
	for _, sp := range c.Spells.List {
		if seen[sp.ID] {
			t.Errorf("Zauber %s doppelt", sp.ID)
		}
		seen[sp.ID] = true
		both(t, "Zauber "+sp.ID, sp.Name)
		both(t, "Zauber "+sp.ID, sp.Desc)
		if _, ok := c.School(sp.School); !ok {
			t.Errorf("%s: Schule %q fehlt", sp.ID, sp.School)
		}
		if !kinds[sp.Kind] {
			t.Errorf("%s: Art %q", sp.ID, sp.Kind)
		}
		if sp.Cost < 1 || sp.Level < 1 {
			t.Errorf("%s: Kosten %d, Stufe %d", sp.ID, sp.Cost, sp.Level)
		}
		if sp.Targeted() && sp.Range < 3 && !(sp.Granted() && sp.Range == 1) {
			t.Errorf("%s: Reichweite %d", sp.ID, sp.Range)
		}
		if _, ok := c.Sprite("z/" + sp.ID); !ok {
			t.Errorf("Zauber %s ohne Bild", sp.ID)
		}
	}
	for _, sc := range c.Spells.Schools {
		both(t, "Schule "+sc.ID, sc.Name)
	}
	for _, cl := range c.Classes {
		if len(c.ClassSpells(cl.ID)) < 8 {
			t.Errorf("Klasse %s: nur %d Zauber", cl.ID, len(c.ClassSpells(cl.ID)))
		}
		start := c.Spells.Start[cl.ID]
		if len(start) == 0 {
			t.Errorf("Klasse %s ohne Startzauber", cl.ID)
		}
		for _, id := range start {
			if !c.CanLearn(cl.ID, id) {
				t.Errorf("Klasse %s: Startzauber %s nicht lernbar", cl.ID, id)
			}
		}
		// Der Grundzauber einer Zauberklasse ist ihr bisheriger Fernangriff
		if r := cl.Attack.Ranged; r.Kind == "spell" {
			sp, _ := c.Spell(start[0])
			el := sp.Element
			if sp.Kind != "bolt" || sp.Die != r.Die || sp.Cost != r.Cost || sp.Range != r.Range || el != r.Element {
				t.Errorf("Klasse %s: Grundzauber %+v passt nicht zu %+v", cl.ID, sp, r)
			}
		}
	}
}

// TestSpellBalance: Schaden, Heilung und Kosten folgen dem Budget je Stufe,
// damit kein Zauber alle anderen überflüssig macht (Dominik: „immer auf
// Balancing achten“).
func TestSpellBalance(t *testing.T) {
	budget := func(l int) float64 { return 5.5 + 1.4*float64(l-1) }
	cost := func(l int) float64 { return float64(2 + (l-1)/5) }
	for _, sp := range Get().Spells.List {
		avg := float64(sp.N*(sp.Die+1)) / 2
		var f, targets float64
		switch sp.Kind {
		case "bolt":
			f, targets = 1, 1
		case "area":
			f, targets = 0.55, float64(1+sp.Radius)
		case "chain":
			f, targets = 0.6, 1+0.5*float64(sp.Jumps)
		case "drain":
			f, targets = 0.8, 1.5
		case "heal":
			if sp.Pct > 0 {
				if !sp.Rest || sp.Pct > 30 {
					t.Errorf("%s: heilt %d %% ohne lange Pause", sp.ID, sp.Pct)
				}
				continue
			}
			if r := avg / (6 + 2*float64(sp.Level-1)); r < 0.6 || r > 1.3 {
				t.Errorf("%s: Heilung %.1f bei Stufe %d (%.2f)", sp.ID, avg, sp.Level, r)
			}
			continue
		case "shield":
			if sp.Amount > 3+sp.Level/8 || sp.Turns > 4+sp.Level/10 {
				t.Errorf("%s: Schild %d für %d Runden zu stark", sp.ID, sp.Amount, sp.Turns)
			}
			continue
		case "hold":
			long := sp.Granted() && sp.Turns == 2 && sp.Cool >= 5 // Talent: länger, dafür selten
			if !long && (sp.Turns > 1+sp.Level/8 || sp.Cool < 2) {
				t.Errorf("%s: hält %d Runden, Abklingzeit %d", sp.ID, sp.Turns, sp.Cool)
			}
			continue
		default:
			continue
		}
		lo, hi, effHi := 0.6, 1.3, 1.7
		if sp.Rest { // einmal in acht Stunden: der große Auftritt
			hi, effHi = 3.2, 2.5
		}
		if sp.Level == 1 {
			lo = 0.5 // Grundzauber halber Kämpfer (Eidritter, Runenschmied, Barde)
		}
		if r := avg / (budget(sp.Level) * f); r < lo || r > hi {
			t.Errorf("%s: Ø %.1f bei Stufe %d, Budget %.1f (%.2f)", sp.ID, avg, sp.Level, budget(sp.Level)*f, r)
		}
		eff := avg * targets / float64(sp.Cost)
		ref := budget(sp.Level) / cost(sp.Level)
		if r := eff / ref; r < 0.5 || r > effHi || math.IsNaN(r) {
			t.Errorf("%s: %.2f Schaden je Punkt, Bezug %.2f (%.2f)", sp.ID, eff, ref, r)
		}
	}
}

func TestStoryContent(t *testing.T) {
	c := Get()
	want := []string{"auftakt", "spur", "siegel", "wahl", "finale", "ende"}
	if len(c.Saga.Acts) != len(want) {
		t.Fatalf("%d Akte", len(c.Saga.Acts))
	}
	for i, a := range c.Saga.Acts {
		if a.ID != want[i] {
			t.Errorf("Akt %d: %s, erwartet %s", i, a.ID, want[i])
		}
		both(t, "Akt "+a.ID, a.Title)
		both(t, "Akt "+a.ID, a.Text)
		both(t, "Akt "+a.ID, a.Goal)
		if _, ok := c.Sprite("g/" + a.ID); !ok {
			t.Errorf("Akt %s ohne Bild", a.ID)
		}
	}
	if len(c.Saga.Sides) != 3 {
		t.Errorf("%d Seiten", len(c.Saga.Sides))
	}
	for _, sd := range c.Saga.Sides {
		if _, ok := c.Faction(sd.Faction); !ok {
			t.Errorf("Seite %s ist keine Fraktion", sd.Faction)
		}
		both(t, "Seite "+sd.Faction, sd.Pitch)
		both(t, "Seite "+sd.Faction, sd.Ending)
		both(t, "Seite "+sd.Faction, sd.EndText)
	}
	for _, f := range c.Saga.Figures {
		both(t, "Gestalt "+f.ID, f.Title)
		if len(f.Pages) != StoryPages {
			t.Errorf("Gestalt %s: %d Seiten", f.ID, len(f.Pages))
		}
		for _, p := range f.Pages {
			both(t, "Gestalt "+f.ID, p)
		}
	}
	if len(c.Saga.Figures) < 5 {
		t.Errorf("nur %d Gestalten", len(c.Saga.Figures))
	}
}
