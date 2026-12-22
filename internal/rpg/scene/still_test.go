package scene

import (
	"image"
	"image/draw"
	"os"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/rpg/content"
)

func still(s StillSpec, w, h, motion int, at time.Duration) (*gfx.Frame, *image.NRGBA) {
	x := NewStill(s)
	x.lib = &lib{pics: map[any]*pic{}, inner: true}
	v := gfx.View{W: float64(w), H: float64(h), CellW: 10, CellH: 20, Motion: motion}
	x.Compose(v, t0)
	f := x.Compose(v, t0.Add(at))
	return f, Raster(f, w, h)
}

// TestStills: jeder Zauber, Gegner und Gegenstand hat ein großes Bild, das
// nicht leer ist und ohne Bewegung steht.
func TestStills(t *testing.T) {
	c := content.Get()
	ids := []string{"reh", "n/hase"}
	for _, s := range c.Spells.List {
		ids = append(ids, "z/"+s.ID)
	}
	for _, e := range c.Enemies {
		ids = append(ids, e.ID)
	}
	for _, b := range c.Items.Bases {
		ids = append(ids, "i/"+b.ID)
	}
	for _, r := range c.Towns.Roles {
		ids = append(ids, "p/"+r.ID)
	}
	base := [3]uint8{24, 24, 32}
	for _, id := range ids {
		s := StillSpec{ID: id, Base: base}
		if !HasStill(s) {
			t.Errorf("%s ohne Bild", id)
			continue
		}
		f, img := still(s, 48, 48, 0, 0)
		if f.Next != 0 {
			t.Errorf("%s bewegt sich, obwohl Bewegung aus ist", id)
		}
		seen := map[[3]uint8]bool{}
		for i := 0; i < len(img.Pix); i += 4 {
			seen[[3]uint8{img.Pix[i] >> 4, img.Pix[i+1] >> 4, img.Pix[i+2] >> 4}] = true
		}
		if len(seen) < 6 {
			t.Errorf("%s: fast leer (%d Farben)", id, len(seen))
		}
	}
	if HasStill(StillSpec{ID: "n/gibtsnicht"}) {
		t.Error("unbekanntes Bild gemeldet")
	}
}

// TestStillSheet malt Übersichten nach SCENE_OUT.
func TestStillSheet(t *testing.T) {
	if os.Getenv("SCENE_OUT") == "" {
		t.Skip("SCENE_OUT nicht gesetzt")
	}
	sheet := func(name string, n, cols, w, h int, spec func(i int) StillSpec, motion int, at time.Duration) {
		out := image.NewNRGBA(image.Rect(0, 0, cols*(w+4), (n+cols-1)/cols*(h+4)))
		for i := range n {
			s := spec(i)
			s.Base = [3]uint8{24, 24, 32}
			_, img := still(s, w, h, motion, at)
			p := image.Pt(i%cols*(w+4), i/cols*(h+4))
			draw.Draw(out, img.Bounds().Add(p), img, image.Point{}, draw.Src)
		}
		write(t, name, out)
	}
	sp := content.Get().Spells.List
	sheet("still_zauber", len(sp), 16, 112, 112, func(i int) StillSpec { return StillSpec{ID: "z/" + sp[i].ID} }, 0, 0)
	en := content.Get().Enemies
	sheet("still_gegner", len(en), 12, 150, 150, func(i int) StillSpec { return StillSpec{ID: en[i].ID} }, 0, 0)
	mix := []StillSpec{
		{ID: "i/langschwert", Mark: content.Mark{Rar: 1}}, {ID: "i/langschwert", Mark: content.Mark{Rar: 3}}, {ID: "u/morgenrot", Mark: content.Mark{Rar: content.RarMythic, Uniq: "morgenrot"}},
		{ID: "i/heiltrank"}, {ID: "wolf", Shadow: true}, {Look: &content.Look{Race: "elf", Class: "magier"}, Face: true},
		{Look: &content.Look{Race: "zwerg", Class: "krieger"}, Face: true, Ghost: true}, {Look: &content.Look{Race: "mensch", Class: "paladin"}},
	}
	sheet("still_mix", len(mix), 8, 240, 240, func(i int) StillSpec { return mix[i] }, 2, time.Second)
}

func BenchmarkStillImage(b *testing.B) {
	for b.Loop() {
		StillImage(StillSpec{ID: "waldtroll"}, 36, 36)
	}
}

// TestHeroPics: Helden groß, wie im Heldenbogen (SCENE_OUT).
func TestHeroPics(t *testing.T) {
	if os.Getenv("SCENE_OUT") == "" {
		t.Skip("SCENE_OUT nicht gesetzt")
	}
	const w, h = 300, 400
	out := image.NewNRGBA(image.Rect(0, 0, 4*(w+6), 2*(h+6)))
	for i, s := range []StillSpec{
		{Look: &content.Look{Race: "elf", Class: "magier"}}, {Look: &content.Look{Race: "mensch", Class: "eidritter", Weapon: "langschwert", Offhand: "turmschild"}},
		{Look: &content.Look{Race: "zwerg", Class: "runenschmied", Weapon: "kriegshammer", Head: "eisenhelm"}}, {Look: &content.Look{Race: "elf", Class: "waldlaeufer", Weapon: "langbogen"}},
		{ID: "kultpriester"}, {ID: "todesritter"}, {ID: "knochenfuerst"}, {ID: "frostkoenigin"},
	} {
		s.Base = [3]uint8{24, 24, 32}
		_, img := still(s, w, h, 2, 900*time.Millisecond)
		draw.Draw(out, img.Bounds().Add(image.Pt(i%4*(w+6), i/4*(h+6))), img, image.Point{}, draw.Src)
	}
	write(t, "helden_gross", out)
}
