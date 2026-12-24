// Package cellar: Grundrisse der Grüfte, vom Spiel gewürfelt (Layout) oder
// im Editor von Hand gebaut (Plan).
package cellar

import (
	"math/rand/v2"
	"slices"

	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Größe einer Ebene.
const (
	W = 44
	H = 22
)

// Tile: Feld einer Ebene.
type Tile uint8

const (
	Wall Tile = iota
	Floor
	Up     // Treppe zurück (auf Ebene 1: hinaus)
	Down   // Treppe weiter
	Chest  // Truhe
	Altar  // Platz des Herrn
	Bones  // Knochen, nur Zierde
	Shrine // Schrein (game/shrine.go)
	Riddle // Rätselpforte (game/riddle.go)
	Forge  // verlassene Schmiede (game/station.go)
	Plinth // Podest einer Schatzkammer (game/hoard.go)
	NumTiles
)

// Room: Raum einer gewürfelten Ebene.
type Room struct{ X, Y, W, H int }

// Point: Feld einer Ebene.
type Point = world.Point

// Center: Mitte des Raums.
func (r Room) Center() Point { return Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

func pick(r *rand.PCG, n int) int { return int(r.Uint64() % uint64(n)) }

// Layout: Räume und Gänge einer Ebene, links der Eingang, rechts der Herr.
func Layout(r *rand.PCG) ([]Tile, []Room) {
	cells := make([]Tile, W*H)
	var rooms []Room
	for try := 0; try < 200 && len(rooms) < 9; try++ {
		w, h := 5+pick(r, 7), 3+pick(r, 4)
		x, y := 1+pick(r, W-w-2), 1+pick(r, H-h-2)
		nr := Room{x, y, w, h}
		ok := true
		for _, o := range rooms {
			if x <= o.X+o.W+1 && o.X <= x+w+1 && y <= o.Y+o.H+1 && o.Y <= y+h+1 {
				ok = false
				break
			}
		}
		if ok {
			rooms = append(rooms, nr)
		}
	}
	// von links nach rechts ordnen: Eingang links, Herr rechts
	slices.SortStableFunc(rooms, func(a, b Room) int { return a.X - b.X })
	set := func(x, y int, t Tile) {
		if x > 0 && y > 0 && x < W-1 && y < H-1 {
			cells[y*W+x] = t
		}
	}
	for _, rm := range rooms {
		for y := rm.Y; y < rm.Y+rm.H; y++ {
			for x := rm.X; x < rm.X+rm.W; x++ {
				set(x, y, Floor)
			}
		}
	}
	for k := 1; k < len(rooms); k++ {
		a, b := rooms[k-1].Center(), rooms[k].Center()
		if pick(r, 2) == 0 {
			a, b = b, a
		}
		for x := min(a.X, b.X); x <= max(a.X, b.X); x++ {
			set(x, a.Y, Floor)
		}
		for y := min(a.Y, b.Y); y <= max(a.Y, b.Y); y++ {
			set(b.X, y, Floor)
		}
	}
	for range 6 {
		rm := rooms[pick(r, len(rooms))]
		set(rm.X+pick(r, rm.W), rm.Y+pick(r, rm.H), Bones)
	}
	return cells, rooms
}
