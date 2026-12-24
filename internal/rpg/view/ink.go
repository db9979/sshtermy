package view

import (
	"image/color"
	"math"
	"sync"
	"sync/atomic"

	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Zeichenansicht: Karte, Gruft, Ort und Kampf stehen mit wenigen kräftigen
// Farben auf dunklem Grund, im eigenen Fenster als kleine Zeichen
// (rpg/scene, board.go), im Terminal als Schrift. Die gemalte Ansicht ist der
// andere Weg, V schaltet um.

var boardOn atomic.Bool

// SetBoard schaltet die Zeichenansicht ein oder aus.
func SetBoard(on bool) { boardOn.Store(on) }

// Board: ist die Zeichenansicht an?
func Board() bool { return boardOn.Load() }

var (
	inkGround = hexc("#0f3333")
	inkDeep   = hexc("#0b3a60")
	inkFaint  = hexc("#2c6a68")
	inkSet    = []rgb{hexc("#a84c30"), hexc("#d84420"), hexc("#f06828"), hexc("#e8a020"), hexc("#988460"), hexc("#d0c048"), hexc("#1c902c"), hexc("#38c040"),
		hexc("#2058c0"), hexc("#3098f0"), hexc("#40a4b8"), hexc("#80c4d4"), hexc("#ac58d0"), hexc("#d864d0"), hexc("#b0c8c0"), hexc("#ffffff")}
	inkMemo sync.Map // rgb → rgb
)

// BoardPalette: Farben der Fenster in der Zeichenansicht.
func BoardPalette() Palette {
	c := func(s string) color.Color { return lipgloss.Color(s) }
	return Palette{Bg: c("#0f3333"), Surface: c("#1a4a49"), Text: c("#c4d8d0"), Muted: c("#86aaa2"), Accent: c("#80c4d4"),
		Gold: c("#e0c84c"), Danger: c("#f47844"), OK: c("#48c850"), Border: c("#3a8080")}
}

// ink: die nächste der wenigen Farben, dunkle Töne werden blass.
func ink(c rgb) rgb {
	if c.luma() < 0.20 {
		return inkFaint
	}
	if v, ok := inkMemo.Load(c); ok {
		return v.(rgb)
	}
	hi := max(c.r, c.g, c.b)
	k := 190 / float64(max(hi, 1))
	if hi > 190 {
		k = 1
	}
	b := c.scale(k)
	best, at := math.Inf(1), inkSet[0]
	for _, q := range inkSet {
		// Farbton zählt mehr als Helligkeit
		dr, dg, db := float64(b.r)-float64(q.r), float64(b.g)-float64(q.g), float64(b.b)-float64(q.b)
		l := (dr*0.3 + dg*0.59 + db*0.11)
		if d := (dr-l)*(dr-l) + (dg-l)*(dg-l) + (db-l)*(db-l) + l*l*0.35; d < best {
			best, at = d, q
		}
	}
	inkMemo.Store(c, at)
	return at
}

// legendInk: Farbe eines Geländes in der Legende, so wie seine Zeichen auf der
// Karte stehen (scene/boardchart.go). Zonen zählen als -1-Zone.
func legendInk(c rgb, what int) rgb {
	if !Board() {
		return c
	}
	if q, ok := legendInks[what]; ok {
		return q
	}
	return ink(c)
}

var legendInks = map[int]rgb{
	-1 - game.ZoneBad: hexc("#a84c30"), -1 - game.ZoneDead: hexc("#ac58d0"),
	int(world.Forest): hexc("#38c040"), int(world.Plain): hexc("#1c902c"), int(world.Steppe): hexc("#988460"), int(world.Swamp): hexc("#80a030"),
	int(world.Hill): hexc("#988460"), int(world.Mount): hexc("#b0c8c0"), int(world.Snow): hexc("#ffffff"), int(world.Sand): hexc("#d0c048"), int(world.Water): hexc("#3098f0"),
}

func (c rgb) luma() float64 {
	return (float64(c.r)*0.3 + float64(c.g)*0.59 + float64(c.b)*0.11) / 255
}

// field: ein Feld der Karte. In der Zeichenansicht bleibt der Grund überall
// gleich dunkel, nur Wasser ist blau, und was hervorsticht, behält seine Fläche.
func (w *cellWriter) field(ch rune, fg, bg rgb, bold bool) {
	if !Board() {
		w.put(ch, fg, bg, bold)
		return
	}
	switch {
	case bg == labelBg:
		w.put(ch, fg, bg, bold)
		return
	case bold && (bg.luma() > 0.42 || int(bg.r) > 2*int(max(bg.g, bg.b)) && bg.r > 60):
		w.put(ch, fg, bg, bold) // Held, Ziel, Gefahr
		return
	case bg.b > 70 && int(bg.b)*10 > int(bg.r)*19 && int(bg.b)*10 > int(bg.g)*13:
		bg = inkDeep
	default:
		bg = inkGround
	}
	w.put(ch, ink(fg), bg, bold)
}

// bigSpriteLines: Pixelbild in ganzen Vielfachen, mittig in a.Cols × a.Rows.
// nil, wenn dafür kein Platz ist oder es keins gibt.
func bigSpriteLines(a Art, base rgb) []string {
	k := min(a.Cols/SpriteCols, a.Rows/SpriteRows)
	sp, ok := content.Get().Sprite(a.ID)
	if k < 2 || !ok || len(sp.Px) < content.SpriteH || a.Shadow {
		return nil
	}
	ox, oy := (a.Cols-k*SpriteCols)/2, a.Rows-k*SpriteRows
	at := func(x, y int) rgb {
		x, y = x-ox, y-oy
		if x < 0 || y < 0 || x >= k*content.SpriteW || y >= k*content.SpriteH {
			return base
		}
		c, ok := sp.Pal[string(sp.Px[y/k][x/k])]
		switch {
		case !ok:
			return base
		case a.Pale:
			return inkFaint
		}
		return ink(hexc(c))
	}
	out := make([]string, a.Rows)
	for r := range out {
		var w cellWriter
		for x := range a.Cols {
			w.put('▀', at(x, 2*r), at(x, 2*r+1), false)
		}
		out[r] = w.String()
	}
	return out
}
