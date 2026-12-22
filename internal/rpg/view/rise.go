package view

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/dice"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Aufstiegsfenster: links der Held, rechts was die Stufe gebracht hat, was
// noch zu vergeben ist und worauf man sich als Nächstes freuen kann.
func riseScreen(g *game.Game, w, h int, st sty, o Options) []string {
	hero := &g.S.Hero
	r := g.S.Rise
	if r == nil {
		return nil
	}
	iw := min(w-4, 104)
	var pic []string
	if iw >= content.FigureW+44 && h >= content.FigureH/2+6 {
		pic = figureLines(heroLook(hero), st.base)
	}
	rw := iw
	if pic != nil {
		rw = iw - content.FigureW - 4
	}
	t := func(s string) string { return ansi.Truncate(s, rw, "…") }

	out := []string{st.gold.Render(t(fmt.Sprintf(i18n.T("%s ist jetzt Stufe %d!"), hero.Name, r.To))), ""}
	row := func(name string, v [2]int, val func(int) string) {
		s, tail := st.muted, ""
		if v[1] > v[0] {
			s, tail = st.ok, fmt.Sprintf(" ▲ +%d", v[1]-v[0])
		}
		out = append(out, s.Render(t(fmt.Sprintf("%-14s %4s → %-4s%s", name, val(v[0]), val(v[1]), tail))))
	}
	plain := func(n int) string { return fmt.Sprint(n) }
	row(i18n.T("Lebenspunkte"), r.HP, plain)
	if r.MP[1] > 0 {
		row(i18n.T("Mana"), r.MP, plain)
	}
	row(i18n.T("Ausdauer"), r.SP, plain)
	row(i18n.T("Trefferbonus"), r.Prof, signed)
	if len(r.Learnt) > 0 {
		var names []string
		for _, id := range r.Learnt {
			names = append(names, SpellName(id))
		}
		for _, l := range wrap(fmt.Sprintf(i18n.T("Neu gelernt: %s"), strings.Join(names, ", ")), rw) {
			out = append(out, st.accent.Render(l))
		}
	}
	out = append(out, "")

	// Attributpunkt gleich vergeben
	keys := i18n.T("Enter weiter · Esc weiter")
	if hero.AttrPts > 0 {
		keys = i18n.T("↑↓ wählen · Enter Punkt ausgeben · Esc später")
		out = append(out, st.gold.Render(t(i18n.T("Ein Attributpunkt ist frei. Wohin damit?"))))
	} else {
		out = append(out, st.muted.Render(t(i18n.T("Deine Attribute"))))
	}
	important := hero.KeyAttrs()
	for i := range 6 {
		mark, s, star := "  ", st.text, " "
		for _, k := range important {
			if k == content.Attrs[i] {
				star = "◆"
			}
		}
		use := attrUse(i)
		if hero.AttrPts > 0 {
			if g.S.UI.Sel == i {
				mark, s = "▶ ", st.accent
			}
			use = riseGain(g, i)
		}
		line := s.Render(fmt.Sprintf("%s%s %-13s%2d (%s)", mark, star, AttrName(i), hero.Attr(i), signed(dice.Mod(hero.Attr(i)))))
		line += st.muted.Render("  " + use)
		if hero.AttrPts > 0 {
			line = st.pick(g.S.UI.Sel == i, line, rw, NoTab, i)
		}
		out = append(out, ansi.Truncate(line, rw, "…"))
	}
	out = append(out, "")
	if hero.TalentPts > 0 {
		out = append(out, st.keys(st.gold, t(i18n.T("Ein Talentpunkt wartet: t öffnet die Talente."))))
		keys += " · " + i18n.T("t Talente")
	}
	for _, l := range wrap(nextGoals(hero), rw) {
		out = append(out, st.muted.Render(l))
	}

	foot := append([]string{""}, st.keyRows(st.muted, keys, iw)...)
	lines := out
	if pic != nil {
		n := max(len(pic), len(out))
		lines = joinH(padTo(steady(pic, nil, n), content.FigureW)[:n], steady(out, nil, n), 4)
	}
	// wenig Platz: Leerzeilen zuerst weglassen
	for i := len(lines) - 1; i > 0 && len(lines)+len(foot) > h-2; i-- {
		if strings.TrimSpace(ansi.Strip(lines[i])) == "" {
			lines = append(lines[:i:i], lines[i+1:]...)
		}
	}
	return frame(steady(lines, foot, min(h-2, len(lines)+len(foot))), iw, i18n.T("Stufenaufstieg"), st, o)
}

// riseGain: was ein Punkt hier sofort ändert, kurz.
func riseGain(g *game.Game, i int) string {
	var parts []string
	for _, x := range g.AttrGain(i) {
		if x.After != x.Before && len(parts) < 2 {
			parts = append(parts, fmt.Sprintf("%s %s", gainName(x.Key), signedF(x.After-x.Before)))
		}
	}
	if len(parts) == 0 {
		return i18n.T("wirkt erst mit dem nächsten Punkt")
	}
	return strings.Join(parts, ", ")
}

// nextGoals: die nächsten Punkte.
func nextGoals(h *game.Hero) string {
	attr := (h.Level/4 + 1) * 4
	if t := h.NextTalent(); t > 0 {
		return fmt.Sprintf(i18n.T("Als Nächstes: Attributpunkt auf Stufe %d, Talentpunkt auf Stufe %d."), attr, t)
	}
	return fmt.Sprintf(i18n.T("Als Nächstes: Attributpunkt auf Stufe %d."), attr)
}
