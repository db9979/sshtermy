package scene

import (
	"image/color"
	"math"
	"strings"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// TestEmbers: eine Fackel im dunklen Bild wird gefunden, ein heller Himmel
// und ein graues Bild nicht.
func TestEmbers(t *testing.T) {
	img := plain(200, 200, color.NRGBA{20, 22, 30, 255})
	for y := 40; y < 70; y++ {
		for x := 140; x < 165; x++ {
			img.SetNRGBA(x, y, color.NRGBA{255, 160, 40, 255})
		}
	}
	es := embers(img)
	if len(es) != 1 || math.Hypot(es[0].x-0.76, es[0].y-0.275) > 0.06 || es[0].c.r < es[0].c.b {
		t.Fatalf("Fackel: %+v", es)
	}
	if es := embers(plain(200, 200, color.NRGBA{250, 200, 90, 255})); len(es) != 0 {
		t.Fatalf("heller Himmel: %+v", es)
	}
}

// TestMoods: jeder Eintrag meint einen Gegner, eine Klasse oder eine Tafel,
// die es gibt.
func TestMoods(t *testing.T) {
	c := content.Get()
	for name := range moodOf {
		dir, id, _ := strings.Cut(name, "/")
		if dir == "gegner" {
			if _, ok := c.Enemy(id); !ok {
				t.Errorf("Gegner %s gibt es nicht", id)
			}
		}
	}
	if moodFor("held/zwerg_berserker") != moodSnow || moodFor("ding/ring") != moodStill || moodFor("gegner/ratte") != moodDust {
		t.Error("falsche Stimmung")
	}
}
