package view

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// storyFg: Farbe der Hauptgeschichte (Marke auf der Karte, Ziel-Zeile).
var storyFg = hexc("#e0b84a")

// actTitle, actText: Akt mit eingesetzten Namen.
func actTitle(id string) string {
	if a, ok := content.Get().Act(id); ok {
		return a.Title.S()
	}
	return id
}

func actText(g *game.Game, id string) string {
	if g.Tale() == game.TaleOwn {
		return ownText(g)
	}
	a, ok := content.Get().Act(id)
	if !ok {
		return ""
	}
	if g.Tale() != game.TaleSalt {
		return taleFill(g, a.Text.S())
	}
	need, total := countWord(g.NeedSeals()), countWord(g.SealsTotal())
	return strings.NewReplacer("{name}", g.KingName(), "{total}", total, "{need}", need,
		"{Need}", upFirst(need)).Replace(a.Text.S())
}

// countWord: kleine Zahl als Wort (Siegel gibt es höchstens sieben).
func countWord(n int) string {
	words := []string{"null", "ein", "zwei", "drei", "vier", "fünf", "sechs", "sieben"}
	if n < 0 || n >= len(words) {
		return strconv.Itoa(n)
	}
	return i18n.T(words[n])
}

func upFirst(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	return string(unicode.ToUpper(r[0])) + string(r[1:])
}

// StoryGoalText: das Hauptziel als Satz (mit Weg, wenn der Ort bekannt ist).
func StoryGoalText(g *game.Game) string {
	if g.Won() {
		return abyssGoal(g) + goalWay(g, g.StoryGoal())
	}
	if g.Tale() == game.TaleOwn {
		return ownGoalText(g) + goalWay(g, g.StoryGoal())
	}
	id := g.Act()
	a, ok := content.Get().Act(id)
	if !ok {
		return ""
	}
	goal := g.StoryGoal()
	name := "—"
	if goal >= 0 {
		name = g.W.Places[goal].Name
	}
	var s string
	switch {
	case g.Tale() != game.TaleSalt:
		s = taleFill(g, a.Goal.S())
	case id == "auftakt" || id == "finale":
		s = fmt.Sprintf(a.Goal.S(), name)
	case id == "spur" || id == "siegel":
		s = fmt.Sprintf(a.Goal.S(), g.Seals(), g.NeedSeals(), name)
	default:
		s = a.Goal.S()
	}
	return s + goalWay(g, goal)
}

// goalWay: Entfernung und Richtung zum Ziel, mit Leerzeichen davor.
func goalWay(g *game.Game, goal int) string {
	if goal < 0 {
		return ""
	}
	pl := g.W.Places[goal]
	d := game.Dist(g.S.Pos, game.Point{X: pl.X, Y: pl.Y})
	if d == 0 {
		return ""
	}
	return " " + fmt.Sprintf(i18n.T("(%s nach %s)"), fields(d), DirName(game.DirKey(pl.X-g.S.Pos.X, pl.Y-g.S.Pos.Y)))
}

// pageText: Chronikseite mit eingesetzten Namen.
func pageText(g *game.Game, i int) string {
	f := g.Figure()
	if i < 0 || i >= len(f.Pages) {
		return ""
	}
	tower := "—"
	if t := g.FinalTower(); t >= 0 {
		tower = g.W.Places[t].Name
	}
	return strings.NewReplacer("{name}", g.KingName(), "{home}", g.KingHome(), "{tower}", tower).Replace(f.Pages[i].S())
}

// sealBar: ◆◆◇◇ für die Siegel.
func sealBar(g *game.Game, o Options) string {
	need := g.NeedSeals()
	full, empty := "◆", "◇"
	if o.Plain {
		full, empty = "#", "-"
	}
	n := min(g.Seals(), need)
	return strings.Repeat(full, n) + strings.Repeat(empty, need-n)
}

// storyScreen: Geschichte (g). Links Akt, Ziel und gegebenenfalls die Wahl,
// rechts die Chronik des Königs.
func storyScreen(g *game.Game, w, h int, st sty, o Options) []string {
	switch g.Tale() {
	case game.TaleWinter:
		return winterScreen(g, w, h, st, o)
	case game.TaleCrime:
		return crimeScreen(g, w, h, st, o)
	case game.TaleBlood:
		return bloodScreen(g, w, h, st, o)
	case game.TaleWar:
		return warScreen(g, w, h, st, o)
	case game.TaleDeep:
		return deepScreen(g, w, h, st, o)
	case game.TaleOwn:
		return ownScreen(g, w, h, st, o)
	}
	iw := roomW(w, 116)
	leftW := min(58, max(24, iw/2))
	rightW := max(20, iw-leftW-3)
	act := g.Act()
	gold := lipgloss.NewStyle().Foreground(lipgloss.Color(storyFg.hex())).Bold(true)
	t := func(s string) string { return ansi.Truncate(s, leftW, "…") }
	var left []string
	wide := h >= 34 && hasScene("g_"+act)
	if pic := st.pic("g/"+act, leftW-2-wreathW); pic != nil && h >= 30 && !wide {
		left = append(left, pic...)
		left = append(left, "")
	}
	if act != "wahl" && !wide && h >= 32 && leftW >= SpriteCols+2+wreathW {
		left = joinH(left, sealWreath(g.Seals(), g.NeedSeals(), st), 2)
		if len(left) == wreathH {
			left = append(left, "")
		}
	}
	left = append(left, gold.Render(t(actTitle(act))))
	for _, l := range wrap(actText(g, act), leftW) {
		left = append(left, st.text.Render(l))
	}
	left = append(left, "")
	left = append(left, goalLines(g, leftW, st)...)
	left = append(left, st.muted.Render(t(fmt.Sprintf(i18n.T("Siegel %s %d von %d · %d Herren in dieser Welt"), sealBar(g, o), g.Seals(), g.NeedSeals(), g.SealsTotal()))))
	if sd, ok := content.Get().Side(g.S.World.Story.Side); ok {
		left = append(left, st.ok.Render(t(fmt.Sprintf(i18n.T("Die Siegel gehören: %s · %s"), FactionName(sd.Faction), sd.Ending.S()))))
	}
	if act == "wahl" {
		left = append(left, "", st.accent.Render(t(i18n.T("Wem vertraust du die Siegel an?"))))
		sel := min(max(g.S.UI.Sel, 0), len(content.Get().Saga.Sides)-1)
		for i, sd := range content.Get().Saga.Sides {
			mark := "  "
			if i == sel {
				mark = st.accent.Render("▶ ")
			}
			left = append(left, st.pick(i == sel, mark+st.gold.Render(t(fmt.Sprintf("%s · %s", FactionName(sd.Faction), sd.Ending.S()))), leftW, NoTab, i))
			if i == sel {
				for _, l := range wrap(sd.Pitch.S(), leftW-2) {
					left = append(left, "  "+st.muted.Render(l))
				}
			}
		}
	}
	if wide { // das gemalte Bild so groß, wie der Text darunter Platz lässt
		if pic := sceneTop("g/"+act, leftW, h-5-len(left), st); pic != nil {
			left = append(append(pic, ""), left...)
		}
	}
	// Chronik des Königs
	rt := func(s string) string { return ansi.Truncate(s, rightW, "…") }
	f := g.Figure()
	right := []string{st.accent.Render(rt(i18n.T("Chronik: Wer war der König?")))}
	pages := g.S.World.Story.Pages
	if len(pages) == 0 {
		for _, l := range wrap(i18n.T("Noch keine Seite gefunden. Sie liegen in den Truhen der Grüfte, und jeder Herr trägt eine bei sich."), rightW) {
			right = append(right, st.muted.Render(l))
		}
	} else {
		right = append(right, st.gold.Render(rt(fmt.Sprintf(i18n.T("%s, %s"), g.KingName(), f.Title.S()))))
	}
	for i := range content.StoryPages {
		right = append(right, "")
		if i < len(pages) {
			for _, l := range wrap(pageText(g, i), rightW) {
				right = append(right, st.text.Render(l))
			}
		} else {
			right = append(right, st.border.Render(rt(fmt.Sprintf(i18n.T("· · · Seite %d fehlt"), i+1))))
		}
	}
	lines := joinH(left, right, 3)
	keys := i18n.T("Esc zurück")
	switch {
	case act == "wahl" && g.S.UI.Confirm == "side":
		keys = i18n.T("Noch einmal Enter: endgültig entscheiden. Andere Taste bricht ab.")
	case act == "wahl":
		keys = i18n.T("↑↓ wählen · Enter entscheiden (für immer) · Esc später")
	}
	foot := append([]string{""}, st.keyRows(st.muted, keys, iw)...)
	return frame(steady(lines, foot, h-2), iw, taleTitle(game.TaleSalt)+" · g", st, o)
}

// storyEntry: Protokolltexte der Hauptgeschichte.
func storyEntry(e game.Entry) string {
	if s := taleEntry(e); s != "" {
		return s
	}
	switch e.Kind {
	case game.EvAct:
		return fmt.Sprintf(i18n.T("Die Geschichte geht weiter: %s (g)."), actTitle(e.Arg))
	case game.EvPage:
		n, _ := strconv.Atoi(e.Arg)
		return fmt.Sprintf(i18n.T("Eine Chronikseite (%d von %d). Wer war der König? (g)"), n+1, content.StoryPages)
	case game.EvSide:
		return fmt.Sprintf(i18n.T("Die Siegel gehören jetzt %s."), FactionName(e.Arg))
	case game.EvGateShut:
		return fmt.Sprintf(i18n.T("Das Tor des Turms bleibt zu. Es braucht %s Siegel, du hast %s."), e.Arg2, e.Arg)
	case game.EvGateSide:
		return i18n.T("Die Siegel summen, doch das Tor wartet. Entscheide zuerst, wem sie gehören (g).")
	case game.EvSeal:
		return fmt.Sprintf(i18n.T("Ein Salzsiegel: %s von %s."), e.Arg, e.Arg2)
	}
	return ""
}
