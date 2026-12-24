package view

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/rpg/world"
)

// rgb: Farbe als drei Bytes. Die Karte schreibt ihre Farben selbst als
// SGR-Folgen: tausende Felder je Bild über lipgloss wären zu langsam.
type rgb struct{ r, g, b uint8 }

func hexc(s string) rgb {
	var c rgb
	_, _ = fmt.Sscanf(s, "#%02x%02x%02x", &c.r, &c.g, &c.b)
	return c
}

func (c rgb) hex() string { return fmt.Sprintf("#%02x%02x%02x", c.r, c.g, c.b) }

// fg: Zeichen in dieser Farbe auf dem dunklen Schildgrund der Karte, so
// sieht die Legende aus wie die Karte und bleibt auch in hellen Themes lesbar.
func (c rgb) fg() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(c.hex())).Background(lipgloss.Color(labelBg.hex())).Bold(true)
}

func (c rgb) mix(o rgb, t float64) rgb {
	t = min(max(t, 0), 1)
	f := func(a, b uint8) uint8 { return uint8(float64(a) + (float64(b)-float64(a))*t + 0.5) }
	return rgb{f(c.r, o.r), f(c.g, o.g), f(c.b, o.b)}
}

func (c rgb) scale(f float64) rgb {
	s := func(a uint8) uint8 { return uint8(min(max(float64(a)*f+0.5, 0), 255)) }
	return rgb{s(c.r), s(c.g), s(c.b)}
}

// Geländefarben: dunkel und hell je Art, dazu Zeichen als Textur. Die Art
// steht nie nur in der Farbe: jedes Gelände hat eigene Zeichen, und die
// Legende sowie „Hier“ nennen es mit Namen.
type biomeLook struct {
	lo, hi  rgb
	glyphs  []rune
	fg      rgb
	density uint8 // Anteil der Felder mit Zeichen (von 255)
}

var looks = [world.NumBiomes]biomeLook{
	world.Deep:   {hexc("#14243f"), hexc("#1b2f52"), []rune{'≈'}, hexc("#2f5288"), 30},
	world.Water:  {hexc("#1f3b63"), hexc("#2a5184"), []rune{'~'}, hexc("#5d8fc9"), 26},
	world.Sand:   {hexc("#8a7a52"), hexc("#a08e5e"), []rune{'·'}, hexc("#c8b47a"), 20},
	world.Plain:  {hexc("#3c5a2f"), hexc("#4d6d36"), []rune{'·', '"'}, hexc("#7a9a58"), 26},
	world.Steppe: {hexc("#6b6a3c"), hexc("#7c7845"), []rune{'·', ','}, hexc("#a5a060"), 30},
	world.Forest: {hexc("#1f4128"), hexc("#2a5232"), []rune{'♣', '♠'}, hexc("#5f9a55"), 190},
	world.Swamp:  {hexc("#2c3d33"), hexc("#3b4e3c"), []rune{'"', ','}, hexc("#6fa38c"), 90},
	world.Hill:   {hexc("#4c5535"), hexc("#5c6440"), []rune{'∩'}, hexc("#a09070"), 115},
	world.Mount:  {hexc("#5a5a64"), hexc("#7a7a86"), []rune{'▲'}, hexc("#c7c7d2"), 180},
	world.Snow:   {hexc("#b9c0cc"), hexc("#dfe4ea"), []rune{'▲'}, hexc("#ffffff"), 128},
}

// cellColors: Hintergrund, Zeichen und Zeichenfarbe eines Feldes.
func cellColors(c world.Cell) (bg rgb, ch rune, fg rgb) {
	l := looks[c.Biome]
	t := float64(c.Var)/255*0.5 + 0.25
	switch c.Biome {
	case world.Deep, world.Water:
		t = float64(c.Elev%64) / 64
	}
	bg = l.lo.mix(l.hi, t)
	if c.Biome != world.Deep && c.Biome != world.Water {
		bg = bg.scale(float64(c.Shade) / 100)
	}
	ch, fg = ' ', bg
	if c.Var*7%255 < l.density { // eigene Streuung, nicht dieselbe wie die Farbe
		ch, fg = l.glyphs[int(c.Var)%len(l.glyphs)], l.fg
	}
	return bg, ch, fg
}

// cellWriter: baut eine Zeile aus Feldern; gleiche Farben hintereinander
// werden nur einmal gesetzt.
type cellWriter struct {
	b      strings.Builder
	fg, bg rgb
	bold   bool
	set    bool
	n      int
}

func (w *cellWriter) put(ch rune, fg, bg rgb, bold bool) {
	if !w.set || fg != w.fg || bg != w.bg || bold != w.bold {
		b := "22"
		if bold {
			b = "1"
		}
		fmt.Fprintf(&w.b, "\x1b[%s;38;2;%d;%d;%d;48;2;%d;%d;%dm", b, fg.r, fg.g, fg.b, bg.r, bg.g, bg.b)
		w.fg, w.bg, w.bold, w.set = fg, bg, bold, true
	}
	w.b.WriteRune(ch)
	w.n++
}

func (w *cellWriter) text(s string, fg, bg rgb, bold bool) {
	for _, r := range s {
		w.put(r, fg, bg, bold)
	}
}

func (w *cellWriter) String() string {
	if !w.set {
		return w.b.String()
	}
	return w.b.String() + "\x1b[m"
}

// nightTint: nachts dunkler und bläulicher.
func nightTint(c rgb) rgb { return c.scale(0.62).mix(rgb{20, 26, 52}, 0.18) }

// fogTint: erkundet, aber nicht in Sicht: abgedunkelt Richtung Grund.
func fogTint(c, bg rgb) rgb {
	if Board() {
		return c.scale(0.16) // wird blass (ink)
	}
	return c.scale(0.45).mix(bg, 0.35)
}

// Ortszeichen und -farben.
func placeGlyph(k world.PlaceKind) rune {
	switch k {
	case world.Town:
		return '■'
	case world.Ruin:
		return 'Π'
	case world.Tower:
		return 'Ψ'
	case world.Shrine:
		return '¤'
	}
	return '⌂'
}

var (
	placeGold  = hexc("#e0c068")
	placeTown  = hexc("#ff9e64")
	placeStone = hexc("#d0d0d8")
	placeTower = hexc("#bb9af7")
	placeHoly  = hexc("#9fd8ff")
	labelBg    = hexc("#11121a")
	heroBg     = hexc("#e0c068")
	heroFg     = hexc("#1a1b26")
	graveFg    = hexc("#e8e4dc")
	trackFg    = hexc("#f7768e")
	flashBg    = hexc("#e0563a") // Aufblitzen bei einem Treffer
	dmgFg      = hexc("#ffd75f") // Schaden am Gegner
	hurtFg     = hexc("#ff7a7a") // Schaden am Helden
	missFg     = hexc("#c0c4d8")
	questFg    = hexc("#ffd75f")
)

func placeColor(k world.PlaceKind) rgb {
	switch k {
	case world.Town:
		return placeTown
	case world.Ruin:
		return placeStone
	case world.Tower:
		return placeTower
	case world.Shrine:
		return placeHoly
	}
	return placeGold
}
