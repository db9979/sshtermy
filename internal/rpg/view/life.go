package view

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Lebenslauf (L): oben der Weg als Kurve (Zeit nach rechts, Stufe nach oben),
// darunter jeder Augenblick mit Tag.

func lifeText(g *game.Game, e game.Entry) string {
	switch e.Kind {
	case game.EvLevel:
		return fmt.Sprintf(i18n.T("Stufe %s erreicht"), e.Arg)
	case game.EvFirst:
		return fmt.Sprintf(i18n.T("Zum ersten Mal in %s (%s)"), e.Arg, KindName(world.PlaceKind(e.Arg2)))
	case game.EvAct:
		return actTitle(e.Arg)
	case game.EvChapter:
		return e.Arg
	case game.EvMaster:
		return fmt.Sprintf(i18n.T("Kennt jetzt jede Schwäche: %s"), EnemyName(e.Arg))
	case game.EvFind:
		return i18n.T("Besonderer Fund: ") + itemArg(e.Arg)
	case game.EvWake:
		return i18n.T("Dem Tod entkommen: ") + entryText(e)
	}
	return keyHint.ReplaceAllString(entryText(e), "") // ohne „(g)“ u. ä.
}

// keyHint: Tastenhinweis im Protokolltext.
var keyHint = regexp.MustCompile(` \([a-zA-Z]\)`)

// lifeMark: Zeichen und Farbe eines Augenblicks.
func lifeMark(kind string) (string, rgb) {
	switch kind {
	case game.EvHero, game.EvFirst:
		return "○", hexc("#7dcfff")
	case game.EvLevel, game.EvMaster, game.EvMutate, game.EvMutCure:
		return "▲", hexc("#9ece6a")
	case game.EvBossDown, game.EvGuardDown, game.EvNemesisDown, game.EvLeadDown, game.EvDuel, game.EvDuelWon, game.EvDeepLord, game.EvAbyssLord:
		return "♠", hexc("#ff7a93")
	case game.EvTrophy:
		return "◆", hexc("#7dcfff")
	case game.EvFind, game.EvWord, game.EvInherit:
		return "◆", hexc("#e0af68")
	case game.EvWake, game.EvHanged:
		return "†", hexc("#c0caf5")
	}
	return "●", hexc("#bb9af7")
}

// lifeGraph: Stufenkurve mit Marken, die gewählte Stelle hell.
func lifeGraph(g *game.Game, sel, w, h int, st sty) []string {
	h0 := &g.S.Hero
	c := newCanvas(w, h)
	ls := h0.Life
	from := ls[0].Minute
	span := max(1, g.S.Minute-from)
	at := func(m int64) int { return int((m - from) * int64(w-3) / span) }
	top := max(4, h0.Level)
	yOf := func(l int) int { return 2*h - 2 - (l-1)*(2*h-5)/max(1, top-1) }
	line := hexc("#e0af68")
	fill := st.base.mix(line, 0.22)
	i := 0
	for x := range w - 2 {
		for i+1 < len(ls) && at(ls[i+1].Minute) <= x {
			i++
		}
		y := yOf(h0.LifeLevel(i))
		c.rect(x, y+1, x, 2*h-1, fill)
		c.set(x, y, line)
	}
	mark := func(i int, on bool) {
		_, col := lifeMark(ls[i].Kind)
		x, y := at(ls[i].Minute), yOf(h0.LifeLevel(i))
		if on {
			c.rect(x, 0, x, 2*h-1, st.base.mix(hexc("#ffffff"), 0.75))
			c.rect(x-1, y-1, x+1, y+1, hexc("#ffffff"))
		}
		c.set(x, y, col)
		if !on {
			c.set(x, y-1, col)
		}
	}
	for i := range ls {
		if ls[i].Kind != game.EvLevel && ls[i].Kind != game.EvFirst {
			mark(i, false)
		}
	}
	mark(sel, true)
	return c.rows(st.base)
}

func lifeScreen(g *game.Game, w, h int, st sty, o Options) []string {
	iw := min(w-4, 104)
	hero := &g.S.Hero
	foot := append([]string{""}, st.keyRows(st.muted, i18n.T("↑↓ wählen · Bild↑↓ blättern · Esc zurück"), iw)...)
	lines := []string{st.gold.Render(hero.Name) + st.muted.Render(" · "+heroTitle(hero)), ""}
	ls := hero.Life
	if len(ls) == 0 {
		for _, l := range wrap(i18n.T("Noch nichts Denkwürdiges. Das ändert sich schnell."), iw) {
			lines = append(lines, st.muted.Render(l))
		}
		return frame(steady(lines, foot, h-2), iw, i18n.T("Lebenslauf · L"), st, o)
	}
	sel := min(max(g.S.UI.Sel, 0), len(ls)-1)
	if room := h - 2 - len(foot) - 2; room >= 16 && iw >= 40 {
		gh := min(9, room/3)
		pic, any := lifePic(hero, sel, st)
		if any && room >= 2*eventRows && iw >= 2*eventCols {
			gw := iw - eventCols - 3
			lines = append(lines, joinH(steady(lifeGraph(g, sel, gw, eventRows, st), nil, eventRows), steady(pic, nil, eventRows), 3)...)
		} else {
			lines = append(lines, lifeGraph(g, sel, iw, gh, st)...)
		}
		a, b := fmt.Sprintf(i18n.T("Tag %d"), ls[0].Minute/(24*60)+1), fmt.Sprintf(i18n.T("Tag %d"), g.Day())
		lines = append(lines, tagged(st.muted.Render(a+" · "+i18n.T("Stufe nach oben, Zeit nach rechts")), st.muted.Render(b), iw), "")
	}
	listH := max(1, h-2-len(foot)-len(lines))
	first := max(0, min(sel-listH/2, len(ls)-listH))
	day := int64(-1)
	for i := first; i < min(len(ls), first+listH); i++ {
		e := ls[i]
		glyph, col := lifeMark(e.Kind)
		m := "  "
		if i == sel {
			m = st.accent.Render("▶ ")
		}
		d := e.Minute/(24*60) + 1
		label := "        "
		if d != day {
			label = fmt.Sprintf("%-8s", fmt.Sprintf(i18n.T("Tag %d"), d))
			day = d
		}
		lines = append(lines, st.pick(i == sel, tagged(m+st.muted.Render(label)+col.fg().UnsetBackground().Render(glyph)+" "+st.text.Render(lifeText(g, e)),
			st.muted.Render(fmt.Sprintf(i18n.T("Stufe %s"), strconv.Itoa(hero.LifeLevel(i)))), iw), iw, NoTab, i))
	}
	return frame(steady(lines, foot, h-2), iw, i18n.T("Lebenslauf · L"), st, o)
}

// factionNet: Netz der Fraktionen. Volle Linien verbünden, gestrichelte
// verfeinden; was die gewählte berührt, leuchtet.
func factionNet(g *game.Game, sel, w, h int, st sty, o Options) []string {
	facs := content.Get().Quests.Factions
	c := newCanvas(w, h)
	type pt struct{ x, y int }
	ps := make([]pt, len(facs))
	index := map[string]int{}
	for i, f := range facs {
		x, y := ringAt(i, len(facs), float64(w)/2, float64(h), float64(w)/2-8, float64(h)-2)
		ps[i], index[f.ID] = pt{x, y}, i
	}
	ally, foe := toRGB(st.ok.GetForeground()), toRGB(st.danger.GetForeground())
	for _, lit := range []bool{false, true} { // Leuchtendes zuletzt, obenauf
		for i, f := range facs {
			for k, ids := range [][]string{f.Allies, f.Foes} {
				col := ally
				if k == 1 {
					col = foe
				}
				for _, id := range ids {
					j := index[id]
					if (i == sel || j == sel) != lit {
						continue
					}
					cc := col
					if !lit {
						cc = st.base.mix(col, 0.3)
					}
					c.line(ps[i].x, ps[i].y, ps[j].x, ps[j].y, cc, k == 1)
				}
			}
		}
	}
	for i, f := range facs {
		name := f.Name.S()
		style := tierStyle(RepTierOf(g.Rep(f.ID)), st)
		if i == sel {
			name = "▶ " + name
			style = st.accent
		} else {
			name = " " + name + " "
		}
		n := len([]rune(name))
		c.tag(ps[i].x-n/2, ps[i].y/2, n, o.pick(style.Render(name), NoTab, i))
	}
	return c.rows(st.base)
}
