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
	return barLoss(label, cur, 0, maxV, w, fill, st)
}

// barLoss: Balken, dessen letztes Stück (loss) der nächste Treffer nimmt.
func barLoss(label string, cur, loss, maxV, w int, fill lipgloss.Style, st sty) string {
	num := fmt.Sprintf(" %d/%d", cur, maxV)
	bw := max(4, w-lipgloss.Width(label)-len(num))
	n := 0
	if maxV > 0 {
		n = min(bw, (cur*bw+maxV-1)/maxV)
	}
	gone := 0
	if loss > 0 && maxV > 0 {
		left := max(0, cur-loss)
		gone = n - min(n, (left*bw+maxV-1)/maxV)
	}
	return st.muted.Render(label) + fill.Render(strings.Repeat("█", n-gone)) + st.gold.Render(strings.Repeat("▒", gone)) + st.border.Render(strings.Repeat("░", bw-n)) + st.text.Render(num)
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

// attrUse: wofür ein Attribut gut ist, in wenigen Worten.
func attrUse(i int) string {
	return [...]string{
		i18n.T("Nahkampf, Traglast"),
		i18n.T("Ausweichen, Bogen"),
		i18n.T("Leben, Ausdauer"),
		i18n.T("Zauber (Magier)"),
		i18n.T("Zauber (Priester)"),
		i18n.T("Preise, Gespräche"),
	}[i]
}

// attrText: dasselbe als Satz.
func attrText(i int) string {
	return [...]string{
		i18n.T("Schwere Waffen treffen besser und härter. Du trägst mehr und kletterst sicherer."),
		i18n.T("Gegner treffen dich seltener und du bist früher dran. Bögen, Würfe und leichte Klingen treffen besser."),
		i18n.T("Mehr Lebenspunkte auf jeder Stufe und mehr Ausdauer. Hilft jeder Klasse."),
		i18n.T("Macht die Zauber von Magiern und Runenschmieden stärker und gibt Magiern Mana."),
		i18n.T("Macht die Zauber und Heilungen von Priestern und Druiden stärker und gibt ihnen Mana."),
		i18n.T("Bessere Preise, Feilschen und Gespräche. Macht Barden, Paktierer, Wildmagier und Eidritter stärker."),
	}[i]
}

// gainName: Name eines Werts aus AttrGain.
func gainName(k string) string {
	switch k {
	case "hit_melee":
		return i18n.T("Treffer Nahkampf")
	case "hit_far":
		return i18n.T("Treffer Fernkampf")
	case "hit_spell":
		return i18n.T("Treffer Zauber")
	case "spell":
		return i18n.T("Zauber Ø")
	case "carry":
		return i18n.T("Traglast kg")
	case "climb":
		return i18n.T("Klettern")
	case "buy":
		return i18n.T("Einkauf %")
	case "sell":
		return i18n.T("Verkauf %")
	case "talk":
		return i18n.T("Gespräche")
	}
	return EffectName(k)
}

// attrDetail: was das gewählte Attribut bringt, heute und mit einem Punkt mehr.
func attrDetail(g *game.Game, i, w int, st sty) []string {
	h := &g.S.Hero
	out := []string{st.accent.Render(fmt.Sprintf(i18n.T("%s: ein Punkt mehr"), AttrName(i)))}
	for _, l := range wrap(attrText(i), w) {
		out = append(out, st.muted.Render(l))
	}
	better := false
	for _, x := range g.AttrGain(i) {
		val := num
		switch x.Key {
		case "hit_melee", "hit_far", "hit_spell", "climb", "talk", "buy", "sell", "initiative":
			val = func(f float64) string { return signed(int(f)) }
		}
		row := fmt.Sprintf("%-18s %5s → %-5s", gainName(x.Key), val(x.Before), val(x.After))
		style := st.muted
		if x.After != x.Before {
			style, row = st.ok, row+" ▲"
			better = better || x.Key != "carry"
		}
		out = append(out, style.Render(ansi.Truncate(row, w, "…")))
	}
	v := h.Attr(i)
	switch {
	case v >= 30:
		out = append(out, st.muted.Render(i18n.T("Mehr als 30 geht nicht.")))
	case better:
		out = append(out, st.gold.Render(ansi.Truncate(fmt.Sprintf(i18n.T("Lohnt sofort: Bonus steigt auf %s."), signed(dice.Mod(v+1))), w, "…")))
	case dice.Mod(v+1) > dice.Mod(v):
		out = append(out, st.text.Render(ansi.Truncate(fmt.Sprintf(i18n.T("Bonus steigt auf %s, hilft dir im Kampf aber kaum."), signed(dice.Mod(v+1))), w, "…")))
	default:
		out = append(out, st.text.Render(ansi.Truncate(fmt.Sprintf(i18n.T("Noch kein höherer Bonus, den gibt erst %d."), v+2), w, "…")))
	}
	return out
}

func sheet(g *game.Game, w, h int, st sty, o Options) []string {
	hero := &g.S.Hero
	c := content.Get()
	r, _ := c.Race(hero.Race)
	cl, _ := c.Class(hero.Class)
	bg, _ := c.Background(hero.Background)
	iw := min(w-4, 116)
	t := func(s string) string { return ansi.Truncate(s, iw, "…") }
	doll := iw >= 114 && h >= 31 // Figur mit allen Plätzen
	leftW := iw
	if doll {
		leftW = iw - dollW - 3
	} else if iw >= 70 {
		leftW = 30
	}
	key := hero.KeyAttrs()
	var attrs []string
	for i := range 6 {
		mark, star := "  ", " "
		if g.S.UI.Sel == i {
			mark = "▶ "
		}
		for _, k := range key {
			if k == content.Attrs[i] {
				star = "◆"
			}
		}
		row := fmt.Sprintf("%s%s %-13s%2d (%s)", mark, star, AttrName(i), hero.Attr(i), signed(dice.Mod(hero.Attr(i))))
		style := st.text
		if g.S.UI.Sel == i {
			style = st.accent
		}
		if doll || iw < 70 {
			attrs = append(attrs, st.pick(g.S.UI.Sel == i, style.Render(row)+st.muted.Render("  "+attrUse(i)), leftW, NoTab, i))
		} else {
			attrs = append(attrs, st.pick(g.S.UI.Sel == i, style.Render(row), leftW, NoTab, i))
		}
	}
	pts := st.wrapKeys(st.muted, i18n.T("Alle vier Stufen gibt es einen Attributpunkt."), leftW)
	if hero.AttrPts > 0 {
		s := i18n.T("1 Punkt frei · Enter erhöht den Wert")
		if hero.AttrPts > 1 {
			s = fmt.Sprintf(i18n.T("%d Punkte frei · Enter erhöht den Wert"), hero.AttrPts)
		}
		pts = st.keyRows(st.gold, s, leftW)
	}
	attrs = append(attrs, pts...)
	attrs = append(attrs, st.muted.Render(ansi.Truncate(i18n.T("◆ wichtig für deine Klasse"), leftW, "…")))
	// Erklärung: immer so hoch wie die längste, damit nichts springt
	detW := leftW
	if !doll && iw >= 70 {
		detW = iw - leftW - 3
	}
	sel := min(max(g.S.UI.Sel, 0), 5)
	detail, top := attrDetail(g, sel, detW, st), 0
	for i := range 6 {
		top = max(top, len(attrDetail(g, i, detW, st)))
	}
	detail = steady(detail, nil, top)

	facts := func(n int) []string {
		label := func(k string) string { return st.muted.Render(k + " ") }
		val := func(v string) string { return st.text.Render(v) }
		sep := st.muted.Render(" · ")
		parts := []string{label(i18n.T("Lebenspunkte")) + val(fmt.Sprintf(i18n.T("%d von %d"), hero.HP, hero.MaxHP()))}
		if hero.MaxMP() > 0 {
			parts = append(parts, label(i18n.T("Mana"))+val(fmt.Sprintf(i18n.T("%d von %d"), hero.MP, hero.MaxMP())))
		}
		parts = append(parts, label(i18n.T("Ausdauer"))+val(fmt.Sprintf(i18n.T("%d von %d"), hero.SP, hero.MaxSP())),
			label(i18n.T("Rüstung"))+val(fmt.Sprint(hero.AC())),
			label(i18n.T("Erfahrung"))+val(fmt.Sprintf(i18n.T("%d von %d"), hero.XP, game.XPToNext(hero.Level))),
			label(i18n.T("Salz"))+val(fmt.Sprint(hero.Salt)))
		var out []string
		line := ""
		for _, p := range parts {
			if line != "" && lipgloss.Width(line)+3+lipgloss.Width(p) > n {
				out, line = append(out, line), ""
			}
			if line != "" {
				line += sep
			}
			line += p
		}
		return append(out, line)
	}

	lines := []string{st.gold.Render(t(hero.Name)) + st.muted.Render(t("  "+heroTitle(hero))), ""}
	switch {
	case doll:
		left := append(append(attrs, ""), append(detail, strings.Repeat(" ", leftW))...)
		lines = append(lines, joinH(left, dollLines(g, -1, st, o), 3)...)
	case iw >= 70:
		lines = append(lines, joinH(attrs, detail, 3)...)
	default:
		lines = append(append(append(lines, attrs...), ""), detail...)
	}
	lines = append(lines, "")
	lines = append(lines, facts(iw)...)
	lines = append(lines, "")
	// Volk, Klasse, Hintergrund: eine Spalte für die Namen
	nw := max(lipgloss.Width(r.Name.S()), lipgloss.Width(cl.Name.S()), lipgloss.Width(bg.Name.S()), lipgloss.Width(i18n.T("Talente"))) + 2
	about := func(k, v string) {
		for i, l := range wrap(v, iw-nw) {
			if i > 0 {
				k = ""
			}
			lines = append(lines, st.accent.Render(k)+strings.Repeat(" ", nw-lipgloss.Width(k))+st.muted.Render(l))
		}
	}
	about(r.Name.S(), r.Trait.S())
	about(cl.Name.S(), cl.Desc.S())
	about(bg.Name.S(), bg.Consequence.S())
	if len(hero.Talents) > 0 {
		names := make([]string, 0, len(hero.Talents))
		for _, id := range hero.Talents {
			if x, ok := c.Talent(id); ok {
				names = append(names, x.Name.S())
			}
		}
		about(i18n.T("Talente"), strings.Join(names, ", "))
	}
	foot := append([]string{""}, st.keyRows(st.muted, i18n.T("↑↓ wählen · Enter Punkt ausgeben · t Talente · i Inventar · Esc zurück"), iw)...)
	// wenig Platz: Leerzeilen zuerst weglassen, damit nichts abgeschnitten wird
	for i := len(lines) - 1; i > 0 && len(lines)+len(foot) > h-2; i-- {
		if lines[i] == "" {
			lines = append(lines[:i], lines[i+1:]...)
		}
	}
	if len(lines)+len(foot) > h-2 {
		foot = foot[1:]
	}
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
			cols[ti] = append(cols[ti], o.tab(st.gold.Render(ansi.Truncate("▶ "+head, colW, "…")), ti))
		} else {
			cols[ti] = append(cols[ti], o.tab(st.muted.Render(ansi.Truncate("  "+head, colW, "…")), ti))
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
			cols[ti] = append(cols[ti], st.pick(sel, name.Render(prefix+mark+" "+x.Name.S()), colW, ti, i),
				st.pick(sel, st.muted.Render("    "+talentStateText(s, x.Tier)), colW, ti, i))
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
