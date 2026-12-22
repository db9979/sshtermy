package content

import (
	"strings"
	"testing"
)

func TestWords(t *testing.T) {
	c := Get()
	seen := map[string]bool{}
	for _, w := range c.Craft.Words {
		key := w.Group + strings.Join(w.Gems, ",")
		if seen[key] {
			t.Errorf("%s: Steine doppelt vergeben", w.ID)
		}
		seen[key] = true
		if len(w.Gems) < 2 || len(w.Gems) > 3 || w.Name.En == "" || w.Lore.En == "" || w.Group != "w" && w.Group != "a" {
			t.Errorf("%s unvollständig", w.ID)
		}
		for _, id := range w.Gems {
			if _, _, ok := c.GemOf(id + "_1"); !ok {
				t.Errorf("%s: Stein %s", w.ID, id)
			}
		}
		for k, v := range w.Effects {
			if len(v) != GemGrades || v[0] < 1 || v[2] < v[0] {
				t.Errorf("%s: %s %v", w.ID, k, v)
			}
		}
		if _, ok := c.Sprite("rw/" + w.ID); !ok {
			t.Errorf("%s hat kein Bild", w.ID)
		}
	}
	for _, s := range c.Marvels.Shrines {
		if s.Name.En == "" || s.Lore.En == "" || s.Gain.En == "" || s.Price.En == "" {
			t.Errorf("Schrein %s unvollständig", s.ID)
		}
	}
	for _, x := range c.Marvels.Traits {
		if x.Name.En == "" || x.Desc.En == "" {
			t.Errorf("Eigenschaft %s unvollständig", x.ID)
		}
	}
}
