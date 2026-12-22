package view

import (
	"fmt"
	"strings"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Erzfeind, Wetter, Fraktionskriege (Meilenstein 10b).

// NemesisTitle: Beiname in der Sprache.
func NemesisTitle(i int) string {
	ts := content.Get().Towns.Titles
	if i < 0 || i >= len(ts) {
		return ""
	}
	return ts[i].S()
}

// NemesisName: „Grimm der Knochenbrecher“.
func NemesisName(g *game.Game) string {
	n := g.S.World.Nemesis
	if n == nil {
		return ""
	}
	return n.Name + " " + NemesisTitle(n.Title)
}

// UnitName: Name einer Figur im Kampf (der Erzfeind mit Namen und Rang).
func UnitName(g *game.Game, u game.Unit) string {
	if u.Nem > 0 && g.S.World.Nemesis != nil {
		return fmt.Sprintf(i18n.T("%s (%s, Rang %d)"), NemesisName(g), EnemyName(u.Enemy), u.Nem)
	}
	if b := g.S.Battle; b != nil && b.Shade != nil && u.Echo > 0 {
		return shadeName(*b.Shade)
	}
	if u.Echo > 0 || g.Echo() != nil && strings.HasPrefix(u.Enemy, "blut_") {
		return echoName(g)
	}
	if len(u.Traits) > 0 {
		return fmt.Sprintf(i18n.T("%s (Anführer)"), EnemyName(u.Enemy))
	}
	if u.Guard {
		return fmt.Sprintf(i18n.T("%s (Wächter)"), EnemyName(u.Enemy))
	}
	return EnemyName(u.Enemy)
}

// WeatherName: Wetter in der Sprache.
func WeatherName(w string) string {
	switch w {
	case game.WRain:
		return i18n.T("Regen")
	case game.WFog:
		return i18n.T("Nebel")
	case game.WStorm:
		return i18n.T("Sturm")
	}
	return i18n.T("klar")
}

func livelyEntry(e game.Entry) string {
	switch e.Kind {
	case game.EvNemesis:
		return fmt.Sprintf(i18n.T("%s (%s) hat sich deinen Namen gemerkt und wird stärker."), e.Arg2, EnemyName(e.Arg))
	case game.EvNemesisSeen:
		return fmt.Sprintf(i18n.T("Dein Erzfeind %s stellt sich dir!"), e.Arg)
	case game.EvNemesisDown:
		return fmt.Sprintf(i18n.T("Rache: %s ist gefallen."), e.Arg)
	case game.EvWar:
		return fmt.Sprintf(i18n.T("Nachricht: %s drängt %s zurück."), FactionName(e.Arg), FactionName(e.Arg2))
	}
	return ""
}
