package view

import (
	"image"
	"strings"
	"sync/atomic"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/paint"
)

// Große Bilder: im eigenen Fenster stehen statt der Pixelbilder die
// räumlichen Figuren, Gegenstände und Zauber (rpg/scene). Im Terminal gibt es
// sie als feineres Bild aus Halbblöcken, wo dafür Platz ist.

// Art: ein gewünschtes Bild von Cols × Rows Zeichen.
type Art struct {
	ID         string
	Look       *content.Look // statt ID: der Held
	Face       bool
	Ghost      bool
	Mark       content.Mark
	Shadow     bool
	Pale       bool        // noch nicht errungen: blass
	Base       [3]uint8    // Farbe des Fensters
	Chart      *game.Chart // Landkarte statt eines Bilds
	Cols, Rows int
}

// ArtFunc malt ein Bild: entweder als fertige Zeilen (Platzhalter für das
// Fenster) oder als Bild mit einem Bildpunkt je Spalte und zwei je Zeile.
// Beides leer: es gibt dazu nur das Pixelbild.
type ArtFunc func(Art) ([]string, *image.NRGBA)

var artFunc atomic.Pointer[ArtFunc]

// SetArt meldet den Maler an (nil: nur Pixelbilder).
func SetArt(f ArtFunc) {
	if f == nil {
		artFunc.Store(nil)
		return
	}
	artFunc.Store(&f)
}

// lines: das Bild als Zeilen, nil ohne Maler oder Modell.
func (a Art) lines(base rgb) []string {
	f := artFunc.Load()
	if f == nil {
		return nil
	}
	a.Base = [3]uint8{base.r, base.g, base.b}
	out, img := (*f)(a)
	if out == nil && img == nil && Board() {
		return bigSpriteLines(a, base)
	}
	if out != nil || img == nil {
		return out
	}
	at := func(x, y int) rgb {
		c := img.NRGBAAt(x, y)
		return rgb{c.R, c.G, c.B}
	}
	for y := 0; y+1 < img.Bounds().Dy(); y += 2 {
		var cw cellWriter
		for x := range img.Bounds().Dx() {
			cw.put('▀', at(x, y), at(x, y+1), false)
		}
		out = append(out, cw.String())
	}
	return out
}

// artSizes: Stufen, in denen ein Bild wächst, wenn Platz ist.
var artSizes = [][2]int{{64, 32}, {54, 27}, {44, 22}, {36, 18}, {28, 14}, {22, 11}}

// large: das größte Bild, das in w Spalten und room Zeilen passt, sonst small.
func (a Art) large(w, room int, base rgb, small func() []string) []string {
	for _, s := range artSizes {
		if s[0] <= w && s[1] <= room {
			a.Cols, a.Rows = s[0], s[1]
			if l := a.lines(base); l != nil {
				return l
			}
		}
	}
	return small()
}

func itemArt(it game.Item) Art {
	a := Art{ID: "i/" + it.Base}
	if content.IsOwn(it.Uniq) {
		_, tint := content.Form(it.Uniq)
		a.ID = content.Tinted(a.ID, tint)
	}
	if !it.Unknown {
		a.Mark = content.Mark{Uniq: it.Uniq, Rar: it.Rar}
	}
	return a
}

// bigItem, bigSprite, bigEnemy: Bild so groß, wie w × room erlaubt.
func bigItem(it game.Item, base rgb, w, room int) []string {
	return itemArt(it).large(w, room, base, func() []string { return itemPic(it, base) })
}

func bigSprite(id string, base rgb, w, room int) []string {
	return Art{ID: id}.large(w, room, base, func() []string { return spriteLines(id, base) })
}

func bigEnemy(g *game.Game, id string, base rgb, w, room int) []string {
	a := Art{ID: id}
	if l := shadeLook(g, id); l != nil {
		a = Art{Look: l, Ghost: true}
	}
	return a.large(w, room, base, func() []string { return enemySprite(g, id, base) })
}

// shadeLook: der Wiedergänger trägt das Gesicht des Helden, der er war.
func shadeLook(g *game.Game, id string) *content.Look {
	if !strings.HasPrefix(id, "blut_") {
		return nil
	}
	if b := g.S.Battle; b != nil && b.Shade != nil {
		return &content.Look{Race: b.Shade.Race, Class: b.Shade.Class}
	}
	if b := g.Echo(); b != nil {
		return &content.Look{Race: b.Race, Class: b.Class}
	}
	return nil
}

// hasScene: name ist gemalt und es gibt einen Maler, der es zeigt.
func hasScene(name string) bool { return !Board() && artFunc.Load() != nil && paint.Has("szene/"+name) }

// sceneRows: Höhe einer gemalten Szene (16:9 in Zeichen) bei cols Breite.
func sceneRows(cols int) int { return cols * 16 / 58 }

// sceneTop: Szene mittig über einem Text, höchstens w breit und room hoch,
// nil = kein Platz oder keine Grafik.
func sceneTop(id string, w, room int, st sty) []string {
	cols := w
	for sceneRows(cols) > room {
		cols--
	}
	if sceneRows(cols) < 8 {
		return nil
	}
	return centeredIn(Art{ID: id, Cols: cols, Rows: sceneRows(cols)}.lines(st.base), w)
}

// fillPic: Bild id zwischen Überschrift und Angaben, so groß wie der Platz
// (w breit, room Zeilen für alles) erlaubt, höchstens 44 × 22 Zeichen;
// daneben kleiner die Bilder side.
func fillPic(id string, head, rest []string, w, room int, st sty, side ...string) []string {
	return fillArt(Art{ID: id}, func() []string { return spriteLines(id, st.base) }, head, rest, w, room, st, side)
}

func fillArt(a Art, small func() []string, head, rest []string, w, room int, st sty, side []string) []string {
	n := min(room-len(head)-len(rest)-1, 22)
	free := w
	if len(side) > 0 && w >= 2*SpriteCols+3 {
		free -= SpriteCols + 3
	}
	pic := a.large(min(free, 44), n, st.base, func() []string {
		if n >= SpriteRows && w >= SpriteCols {
			return small()
		}
		return nil
	})
	out := append([]string{}, head...)
	if pic == nil {
		return append(out, rest...)
	}
	if free < w {
		cols, k := [][]string{nil}, 0
		for _, id := range side {
			p := spriteLines(id, st.base)
			if len(cols[k])+len(p) > len(pic) && cols[k] != nil {
				cols, k = append(cols, nil), k+1
			}
			cols[k] = append(cols[k], p...)
		}
		left := w - width(pic)
		for _, c := range cols {
			if left -= SpriteCols + 3; left < 0 {
				break
			}
			pic = joinH(pic, c, 3)
		}
	}
	return append(append(append(out, pic...), ""), rest...)
}

// wide: Bild im Querformat über die ganze Breite, höchstens room Zeilen;
// nil, wenn es zu klein würde.
func (a Art) wide(w, room int, base rgb) []string {
	rows := min(room, w*3/10, 22)
	if rows < 9 || w < 30 {
		return nil
	}
	a.Cols, a.Rows = min(w, rows*4), rows
	return a.lines(base)
}
