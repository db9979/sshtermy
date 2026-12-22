package view

import (
	"fmt"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// tourCard: Titel, Text und Bild der Rundgangskarte n (1…game.TourCards).
func tourCard(g *game.Game, n int) (title, text, pic string) {
	switch n {
	case 1:
		return i18n.T("Gehen"), i18n.T("hjkl, Pfeile oder Ziffernblock: gehen, y u b n schräg. Oder auf die Karte klicken, dann läuft der Held hin. + und - zoomen."), heroPic
	case 2:
		return i18n.T("Hier und Ziel"), i18n.T("Rechts im Kasten „Hier“ steht, wo du bist, das Hauptziel ◎ und was es hier gibt. × auf der Karte sind frische Spuren: dort lauert etwas. g zeigt die Geschichte, q die Aufträge."), "x/titel"
	case 3:
		return i18n.T("Kämpfen"), i18n.T("Unterwegs kommen Begegnungen. Auf einen Gegner gehen schlägt zu, f schießt oder zaubert, über den Rand fliehst du. Ein Klick auf einen Gegner zielt."), "ratte"
	}
	return i18n.T("Der Held"), i18n.T("c Heldenbogen, t Talente, i Inventar. Freie Punkte leuchten im Heldenkasten. F1 zeigt alle Tasten, F10 parkt das Spiel."), heroPic
}

// tourLines: Rundgangskarte als Kasten der Breite w (leer: keine).
func tourLines(g *game.Game, w int, st sty, o Options) []string {
	n := g.S.UI.Tour
	if n <= 0 || g.NeedsHero() || w < 30 {
		return nil
	}
	title, text, picID := tourCard(g, n)
	pic := spriteLines(picID, st.base)
	if picID == heroPic {
		pic = faceLines(heroLook(&g.S.Hero), st.base)
	}
	tw := w - 4
	if pic != nil && w >= SpriteCols+40 {
		tw -= SpriteCols + 2
	} else {
		pic = nil
	}
	body := []string{}
	body = append(body, st.wrapKeys(st.text, text, tw)...)
	body = append(body, "", st.keys(st.muted, ansi.Truncate(i18n.T("geht weiter, sobald du es getan hast · Esc Rundgang beenden"), tw, "…")))
	if pic != nil {
		body = joinH(pic, body, 2)
	}
	return frame(body, w-4, fmt.Sprintf(i18n.T("Erste Schritte %d/%d · %s"), n, game.TourCards, title), st, o)
}
