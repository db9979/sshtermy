package view

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Ansichten der wählbaren Hauptgeschichten: Bildtafel, „Der lange Winter“
// mit der Liste der Siedlungen, „Der Mörder von Eisbrück“ mit der Tafel der
// Verdächtigen. „Das verlorene Salz“ steht in story.go.

// frostFg: Farbe des Frosts (Karte, Listen).
var frostFg = hexc("#9fd3f0")

// frostTint: Feld unter Frost.
func frostTint(c rgb) rgb { return c.mix(hexc("#cfe6f5"), 0.55) }

// panelLines: Bildtafel als Halbblöcke (nil: gibt es nicht).
func panelLines(id string, base rgb) []string {
	if l := (Art{ID: "t/" + id, Cols: content.PanelW, Rows: content.PanelH / 2}).lines(base); l != nil {
		return l
	}
	px := content.Get().Panel(id)
	if px == nil {
		return nil
	}
	col := func(s string) rgb {
		if s == "" {
			return base
		}
		return hexc(s)
	}
	out := make([]string, 0, content.PanelH/2)
	for y := 0; y+1 < len(px); y += 2 {
		var cw cellWriter
		for x := range content.PanelW {
			cw.put('▀', col(px[y][x]), col(px[y+1][x]), false)
		}
		out = append(out, cw.String())
	}
	return out
}

// taleTitle: Name der Geschichte.
func taleTitle(id string) string {
	t, _ := content.Get().Tale(id)
	return t.Title.S()
}

// HardName: Schwierigkeit in Worten.
func HardName(hard int) string {
	switch hard {
	case game.HardTale:
		return i18n.T("Erzählung")
	case game.HardHard:
		return i18n.T("Schwer")
	}
	if n := game.GradeOf(hard); n > 0 {
		return fmt.Sprintf(i18n.T("Salzgrad %d"), n)
	}
	return i18n.T("Normal")
}

func hardDesc(hard int) string {
	switch hard {
	case game.HardTale:
		return i18n.T("Schwächere Gegner. Für alle, die vor allem die Geschichte erleben wollen.")
	case game.HardHard:
		return i18n.T("Zähere Gegner, die Abstand halten und öfter ausholen. Dafür lassen sie bessere Beute.")
	}
	if n := game.GradeOf(hard); n > 0 {
		return gradeDesc(n)
	}
	return i18n.T("Ausgewogen. Wer sich vorbereitet, besiegt auch die Herren der Grüfte.")
}

// taleFill: Platzhalter in Akten, Zielen und Gesprächen.
func taleFill(g *game.Game, s string) string {
	place := func(i int) string {
		if i < 0 {
			return "—"
		}
		return g.W.Places[i].Name
	}
	kv := []string{"tower", place(g.FinalTower()), "place", place(g.StoryGoal())}
	if b := g.Echo(); b != nil {
		fell := b.Place
		if fell == "" {
			fell = i18n.T("einem Ort ohne Namen")
		}
		k := min(b.Won+1, game.Duels)
		kv = append(kv, "name", b.Name, "class", ClassName(b.Class), "fell", fell, "duel", strconv.Itoa(k), "level", strconv.Itoa(game.DuelLevel(k)), "until", strconv.Itoa(b.Until))
	}
	if g.War() != nil {
		kv = append(kv, warFill(g)...)
	}
	switch g.Tale() {
	case game.TaleWinter:
		left := max(0, g.NeedSeals()-g.Seals())
		embers := fmt.Sprintf(i18n.T("%s Glutkerne"), countWord(left))
		if left == 1 {
			embers = i18n.T("ein Glutkern")
		}
		_, _, frozen := g.Warmth()
		kv = append(kv, "left", embers, "need", countWord(g.NeedSeals()), "frozen", strconv.Itoa(frozen))
	case game.TaleCrime:
		c := g.Crime()
		suspect := "—"
		if i := g.NextSuspect(&c); i >= 0 {
			suspect = c.People[i].Name
		}
		kv = append(kv, "victim", content.Get().Tales.Crime.Victims[c.Victim].S(), "suspect", suspect,
			"have", strconv.Itoa(g.S.World.Story.Clues), "all", strconv.Itoa(content.StoryPages))
		if g.Hunting() {
			kv = append(kv, "culprit", c.People[c.Culprit].Name)
		}
	}
	return fill(s, kv...)
}

// widePanel: Breite der gemalten Szene, wenn das Fenster groß genug ist.
const widePanel = 58

// taleAct: Name der Tafel zum jetzigen Akt.
func taleAct(g *game.Game) string {
	if g.Tale() == game.TaleOwn {
		return ownPic(g)
	}
	return g.Act()
}

// taleHead: Tafel (wenn Platz ist), Akt und Ziel.
func taleHead(g *game.Game, w int, pic, text bool, st sty) []string {
	act, title := taleAct(g), actTitle(g.Act())
	if g.Tale() == game.TaleOwn {
		title = g.OwnTitle()
	}
	gold := lipgloss.NewStyle().Foreground(lipgloss.Color(storyFg.hex())).Bold(true)
	var out []string
	if pic {
		p := panelLines(act, st.base)
		if w >= widePanel {
			p = sceneTop("t/"+act, w, sceneRows(w), st)
		}
		if p != nil && w >= content.PanelW {
			out = append(out, p...)
			out = append(out, "")
		}
	}
	out = append(out, gold.Render(ansi.Truncate(title, w, "…")))
	if text {
		for _, l := range wrap(actText(g, g.Act()), w) {
			out = append(out, st.text.Render(l))
		}
		out = append(out, "")
	}
	return append(out, goalLines(g, w, st)...)
}

// goalLines: Ziel der Geschichte, höchstens w breit. Tasten werden als Knöpfe
// breiter als ihr Text, dann bricht die Zeile früher um.
func goalLines(g *game.Game, w int, st sty) []string {
	gold := lipgloss.NewStyle().Foreground(lipgloss.Color(storyFg.hex())).Bold(true)
	for in := w - 2; ; in-- {
		var out []string
		fits := true
		for i, l := range wrap(StoryGoalText(g), in) {
			pre := "  "
			if i == 0 {
				pre = gold.Render("◎ ")
			}
			l = pre + st.keys(st.text, l)
			fits = fits && lipgloss.Width(l) <= w
			out = append(out, l)
		}
		if fits || in <= w-10 || in <= 10 {
			return out
		}
	}
}

// taleScreen: Geschichte (g) mit Kopf und einem Teil body, der Breite und
// Höhe bekommt. Breit stehen beide nebeneinander, schmal untereinander.
func taleScreen(g *game.Game, w, h, need int, st sty, o Options, body func(w, h int) []string, keys string) []string {
	pw := content.PanelW
	if act := taleAct(g); w-4 >= widePanel+4+need && h >= 38 && hasScene(act) {
		pw = widePanel
	}
	iw := min(w-4, pw+4+need)
	foot := append([]string{""}, st.keyRows(st.muted, keys, iw)...)
	room := h - 2 - len(foot)
	var lines []string
	if iw >= pw+3+min(need, 48) {
		left := taleHead(g, pw, room >= content.PanelH/2+14, true, st)
		lines = joinH(steady(left, nil, room), body(iw-pw-4, room), 4)
	} else {
		lines = append(taleHead(g, iw, false, room >= 26, st), "")
		lines = append(lines, body(iw, max(1, room-len(lines)))...)
	}
	return frame(steady(lines, foot, h-2), iw, taleTitle(g.Tale())+" · g", st, o)
}

// winterScreen: Glutkerne, Frostkönigin und die Siedlungen nach Gefahr.
func winterScreen(g *game.Game, w, h int, st sty, o Options) []string {
	ice := lipgloss.NewStyle().Foreground(lipgloss.Color(frostFg.hex()))
	body := func(w, h int) []string {
		t := func(s string) string { return ansi.Truncate(s, w, "…") }
		warm, saved, frozen := g.Warmth()
		n := max(1, warm+saved+frozen)
		bw := min(w, 48)
		a, b := (warm*bw+n/2)/n, (saved*bw+n/2)/n
		full, part, none := "█", "▓", "░"
		if o.Plain {
			full, part, none = "#", "+", "-"
		}
		out := []string{
			st.accent.Render(t(fmt.Sprintf(i18n.T("Warm %d · gerettet %d · verstummt %d"), warm, saved, frozen))),
			st.ok.Render(strings.Repeat(full, a)) + st.gold.Render(strings.Repeat(part, b)) + ice.Render(strings.Repeat(none, max(0, bw-a-b))),
		}
		if e := g.Embers(); e > 0 {
			out = append(out, st.gold.Render(t(fmt.Sprintf(i18n.T("Glutkerne in der Hand: %d"), e))))
		} else {
			out = append(out, st.muted.Render(t(i18n.T("Kein Glutkern in der Hand"))))
		}
		switch p := g.QueenPct(); {
		case p > 0:
			out = append(out, st.danger.Render(t(fmt.Sprintf(i18n.T("Frostkönigin: %d %% mehr Leben"), p))))
		case p < 0:
			out = append(out, st.ok.Render(t(fmt.Sprintf(i18n.T("Frostkönigin: %d %% weniger Leben"), -p))))
		default:
			out = append(out, st.muted.Render(t(i18n.T("Frostkönigin: bei voller Kraft"))))
		}
		out = append(out, "")
		list := g.FrostList()
		var foot []string
		if hidden := n - len(list); hidden > 0 {
			foot = append(foot, st.muted.Render(t(fmt.Sprintf(i18n.T("Noch %d Siedlungen unentdeckt"), hidden))))
		}
		if g.CanLight() {
			foot = append(foot, st.keys(st.gold, t(i18n.T("Enter entzündet hier einen Glutkern"))))
		}
		rows := max(1, h-len(out)-len(foot))
		sel := min(max(g.S.UI.Sel, 0), max(0, len(list)-1))
		from := max(0, min(sel-rows/2, len(list)-rows))
		here := g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y)
		nw := min(24, max(10, w-24))
		for k := from; k < len(list) && k < from+rows; k++ {
			i := list[k]
			mark := "  "
			if k == sel {
				mark = "▶ "
			}
			var state string
			style := st.text
			switch d := g.FrostDay(i); {
			case d < 0:
				state, style = i18n.T("verstummt"), ice
			case slices.Contains(g.S.World.Story.Saved, i):
				state, style = i18n.T("gerettet"), st.gold
			case d == 0:
				state = i18n.T("sicher")
			default:
				state = daysText(d - g.Day())
				if d-g.Day() <= 5 {
					style = st.danger
				}
			}
			name := g.W.Places[i].Name
			if i == here {
				name = "@ " + name
			}
			row := mark + style.Render(padCell(name, nw)+" "+padCell(state, 13)) + st.muted.Render(wayTo(g, i))
			out = append(out, st.pick(k == sel, row, w, NoTab, k))
		}
		return append(out, foot...)
	}
	keys := i18n.T("↑↓ Siedlungen · Esc zurück")
	if g.CanLight() {
		keys = i18n.T("↑↓ Siedlungen · Enter Glutkern entzünden · Esc zurück")
	}
	return taleScreen(g, w, h, 62, st, o, body, keys)
}

// daysText: „noch 5 Tage“.
func daysText(n int) string {
	switch {
	case n <= 0:
		return i18n.T("heute")
	case n == 1:
		return i18n.T("noch 1 Tag")
	}
	return fmt.Sprintf(i18n.T("noch %d Tage"), n)
}

// padCell: Text auf genau w Zeichen.
func padCell(s string, w int) string {
	s = ansi.Truncate(s, w, "…")
	return s + strings.Repeat(" ", max(0, w-lipgloss.Width(s)))
}

// wayTo: Weg zu einem Ort („12 Felder Norden“), leer am Ort selbst.
func wayTo(g *game.Game, i int) string {
	pl := g.W.Places[i]
	d := game.Dist(g.S.Pos, game.Point{X: pl.X, Y: pl.Y})
	if d == 0 {
		return i18n.T("hier")
	}
	return fields(d) + " " + DirName(game.DirKey(pl.X-g.S.Pos.X, pl.Y-g.S.Pos.Y))
}

// crimeScreen: Spuren und Verdächtige als Tafel.
func crimeScreen(g *game.Game, w, h int, st sty, o Options) []string {
	c := g.Crime()
	traits := content.Get().Tales.Crime.Traits
	sel := min(max(g.S.UI.Sel, 0), game.Suspects-1)
	p := c.People[sel]
	story := g.S.World.Story
	q := g.QuestionState(&c, sel)
	free := !g.Hunting() && g.Suspected(sel)
	here := g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y) == p.Home
	body := func(w, h int) []string {
		cols := make([]int, len(traits))
		sum := 0
		for i, tr := range traits {
			cols[i] = lipgloss.Width(tr.Name.S())
			for _, v := range tr.Values {
				cols[i] = max(cols[i], lipgloss.Width(v.S()))
			}
			cols[i]++
			sum += cols[i]
		}
		nw := min(24, w-sum)
		short := nw < 14 // schmal: nur der Nachname
		nw = max(nw, 8)
		clues := make([]int, len(traits))
		head, line := st.muted.Render(padCell(i18n.T("  Name"), nw)), st.accent.Render(padCell(i18n.T("  Spuren"), nw))
		for i, tr := range traits {
			head += st.muted.Render(padCell(tr.Name.S(), cols[i]))
			clues[i] = g.ClueValue(&c, i)
			if clues[i] < 0 {
				line += st.muted.Render(padCell("?", cols[i]))
			} else {
				line += st.gold.Render(padCell(tr.Values[clues[i]].S(), cols[i]))
			}
		}
		_, _, _, _, hz, _ := corners(o)
		out := []string{head, line, st.border.Render(strings.Repeat(hz, min(w, nw+sum)))}
		for i, s := range c.People {
			mark := "  "
			if i == sel {
				mark = "▶ "
			}
			name := s.Name
			if short {
				name = name[strings.LastIndex(name, " ")+1:]
			}
			style := st.text
			state := ""
			switch {
			case slices.Contains(story.Dead, i):
				state = i18n.T("† ermordet")
			case slices.Contains(story.Wrong, i):
				state = i18n.T("† unschuldig gehängt")
			case g.Hunting() && i == c.Culprit:
				style, state = st.danger, i18n.T("enttarnt und geflohen")
			}
			row := style.Render(padCell(mark+name, nw))
			switch {
			case state != "":
				row = st.muted.Render(padCell(mark+name, nw) + state)
				if i == c.Culprit {
					row = st.danger.Render(padCell(mark+name, nw) + state)
				}
			case !slices.Contains(story.Asked, i):
				row += st.muted.Render(i18n.T("noch nicht verhört"))
			default:
				for k, tr := range traits {
					vs := st.text
					switch {
					case clues[k] == s.Traits[k]:
						vs = st.ok
					case clues[k] >= 0:
						vs = st.danger
					}
					row += vs.Render(padCell(tr.Values[s.Traits[k]].S(), cols[k]))
				}
			}
			out = append(out, st.pick(i == sel, row, w, NoTab, i))
		}
		if h >= 18 {
			out = append(out, "", st.ok.Render("■ ")+st.muted.Render(ansi.Truncate(i18n.T("passt zur Spur")+"  ", w-2, "…"))+st.danger.Render("■ ")+st.muted.Render(ansi.Truncate(i18n.T("passt nicht"), w/2, "…")))
		}
		// gewählte Person
		out = append(out, "", st.gold.Render(p.Name)+st.muted.Render(ansi.Truncate(" · "+RoleName(p.Role)+" · "+g.W.Places[p.Home].Name+", "+wayTo(g, p.Home), max(0, w-lipgloss.Width(p.Name)), "…")))
		add := func(s lipgloss.Style, x string) {
			for _, l := range wrap(x, w) {
				out = append(out, st.keys(s, l))
			}
		}
		if slices.Contains(story.Asked, sel) {
			add(st.text, content.Get().Tales.Crime.Alibis[p.Alibi].S())
		}
		if free {
			switch {
			case !here:
				add(st.muted, i18n.T("Reise dorthin, um zu verhören oder anzuklagen."))
			case q == "today":
				add(st.muted, i18n.T("Schweigt heute. Morgen kannst du es noch einmal versuchen."))
			case story.Clues < game.CluesToAccuse:
				add(st.muted, i18n.T("Für eine Anklage brauchst du mindestens zwei Spuren."))
			}
		}
		if d := g.MurderDay(); d > 0 && len(out) < h {
			out = append(out, "")
			s, left := st.muted, d-g.Day()
			if left <= 3 {
				s = st.danger
			}
			add(s, fmt.Sprintf(i18n.T("Bis zum nächsten Mord: %s"), daysText(left)))
		}
		return out[:min(len(out), max(h, 0))]
	}
	keys := i18n.T("↑↓ wählen")
	if free && here {
		if q == "" {
			keys += i18n.T(" · Enter verhören")
		}
		if story.Clues >= game.CluesToAccuse {
			keys += i18n.T(" · a anklagen")
		}
	}
	keys += i18n.T(" · Esc zurück")
	if strings.HasPrefix(g.S.UI.Confirm, "accuse") {
		keys = fmt.Sprintf(i18n.T("Noch einmal a: %s anklagen, für immer. Andere Taste bricht ab."), p.Name)
	}
	return taleScreen(g, w, h, 68, st, o, body, keys)
}

// taleEntry: Protokolltexte der wählbaren Geschichten.
func taleEntry(e game.Entry) string {
	if s := tale2Entry(e); s != "" {
		return s
	}
	if s := ownEntry(e); s != "" {
		return s
	}
	if s := warEntry(e); s != "" {
		return s
	}
	switch e.Kind {
	case game.EvFrozen:
		return fmt.Sprintf(i18n.T("Der Frost hat %s erreicht. Dort macht niemand mehr auf."), e.Arg)
	case game.EvEmber:
		return fmt.Sprintf(i18n.T("Ein Glutkern! In der Hand: %s. Entzünde ihn in einer Siedlung oder behalte ihn (g)."), e.Arg)
	case game.EvEmberLit:
		return fmt.Sprintf(i18n.T("%s ist gerettet: die Glut hält den Frost für immer fern."), e.Arg)
	case game.EvSilent:
		return fmt.Sprintf(i18n.T("%s liegt unter Eis. Du klopfst, aber niemand macht auf."), e.Arg)
	case game.EvCold:
		return i18n.T("Der Frost zehrt an dir. Eine Fackel hält ihn ab.")
	case game.EvGateIce:
		return fmt.Sprintf(i18n.T("Eis versiegelt den Turm. Es braucht %s Glutkerne, um es zu schmelzen, bisher hast du %s gefunden."), e.Arg2, e.Arg)
	case game.EvClue:
		return i18n.T("Spur: ") + clueText(e)
	case game.EvAsked:
		return fmt.Sprintf(i18n.T("%s hat geredet. Was du weißt, steht in der Geschichte (g)."), e.Arg)
	case game.EvAskedNo:
		return fmt.Sprintf(i18n.T("%s schweigt. Morgen vielleicht."), e.Arg)
	case game.EvMurder:
		return fmt.Sprintf(i18n.T("Es ist wieder geschehen: %s ist tot."), e.Arg)
	case game.EvHanged:
		return fmt.Sprintf(i18n.T("%s wurde gehängt und war unschuldig. Der Mörder ist noch da draußen."), e.Arg)
	case game.EvUnmasked:
		return fmt.Sprintf(i18n.T("%s ist enttarnt und geflohen, in ein Versteck unter %s!"), e.Arg, e.Arg2)
	case game.EvAccuseNo:
		return i18n.T("Niemand hört auf dich. Für eine Anklage brauchst du mindestens zwei Spuren.")
	}
	return ""
}

// clueText: die Spur im Wortlaut.
func clueText(e game.Entry) string {
	traits := content.Get().Tales.Crime.Traits
	t, _ := strconv.Atoi(e.Arg)
	v, _ := strconv.Atoi(e.Arg2)
	if t < 0 || t >= len(traits) || v < 0 || v >= len(traits[t].Clues) {
		return "—"
	}
	return traits[t].Clues[v].S()
}

// lastClue: Wortlaut der jüngsten Spur.
func lastClue(g *game.Game) string {
	for i := len(g.S.Log) - 1; i >= 0; i-- {
		if g.S.Log[i].Kind == game.EvClue {
			return clueText(g.S.Log[i])
		}
	}
	return "—"
}

// taleHelp: worum es in der gewählten Geschichte geht (Hilfe).
func taleHelp(g *game.Game) string {
	goal := i18n.T(" Das Hauptziel steht mit ◎ auf der Karte.")
	switch g.Tale() {
	case game.TaleWinter:
		return i18n.T("Der lange Winter: vom Frostturm aus friert das Land zu. Jeder besiegte Herr gibt einen Glutkern. In einer Siedlung mit g und Enter entzündet, rettet er sie; in der Hand schwächt er die Frostkönigin. Vier Funde öffnen den Turm. Wie viele Siedlungen warm bleiben, entscheidet das Ende.") + goal
	case game.TaleCrime:
		return i18n.T("Der Mörder von Eisbrück: Truhen und Herren der Grüfte geben Spuren, Verhöre die Merkmale der sechs Verdächtigen. Wer zu allen Spuren passt, war es. Alle zwölf Tage gibt es einen weiteren Toten, und eine falsche Anklage kostet ein Leben. Angeklagt wird in der Geschichte (g) mit a.") + goal
	case game.TaleBlood:
		return i18n.T("Das eigene Blut: dein früherer Held zieht von Siedlung zu Siedlung. Dort stellst du ihn in der Geschichte (g) mit Enter zum Zweikampf, dreimal, dann öffnet sich der Turm. Bleibt er zu lange an einem Ort, wird er stärker. Fünf Erinnerungen entscheiden das Ende.") + goal
	case game.TaleWar:
		return i18n.T("Krieg der drei Banner: zwölf Siedlungen, drei Fraktionen. In der Geschichte (g) wählst du ein Banner. In fremden Siedlungen stürmst du mit Enter oder verhandelst mit v, eigene befestigst du mit Enter. Alle vier Tage schlagen die anderen zurück. Mit acht Siedlungen öffnet sich der Turm. Wer viel verhandelt, bekommt ein anderes Ende als wer viel kämpft.") + goal
	case game.TaleOwn:
		return i18n.T("Eine eigene Geschichte: Schritt für Schritt führt sie dich zum Turm des Finales. Was als Nächstes zu tun ist, steht unter g. Entscheidungen gelten für immer.") + goal
	case game.TaleDeep:
		return i18n.T("Hinab: vom Lager führt > in den Schacht mit zwölf Ebenen. Auf Ebene 4 und 8 versperrt ein Herr die Treppe. Ist er besiegt, hängt dahinter ein Seil: von dort kommst du mit < ins Lager und mit > wieder zurück. Die Gegner werden mit der Tiefe stärker, nicht mit dir.")
	}
	return i18n.T("Das verlorene Salz: jeder besiegte Herr gibt ein Siegel. Vier öffnen den Turm des Salzlosen Königs. Vorher entscheidest du, wem die Siegel gehören, und damit, wie die Geschichte endet.") + goal
}

// taleHere: was die Geschichte an diesem Ort zu tun gibt (Kasten „Hier“).
func taleHere(g *game.Game, place, w int, st sty) []string {
	switch g.Tale() {
	case game.TaleOwn:
		if g.OwnCanGive() {
			return st.keyRows(st.gold, i18n.T("g Salz übergeben"), w)
		}
	case game.TaleWinter:
		if g.CanLight() {
			return st.keyRows(st.gold, i18n.T("g Glutkern entzünden"), w)
		}
	case game.TaleWar:
		k := g.WarHere()
		switch {
		case k < 0:
		case g.War().Own[k] != g.Banner():
			return st.keyRows(st.gold, i18n.T("g Stürmen oder verhandeln"), w)
		case g.CanFort():
			return st.keyRows(st.gold, i18n.T("g Palisaden bauen"), w)
		}
	case game.TaleBlood:
		if g.CanDuel() {
			return st.keyRows(st.gold, i18n.T("g Zweikampf fordern"), w)
		}
	case game.TaleCrime:
		if g.Hunting() {
			return nil
		}
		c := g.Crime()
		for i, p := range c.People {
			if p.Home == place && g.Suspected(i) && g.QuestionState(&c, i) == "" {
				return st.keyRows(st.gold, i18n.T("g Verdächtige verhören"), w)
			}
		}
	}
	return nil
}
