package view

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Ruf-Fenster (r): links alle Fraktionen mit Wappen, rechts die gewählte mit
// Bild, Leiter der Stufen, dem, was den Ruf ändert, und dem Netz der
// Bündnisse. In kleinen Fenstern bleibt die Liste mit einer kurzen Tafel.

// repTiers: Stufen von unten nach oben mit dem Wert, ab dem sie gelten.
var repTiers = []struct{ tier, from int }{
	{game.RepHated, game.RepMin}, {game.RepHostile, -59}, {game.RepNeutral, -19},
	{game.RepFriendly, 20}, {game.RepHonored, 50}, {game.RepRevered, 80},
}

// repBar: Strich von −100 bis 100 mit Mitte.
func repBar(v, w int, st sty, o Options) string {
	w = max(5, w) | 1 // ungerade: die Mitte ist ein eigenes Zeichen
	half := w / 2
	line, full, mid := "─", "━", "┼"
	if o.Plain {
		line, full, mid = "·", "=", "+"
	}
	n := min((abs0(v)*half+99)/100, half)
	rest, dash := st.border.Render(strings.Repeat(line, half-n)), strings.Repeat(full, n)
	side := st.border.Render(strings.Repeat(line, half))
	if v < 0 {
		return rest + st.danger.Render(dash) + st.muted.Render(mid) + side
	}
	return side + st.muted.Render(mid) + st.ok.Render(dash) + rest
}

// repGauge: große Leiste mit allen Stufen, darunter ihre Namen.
func repGauge(v, w int, st sty, o Options) []string {
	line, full, tick, here := "─", "━", "┼", "◆"
	if o.Plain {
		line, full, tick = "·", "=", "+"
	}
	at := func(v int) int { return min((v-game.RepMin)*(w-1)/(game.RepMax-game.RepMin), w-1) }
	zero, now := at(0), at(v)
	ticks := map[int]bool{}
	for _, t := range repTiers[1:] {
		ticks[at(t.from)] = true
	}
	var b strings.Builder
	for x := range w {
		s, c := st.border, line
		if x >= min(zero, now) && x <= max(zero, now) && v != 0 {
			s, c = st.ok, full
			if v < 0 {
				s = st.danger
			}
		}
		if ticks[x] {
			c = tick
		}
		if x == now {
			s, c = st.gold, here
		}
		b.WriteString(s.Render(c))
	}
	cur := RepTierOf(v)
	var names strings.Builder
	x := 0
	for i, t := range repTiers {
		end := w
		if i+1 < len(repTiers) {
			end = at(repTiers[i+1].from)
		}
		s := st.muted
		if t.tier == cur {
			s = st.gold
		}
		n := ansi.Truncate(TierName(t.tier), max(0, end-x-1), "…")
		pad := max(0, end-x-lipgloss.Width(n))
		names.WriteString(strings.Repeat(" ", pad/2) + s.Render(n) + strings.Repeat(" ", pad-pad/2))
		x = end
	}
	return []string{b.String(), names.String()}
}

// crestCols, crestRows: Wappen in der Liste.
const crestCols, crestRows = 6, 3

func repScreen(g *game.Game, w, h int, st sty, o Options) []string {
	facs := content.Get().Quests.Factions
	full := roomW(w, 116)
	sel := min(max(g.S.UI.Sel, 0), max(0, len(facs)-1))
	wide := full >= 110 && h >= 32
	iw := full
	if !wide {
		iw = min(full, 104)
	}
	foot := []string{""}
	for _, l := range wrap(i18n.T("Ruf bringt bessere Preise. Ab feindselig gibt es keinen Handel und keine Herberge. Salz teilen (s) in einer Siedlung hilft."), iw) {
		foot = append(foot, st.muted.Render(l))
	}
	foot = append(foot, st.keyRows(st.muted, i18n.T("↑↓ wählen · Esc zurück"), iw)...)
	var lines []string
	if wide {
		room, listW := h-2-len(foot), min(44, max(34, iw-88))
		lines = joinH(repList(g, sel, listW, room, st, o), repDetail(g, facs[sel], sel, iw-listW-3, room, st, o), 3)
	} else {
		lines = repSmall(g, sel, iw, st, o)
	}
	return frame(steady(lines, foot, h-2), iw, i18n.T("Ruf · r"), st, o)
}

// repList: je Fraktion ein Block mit Wappen, Name, Stufe und Strich.
func repList(g *game.Game, sel, w, room int, st sty, o Options) []string {
	facs := content.Get().Quests.Factions
	gap := room >= len(facs)*(crestRows+1)-1
	var out []string
	for i, f := range facs {
		v := g.Rep(f.ID)
		tier := RepTierOf(v)
		mark, ns := " ", st.text
		if i == sel {
			mark, ns = st.accent.Render("▶"), st.accent
		}
		var crest []string
		if o.Scene != nil {
			crest = Art{ID: "f/" + f.ID, Cols: crestCols, Rows: crestRows, Pale: i != sel}.lines(st.base)
		}
		tw := w - 2
		if crest != nil {
			tw = w - 2 - crestCols - 1
		}
		text := []string{
			tagged(ns.Render(f.Name.S()), tierStyle(tier, st).Render(TierName(tier)), tw),
			repBar(v, tw-6, st, o) + st.text.Render(fmt.Sprintf("%5s", repNum(v))), "",
		}
		for r := range crestRows {
			pre := "  "
			if r == 0 {
				pre = mark + " "
			}
			if crest != nil {
				pre += crest[r] + " "
			}
			out = append(out, st.pick(i == sel, pre+text[r], w, NoTab, i))
		}
		if gap && i < len(facs)-1 {
			out = append(out, "")
		}
	}
	return out
}

// repInfoW: so breit ist die längste Zeile der Tafel unter dem Bild.
const repInfoW = 42

// repDetail: alles über die gewählte Fraktion, w × room Zeichen.
func repDetail(g *game.Game, f content.Faction, sel, w, room int, st sty, o Options) []string {
	v := g.Rep(f.ID)
	tier := RepTierOf(v)
	ph := min(max(room*2/5, 9), 15)
	pw := min(ph*7/2, w/2+2)
	pic := Art{ID: "fs/" + f.ID, Cols: pw, Rows: ph}.lines(st.base)
	tw := w
	if pic != nil {
		tw = w - pw - 2
	}
	var head []string
	add := func(s lipgloss.Style, text string) {
		for _, l := range wrap(text, tw) {
			head = append(head, s.Render(l))
		}
	}
	head = append(head, st.gold.Render(f.Name.S()))
	add(st.text, f.Desc.S())
	head = append(head, "", st.text.Render(i18n.T("Dein Ruf")+" ")+tierStyle(tier, st).Bold(true).Render(repNum(v)+" · "+TierName(tier)))
	if need, ok := game.NextTier(v); ok {
		add(st.muted, fmt.Sprintf(i18n.T("Noch %d bis %s."), need-v, TierName(RepTierOf(need))))
	} else {
		add(st.muted, i18n.T("Höher geht es nicht."))
	}
	head = append(head, "")
	add(st.ok, i18n.T("Verbündet: ")+factionNames(f.Allies))
	add(st.danger, i18n.T("Verfeindet: ")+factionNames(f.Foes))
	if pic != nil {
		head = joinH(pic, head[:min(len(head), ph)], 2)
	}
	out := append(head, "")
	out = append(out, repGauge(v, w, st, o)...)
	out = append(out, "")
	left := room - len(out)
	netW := min(48, w-repInfoW-3)
	info := repInfo(g, f, v, w-netW-3, left, st)
	net := factionNet(g, sel, netW, left-1, st, o)
	key := st.ok.Render("━ "+i18n.T("verbündet")) + "   " + st.danger.Render("▪ "+i18n.T("verfeindet"))
	if o.Plain {
		key = st.ok.Render("= "+i18n.T("verbündet")) + "   " + st.danger.Render("- "+i18n.T("verfeindet"))
	}
	net = append(net, strings.Repeat(" ", max(0, (netW-lipgloss.Width(key))/2))+key)
	for i := range info {
		info[i] = ansi.Truncate(info[i], w-netW-3, "…")
		info[i] += strings.Repeat(" ", max(0, w-netW-3-lipgloss.Width(info[i])))
	}
	return append(out, joinH(info, net, 3)...)
}

// repNum: Rufwert mit Vorzeichen, 0 ohne.
func repNum(v int) string {
	if v == 0 {
		return "0"
	}
	return signed(v)
}

func factionNames(ids []string) string {
	if len(ids) == 0 {
		return "—"
	}
	var n []string
	for _, id := range ids {
		n = append(n, FactionName(id))
	}
	return strings.Join(n, ", ")
}

// few: höchstens n Namen, der Rest als Zahl.
func few(names []string, n int) string {
	if len(names) <= n {
		return strings.Join(names, ", ")
	}
	return fmt.Sprintf(i18n.T("%s und %d weitere"), strings.Join(names[:n], ", "), len(names)-n)
}

// repInfo: was der Ruf bringt, was ihn ändert, wer und was dazugehört. Passt
// nicht alles in room Zeilen, fallen die letzten Abschnitte weg.
func repInfo(g *game.Game, f content.Faction, v, w, room int, st sty) []string {
	var out []string
	section := func(title string, rows []string) {
		if len(rows) == 0 || len(out)+len(rows)+1 > room {
			return
		}
		if len(out) > 0 && len(out)+len(rows)+2 <= room {
			out = append(out, "")
		}
		out = append(append(out, st.accent.Render(title)), rows...)
	}
	text := func(s lipgloss.Style, t string) (rows []string) {
		for _, l := range wrap(t, w) {
			rows = append(rows, s.Render(l))
		}
		return
	}
	if f.Settled {
		var rows []string
		cur := max(RepTierOf(v), game.RepHostile)
		for _, t := range repTiers[1:] {
			gives := i18n.T("übliche Preise")
			switch {
			case t.tier <= game.RepHostile:
				gives = i18n.T("kein Handel, keine Herberge")
			case t.tier > game.RepNeutral:
				gives = fmt.Sprintf(i18n.T("ab %d: %d %% günstiger"), t.from, game.RepPrice(t.from))
			}
			mark, s := "  ", st.muted
			if t.tier == cur {
				mark, s = st.gold.Render("▶ "), st.text
			}
			rows = append(rows, mark+s.Render(fmt.Sprintf("%-11s %s", TierName(t.tier), gives)))
		}
		section(i18n.T("Was dein Ruf bringt"), rows)
	} else {
		section(i18n.T("Was dein Ruf bringt"), text(st.text, i18n.T("Sie haben keine Siedlungen, also keinen Handel. Ein guter Ruf hilft, wenn du im Kampf mit ihnen verhandelst.")))
	}
	var ways []string
	if f.Settled {
		ways = append(ways, st.ok.Render("+ ")+st.text.Render(i18n.T("Salz teilen und Aufträge erfüllen")))
	}
	if len(f.Foes) > 0 {
		ways = append(ways, st.ok.Render("+ ")+st.text.Render(i18n.T("ihre Feinde besiegen")))
	}
	if f.ID != "wildnis" {
		ways = append(ways, st.danger.Render("− ")+st.text.Render(i18n.T("ihre Leute erschlagen")))
	}
	section(i18n.T("Was ihn ändert"), ways)
	var names []string
	for _, i := range g.FactionPlaces(f.ID) {
		names = append(names, g.W.Places[i].Name)
	}
	if len(names) > 0 {
		section(i18n.T("Bekannte Orte"), text(st.text, few(names, 4)))
	}
	names = nil
	for _, q := range g.S.Quests {
		if q.Faction == f.ID {
			names = append(names, QuestName(g, q))
		}
	}
	section(i18n.T("Offene Aufträge"), text(st.text, few(names, 3)))
	names = nil
	for _, e := range g.FactionFolk(f.ID) {
		names = append(names, e.Name.S())
	}
	section(i18n.T("Dir schon begegnet"), text(st.text, few(names, 5)))
	return out
}

// repSmall: Liste und kurze Tafel für kleine Fenster.
func repSmall(g *game.Game, sel, iw int, st sty, o Options) []string {
	facs := content.Get().Quests.Factions
	nameW, barW := 18, min(31, max(9, iw-18-24))
	var lines []string
	for i, f := range facs {
		v := g.Rep(f.ID)
		mark, ns := "  ", st.text
		if i == sel {
			mark, ns = st.accent.Render("▶ "), st.accent
		}
		tier := RepTierOf(v)
		lines = append(lines, st.pick(i == sel, mark+ns.Render(fmt.Sprintf("%-*s", nameW, ansi.Truncate(f.Name.S(), nameW, "…")))+
			repBar(v, barW, st, o)+" "+tierStyle(tier, st).Render(fmt.Sprintf("%4s  %s", repNum(v), TierName(tier))), iw, NoTab, i))
	}
	lines = append(lines, "")
	if sel < len(facs) {
		f := facs[sel]
		for _, l := range wrap(f.Desc.S(), iw) {
			lines = append(lines, st.text.Render(l))
		}
		lines = append(lines, "",
			st.ok.Render(ansi.Truncate(i18n.T("Verbündet: ")+factionNames(f.Allies), iw, "…")),
			st.danger.Render(ansi.Truncate(i18n.T("Verfeindet: ")+factionNames(f.Foes), iw, "…")))
	}
	return lines
}

// factionNet: Netz der Fraktionen. Volle Linien verbünden, gestrichelte
// verfeinden; was die gewählte berührt, leuchtet. Im eigenen Fenster malt es
// rpg/scene mit den Wappen, die Namen liegen darüber.
func factionNet(g *game.Game, sel, w, h int, st sty, o Options) []string {
	facs := content.Get().Quests.Factions
	label := func(i int) (string, int) {
		name := " " + facs[i].Name.S() + " "
		style := tierStyle(RepTierOf(g.Rep(facs[i].ID)), st)
		if i == sel {
			style = st.gold
		}
		return o.pick(style.Render(name), NoTab, i), lipgloss.Width(name)
	}
	if o.Scene != nil {
		if rows := (Art{ID: "netz/" + facs[sel].ID, Cols: w, Rows: h}).lines(st.base); len(rows) == h {
			var tags []canvasTag
			m := float64(min(w, 2*h))
			for i := range facs {
				x, y := game.FactionRing(i, len(facs))
				half := 0.0875 * m / 2
				if i == sel {
					half = 0.1075 * m / 2
				}
				s, n := label(i)
				tags = append(tags, canvasTag{min(max(0, int(math.Round(x*float64(w)))-n/2), w-n), min(int(math.Ceil(y*float64(h)+half)), h-1), n, s})
			}
			return overlay(rows, tags, w)
		}
	}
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
	for i := range facs {
		s, n := label(i)
		c.tag(ps[i].x-n/2, ps[i].y/2, n, s)
	}
	return c.rows(st.base)
}

// overlay: Schilder über fertige Zeilen der Breite w legen.
func overlay(rows []string, tags []canvasTag, w int) []string {
	slices.SortStableFunc(tags, func(a, b canvasTag) int { return a.x - b.x })
	out := make([]string, len(rows))
	for y, row := range rows {
		var b strings.Builder
		x := 0
		for _, t := range tags {
			if t.y != y || t.x < x {
				continue
			}
			b.WriteString(ansi.Cut(row, x, t.x) + t.s)
			x = t.x + t.w
		}
		b.WriteString(ansi.Cut(row, x, w))
		out[y] = b.String()
	}
	return out
}
