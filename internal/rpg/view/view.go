// Package view zeichnet Deimelis fürs Terminal. Kein Zustand, keine Eingabe:
// Render bekommt das Spiel und die Größe und liefert genau h Zeilen mit je
// höchstens w Zellen. Information steht nie nur in der Farbe (Zeichen und
// Text tragen sie mit), und ohne Grafik (Plain) gibt es ASCII-Rahmen.
package view

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Palette: Farben aus dem Theme von sshTermy.
type Palette struct {
	Bg, Surface, Text, Muted, Accent, Gold, Danger, OK, Border color.Color
}

// Options: Darstellung.
type Options struct {
	Plain   bool // ASCII-Rahmen für Terminals ohne Rahmenzeichen
	Square  bool // eckige statt runde Ecken (Rahmenstil von sshTermy)
	English bool // Seed in englischen Wörtern
}

// Render: ganzes Spielbild.
func Render(g *game.Game, w, h int, p Palette, o Options) string {
	if w < 20 || h < 6 {
		return fit([]string{i18n.T("Fenster zu klein für Deimelis")}, w, h)
	}
	st := styles(p)
	var lines []string
	lines = append(lines, statusLine(g, w, st, o))
	if g.S.UI.Help {
		lines = append(lines, helpBox(w, h-1, st, o)...)
		return fit(lines, w, h)
	}
	logH := min(6, max(2, h-1-game.FieldH-2-1))
	mapH := h - 1 - logH - 2
	side := w - game.FieldW - 4
	fieldLines := field(g, min(game.FieldH, max(1, mapH-2)), st)
	box := frame(fieldLines, game.FieldW, i18n.T("Gerüst · Feld zum Ausprobieren"), st, o)
	if side >= 24 {
		info := frame(sideText(side-4, st), side-4, i18n.T("Was als Nächstes kommt"), st, o)
		box = joinH(box, info, 1)
	}
	lines = append(lines, box...)
	lines = append(lines, frame(logLines(g, w-4, logH, st), w-4, i18n.T("Protokoll"), st, o)...)
	return fit(lines, w, h)
}

type sty struct {
	text, muted, accent, gold, danger, ok, border, bar lipgloss.Style
}

func styles(p Palette) sty {
	n := lipgloss.NewStyle()
	return sty{
		text: n.Foreground(p.Text), muted: n.Foreground(p.Muted), accent: n.Foreground(p.Accent).Bold(true),
		gold: n.Foreground(p.Gold).Bold(true), danger: n.Foreground(p.Danger).Bold(true), ok: n.Foreground(p.OK),
		border: n.Foreground(p.Border), bar: n.Background(p.Surface).Foreground(p.Text),
	}
}

func modeLabel(m game.Mode) string {
	switch m {
	case game.Lenient:
		return i18n.T("◎ Nachsichtig")
	case game.Iron:
		return i18n.T("■ EISEN")
	}
	return i18n.T("◉ Normal")
}

func playTime(sec int64) string {
	return fmt.Sprintf("%d:%02d", sec/3600, sec/60%60)
}

func statusLine(g *game.Game, w int, st sty, o Options) string {
	bar := st.bar
	left := bar.Inherit(st.gold).Render(" DEIMELIS ") + bar.Render(" ")
	mode := bar.Inherit(st.ok).Render(modeLabel(g.S.Mode))
	if g.S.Mode == game.Iron {
		mode = bar.Inherit(st.danger).Render(modeLabel(g.S.Mode))
	}
	left += mode
	if g.S.Desecrated {
		left += bar.Render(" ") + bar.Inherit(st.muted).Render(i18n.T("× entweiht"))
	}
	right := fmt.Sprintf(i18n.T("Zug %d · Spielzeit %s · Seed %s "), g.S.Turn, playTime(g.S.PlaySeconds), g.S.Seed.Text(o.English))
	if lipgloss.Width(left)+len([]rune(right))+1 > w {
		right = fmt.Sprintf(i18n.T("Zug %d · %s "), g.S.Turn, playTime(g.S.PlaySeconds))
	}
	gap := max(1, w-lipgloss.Width(left)-lipgloss.Width(right))
	return ansi.Truncate(left+bar.Render(strings.Repeat(" ", gap))+bar.Inherit(st.muted).Render(right), w, "")
}

func field(g *game.Game, rows int, st sty) []string {
	// Ausschnitt um den Helden, falls weniger Zeilen Platz haben
	top := min(max(0, g.S.Pos.Y-rows/2), game.FieldH-rows)
	out := make([]string, 0, rows)
	for y := top; y < top+rows; y++ {
		var b strings.Builder
		for x := range game.FieldW {
			switch {
			case x == g.S.Pos.X && y == g.S.Pos.Y:
				b.WriteString(st.gold.Render("@"))
			case g.Stone(x, y):
				b.WriteString(st.text.Render("▲"))
			default:
				b.WriteString(st.muted.Render("·"))
			}
		}
		out = append(out, b.String())
	}
	return out
}

func sideText(w int, st sty) []string {
	items := []string{
		i18n.T("Welt aus dem Seed, Gegend und Übersicht"),
		i18n.T("Ein Held: Volk, Klasse, Hintergrund"),
		i18n.T("Tod und Vermächtnis, Hallen der Gefallenen"),
		i18n.T("Kampf in Runden mit Chancen in Prozent"),
	}
	out := []string{st.muted.Render(ansi.Truncate(i18n.T("Dies ist das Gerüst. Es folgen:"), w, "…")), ""}
	for _, it := range items {
		out = append(out, st.accent.Render("• ")+st.text.Render(ansi.Truncate(it, w-2, "…")))
	}
	out = append(out, "", st.muted.Render(ansi.Truncate(i18n.T("F10 parkt sofort, Alt+R holt zurück."), w, "…")))
	return out
}

func entryText(e game.Entry) string {
	switch e.Kind {
	case game.EvStart:
		return i18n.T("Die Welt erwacht. Irgendwo hier beginnt eine Geschichte.")
	case game.EvBump:
		return i18n.T("Ein Stein versperrt den Weg.")
	case game.EvEdge:
		return i18n.T("Weiter reicht das Gerüst noch nicht.")
	case game.EvWait:
		return i18n.T("Du wartest. Der Wind dreht.")
	}
	return "?"
}

func logLines(g *game.Game, w, h int, st sty) []string {
	n := len(g.S.Log)
	end := max(0, n-g.S.UI.LogScroll)
	from := max(0, end-h)
	var out []string
	for i := from; i < end; i++ {
		e := g.S.Log[i]
		out = append(out, st.muted.Render(fmt.Sprintf("%5d ", e.Turn))+st.text.Render(ansi.Truncate(entryText(e), max(1, w-6), "…")))
	}
	for len(out) < h {
		out = append(out, "")
	}
	return out
}

func helpBox(w, h int, st sty, o Options) []string {
	rows := [][2]string{
		{"hjkl yubn", i18n.T("gehen (auch Pfeile, Ziffernblock)")},
		{". / 5", i18n.T("einen Zug warten")},
		{"[ ]", i18n.T("im Protokoll blättern")},
		{"F1 / ?", i18n.T("diese Hilfe")},
		{"Esc", i18n.T("eine Ebene zurück, nie ins Terminal")},
		{"F10", i18n.T("parken: sofort zurück ins Terminal, alles gespeichert")},
		{"F10 F10", i18n.T("zweimal schnell: Spiel schließen und Speicher freigeben")},
		{"Alt+R", i18n.T("Deimelis öffnen oder fortsetzen")},
	}
	var lines []string
	for _, r := range rows {
		lines = append(lines, st.accent.Render(fmt.Sprintf("%-10s", r[0]))+st.text.Render(r[1]))
	}
	lines = append(lines, "", st.muted.Render(i18n.T("Gespeichert wird nach jedem Zug. Die Prüfsumme bemerkt Bearbeiten der Datei, ist aber kein Kopierschutz.")))
	return frame(lines, min(w-4, 76), i18n.T("Hilfe · Deimelis"), st, o)[:min(len(lines)+2, h)]
}

// frame: Rahmen mit Titel um Zeilen der Innenbreite iw.
func frame(lines []string, iw int, title string, st sty, o Options) []string {
	tl, tr, bl, br, hz, vt := "╭", "╮", "╰", "╯", "─", "│"
	switch {
	case o.Plain:
		tl, tr, bl, br, hz, vt = "+", "+", "+", "+", "-", "|"
	case o.Square:
		tl, tr, bl, br = "┌", "┐", "└", "┘"
	}
	t := ansi.Truncate(" "+title+" ", max(0, iw-1), "…")
	top := st.border.Render(tl+hz) + st.accent.Render(t) + st.border.Render(strings.Repeat(hz, max(0, iw+1-lipgloss.Width(t)))+tr)
	out := []string{top}
	for _, l := range lines {
		l = ansi.Truncate(l, iw, "")
		out = append(out, st.border.Render(vt+" ")+l+strings.Repeat(" ", max(0, iw-lipgloss.Width(l)))+st.border.Render(" "+vt))
	}
	return append(out, st.border.Render(bl+strings.Repeat(hz, iw+2)+br))
}

func joinH(a, b []string, gap int) []string {
	wa := 0
	for _, l := range a {
		wa = max(wa, lipgloss.Width(l))
	}
	n := max(len(a), len(b))
	out := make([]string, n)
	for i := range n {
		var l, r string
		if i < len(a) {
			l = a[i]
		}
		if i < len(b) {
			r = b[i]
		}
		out[i] = l + strings.Repeat(" ", wa-lipgloss.Width(l)+gap) + r
	}
	return out
}

// fit: genau h Zeilen, keine breiter als w.
func fit(lines []string, w, h int) string {
	out := make([]string, h)
	for i := range h {
		if i < len(lines) {
			out[i] = ansi.Truncate(lines[i], w, "")
		}
	}
	return strings.Join(out, "\n")
}
