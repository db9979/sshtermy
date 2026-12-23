package scene

import (
	"image"
	"image/color"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// TestGroundShade: der Schatten liegt unter dem Tisch und an seinen Füßen,
// nicht daneben.
func TestGroundShade(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 200, 160))
	fill := func(r image.Rectangle) {
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				img.SetNRGBA(x, y, color.NRGBA{120, 80, 40, 255})
			}
		}
	}
	fill(image.Rect(10, 40, 190, 70)) // Platte
	fill(image.Rect(20, 70, 40, 150))
	fill(image.Rect(160, 70, 180, 150))
	q := groundShade(img)
	if q == nil {
		t.Fatal("kein Schatten")
	}
	at := func(x, y float64) uint8 { // Punkt des Bildes
		i := int((x - 100 - q.x + q.w/2) / shadeStep)
		j := int((y - 80 - q.y + q.h/2) / shadeStep)
		if !(image.Point{X: i, Y: j}).In(q.img.Bounds()) {
			return 0
		}
		return q.img.NRGBAAt(i, j).A
	}
	if a := at(100, 135); a < 180 {
		t.Errorf("zwischen den Beinen zu hell: %d", a)
	}
	if a := at(30, 152); a < 60 {
		t.Errorf("am Fuß zu hell: %d", a)
	}
	if a := at(100, 185); a > 20 {
		t.Errorf("weit davor noch Schatten: %d", a)
	}
	if l, r := at(22, 140), at(178, 140); max(l, r)-min(l, r) > 40 {
		t.Errorf("schief: %d links, %d rechts", l, r)
	}
	if groundShade(image.NewNRGBA(image.Rect(0, 0, 20, 20))) != nil {
		t.Error("leeres Bild wirft Schatten")
	}
}

// TestRooms: jede Stube hat eine zwei Felder hohe Rückwand; was dort steht,
// berührt sie, und ein Teppich liegt nur auf Teppichfeldern.
func TestRooms(t *testing.T) {
	g := demo(t)
	rugs := 0
	for i, pl := range g.W.Places {
		if pl.Kind != world.Town && pl.Kind != world.Village {
			continue
		}
		for h := range g.Plan(i).Buildings {
			g.S.Town = &game.TownVisit{Place: i, NPC: -1, House: h + 1}
			p := g.TownPlanNow()
			m := Build(g, Window{Plane: "ort", X0: -3, Y0: -3, CW: 6, CH: 3, Cols: float64(p.W + 6), Rows: float64(p.H + 6)})
			up, _ := m.at(2, -1)
			low, _ := m.at(2, 0)
			if up.Kind != matFace || low.Kind != matTall || !up.Tall || !low.Tall || m.vis(2, -1) != 1 {
				t.Fatalf("%s: Rückwand %+v %+v", p.Kind, up, low)
			}
			for _, q := range m.Props {
				if q.Y > 1 && q.Y < 2 && q.Y-1 > 0.5 {
					t.Errorf("%s: %s steht %.2f vor der Wand", p.Kind, q.Fig, q.Y-1)
				}
			}
			for _, q := range m.Rugs {
				rugs++
				for y := range q.Rug.H {
					for x := range q.Rug.W {
						if p.At(int(q.X)+x, int(q.Y)+y) != game.IRug {
							t.Fatalf("%s: Teppich ragt über", p.Kind)
						}
					}
				}
			}
		}
		break
	}
	if rugs == 0 {
		t.Error("nirgends ein Teppich")
	}
}
