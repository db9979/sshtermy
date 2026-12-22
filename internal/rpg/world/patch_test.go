package world

import (
	"context"
	"testing"
)

// TestPatch: übermalte Felder überstehen Speichern und Laden, der Rest der
// Welt bleibt gleich.
func TestPatch(t *testing.T) {
	w, err := Generate(context.Background(), 7, Small)
	if err != nil {
		t.Fatal(err)
	}
	plain, _ := Restore(7, Gen, Small, w.Places, w.Start)
	for x := 40; x < 90; x++ {
		w.Draw(x, 50, Mount)
		w.Draw(x, 51, Deep)
	}
	w.Draw(-1, 5, Forest)
	w.Draw(5, w.H, Forest)
	r, _ := Restore(7, Gen, Small, w.Places, w.Start)
	if err := r.SetPatch(w.Patch()); err != nil {
		t.Fatal(err)
	}
	for y := range w.H {
		for x := range w.W {
			if w.At(x, y) != r.At(x, y) {
				t.Fatalf("Feld %d,%d: %v statt %v", x, y, r.At(x, y), w.At(x, y))
			}
			if in := x >= 40 && x < 90 && (y == 50 || y == 51); !in && w.At(x, y) != plain.At(x, y) {
				t.Fatalf("Feld %d,%d hat sich mitverändert", x, y)
			}
		}
	}
	for x := 40; x < 90; x++ { // zurückmalen: nichts bleibt übrig
		w.Draw(x, 50, plain.At(x, 50).Biome)
		w.Draw(x, 51, plain.At(x, 51).Biome)
	}
	if w.Drawn() != 0 || w.Patch() != nil {
		t.Fatalf("%d Felder übrig", w.Drawn())
	}
}

// FuzzPatch: fremde Daten bringen nichts zum Absturz und malen nie über den
// Rand hinaus.
func FuzzPatch(f *testing.F) {
	f.Add([]byte{0, 1, 3})
	f.Add([]byte{255, 255, 255, 255, 255, 255, 255, 255, 255, 1, 1, 3})
	f.Fuzz(func(t *testing.T, data []byte) {
		w, _ := newWorld(1, Gen, Small)
		if w.SetPatch(data) != nil {
			if w.Drawn() != 0 {
				t.Fatal("trotz Fehler übermalt")
			}
			return
		}
		for k, b := range w.patch {
			if k < 0 || k >= w.W*w.H || b >= NumBiomes {
				t.Fatal("außerhalb der Welt")
			}
		}
	})
}

// TestSectorCells: sektorweise gerechnete Felder gleichen den einzeln gerechneten.
func TestSectorCells(t *testing.T) {
	w, err := newWorld(4711, Gen, Small)
	if err != nil {
		t.Fatal(err)
	}
	for y := range w.H {
		for x := range w.W {
			if a, b := w.At(x, y), w.compute(x, y); a != b {
				t.Fatalf("%d/%d: %+v statt %+v", x, y, a, b)
			}
		}
	}
}
