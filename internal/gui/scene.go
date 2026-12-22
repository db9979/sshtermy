package gui

import (
	"image/color"
	"unicode/utf8"

	uv "github.com/charmbracelet/ultraviolet"

	"github.com/db9979/sshtermy/internal/gfx"
)

// sceneRun: zusammenhängende Platzhalter einer Szene im Zellbild. Was ein
// Popup verdeckt, fehlt einfach; ist der Hintergrund abgedunkelt, trägt fg
// das Maß dafür.
type sceneRun struct {
	slot       int
	x, y, w, h int // Zellen im Fenster
	col, row   int // Spalte und Zeile in der Szene
	fg         color.RGBA
}

// findScenes sucht die Platzhalter und fasst gleiche Zeilen zusammen.
func findScenes(cells []uv.Cell, cw, ch int) []sceneRun {
	var out []sceneRun
	open := map[int]int{} // Spalte im Fenster → offener Lauf der Zeile davor
	for y := range ch {
		next := map[int]int{}
		for x := 0; x < cw; {
			r, ok := sceneAt(&cells[y*cw+x], x, y)
			if !ok {
				x++
				continue
			}
			for x += r.w; x < cw; x += 1 {
				n, ok := sceneAt(&cells[y*cw+x], x, y)
				if !ok || n.slot != r.slot || n.row != r.row || n.col != r.col+r.w || n.fg != r.fg {
					break
				}
				r.w++
			}
			if i, ok := open[r.x]; ok {
				if o := &out[i]; o.slot == r.slot && o.w == r.w && o.col == r.col && o.row+o.h == r.row && o.fg == r.fg {
					o.h++
					next[r.x] = i
					continue
				}
			}
			next[r.x] = len(out)
			out = append(out, r)
		}
		open = next
	}
	return out
}

func sceneAt(c *uv.Cell, x, y int) (sceneRun, bool) {
	n, rest, ok := gfx.SceneSlot(c.Content)
	if !ok {
		return sceneRun{}, false
	}
	dr, size := utf8.DecodeRuneInString(rest)
	dc, _ := utf8.DecodeRuneInString(rest[size:])
	row, col := diacriticIndex(dr), diacriticIndex(dc)
	if row < 0 || col < 0 {
		return sceneRun{}, false
	}
	return sceneRun{slot: n, x: x, y: y, w: 1, h: 1, col: col, row: row, fg: rgba(c.Style.Fg, color.RGBA{255, 255, 255, 255})}, true
}
