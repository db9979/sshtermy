package view

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Der Gefährte (C): in der Taverne die Auswahl, unterwegs Werte, Befehl und
// Entlassung. Im Kampf eine Zeile mit Leben und Befehl.

// palPlate: Feld des Gefährten im Kampf.
var palPlate = hexc("#7fb069")

func palKind(id string) string {
	p, _ := content.Get().Pal(id)
	return p.Name.S()
}

func palModeName(m string) string {
	switch m {
	case game.PalGuard:
		return i18n.T("beschützen")
	case game.PalStay:
		return i18n.T("draußen warten")
	}
	return i18n.T("angreifen")
}

func palModeText(m string) string {
	switch m {
	case game.PalGuard:
		return i18n.T("Bleibt bei dir und schlägt, wer dir am nächsten ist.")
	case game.PalStay:
		return i18n.T("Kämpft nicht mit. Alle Erfahrung gehört dir, Herren bleiben wie sie sind.")
	}
	return i18n.T("Geht mit dir auf dein Ziel los.")
}

// trustBar: ♥♥♥·· für das Vertrauen.
func trustBar(n int, o Options) string {
	full, empty := "♥", "·"
	if o.Plain {
		full, empty = "#", "-"
	}
	return strings.Repeat(full, n) + strings.Repeat(empty, game.TrustMax-n)
}

// palCard: Bild und Werte eines Gefährten.
func palCard(g *game.Game, p game.Pal, hired bool, w int, pic bool, st sty, o Options) []string {
	c, _ := content.Get().Pal(p.Kind)
	s := g.PalStats(p)
	var out []string
	add := func(style func(...string) string, s string) {
		for _, l := range wrap(s, w) {
			out = append(out, style(l))
		}
	}
	add(st.gold.Render, p.Name+" · "+c.Name.S())
	if pic {
		out = append(out, st.pic("c/"+p.Kind, w)...)
	}
	add(st.text.Render, c.Desc.S())
	out = append(out, "")
	add(st.text.Render, fmt.Sprintf(i18n.T("Stufe %d · Leben %d · Rüstung %d"), g.PalLevel(), s.HP, s.AC))
	reach := i18n.T("Nahkampf")
	if c.Range > 1 {
		reach = fmt.Sprintf(i18n.T("bis zu %d Felder weit"), c.Range)
	}
	add(st.text.Render, fmt.Sprintf(i18n.T("Treffer %s · Schaden %d–%d · %s · Tempo %d"), signed(s.Hit), s.Dice[0]+s.Bonus, s.Dice[0]*s.Dice[1]+s.Bonus, reach, c.Speed))
	if hired {
		if g.PalReady() {
			out = append(out, bar(i18n.T("LP "), p.HP, s.HP, min(w, 34), st.ok, st))
		} else {
			add(st.danger.Render, fmt.Sprintf(i18n.T("Verletzt, noch %d Stunden"), max(1, (p.Until-g.S.Minute+59)/60)))
		}
		add(st.gold.Render, fmt.Sprintf(i18n.T("Vertrauen %s · gemeinsame Siege %d"), trustBar(p.Trust(), o), p.Wins))
	}
	out = append(out, "")
	add(st.muted.Render, fmt.Sprintf(i18n.T("Lohn %d Salz am Tag, dazu %d %% deiner Erfahrung. Herren haben %d %% mehr Leben, wenn ihr zu zweit kommt."), g.PalWage(p.Kind), game.PalXP, game.PalLords))
	return out
}

func palScreen(g *game.Game, w, h int, st sty, o Options) []string {
	iw := roomW(w, 104)
	h = min(h, 30)
	pal := g.S.Hero.Pal
	offers := g.PalOffers()
	var left, right []string
	keys := i18n.T("Esc zurück")
	leftW := min(44, max(18, iw*2/5))
	rightW := iw - leftW - 3
	if iw < 60 {
		leftW, rightW = iw, iw
	}
	pic := h >= 22
	add := func(style func(...string) string, s string) {
		for _, l := range wrap(s, leftW) {
			left = append(left, style(l))
		}
	}
	sel := max(0, g.S.UI.Sel)
	row := func(i int, name, note string) {
		mark := "  "
		style := st.text
		if i == sel {
			mark, style = st.accent.Render("▶ "), st.gold
		}
		l := mark + style.Render(ansi.Truncate(name, max(4, leftW-2-ansi.StringWidth(note)-1), "…"))
		if note != "" {
			l += strings.Repeat(" ", max(1, leftW-ansi.StringWidth(l)-ansi.StringWidth(note))) + st.muted.Render(note)
		}
		left = append(left, st.pick(i == sel, l, leftW, NoTab, i))
	}
	switch {
	case pal != nil:
		sel = min(sel, len(game.PalModes)-1)
		add(st.accent.Render, i18n.T("Befehl im Kampf"))
		for i, m := range game.PalModes {
			note := ""
			if m == pal.Mode {
				note = i18n.T("gilt")
			}
			row(i, palModeName(m), note)
		}
		left = append(left, "")
		add(st.muted.Render, palModeText(game.PalModes[sel]))
		right = palCard(g, *pal, true, rightW, pic, st, o)
		keys = i18n.T("↑↓ wählen · Enter befehlen · x entlassen · Esc zurück")
		if g.S.UI.Confirm != "" {
			keys = i18n.T("x noch einmal: wirklich entlassen · Esc zurück")
		}
	case len(offers) > 0:
		sel = min(sel, len(offers)-1)
		add(st.accent.Render, i18n.T("Diese Woche suchen Arbeit"))
		for i, p := range offers {
			row(i, p.Name+", "+palKind(p.Kind), fmt.Sprintf(i18n.T("%d Salz"), g.PalHire(p.Kind)))
		}
		left = append(left, "")
		cost := g.PalHire(offers[sel].Kind)
		style := st.ok
		if g.S.Hero.Salt < cost {
			style = st.danger
		}
		add(style.Render, fmt.Sprintf(i18n.T("Handgeld %d Salz, du hast %d."), cost, g.S.Hero.Salt))
		right = palCard(g, offers[sel], false, rightW, pic, st, o)
		keys = i18n.T("↑↓ wählen · Enter anwerben · Esc zurück")
	default:
		add(st.text.Render, i18n.T("Du bist allein unterwegs."))
		left = append(left, "")
		add(st.muted.Render, i18n.T("In jeder Taverne suchen Leute Arbeit, jede Woche andere. Sprich mit dem Wirt."))
		if pic && iw >= 60 {
			right = palWanted(rightW, h-4, st)
		}
	}
	foot := append([]string{""}, st.keyRows(st.muted, keys, iw)...)
	lines := left
	if iw >= 60 {
		lines = joinH(steady(left, nil, h-2-len(foot)), right, 3)
	} else if len(right) > 0 {
		lines = append(append(left, ""), right...)
	}
	return frame(steady(lines, foot, h-2), iw, i18n.T("Gefährte"), st, o)
}

// palLine: Zeile im Kampf.
func palLines(g *game.Game, w int, st sty) []string {
	p := g.S.Hero.Pal
	if p == nil || g.S.Battle.Pal == nil {
		return nil
	}
	out := []string{st.ok.Render(ansi.Truncate(p.Name+" · "+palKind(p.Kind), w, "…")),
		bar(i18n.T("LP "), p.HP, g.PalStats(*p).HP, w, st.ok, st)}
	return append(out, st.keyRows(st.muted, "C "+i18n.T("Befehl: ")+palModeName(p.Mode), w)...)
}

// palEntry: Protokoll zum Gefährten.
func palEntry(e game.Entry) string {
	foe, n, _ := strings.Cut(e.Arg2, "|")
	switch e.Kind {
	case game.EvPalJoin:
		return fmt.Sprintf(i18n.T("%s (%s) zieht mit dir."), e.Arg, palKind(e.Arg2))
	case game.EvPalLeave:
		if e.Arg2 == "wage" {
			return fmt.Sprintf(i18n.T("Kein Salz für den Lohn: %s geht eigene Wege."), e.Arg)
		}
		return fmt.Sprintf(i18n.T("Du verabschiedest dich von %s."), e.Arg)
	case game.EvPalHit:
		return fmt.Sprintf(i18n.T("%s trifft %s: %s Schaden."), e.Arg, EnemyName(foe), n)
	case game.EvPalMiss:
		return fmt.Sprintf(i18n.T("%s verfehlt %s."), e.Arg, EnemyName(foe))
	case game.EvPalHurt:
		return fmt.Sprintf(i18n.T("%s trifft %s: %s Schaden."), EnemyName(foe), e.Arg, n)
	case game.EvPalHeal:
		return fmt.Sprintf(i18n.T("%s verbindet dich: %s Lebenspunkte."), e.Arg, e.Arg2)
	case game.EvPalDown:
		return fmt.Sprintf(i18n.T("%s geht zu Boden und braucht einen Tag Ruhe."), e.Arg)
	case game.EvPalDead:
		return fmt.Sprintf(i18n.T("%s ist gefallen, erschlagen von %s."), e.Arg, EnemyName(foe))
	case game.EvPalTrust:
		return fmt.Sprintf(i18n.T("%s vertraut dir mehr (%s von %d)."), e.Arg, e.Arg2, game.TrustMax)
	case game.EvPalMode:
		return fmt.Sprintf(i18n.T("Du rufst %s zu: %s!"), e.Arg, palModeName(e.Arg2))
	}
	return ""
}

// palWanted: wer sich anwerben lässt, als Bilder mit Namen und Lohn.
func palWanted(w, room int, st sty) []string {
	const cols, rows, gap = 18, 9, 2
	n := max(1, (w+gap)/(cols+gap))
	var out, line []string
	k := 0
	for _, p := range content.Get().Pals {
		pic := Art{ID: "c/" + p.ID, Cols: cols, Rows: rows}.lines(st.base)
		if pic == nil {
			return nil
		}
		name := st.gold.Render(ansi.Truncate(p.Name.S(), cols, "…"))
		cell := append(append([]string{}, pic...), name+strings.Repeat(" ", max(0, cols-ansi.StringWidth(name))), "")
		if k == n {
			out, line, k = append(out, line...), nil, 0
			if len(out)+rows+2 > room {
				return out
			}
		}
		if line == nil {
			line = cell
		} else {
			line = joinH(line, cell, gap)
		}
		k++
	}
	return append(out, line...)
}
