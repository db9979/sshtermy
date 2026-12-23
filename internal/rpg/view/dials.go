package view

import (
	"fmt"
	"math"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Kleine Anzeigen: Siegelkranz, Tageslauf und Belastungswaage.

// ringAt: Punkt i von n auf einer Ellipse, oben beginnend, im Uhrzeigersinn.
func ringAt(i, n int, cx, cy, rx, ry float64) (int, int) {
	a := 2*math.Pi*float64(i)/float64(n) - math.Pi/2
	return int(math.Round(cx + rx*math.Cos(a))), int(math.Round(cy + ry*math.Sin(a)))
}

// Siegelkranz: Größe in Zeichen.
const (
	wreathW = 27
	wreathH = 13
)

var sealColors = []string{"#ff5a5f", "#ffc64a", "#7ddc6f", "#5cc8ff", "#7a8cff", "#c792ea", "#f2f4ff"}

// sealWreath: der Turm im Kranz der Siegel. Gewonnene leuchten und sind mit
// Gold verbunden; ist der Kranz voll, steht das Tor offen.
func sealWreath(have, need int, st sty) []string {
	c := newCanvas(wreathW, wreathH)
	mid, r := wreathW/2, 10.0
	dim := toRGB(st.border.GetForeground())
	gold := hexc("#e0af68")
	open := have >= need
	for s := range 180 {
		x, y := ringAt(s, 180, float64(mid), float64(wreathH-1), r, r)
		col := st.base.mix(dim, 0.6)
		if open || s*need/180 < have-1 {
			col = gold
		}
		c.set(x, y, col)
	}
	stone, dark := hexc("#6b7089"), hexc("#454a60")
	c.rect(mid-3, 8, mid+3, 17, stone)
	c.rect(mid+2, 8, mid+3, 17, dark)
	for _, x := range []int{mid - 3, mid - 1, mid + 1, mid + 3} {
		c.rect(x, 7, x, 7, stone)
	}
	gate := hexc("#1a1a24")
	if open {
		gate = hexc("#ffe08a")
	}
	c.rect(mid-1, 13, mid+1, 17, gate)
	c.set(mid, 12, gate)
	c.set(mid, 10, gate)
	for i := range need {
		x, y := ringAt(i, need, float64(mid), float64(wreathH-1), r, r)
		col, rim := hexc(sealColors[i%len(sealColors)]), gold
		if i >= have {
			col, rim = st.base, dim
		}
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				switch d := abs0(dx) + abs0(dy); {
				case d <= 1:
					c.set(x+dx, y+dy, col)
				case d == 2:
					c.set(x+dx, y+dy, rim)
				}
			}
		}
	}
	return c.rows(st.base)
}

// skyAt: Himmelsfarbe zur Stunde.
func skyAt(hour float64) rgb {
	keys := []struct {
		h float64
		c string
	}{{0, "#141a3a"}, {4.5, "#1d2350"}, {6, "#c9703a"}, {8, "#6fb4e0"}, {13, "#8fcdf2"}, {17, "#6fa8d8"}, {19.5, "#d98a3f"}, {21, "#4a2d5e"}, {22, "#141a3a"}, {24, "#141a3a"}}
	for i := 1; i < len(keys); i++ {
		if a, b := keys[i-1], keys[i]; hour <= b.h {
			return hexc(a.c).mix(hexc(b.c), (hour-a.h)/(b.h-a.h))
		}
	}
	return hexc("#141a3a")
}

// dayStrip: der Tag als Himmelsband von Mitternacht zu Mitternacht, die Sonne
// (nachts der Mond) steht bei der jetzigen Stunde.
func dayStrip(g *game.Game, w int) string {
	min := int(g.S.Minute % (24 * 60))
	now := min * w / (24 * 60)
	var cw cellWriter
	for x := range w {
		sky := skyAt((float64(x) + 0.5) * 24 / float64(w))
		ch, fg := ' ', sky
		if x == now {
			ch, fg = '●', hexc("#fff3b0")
			if g.Night() {
				ch, fg = '◐', hexc("#e6ecff")
			}
		}
		cw.put(ch, fg, sky, x == now)
	}
	return cw.String()
}

// dayLeft: „Nacht in 5 Std.“.
func dayLeft(g *game.Game) string {
	m := int(g.S.Minute % (24 * 60))
	to, text := 21*60-m, i18n.T("Nacht in %s")
	if g.Night() {
		to, text = (29*60-m)%(24*60), i18n.T("Morgen in %s")
	}
	span := fmt.Sprintf(i18n.T("%d Std."), (to+30)/60)
	if to < 60 {
		span = fmt.Sprintf(i18n.T("%d Min."), to)
	}
	return fmt.Sprintf(text, span)
}

// Belastungswaage: Größe in Zeichen.
const (
	scaleW = 26
	scaleH = 7
)

func loadStyle(h *game.Hero, st sty) (string, lipgloss.Style) {
	switch p := h.Load() * 100 / max(1, h.Carry()); {
	case p > 100:
		return i18n.T("zu schwer"), st.danger
	case p >= 75:
		return i18n.T("schwer beladen"), st.gold
	case p >= 40:
		return i18n.T("gut beladen"), st.text
	}
	return i18n.T("leicht unterwegs"), st.ok
}

// scalePic: links das Gepäck, rechts die eigene Kraft. Je mehr man trägt,
// desto tiefer hängt der Sack.
func scalePic(h *game.Hero, st sty) []string {
	if p := (Art{ID: "wg/waage", Cols: 2 * scaleH, Rows: scaleH}).lines(st.base); p != nil {
		return p // gemalt; wie schwer man trägt, zeigt der Balken darunter
	}
	c := newCanvas(scaleW, scaleH)
	ratio := float64(h.Load()) / float64(max(1, h.Carry()))
	tilt := int(math.Round(min(max((ratio-0.75)*8, -3), 3)))
	wood, iron := hexc("#a9793f"), hexc("#aeb6c8")
	mid := scaleW / 2
	c.rect(mid, 1, mid, 12, wood)
	c.rect(mid-3, 13, mid+3, 13, wood)
	c.set(mid, 0, hexc("#e0af68"))
	c.line(5, 3+tilt, mid, 3, wood, false)
	c.line(mid, 3, scaleW-5, 3-tilt, wood, false)
	_, col := loadStyle(h, st)
	pan := func(x, y int, fill rgb, big int) {
		c.set(x-2, y+1, iron)
		c.set(x+2, y+1, iron)
		c.rect(x-big, y+3-big, x+big, y+3, fill)
		c.rect(x-4, y+4, x+4, y+4, iron)
	}
	big := 1
	if ratio >= 0.4 {
		big = 2
	}
	pan(5, 3+tilt, toRGB(col.GetForeground()), big)
	pan(scaleW-5, 3-tilt, hexc("#7a86a8"), 2)
	return c.rows(st.base)
}

// loadLine: Last als Balken; sel: Gewicht des gewählten Stücks, wenn es
// schon getragen wird (heller Teil).
func loadLine(h *game.Hero, sel, w int, st sty) string {
	word, style := loadStyle(h, st)
	label := i18n.T("Last ")
	num := fmt.Sprintf(" %s/%s kg · ", kg(h.Load()), kg(h.Carry()))
	bw := min(40, max(4, w-lipgloss.Width(label+num+word)))
	n := min(bw, (h.Load()*bw+h.Carry()-1)/max(1, h.Carry()))
	gone := 0
	if sel > 0 {
		gone = min(n, max(1, sel*bw/max(1, h.Carry())))
	}
	return st.muted.Render(label) + style.Render(strings.Repeat("█", n-gone)) + st.accent.Render(strings.Repeat("▒", gone)) +
		st.border.Render(strings.Repeat("░", bw-n)) + st.text.Render(num) + style.Render(word)
}
