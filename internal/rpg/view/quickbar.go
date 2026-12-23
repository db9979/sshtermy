package view

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Schnellleiste im Kampf: je Zauber, Trank und Wurf ein Bild mit Taste, Name
// und Kosten. Ein Klick drückt die Taste.

const (
	quickPicW = 6
	quickRows = 3
)

// quickCell: ein Platz, drei Zeilen hoch.
func quickCell(g *game.Game, q game.Quick, st sty, o Options) []string {
	h := &g.S.Hero
	var a Art
	var name, sub string
	tone, note := st.text, st.muted
	if q.Item != nil {
		a = itemArt(*q.Item)
		name, sub = q.Item.BaseOf().Name.S(), fmt.Sprintf(i18n.T("%d× dabei"), max(1, q.Item.N))
	} else {
		sp, _ := content.Get().Spell(q.Spell)
		a = Art{ID: "z/" + q.Spell}
		name, sub = SpellName(q.Spell), fmt.Sprintf("%d %s", sp.Cost, poolName(sp))
		if sp.Cost == 0 {
			sub = i18n.T("kostenlos")
		}
		if h.Active == q.Spell {
			tone = st.accent
		}
		switch q.Why {
		case "cool":
			sub = fmt.Sprintf(i18n.T("Pause: %d"), q.Cool)
		case "rest":
			sub = i18n.T("nach der Rast")
		case "cost":
			note = st.danger
		}
	}
	if q.Why != "" {
		tone = st.muted
	}
	a.Pale, a.Cols, a.Rows = q.Why != "", quickPicW, quickRows
	key := st.key.Render(q.Key)
	if q.Spell != "" && h.Active == q.Spell && h.IsCaster() {
		key += st.muted.Render(" = ") + st.key.Render("f")
	}
	cell := []string{key, tone.Render(name), note.Render(sub)}
	if o.Scene != nil {
		if p := a.lines(st.base); p != nil {
			cell = joinH(p, cell, 1)
		}
	}
	w := width(cell)
	for i := range cell {
		cell[i] = o.press(cell[i]+strings.Repeat(" ", max(0, w-lipgloss.Width(cell[i]))), q.Key)
	}
	return cell
}

// quickBar: die Leiste in höchstens room Zeilen; was nicht hinpasst, steht
// weiter im Buch (z) und im Gepäck (i). nil = nichts bereit oder kein Platz.
func quickBar(g *game.Game, w, room int, st sty, o Options) []string {
	var out, row []string
	x := 0
	for _, q := range g.QuickBar() {
		cell := quickCell(g, q, st, o)
		n := width(cell)
		if x > 0 && x+3+n > w {
			out, row, x = append(out, row...), nil, 0
			if len(out)+quickRows > room {
				return out
			}
		}
		if len(out)+quickRows > room || n > w {
			return out
		}
		if x == 0 {
			row, x = cell, n
			continue
		}
		row, x = joinH(row, cell, 3), x+3+n
	}
	return append(out, row...)
}
