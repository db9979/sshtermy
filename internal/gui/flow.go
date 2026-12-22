package gui

// Satzfluss vor Tasten-Knöpfen: Inter ist schmaler als das Zellraster.
// Steht hinter einem Inter-Text gleich ein Knopf („… zu bestätigen (p,
// dann o)“), stünde der Knopf an seiner Zelle, also um die gesparte Breite
// hinter dem Text – mitten im Satz ein Loch von mehreren Zeichen. Darum
// rückt der Rest des Satzes (Knopf, Text, weitere Knöpfe) um diese Breite
// nach links, bis zur nächsten Lücke aus zwei Leerzeichen oder einem Rahmen.
// Spalten (Tabellen, Tastenlisten) trennen zwei Leerzeichen und bleiben,
// wie sie sind. Hintergründe der Zellen rücken nicht mit (der Grund ist im
// Satz einheitlich), wohl aber Schrift, Inter-Text und Knöpfe.

import (
	uv "github.com/charmbracelet/ultraviolet"
)

// maxFlowChip: breiter ist ein Fleck kein Tasten-Knopf mehr.
const maxFlowChip = 16

// flowShift: je Zelle, um wie viele Pixel sie nach links rückt; nil, wenn
// nichts rückt. runs müssen nach Zeile und Spalte sortiert sein (findProse).
func flowShift(sh *shapes, runs []proseRun, cells []uv.Cell, cw, ch int, cellW float64) []float64 {
	if sh == nil || len(runs) == 0 || len(sh.blocks) == 0 {
		return nil
	}
	// Knöpfe: einzeilige, schmale, beidseitig runde Flecken, nach Anfangszelle
	chips := map[int]bgBlock{}
	for _, b := range sh.blocks {
		if b.y0 == b.y1 && b.roundL && b.roundR && b.x1-b.x0+1 <= maxFlowChip {
			chips[b.y0*cw+b.x0] = b
		}
	}
	if len(chips) == 0 {
		return nil
	}
	var off []float64
	row, acc, end := -1, 0.0, -1
	for _, r := range runs {
		if r.y != row {
			row, acc, end = r.y, 0, -1
		}
		if r.x0 >= end {
			acc = 0 // neuer Satz: nichts rückt mehr
		}
		if r.adv <= 0 {
			continue
		}
		slack := float64(r.x1-r.x0+1)*cellW - r.adv
		if slack < cellW/4 {
			continue
		}
		var b bgBlock
		found := false
		for gap := 1; gap <= 2 && !found; gap++ {
			x := r.x1 + gap
			if x >= cw {
				break
			}
			if gap == 2 && cellRune(&cells[r.y*cw+r.x1+1]) != ' ' {
				break
			}
			b, found = chips[r.y*cw+x]
		}
		if !found {
			continue
		}
		acc += slack
		end = flowEnd(sh, cells, cw, r.y, b.x1+1)
		if off == nil {
			off = make([]float64, cw*ch)
		}
		for x := b.x0; x < end; x++ {
			off[r.y*cw+x] = acc
		}
	}
	return off
}

// flowEnd: erste Zelle ab x, die nicht mehr zum Satz gehört (zwei
// Leerzeichen ohne Fleck, Rahmen, Zeilenende).
func flowEnd(sh *shapes, cells []uv.Cell, cw, y, x int) int {
	free := func(x int) bool {
		return cellRune(&cells[y*cw+x]) == ' ' && sh.flag[y*cw+x]&skipBg == 0
	}
	for ; x < cw; x++ {
		if sh.flag[y*cw+x]&skipBorder != 0 {
			return x
		}
		if free(x) && (x+1 >= cw || free(x+1)) {
			return x
		}
	}
	return cw
}

// shiftAt: Verschiebung der Zelle (0 ohne Satzfluss).
func (w *window) shiftAt(x, y, cw int) float64 {
	if w.xoff == nil || cw != w.xoffCW {
		return 0
	}
	i := y*cw + x
	if i < 0 || i >= len(w.xoff) {
		return 0
	}
	return w.xoff[i]
}
