package ui

import (
	"image"
	"strings"
	"sync"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/rpg/scene"
	"github.com/db9979/sshtermy/internal/rpg/view"
	"github.com/db9979/sshtermy/internal/termemu"
)

// rpgStills verteilt die Plätze 1 … 63 des Fensters an die großen Bilder in
// den Fenstern des Spiels (Gegner, Gegenstände, Zauber). Dasselbe Bild
// behält seinen Platz, damit es beim Blättern nicht flackert.
type rpgStills struct {
	mu    sync.Mutex
	tick  uint64
	slots [gfx.MaxSlots]rpgStill
	cells map[string]*image.NRGBA // Terminal: fertig gemalte Bilder
}

type rpgStill struct {
	key  string
	spec scene.StillSpec
	used uint64
}

var stills rpgStills

// rpgArt ist der Maler für view.SetArt.
func rpgArt(a view.Art) ([]string, *image.NRGBA) {
	s := scene.StillSpec{ID: a.ID, Look: a.Look, Face: a.Face, Ghost: a.Ghost, Mark: a.Mark, Shadow: a.Shadow, Pale: a.Pale, Base: a.Base, Chart: a.Chart}
	if a.Cols <= 0 || a.Rows <= 0 || !scene.HasStill(s) {
		return nil, nil
	}
	if view.Board() && !strings.HasPrefix(a.ID, "bild/") { // Malstube zeigt immer die gemalten Bilder
		if !scene.HasBoardStill(s) {
			return nil, nil
		}
		if gfx.On() {
			return stills.plate(s, a.Cols, a.Rows), nil
		}
		return nil, scene.BoardStillImage(s, a.Cols, 2*a.Rows, a.Base)
	}
	if a.Chart != nil && !gfx.On() {
		return nil, nil // im Terminal ist die Zeichenkarte schärfer
	}
	if gfx.On() {
		return stills.plate(s, a.Cols, a.Rows), nil
	}
	return nil, stills.raster(s, a.Cols, a.Rows)
}

// begin: ein neues Bild der Oberfläche; was darin nicht vorkommt, darf
// seinen Platz verlieren.
func (r *rpgStills) begin() {
	r.mu.Lock()
	r.tick++
	r.mu.Unlock()
}

func (r *rpgStills) plate(s scene.StillSpec, cols, rows int) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	key, board := s.Key(), view.Board() && !strings.HasPrefix(s.ID, "bild/")
	if board {
		key = "zeichen:" + key
	}
	at := 0
	for n := 1; n < gfx.MaxSlots; n++ {
		x := &r.slots[n]
		if x.key == key {
			if _, c, h := gfx.GetScene(n); c == cols && h == rows {
				at = n
				break
			}
		}
		if x.used < r.tick && (at == 0 || x.used < r.slots[at].used) {
			at = n // am längsten nicht mehr gezeigt
		}
	}
	if at == 0 {
		return nil // alle Plätze stehen schon in diesem Bild
	}
	x := &r.slots[at]
	if sc, c, h := gfx.GetScene(at); x.key != key || sc == nil || c != cols || h != rows {
		var sc gfx.Scene = scene.NewStill(s)
		if board {
			sc = scene.NewBoardStill(s)
		}
		gfx.SetScene(at, sc, cols, rows)
		x.key, x.spec = key, s
	}
	x.used = r.tick
	return gfx.ScenePlate(at, cols, rows, termemu.KittyDiacritics())
}

// shown: was im letzten Bild zu sehen war, der Reihe nach.
func (r *rpgStills) shown() []scene.StillSpec {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []scene.StillSpec
	for n := 1; n < gfx.MaxSlots; n++ {
		if x := &r.slots[n]; x.key != "" && x.used == r.tick {
			out = append(out, x.spec)
		}
	}
	return out
}

// end räumt Plätze, die in diesem Bild nicht mehr vorkommen.
func (r *rpgStills) end() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for n := 1; n < gfx.MaxSlots; n++ {
		if x := &r.slots[n]; x.key != "" && x.used < r.tick {
			gfx.SetScene(n, nil, 0, 0)
			*x = rpgStill{}
		}
	}
}

// clear gibt alles frei (Spiel geschlossen oder geparkt).
func (r *rpgStills) clear() {
	r.begin()
	r.end()
	r.mu.Lock()
	r.cells = nil
	r.mu.Unlock()
}

// Im Terminal lohnt sich das räumliche Bild erst ab dieser Breite, darunter
// ist das handgesetzte Pixelbild klarer.
const stillCells = 28

func (r *rpgStills) raster(s scene.StillSpec, cols, rows int) *image.NRGBA {
	if cols < stillCells {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	key := s.Key()
	if img := r.cells[key]; img != nil && img.Bounds().Dx() == cols && img.Bounds().Dy() == 2*rows {
		return img
	}
	if len(r.cells) > 200 {
		r.cells = nil
	}
	if r.cells == nil {
		r.cells = map[string]*image.NRGBA{}
	}
	img := scene.StillImage(s, cols, 2*rows)
	r.cells[key] = img
	return img
}
