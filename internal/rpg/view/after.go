package view

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// foeNames: „2 × Wolf, Raubritter“.
func foeNames(foes []game.Foe) string {
	var out []string
	for _, f := range foes {
		n := EnemyName(f.Enemy)
		if f.Guard {
			n = fmt.Sprintf(i18n.T("%s (Wächter)"), n)
		}
		if f.Lead {
			n = fmt.Sprintf(i18n.T("%s (Anführer)"), n)
		}
		if f.N > 1 {
			n = fmt.Sprintf("%d × %s", f.N, n)
		}
		out = append(out, n)
	}
	return strings.Join(out, ", ")
}

// afterStats: die Zahlen des Kampfes, zwei Spalten „Name  Wert“.
func afterStats(g *game.Game, a *game.Aftermath, w int, st sty) []string {
	row := func(name, val string, s lipgloss.Style) string {
		room := max(1, w-lipgloss.Width(val)-1)
		n := ansi.Truncate(name, room, "…")
		return st.muted.Render(n) + strings.Repeat(" ", max(1, w-lipgloss.Width(n)-lipgloss.Width(val))) + s.Render(val)
	}
	t := a.Tally
	hit := "—"
	if p := t.HitPct(); p >= 0 {
		hit = fmt.Sprintf(i18n.T("%d von %d (%d %%)"), t.Hits, t.Hits+t.Misses, p)
	}
	h := &g.S.Hero
	out := []string{
		row(i18n.T("Runden"), fmt.Sprint(a.Rounds), st.text),
		row(i18n.T("Treffer"), hit, st.text),
		row(i18n.T("Schaden ausgeteilt"), fmt.Sprint(t.Dealt), st.ok),
		row(i18n.T("Stärkster Treffer"), fmt.Sprint(t.Best), st.text),
		row(i18n.T("Kritische Treffer"), fmt.Sprint(t.Crits), st.text),
		row(i18n.T("Schaden eingesteckt"), fmt.Sprint(t.Taken), st.danger),
		row(i18n.T("Angriffe entgangen"), fmt.Sprintf(i18n.T("%d von %d"), t.Dodged, t.Dodged+t.Hurt), st.text),
	}
	if a.Healed > 0 {
		out = append(out, row(i18n.T("Geheilt"), fmt.Sprint(a.Healed), st.ok))
	}
	if a.MP > 0 {
		out = append(out, row(i18n.T("Mana verbraucht"), fmt.Sprint(a.MP), st.text))
	}
	if a.SP > 0 {
		out = append(out, row(i18n.T("Ausdauer verbraucht"), fmt.Sprint(a.SP), st.text))
	}
	return append(out, row(i18n.T("Lebenspunkte jetzt"), fmt.Sprintf("%d/%d", h.HP, h.MaxHP()), st.text))
}

// afterScreen: nach dem Kampf (und mit v später noch einmal): links Zahlen
// und Gewinn, rechts die Beute mit Angaben zum gewählten Stück.
func afterScreen(g *game.Game, w, h int, st sty, o Options) []string {
	a := g.S.After
	iw := roomW(w, 110)
	leftW := min(38, max(26, iw*2/5))
	rightW := max(20, iw-leftW-3)
	n := h - 2
	wr := func(s lipgloss.Style, text string, w int) []string {
		var out []string
		for _, l := range wrap(text, w) {
			out = append(out, s.Render(l))
		}
		return out
	}
	var head []string
	title := i18n.T("Sieg")
	switch {
	case a.Won:
		head = wr(st.gold, fmt.Sprintf(i18n.T("Gewonnen gegen %s"), foeNames(a.Foes)), iw)
	case g.S.Death == nil && a.Open:
		title = i18n.T("Entkommen")
		head = wr(st.gold, fmt.Sprintf(i18n.T("Entkommen: %s"), foeNames(a.Foes)), iw)
	default:
		title = i18n.T("Letzter Kampf")
		head = wr(st.gold, fmt.Sprintf(i18n.T("Kein Sieg gegen %s"), foeNames(a.Foes)), iw)
	}
	if !a.Open {
		title = i18n.T("Letzter Kampf")
	}
	head = append(head, "")

	// links: Gewinn, dann Zahlen
	var gain []string
	if a.Won {
		gain = append(gain, wr(st.text, fmt.Sprintf(i18n.T("+%d Erfahrung · +%d Salz"), a.XP, a.Salt), leftW)...)
	}
	if a.Level > 0 {
		gain = append(gain, wr(st.gold, fmt.Sprintf(i18n.T("Stufe %d erreicht!"), a.Level), leftW)...)
	}
	for _, id := range a.Learnt {
		gain = append(gain, wr(st.accent, fmt.Sprintf(i18n.T("Neu gelernt: %s"), SpellName(id)), leftW)...)
	}
	if len(a.Mats) > 0 {
		var ms []string
		for _, id := range sortedKeys(a.Mats) {
			ms = append(ms, fmt.Sprintf("%d %s", a.Mats[id], MatName(id)))
		}
		gain = append(gain, wr(st.text, fmt.Sprintf(i18n.T("In den Beutel: %s"), strings.Join(ms, ", ")), leftW)...)
	}
	stats := append([]string{st.accent.Render(i18n.T("Kampfstatistik"))}, afterStats(g, a, leftW, st)...)

	// rechts: Beute
	rows := a.Rows()
	sel := min(max(g.S.UI.Sel, 0), max(0, len(rows)-1))
	keys := i18n.T("Enter weiter · i Inventar")
	if !a.Open {
		keys = i18n.T("↑↓ wählen · Esc zurück")
	}
	if len(a.Loot) > 0 {
		keys = i18n.T("↑↓ wählen · Enter aufnehmen · a alles aufnehmen · i Inventar · Esc weiter")
	}
	foot := []string{""}
	switch {
	case g.S.UI.Confirm == game.ScrAfter:
		foot = append(foot, wr(st.danger, i18n.T("Es liegt noch Beute da. Esc noch einmal lässt sie liegen."), iw)...)
	case a.Full:
		foot = append(foot, wr(st.danger, i18n.T("Das passt nicht mehr ins Gepäck. Im Inventar Platz schaffen, Esc führt hierher zurück."), iw)...)
	default:
		foot = append(foot, st.muted.Render(ansi.Truncate(fmt.Sprintf(i18n.T("Gepäck: %d von %d Plätzen · %s von %s kg"), len(g.S.Hero.Inv), game.MaxInv, kg(g.S.Hero.Load()), kg(g.S.Hero.Carry())), iw, "…")))
	}
	foot = append(foot, st.keyRows(st.muted, keys, iw)...)
	room := max(4, n-len(head)-len(foot))

	left := append([]string{}, gain...)
	if len(left) > 0 && len(left)+1+len(stats) <= room {
		left = append(left, "")
	}
	left = append(left, stats...)
	if len(a.Foes) > 0 {
		if p := bigEnemy(g, a.Foes[0].Enemy, st.base, leftW, room-len(left)-1); p != nil && len(left)+len(p)+1 <= room {
			left = append(append(append([]string{}, p...), ""), left...)
		}
	}

	var right []string
	switch {
	case len(rows) == 0 && a.Won:
		right = wr(st.muted, i18n.T("Diesmal lag nichts Brauchbares dabei."), rightW)
	case len(rows) > 0:
		lab := i18n.T("Beute")
		if len(a.Loot) == 0 {
			lab = i18n.T("Aufgenommen")
		}
		right = append(right, st.accent.Render(lab))
		listH := min(len(rows), max(3, room/3))
		first := max(0, min(sel-listH/2, len(rows)-listH))
		for i := first; i < first+listH; i++ {
			mark := "  "
			if i == sel {
				mark = st.accent.Render("▶ ")
			}
			l, tag := mark+itemLabel(rows[i], st), verdictTag(g, rows[i], st)
			if i >= len(a.Loot) {
				l, tag = l+st.ok.Render(" ✓"), ""
			}
			right = append(right, st.pick(i == sel, tagged(l, tag, rightW), rightW, NoTab, i))
		}
		if more := len(rows) - listH; more > 0 {
			right = append(right, st.muted.Render(fmt.Sprintf(i18n.T("  ↑↓ %d weitere"), more)))
		}
		it := rows[sel]
		right = append(right, "")
		detail := itemDetail(it, rightW, st)
		if it.Spell != "" {
			detail = append(detail, scrollStatus(g, it, rightW, st))
		}
		if p := itemPic(it, st.base); p != nil && rightW >= SpriteCols+36 {
			// Bild links, Angaben rechts daneben
			detail = joinH(p, itemDetail(it, rightW-SpriteCols-2, st), 2)
		}
		right = append(right, detail...)
		if sel < len(a.Loot) && !it.BaseOf().IsUse() {
			if c := compareLines(g, it, rightW, st); len(right)+1+len(c) <= room {
				right = append(append(right, ""), c...)
			}
		}
	}
	// die letzten Züge, wenn rechts noch Platz ist
	var last []string
	for _, e := range a.Last {
		last = append(last, wr(st.muted, entryText(e), rightW)...)
	}
	if len(last) > 0 && len(right)+2+len(last) <= room {
		right = append(append(append(right, ""), st.accent.Render(i18n.T("Die letzten Züge"))), last...)
	}
	lines := append(head, joinH(left, right, 3)...)
	return frame(steady(lines, foot, n), iw, title, st, o)
}
