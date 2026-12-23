package view

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Aufträge (q) und Ruf (r), Meilenstein 7.

// FactionName: Name einer Fraktion.
func FactionName(id string) string {
	if f, ok := content.Get().Faction(id); ok {
		return f.Name.S()
	}
	return id
}

// TierName: Stufe des Rufs als Wort.
func TierName(t int) string {
	switch t {
	case game.RepHated:
		return i18n.T("verhasst")
	case game.RepHostile:
		return i18n.T("feindselig")
	case game.RepFriendly:
		return i18n.T("freundlich")
	case game.RepHonored:
		return i18n.T("geehrt")
	case game.RepRevered:
		return i18n.T("verehrt")
	}
	return i18n.T("neutral")
}

func tierStyle(t int, st sty) lipgloss.Style {
	switch {
	case t < 0:
		return st.danger
	case t > 0:
		return st.ok
	}
	return st.muted
}

// fields: „1 Feld“ / „n Felder“.
func fields(n int) string {
	if n == 1 {
		return i18n.T("1 Feld")
	}
	return fmt.Sprintf(i18n.T("%d Felder"), n)
}

// fieldsS: wie fields, Zahl als Text (aus Ereignissen).
func fieldsS(s string) string {
	n, err := strconv.Atoi(s)
	if err != nil {
		return s
	}
	return fields(n)
}

// DirName: Himmelsrichtung aus game.DirKey.
func DirName(k string) string {
	switch k {
	case "n":
		return i18n.T("Norden")
	case "no":
		return i18n.T("Nordosten")
	case "o":
		return i18n.T("Osten")
	case "so":
		return i18n.T("Südosten")
	case "s":
		return i18n.T("Süden")
	case "sw":
		return i18n.T("Südwesten")
	case "w":
		return i18n.T("Westen")
	case "nw":
		return i18n.T("Nordwesten")
	}
	return i18n.T("hier")
}

// labelName: Auftragsname aus dem Protokoll-Kürzel (game.Label).
func labelName(l string) string {
	p := strings.Split(l, "|")
	if len(p) >= 2 && p[0] == "s" {
		if s, ok := content.Get().Story(p[1]); ok {
			return s.Name.S()
		}
		return p[1]
	}
	for len(p) < 4 {
		p = append(p, "")
	}
	return questTitle(p[1], p[2], p[3])
}

// questTitle: Kurzname eines gewöhnlichen Auftrags.
func questTitle(tpl, target, place string) string {
	name := tpl
	if t, ok := content.Get().Quests.Templates[tpl]; ok {
		name = t.Name.S()
	}
	switch tpl {
	case "bounty":
		return name + ": " + FactionName(target)
	case "hunt":
		return name + ": " + EnemyName(target)
	}
	if place != "" {
		return name + ": " + place
	}
	return name
}

// QuestName: Name eines Auftrags.
func QuestName(g *game.Game, q game.Quest) string { return labelName(g.Label(q)) }

func placeName(g *game.Game, i int) string {
	if i >= 0 && i < len(g.W.Places) {
		return g.W.Places[i].Name
	}
	return "—"
}

// questGoal: was zu tun ist (Text der Vorlage mit eingesetzten Werten).
func questGoal(g *game.Game, q game.Quest) string {
	t, ok := content.Get().Quests.Templates[q.Tpl]
	if !ok {
		return ""
	}
	giver := placeName(g, q.Giver)
	switch q.Tpl {
	case "bounty":
		return fmt.Sprintf(t.Text.S(), q.N, FactionName(q.Target), giver)
	case "hunt":
		return fmt.Sprintf(t.Text.S(), q.N, EnemyName(q.Target), giver)
	case "offering":
		return fmt.Sprintf(t.Text.S(), q.N, placeName(g, q.Place))
	case "fetch":
		return fmt.Sprintf(t.Text.S(), placeName(g, q.Place), giver)
	}
	return fmt.Sprintf(t.Text.S(), placeName(g, q.Place))
}

// questState: Fortschritt und Weg.
func questState(g *game.Game, q game.Quest) string {
	var parts []string
	if (q.Tpl == "bounty" || q.Tpl == "hunt") && q.Stage == 0 {
		parts = append(parts, fmt.Sprintf(i18n.T("%d von %d"), q.Have, q.N))
	}
	if q.Stage == 1 {
		parts = append(parts, fmt.Sprintf(i18n.T("erledigt, zurück nach %s"), placeName(g, q.Giver)))
	}
	if p := q.QuestGoal(); p >= 0 && p < len(g.W.Places) {
		pl := g.W.Places[p]
		d := game.Dist(g.S.Pos, game.Point{X: pl.X, Y: pl.Y})
		if d == 0 {
			parts = append(parts, i18n.T("Ziel ist hier"))
		} else {
			parts = append(parts, fmt.Sprintf(i18n.T("%s, %s nach %s"), pl.Name, fields(d), DirName(game.DirKey(pl.X-g.S.Pos.X, pl.Y-g.S.Pos.Y))))
		}
	}
	return strings.Join(parts, " · ")
}

// rewards: Lohn als Bild mit Zahl und Name, ohne leere Posten.
func rewards(q game.Quest) []chip {
	var cs []chip
	if q.XP > 0 {
		cs = append(cs, chip{"n/e_stufe5", fmt.Sprint(q.XP), i18n.T("Erfahrung")})
	}
	if q.Salt > 0 {
		cs = append(cs, chip{"n/e_salzgrad", fmt.Sprint(q.Salt), i18n.T("Salz")})
	}
	if q.Rep != 0 {
		cs = append(cs, chip{"f/" + q.Faction, signed(q.Rep), i18n.T("Ruf")})
	}
	if q.Item {
		cs = append(cs, chip{"n/t_truhe", "1", i18n.T("Fundstück")})
	}
	return cs
}

func rewardText(q game.Quest) string {
	var s []string
	for _, c := range rewards(q) {
		s = append(s, c.top+" "+c.sub)
	}
	return strings.Join(s, " · ")
}

// questArt: Bild zum Auftrag: das Wild, die gesuchte Bande oder die Leute,
// die ihn vergeben.
func questArt(q game.Quest) Art {
	switch q.Tpl {
	case "hunt":
		return Art{ID: q.Target}
	case "bounty":
		return Art{ID: "fs/" + q.Target}
	}
	return Art{ID: "fs/" + q.Faction}
}

// questFar: wie weit es zum nächsten Ziel ist, kurz für die Liste.
func questFar(g *game.Game, q game.Quest) string {
	if q.Stage == 0 && (q.Tpl == "bounty" || q.Tpl == "hunt") {
		return fmt.Sprintf(i18n.T("%d von %d"), q.Have, q.N)
	}
	if p := q.QuestGoal(); p >= 0 && p < len(g.W.Places) {
		pl := g.W.Places[p]
		if d := game.Dist(g.S.Pos, game.Point{X: pl.X, Y: pl.Y}); d > 0 {
			return fields(d) + " " + strings.ToUpper(i18n.T(game.DirKey(pl.X-g.S.Pos.X, pl.Y-g.S.Pos.Y)))
		}
		return i18n.T("hier")
	}
	return ""
}

// questWide: große Tafel mit Bild, Karte und Lohn, w × room Zeichen.
func questWide(g *game.Game, q game.Quest, w, room int, st sty, o Options) []string {
	const pw, ph = 28, 10
	art := questArt(q)
	art.Cols, art.Rows = pw, ph
	pic := art.lines(st.base)
	tw := w
	if pic != nil {
		tw = w - pw - 2
	}
	var text []string
	add := func(s lipgloss.Style, x string) {
		for _, l := range wrap(x, tw) {
			text = append(text, s.Render(l))
		}
	}
	add(st.gold, QuestName(g, q))
	add(st.muted, fmt.Sprintf(i18n.T("für %s in %s"), FactionName(q.Faction), placeName(g, q.Giver)))
	text = append(text, "")
	add(st.accent, questGoal(g, q))
	if s := questState(g, q); s != "" {
		add(st.text, s)
	}
	out := text
	if pic != nil {
		out = joinH(pic, text, 2)
	}
	if s, ok := content.Get().Story(q.Story); ok && q.Story != "" {
		out = append(out, "")
		for _, l := range wrap(s.Intro.S(), w) {
			out = append(out, st.text.Render(l))
		}
	}
	pay := append([]string{"", st.accent.Render(i18n.T("Lohn"))}, chipRow(rewards(q), w, st, o)...)
	if p := q.QuestGoal(); p >= 0 && p < len(g.W.Places) {
		pl := g.W.Places[p]
		if m := wayChart(g, game.Point{X: pl.X, Y: pl.Y}, pl.Name, w, min(room-len(out)-len(pay)-1, 18), st, o); m != nil {
			out = append(append(out, ""), m...)
		}
	}
	return append(out, pay...)
}

// questDetail: rechte Spalte zum gewählten Auftrag.
func questDetail(g *game.Game, q game.Quest, w int, st sty) []string {
	t := func(s string) string { return ansi.Truncate(s, w, "…") }
	out := []string{st.gold.Render(t(QuestName(g, q))),
		st.muted.Render(t(fmt.Sprintf(i18n.T("für %s in %s"), FactionName(q.Faction), placeName(g, q.Giver)))), ""}
	if s, ok := content.Get().Story(q.Story); ok && q.Story != "" {
		for _, l := range wrap(s.Intro.S(), w) {
			out = append(out, st.text.Render(l))
		}
		out = append(out, "")
	}
	for _, l := range wrap(questGoal(g, q), w) {
		out = append(out, st.accent.Render(l))
	}
	if s := questState(g, q); s != "" {
		for _, l := range wrap(s, w) {
			out = append(out, st.text.Render(l))
		}
	}
	out = append(out, "", st.muted.Render(t(i18n.T("Lohn"))))
	for _, l := range wrap(rewardText(q), w) {
		out = append(out, st.gold.Render(l))
	}
	return out
}

func quests(g *game.Game, w, h int, st sty, o Options) []string {
	iw := roomW(w, 116)
	leftW := min(44, max(24, iw/2-2))
	wide := iw >= 104 && h >= 32
	if wide {
		leftW = 38
	}
	rightW := max(20, iw-leftW-3)
	b := g.CurrentBoard()
	side := g.S.UI.Side
	if b == nil && side == 1 || side == 2 && len(g.S.Fates) == 0 {
		side = 0
	}
	tab := func(s string, on bool) string {
		if on {
			return st.accent.Render("[" + s + "]")
		}
		return st.muted.Render(s)
	}
	head := o.tab(tab(fmt.Sprintf(i18n.T("Angenommen %d/%d"), len(g.S.Quests), game.MaxQuests), side == 0), 0)
	if b != nil {
		head += "  " + o.tab(tab(fmt.Sprintf(i18n.T("Anschlag in %s"), placeName(g, b.Place)), side == 1), 1)
	}
	if n := len(g.S.Fates); n > 0 {
		head += "  " + o.tab(tab(fmt.Sprintf(i18n.T("Folgen %d"), n), side == 2), 2)
	}
	list := g.S.Quests
	switch side {
	case 1:
		list = b.Offers
	case 2:
		return fateList(g, head, leftW, rightW, iw, h, st, o)
	}
	sel := min(max(g.S.UI.Sel, 0), max(0, len(list)-1))
	var left []string
	for i, q := range list {
		mark := "  "
		style := st.text
		if i == sel {
			mark, style = st.accent.Render("▶ "), st.accent
		}
		badge := ""
		if q.Story != "" {
			badge = st.gold.Render("◎ ")
		}
		if q.Stage == 1 {
			badge = st.ok.Render("✓ ")
		}
		if !wide {
			left = append(left, st.pick(i == sel, mark+badge+style.Render(QuestName(g, q)), leftW, NoTab, i))
			continue
		}
		// zwei Zeilen mit Wappen: Name, darunter Auftraggeber und Weg
		one, two := mark+badge+style.Render(QuestName(g, q)), "  "+st.muted.Render(FactionName(q.Faction))
		n := leftW
		var crest []string
		if o.Scene != nil {
			crest = Art{ID: "f/" + q.Faction, Cols: chipCols, Rows: chipRows, Pale: i != sel}.lines(st.base)
		}
		if crest != nil {
			n -= chipCols + 1
		}
		pair := []string{ansi.Truncate(one, n, "…"), tagged(two, st.muted.Render(questFar(g, q)), n)}
		if crest != nil {
			pair = joinH(crest, pair, 1)
		}
		for _, l := range pair {
			left = append(left, st.pick(i == sel, l, leftW, NoTab, i))
		}
		if i < len(list)-1 {
			left = append(left, "")
		}
	}
	if len(list) == 0 {
		msg := i18n.T("Keine Aufträge. Anschläge gibt es in Dörfern und Städten.")
		if side == 1 {
			msg = i18n.T("Der Anschlag ist leer. Nächste Woche gibt es neue Aufträge.")
		}
		for _, l := range wrap(msg, leftW) {
			left = append(left, st.muted.Render(l))
		}
	}
	var right []string
	switch {
	case sel < len(list) && wide:
		right = questWide(g, list[sel], rightW, h-7, st, o)
	case sel < len(list):
		right = questDetail(g, list[sel], rightW, st)
	case wide:
		right = append(Art{ID: "o/dorf"}.large(rightW, h-12, st.base, func() []string { return nil }), "")
		for _, l := range wrap(i18n.T("Am Anschlag in jedem Dorf und jeder Stadt hängen Aufträge. Geh hinein und drück q."), rightW) {
			right = append(right, st.muted.Render(l))
		}
	}
	lines := append([]string{head, ""}, joinH(left, right, 3)...)
	keys := i18n.T("↑↓ wählen · d d aufgeben · Esc zurück")
	switch {
	case g.S.UI.Confirm == "abandon":
		keys = i18n.T("Noch einmal d: Auftrag wirklich aufgeben (etwas Ruf geht verloren)? Andere Taste bricht ab.")
	case side == 1:
		keys = i18n.T("↑↓ wählen · Enter annehmen · Tab angenommene · Esc zurück")
	case b != nil:
		keys = i18n.T("↑↓ wählen · Tab Anschlag · d d aufgeben · Esc zurück")
	case len(g.S.Fates) > 0:
		keys = i18n.T("↑↓ wählen · Tab Folgen · d d aufgeben · Esc zurück")
	}
	foot := append([]string{""}, st.keyRows(st.muted, keys, iw)...)
	return frame(steady(lines, foot, h-2), iw, i18n.T("Aufträge · q"), st, o)
}

// fateList: Reiter „Folgen“, die jüngste Entscheidung zuerst.
func fateList(g *game.Game, head string, leftW, rightW, iw, h int, st sty, o Options) []string {
	fs := g.S.Fates
	sel := min(max(g.S.UI.Sel, 0), len(fs)-1)
	foot := append([]string{""}, st.keyRows(st.muted, i18n.T("↑↓ wählen · Tab angenommene · Esc zurück"), iw)...)
	room := max(1, h-4-len(foot))
	first := max(0, min(sel-room/2, len(fs)-room))
	var left []string
	for i := first; i < min(len(fs), first+room); i++ {
		f := fs[len(fs)-1-i]
		mark, style := "  ", st.text
		if i == sel {
			mark, style = st.accent.Render("▶ "), st.accent
		}
		badge := st.muted.Render("○ ")
		if f.Told {
			badge = st.ok.Render("● ")
		}
		left = append(left, st.pick(i == sel, mark+badge+style.Render(fateRow(f)), leftW, NoTab, i))
	}
	right := fateDetail(g, fs[len(fs)-1-sel], rightW, st)
	lines := append([]string{head, ""}, joinH(left, right, 3)...)
	return frame(steady(lines, foot, h-2), iw, i18n.T("Aufträge · q"), st, o)
}

func abs0(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// RepTierOf: Stufe zu einem Rufwert (für die Anzeige).
func RepTierOf(v int) int { return game.RepTier(v) }

// questEntry: Protokolltexte zu Aufträgen und Ruf.
func questEntry(e game.Entry) string {
	switch e.Kind {
	case game.EvRitual:
		return fmt.Sprintf(i18n.T("Du teilst %s Salz mit den Leuten hier. %s denkt besser von dir."), e.Arg2, FactionName(e.Arg))
	case game.EvRitualNo:
		if e.Arg == "week" {
			return i18n.T("Hier hast du diese Woche schon Salz geteilt.")
		}
		return i18n.T("Salz teilt man in einem Dorf oder einer Stadt.")
	case game.EvSecret:
		p := strings.SplitN(e.Arg2, "|", 2)
		if len(p) == 2 {
			return fmt.Sprintf(i18n.T("Man erzählt dir von %s: %s nach %s."), e.Arg, fieldsS(p[1]), DirName(p[0]))
		}
	case game.EvQuestTake:
		return fmt.Sprintf(i18n.T("Auftrag angenommen: %s."), labelName(e.Arg))
	case game.EvQuestStep:
		return fmt.Sprintf(i18n.T("%s: %s."), labelName(e.Arg), e.Arg2)
	case game.EvQuestReady:
		return fmt.Sprintf(i18n.T("%s: geschafft. Zurück zum Auftraggeber."), labelName(e.Arg))
	case game.EvQuestDone:
		p := strings.SplitN(e.Arg2, "|", 2)
		if len(p) == 2 {
			s := fmt.Sprintf(i18n.T("Auftrag erfüllt: %s (+%s Salz)."), labelName(e.Arg), p[1])
			if l := strings.Split(e.Arg, "|"); len(l) == 2 && l[0] == "s" {
				if st, ok := content.Get().Story(l[1]); ok {
					s += " " + st.Done.S()
				}
			}
			return s
		}
	case game.EvQuestDrop:
		return fmt.Sprintf(i18n.T("Auftrag aufgegeben: %s."), labelName(e.Arg))
	case game.EvQuestFull:
		return fmt.Sprintf(i18n.T("Mehr als %s Aufträge auf einmal schaffst du nicht."), e.Arg)
	case game.EvRelic:
		return fmt.Sprintf(i18n.T("In %s findest du das Erbstück. Jetzt zurück damit."), e.Arg2)
	case game.EvShunned:
		return i18n.T("Hier will niemand mit dir handeln. Dein Ruf ist zu schlecht.")
	case game.EvNoRest:
		return i18n.T("Die Herberge bleibt dir verschlossen. Dein Ruf ist zu schlecht.")
	}
	return ""
}
