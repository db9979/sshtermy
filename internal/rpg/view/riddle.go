package view

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Rätselpforten: links das Rätsel zum Anfassen (Tasten und Maus), rechts Bild,
// Regel und Vorrat an Versuchen.

var (
	runeGlyphs = [game.RuneKinds]string{"◆", "●", "▲", "■", "♥"}
	runeFgs    = [game.RuneKinds]rgb{hexc("#7dcfff"), hexc("#e0c068"), hexc("#9ece6a"), hexc("#ff9e64"), hexc("#f7768e")}
	stoneBg    = hexc("#3a3848")
	litBg      = hexc("#e0c068")
	stoneInk   = hexc("#1a1b26")
)

// RiddleName: Name einer Rätselart.
func RiddleName(kind string) string {
	switch kind {
	case game.RiddleRunes:
		return i18n.T("Pforte der Runen")
	case game.RiddleLights:
		return i18n.T("Pforte der neun Lichter")
	case game.RiddleStatues:
		return i18n.T("Pforte der vier Wächter")
	}
	return i18n.T("Pforte der Salzwaage")
}

func riddleRule(kind string) string {
	switch kind {
	case game.RiddleRunes:
		return i18n.T("Drei verschiedene Runen in der richtigen Folge öffnen die Pforte. ● heißt: richtige Rune am richtigen Platz. ○ heißt: richtige Rune, falscher Platz.")
	case game.RiddleLights:
		return i18n.T("Alle neun Platten müssen leuchten. Jeder Tritt schaltet die Platte und ihre Nachbarn oben, unten, links und rechts um.")
	case game.RiddleStatues:
		return i18n.T("Alle vier Statuen müssen nach Norden sehen (▲). Jeder Hebel dreht seine Statue und die nächste um ein Viertel nach rechts.")
	}
	return i18n.T("Einer der sechs Salzsteine ist schwerer. Finde ihn mit der Waage, dann lege ihn allein auf die linke Schale und setze ihn ein.")
}

func leftText(p *game.Riddle) string {
	one, many := i18n.T("Noch 1 Versuch"), i18n.T("Noch %d Versuche")
	switch p.Kind {
	case game.RiddleLights:
		one, many = i18n.T("Noch 1 Tritt"), i18n.T("Noch %d Tritte")
	case game.RiddleStatues:
		one, many = i18n.T("Noch 1 Zug"), i18n.T("Noch %d Züge")
	case game.RiddleScale:
		one, many = i18n.T("Noch 1 Wägung"), i18n.T("Noch %d Wägungen")
	}
	if p.Left == 1 {
		return one
	}
	return fmt.Sprintf(many, p.Left)
}

func cellStyle(fg, bg rgb) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(fg.hex())).Background(lipgloss.Color(bg.hex())).Bold(true)
}

// tile: Platte aus drei Zeilen, w Zeichen breit, anklickbar.
func (st sty) tile(mid string, w int, s lipgloss.Style, key string) []string {
	pad := max(0, w-lipgloss.Width(mid))
	rows := []string{strings.Repeat(" ", w), strings.Repeat(" ", pad/2) + mid + strings.Repeat(" ", pad-pad/2), strings.Repeat(" ", w)}
	for i := range rows {
		rows[i] = st.press(s.Render(rows[i]), key)
	}
	return rows
}

// rune3: Runen als farbige Zeichen.
func runeText(rs []int, st sty) string {
	var out []string
	for i := range game.RuneLen {
		if i < len(rs) {
			out = append(out, runeFgs[rs[i]].fg().Render(" "+runeGlyphs[rs[i]]+" "))
		} else {
			out = append(out, st.muted.Render(" _ "))
		}
	}
	return strings.Join(out, " ")
}

func riddleBoard(p *game.Riddle, st sty, roomy bool) []string {
	var out []string
	row := func(tiles ...[]string) {
		line := tiles[0]
		for _, t := range tiles[1:] {
			line = joinH(line, t, 1)
		}
		out = append(out, line...)
	}
	hinted := func(i int) bool { return len(p.Hints) > 0 && slices.Contains(p.Hints, i) }
	switch p.Kind {
	case game.RiddleRunes:
		var tiles [][]string
		keys := "   "
		for i, gl := range runeGlyphs {
			s := cellStyle(runeFgs[i], stoneBg)
			if slices.Contains(p.Now, i) {
				s = cellStyle(stoneBg.mix(runeFgs[i], 0.3), labelBg)
			}
			tiles = append(tiles, st.tile(gl, 6, s, strconv.Itoa(i+1)))
			keys += st.key.Render(strconv.Itoa(i+1)) + "    "
		}
		row(tiles...)
		out = append(out, strings.TrimPrefix(strings.TrimRight(keys, " "), " "), "")
		out = append(out, st.text.Render(i18n.T("Deine Folge "))+runeText(p.Now, st))
		if len(p.Hints) > 0 {
			line := st.gold.Render(i18n.T("Inschrift   "))
			for i := range game.RuneLen {
				if i < len(p.Hints) {
					line += runeFgs[p.Goal[i]].fg().Render(" "+runeGlyphs[p.Goal[i]]+" ") + " "
				} else {
					line += st.muted.Render(" ?  ")
				}
			}
			out = append(out, line)
		}
		for i, t := range p.Tried {
			out = append(out, st.muted.Render(fmt.Sprintf(i18n.T("Versuch %d   "), i+1))+runeText(t.Runes, st)+"  "+
				st.gold.Render(strings.Repeat("●", t.Full)+strings.Repeat("○", t.Half))+st.muted.Render(strings.Repeat("·", game.RuneLen-t.Full-t.Half)))
		}
	case game.RiddleLights:
		for y := range 3 {
			var tiles [][]string
			for x := range 3 {
				i := y*3 + x
				s, mid := cellStyle(hexc("#8a8478"), stoneBg), strconv.Itoa(i+1)
				if p.Now[i] == 1 {
					s = cellStyle(stoneInk, litBg)
				}
				if hinted(i) {
					mid = "▸ " + mid + " ◂"
				}
				tiles = append(tiles, st.tile(mid, 9, s, strconv.Itoa(i+1)))
			}
			row(tiles...)
			if y < 2 && roomy {
				out = append(out, "")
			}
		}
	case game.RiddleStatues:
		var tiles [][]string
		levers := ""
		for i, v := range p.Now {
			fg, bg := hexc("#c7c7d2"), stoneBg
			if v == 0 {
				fg, bg = stoneInk, hexc("#9ece6a")
			}
			tiles = append(tiles, st.tile([]string{"▲", "▸", "▼", "◂"}[v], 8, cellStyle(fg, bg), strconv.Itoa(i+1)))
			k := st.key.Render(strconv.Itoa(i + 1))
			if hinted(i) {
				k = st.gold.Render("▸") + k
			} else {
				k = " " + k
			}
			levers += "  " + k + strings.Repeat(" ", max(0, 7-lipgloss.Width(k)))
		}
		row(tiles...)
		out = append(out, strings.TrimRight(levers, " "), "")
		for i := range 4 {
			out = append(out, st.keys(st.muted, fmt.Sprintf(i18n.T("%d dreht Statue %d und %d"), i+1, i+1, (i+1)%4+1)))
		}
	case game.RiddleScale:
		var tiles [][]string
		for i, v := range p.Now {
			s := cellStyle(hexc("#e8e4da"), stoneBg)
			mid := strconv.Itoa(i+1) + " ·"
			switch v {
			case 1:
				s, mid = cellStyle(stoneInk, hexc("#7dcfff")), strconv.Itoa(i+1)+" ←"
			case 2:
				s, mid = cellStyle(stoneInk, hexc("#ff9e64")), strconv.Itoa(i+1)+" →"
			}
			tiles = append(tiles, st.tile(mid, 6, s, strconv.Itoa(i+1)))
		}
		row(tiles...)
		out = append(out, "", st.text.Render(i18n.T("Linke Schale:  "))+st.accent.Render(stoneList(p.Now, 1)),
			st.text.Render(i18n.T("Rechte Schale: "))+st.accent.Render(stoneList(p.Now, 2)))
		for _, w := range p.Weighs {
			sign := "="
			switch w.Tip {
			case -1:
				sign = ">"
			case 1:
				sign = "<"
			}
			out = append(out, st.gold.Render(fmt.Sprintf(i18n.T("Gewogen: %s %s %s"), nums(w.Left), sign, nums(w.Right)))+st.muted.Render(" "+tipText(w.Tip)))
		}
	}
	return out
}

func nums(xs []int) string {
	var s []string
	for _, x := range xs {
		s = append(s, strconv.Itoa(x+1))
	}
	return strings.Join(s, "+")
}

func stoneList(now []int, side int) string {
	var xs []int
	for i, v := range now {
		if v == side {
			xs = append(xs, i)
		}
	}
	if len(xs) == 0 {
		return i18n.T("leer")
	}
	return nums(xs)
}

func tipText(t int) string {
	switch t {
	case -1:
		return i18n.T("(links schwerer)")
	case 1:
		return i18n.T("(rechts schwerer)")
	}
	return i18n.T("(gleich schwer)")
}

// riddleKeys: Tastenzeile, nur was gerade geht.
func riddleKeys(g *game.Game, p *game.Riddle) string {
	var ks []string
	switch p.Kind {
	case game.RiddleRunes:
		if len(p.Now) == game.RuneLen {
			ks = append(ks, i18n.T("Enter prüfen"))
		}
		if len(p.Now) > 0 {
			ks = append(ks, i18n.T("x letzte weg"))
		}
	case game.RiddleScale:
		if p.OneStone() >= 0 {
			ks = append(ks, fmt.Sprintf(i18n.T("Enter Stein %d einsetzen"), p.OneStone()+1))
		}
		if p.Left > 0 {
			ks = append(ks, i18n.T("w wiegen"))
		}
	}
	if p.CanHint() && g.S.Hero.Salt >= g.HintCost() {
		ks = append(ks, fmt.Sprintf(i18n.T("h Hinweis (%d Salz)"), g.HintCost()))
	}
	return strings.Join(append(ks, i18n.T("Esc später")), " · ")
}

func riddleScreen(g *game.Game, w, h int, st sty, o Options) []string {
	p := g.Riddle()
	if p == nil {
		return nil
	}
	h = min(h, 22)
	iw := min(w-4, 88)
	foot := append([]string{""}, st.keyRows(st.muted, riddleKeys(g, p), iw)...)
	room := h - 2 - len(foot)
	info := func(w, h int) []string {
		var out []string
		add := func(s lipgloss.Style, x string) {
			for _, l := range wrap(x, max(4, w)) {
				out = append(out, st.keys(s, l))
			}
		}
		if h >= 17 {
			out = append(append(out, spriteLines("n/r_"+p.Kind, st.base)...), "")
		}
		add(st.text, riddleRule(p.Kind))
		if h >= 12 {
			out = append(out, "")
		}
		tone := st.gold
		if p.Left <= 1 {
			tone = st.danger
		}
		add(tone, leftText(p))
		if h >= 10 {
			add(st.ok, i18n.T("Lohn: ein seltenes Stück, Salz und Erfahrung"))
			add(st.danger, i18n.T("Falle: ein Viertel deiner Lebenspunkte, und die Pforte bleibt zu"))
		}
		return out
	}
	const bw = 42
	var lines []string
	if iw >= bw+3+30 {
		lines = joinH(steady(widen(riddleBoard(p, st, room >= 13), bw), nil, room), steady(info(iw-bw-3, room), nil, room), 3)
	} else {
		board := riddleBoard(p, st, false)
		lines = append(board, info(iw, max(0, room-len(board)))...)
	}
	return frame(steady(lines, foot, h-2), iw, RiddleName(p.Kind), st, o)
}

// widen: Zeilen auf w Zellen auffüllen.
func widen(lines []string, w int) []string {
	for i, l := range lines {
		lines[i] = l + strings.Repeat(" ", max(0, w-lipgloss.Width(l)))
	}
	return lines
}

// riddleEntry: Protokoll zu den Pforten.
func riddleEntry(e game.Entry) string {
	switch e.Kind {
	case game.EvRiddleSee:
		return fmt.Sprintf(i18n.T("Eine versiegelte Kammer: %s."), RiddleName(e.Arg))
	case game.EvRiddleOpen:
		return fmt.Sprintf(i18n.T("Die Pforte gleitet auf. Dahinter liegen %s Salz und ein seltenes Stück."), e.Arg)
	case game.EvRiddleTrap:
		return fmt.Sprintf(i18n.T("Es klickt. Die Falle kostet dich %s Lebenspunkte, und die Pforte schließt sich für immer."), e.Arg)
	case game.EvRiddleHint:
		return fmt.Sprintf(i18n.T("Du streust %s Salz in die Fugen. Eine Inschrift wird lesbar."), e.Arg)
	}
	return ""
}
