package figure

import (
	"image"
	"image/draw"
	"strings"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Pic: fertiges Bild einer Figur. (X, Y) ist der Fußpunkt im Bild.
type Pic struct {
	Img  *image.NRGBA
	X, Y float64
	Hot  *Spark // Zauber in der Hand, nur bei großen Heldenbildern
}

// Spark: Stelle im Bild und Farbe eines Zaubers.
type Spark struct {
	X, Y    float64
	R, G, B float32
}

// mapLift: auf der Karte sind die Figuren klein und stehen zwischen Bäumen,
// da müssen die Schatten offener sein.
const mapLift = 1.38

const (
	yawR  = 0.62 // schaut nach rechts vorn
	pitch = 0.32 // Blick leicht von oben
)

// Known: gibt es zu dieser Kennung eine Figur?
func Known(id string) bool { return look(id) != nil }

func look(id string) maker {
	id = content.Kind(id)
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
	return dyed(paint(mk(po), px, left), id), true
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
	o.lift = mapLift
	img, x, f := o.render(view{yaw: y, pitch: pitch, px: px / 1.75})
	return Pic{Img: img, X: x, Y: f}
}

// Portrait: Figur id ganz im Bild, auf w × h Bildpunkte eingepasst.
func Portrait(id string, w, h float64, po Pose) (Pic, bool) {
	mk := look(id)
	if mk == nil {
		return Pic{}, false
	}
	if po == (Pose{}) && !strings.HasPrefix(id, "p/") {
		po.Hero = poseAuto
	}
	return dyed(fit(mk(po), view{yaw: yawR, pitch: pitch * 0.55}, w, h), id), true
}

// HeroPortrait: der Held ganz im Bild, mit face nur Kopf und Schultern
// (dann ist das Bild h hoch und unten abgeschnitten).
func HeroPortrait(l content.Look, w, h float64, face bool) Pic {
	o, vw := human(heroBuild(l), Pose{}), view{yaw: yawR * 0.8, pitch: pitch * 0.5}
	if !face {
		o = human(heroBuild(l), stance(l))
		return fit(o, vw, w, h)
	}
	const part = 0.44 // so viel der Figur ist zu sehen
	p := fit(o, vw, w*3, h/part)
	b := p.Img.Bounds()
	hh := min(int(h), b.Dy())
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), hh))
	draw.Draw(out, out.Bounds(), p.Img, image.Point{}, draw.Src)
	return Pic{Img: out, X: p.X, Y: float64(hh)}
}

// stance: Haltung und Zauberfarbe des großen Heldenbilds.
func stance(l content.Look) Pose {
	switch heroWeapon[l.Weapon] {
	case "bogen", "langbogen", "komposit", "armbrust":
		return Pose{Hero: poseAim}
	}
	if c := castGlow[l.Class]; c != "" {
		return Pose{Hero: poseCast, Magic: c}
	}
	return Pose{Hero: poseFight}
}

var castGlow = map[string]string{"magier": "#c868ff", "priester": "#ffe08a", "druide": "#8ae060", "paktierer": "#b050ff", "wildmagier": "#50e0ff"}

// dyed färbt das Bild einer eigenen Figur um (content.Tints).
func dyed(p Pic, id string) Pic {
	_, tint := content.Form(id)
	if tint == "" || p.Img == nil {
		return p
	}
	px := p.Img.Pix
	for i := 0; i+3 < len(px); i += 4 {
		if px[i+3] > 0 {
			px[i], px[i+1], px[i+2] = content.Dye(tint, px[i], px[i+1], px[i+2], 1)
		}
	}
	return p
}
