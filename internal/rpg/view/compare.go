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

// Vergleich auf einen Blick: ▲ oder ▼ mit Prozent direkt in jeder Liste
// (Inventar, Beute, Händler), darunter ein Urteil in einem Satz; im
// Zauberbuch dasselbe gegen den Zauber auf f.

func percent(n int) string { return signed(n) + " %" }

// verdictMark: Zeichen und Farbe eines Urteils.
func verdictMark(v game.Verdict, st sty) (string, lipgloss.Style) {
	switch {
	case v.Total >= 2:
		return "▲", st.ok
	case v.Total <= -2:
		return "▼", st.danger
	}
	return "=", st.muted
}

// verdictTag: kurzes Urteil für eine Listenzeile ("" = nichts zum Anlegen).
func verdictTag(g *game.Game, it game.Item, st sty) string {
	v, ok := g.Judge(it)
	if !ok {
		return ""
	}
	if g.S.Hero.Locked(it) {
		return st.gold.Render(fmt.Sprintf(i18n.T("ab Stufe %d"), it.Need))
	}
	m, s := verdictMark(v, st)
	txt := m
	if m != "=" {
		txt += " " + percent(v.Total)
	}
	if v.Guess {
		txt += " ?"
	}
	return s.Render(txt)
}

// tagged: Zeile mit rechtsbündigem Anhang, zusammen genau w breit.
func tagged(line, tag string, w int) string {
	if tag == "" {
		return ansi.Truncate(line, w, "…")
	}
	room := w - lipgloss.Width(tag) - 1
	line = ansi.Truncate(line, max(4, room), "…")
	return line + strings.Repeat(" ", max(1, w-lipgloss.Width(line)-lipgloss.Width(tag))) + tag
}

// verdictLines: Urteil als Satz über dem Vergleich der einzelnen Werte.
func verdictLines(g *game.Game, it game.Item, w int, st sty) []string {
	v, ok := g.Judge(it)
	if !ok {
		return nil
	}
	m, s := verdictMark(v, st)
	head := i18n.T("Etwa gleich gut")
	switch {
	case v.Attack >= 5 && v.Guard <= -5 || v.Attack <= -5 && v.Guard >= 5:
		head = i18n.T("Abwägen")
	case m == "▲":
		head = i18n.T("Lohnt sich")
	case m == "▼":
		head = i18n.T("Lohnt sich nicht")
	}
	txt := fmt.Sprintf(i18n.T("%s %s: Angriff %s, Schutz %s"), m, head, percent(v.Attack), percent(v.Guard))
	if v.Guess {
		txt += i18n.T(" (Kräfte noch unbekannt, kann besser sein)")
	}
	var out []string
	for _, l := range wrap(txt, w) {
		out = append(out, s.Render(l))
	}
	return out
}

// spellTag: Ø Wirkung und Kosten eines bekannten Zaubers für die Liste.
func spellTag(h *game.Hero, sp content.Spell, st sty) string {
	unit := i18n.T("MA")
	if sp.Trick() {
		unit = i18n.T("AU")
	}
	cost := fmt.Sprintf("%2d %s", sp.Cost, unit)
	if avg := h.SpellAvg(sp); avg > 0 {
		return st.text.Render(fmt.Sprintf("Ø %s", num(avg))) + st.muted.Render("  "+cost)
	}
	return st.muted.Render(cost)
}

// spellCompare: Schadenszauber sp gegen den Zauber auf f.
func spellCompare(g *game.Game, sp content.Spell, w int, st sty) []string {
	h := &g.S.Hero
	cur, ok := h.ActiveSpell()
	if !ok || cur.ID == sp.ID {
		return nil
	}
	a, ok1 := h.SpellStats(cur)
	b, ok2 := h.SpellStats(sp)
	if !ok1 || !ok2 {
		return nil
	}
	better, cheaper := b.Power > a.Power*1.02, b.PerCost > a.PerCost*1.02
	worse, dearer := b.Power < a.Power*0.98, b.PerCost < a.PerCost*0.98
	m, s, head := "=", st.muted, i18n.T("Etwa gleich gut")
	switch {
	case better && !dearer:
		m, s, head = "▲", st.ok, i18n.T("Lohnt sich")
	case better:
		m, s, head = "▲", st.gold, i18n.T("Stärker, aber teurer")
	case worse && cheaper:
		m, s, head = "▼", st.gold, i18n.T("Schwächer, aber sparsamer")
	case worse:
		m, s, head = "▼", st.danger, i18n.T("Lohnt sich nicht")
	case cheaper:
		m, s, head = "▲", st.ok, i18n.T("Gleich stark, aber sparsamer")
	}
	out := []string{st.accent.Render(ansi.Truncate(fmt.Sprintf(i18n.T("Verglichen mit %s:"), SpellName(cur.ID)), w, "…"))}
	out = append(out, s.Render(ansi.Truncate(m+" "+head, w, "…")))
	row := func(name string, x, y float64, low bool) {
		mark, style := "=", st.muted
		switch {
		case y > x+0.05 != low && (y-x > 0.05 || x-y > 0.05):
			mark, style = "▲", st.ok
		case y-x > 0.05 || x-y > 0.05:
			mark, style = "▼", st.danger
		}
		out = append(out, style.Render(ansi.Truncate(fmt.Sprintf("%-18s %5s → %-5s %s", name, num(x), num(y), mark), w, "…")))
	}
	row(i18n.T("Schaden je Zug"), a.Power, b.Power, false)
	if cur.Trick() == sp.Trick() {
		row(fmt.Sprintf(i18n.T("Schaden je %s"), poolName(sp)), a.PerCost, b.PerCost, false)
	}
	row(i18n.T("Reichweite"), float64(a.Range), float64(b.Range), false)
	row(i18n.T("Kosten"), float64(a.Cost), float64(b.Cost), true)
	return out
}
