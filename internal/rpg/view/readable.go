package view

import (
	"fmt"
	"image/color"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var fgRun = regexp.MustCompile(`\x1b\[([0-9;:]*)m([^\x1b]*)`)
var fgRGB = regexp.MustCompile(`(^|;)38;2;(\d+);(\d+);(\d+)`)

// Readable: Auf hellen Farbschemas dunkeln feste Spielfarben (Gefahr, Güte,
// Element) nach, bis der Text lesbar ist. Bilder und Flächen mit eigenem
// Grund bleiben, wie sie sind.
func Readable(s string, bg color.Color) string {
	b := toRGB(bg)
	if contrast(b, rgb{}) < contrast(b, rgb{255, 255, 255}) { // dunkler Grund
		return s
	}
	return fgRun.ReplaceAllStringFunc(s, func(run string) string {
		m := fgRun.FindStringSubmatch(run)
		if strings.Contains(m[1], "48;") || !strings.ContainsFunc(m[2], func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
			return run
		}
		return "\x1b[" + fgRGB.ReplaceAllStringFunc(m[1], func(p string) string {
			q := fgRGB.FindStringSubmatch(p)
			var v [3]uint8
			for i := range v {
				n, _ := strconv.Atoi(q[2+i])
				v[i] = uint8(min(n, 255))
			}
			c := rgb{v[0], v[1], v[2]}
			if contrast(c, b) >= 4.5 {
				return p
			}
			c = legible(c, b)
			return fmt.Sprintf("%s38;2;%d;%d;%d", q[1], c.r, c.g, c.b)
		}) + "m" + m[2]
	})
}
