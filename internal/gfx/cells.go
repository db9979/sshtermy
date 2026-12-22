package gfx

import "strings"

// ScenePlate: Platzhalterzeilen für eine Szene auf Platz n. Die Vordergrund-
// farbe ist Weiß; dunkelt die Oberfläche den Hintergrund ab, dunkelt das
// Fenster die Szene im selben Maß.
func ScenePlate(n, cols, rows int, marks []rune) []string {
	out := make([]string, max(0, rows))
	for r := range out {
		var b strings.Builder
		b.WriteString("\x1b[38;2;255;255;255m")
		for c := range cols {
			b.WriteString(SceneCell(n, r, c, marks))
		}
		b.WriteString("\x1b[m")
		out[r] = b.String()
	}
	return out
}
