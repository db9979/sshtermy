package gui

import "testing"

// „9 offene Punkte zu bestätigen (p, dann o)“: hinter dem schmaleren
// Inter-Text rückt der Rest des Satzes nach links, Spalten nicht.
func TestFlowShiftAfterProse(t *testing.T) {
	cells, cw, ch := grid(
		"Punkte zu (·p·, dann ·o·)   Spalte",
		"Hilfe anzeigen  ·F1·  Ende        ",
	)
	sh := &shapes{flag: make([]uint8, cw*ch)}
	chip := func(y, x0, x1 int) {
		sh.blocks = append(sh.blocks, bgBlock{x0: x0, y0: y, x1: x1, y1: y, roundL: true, roundR: true})
		for x := x0; x <= x1; x++ {
			sh.flag[y*cw+x] |= skipBg
		}
	}
	chip(0, 11, 13) // ·p·
	chip(0, 21, 23) // ·o·
	chip(1, 16, 19) // ·F1·
	const cellW = 10.0
	runs := []proseRun{
		{y: 0, x0: 0, x1: 10, text: "Punkte zu (", adv: 90},     // 20 px gespart
		{y: 0, x0: 14, x1: 19, text: ", dann", adv: 45},         // 15 px gespart
		{y: 0, x0: 28, x1: 33, text: "Spalte", adv: 40},         // eigene Spalte
		{y: 1, x0: 0, x1: 13, text: "Hilfe anzeigen", adv: 100}, // zwei Leerzeichen: Spalte
	}
	off := flowShift(sh, runs, cells, cw, ch, cellW)
	if off == nil {
		t.Fatal("kein Satzfluss")
	}
	for x, want := range map[int]float64{10: 0, 11: 20, 14: 20, 20: 20, 21: 35, 24: 35, 25: 0, 28: 0} {
		if off[x] != want {
			t.Errorf("Zeile 0, Zelle %d: %v, erwartet %v", x, off[x], want)
		}
	}
	for x := 0; x < cw; x++ {
		if off[cw+x] != 0 {
			t.Fatalf("Zeile 1 (Spalten) rückt: Zelle %d = %v", x, off[cw+x])
		}
	}
}

// Klicks treffen den Knopf dort, wo er gemalt ist.
func TestCellAtFollowsFlow(t *testing.T) {
	w := &window{cellW: 10, cellH: 20, scale: 1, cols: 10, rows: 1, xoffCW: 10, xoff: make([]float64, 10)}
	for x := 5; x < 8; x++ {
		w.xoff[x] = 25 // Zellen 5–7 stehen 25 px weiter links
	}
	px := func(x float64) int { return int(padding + x) }
	for _, c := range []struct {
		at   float64
		want int
	}{{5, 0}, {26, 5}, {35, 6}, {50, 7}, {56, 7}, {75, 7}, {85, 8}} {
		if x, _ := w.cellAt(px(c.at), px(5)); x != c.want {
			t.Errorf("Pixel %v: Zelle %d, erwartet %d", c.at, x, c.want)
		}
	}
}
