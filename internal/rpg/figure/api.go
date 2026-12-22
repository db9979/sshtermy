package figure

import (
	"image"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Pic: fertiges Bild einer Figur. (X, Y) ist der Fußpunkt im Bild.
type Pic struct {
	Img  *image.NRGBA
	X, Y float64
}

const (
	yawR  = 0.62 // schaut nach rechts vorn
	pitch = 0.32 // Blick leicht von oben
)

// Known: gibt es zu dieser Kennung eine Figur?
func Known(id string) bool { return look(id) != nil }

func look(id string) maker {
	if mk := enemies[id]; mk != nil {
		return mk
	}
	return folk[id]
}

// Enemy malt einen Gegner; px sind Bildpunkte je Menschenlänge (etwa 1,75
// Einheiten), left lässt ihn nach links schauen.
func Enemy(id string, px float64, left bool, po Pose) (Pic, bool) {
	mk := look(id)
	if mk == nil {
		return Pic{}, false
	}
	return paint(mk(po), px, left), true
}

// Hero malt den Helden mit dem, was er trägt.
func Hero(l content.Look, px float64, left bool, po Pose) Pic {
	return paint(human(heroBuild(l), po), px, left)
}

func paint(o *model, px float64, left bool) Pic {
	y := yawR
	if left {
		y = -yawR
	}
	img, x, f := o.render(view{yaw: y, pitch: pitch, px: px / 1.75})
	return Pic{img, x, f}
}
