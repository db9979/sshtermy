//go:build windows || darwin || linux

package gui

import (
	"image"
	"image/color"
	"math"
	"time"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/safe"
)

// sceneDraw: alles, was das Fenster für Szenen braucht (gfx/scene.go).
type sceneDraw struct {
	runs    []sceneRun
	due     time.Time // nächstes Bild, null = steht
	backDue time.Time // dasselbe für die Szene hinter den Fenstern
	slots   map[int]*sceneBuf
	imgs    map[*image.NRGBA]*sceneImg
	faces   map[int]text.Face
	tick    uint64
}

type sceneBuf struct {
	full, light *ebiten.Image
	seen        uint64
}

type sceneImg struct {
	img  *ebiten.Image
	seen uint64
}

// lightScale: das Licht wird in dieser Verkleinerung gemalt; es ist weich.
const lightScale = 4

// sceneKeep: so viele Szenenbilder bleibt ein ungenutztes Bild im Speicher.
const sceneKeep = 400

var (
	// blendLight: Ziel × Licht × 2; so kann Licht auch heller machen.
	blendLight = ebiten.Blend{
		BlendFactorSourceRGB: ebiten.BlendFactorDestinationColor, BlendFactorSourceAlpha: ebiten.BlendFactorZero,
		BlendFactorDestinationRGB: ebiten.BlendFactorSourceColor, BlendFactorDestinationAlpha: ebiten.BlendFactorOne,
		BlendOperationRGB: ebiten.BlendOperationAdd, BlendOperationAlpha: ebiten.BlendOperationAdd}
	// blendMask: Ziel × Bild, durchsichtige Stellen lassen es, wie es ist.
	blendMask = ebiten.Blend{
		BlendFactorSourceRGB: ebiten.BlendFactorDestinationColor, BlendFactorSourceAlpha: ebiten.BlendFactorZero,
		BlendFactorDestinationRGB: ebiten.BlendFactorOneMinusSourceAlpha, BlendFactorDestinationAlpha: ebiten.BlendFactorOne,
		BlendOperationRGB: ebiten.BlendOperationAdd, BlendOperationAlpha: ebiten.BlendOperationAdd}
)

func (s *sceneDraw) find(cells []uv.Cell, cw, ch int) {
	s.runs = nil
	if gfx.HasScenes() {
		s.runs = findScenes(cells, cw, ch)
	}
	if sc, _, _ := gfx.BackScene(); len(s.runs) == 0 && sc == nil {
		s.free()
	}
}

// free gibt den Grafikspeicher zurück (keine Szene mehr zu sehen).
func (s *sceneDraw) free() {
	s.due, s.backDue = time.Time{}, time.Time{}
	for k, b := range s.slots {
		b.drop()
		delete(s.slots, k)
	}
	for k, i := range s.imgs {
		i.img.Deallocate()
		delete(s.imgs, k)
	}
}

func (b *sceneBuf) drop() {
	b.full.Deallocate()
	b.light.Deallocate()
}

// sceneDue: Zeit für das nächste Bild? Ohne Fokus steht die Szene.
func (w *window) sceneDue(now time.Time) bool {
	s := &w.stage
	return len(s.runs) > 0 && !s.due.IsZero() && !now.Before(s.due) && (ebiten.IsFocused() || w.script != nil)
}

// drawScenes malt alle sichtbaren Szenen an ihre Platzhalter in dst.
func (w *window) drawScenes(dst *ebiten.Image, now time.Time) {
	s := &w.stage
	if len(s.runs) == 0 {
		return
	}
	s.begin()
	pad := math.Round(padding * w.scale)
	for _, r := range s.runs {
		b := s.slots[r.slot]
		if b == nil || b.seen != s.tick {
			if b = w.composeSlot(r.slot, now); b == nil {
				continue
			}
		}
		cw, ch := w.cellW, w.cellH
		src := image.Rect(int(float64(r.col)*cw), int(float64(r.row)*ch), int(float64(r.col+r.w)*cw), int(float64(r.row+r.h)*ch)).Intersect(b.full.Bounds())
		if src.Empty() {
			continue
		}
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(pad+float64(r.x)*cw, pad+float64(r.y)*ch)
		op.ColorScale.ScaleWithColor(r.fg)
		dst.DrawImage(b.full.SubImage(src).(*ebiten.Image), op)
	}
	for k, i := range s.imgs {
		if s.tick-i.seen > sceneKeep {
			i.img.Deallocate()
			delete(s.imgs, k)
		}
	}
	for k, b := range s.slots {
		if b.seen != s.tick && k != backSlot {
			b.drop()
			delete(s.slots, k)
		}
	}
}

// backSlot: Platz der Szene hinter den Fenstern.
const backSlot = -1

// backScene: Bild der Szene hinter den Fenstern. Sie steht, damit nichts vom
// Fenster ablenkt; nur solange Kacheln noch gemalt werden, folgt ein Bild.
func (w *window) backScene(now time.Time) *ebiten.Image {
	s := &w.stage
	s.backDue = time.Time{}
	sc, cols, rows := gfx.BackScene()
	if sc == nil {
		if b := s.slots[backSlot]; b != nil {
			b.drop()
			delete(s.slots, backSlot)
		}
		return nil
	}
	s.begin()
	b := w.composeScene(backSlot, sc, cols, rows, 0, now)
	s.backDue, s.due = s.due, time.Time{}
	if b == nil {
		return nil
	}
	return b.full
}

func (s *sceneDraw) begin() {
	s.tick++
	s.due = time.Time{}
	if s.slots == nil {
		s.slots, s.imgs = map[int]*sceneBuf{}, map[*image.NRGBA]*sceneImg{}
	}
}

// composeSlot rechnet und malt die Szene eines Platzes.
func (w *window) composeSlot(n int, now time.Time) *sceneBuf {
	sc, cols, rows := gfx.GetScene(n)
	return w.composeScene(n, sc, cols, rows, gfx.Motion(), now)
}

func (w *window) composeScene(n int, sc gfx.Scene, cols, rows, motion int, now time.Time) *sceneBuf {
	s := &w.stage
	if sc == nil || cols <= 0 || rows <= 0 {
		return nil
	}
	pw, ph := int(float64(cols)*w.cellW), int(float64(rows)*w.cellH)
	var f *gfx.Frame
	v := gfx.View{W: float64(pw), H: float64(ph), CellW: w.cellW, CellH: w.cellH, Motion: motion}
	safe.Run("scene", func() { f = sc.Compose(v, now) })
	if f == nil {
		return nil
	}
	b := s.slots[n]
	if b != nil && (b.full.Bounds().Dx() != pw || b.full.Bounds().Dy() != ph) {
		b.drop()
		b = nil
	}
	if b == nil {
		b = &sceneBuf{full: ebiten.NewImage(pw, ph), light: ebiten.NewImage(pw/lightScale+3, ph/lightScale+3)}
		s.slots[n] = b
	}
	b.seen = s.tick
	if f.Clear {
		b.full.Clear()
	} else {
		b.full.Fill(color.Black)
	}
	for i := range f.Base {
		w.sceneOp(b.full, &f.Base[i], 1, 1, ebiten.BlendSourceOver)
	}
	if !f.Clear {
		half := func(v float32) uint8 { return uint8(min(max(v, 0), 2)*127.5 + 0.5) }
		b.light.Fill(color.RGBA{half(f.Ambient[0]), half(f.Ambient[1]), half(f.Ambient[2]), 255})
		for i := range f.Lights {
			// ein Punkt Rand rundum: weiches Vergrößern dunkelt sonst die Kanten ab
			o := f.Lights[i]
			o.X, o.Y = o.X+lightScale, o.Y+lightScale
			w.sceneOp(b.light, &o, 1.0/lightScale, 0.5, ebiten.BlendSourceOver)
		}
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, Blend: blendLight}
		op.GeoM.Scale(lightScale, lightScale)
		op.GeoM.Translate(-lightScale, -lightScale)
		b.full.DrawImage(b.light, op)
	}
	if f.Mask != nil {
		w.sceneOp(b.full, f.Mask, 1, 1, blendMask)
	}
	for i := range f.Glow {
		w.sceneOp(b.full, &f.Glow[i], 1, 1, ebiten.BlendSourceOver)
	}
	for i := range f.Texts {
		w.sceneText(b.full, &f.Texts[i])
	}
	if f.Next > 0 {
		if t := now.Add(f.Next); s.due.IsZero() || t.Before(s.due) {
			s.due = t
		}
	}
	return b
}

// sceneOp: ein Bild, um q verkleinert und in der Helligkeit mit dim malgenommen.
func (w *window) sceneOp(dst *ebiten.Image, o *gfx.Op, q float64, dim float32, blend ebiten.Blend) {
	if o.Img == nil || o.W <= 0 || o.H <= 0 || o.A <= 0 {
		return
	}
	s := &w.stage
	i := s.imgs[o.Img]
	if i == nil {
		i = &sceneImg{img: ebiten.NewImageFromImage(o.Img)}
		s.imgs[o.Img] = i
	}
	i.seen = s.tick
	b := i.img.Bounds()
	bw, bh := float64(b.Dx()), float64(b.Dy())
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, Blend: blend}
	if o.Add {
		op.Blend = ebiten.BlendLighter
	}
	sx, sy := o.W/bw*q, o.H/bh*q
	if o.Flip {
		sx = -sx
	}
	if bw == 1 && bh == 1 || sx == 1 && sy == 1 && o.Rot == 0 { // ein einzelner Punkt würde weich gezogen zum Rand hin verblassen
		op.Filter = ebiten.FilterNearest
	}
	op.GeoM.Translate(-bw/2, -bh/2)
	op.GeoM.Scale(sx, sy)
	op.GeoM.Rotate(o.Rot)
	op.GeoM.Translate(o.X*q, o.Y*q)
	op.ColorScale.Scale(o.Tint[0]*o.A*dim, o.Tint[1]*o.A*dim, o.Tint[2]*o.A*dim, o.A)
	dst.DrawImage(i.img, op)
}

// sceneText: Schrift, auf Wunsch mit dunklem Schild.
func (w *window) sceneText(dst *ebiten.Image, t *gfx.SceneText) {
	if t.S == "" || t.A <= 0 || t.Size <= 0 {
		return
	}
	face := w.sceneFace(t.Size)
	tw, th := text.Measure(t.S, face, 0)
	x, y := t.X-tw/2, t.Y-th/2
	if t.Left {
		x = t.X
	}
	px := w.cellW * 0.6
	if t.Plate { // ganz im Bild halten
		x = min(max(x, px), float64(dst.Bounds().Dx())-tw-px)
		y = min(max(y, 0), float64(dst.Bounds().Dy())-th)
		a := uint8(190 * t.A)
		w.fastRoundRect(dst, math.Round(x-px), math.Round(y), math.Round(tw+2*px), math.Round(th), w.cellH*0.3, true, true, color.RGBA{uint8(int(12) * int(a) / 255), uint8(int(12) * int(a) / 255), uint8(int(18) * int(a) / 255), a})
	}
	put := func(dx, dy float64, c color.RGBA, a float32) {
		op := &text.DrawOptions{}
		op.GeoM.Translate(math.Round(x)+dx, math.Round(y)+dy)
		op.ColorScale.ScaleWithColor(c)
		op.ColorScale.ScaleAlpha(a)
		text.Draw(dst, t.S, face, op)
	}
	if !t.Plate {
		d := math.Max(1, w.scale)
		for _, o := range [][2]float64{{-d, 0}, {d, 0}, {0, -d}, {0, d}, {d, 2 * d}} {
			put(o[0], o[1], color.RGBA{0, 0, 0, 255}, t.A*0.7)
		}
	}
	put(0, 0, t.C, t.A)
}

// sceneFace: fette Schrift in size-facher Größe (Viertelstufen).
func (w *window) sceneFace(size float64) text.Face {
	k := int(math.Round(size * w.fontSize * w.scale))
	if f := w.stage.faces[k]; f != nil {
		return f
	}
	if w.stage.faces == nil || len(w.stage.faces) > 64 {
		w.stage.faces = map[int]text.Face{}
	}
	bold := &text.GoTextFace{Source: w.src, Size: float64(max(6, k))}
	bold.SetVariation(text.MustParseTag("wght"), 700)
	var f text.Face = bold
	faces := []text.Face{bold}
	for _, src := range w.fallbacks {
		faces = append(faces, &text.GoTextFace{Source: src, Size: float64(max(6, k))})
	}
	if mf, err := text.NewMultiFace(faces...); err == nil {
		f = mf
	}
	w.stage.faces[k] = f
	return f
}
