package scene

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// TestDrills: jede Vorführung läuft durch, und jedes Talent mit Zauber hat
// eine.
func TestDrills(t *testing.T) {
	ids := []string{}
	for k := range drills {
		ids = append(ids, "probe/"+k+"/2")
	}
	for _, x := range content.Get().Talents {
		if x.Spell != "" {
			id := "probe/z/" + x.Spell
			if drillOf(id) == nil {
				t.Errorf("%s: keine Vorführung", id)
			}
			ids = append(ids, id)
		}
	}
	v := gfx.View{W: 64, H: 36, CellW: 4, CellH: 8, Motion: 2}
	t0 := time.Unix(100, 0)
	shared := newLib()
	shared.inner = true
	for _, id := range ids {
		s := NewStill(StillSpec{ID: id, Look: &content.Look{Race: "elf", Class: "krieger"}})
		s.lib = shared
		ops := 0
		for i := range 7 {
			f := s.Compose(v, t0.Add(time.Duration(i)*400*time.Millisecond))
			ops += len(f.Glow) + len(f.Texts)
		}
		if ops == 0 {
			t.Errorf("%s: es ist nichts zu sehen", id)
		}
	}
}

// TestCampGrows: jedes gebaute Stück kommt im Bild dazu, das gewählte und
// noch fehlende als Vorschau.
func TestCampGrows(t *testing.T) {
	v := gfx.View{W: 160, H: 90, CellW: 8, CellH: 16}
	n := func(have []string, pick string) int {
		s := NewStill(StillSpec{ID: fmt.Sprintf("hof/0/%s/%s", strings.Join(have, "+"), pick)})
		s.lib = newLib()
		s.lib.inner = true
		return len(s.Compose(v, time.Unix(0, 0)).Base)
	}
	have := []string{game.TrekCamp}
	last := n(have, "")
	if p := n(have, game.TrekGarden); p != last+1 {
		t.Errorf("Vorschau: %d Teile statt %d", p, last+1)
	}
	for _, id := range []string{game.TrekChest, game.TrekGarden, game.TrekHearth, game.TrekAnvil, game.TrekKettle} {
		have = append(have, id)
		now := n(have, "")
		if now <= last {
			t.Errorf("%s fehlt im Bild", id)
		}
		last = now
	}
}

// TestNoDrillNoStill: wirkt ein Talent nicht im Kampf, gibt es keine
// Vorführung und auch nicht ersatzweise den beschnittenen Helden.
func TestNoDrillNoStill(t *testing.T) {
	look := &content.Look{Race: "elf", Class: "magier"}
	if HasStill(StillSpec{ID: "probe/decipher/2", Look: look}) {
		t.Error("Vorführung ohne Ablauf")
	}
	if !HasStill(StillSpec{ID: "probe/dmg/2", Look: look}) {
		t.Error("Vorführung fehlt")
	}
}

// TestTalentPaintings: jedes Talent hat sein eigenes gemaltes Bild.
func TestTalentPaintings(t *testing.T) {
	for _, x := range content.Get().Talents {
		if !HasStill(StillSpec{ID: "ta/" + x.ID}) {
			t.Errorf("%s ohne gemaltes Bild", x.ID)
		}
	}
}
