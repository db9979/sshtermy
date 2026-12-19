//go:build windows || darwin || linux

package gui

import (
	"bytes"
	_ "embed"
	"image/color"
	"math"
	"sync"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/db9979/sshtermy/internal/gfx"
)

// Inter (SIL OFL 1.1, fonts/LICENSE-Inter.txt), Teilmenge Latein: Schrift
// für Menüs, Leisten und Texte der Oberfläche (prose.go).
//
//go:embed fonts/Inter-Regular.otf
var interRegular []byte

//go:embed fonts/Inter-SemiBold.otf
var interSemiBold []byte

var (
	interOnce          sync.Once
	interReg, interBol *text.GoTextFaceSource
)

func interSources() (*text.GoTextFaceSource, *text.GoTextFaceSource) {
	interOnce.Do(func() {
		interReg, _ = text.NewGoTextFaceSource(bytes.NewReader(interRegular))
		interBol, _ = text.NewGoTextFaceSource(bytes.NewReader(interSemiBold))
	})
	return interReg, interBol
}

// setProseFaces: Inter in der Größe der Festbreitenschrift, fehlende
// Zeichen aus Cascadia und den Ersatzschriften.
func (w *window) setProseFaces(size float64) {
	reg, bol := interSources()
	w.prose, w.proseBold = nil, nil
	if reg == nil || bol == nil {
		return
	}
	mk := func(src *text.GoTextFaceSource, wght float32) text.Face {
		faces := []text.Face{&text.GoTextFace{Source: src, Size: size}}
		mono := &text.GoTextFace{Source: w.src, Size: size}
		mono.SetVariation(text.MustParseTag("wght"), wght)
		faces = append(faces, mono)
		for _, fb := range w.fallbacks {
			faces = append(faces, &text.GoTextFace{Source: fb, Size: size})
		}
		mf, err := text.NewMultiFace(faces...)
		if err != nil {
			return nil
		}
		return mf
	}
	w.prose, w.proseBold = mk(reg, 400), mk(bol, 700)
	w.proseAscent = (&text.GoTextFace{Source: reg, Size: size}).Metrics().HAscent
}

// proseRuns: Texte, die in Inter gemalt werden (und in ihre Zellen passen).
func (w *window) proseRuns(sh *shapes, cells []uv.Cell, cw, ch, curX, curY int, curVis bool) []proseRun {
	if sh == nil || !gfx.ProseOn() || w.prose == nil {
		return nil
	}
	runs := findProse(cells, cw, ch, gfx.CurrentLayout().IsRaw, sh.flag)
	runs = dropMono(runs, cells, cw, ch, gfx.MonoLines())
	out := runs[:0]
	for _, r := range runs {
		if curVis && r.y == curY && curX >= r.x0 && curX <= r.x1 {
			continue // Schreibmarke: Zelle für Zelle bleiben
		}
		face := w.prose
		if cells[r.y*cw+r.x0].Style.Attrs&uv.AttrBold != 0 {
			face = w.proseBold
		}
		r.sx = 1
		// kurze Wörter („Web“ fett) dürfen in freie Zellen dahinter ragen
		free := 0
		for x := r.x1 + 1; x < cw-1 && free < 2; x++ {
			c, n := &cells[r.y*cw+x], &cells[r.y*cw+x+1]
			if cellRune(c) != ' ' || cellRune(n) != ' ' || sh.flag[r.y*cw+x]&^(skipBg|skipInner) != 0 || !sameCellBg(c, &cells[r.y*cw+r.x1]) {
				break
			}
			free++
		}
		if adv, room := text.AdvanceAt(r.text, len(r.text), face), float64(r.x1-r.x0+1+free)*w.cellW+0.5; adv > room {
			if adv*0.85 > room {
				continue // passt nicht: Festbreitenschrift
			}
			r.sx = room / adv // knapp: etwas schmaler setzen, damit alles gleich aussieht
		}
		for x := r.x0; x <= r.x1; x++ {
			sh.flag[r.y*cw+x] |= skipProse
		}
		out = append(out, r)
	}
	return out
}

// drawProse malt die Texte; Farbe und Stil von der ersten Zelle.
func (w *window) drawProse(dst *ebiten.Image, runs []proseRun, cells []uv.Cell, cw int, pad float64, dFg, dBg color.RGBA) {
	for _, r := range runs {
		c := &cells[r.y*cw+r.x0]
		fg, _, _ := cellColors(&c.Style, dFg, dBg)
		face := w.prose
		if c.Style.Attrs&uv.AttrBold != 0 {
			face = w.proseBold
		}
		op := &text.DrawOptions{}
		if r.sx > 0 && r.sx < 1 {
			op.GeoM.Scale(r.sx, 1)
		}
		px, py := pad+float64(r.x0)*w.cellW, pad+float64(r.y)*w.cellH
		if c.Style.Attrs&uv.AttrItalic != 0 {
			op.GeoM.Skew(-0.2, 0)
			op.GeoM.Translate(w.ascent*0.2, 0)
		}
		op.GeoM.Translate(px, py+math.Round(w.ascent-w.proseAscent))
		op.ColorScale.ScaleWithColor(fg)
		text.Draw(dst, r.text, face, op)
	}
}

// sameCellBg: gleicher Hintergrund (auch beide ohne).
func sameCellBg(a, b *uv.Cell) bool {
	if a.Style.Bg == nil || b.Style.Bg == nil {
		return a.Style.Bg == nil && b.Style.Bg == nil
	}
	return gfx.RGBA(a.Style.Bg) == gfx.RGBA(b.Style.Bg)
}
