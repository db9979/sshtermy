package view

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Stellen für Küche und Handwerk: Zeichen auf der Karte, Auskunft im Kasten
// „Hier“ und der Wegweiser oben in Werkbank und Küche.

var (
	spotFg  = hexc("#ff9e64")
	grandFg = map[string]rgb{game.StFire: hexc("#ffd75f"), game.StAnvil: hexc("#c0caf5"), game.StKettle: hexc("#9ece6a")}
	forgeFg = hexc("#ff9e64")
)

func spotGlyph(s game.Spot) (rune, rgb) {
	if s.Grand {
		return '◉', grandFg[s.Kind]
	}
	return '▲', spotFg
}

// stationName: Feuer, Amboss, Kessel.
func stationName(kind string) string {
	switch kind {
	case game.StAnvil:
		return i18n.T("Amboss")
	case game.StKettle:
		return i18n.T("Kessel")
	}
	return i18n.T("Kochfeuer")
}

// spotName: Name einer Stelle (where wie game.StationHere).
func spotName(where, kind string) string {
	switch where {
	case game.AtTown:
		switch kind {
		case game.StAnvil:
			return i18n.T("Schmiede")
		case game.StKettle:
			return i18n.T("Tempel")
		}
		return i18n.T("Taverne")
	case game.AtCamp:
		return i18n.T("dein Lager")
	case game.AtCrypt:
		return i18n.T("verlassene Schmiede")
	case game.AtGrand:
		switch kind {
		case game.StAnvil:
			return i18n.T("Zwergenesse")
		case game.StKettle:
			return i18n.T("Hexenkessel")
		}
		return i18n.T("alter Backofen")
	}
	return i18n.T("Feuerstelle")
}

// spotArg: „Wo:Art“ aus Reiseziel und Protokoll.
func spotArg(s string) string {
	where, kind, _ := strings.Cut(s, ":")
	return spotName(where, kind)
}

func spotPic(where, kind string) string {
	if where == game.AtCrypt {
		return "n/s_schmiede"
	}
	if where == game.AtGrand {
		return map[string]string{game.StFire: "n/s_ofen", game.StAnvil: "n/s_esse", game.StKettle: "n/s_kessel"}[kind]
	}
	return "n/s_feuer"
}

// glowText: was die besondere Stelle gerade kann.
func glowText(g *game.Game, kind string) string {
	if n := g.GlowIn(); n == 1 {
		return i18n.T("Ab morgen gelingt hier wieder etwas Besonderes.")
	} else if n > 1 {
		return fmt.Sprintf(i18n.T("In %d Tagen gelingt hier wieder etwas Besonderes."), n)
	}
	switch kind {
	case game.StAnvil:
		return i18n.T("Das nächste Schmiedestück wird mindestens selten.")
	case game.StKettle:
		return i18n.T("Der nächste Sud ergibt zwei Tränke mehr.")
	}
	return i18n.T("Das nächste Essen hält drei Kämpfe länger.")
}

// stationLine: Wegweiser zur Stelle: hier, oder die nächste mit Entfernung
// und der Taste r. Ein Klick auf die Zeile geht hin.
func stationLine(g *game.Game, kind string, w int, st sty) string {
	name := stationName(kind) + ": "
	if where := g.StationHere(kind); where != "" {
		s := name + i18n.T("hier") + " (" + spotName(where, kind) + ")"
		if g.Glowing(kind) {
			s += " · " + glowText(g, kind)
		}
		return st.ok.Render(ansi.Truncate(s, w, "…"))
	}
	n, ok := g.NearStation(kind)
	if !ok {
		return st.muted.Render(ansi.Truncate(name+i18n.T("noch keiner entdeckt"), w, "…"))
	}
	where := spotName(n.Where, kind)
	if n.Where == game.AtTown && g.S.Town == nil {
		where = g.W.Places[n.Place].Name
	}
	switch {
	case g.S.Crypt != nil && n.Where != game.AtCrypt:
		return st.muted.Render(ansi.Truncate(name+fmt.Sprintf(i18n.T("draußen, %s"), where), w, "…"))
	case n.Dist == 0 && g.S.Town == nil:
		where = fmt.Sprintf(i18n.T("%s, hier im Ort"), where)
	default:
		where += ", " + fields(n.Dist)
	}
	if !g.CanGo(kind) {
		return st.muted.Render(ansi.Truncate(name+where, w, "…"))
	}
	tail := i18n.T("r hingehen")
	txt := ansi.Truncate(name+where, max(4, w-ansi.StringWidth(tail)-4), "…")
	return st.press(st.gold.Render(txt)+st.muted.Render(" · ")+st.key.Render("r")+st.muted.Render(strings.TrimPrefix(tail, "r")), "r")
}

// spotHere: Zeilen im Kasten „Hier“ für eine Stelle in der Wildnis.
func spotHere(g *game.Game, w int, st sty) []string {
	s, ok := g.SpotHere()
	if !ok {
		return nil
	}
	where := game.AtSpot
	if s.Grand {
		where = game.AtGrand
	}
	var out []string
	for _, l := range wrap(spotName(where, s.Kind), w) {
		out = append(out, st.gold.Render(l))
	}
	if s.Grand {
		for _, l := range wrap(glowText(g, s.Kind), w) {
			out = append(out, st.text.Render(l))
		}
	}
	key := i18n.T("Enter kochen")
	switch s.Kind {
	case game.StAnvil:
		key = i18n.T("Enter schmieden")
	case game.StKettle:
		key = i18n.T("Enter brauen")
	}
	return append(out, st.keyRows(st.gold, key, w)...)
}

// townStations: im Ort, was neben dem Helden steht.
func townStations(g *game.Game, w int, st sty) []string {
	var out []string
	for _, k := range game.Stations {
		if g.StationHere(k) == "" {
			continue
		}
		s := i18n.T("Am Herd: K kochen")
		switch k {
		case game.StAnvil:
			s = i18n.T("Am Amboss: w schmieden")
		case game.StKettle:
			s = i18n.T("Am Kessel: w brauen")
		}
		if where, what, ok := strings.Cut(s, ": K "); ok { // große Buchstaben erkennt keyRows nicht
			out = append(out, st.gold.Render(where+": ")+st.key.Render("K")+st.gold.Render(" "+what))
			continue
		}
		out = append(out, st.keyRows(st.gold, s, w)...)
	}
	return out
}

// stationEntry: Protokollzeilen ("" = keine).
func stationEntry(e game.Entry) string {
	switch e.Kind {
	case game.EvSpotSee:
		dir, n, _ := strings.Cut(e.Arg2, "|")
		name := spotName(game.AtGrand, e.Arg)
		if n == "0" {
			return fmt.Sprintf(i18n.T("Eine besondere Stelle: %s."), name)
		}
		return fmt.Sprintf(i18n.T("Eine besondere Stelle: %s, %s nach %s."), name, fieldsS(n), DirName(dir))
	case game.EvGlow:
		switch e.Arg {
		case game.StAnvil:
			return i18n.T("Die Zwergenesse lodert auf, dann sinkt die Glut für eine Woche.")
		case game.StKettle:
			return i18n.T("Der Hexenkessel kichert und gibt zwei Tränke mehr her. Nun ruht er eine Woche.")
		}
		return i18n.T("Der alte Backofen tut sein Bestes. Nun ruht er eine Woche.")
	case game.EvForgeSee:
		return i18n.T("Eine verlassene Schmiede. Der Amboss hält noch genau ein Werk aus, und der Lärm wird alles hier wecken.")
	case game.EvClang:
		return i18n.T("Der Amboss zerspringt. Der Schlag hallt durch alle Gänge, und etwas antwortet.")
	case game.EvStationNo:
		if e.Arg2 == "crypt" {
			return i18n.T("Dafür musst du erst wieder ans Tageslicht.")
		}
		return i18n.T("So eine Stelle kennst du noch nicht.")
	}
	return ""
}
