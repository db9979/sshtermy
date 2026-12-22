package view

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Mutationen: links die Wahl mit Gewinn und Preis, rechts der Held, wie er
// danach aussieht.

func mutName(id string) string {
	m, _ := content.Get().Mutation(id)
	return m.Name.S()
}

// mutEffects: „+2 Schaden“ und „−3 Charisma“ getrennt, in fester Reihenfolge.
func mutEffects(m content.Mutation, lvl int) (good, bad []string) {
	i := 0
	if lvl >= game.MutLate {
		i = 1
	}
	list := func(e map[string][2]int) []string {
		var ks, out []string
		for k, v := range e {
			if v[i] != 0 {
				ks = append(ks, k)
			}
		}
		slices.Sort(ks)
		for _, k := range ks {
			v := e[k][i]
			if strings.HasSuffix(k, "_res") {
				out = append(out, strings.Replace(fmt.Sprintf("%s %+d %%", EffectName(k), v), "-", "−", 1))
			} else if k == "swamp_walk" {
				out = append(out, EffectName(k)+i18n.T(" (Sumpf kostet keine Zeit)"))
			} else if v < 0 {
				out = append(out, fmt.Sprintf("−%d %s", -v, EffectName(k)))
			} else {
				out = append(out, effectText(k, v))
			}
		}
		return out
	}
	return list(m.Plus), list(m.Minus)
}

func mutScreen(g *game.Game, w, h int, st sty, o Options) []string {
	hero := &g.S.Hero
	offer := hero.MutOffer
	if len(offer) == 0 {
		return nil
	}
	h = min(h, 26)
	sel := min(max(g.S.UI.Sel, 0), len(offer))
	pic := h >= content.FigureH/2+5 && w-4 >= content.FigureW+4+36
	iw := min(w-4, 100)
	leftW := iw
	if pic {
		leftW = iw - content.FigureW - 4
	}
	keys := i18n.T("↑↓ wählen · Enter entscheiden · Esc später (M)")
	if g.S.UI.Confirm != "" {
		keys = i18n.T("Noch einmal Enter: für immer. Andere Taste bricht ab.")
	}
	foot := append([]string{""}, st.keyRows(st.muted, keys, iw)...)
	room := h - 2 - len(foot)
	var out []string
	add := func(style func(...string) string, lead, s string) {
		for i, l := range wrap(s, max(4, leftW-2)) {
			if i > 0 {
				lead = strings.Repeat(" ", ansi.StringWidth(lead))
			}
			out = append(out, style(lead+l))
		}
	}
	if room >= 16 {
		add(st.muted.Render, "", i18n.T("Das Salz des Herrn brennt in deinen Lungen. Es will etwas aus dir machen."))
		out = append(out, "")
	}
	for i := range len(offer) + 1 {
		mark, ns := "  ", st.text
		if i == sel {
			mark, ns = st.accent.Render("▶ "), st.accent
		}
		if i == len(offer) {
			out = append(out, st.pick(i == sel, mark+ns.Render(fmt.Sprintf(i18n.T("Ablehnen und %d Salz ausatmen"), g.PureSalt())), leftW, NoTab, i))
			break
		}
		m, _ := content.Get().Mutation(offer[i])
		out = append(out, st.pick(i == sel, mark+ns.Render(m.Name.S()), leftW, NoTab, i))
		good, bad := mutEffects(m, hero.Level)
		if room >= 14 {
			add(st.ok.Render, "  ", strings.Join(good, " · "))
			add(st.danger.Render, "  ", strings.Join(bad, " · "))
		}
		if room >= 20 {
			out = append(out, "")
		}
	}
	if room < 14 && sel < len(offer) { // wenig Platz: Wirkung nur der gewählten
		m, _ := content.Get().Mutation(offer[sel])
		good, bad := mutEffects(m, hero.Level)
		add(st.ok.Render, "", strings.Join(good, " · "))
		add(st.danger.Render, "", strings.Join(bad, " · "))
	}
	if sel < len(offer) && room-len(out) >= 3 {
		m, _ := content.Get().Mutation(offer[sel])
		out = append(out, "")
		add(st.muted.Render, "", m.Lore.S())
	}
	out = steady(out, nil, room)
	if pic {
		l := heroLook(hero)
		if sel < len(offer) {
			l.Muts = append(slices.Clone(l.Muts), offer[sel])
		}
		for i := range out {
			out[i] += strings.Repeat(" ", max(0, leftW-ansi.StringWidth(out[i])))
		}
		out = joinH(out, append([]string{""}, figureLines(l, st.base)...), 4)
	}
	return frame(steady(out, foot, h-2), iw, i18n.T("Mutation · M"), st, o)
}

func mutEntry(e game.Entry) string {
	switch e.Kind {
	case game.EvMutWait:
		return i18n.T("Das Salz des Herrn dringt in dich ein. Du kannst dich verändern (M).")
	case game.EvMutate:
		return fmt.Sprintf(i18n.T("Du hast dich verändert: %s."), mutName(e.Arg))
	case game.EvMutNo:
		return fmt.Sprintf(i18n.T("Du atmest das Salz wieder aus: +%s Salz."), e.Arg)
	case game.EvMutCure:
		return fmt.Sprintf(i18n.T("Ausgetrieben: %s (%s Salz)."), mutName(e.Arg), e.Arg2)
	}
	return ""
}
