package view

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Bestiarium (B): links alle Wesen, rechts das gewählte mit Bild. Mit jedem
// Sieg füllt sich die Seite.

func diceText(d content.Dice) string {
	s := fmt.Sprintf(i18n.T("%dW%d"), max(1, d.N), d.Die)
	if d.Bonus != 0 {
		s += signed(d.Bonus)
	}
	return s
}

func habitat(e content.Enemy) string {
	var bs []string
	for _, k := range e.Biomes {
		if b, ok := game.BiomeOfKey(k); ok {
			bs = append(bs, BiomeName(b))
		} else if k == "gruft" {
			bs = append(bs, i18n.T("Gewölbe"))
		}
	}
	s := strings.Join(bs, ", ")
	if e.Boss && s == "" {
		s = i18n.T("tief in den Gewölben")
	}
	if s == "" {
		s = i18n.T("im Gefolge der Fraktionen")
	}
	if e.Night {
		s += " · " + i18n.T("nur nachts")
	}
	return s
}

func beastDetail(g *game.Game, r game.BeastRow, w, h int, pic bool, st sty) []string {
	e := r.Enemy
	var out []string
	add := func(s lipgloss.Style, text string) {
		for _, l := range wrap(text, w) {
			out = append(out, s.Render(l))
		}
	}
	kind := fmt.Sprintf(i18n.T("Stufe %d"), e.Level)
	if e.Boss {
		kind += " · " + i18n.T("Herr")
	}
	if !r.Known {
		out = append(out, st.muted.Render("? ? ?"))
		if pic {
			out = append(out, Art{ID: e.ID, Shadow: true}.large(w, h-8, st.base, func() []string {
				return shadowLines(e.ID, st.base, st.base.mix(toRGB(st.border.GetForeground()), 0.55))
			})...)
		}
		add(st.muted, kind)
		out = append(out, "")
		add(st.text, i18n.T("Lebt: ")+habitat(e))
		add(st.muted, i18n.T("Begegne ihm im Kampf, dann steht hier mehr."))
		return out
	}
	style := st.gold
	if e.Boss {
		style = st.danger
	}
	add(style, e.Glyph+" "+e.Name.S())
	if pic {
		out = append(out, bigEnemy(g, e.ID, st.base, w, h-19)...)
	}
	d := g.Danger(e.Level, e.Boss)
	add(st.muted, kind)
	add(dangerStyle(d), fmt.Sprintf(i18n.T("Für dich: %s"), dangerName(d)))
	if s := e.Lore.S(); s != "" {
		out = append(out, "")
		add(st.text, "„"+s+"“")
	}
	out = append(out, "")
	add(st.text, i18n.T("Lebt: ")+habitat(e))
	if len(e.Vuln) > 0 {
		add(st.ok, "▲ "+i18n.T("anfällig für ")+elements(e.Vuln))
	}
	if len(e.Resist) > 0 {
		add(st.danger, "▼ "+i18n.T("widersteht ")+elements(e.Resist))
	}
	if r.Find.N > 0 {
		add(st.text, fmt.Sprintf(i18n.T("Leben %d · Rüstung %d · Treffer %s · Schaden %s"), e.HP, e.AC, signed(e.Hit), diceText(e.Dmg)))
		reach := i18n.T("Nahkampf")
		if e.Range > 1 {
			reach = fmt.Sprintf(i18n.T("schießt bis zu %d Felder weit"), e.Range)
		}
		add(st.text, fmt.Sprintf(i18n.T("%s · Tempo %d"), reach, e.Speed))
		if e.Role != "" {
			add(st.accent, roleName(e.Role)+": "+roleText(e.Role))
		}
		if e.Telegraph != nil {
			add(st.gold, fmt.Sprintf(i18n.T("Holt aus: %s"), e.Telegraph.Name.S()))
		}
	} else {
		add(st.muted, i18n.T("Besiege eines, um seine Werte zu kennen."))
	}
	out = append(out, "")
	if n := r.Find.N; n >= game.BeastMaster {
		add(st.ok, fmt.Sprintf(i18n.T("✓ Kenner: Du findest die Lücken, seine Rüstung zählt 1 weniger. Siege: %d"), n))
	} else if !e.Boss {
		out = append(out, barLoss(i18n.T("Kenner "), n, 0, game.BeastMaster, min(w, 34), st.gold, st))
	} else if n > 0 {
		add(st.ok, fmt.Sprintf(i18n.T("Siege: %d"), n))
	}
	add(st.muted, fmt.Sprintf(i18n.T("Zuerst gesehen von %s, Tag %d"), r.Find.Hero, r.Find.Day))
	return out
}

func beastScreen(g *game.Game, w, h int, st sty, o Options) []string {
	iw := min(w-4, 116)
	rows, known, total := g.Beasts()
	sel := min(max(g.S.UI.Sel, 0), len(rows)-1)
	master := 0
	for _, r := range rows {
		if r.Find.N >= game.BeastMaster {
			master++
		}
	}
	head := st.gold.Render(fmt.Sprintf(i18n.T("Begegnet %d von %d"), known, total)) + st.muted.Render(fmt.Sprintf(i18n.T(" · Kenner von %d Arten"), master))
	foot := append([]string{""}, st.keyRows(st.muted, i18n.T("↑↓ wählen · Bild↑↓ blättern · Esc zurück"), iw)...)
	bodyH := max(1, h-2-2-len(foot))
	leftW := min(48, max(16, iw*2/5))
	rightW := iw - leftW - 3
	first := max(0, min(sel-bodyH/2, len(rows)-bodyH))
	var left []string
	for i := first; i < min(len(rows), first+bodyH); i++ {
		r := rows[i]
		mark := "  "
		if i == sel {
			mark = st.accent.Render("▶ ")
		}
		name, tag := st.muted.Render("? ? ?"), st.muted.Render(fmt.Sprintf(i18n.T("Stufe %d"), r.Enemy.Level))
		if r.Known {
			ns := st.text
			if r.Enemy.Boss {
				ns = st.danger
			}
			name = ns.Render(r.Enemy.Name.S())
			switch {
			case r.Find.N >= game.BeastMaster:
				tag = st.ok.Render(fmt.Sprintf("✓ %d×", r.Find.N))
			case r.Find.N > 0:
				tag = st.gold.Render(fmt.Sprintf("%d×", r.Find.N))
			}
		}
		left = append(left, st.pick(i == sel, tagged(mark+name, tag, leftW), leftW, NoTab, i))
	}
	right := beastDetail(g, rows[sel], rightW, bodyH, bodyH >= 26 && rightW >= SpriteCols, st)
	lines := append([]string{head, ""}, joinH(steady(left, []string{strings.Repeat(" ", leftW)}, bodyH), right[:min(len(right), bodyH)], 3)...)
	return frame(steady(lines, foot, h-2), iw, i18n.T("Bestiarium · B"), st, o)
}
