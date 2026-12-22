package view

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Ereignisse unterwegs: großes Bild links, daneben die Szene, darunter die
// Möglichkeiten mit Preis und Chance.

// waySprites: Pixelbild im Terminal, bis und wo es kein gemaltes gibt.
var waySprites = map[string]string{
	"wagen": "n/t_maultier", "galgen": "x/grab", "bruecke": "n/w_faehrmann", "brunnen": "n/w_grossmutters_ring", "schrein": "n/r_statuen",
	"jaeger": "n/reh", "kinder": "n/r_lichter", "feuer": "n/s_feuer", "leiche": "n/w_brief_an_die_schwester", "fest": "n/e_spieler", "baer": "n/w_vollmond",
	"sturm": "n/t_jahr3", "wahrsagerin": "n/w_kraeuter", "steinkreis": "n/r_runen", "fluss": "n/t_boot", "deserteur": "n/w_klingen_ohne_ehre",
	"rabe": "n/rabenpost", "salz": "n/w_salz_der_toten",
}

// wayPic: Bild der Szene, höchstens w × room Zeichen.
func wayPic(pic string, st sty, w, room int) []string {
	return Art{ID: "t/v_" + pic}.large(w, room, st.base, func() []string { return spriteLines(waySprites[pic], st.base) })
}

// wayEffect: Wirkung in Worten.
func wayEffect(g *game.Game, o content.WayTurn, item string) string {
	var p []string
	if o.Salt != 0 {
		p = append(p, fmt.Sprintf(i18n.T("%+d Salz"), g.FateSalt(o.Salt)))
	}
	if o.XP != 0 {
		p = append(p, fmt.Sprintf(i18n.T("+%d Erfahrung"), g.WayXP(o.XP)))
	}
	if o.HP != 0 {
		p = append(p, fmt.Sprintf(i18n.T("%+d %% Leben"), o.HP))
	}
	if o.MP != 0 {
		p = append(p, fmt.Sprintf(i18n.T("%+d %% Kraft"), o.MP))
	}
	for _, r := range o.Rep {
		p = append(p, fmt.Sprintf(i18n.T("%s: %+d Ruf"), FactionName(r.F), r.N))
	}
	if item != "" {
		p = append(p, itemArg(item))
	}
	if b, ok := content.Get().Base(o.Give); ok && o.N > 0 {
		p = append(p, fmt.Sprintf("%d× %s", o.N, b.Name.S()))
	}
	if o.Secret {
		p = append(p, i18n.T("ein neuer Ort auf der Karte"))
	}
	if o.Foes != "" {
		p = append(p, fmt.Sprintf(i18n.T("Kampf gegen: %s"), FactionName(o.Foes)))
	}
	return strings.Join(p, " · ")
}

// wayTerms: Preis und Probe einer Möglichkeit, dazu, ob sie bezahlbar ist.
// tight: nur das Nötigste.
func wayTerms(g *game.Game, o content.WayOption, tight bool) (string, bool) {
	var p []string
	ok := g.WayAfford(o)
	if o.Cost > 0 {
		s := fmt.Sprintf(i18n.T("kostet %d Salz"), g.FateSalt(o.Cost))
		if !ok {
			s += fmt.Sprintf(i18n.T(", du hast nur %d"), g.S.Hero.Salt)
		}
		p = append(p, s)
	}
	if t := o.Test; t != nil {
		p = append(p, fmt.Sprintf(i18n.T("Probe auf %s, Chance %d %%"), AttrName(game.AttrIndex(t.Attr)), g.WayOdds(o)))
	} else if !tight {
		p = append(p, i18n.T("gelingt sicher"))
	}
	return strings.Join(p, " · "), ok
}

// wayScreen: Ereignis, was daraus wurde oder die spätere Folge.
func wayScreen(g *game.Game, w, h int, st sty, o Options) []string {
	iw := roomW(w, 92)
	rows := min(h, 28)
	var title, keys, pic string
	var top, body []string
	add := func(dst *[]string, s interface{ Render(...string) string }, x string, w int) {
		for _, l := range wrap(x, max(4, w)) {
			*dst = append(*dst, s.Render(l))
		}
	}
	d, open := g.WayNow()
	choose := g.S.UI.Screen == game.ScrWay && g.S.UI.Side == 0 && open
	last, _ := g.WayLast()
	ld, lo, turn, ok := last.Data()
	switch {
	case choose:
		pic, title = d.Pic, d.Name.S()
	case ok:
		pic, title = ld.Pic, ld.Name.S()
	default:
		return nil
	}
	picW := min(iw/2, 44)
	foot := 2
	room := rows - 2 - foot - 9 // neun Zeilen für die Möglichkeiten
	var art []string
	if iw >= 48 && h >= 18 {
		art = wayPic(pic, st, picW, max(room, SpriteRows))
	}
	tw := iw
	if len(art) > 0 {
		tw = iw - 3 - lipgloss.Width(art[0])
	}
	switch {
	case choose:
		add(&top, st.text, d.Text.S(), tw)
		sel := min(max(g.S.UI.Sel, 0), len(d.Opts)-1)
		for i, op := range d.Opts {
			mark, name := "  ", st.text
			if i == sel {
				mark, name = st.accent.Render("▶ "), st.accent
			}
			terms, can := wayTerms(g, op, iw < 48)
			tone := st.muted
			if !can {
				name, tone = st.muted, st.danger
			}
			body = append(body, st.pick(i == sel, mark+st.key.Render(strconv.Itoa(i+1))+" "+name.Render(op.Name.S()), iw, NoTab, i))
			for _, l := range wrap(terms, max(4, iw-6)) {
				body = append(body, st.pick(i == sel, "      "+tone.Render(l), iw, NoTab, i))
			}
			if h >= 24 {
				body = append(body, "")
			}
		}
		keys = i18n.T("↑↓ wählen · Enter entscheiden · Esc weitergehen")
	default:
		head := lo.Name.S()
		if lo.Test != nil {
			head += " · " + i18n.T("gelungen")
			if !last.Good {
				head = lo.Name.S() + " · " + i18n.T("misslungen")
			}
		}
		later := g.S.UI.Screen == game.ScrWayEcho && lo.Later != nil
		if later {
			turn, head = *lo.Later, i18n.T("Einige Tage später: ")+lo.Name.S()
		}
		add(&top, st.gold, head, tw)
		top = append(top, "")
		add(&top, st.text, turn.Say.S(), tw)
		if s := wayEffect(g, turn, last.Item); s != "" {
			tone := st.ok
			if turn.Foes != "" || turn.HP < 0 && turn.Salt <= 0 && turn.XP == 0 {
				tone = st.danger
			}
			add(&body, tone, s, iw)
		}
		if last.Due > 0 && !later {
			add(&body, st.muted, i18n.T("Davon hörst du vielleicht noch."), iw)
		}
		keys = i18n.T("Enter weiter")
		if turn.Foes != "" {
			keys = i18n.T("Enter kämpfen")
		}
	}
	lines := top
	if len(art) > 0 {
		lines = joinH(steady(art, nil, max(len(art), len(top))), top, 3)
	}
	lines = append(append(lines, ""), body...)
	tail := append([]string{""}, st.keyRows(st.muted, keys, iw)...)
	if len(art) == 0 && len(lines) > h-2-len(tail) { // eng: die Wahl geht vor
		lines = body
	}
	return frame(steady(lines, tail, rows-2), iw, title, st, o)
}

// wayEntry: Protokoll zu Ereignissen und Folgen.
func wayEntry(e game.Entry) string {
	if e.Kind != game.EvWay && e.Kind != game.EvWayLater || len(e.Arg2) < 2 {
		return ""
	}
	n, err := strconv.Atoi(e.Arg2[:len(e.Arg2)-1])
	d, op, turn, ok := game.WayDone{ID: e.Arg, Opt: n, Good: strings.HasSuffix(e.Arg2, "+")}.Data()
	switch {
	case err != nil || !ok:
		return ""
	case e.Kind == game.EvWayLater && op.Later != nil:
		return op.Later.Say.S()
	}
	return d.Name.S() + ": " + turn.Say.S()
}
