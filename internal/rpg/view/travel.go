package view

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Gefahr vorher sehen: Farbe und Wort, wie stark ein Gegner für den Helden
// ist. Die Farbe steht nie allein, das Wort steht im Kasten daneben.

var (
	dangerFgs = [4]rgb{hexc("#9ece6a"), hexc("#ffd75f"), hexc("#ff9e64"), hexc("#ff5f6d")}
	pinFg     = hexc("#7dcfff")
)

// dangerName: Wort zur Gefahr (game.Danger).
func dangerName(d int) string {
	switch d {
	case 0:
		return i18n.T("leicht")
	case 1:
		return i18n.T("ebenbürtig")
	case 2:
		return i18n.T("gefährlich")
	}
	return i18n.T("tödlich")
}

func dangerColor(d int) rgb { return dangerFgs[min(max(d, 0), 3)] }

func dangerStyle(d int) lipgloss.Style { return dangerColor(d).fg().UnsetBackground().Bold(true) }

// trackDanger: Gefahr der Spuren auf Feld x/y (nur bei Spuren sinnvoll).
func trackDanger(g *game.Game, x, y int) int {
	e, _ := content.Get().Enemy(g.TrackEnemy(x, y))
	return g.Danger(e.Level, false)
}

// ---------------------------------------------------------------- Reiseziele

// targetName: Name eines Reiseziels.
func targetName(g *game.Game, t game.Target) string {
	if t.Place >= 0 {
		return g.W.Places[t.Place].Name
	}
	if t.Spot != "" {
		return spotArg(t.Spot)
	}
	return fmt.Sprintf(i18n.T("Wegmarke %d"), t.Pin)
}

// travelArg: Ziel im Protokoll („#3“ = Wegmarke 3).
func travelArg(s string) string {
	if n, ok := strings.CutPrefix(s, "#"); ok {
		return fmt.Sprintf(i18n.T("Wegmarke %s"), n)
	}
	if n, ok := strings.CutPrefix(s, "@"); ok {
		return spotArg(n)
	}
	return s
}

func targetGlyph(g *game.Game, t game.Target) string {
	if where, kind, ok := strings.Cut(t.Spot, ":"); ok {
		if where == game.AtCamp {
			return campFg.fg().UnsetBackground().Bold(true).Render("⌂")
		}
		gl, fg := spotGlyph(game.Spot{Kind: kind, Grand: where == game.AtGrand})
		return fg.fg().UnsetBackground().Bold(true).Render(string(gl))
	}
	if t.Place < 0 {
		return pinFg.fg().UnsetBackground().Bold(true).Render("◆")
	}
	k := g.W.Places[t.Place].Kind
	return placeColor(k).fg().UnsetBackground().Render(string(placeGlyph(k)))
}

// span: Dauer in Stunden und Minuten.
func span(mins int) string {
	if mins < 60 {
		return fmt.Sprintf(i18n.T("%d Min."), mins)
	}
	return fmt.Sprintf(i18n.T("%d Std. %d Min."), mins/60, mins%60)
}

// travelInfo: Dauer und Weg zum gewählten Ziel oder warum es nicht geht.
func travelInfo(g *game.Game, t game.Target) (string, bool) {
	if g.Plane() != "welt" {
		return i18n.T("Reisen geht nur unter freiem Himmel"), false
	}
	keys, mins := g.TravelPlan(t)
	if keys == nil {
		return i18n.T("kein bekannter Weg dorthin"), false
	}
	return fields(len(keys)) + " · " + span(mins), true
}

// travelLines: Spalte „Reiseziele“ der Übersicht mit h Zeilen. Die Liste
// blättert mit der Auswahl, Auskunft und Tasten stehen fest unten.
func travelLines(g *game.Game, w, h int, st sty, o Options) []string {
	ts := g.TravelTargets()
	var foot []string
	if len(ts) == 0 {
		foot = append(foot, "")
		for _, l := range wrap(i18n.T("Noch kein Ziel entdeckt. Geh hinaus: Orte in Sichtweite erscheinen hier."), w) {
			foot = append(foot, st.muted.Render(l))
		}
		return steady(nil, foot, h)
	}
	sel := min(g.S.UI.Sel, len(ts)-1)
	t := ts[sel]
	info, ok := travelInfo(g, t)
	style := st.text
	if !ok {
		style = st.danger
	}
	foot = append(foot, "", st.gold.Render(ansi.Truncate(targetName(g, t), w, "…")))
	for _, l := range wrap(info, w) {
		foot = append(foot, style.Render(l))
	}
	for _, l := range wrap(i18n.T("Begegnungen wie beim Gehen, die Reise hält dann an."), w) {
		foot = append(foot, st.muted.Render(l))
	}
	foot = append(foot, "")
	foot = append(foot, st.keyRows(st.muted, i18n.T("↑↓ Ziel · Enter reisen · m zurück"), w)...)
	n := max(1, h-len(foot))
	top := min(max(0, sel-n/2), max(0, len(ts)-n))
	var body []string
	for i := top; i < min(len(ts), top+n); i++ {
		d := fmt.Sprintf("%d", ts[i].Dist)
		name := ansi.Truncate(targetName(g, ts[i]), max(1, w-5-len(d)), "…")
		pad := strings.Repeat(" ", max(1, w-4-lipgloss.Width(name)-len(d)))
		mark, ns := "  ", st.text
		if i == sel {
			mark, ns = st.gold.Render("▸ "), st.gold
		}
		row := mark + targetGlyph(g, ts[i]) + " " + ns.Render(name) + pad + st.muted.Render(d)
		body = append(body, o.cell(row, Grid{Plane: "ziele", Y0: top, CW: w, CH: 1}, i-top))
	}
	return steady(body, foot, h)
}
