//go:build windows || darwin || linux

package gui

import (
	"image"
	"image/color"
	"math"
	"time"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/db9979/sshtermy/internal/gfx"
)

// renderFrame malt das aktuelle Zellbild in ein eigenes Bild und entscheidet,
// ob eine Bewegung beginnt (motion.go). Gezeigt wird es von present.
func (w *window) renderFrame(sw, sh int, now time.Time) {
	if w.cur == nil || w.cur.Bounds().Dx() != sw || w.cur.Bounds().Dy() != sh {
		for _, img := range []*ebiten.Image{w.cur, w.from, w.next} {
			if img != nil {
				img.Deallocate()
			}
		}
		w.cur, w.from, w.next = frameImage(sw, sh), frameImage(sw, sh), frameImage(sw, sh)
		w.anim, w.prevCells = motionAnim{}, nil // neue Größe: nichts überblenden
	}
	cw, ch, dBg := w.drawCells(w.next)
	w.drawScenes(w.next, now)

	l := gfx.CurrentLayout()
	start := w.startMotion(l, cw, ch, dBg, now)
	if start.kind != animNone {
		// from = bisher gezeigtes Bild, cur = neues
		w.from, w.cur, w.next = w.cur, w.next, w.from
		w.anim, w.animLive = start, true
	} else {
		w.cur, w.next = w.next, w.cur
		if w.anim.kind == animScroll && !sameArea(w.prevCells, w.cells, cw, ch, w.anim.area) {
			w.anim = motionAnim{} // neue Ausgabe während des Schiebens: gleich hin
		}
	}
	w.prevCells = append(w.prevCells[:0], w.cells...)
	w.prevBg, w.prevPop, w.prevPopID = dBg, l.Pop, l.PopID
}

// startMotion: Welche Bewegung löst das neue Bild aus?
func (w *window) startMotion(l *gfx.Layout, cw, ch int, dBg color.RGBA, now time.Time) motionAnim {
	level := gfx.Motion()
	if level == 0 || w.prevCells == nil || w.opts.attach {
		return motionAnim{}
	}
	switch {
	case l.PopID != w.prevPopID:
		m := motionAnim{kind: animPop, start: now, dur: popDur(level)}
		if level >= 2 {
			m.slide = math.Round(14 * w.scale)
		}
		switch {
		case w.prevPopID == 0 && l.Pop.W > 0:
			m.appear, m.pop = true, l.Pop
		case l.PopID == 0 && w.prevPop.W > 0:
			m.appear, m.pop = false, w.prevPop
			m.dur = m.dur * 3 / 4
		default: // Popup wechselt: nur überblenden
			m.kind, m.dur = animFade, m.dur*3/4
		}
		return m
	case dBg != w.prevBg:
		return motionAnim{kind: animFade, start: now, dur: fadeDur()}
	case now.Sub(w.wheelAt) < 300*time.Millisecond && l.Pop.W == 0 && len(w.prevCells) == len(w.cells):
		for _, r := range l.Raw {
			if k := scrollShift(w.prevCells, w.cells, cw, ch, r); k != 0 {
				return motionAnim{kind: animScroll, start: now, dur: scrollDur(level), area: r, rows: k}
			}
		}
	}
	return motionAnim{}
}

// sameArea: gleiche Zeichen in der Fläche (Farben und Bildlaufleiste egal).
func sameArea(a, b []uv.Cell, cw, ch int, r gfx.Rect) bool {
	if len(a) != len(b) || len(b) != cw*ch {
		return false
	}
	for y := max(0, r.Y); y < min(ch, r.Y+r.H); y++ {
		for x := max(0, r.X); x < min(cw, r.X+r.W-1); x++ {
			if a[y*cw+x].Content != b[y*cw+x].Content {
				return false
			}
		}
	}
	return true
}

// present zeigt das fertige Bild, während einer Bewegung die Mischung aus
// from und cur.
func (w *window) present(screen *ebiten.Image, now time.Time) {
	p, running := w.anim.progress(now)
	if !running {
		w.anim, w.animLive = motionAnim{}, false
		screen.DrawImage(w.cur, nil)
		return
	}
	switch w.anim.kind {
	case animFade:
		screen.DrawImage(w.from, nil)
		op := &ebiten.DrawImageOptions{}
		op.ColorScale.ScaleAlpha(float32(p))
		screen.DrawImage(w.cur, op)
	case animPop:
		w.presentPop(screen, p)
	case animScroll:
		w.presentScroll(screen, p)
	}
}

// presentPop: Popup gleitet ein (oder aus), der Rest blendet über.
func (w *window) presentPop(screen *ebiten.Image, p float64) {
	m := &w.anim
	base, top := w.from, w.cur
	alpha, off := p, (1-p)*m.slide
	if !m.appear {
		base, top = w.cur, w.from
		alpha, off = 1-p, p*m.slide*0.6
	}
	screen.DrawImage(base, nil)
	b := screen.Bounds()
	// Popup samt Schatten (eine Zelle Rand)
	r := w.cellRect(m.pop).Inset(-int(math.Ceil(w.cellW))).Intersect(b)
	op := &ebiten.DrawImageOptions{}
	op.ColorScale.ScaleAlpha(float32(alpha))
	// Hintergrund rund um das Popup (abgedunkelt oder nicht) blendet mit
	for _, band := range []image.Rectangle{
		image.Rect(b.Min.X, b.Min.Y, b.Max.X, r.Min.Y),
		image.Rect(b.Min.X, r.Max.Y, b.Max.X, b.Max.Y),
		image.Rect(b.Min.X, r.Min.Y, r.Min.X, r.Max.Y),
		image.Rect(r.Max.X, r.Min.Y, b.Max.X, r.Max.Y),
	} {
		if band.Empty() {
			continue
		}
		o := *op
		o.GeoM.Translate(float64(band.Min.X), float64(band.Min.Y))
		screen.DrawImage(top.SubImage(band).(*ebiten.Image), &o)
	}
	if r.Empty() {
		return
	}
	o := *op
	o.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y)+off)
	screen.DrawImage(top.SubImage(r).(*ebiten.Image), &o)
}

// presentScroll: Inhalt der Fläche wandert pixelweise statt zeilenweise.
func (w *window) presentScroll(screen *ebiten.Image, p float64) {
	m := &w.anim
	screen.DrawImage(w.cur, nil)
	r := w.cellRect(m.area).Intersect(screen.Bounds())
	if r.Empty() {
		return
	}
	s := float64(m.rows) * w.cellH // Weg des Inhalts (nach unten > 0)
	old := &ebiten.DrawImageOptions{}
	old.GeoM.Translate(0, p*s)
	screen.SubImage(r).(*ebiten.Image).DrawImage(w.from, old)
	rest := int(math.Round((1 - p) * math.Abs(s))) // noch fehlender Weg
	valid := r
	if s > 0 {
		valid.Max.Y -= rest
	} else {
		valid.Min.Y += rest
	}
	if valid.Empty() {
		return
	}
	nw := &ebiten.DrawImageOptions{}
	nw.GeoM.Translate(0, -(1-p)*s)
	screen.SubImage(valid).(*ebiten.Image).DrawImage(w.cur, nw)
}

// cellRect: Zellen → Pixel.
func (w *window) cellRect(c gfx.Rect) image.Rectangle {
	pad := math.Round(padding * w.scale)
	x0 := int(math.Floor(pad + float64(c.X)*w.cellW))
	y0 := int(math.Floor(pad + float64(c.Y)*w.cellH))
	x1 := int(math.Ceil(pad + float64(c.X+c.W)*w.cellW))
	y1 := int(math.Ceil(pad + float64(c.Y+c.H)*w.cellH))
	return image.Rect(x0, y0, x1, y1)
}

// frameImage: ganzes Fensterbild, nie in Ebitens Textur-Atlas. Sonst schob
// Ebiten die drei Bilder immer wieder hinein (oft gezeigt) und heraus (neu
// gemalt); im Vollbild legte das jedes Mal eine riesige Textur an, Tasten
// kamen spät an und der Speicher lief voll.
func frameImage(w, h int) *ebiten.Image {
	return ebiten.NewImageWithOptions(image.Rect(0, 0, w, h), &ebiten.NewImageOptions{Unmanaged: true})
}
