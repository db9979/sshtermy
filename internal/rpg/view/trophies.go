package view

import (
	"fmt"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Erfolge (E): Abzeichen im Regal. Offene stehen blass da, mit Namen
// und Fortschritt, damit man weiß, worauf man hinspielt.

func trophyName(id string) string {
	d, _ := content.Get().Deed(id)
	return d.Name.S()
}

// TrophyNews: Meldung über frisch geschaffte Erfolge.
func TrophyNews(ids []string) string {
	if len(ids) == 1 {
		return i18n.T("Erfolg: ") + trophyName(ids[0])
	}
	return fmt.Sprintf(i18n.T("%d Erfolge auf einmal, der neueste: %s"), len(ids), trophyName(ids[len(ids)-1]))
}

var trophyRanks = map[int]string{1: "#b5764a", 2: "#c8d0e0", 3: "#ffd75f", 4: "#7aa2f7"}

func rankName(r int) string {
	switch r {
	case 2:
		return i18n.T("Silber")
	case 3:
		return i18n.T("Gold")
	case 4:
		return i18n.T("Salz")
	}
	return i18n.T("Bronze")
}

func trophyScreen(g *game.Game, w, h int, st sty, o Options) []string {
	iw := roomW(w, 116)
	rows, done := g.Trophies()
	sel := min(max(g.S.UI.Sel, 0), len(rows)-1)
	col := func(r int) lipgloss.Style { return st.text.Foreground(lipgloss.Color(trophyRanks[r])) }

	head := st.gold.Render(fmt.Sprintf(i18n.T("Geschafft %d von %d"), done, len(rows)))
	for r := 1; r <= 4; r++ {
		have, all := 0, 0
		for _, x := range rows {
			if x.Deed.Rank == r {
				all++
				if x.Done {
					have++
				}
			}
		}
		head += st.muted.Render(" · ") + col(r).Render(fmt.Sprintf("%s %d/%d", rankName(r), have, all))
	}
	head = ansi.Truncate(head, iw, "…")
	foot := append([]string{""}, st.keyRows(st.muted, i18n.T("←→ ↑↓ wählen · Esc zurück"), iw)...)

	x := rows[sel]
	info := []string{col(x.Deed.Rank).Bold(true).Render(x.Deed.Name.S()) + st.muted.Render(" · "+rankName(x.Deed.Rank))}
	for _, l := range wrap(x.Deed.Desc.S(), iw) {
		info = append(info, st.text.Render(l))
	}
	switch {
	case x.Done:
		info = append(info, st.ok.Render(ansi.Truncate(fmt.Sprintf(i18n.T("✓ geschafft von %s, Tag %d, Stufe %d"), x.Find.Hero, x.Find.Day, x.Find.Lvl), iw, "…")))
	case x.Deed.Goal > 1:
		info = append(info, bar(i18n.T("Stand "), x.Have, x.Deed.Goal, min(iw, 48), col(x.Deed.Rank), st))
	default:
		info = append(info, st.muted.Render(i18n.T("Noch offen")))
	}
	if near := game.NextTrophies(rows, 2); len(near) > 0 {
		s := i18n.T("Am nächsten dran: ")
		for i, k := range near {
			if i > 0 {
				s += " · "
			}
			s += fmt.Sprintf("%s %d/%d", rows[k].Deed.Name.S(), rows[k].Have, rows[k].Deed.Goal)
		}
		info = append(info, st.muted.Render(ansi.Truncate(s, iw, "…")))
	}
	const infoH = 5
	room := h - 2 - 1 - len(foot) - infoH
	body := st.shelves(len(rows), sel, iw, room, func(i, cell int) ([]string, string) {
		r := rows[i]
		id := "n/e_" + r.Deed.ID
		if r.Done {
			return spriteLines(id, st.base), col(r.Deed.Rank).Render(ansi.Truncate(r.Deed.Name.S(), cell, "…"))
		}
		return dimLines(id, st.base, 0.3), st.muted.Render(ansi.Truncate(r.Deed.Name.S(), cell, "…"))
	}, func(i int) string {
		r := rows[i]
		if r.Done {
			return st.ok.Render("✓ ") + col(r.Deed.Rank).Render(r.Deed.Name.S())
		}
		s := "  " + r.Deed.Name.S()
		if r.Deed.Goal > 1 {
			s += fmt.Sprintf("  %d/%d", r.Have, r.Deed.Goal)
		}
		return st.muted.Render(s)
	})
	lines := append(append([]string{head}, body...), steady(info, nil, infoH)...)
	return frame(steady(lines, foot, h-2), iw, i18n.T("Erfolge · E"), st, o)
}
