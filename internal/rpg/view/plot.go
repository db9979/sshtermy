package view

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Reiter-Kennungen des Geschichten-Editors für die Maus: Zeilen links,
// Angaben rechts.
const (
	PlotTab      = 3
	PlotFieldTab = 4
)

func goalName(g adventure.Goal) string {
	switch g {
	case adventure.GoalVisit:
		return i18n.T("Einen Ort erreichen")
	case adventure.GoalLord:
		return i18n.T("Den Herrn einer Gruft besiegen")
	case adventure.GoalHunt:
		return i18n.T("Gegner erlegen")
	case adventure.GoalDeliver:
		return i18n.T("Salz in eine Siedlung bringen")
	}
	return i18n.T("Sich entscheiden")
}

func plotLabel(e *adventure.Editor, f adventure.PlotField) string {
	switch f.ID {
	case adventure.PlotTitle:
		return i18n.T("Titel")
	case adventure.PlotText:
		return i18n.T("Text")
	case adventure.PlotTalk:
		return i18n.T("Leute sagen")
	case adventure.PlotPic:
		return i18n.T("Bild")
	case adventure.PlotGoal:
		return i18n.T("Ziel")
	case adventure.PlotPlace:
		return i18n.T("Ort")
	case adventure.PlotEnemy:
		return i18n.T("Gegner")
	case adventure.PlotCount:
		return i18n.T("Anzahl")
	case adventure.PlotBoss:
		return i18n.T("Endgegner")
	case adventure.PlotOption:
		return fmt.Sprintf(i18n.T("Antwort %d"), f.Opt+1)
	case adventure.PlotSkip:
		return i18n.T("· springt")
	case adventure.PlotGift:
		return i18n.T("Dank")
	}
	return i18n.T("· Ende")
}

// foeName: Name einer Figur der Geschichte, eigene tragen ein ◆.
func foeName(e *adventure.Editor, ref string) string {
	x, _ := e.A.Foe(ref)
	if content.IsOwn(x.ID) {
		return "◆ " + x.Name.S()
	}
	return x.Name.S()
}

func plotValue(e *adventure.Editor, f adventure.PlotField) string {
	p, fin, end := e.PlotRow(e.Plot.Row)
	place := func(at world.Point) string {
		if i := e.W.PlaceAt(at.X, at.Y); i >= 0 {
			return e.W.Places[i].Name + ", " + KindName(e.W.Places[i].Kind)
		}
		return i18n.T("noch keiner")
	}
	pic := func(id string) string {
		if id == "" {
			return i18n.T("passend zum Ziel")
		}
		all := adventure.Pics()
		return fmt.Sprintf(i18n.T("Tafel %d von %d"), slices.Index(all, id)+1, len(all))
	}
	switch {
	case end != nil:
		return map[adventure.PlotID]string{adventure.PlotTitle: end.Title, adventure.PlotText: end.Text}[f.ID]
	case fin != nil:
		switch f.ID {
		case adventure.PlotTitle:
			return fin.Title
		case adventure.PlotText:
			return fin.Text
		case adventure.PlotTalk:
			return fin.Talk
		case adventure.PlotPic:
			return pic(fin.Pic)
		case adventure.PlotPlace:
			return place(fin.At)
		}
		return foeName(e, fin.Boss)
	}
	switch f.ID {
	case adventure.PlotTitle:
		return p.Title
	case adventure.PlotText:
		return p.Text
	case adventure.PlotTalk:
		return p.Talk
	case adventure.PlotPic:
		return pic(p.Pic)
	case adventure.PlotGoal:
		return goalName(p.Goal)
	case adventure.PlotPlace:
		return place(p.At)
	case adventure.PlotEnemy:
		return foeName(e, p.Enemy)
	case adventure.PlotGift:
		if r, ok := e.A.Relic(p.Gift); ok {
			return r.Name
		}
		return i18n.T("Erfahrung")
	case adventure.PlotCount:
		if p.Goal == adventure.GoalDeliver {
			return fmt.Sprintf(i18n.T("%d Salz"), p.N)
		}
		return fmt.Sprint(p.N)
	case adventure.PlotOption:
		return p.Options[f.Opt].Text
	case adventure.PlotSkip:
		to := e.Plot.Row + 1 + p.Options[f.Opt].Skip
		if to >= len(e.A.Story.Steps) {
			return i18n.T("weiter mit dem Finale")
		}
		return fmt.Sprintf(i18n.T("weiter mit %d. %s"), to+1, e.A.Story.Steps[to].Title)
	}
	if n := p.Options[f.Opt].End; n > 0 && n <= len(e.A.Story.Endings) {
		return e.A.Story.Endings[n-1].Title
	}
	return i18n.T("bleibt offen")
}

// window: Ausschnitt von room Zeilen um die Zeile at.
func window(lines []string, at, room int) []string {
	if len(lines) <= room {
		return lines
	}
	from := min(max(at-room/2, 0), len(lines)-room)
	return lines[from : from+room]
}

// renderPlot: Geschichten-Editor, links der Ablauf, rechts die Angaben.
func renderPlot(e *adventure.Editor, w, h int, st sty, o Options) string {
	keys := i18n.T("↑↓ wählen · Tab Seite wechseln · ←→ ändern · Enter schreiben · i Entwurf · n neuer Schritt · J nach unten · K nach oben · a neue Antwort · e neues Ende · x entfernen · z zurück · y wieder vor · Esc zur Karte")
	full := st.keyRows(st.muted, keys, w-2)
	if e.Field != adventure.NoField {
		keys = fieldKeys(e)
	}
	foot := st.keyRows(st.muted, keys, w-2)
	for len(foot) < len(full) {
		foot = append(foot, "")
	}
	bh := h - len(foot)
	lw := min(44, w*2/5)
	rw := w - lw - 1
	title := i18n.T("Geschichte")
	if e.Dirty {
		title += " *"
	}
	left := frame(steady(plotList(e, lw-4, bh-2, st, o), nil, bh-2), lw-4, title, st, o)
	var body []string
	if e.Field != adventure.NoField {
		body = editField(e, rw-4, st)
	} else {
		body = plotFields(e, rw-4, bh-2, st, o)
	}
	right := frame(steady(body, nil, bh-2), rw-4, plotHead(e), st, o)
	lines := joinH(left, right, 1)
	for _, l := range foot {
		lines = append(lines, " "+l)
	}
	return fit(lines, w, h)
}

func plotHead(e *adventure.Editor) string {
	p, f, _ := e.PlotRow(e.Plot.Row)
	n := len(e.A.Story.Steps)
	switch {
	case p != nil:
		return fmt.Sprintf(i18n.T("Schritt %d von %d"), e.Plot.Row+1, n)
	case f != nil:
		return i18n.T("Finale")
	}
	return fmt.Sprintf(i18n.T("Ende %d von %d"), e.Plot.Row-n, len(e.A.Story.Endings))
}

func plotList(e *adventure.Editor, w, h int, st sty, o Options) []string {
	var foot []string
	if m := e.Muse; m.All > 0 {
		foot = append(wrapStyled(st.accent, fmt.Sprintf(i18n.T("Der Mitautor schreibt %d von %d …"), m.Done+1, m.All), w), "")
	}
	if len(e.Found) == 0 {
		foot = append(foot, wrapStyled(st.ok, i18n.T("Alles gut: Die Geschichte lässt sich spielen."), w)...)
	}
	for i, f := range e.Found {
		style := st.text
		if f.Stops {
			style = st.danger
		}
		ls := wrapStyled(style, "! "+troubleText(e, f), w)
		if len(foot)+len(ls) > max(3, h/3) {
			foot = append(foot, st.muted.Render(fmt.Sprintf(i18n.T("und %d weitere"), len(e.Found)-i)))
			break
		}
		foot = append(foot, ls...)
	}
	s := e.A.Story
	bad := map[int]bool{}
	for _, f := range e.Found {
		if f.Step > 0 {
			bad[f.Step-1] = true
		}
		if f.Kind == adventure.NoLair {
			bad[len(s.Steps)] = true
		}
	}
	var rows []string
	at := 0
	for i := range e.PlotRows() {
		p, f, end := e.PlotRow(i)
		name := ""
		switch {
		case p != nil:
			name = fmt.Sprintf("%d. %s", i+1, p.Title)
		case f != nil:
			rows = append(rows, "", st.accent.Render(i18n.T("Finale")))
			name = f.Title
		default:
			if i == len(s.Steps)+1 {
				rows = append(rows, "", st.accent.Render(i18n.T("Enden")))
			}
			name = end.Title
		}
		mark, style := "  ", st.text
		if bad[i] {
			style = st.danger
			name = "! " + name
		}
		if i == e.Plot.Row {
			mark, at = "▶ ", len(rows)
			if o.Plain {
				mark = "> "
			}
			if !bad[i] {
				style = st.gold
			}
		}
		rows = append(rows, st.pick(i == e.Plot.Row, mark+style.Render(ansi.Truncate(name, w-2, "…")), w, PlotTab, i))
	}
	rows = append([]string{st.accent.Render(i18n.T("Ablauf"))}, rows...)
	room := max(1, h-len(foot)-1)
	rows = window(rows, at+1, room)
	for len(rows) < room+1 {
		rows = append(rows, "")
	}
	return append(rows, foot...)
}

func plotFields(e *adventure.Editor, w, h int, st sty, o Options) []string {
	const lw = 13
	var out []string
	at := 0
	for i, f := range e.PlotFields() {
		on := e.Plot.Right && i == e.Plot.Field
		val, style := plotValue(e, f), st.text
		if val == "" {
			val, style = i18n.T("leer, Enter schreibt"), st.muted
		}
		mark := "  "
		if i == e.Plot.Field {
			mark, at = "▶ ", len(out)
			if o.Plain {
				mark = "> "
			}
		}
		if on {
			style = st.gold
			if !f.Typed() {
				val = "◂ " + val + " ▸"
				if o.Plain {
					val = "< " + plotValue(e, f) + " >"
				}
			}
		}
		for k, l := range wrap(val, max(8, w-lw-2)) {
			label := ""
			if k == 0 {
				label = plotLabel(e, f)
			} else {
				mark = "  "
			}
			out = append(out, st.pick(on, mark+st.muted.Render(padCell(label, lw))+style.Render(l), w, PlotFieldTab, i))
		}
	}
	p, f, _ := e.PlotRow(e.Plot.Row)
	pic := "w_ende"
	var tip string
	switch {
	case p != nil:
		pic = stepPic(p.Pic, p.Goal)
		name := i18n.T("noch keiner")
		if i := e.W.PlaceAt(p.At.X, p.At.Y); i >= 0 {
			name = e.W.Places[i].Name
		}
		tip = i18n.T("So steht es im Spiel: ") + goalText(p, name, strings.TrimPrefix(foeName(e, p.Enemy), "◆ "), -1)
	case f != nil:
		pic = stepPic(f.Pic, "")
		tip = i18n.T("Das Finale öffnet sich, wenn alle Schritte geschafft sind. Wie stark der Endgegner ist, legt das Spiel fest.")
	default:
		tip = i18n.T("Das erste Ende gilt, wenn keine Antwort ein anderes festlegt.")
	}
	foot := append([]string{""}, wrapStyled(st.muted, tip, w)...)
	if art := panelLines(pic, st.base); len(out)+len(foot)+len(art)+1 <= h && w >= content.PanelW {
		pad := strings.Repeat(" ", (w-content.PanelW)/2)
		foot = append(foot, "")
		for _, l := range art {
			foot = append(foot, pad+l)
		}
	}
	return append(window(out, at, max(1, h-len(foot))), foot...)
}
