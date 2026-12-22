package view

import (
	"math"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Maus: sshTermy macht Kartenzeilen und Knöpfe anklickbar. Die Ansicht
// selbst kennt keine Maus; sie meldet nur, welche Felder wo stehen
// (Options.Cell), und MarkChips findet die Knöpfe im fertigen Bild.

// Grid: Kartenausschnitt für Mausklicks.
type Grid struct {
	Plane  string // welt, gruft, ort, kampf (wie game.Plane), uebersicht, ziele
	X0, Y0 int    // Feld oben links
	CW, CH int    // Zeichen je Feld (Breite, Höhe)
	// Übersicht: Felder je halbem Zeichen und Rand (ein Zeichen = 1×2)
	Scale  float64
	OX, OY int
}

// WorldAt: Feld der Welt unter Spalte dx, Zeile r der Übersicht.
func (gr Grid) WorldAt(dx, r int) (int, int) {
	return gr.X0 + int(math.Floor(float64(dx-gr.OX)*gr.Scale)), gr.Y0 + int(math.Floor(float64(r*2+1-gr.OY)*gr.Scale))
}

// NoTab: die Zeile gehört zum offenen Reiter.
const NoTab = -1

// pick: Text anklickbar machen (ohne Maus unverändert).
func (o Options) pick(s string, tab, i int) string {
	if o.Pick == nil {
		return s
	}
	return o.Pick(s, tab, i)
}

// tab: Reiter tab anklickbar machen.
func (o Options) tab(s string, tab int) string { return o.pick(s, tab, -1) }

// press: Text drückt beim Klick key.
func (o Options) press(s, key string) string {
	if o.Press == nil {
		return s
	}
	return o.Press(s, key)
}

// cell: Kartenzeile r anklickbar machen (ohne Maus unverändert).
func (o Options) cell(row string, gr Grid, r int) string {
	if o.Cell == nil {
		return row
	}
	return o.Cell(row, gr, r)
}

func (o Options) cells(rows []string, gr Grid) []string {
	if o.Cell == nil {
		return rows
	}
	for r := range rows {
		rows[r] = o.cell(rows[r], gr, r)
	}
	return rows
}

// MarkChips: Knöpfe (Tasten im Text, Farbe wie st.key) im fertigen Bild
// finden und mit mark umschließen; label ist die Taste ohne Polster.
// Pfeilpaare („↑↓“) werden einzeln anklickbar.
func MarkChips(img string, p Palette, mark func(s, label string) string) string {
	bg, fg := toRGB(p.Surface), toRGB(p.Accent)
	lines := strings.Split(img, "\n")
	for i, l := range lines {
		lines[i] = markChipLine(l, bg, fg, mark)
	}
	return strings.Join(lines, "\n")
}

type sgrState struct {
	bold           bool
	fg, bg         rgb
	hasFg, hasBg   bool
	chipFg, chipBg rgb
}

func (s *sgrState) apply(params string) {
	ps := strings.Split(params, ";")
	if params == "" {
		ps = []string{"0"}
	}
	for i := 0; i < len(ps); i++ {
		switch ps[i] {
		case "0", "":
			s.bold, s.hasFg, s.hasBg = false, false, false
		case "1":
			s.bold = true
		case "22":
			s.bold = false
		case "39":
			s.hasFg = false
		case "49":
			s.hasBg = false
		case "38", "48":
			if i+4 < len(ps) && ps[i+1] == "2" {
				r, _ := strconv.Atoi(ps[i+2])
				g, _ := strconv.Atoi(ps[i+3])
				b, _ := strconv.Atoi(ps[i+4])
				c := rgb{uint8(r), uint8(g), uint8(b)}
				if ps[i] == "38" {
					s.fg, s.hasFg = c, true
				} else {
					s.bg, s.hasBg = c, true
				}
				i += 4
			} else if i+2 < len(ps) && ps[i+1] == "5" {
				i += 2
				if ps[i-2] == "38" {
					s.hasFg = false
				} else {
					s.hasBg = false
				}
			}
		}
	}
}

func (s *sgrState) chip() bool {
	return s.bold && s.hasFg && s.hasBg && s.fg == s.chipFg && s.bg == s.chipBg
}

func markChipLine(line string, bg, fg rgb, mark func(s, label string) string) string {
	if !strings.Contains(line, "\x1b[") {
		return line
	}
	st := sgrState{chipFg: fg, chipBg: bg}
	var out, run strings.Builder
	var label strings.Builder
	in := false
	flush := func() {
		if !in {
			return
		}
		in = false
		out.WriteString(markRun(run.String(), strings.TrimSpace(label.String()), mark))
		run.Reset()
		label.Reset()
	}
	state := byte(0)
	s := line
	for len(s) > 0 {
		seq, width, n, ns := ansi.DecodeSequence(s, state, nil)
		state = ns
		if n <= 0 {
			break
		}
		s = s[n:]
		if width == 0 && strings.HasPrefix(seq, "\x1b[") && strings.HasSuffix(seq, "m") {
			st.apply(seq[2 : len(seq)-1])
			if in && !st.chip() {
				flush()
			}
			if in {
				run.WriteString(seq)
			} else {
				out.WriteString(seq)
			}
			continue
		}
		if width > 0 && st.chip() {
			in = true
			run.WriteString(seq)
			label.WriteString(seq)
			continue
		}
		flush()
		out.WriteString(seq)
	}
	flush()
	return out.String()
}

// markRun: Knopf umschließen; Pfeilpaare einzeln.
func markRun(run, label string, mark func(s, label string) string) string {
	if label == "" {
		return run
	}
	if label != "↑↓" && label != "←→" {
		return mark(run, label)
	}
	var b strings.Builder
	for _, r := range run {
		if strings.ContainsRune(label, r) {
			b.WriteString(mark(string(r), string(r)))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// MarkPixels: Pixelbilder (Halbblöcke ▀▄) im fertigen Bild finden und mit
// mark umschließen, je Zeile und zusammenhängendem Stück.
func MarkPixels(img string, mark func(s string) string) string {
	lines := strings.Split(img, "\n")
	for i, l := range lines {
		if !strings.ContainsAny(l, "▀▄") {
			continue
		}
		var out, run strings.Builder
		in := false
		state := byte(0)
		s := l
		for len(s) > 0 {
			seq, width, n, ns := ansi.DecodeSequence(s, state, nil)
			state = ns
			if n <= 0 {
				break
			}
			s = s[n:]
			switch {
			case width == 0:
				if in {
					run.WriteString(seq)
				} else {
					out.WriteString(seq)
				}
			case seq == "▀" || seq == "▄":
				in = true
				run.WriteString(seq)
			default:
				if in {
					out.WriteString(mark(run.String()))
					run.Reset()
					in = false
				}
				out.WriteString(seq)
			}
		}
		if in {
			out.WriteString(mark(run.String()))
		}
		lines[i] = out.String()
	}
	return strings.Join(lines, "\n")
}
