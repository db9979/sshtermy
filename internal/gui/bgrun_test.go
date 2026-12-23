//go:build windows || darwin || linux

package gui

import (
	"image/color"
	"testing"
)

// Gleiche Gründe nebeneinander werden ein Rechteck; Farbwechsel, Lücke und
// neue Zeile beginnen ein neues.
func TestBgRunMerges(t *testing.T) {
	type rc struct {
		x, y, n int
		c       color.RGBA
	}
	var got []rc
	r := bgRun{emit: func(x, y, n int, c color.RGBA) { got = append(got, rc{x, y, n, c}) }}
	a, b := color.RGBA{1, 2, 3, 255}, color.RGBA{9, 9, 9, 255}
	for x := 0; x < 100; x++ {
		r.add(x, 0, 1, a)
	}
	r.add(100, 0, 2, a) // breites Zeichen
	r.add(102, 0, 1, b)
	r.add(104, 0, 1, b) // Lücke bei 103
	r.add(0, 1, 1, b)   // neue Zeile
	r.flush()
	r.flush() // doppelt: nichts mehr
	want := []rc{{0, 0, 102, a}, {102, 0, 1, b}, {104, 0, 1, b}, {0, 1, 1, b}}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Rechteck %d: got %v, want %v", i, got[i], want[i])
		}
	}
}
