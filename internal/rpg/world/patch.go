package world

import (
	"context"
	"encoding/binary"
	"errors"
	"math/rand/v2"
	"slices"
)

// Übermalte Felder: Im Welt-Editor entsteht eine Welt aus einem Seed, danach
// malt man Gelände darüber. Gemerkt werden nur die übermalten Felder.

// ErrPatch: übermaltes Gelände ist nicht lesbar.
var ErrPatch = errors.New("world: übermaltes Gelände ist beschädigt")

// midElev: Höhe eines übermalten Feldes, Mitte der Spanne seines Geländes.
var midElev = [NumBiomes]uint8{Deep: 60, Water: 101, Sand: 113, Plain: 135, Steppe: 135, Forest: 140, Swamp: 124, Hill: 168, Mount: 190, Snow: 220}

// Draw malt ein Feld in ein Gelände. Außerhalb der Welt geschieht nichts.
func (w *World) Draw(x, y int, b Biome) {
	if !w.In(x, y) || b >= NumBiomes || w.At(x, y).Biome == b {
		return
	}
	i := y*w.W + x
	if e, m := w.raw(x, y); biomeOf(e, m) == b {
		delete(w.patch, i) // wieder wie erzeugt
	} else {
		if w.patch == nil {
			w.patch = map[int]Biome{}
		}
		w.patch[i] = b
	}
	w.cache[(y/secSize)*1024+x/secSize][(y%secSize)*secSize+x%secSize] = w.compute(x, y) // At hat den Sektor geladen
}

// Drawn: Zahl der übermalten Felder.
func (w *World) Drawn() int { return len(w.patch) }

// Patch: übermalte Felder als Läufe (Abstand, Länge, Gelände), nil = keine.
func (w *World) Patch() []byte {
	if len(w.patch) == 0 {
		return nil
	}
	keys := make([]int, 0, len(w.patch))
	for k := range w.patch {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var out []byte
	end := 0
	for i := 0; i < len(keys); {
		b, n := w.patch[keys[i]], 1
		for i+n < len(keys) && keys[i+n] == keys[i]+n && w.patch[keys[i+n]] == b {
			n++
		}
		out = binary.AppendUvarint(out, uint64(keys[i]-end))
		out = binary.AppendUvarint(out, uint64(n))
		out = append(out, byte(b))
		end = keys[i] + n
		i += n
	}
	return out
}

// SetPatch ersetzt alle übermalten Felder. Die Daten können von anderen
// stammen: alles wird geprüft, bei einem Fehler bleibt die Welt, wie sie war.
func (w *World) SetPatch(data []byte) error {
	patch := map[int]Biome{}
	pos, total := uint64(0), uint64(w.W*w.H)
	for len(data) > 0 {
		gap, a := binary.Uvarint(data)
		if a <= 0 {
			return ErrPatch
		}
		n, b := binary.Uvarint(data[a:])
		if b <= 0 || len(data) <= a+b {
			return ErrPatch
		}
		biome := Biome(data[a+b])
		if gap > total || n == 0 || n > total || pos+gap+n > total || biome >= NumBiomes {
			return ErrPatch
		}
		pos += gap
		for range n {
			patch[int(pos)] = biome
			pos++
		}
		data = data[a+b+1:]
	}
	w.patch, w.cache = patch, map[int]*sector{}
	return nil
}

// Kinds: alle Arten von Orten.
var Kinds = []PlaceKind{Village, Town, Ruin, Tower, Shrine}

// ValidKind: bekannte Art?
func ValidKind(k PlaceKind) bool { return slices.Contains(Kinds, k) }

// Reach: von einem Feld aus zu Fuß erreichbare Felder.
func (w *World) Reach(ctx context.Context, from Point) ([]bool, error) {
	seen := make([]bool, w.W*w.H)
	if !Passable(w.At(from.X, from.Y).Biome) {
		return seen, nil
	}
	queue := []int{from.Y*w.W + from.X}
	seen[queue[0]] = true
	for n := 0; len(queue) > 0; n++ {
		if n%4096 == 0 && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		c := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		x, y := c%w.W, c/w.W
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := x+d[0], y+d[1]
			if j := ny*w.W + nx; w.In(nx, ny) && !seen[j] && Passable(w.At(nx, ny).Biome) {
				seen[j] = true
				queue = append(queue, j)
			}
		}
	}
	return seen, nil
}

// FreeName: Name für einen neuen Ort, den es in dieser Welt noch nicht gibt.
func (w *World) FreeName(kind PlaceKind) string {
	used := map[string]bool{}
	for _, p := range w.Places {
		used[p.Name] = true
	}
	r := rand.NewPCG(w.Seed, uint64(len(w.Places))*0x9e37+uint64(len(used)))
	for range 20 {
		if n := placeName(r, kind, used); n != "" {
			return n
		}
	}
	return string(kind)
}

// Key: Gelände als festes Wort, wie es in den Daten der Gegner steht.
func (b Biome) Key() string {
	return [...]string{"tief", "wasser", "sand", "wiese", "heide", "wald", "moor", "huegel", "fels", "schnee"}[b]
}
