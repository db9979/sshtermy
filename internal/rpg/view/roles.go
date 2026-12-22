package view

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// healFg: Heilung bei Gegnern.
var healFg = hexc("#9ece6a")

// Rollen der Gegner in Worten, dazu der Preis der Flucht.

func roleName(r string) string {
	switch r {
	case game.RoleShield:
		return i18n.T("Schildträger")
	case game.RolePack:
		return i18n.T("Rudeltier")
	case game.RoleArcher:
		return i18n.T("Schütze")
	case game.RoleHealer:
		return i18n.T("Heiler")
	case game.RoleSneak:
		return i18n.T("Schleicher")
	case game.RoleBrute:
		return i18n.T("Brecher")
	case game.RoleCoward:
		return i18n.T("Feigling")
	}
	return ""
}

// roleText: was die Rolle tut und was dagegen hilft.
func roleText(r string) string {
	switch r {
	case game.RoleShield:
		return i18n.T("deckt, wer neben ihm steht (Rüstung +2). Zuerst fällen.")
	case game.RolePack:
		return i18n.T("trifft besser, wenn ein anderer dich bedrängt. Einzeln stellen.")
	case game.RoleArcher:
		return i18n.T("weicht aus, wenn du nah kommst. Deckung suchen, an den Rand drängen.")
	case game.RoleHealer:
		return i18n.T("heilt Verletzte alle drei Runden. Zuerst fällen.")
	case game.RoleSneak:
		return i18n.T("sein erster Schlag sitzt fast immer und trifft härter.")
	case game.RoleBrute:
		return i18n.T("stößt dich zurück. Kein Feuer im Rücken haben.")
	case game.RoleCoward:
		return i18n.T("läuft davon, wenn er verliert, und nimmt die Beute mit.")
	}
	return ""
}

// roleLines: Rolle eines Gegners, umbrochen.
func roleLines(e content.Enemy, w int, st sty) []string {
	if e.Role == "" {
		return nil
	}
	var out []string
	for i, l := range wrap(roleName(e.Role)+": "+roleText(e.Role), max(4, w-2)) {
		if i > 0 {
			l = "  " + l
		}
		out = append(out, st.accent.Render(l))
	}
	return out
}

// fleeLines: „über den Rand: fliehen“ und was es jetzt kostet, schmal in zwei
// Zeilen.
func fleeLines(g *game.Game, w int) []string {
	hits, salt := g.FleePrice()
	s := i18n.T("über den Rand: fliehen")
	var cost string
	switch {
	case len(hits) == 1 && salt > 0:
		cost = fmt.Sprintf(i18n.T("1 Hieb, %d Salz"), salt)
	case len(hits) > 0 && salt > 0:
		cost = fmt.Sprintf(i18n.T("%d Hiebe, %d Salz"), len(hits), salt)
	case len(hits) == 1:
		cost = i18n.T("1 Hieb")
	case len(hits) > 0:
		cost = fmt.Sprintf(i18n.T("%d Hiebe"), len(hits))
	case salt > 0:
		cost = fmt.Sprintf(i18n.T("%d Salz"), salt)
	default:
		return []string{s}
	}
	if one := s + " (" + cost + ")"; lipgloss.Width(one) <= w {
		return []string{one}
	}
	return []string{s, "  " + cost}
}

// roleEntry: Protokoll zu Rollen und Flucht.
func roleEntry(e game.Entry) string {
	switch e.Kind {
	case game.EvMate:
		return fmt.Sprintf(i18n.T("Dabei ist auch: %s."), EnemyName(e.Arg))
	case game.EvMend:
		n, who, _ := strings.Cut(e.Arg2, "|")
		return fmt.Sprintf(i18n.T("%s heilt %s: %s Lebenspunkte."), EnemyName(e.Arg), EnemyName(who), n)
	case game.EvShove:
		return fmt.Sprintf(i18n.T("%s stößt dich ein Feld zurück."), EnemyName(e.Arg))
	case game.EvPanic:
		return fmt.Sprintf(i18n.T("%s verliert den Mut und läuft."), EnemyName(e.Arg))
	case game.EvRanOff:
		return fmt.Sprintf(i18n.T("%s ist entkommen. Halbe Erfahrung, keine Beute."), EnemyName(e.Arg))
	case game.EvFleePr:
		return fmt.Sprintf(i18n.T("Beim Rennen verlierst du %s Salz."), e.Arg)
	}
	return ""
}
