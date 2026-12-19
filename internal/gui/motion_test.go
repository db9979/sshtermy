package gui

import (
	"fmt"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/gfx"
)

func lines(from, n, w int) []string {
	out := make([]string, n)
	for i := range out {
		s := fmt.Sprintf("Zeile %03d", from+i)
		for len([]rune(s)) < w {
			s += " "
		}
		out[i] = s
	}
	return out
}

func TestScrollShift(t *testing.T) {
	const w, h = 20, 10
	full := gfx.Rect{W: w, H: h}
	old, _, _ := grid(lines(10, h, w)...)
	up, _, _ := grid(lines(7, h, w)...)    // Mausrad hoch: 3 ältere Zeilen oben
	down, _, _ := grid(lines(13, h, w)...) // Mausrad runter
	if k := scrollShift(old, up, w, h, full); k != 3 {
		t.Fatalf("hoch: %d, want 3", k)
	}
	if k := scrollShift(old, down, w, h, full); k != -3 {
		t.Fatalf("runter: %d, want -3", k)
	}
	if k := scrollShift(old, old, w, h, full); k != 0 {
		t.Fatalf("gleich: %d", k)
	}
	other, _, _ := grid(lines(500, h, w)...)
	for i := range other {
		other[i].Content = "x"
	}
	if k := scrollShift(old, other, w, h, full); k != 0 {
		t.Fatalf("neuer Inhalt: %d", k)
	}
}

func TestMotionProgress(t *testing.T) {
	m := motionAnim{kind: animPop, start: time.Now().Add(-time.Second), dur: 100 * time.Millisecond}
	if p, run := m.progress(time.Now()); run || p != 1 {
		t.Fatalf("abgelaufen: %v %v", p, run)
	}
	m.start = time.Now()
	if p, run := m.progress(m.start.Add(50 * time.Millisecond)); !run || p <= 0.5 || p >= 1 {
		t.Fatalf("Mitte: %v %v", p, run)
	}
	if ease(0) != 0 || ease(1) != 1 {
		t.Fatal("ease Ränder")
	}
}
