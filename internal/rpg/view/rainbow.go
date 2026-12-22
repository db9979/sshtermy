package view

import (
	"math"
	"strings"
	"unicode"

	"charm.land/lipgloss/v2"
)

// Regenbogenschrift für mythische Gegenstände (Dominik 2026-12-22: „jeder
// Buchstabe eine andere Farbe“). Jede Farbe bleibt auf dem Grund lesbar,
// auch in hellen Themes.

// hue: kräftige Farbe zum Winkel a (0 … 1).
func hue(a float64) rgb {
	f := func(n float64) uint8 {
		k := math.Mod(n+a*12, 12)
		return uint8(255 * (0.66 - 0.34*max(-1, min(k-3, 9-k, 1))))
	}
	return rgb{f(0), f(8), f(4)}
}

func lumin(c rgb) float64 {
	f := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*f(c.r) + 0.7152*f(c.g) + 0.0722*f(c.b)
}

func contrast(a, b rgb) float64 {
	x, y := lumin(a), lumin(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

// legible: c so weit aufgehellt bzw. abgedunkelt, bis es auf bg lesbar ist.
func legible(c, bg rgb) rgb {
	to := rgb{255, 255, 255}
	if lumin(bg) > 0.18 {
		to = rgb{}
	}
	for i := 0; i < 12 && contrast(c, bg) < 4.5; i++ {
		c = c.mix(to, 0.12)
	}
	return c
}

// rainbow: jeder Buchstabe eine andere Farbe, ein Umlauf auf 14 Zeichen.
func rainbow(s string, bg rgb) string {
	var b strings.Builder
	i := 0
	for _, r := range s {
		if unicode.IsSpace(r) {
			b.WriteRune(r)
			continue
		}
		c := legible(hue(float64(i%14)/14), bg)
		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(c.hex())).Bold(true).Render(string(r)))
		i++
	}
	return b.String()
}
