package view

import (
	"fmt"

	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Spuren der Mitspieler: Grab mit Geist und beschriebener Stein.

var (
	shadeFg = hexc("#7dcfff")
	stoneFg = hexc("#bb9af7")
)

func shadeName(s game.Shade) string { return fmt.Sprintf(i18n.T("%s, Geist"), s.Name) }

// markText: „Grab von Brun (Mara)“ bzw. Denkmal, wenn der Held überlebt hat.
func markText(s game.Shade) string {
	if s.End != game.EndDeath {
		return fmt.Sprintf(i18n.T("Denkmal für %s (%s)"), s.Name, s.Player)
	}
	return fmt.Sprintf(i18n.T("Grab von %s (%s)"), s.Name, s.Player)
}

func traceText(t game.Trace) string {
	if t.Note != nil {
		return fmt.Sprintf(i18n.T("Beschriebener Stein von %s"), t.Note.Player)
	}
	return markText(*t.Shade)
}

// traceLine: Spur auf dem Feld oder in Sichtweite (Kasten „Hier“).
func traceLine(g *game.Game) string {
	best, line := 7, ""
	for _, t := range g.Traces() {
		d := game.Dist(g.S.Pos, t.P)
		if d >= best || !g.Visible(t.P.X, t.P.Y) {
			continue
		}
		best, line = d, traceText(t)
		if d > 0 {
			line += fmt.Sprintf(i18n.T(", %s Richtung %s"), fields(d), DirName(game.DirKey(t.P.X-g.S.Pos.X, t.P.Y-g.S.Pos.Y)))
		}
	}
	return line
}

func traceReady(g *game.Game) bool { _, ok := g.TraceHere(); return ok }

func traceEntry(e game.Entry) string {
	switch e.Kind {
	case game.EvShadeWatch:
		return fmt.Sprintf(i18n.T("Du hältst Totenwache für %s von %s. Du stehst gestärkt auf."), e.Arg, e.Arg2)
	case game.EvShadeWon:
		return fmt.Sprintf(i18n.T("Der Geist von %s findet Ruhe. %s wäre stolz."), e.Arg, e.Arg2)
	case game.EvStone:
		return fmt.Sprintf(i18n.T("Eine Nachricht von %s auf einem Stein. Sie macht dir Mut."), e.Arg)
	case game.EvParcel:
		return fmt.Sprintf(i18n.T("Der Rabe von %s bringt: %s."), e.Arg2, itemArg(e.Arg))
	case game.EvParcelOut:
		return fmt.Sprintf(i18n.T("Ein Rabe trägt %s zu %s."), itemArg(e.Arg), e.Arg2)
	}
	return ""
}

func traceScreen(g *game.Game, w, h int, st sty, o Options) []string {
	t, _ := g.TraceHere()
	h = min(h, 22)
	iw := min(w-4, 84)
	add := func(out []string, s lipgloss.Style, x string, w int) []string {
		for _, l := range wrap(x, max(4, w)) {
			out = append(out, s.Render(l))
		}
		return out
	}
	if n := t.Note; n != nil {
		foot := append([]string{""}, st.keyRows(st.muted, i18n.T("Enter weitergehen"), iw)...)
		tw := iw
		pic := h >= 14 && iw >= SpriteCols+24
		if pic {
			tw = iw - SpriteCols - 3
		}
		var out []string
		out = add(out, st.accent, traceText(t), tw)
		out = append(out, "")
		out = add(out, st.gold, i18n.T("„")+n.Text+i18n.T("“"), tw)
		out = append(out, "")
		by := n.At.Local().Format("02.01.2006")
		if n.Hero != "" {
			by = n.Hero + " · " + by
		}
		out = add(out, st.muted, by, tw)
		out = add(out, st.ok, i18n.T("Die Worte machen dir Mut: Kraft und Erfahrung kehren ein Stück zurück."), tw)
		if pic {
			out = joinH(spriteLines("n/g_stein", st.base), out, 3)
		}
		return frame(steady(out, foot, h-2), iw, i18n.T("Stein am Weg"), st, o)
	}
	s := *t.Shade
	foot := append([]string{""}, st.keyRows(st.muted, i18n.T("↑↓ wählen · Enter tun · Esc weitergehen"), iw)...)
	room := h - 2 - len(foot)
	r := s.Report()
	var out []string
	face := faceRows(ghostly(content.Look{Race: s.Race, Class: s.Class}), st.base)
	pic := iw >= SpriteCols+24 && room >= len(face)+7
	tw := iw
	if pic {
		tw = iw - SpriteCols - 3
	}
	out = add(out, st.accent, markText(s), tw)
	out = add(out, st.text, fmt.Sprintf(i18n.T("%s · %s · Stufe %d"), RaceName(s.Race), ClassName(s.Class), s.Level), tw)
	out = add(out, st.text, causeText(r), tw)
	if room >= 14 {
		out = add(out, st.gold, i18n.T("„")+epitaph(s.Epitaph)+i18n.T("“"), tw)
	}
	if pic {
		out = joinH(face, out, 3)
	}
	out = append(out, "")
	sel := g.S.UI.Sel
	wait := g.ShadeWaits()
	short := g.S.Hero.Salt < g.WatchPrice()
	opts := []struct {
		name, desc string
		off        bool
	}{
		{i18n.T("Totenwache halten"), fmt.Sprintf(i18n.T("%d Salz (du hast %d), 2 Stunden. Du bist danach ganz erholt und bekommst %d Erfahrung."), g.WatchPrice(), g.S.Hero.Salt, g.WatchXP()), wait || short},
		{i18n.T("Den Geist fordern"), fmt.Sprintf(i18n.T("Ein ernster Kampf gegen einen Geist auf Stufe %d. Besiegst du ihn, lässt er ein gutes Stück zurück."), g.ShadeLevel()), wait},
		{i18n.T("Weitergehen"), i18n.T("Das Grab bleibt, wo es ist."), false},
	}
	for i, x := range opts {
		style := st.text
		mark := "  "
		if i == sel {
			mark, style = "▶ ", st.gold
		}
		if x.off {
			style = st.muted
		}
		out = append(out, st.pick(i == sel, mark+style.Render(fmt.Sprintf("%d %s", i+1, x.name)), iw, NoTab, i))
	}
	if sel >= 0 && sel < len(opts) {
		out = add(out, st.muted, opts[sel].desc, iw)
		switch {
		case wait && sel != game.TraceLeave:
			out = add(out, st.danger, i18n.T("Heute hast du schon bei einem Geist verweilt. Morgen wieder."), iw)
		case short && sel == game.TraceWatch:
			out = add(out, st.danger, i18n.T("Dafür fehlt dir das Salz."), iw)
		}
	}
	return frame(steady(out, foot, h-2), iw, i18n.T("Grab am Weg"), st, o)
}
