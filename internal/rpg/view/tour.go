package view

import (
	"fmt"
	"slices"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// tourCard: Titel, Text und Bild der Rundgangskarte n (1…game.TourCards).
func tourCard(g *game.Game, n int) (title, text, pic string) {
	switch n {
	case game.TourWalk:
		return i18n.T("Gehen"), i18n.T("hjkl, Pfeile oder Ziffernblock: gehen, y u b n schräg. Oder auf die Karte klicken, dann läuft der Held hin. + und - zoomen."), heroPic
	case game.TourLook:
		return i18n.T("Hier und Ziel"), i18n.T("Rechts im Kasten „Hier“ steht, wo du bist, das Hauptziel ◎ und was es hier gibt. × auf der Karte sind frische Spuren: dort lauert etwas. g zeigt die Geschichte, q die Aufträge."), "x/titel"
	case game.TourFight:
		return i18n.T("Der erste Gegner"), i18n.T("Geh ein paar Schritte weiter ins Freie. Etwas Kleines schleicht dort herum und ist leicht zu schlagen. Im Kampf steht hier oben, was gerade klug ist."), "ratte"
	case game.TourGear:
		return i18n.T("Beute anlegen"), i18n.T("Du trägst neue Beute bei dir. i öffnet das Inventar. Was besser ist als das Angelegte, ist dort markiert, Enter legt es an."), "n/t_truhe"
	case game.TourTalent:
		return i18n.T("Ein Talent wählen"), i18n.T("Ein Talentpunkt ist frei. t öffnet den Baum. Jedes Talent verändert, wie du kämpfst; nichts davon ist eine Falle."), heroPic
	case game.TourTown:
		return i18n.T("Ein Ort mit Leuten"), fmt.Sprintf(i18n.T("Der nächste Ort ist %s. Auf der Übersicht m kannst du ihn anklicken, dann läuft der Held von selbst hin. Betreten gibt dir Händler, Heiler und Gerüchte."), tourPlace(g, n)), "o/dorf"
	case game.TourTalk:
		return i18n.T("Jemanden ansprechen"), i18n.T("Betritt einen Ort und geh auf eine Person zu, das spricht sie an. Viele haben einen Auftrag, und ≡ ist der Anschlag mit weiteren."), "p/wirt"
	case game.TourCrypt:
		return i18n.T("Die erste Gruft"), fmt.Sprintf(i18n.T("Unter Ruinen liegen Grüfte mit Truhen und den stärksten Gegnern. Die nächste ist %s. Dort führt > hinab."), tourPlace(g, n)), "skelett"
	case game.TourDeep:
		return i18n.T("Unter der Erde"), i18n.T("Gegner bewegen sich, wenn du dich bewegst. Truhen lohnen sich, Schreine auch. < führt wieder hinaus, sobald es eng wird."), "skelett"
	}
	return i18n.T("Rasten"), i18n.T(". rastet und gibt Leben und Kraft zurück. Damit kennst du alles Nötige. F1 zeigt alle Tasten, F10 parkt das Spiel, gespeichert wird von selbst."), heroPic
}

// tourPlace: „Name (12 Felder nach Osten)“.
func tourPlace(g *game.Game, n int) string {
	i := g.TourPlace(n)
	if i < 0 {
		return "—"
	}
	return g.W.Places[i].Name + goalWay(g, i)
}

// tourHint: was in Kampf, Beute, Ort und Gruft gerade zu tun ist.
func tourHint(g *game.Game) (title, text string) {
	n := g.S.UI.Tour
	switch {
	case g.S.UI.Screen == game.ScrAfter && g.S.After != nil:
		if n <= game.TourGear {
			return i18n.T("Beute"), i18n.T("a nimmt alles auf, Enter nur das Gewählte. Esc geht weiter.")
		}
	case g.S.Battle != nil && g.S.UI.Screen == "":
		if n <= game.TourGear {
			return i18n.T("Kämpfen"), tourFightHint(g)
		}
	case g.InTown():
		if n == game.TourTown || n == game.TourTalk {
			return i18n.T("Jemanden ansprechen"), i18n.T("Geh auf eine Person zu oder klick sie an. Im Gespräch wählst du mit ↑↓ und Enter. Esc verlässt den Ort.")
		}
	case g.InCrypt() && g.S.UI.Screen == "":
		if n >= game.TourCrypt {
			t, s, _ := tourCard(g, max(n, game.TourDeep))
			return t, s
		}
	}
	return "", ""
}

// tourFightHint: der nächste kluge Zug, in dieser Reihenfolge: Gefahr
// verlassen, heilen, zuschlagen, schießen, herangehen.
func tourFightHint(g *game.Game) string {
	b, h := g.S.Battle, &g.S.Hero
	me := b.Units[0]
	near := 99
	for _, u := range b.Units[1:] {
		if u.HP > 0 {
			near = min(near, game.Dist(game.Point{X: me.X, Y: me.Y}, game.Point{X: u.X, Y: u.Y}))
		}
	}
	threat := false
	for _, u := range b.Units[1:] {
		threat = threat || u.HP > 0 && u.Wind && slices.Contains(u.Area, game.Point{X: me.X, Y: me.Y})
	}
	switch {
	case threat:
		return i18n.T("Du stehst auf !!: dort schlägt es gleich ein. Geh jetzt einen Schritt zur Seite.")
	case h.HP*3 < h.MaxHP():
		return i18n.T("Dein Leben ist knapp. i öffnet das Inventar für einen Trank, über den linken Rand fliehst du.")
	case near <= 1:
		return i18n.T("Er steht neben dir. Geh auf ihn zu oder klick ihn an, das ist dein Schlag.")
	}
	return i18n.T("Geh auf den Gegner zu, jeder Schritt ist ein Zug. f schießt oder zaubert aus der Ferne.")
}

// tourStrip: schmaler Streifen mit tourHint über Kampf, Beute, Ort und Gruft.
// Er ist immer gleich hoch, damit darunter nichts springt.
func tourStrip(g *game.Game, w, h int, st sty, o Options) []string {
	if g.S.UI.Tour <= 0 || g.NeedsHero() || h < 28 || w < 60 {
		return nil
	}
	title, text := tourHint(g)
	if text == "" {
		return nil
	}
	st.border = st.accent // hebt sich von den Kästen darunter ab
	return frame(steady(st.wrapKeys(st.text, text, w-4), nil, 2), w-4, fmt.Sprintf(i18n.T("Erste Schritte %d/%d · %s"), g.S.UI.Tour, game.TourCards, title), st, o)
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
		pic = faceLines(g.S.Hero.Look(), st.base)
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
