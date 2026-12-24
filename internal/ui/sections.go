package ui

// Ein Stil für Abschnittsköpfe und Karten. Früher hatte jede Fläche ihren
// eigenen: der Manager einen fetten Titel mit Hinweis dahinter, die Palette
// „── HÄUFIG ───“, F6 „Platten · 3“. Jetzt überall: Titel in Großbuchstaben,
// feine Linie bis zum Rand, rechts der Zähler oder ein Hinweis.

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// sectionHead: „TITEL ─────────── rechts“, genau w Spalten (oder schmaler,
// wenn nicht einmal Titel und rechter Teil passen). col nil = Akzent.
func (a *App) sectionHead(title, right string, w int, col color.Color) string {
	st := a.s
	if col == nil {
		col = st.T.Accent
	}
	label := a.headLabel(title, col)
	rule := lipgloss.NewStyle().Foreground(st.T.Border)
	lw, rw := lipgloss.Width(label), lipgloss.Width(right)
	if right != "" && lw+1+rw+2 > w { // rechter Teil passt nicht: weglassen statt abschneiden
		right, rw = "", 0
	}
	gap := w - lw - 1
	if right != "" {
		gap -= rw + 1
	}
	if gap < 1 {
		return ansi.Truncate(label, w, "")
	}
	out := label + " " + rule.Render(strings.Repeat("─", gap))
	if right != "" {
		out += " " + right
	}
	return out
}

// headLabel: Titel in Großbuchstaben; ein Zusatz nach „ · “ bleibt klein
// und gedämpft („VERLAUF 24 H“ wäre laut: „VERLAUF · w: 7 Tage“).
func (a *App) headLabel(title string, col color.Color) string {
	main, rest, _ := strings.Cut(title, " · ")
	out := lipgloss.NewStyle().Foreground(col).Bold(true).Render(strings.ToUpper(main))
	if rest != "" {
		out += a.s.Muted.Render(" · " + rest)
	}
	return out
}

// sectionCount: Zähler rechts im Abschnittskopf, gedämpft.
func (a *App) sectionCount(s string) string {
	if s == "" {
		return ""
	}
	return a.s.Muted.Render(s)
}

// card: Inhalt in einem Rahmen, der Titel steht in der oberen Kante,
// rechts daneben ein Wert (z. B. „27 %“), unten optional eine Fußzeile
// (z. B. die Zeitachse). Genau w Spalten breit. warn färbt Rahmen und Titel.
func (a *App) card(title, right, body, foot string, w int, warn bool) string {
	st := a.s
	bc, tc := st.T.Border, st.T.Accent
	if warn {
		bc, tc = st.T.Warn, st.T.Warn
	}
	edge := lipgloss.NewStyle().Foreground(bc)
	top, bot := frameCorners()
	inner := max(1, w-4)

	// obere Kante: ╭─ TITEL ──── rechts ─╮
	t := a.headLabel(title, tc)
	head := edge.Render(string(top[0])+"─ ") + t + " "
	tail := edge.Render("─" + string(top[1]))
	if right != "" && lipgloss.Width(head)+lipgloss.Width(right)+lipgloss.Width(tail)+3 <= w {
		tail = " " + right + edge.Render(" ─"+string(top[1]))
	}
	fill := w - lipgloss.Width(head) - lipgloss.Width(tail)
	if fill < 0 {
		head = edge.Render(string(top[0])+"─ ") + ansi.Truncate(t, max(1, w-6), "") + " "
		tail = edge.Render(string(top[1]))
		fill = max(0, w-lipgloss.Width(head)-lipgloss.Width(tail))
	}
	var b strings.Builder
	b.WriteString(head + edge.Render(strings.Repeat("─", fill)) + tail + "\n")

	for _, l := range strings.Split(strings.TrimRight(body, "\n"), "\n") {
		lw := lipgloss.Width(l)
		if lw > inner {
			l, lw = ansi.Truncate(l, inner, ""), inner
		}
		b.WriteString(edge.Render("│") + " " + l + strings.Repeat(" ", inner-lw) + " " + edge.Render("│") + "\n")
	}

	// untere Kante, optional mit Fußzeile: ╰─ −3 min ──── jetzt ─╯
	f := ""
	if foot != "" && lipgloss.Width(foot)+5 <= w {
		f = " " + foot + " "
	}
	rest := max(0, w-2-lipgloss.Width(f)-1)
	if f == "" {
		b.WriteString(edge.Render(string(bot[0]) + strings.Repeat("─", max(0, w-2)) + string(bot[1])))
	} else {
		b.WriteString(edge.Render(string(bot[0])+"─") + f + edge.Render(strings.Repeat("─", rest)+string(bot[1])))
	}
	return b.String()
}

// cardsRow: Karten gleicher Höhe nebeneinander, eine Spalte Abstand.
func cardsRow(cards ...string) string {
	if len(cards) == 1 {
		return cards[0]
	}
	parts := make([]string, 0, 2*len(cards))
	for i, c := range cards {
		if i > 0 {
			parts = append(parts, " ")
		}
		parts = append(parts, c)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, parts...)
}
