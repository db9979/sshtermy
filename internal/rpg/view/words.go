package view

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Runenworte (Werkbank, letzte Seite) und das Glücksspiel beim Händler.

func wordName(id string) string {
	w, _ := content.Get().Word(id)
	return w.Name.S()
}

// affText: „+3 Schaden“ zu einer gewürfelten Kraft.
func affText(a game.Aff) string {
	x, _ := content.Get().Affix(a.ID)
	return effectText(x.Key, a.V)
}

// gemStyle: Farbe eines Edelsteins, aus seinem Bild.
func gemStyle(id string, st sty) lipgloss.Style {
	sp, ok := content.Get().Sprite("m/" + id + "_2")
	if !ok || sp.Pal["1"] == "" {
		return st.gold
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(sp.Pal["1"]))
}

func wordPage(g *game.Game, leftW, rightW, listH int, pic bool, st sty) (left, right []string) {
	ws := content.Get().Craft.Words
	sel := min(max(g.S.UI.Sel, 0), len(ws)-1)
	for i := listWindow(sel, len(ws), listH); i < len(ws) && len(left) < listH; i++ {
		mark := "  "
		if i == sel {
			mark = st.accent.Render("▶ ")
		}
		line := st.muted.Render(fmt.Sprintf(i18n.T("unbekannt, %d Steine"), len(ws[i].Gems)))
		if g.KnowsWord(ws[i].ID) {
			line = ""
			for _, gm := range ws[i].Gems {
				line += gemStyle(gm, st).Render("■")
			}
			line += strings.Repeat(" ", 4-len(ws[i].Gems)) + st.text.Render(ws[i].Name.S())
		}
		left = append(left, st.pick(i == sel, mark+line, leftW, NoTab, i))
	}
	w := ws[sel]
	add := func(s lipgloss.Style, x string) {
		for _, l := range wrap(x, rightW) {
			right = append(right, s.Render(l))
		}
	}
	fits := i18n.T("Passt in Waffen mit %d Sockeln.")
	if w.Group == "a" {
		fits = i18n.T("Passt in Rüstung oder Schild mit %d Sockeln.")
	}
	if !g.KnowsWord(w.ID) {
		head := []string{st.gold.Render(i18n.T("Unbekanntes Runenwort"))}
		add(st.muted, fmt.Sprintf(fits, len(w.Gems)))
		right = append(right, "")
		add(st.text, i18n.T("Steintafeln in den Truhen der Grüfte verraten Worte. Du kannst sie auch selbst finden: Setze Steine in der richtigen Reihenfolge ein, bis alle Sockel voll sind."))
		if pic {
			return left, fillPic("n/e_wortschatz", head, right, rightW, st.fill, st)
		}
		return left, append(head, right...)
	}
	add(st.gold, w.Name.S())
	head := right
	right = nil
	add(st.muted, "„"+w.Lore.S()+"“")
	row := ""
	for i, id := range w.Gems {
		gm, _, _ := content.Get().GemOf(id + "_2")
		if i > 0 {
			row += st.muted.Render(" → ")
		}
		row += gemStyle(id, st).Render("■ " + gm.Names[1].S())
	}
	right = append(right, "", ansi.Truncate(row, rightW, "…"))
	add(st.muted, fmt.Sprintf(fits, len(w.Gems)))
	right = append(right, "")
	for n := range content.GemGrades {
		var parts []string
		for _, k := range sortedLists(w.Effects) {
			parts = append(parts, effectText(k, w.Effects[k][n]))
		}
		add(st.ok, fmt.Sprintf(i18n.T("Güte %d: %s"), n+1, strings.Join(parts, " · ")))
	}
	add(st.muted, i18n.T("Es zählt der schwächste Stein."))
	if pic {
		return left, fillPic("rw/"+w.ID, head, right, rightW, st.fill, st)
	}
	return left, append(head, right...)
}

func sortedLists(m map[string][]int) []string {
	one := map[string]int{}
	for k := range m {
		one[k] = 1
	}
	return sortedKeys(one)
}

// slotLabel: Platz in Worten („Waffe“, „Ring“).
func slotLabel(slot string) string {
	for i, s := range game.EquipSlot {
		if s == slot {
			if slot == content.SlotRing {
				return i18n.T("Ring")
			}
			return SlotName(i)
		}
	}
	return slot
}

// gambleScreen: Tisch mit Bild, Einsätzen und dem letzten Fund.
func gambleScreen(g *game.Game, w, h int, st sty, o Options) []string {
	hero := &g.S.Hero
	h = min(h, 30)
	iw := min(w-4, content.PanelW+4+54)
	foot := append([]string{""}, st.keyRows(st.muted, i18n.T("↑↓ wählen · Enter setzen · Esc zurück zum Händler"), iw)...)
	room := h - 2 - len(foot)
	sel := min(max(g.S.UI.Sel, 0), len(game.GambleSlots)-1)
	wide := iw >= content.PanelW+4+36
	bw := iw
	if wide {
		bw = iw - content.PanelW - 4
	}
	list := []string{st.gold.Render(ansi.Truncate(fmt.Sprintf(i18n.T("Salz %d"), hero.Salt), bw, "…"))}
	n := min(len(game.GambleSlots), max(1, room-3))
	for i := listWindow(sel, len(game.GambleSlots), n); i < len(game.GambleSlots) && len(list) <= n; i++ {
		slot := game.GambleSlots[i]
		mark := "  "
		if i == sel {
			mark = st.accent.Render("▶ ")
		}
		p := g.GamblePrice(slot)
		s := st.gold
		if p > hero.Salt {
			s = st.danger
		}
		list = append(list, st.pick(i == sel, tagged(mark+st.text.Render("? "+slotLabel(slot)), s.Render(fmt.Sprintf(i18n.T("%d Salz"), p)), min(bw, 36)), min(bw, 36), NoTab, i))
	}
	var res []string
	if it, ok := g.LastGamble(); ok {
		res = append(res, itemDetail(it, bw, st)...)
		if v := verdictTag(g, it, st); v != "" {
			res[0] = ansi.Truncate(res[0]+"  "+v, bw, "…")
		}
	} else {
		for _, l := range wrap(i18n.T("Was unter dem Tuch liegt, siehst du erst nach dem Zahlen. Meist gewinnt der Tisch. Selten gewinnst du etwas, das kein Händler verkauft."), bw) {
			res = append(res, st.muted.Render(l))
		}
	}
	var lines []string
	if wide {
		pic := panelLines("gluecksspiel", st.base)
		left := pic
		if room < len(pic) {
			left = nil
		}
		right := append(append(list, ""), res...)
		if left == nil {
			lines = right
		} else {
			lines = joinH(steady(left, nil, room), steady(right, nil, room), 4)
		}
	} else {
		lines = append(append(list, ""), res...)
	}
	return frame(steady(lines, foot, h-2), iw, i18n.T("Glücksspiel"), st, o)
}
