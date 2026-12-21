package world

import (
	"math/rand/v2"
	"strings"
)

// PlaceKind: Art eines Ortes.
type PlaceKind string

const (
	Village PlaceKind = "dorf"
	Town    PlaceKind = "stadt"
	Ruin    PlaceKind = "ruine"
	Tower   PlaceKind = "turm"
	Shrine  PlaceKind = "schrein"
)

// Place: benannter Ort. Namen sind in beiden Sprachen gleich.
type Place struct {
	Name string    `json:"name"`
	Kind PlaceKind `json:"kind"`
	X    int       `json:"x"`
	Y    int       `json:"y"`
}

// Silben für Ortsnamen: deutsch klingend, ohne Umlaute am Wortanfang
// (bleiben in beiden Sprachen gleich).
var (
	namePre = []string{
		"Moor", "Grau", "Salz", "Kessel", "Eschen", "Asch", "Vell", "Dorn", "Raben", "Wolfs", "Hag", "Birken",
		"Stein", "Nebel", "Eis", "Fahl", "Kalt", "Rot", "Schwarz", "Silber", "Tann", "Erlen", "Linden", "Brand",
		"Sturm", "Weiden", "Mühl", "Krähen", "Hollen", "Tiefen", "Kupfer", "Wacholder", "Lerchen", "Wind", "Gold",
		"Eulen", "Torf", "Schlehen", "Falken", "Nessel",
	}
	nameSuf = map[PlaceKind][]string{
		Village: {"hain", "rod", "dorf", "au", "bach", "feld", "heim", "ing", "furt", "stett", "wang", "brück", "kamp"},
		Town:    {"burg", "mark", "stadt", "hafen", "furt", "brück"},
		Ruin:    {"warte", "mauer", "fall", "statt", "graben"},
		Tower:   {"turm", "horst", "wacht", "zinne"},
		Shrine:  {"kapelle", "stein", "brunnen", "linde", "quell"},
	}
)

func placeName(r *rand.PCG, kind PlaceKind, used map[string]bool) string {
	for range 50 {
		pre := namePre[pick(r, len(namePre))]
		suf := nameSuf[kind][pick(r, len(nameSuf[kind]))]
		if strings.HasSuffix(strings.ToLower(pre), suf[:1]) {
			continue // „Moor“ + „rod“ liest sich holprig
		}
		n := pre + suf
		if !used[n] {
			used[n] = true
			return n
		}
	}
	return ""
}

// placeAll verteilt Orte auf der Hauptlandmasse und wählt den Start.
// Zufall nur aus dem Seed: gleiche Welt, gleiche Orte.
func (w *World) placeAll(comp []bool) {
	r := rand.NewPCG(w.Seed, uint64(w.Gen)*0x5eed)
	area := w.W * w.H
	want := []struct {
		kind PlaceKind
		n    int
	}{
		{Town, max(2, area/14000)},
		{Village, max(6, area/2600)},
		{Ruin, max(3, area/5200)},
		{Tower, max(2, area/9000)},
		{Shrine, max(2, area/7500)},
	}
	used := map[string]bool{}
	ok := func(x, y int) bool {
		if !w.In(x, y) || !comp[y*w.W+x] {
			return false
		}
		switch w.At(x, y).Biome {
		case Mount, Sand:
			return false
		}
		for _, p := range w.Places {
			dx, dy := p.X-x, p.Y-y
			if dx*dx+dy*dy*4 < 12*12 { // Felder sind doppelt so hoch wie breit
				return false
			}
		}
		return true
	}
	for _, k := range want {
		for i, tries := 0, 0; i < k.n && tries < k.n*200; tries++ {
			x, y := pick(r, w.W), pick(r, w.H)
			if !ok(x, y) {
				continue
			}
			name := placeName(r, k.kind, used)
			if name == "" {
				break
			}
			w.Places = append(w.Places, Place{Name: name, Kind: k.kind, X: x, Y: y})
			i++
		}
	}
	// Start: das Dorf am nächsten zur Mitte (sonst irgendein Feld der Landmasse)
	cx, cy := w.W/2, w.H/2
	best := -1
	for i, p := range w.Places {
		if p.Kind != Village {
			continue
		}
		if best < 0 || dist2(p.X-cx, p.Y-cy) < dist2(w.Places[best].X-cx, w.Places[best].Y-cy) {
			best = i
		}
	}
	if best >= 0 {
		w.Start = Point{w.Places[best].X, w.Places[best].Y}
		return
	}
	for i, in := range comp {
		if in {
			w.Start = Point{i % w.W, i / w.W}
			return
		}
	}
	w.Start = Point{cx, cy}
}

// pick: Zahl 0 … n-1. Nur PCG.Uint64 (festgelegter Algorithmus), keine
// Hilfen wie IntN, deren Ausgabe sich mit einer Go-Version ändern dürfte.
func pick(r *rand.PCG, n int) int { return int(r.Uint64() % uint64(n)) }

func dist2(dx, dy int) int { return dx*dx + dy*dy*4 }

// PlaceAt: Ort auf dem Feld (oder -1).
func (w *World) PlaceAt(x, y int) int {
	for i, p := range w.Places {
		if p.X == x && p.Y == y {
			return i
		}
	}
	return -1
}

// Nearest: nächster Ort und sein Abstand in Feldern.
func (w *World) Nearest(x, y int) (int, int) {
	best, bd := -1, 0
	for i, p := range w.Places {
		if d := dist2(p.X-x, p.Y-y); best < 0 || d < bd {
			best, bd = i, d
		}
	}
	return best, isqrt(bd)
}

func isqrt(n int) int {
	r := 0
	for (r+1)*(r+1) <= n {
		r++
	}
	return r
}
