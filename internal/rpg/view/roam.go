package view

import (
	"fmt"
	"unicode"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Gefahrenzonen und Wesen auf der Karte: Unland und Totenland sind auf Karte
// und Übersicht eingefärbt und beim Namen genannt; Wesen tragen den
// Buchstaben aus dem Kampf (groß, damit er nicht wie eine Taste aussieht) in der Farbe ihrer Gefahr.

var (
	badTint  = hexc("#96381f")
	deadTint = hexc("#5a2a78")
	gameFg   = hexc("#e6d3b0")
	huntBg   = hexc("#5a1f24")
)

// ZoneName: Name einer Gefahrenzone.
func ZoneName(z int) string {
	switch z {
	case game.ZoneSafe:
		return i18n.T("Geleitland")
	case game.ZoneBad:
		return i18n.T("Unland")
	case game.ZoneDead:
		return i18n.T("Totenland")
	}
	return i18n.T("Wildnis")
}

// zoneNote: was die Zone bedeutet.
func zoneNote(z int) string {
	switch z {
	case game.ZoneSafe:
		return i18n.T("bewacht, wenig Begegnungen")
	case game.ZoneBad:
		return fmt.Sprintf(i18n.T("stärkere Gegner, Beute +%d %%"), game.ZoneLoot[z])
	case game.ZoneDead:
		return fmt.Sprintf(i18n.T("weit überlegene Gegner, Beute +%d %%"), game.ZoneLoot[z])
	}
	return i18n.T("gewöhnliche Gegner")
}

// zoneTint: Farbe c eines Feldes in Zone z.
func zoneTint(c rgb, z int) rgb {
	switch z {
	case game.ZoneBad:
		return c.mix(badTint, 0.42)
	case game.ZoneDead:
		return c.mix(deadTint, 0.62)
	}
	return c
}

// RoamName: Name eines Wesens auf der Karte.
func RoamName(id string) string {
	switch id {
	case game.Deer:
		return i18n.T("Reh")
	case game.Hare:
		return i18n.T("Hase")
	}
	return EnemyName(id)
}

// roamCell: Zeichen eines Wesens; Jäger stehen auf rotem Grund.
func roamCell(g *game.Game, m game.Roamer, bg rgb) mcell {
	if m.Game() {
		gl := 'Y'
		if m.ID == game.Hare {
			gl = '•'
		}
		return mcell{gl, gameFg, bg, true}
	}
	e, _ := content.Get().Enemy(m.ID)
	if m.Mood == game.MoodHunt {
		bg = huntBg
	}
	return mcell{unicode.ToUpper([]rune(e.Glyph)[0]), dangerColor(g.Danger(g.WildLevel(e, m.X, m.Y), false)), bg, true}
}

// nearRoamer: das nächste sichtbare Wesen, Jäger zuerst (-1: keins).
func nearRoamer(g *game.Game) int {
	best, score := -1, 0
	for i, m := range g.S.Roam {
		if !g.Visible(m.X, m.Y) {
			continue
		}
		d := game.Dist(game.Point{X: m.X, Y: m.Y}, g.S.Pos)
		if m.Mood == game.MoodHunt {
			d -= 100
		}
		if best < 0 || d < score {
			best, score = i, d
		}
	}
	return best
}

// roamLine: das nächste Wesen in Worten (Kasten „Hier“).
func roamLine(g *game.Game) (string, int) {
	i := nearRoamer(g)
	if i < 0 || g.NeedsHero() {
		return "", 0
	}
	m := g.S.Roam[i]
	how := i18n.T("zieht umher")
	switch m.Mood {
	case game.MoodHunt:
		how = i18n.T("jagt dich")
	case game.MoodFlee:
		how = i18n.T("flieht")
	}
	if m.Game() {
		return fmt.Sprintf(i18n.T("%s · %s · Wild"), RoamName(m.ID), how), 0
	}
	e, _ := content.Get().Enemy(m.ID)
	d := g.Danger(g.WildLevel(e, m.X, m.Y), false)
	return RoamName(m.ID) + " · " + how + " · " + dangerName(d), d
}

// roamSprite: Bild des nächsten Wesens, sonst der Rabe mit Post aus sshTermy,
// sonst die Zone (nur Unland und Totenland).
func roamSprite(g *game.Game, post bool) string {
	if i := nearRoamer(g); i >= 0 {
		if m := g.S.Roam[i]; m.Game() {
			return "n/" + m.ID
		}
		return g.S.Roam[i].ID
	}
	if s, ok := g.SpotHere(); ok {
		if s.Grand {
			return spotPic(game.AtGrand, s.Kind)
		}
		return spotPic(game.AtSpot, s.Kind)
	}
	if post {
		return "n/rabenpost"
	}
	return []string{"", "", "n/unland", "n/totenland"}[g.HeroZone()]
}

// roamEntry: Protokollzeilen ("" = keine).
func roamEntry(e game.Entry) string {
	switch e.Kind {
	case game.EvZone:
		switch e.Arg {
		case "3":
			return i18n.T("Du betrittst Totenland. Hier ist dir jeder Gegner weit überlegen, aber was sie tragen, lohnt sich.")
		case "2":
			return i18n.T("Du betrittst Unland. Die Gegner sind hier etwas stärker als du, die Beute ist besser.")
		}
		return i18n.T("Du lässt das üble Land hinter dir.")
	case game.EvRoamHunt:
		return fmt.Sprintf(i18n.T("%s hat dich gewittert und kommt näher."), RoamName(e.Arg))
	case game.EvRoamLost:
		return fmt.Sprintf(i18n.T("%s gibt die Jagd auf."), RoamName(e.Arg))
	case game.EvRoamCatch:
		return fmt.Sprintf(i18n.T("%s erlegt: %s× Wildfleisch."), RoamName(e.Arg), e.Arg2)
	case game.EvSurprise:
		return fmt.Sprintf(i18n.T("%s hat dich nicht kommen sehen: du bist zuerst dran."), RoamName(e.Arg))
	}
	return ""
}
