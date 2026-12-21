package view

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/dice"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// AttrShort: Kürzel eines Attributs (STÄ, GES …).
func AttrShort(i int) string {
	return [...]string{i18n.T("STÄ"), i18n.T("GES"), i18n.T("KON"), i18n.T("INT"), i18n.T("WEI"), i18n.T("CHA")}[i]
}

// AttrName: ausgeschrieben.
func AttrName(i int) string {
	return [...]string{i18n.T("Stärke"), i18n.T("Geschick"), i18n.T("Konstitution"), i18n.T("Intelligenz"), i18n.T("Weisheit"), i18n.T("Charisma")}[i]
}

func signed(n int) string {
	if n >= 0 {
		return fmt.Sprintf("+%d", n)
	}
	return fmt.Sprintf("−%d", -n)
}

// bar: Balken mit Zahl, Zustand auch als Zahl (nie nur Farbe).
func bar(label string, cur, maxV, w int, fill lipgloss.Style, st sty) string {
	num := fmt.Sprintf(" %d/%d", cur, maxV)
	bw := max(4, w-lipgloss.Width(label)-len(num))
	n := 0
	if maxV > 0 {
		n = min(bw, (cur*bw+maxV-1)/maxV)
	}
	return st.muted.Render(label) + fill.Render(strings.Repeat("█", n)) + st.border.Render(strings.Repeat("░", bw-n)) + st.text.Render(num)
}

func heroTitle(h *game.Hero) string {
	c := content.Get()
	r, _ := c.Race(h.Race)
	cl, _ := c.Class(h.Class)
	return fmt.Sprintf(i18n.T("%s · %s · Stufe %d"), r.Name.S(), cl.Name.S(), h.Level)
}

// heroLines: Kasten „Held“ der Seitenleiste.
func heroLines(g *game.Game, w int, st sty) []string {
	h := &g.S.Hero
	t := func(s string) string { return ansi.Truncate(s, w, "…") }
	out := []string{st.gold.Render(t(h.Name)), st.muted.Render(t(heroTitle(h)))}
	out = append(out, bar(i18n.T("LP "), h.HP, h.MaxHP(), w, st.ok, st))
	if h.MaxMP() > 0 {
		out = append(out, bar(i18n.T("MA "), h.MP, h.MaxMP(), w, st.accent, st))
	}
	out = append(out, bar(i18n.T("AU "), h.SP, h.MaxSP(), w, st.gold, st))
	need := game.XPToNext(h.Level)
	pct := 0
	if need > 0 {
		pct = int(h.XP * 100 / need)
	}
	out = append(out, st.muted.Render(t(fmt.Sprintf(i18n.T("EP %d %% bis Stufe %d"), pct, h.Level+1))))
	var a1, a2 strings.Builder
	for i := range 6 {
		b := &a1
		if i >= 3 {
			b = &a2
		}
		fmt.Fprintf(b, "%s %2d  ", AttrShort(i), h.Attr(i))
	}
	out = append(out, st.text.Render(t(strings.TrimSpace(a1.String()))), st.text.Render(t(strings.TrimSpace(a2.String()))))
	out = append(out, st.text.Render(t(fmt.Sprintf(i18n.T("Rüstung %d · Salz %d"), h.AC(), h.Salt))))
	if it := h.Equip[game.EqWeapon]; it != nil {
		out = append(out, ansi.Truncate(itemLabel(*it, st), w, "…"))
	}
	if h.Overloaded() {
		out = append(out, st.keys(st.danger, t(i18n.T("zu schwer beladen (i)"))))
	}
	if h.Scars > 0 {
		out = append(out, st.muted.Render(t(fmt.Sprintf(i18n.T("Narben: %d"), h.Scars))))
	}
	switch {
	case h.TalentPts == 1:
		out = append(out, st.pointsLine(i18n.T("1 Talentpunkt frei"), "t", w)...)
	case h.TalentPts > 1:
		out = append(out, st.pointsLine(fmt.Sprintf(i18n.T("%d Talentpunkte frei"), h.TalentPts), "t", w)...)
	}
	switch {
	case h.AttrPts == 1:
		out = append(out, st.pointsLine(i18n.T("1 Attributpunkt frei"), "c", w)...)
	case h.AttrPts > 1:
		out = append(out, st.pointsLine(fmt.Sprintf(i18n.T("%d Attributpunkte frei"), h.AttrPts), "c", w)...)
	}
	return out
}

// ---------------------------------------------------------------- Heldenbogen (c)

func sheet(g *game.Game, w, h int, st sty, o Options) []string {
	hero := &g.S.Hero
	c := content.Get()
	r, _ := c.Race(hero.Race)
	cl, _ := c.Class(hero.Class)
	bg, _ := c.Background(hero.Background)
	iw := min(w-4, 100)
	t := func(s string) string { return ansi.Truncate(s, iw, "…") }
	lines := []string{st.gold.Render(t(hero.Name)) + st.muted.Render(t("  "+heroTitle(hero))), ""}
	if pic := spritePair("v/"+hero.Race, "k/"+hero.Class, st.base); pic != nil && h >= 30 && iw >= 2*SpriteCols+2 {
		lines = append(append(lines, pic...), "")
	}
	for i := range 6 {
		mark := "  "
		if g.S.UI.Sel == i {
			mark = "▶ "
		}
		row := fmt.Sprintf("%s%-14s %2d  (%s)", mark, AttrName(i), hero.Attr(i), signed(dice.Mod(hero.Attr(i))))
		if g.S.UI.Sel == i {
			lines = append(lines, st.accent.Render(t(row)))
		} else {
			lines = append(lines, st.text.Render(t(row)))
		}
	}
	if hero.AttrPts > 0 {
		lines = append(lines, st.gold.Render(t(fmt.Sprintf(i18n.T("%d Attributpunkt(e) frei: Enter erhöht den gewählten Wert."), hero.AttrPts))))
	} else {
		lines = append(lines, st.muted.Render(t(i18n.T("Alle vier Stufen gibt es einen Attributpunkt."))))
	}
	lines = append(lines, "",
		st.text.Render(t(fmt.Sprintf(i18n.T("LP %d/%d · MA %d/%d · AU %d/%d · Rüstung %d"), hero.HP, hero.MaxHP(), hero.MP, hero.MaxMP(), hero.SP, hero.MaxSP(), hero.AC()))),
		st.text.Render(t(fmt.Sprintf(i18n.T("Erfahrung %d/%d · Salz %d"), hero.XP, game.XPToNext(hero.Level), hero.Salt))),
		"",
		st.accent.Render(t(r.Name.S()))+st.muted.Render(t("  "+r.Trait.S())),
		st.accent.Render(t(cl.Name.S()))+st.muted.Render(t("  "+cl.Desc.S())),
		st.accent.Render(t(bg.Name.S()))+st.muted.Render(t("  "+bg.Consequence.S())),
	)
	if len(hero.Talents) > 0 {
		names := make([]string, 0, len(hero.Talents))
		for _, id := range hero.Talents {
			if x, ok := c.Talent(id); ok {
				names = append(names, x.Name.S())
			}
		}
		lines = append(lines, "", st.accent.Render(i18n.T("Talente"))+" "+st.text.Render(t(strings.Join(names, ", "))))
	}
	foot := append([]string{""}, st.keyRows(st.muted, i18n.T("↑↓ wählen · Enter Punkt ausgeben · t Talente · Esc zurück"), iw)...)
	// Länge hängt nicht von der Auswahl ab: so hoch wie nötig
	return frame(steady(lines, foot, min(h-2, len(lines)+len(foot))), iw, i18n.T("Held · c"), st, o)
}

// ---------------------------------------------------------------- Talente (t)

func talentStateText(s game.TalentState, tier int) string {
	switch s {
	case game.TalentLearned:
		return i18n.T("gelernt")
	case game.TalentOpen:
		return i18n.T("lernbar")
	case game.TalentNoPoints:
		return i18n.T("kein Punkt frei")
	case game.TalentNeedsLevel:
		return fmt.Sprintf(i18n.T("ab Stufe %d"), game.TalentLevel(tier))
	case game.TalentNeedsPrev:
		return i18n.T("braucht das vorige")
	}
	return ""
}

func talents(g *game.Game, w, h int, st sty, o Options) []string {
	hero := &g.S.Hero
	c := content.Get()
	cl, _ := c.Class(hero.Class)
	colW := max(20, (min(w-4, 110)-3)/2)
	var cols [2][]string
	for ti, tree := range cl.Trees {
		if ti > 1 {
			break
		}
		tr, _ := c.Tree(tree)
		head := tr.Name.S()
		if g.S.UI.Tree == ti {
			cols[ti] = append(cols[ti], st.gold.Render(ansi.Truncate("▶ "+head, colW, "…")))
		} else {
			cols[ti] = append(cols[ti], st.muted.Render(ansi.Truncate("  "+head, colW, "…")))
		}
		cols[ti] = append(cols[ti], "")
		for i, x := range c.TreeTalents(tree) {
			s := hero.CanLearn(x.ID)
			mark := "○"
			name := st.muted
			switch s {
			case game.TalentLearned:
				mark, name = "●", st.ok
			case game.TalentOpen:
				mark, name = "◌", st.text
			}
			sel := g.S.UI.Tree == ti && g.S.UI.Sel == i
			prefix := "  "
			if sel {
				prefix, name = "▶ ", st.accent
			}
			cols[ti] = append(cols[ti], name.Render(ansi.Truncate(prefix+mark+" "+x.Name.S(), colW, "…")),
				st.muted.Render(ansi.Truncate("    "+talentStateText(s, x.Tier), colW, "…")))
			if i < 5 {
				_, _, _, _, _, vt := corners(o)
				cols[ti] = append(cols[ti], st.border.Render("    "+vt))
			}
		}
	}
	lines := joinH(cols[0], cols[1], 3)
	foot := []string{"", ""}
	if x, ok := g.SelTalent(); ok {
		foot[1] = st.accent.Render(x.Name.S()) + st.text.Render("  "+x.Desc.S())
	}
	foot = append(foot, st.muted.Render(fmt.Sprintf(i18n.T("Talentpunkte frei: %d · alle fünf Stufen kommt einer dazu"), hero.TalentPts)),
		st.muted.Render(i18n.T("●  gelernt   ◌  lernbar   ○  noch gesperrt")),
		"", st.keys(st.muted, i18n.T("←→ Baum · ↑↓ Talent · Enter lernen · c Held · Esc zurück")))
	return frame(steady(lines, foot, min(h-2, len(lines)+len(foot))), min(w-4, 110), fmt.Sprintf(i18n.T("Talente · %s"), cl.Name.S()), st, o)
}
