package view

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Aufträge mit Folgen: Bild und Lage oben, darunter die Möglichkeiten mit
// allem, was sofort sicher ist. Was später kommt, bleibt offen.

// outcomeText: Wirkung in Worten, leer wenn nichts Greifbares geschieht.
func outcomeText(g *game.Game, o content.Outcome, item string) string {
	var p []string
	if o.Salt != 0 {
		p = append(p, fmt.Sprintf(i18n.T("%+d Salz"), g.FateSalt(o.Salt)))
	}
	for _, r := range o.Rep {
		p = append(p, fmt.Sprintf(i18n.T("%s: %+d Ruf"), FactionName(r.F), r.N))
	}
	if item != "" {
		p = append(p, itemArg(item))
	}
	if o.Secret {
		p = append(p, i18n.T("ein neuer Ort auf der Karte"))
	}
	if s, ok := content.Get().Story(o.Quest); ok && o.Quest != "" {
		p = append(p, fmt.Sprintf(i18n.T("neuer Auftrag „%s“ (%s)"), s.Name.S(), FactionName(s.Giver)))
	}
	if o.Foes != "" {
		p = append(p, fmt.Sprintf(i18n.T("Kampf gegen: %s"), FactionName(o.Foes)))
	}
	return strings.Join(p, " · ")
}

func fateName(story string) string {
	s, _ := content.Get().Story(story)
	return s.Name.S()
}

// fateScreen: Entscheidung, Ergebnis der Wahl oder spätere Folge.
func fateScreen(g *game.Game, w, h int, st sty, o Options) []string {
	iw := min(w-4, 84)
	var title, keys, story string
	var top, body []string
	add := func(dst *[]string, s interface{ Render(...string) string }, x string, w int) {
		for _, l := range wrap(x, max(4, w)) {
			*dst = append(*dst, s.Render(l))
		}
	}
	const pic = 19 // Bild und Abstand
	tw := iw
	wide := iw >= 48 && h >= 18
	if wide {
		tw = iw - pic
	}
	pending, open := g.PendingFate()
	switch {
	case g.S.UI.Screen == game.ScrFate && g.S.UI.Side == 0 && open:
		story, title = pending.Story, i18n.T("Deine Entscheidung")
		add(&top, st.gold, fateName(story), tw)
		top = append(top, "")
		add(&top, st.text, pending.Text.S(), tw)
		sel := min(max(g.S.UI.Sel, 0), len(pending.Opts)-1)
		for i, op := range pending.Opts {
			mark, name := "  ", st.text
			if i == sel {
				mark, name = st.accent.Render("▶ "), st.accent
			}
			body = append(body, st.pick(i == sel, mark+st.key.Render(strconv.Itoa(i+1))+" "+name.Render(op.Name.S()), iw, NoTab, i))
			now := outcomeText(g, op.Now, "")
			if now == "" {
				now = i18n.T("nichts")
			}
			for _, l := range wrap(i18n.T("Sofort: ")+now, max(4, iw-6)) {
				body = append(body, st.pick(i == sel, "      "+st.muted.Render(l), iw, NoTab, i))
			}
			if h >= 24 {
				body = append(body, "")
			}
		}
		if h < 24 {
			body = append(body, "")
		}
		add(&body, st.muted, i18n.T("Was später daraus wird, weiß noch niemand. Eine Entscheidung gilt für immer."), iw)
		keys = i18n.T("↑↓ wählen · Enter entscheiden · Esc später")
	default:
		f, _ := g.LastFate()
		d, op, ok := f.Data()
		if !ok {
			return nil
		}
		story, title = d.Story, i18n.T("So hast du entschieden")
		text, eff := op.Say.S(), op.Now
		keys = i18n.T("Enter weiter")
		if g.S.UI.Screen == game.ScrEcho {
			title, text, eff = i18n.T("Die Folge deiner Entscheidung"), op.Later.Text.S(), op.Later
			if eff.Foes != "" {
				keys = i18n.T("Enter kämpfen")
			}
		}
		add(&top, st.gold, fateName(story), tw)
		add(&top, st.muted, fmt.Sprintf(i18n.T("Tag %d: %s"), f.Day, op.Name.S()), tw)
		top = append(top, "")
		add(&top, st.text, text, tw)
		if s := outcomeText(g, eff, f.Item); s != "" {
			tone := st.ok
			if eff.Foes != "" || len(eff.Rep) > 0 && eff.Rep[0].N < 0 && eff.Salt <= 0 && f.Item == "" {
				tone = st.danger
			}
			add(&body, tone, s, iw)
		}
		if g.S.UI.Screen == game.ScrFate {
			add(&body, st.muted, i18n.T("Die Sache ist noch nicht zu Ende. In ein paar Tagen hörst du davon."), iw)
		}
	}
	rows := min(h, 26)
	if g.S.UI.Screen == game.ScrEcho || g.S.UI.Side == 1 {
		rows = min(h, 18) // nur lesen: kleiner Kasten
	}
	var lines []string
	if wide {
		lines = joinH(steady(spriteLines("n/w_"+story, st.base), nil, max(6, len(top))), top, 3)
	} else {
		lines = top
	}
	lines = append(append(lines, ""), body...)
	foot := append([]string{""}, st.keyRows(st.muted, keys, iw)...)
	if !wide && len(lines) > h-2-len(foot) { // eng: die Wahl geht vor
		lines = body
	}
	return frame(steady(lines, foot, rows-2), iw, title, st, o)
}

// fateRow: Zeile in der Liste der Folgen.
func fateRow(f game.Fate) string {
	if _, _, ok := f.Data(); !ok {
		return ""
	}
	return fateName(f.Story)
}

// fateDetail: rechte Spalte zu einer Entscheidung.
func fateDetail(g *game.Game, f game.Fate, w int, st sty) []string {
	d, op, ok := f.Data()
	if !ok {
		return nil
	}
	var out []string
	add := func(s interface{ Render(...string) string }, x string) {
		for _, l := range wrap(x, w) {
			out = append(out, s.Render(l))
		}
	}
	add(st.gold, fateName(f.Story))
	add(st.text, d.Text.S())
	out = append(out, "")
	add(st.accent, fmt.Sprintf(i18n.T("Tag %d: %s"), f.Day, op.Name.S()))
	add(st.text, op.Say.S())
	out = append(out, "")
	if !f.Told {
		add(st.muted, i18n.T("Die Folge steht noch aus."))
		return out
	}
	add(st.accent, i18n.T("Was daraus wurde"))
	add(st.text, op.Later.Text.S())
	if s := outcomeText(g, op.Later, f.Item); s != "" {
		add(st.muted, s)
	}
	return out
}

// fateEntry: Protokoll zu Entscheidungen und Folgen.
func fateEntry(e game.Entry) string {
	n, err := strconv.Atoi(e.Arg2)
	_, op, ok := game.Fate{Story: e.Arg, Opt: n}.Data()
	if err != nil || !ok {
		return ""
	}
	switch e.Kind {
	case game.EvFate:
		return fmt.Sprintf(i18n.T("Entschieden: %s. %s"), op.Name.S(), op.Say.S())
	case game.EvFateLater:
		return op.Later.Text.S()
	}
	return ""
}
