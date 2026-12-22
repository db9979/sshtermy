package view

import (
	"fmt"
	"strings"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Zustände im Kampf und Meldungen der Talente.

// CondName: Name eines Zustands.
func CondName(c string) string {
	switch c {
	case game.CondPoison:
		return i18n.T("Gift")
	case game.CondBleed:
		return i18n.T("Blutung")
	case game.CondStun:
		return i18n.T("Betäubt")
	case game.CondSteady:
		return i18n.T("Gefasst")
	case game.CondFear:
		return i18n.T("Furcht")
	case game.CondCurse:
		return i18n.T("Verflucht")
	case game.CondMark:
		return i18n.T("Gezeichnet")
	case game.CondSlow:
		return i18n.T("Langsam")
	case game.CondBless:
		return i18n.T("Gesegnet")
	case game.CondHidden:
		return i18n.T("Unsichtbar")
	case game.CondWard:
		return i18n.T("Schutzzeichen")
	case game.CondRage:
		return i18n.T("Wut")
	case game.CondFrenzy:
		return i18n.T("Blutrausch")
	case game.CondFury:
		return i18n.T("Heiliger Zorn")
	case game.CondDark:
		return i18n.T("Ewige Nacht")
	case game.CondTime:
		return i18n.T("Zeitstille")
	case game.CondAlly:
		return i18n.T("Helfer")
	case game.CondWolf:
		return i18n.T("Wolfsgestalt")
	case game.CondBear:
		return i18n.T("Bärengestalt")
	case game.CondPrimal:
		return i18n.T("Urgestalt")
	case game.CondFreeze:
		return i18n.T("Festgefroren")
	}
	return c
}

// CondDesc: was ein Zustand tut; hero: beim Helden, sonst beim Gegner.
func CondDesc(c string, hero bool) string {
	switch c {
	case game.CondPoison:
		return i18n.T("Schaden zu Beginn jedes Zuges")
	case game.CondBleed:
		return i18n.T("Schaden zu Beginn jedes Zuges, doppelt nach dem Gehen")
	case game.CondStun:
		return i18n.T("setzt aus")
	case game.CondSteady:
		return i18n.T("kann nicht gleich wieder betäubt werden")
	case game.CondFear:
		if hero {
			return i18n.T("Angriffe mit Nachteil")
		}
		return i18n.T("weicht zurück")
	case game.CondCurse:
		if hero {
			return i18n.T("Angriffe mit Nachteil")
		}
		return i18n.T("trifft schlechter und nimmt 2 Schaden mehr")
	case game.CondMark:
		return i18n.T("nimmt 2 Schaden mehr")
	case game.CondSlow:
		return i18n.T("kommt kaum voran")
	case game.CondBless:
		return i18n.T("+2 Treffer, +1 Rüstung")
	case game.CondHidden:
		return i18n.T("Angriffe mit Vorteil, Gegner mit Nachteil")
	case game.CondWard:
		return i18n.T("der nächste Treffer prallt ab")
	case game.CondRage:
		return i18n.T("mehr Schaden, nachdem du getroffen wurdest")
	case game.CondFrenzy:
		return i18n.T("+2 Treffer, +4 Schaden, jeder Besiegte verlängert ihn um 2 Runden")
	case game.CondFury:
		return i18n.T("doppelter Schaden")
	case game.CondDark:
		return i18n.T("alle Gegner greifen mit Nachteil an")
	case game.CondTime:
		return i18n.T("du handelst, alle anderen stehen still")
	case game.CondAlly:
		return i18n.T("greift am Ende deines Zuges mit an")
	case game.CondWolf:
		return i18n.T("zwei schnelle Bisse je Zug")
	case game.CondBear:
		return i18n.T("ein schwerer Prankenhieb je Zug, +3 Rüstung")
	case game.CondPrimal:
		return i18n.T("zwei schwere Schläge je Zug, +3 Rüstung")
	}
	return ""
}

func roundsS(n int) string {
	if n == 1 {
		return i18n.T("eine Runde")
	}
	return fmt.Sprintf(i18n.T("%d Runden"), n)
}

// condText: „Gift 2 · Furcht 1“ für die Figur ("" = nichts).
func condText(u game.Unit) string {
	var out []string
	for _, c := range game.Conds {
		switch n := u.Cond[c]; {
		case n <= 0:
		case n >= game.CondForever:
			out = append(out, CondName(c))
		default:
			out = append(out, fmt.Sprintf("%s %d", CondName(c), n))
		}
	}
	return strings.Join(out, " · ")
}

// talentEntry: Protokolltexte der Zustände und Talente.
func talentEntry(e game.Entry) string {
	who := EnemyName(e.Arg)
	c, n, _ := strings.Cut(e.Arg2, "|")
	switch e.Kind {
	case game.EvCond:
		if e.Arg == "" {
			return fmt.Sprintf(i18n.T("Du leidest unter %s (%s Runden): %s."), CondName(c), n, CondDesc(c, true))
		}
		return fmt.Sprintf(i18n.T("%s: %s (%s Runden)."), who, CondName(c), n)
	case game.EvDot:
		if e.Arg == "" {
			return fmt.Sprintf(i18n.T("%s: %s Schaden für dich."), CondName(c), n)
		}
		return fmt.Sprintf(i18n.T("%s: %s Schaden gegen %s."), CondName(c), n, who)
	case game.EvSaved:
		return fmt.Sprintf(i18n.T("Du schüttelst es ab: %s."), CondName(e.Arg))
	case game.EvStuns:
		return i18n.T("Du bist betäubt und setzt aus.")
	case game.EvAlly:
		return fmt.Sprintf(i18n.T("Dein Helfer trifft %s: %s Schaden."), who, e.Arg2)
	case game.EvPush:
		if e.Arg2 == "0" {
			return fmt.Sprintf(i18n.T("%s prallt gegen ein Hindernis."), who)
		}
		return fmt.Sprintf(i18n.T("%s wird zurückgestoßen (%s)."), who, fieldsS(e.Arg2))
	case game.EvBroke:
		return fmt.Sprintf(i18n.T("Der große Angriff von %s bricht ab!"), who)
	case game.EvProc:
		foe := EnemyName(e.Arg2)
		switch e.Arg {
		case "arrow_catch":
			return fmt.Sprintf(i18n.T("Du fängst das Geschoss von %s aus der Luft."), foe)
		case "block":
			return fmt.Sprintf(i18n.T("Dein Schild fängt den Schlag von %s ab."), foe)
		case "ward":
			return fmt.Sprintf(i18n.T("Das Schutzzeichen hält den Treffer von %s auf und verlischt."), foe)
		case "thorns":
			return fmt.Sprintf(i18n.T("%s sticht sich an deinen Dornen."), foe)
		case "multishot":
			return fmt.Sprintf(i18n.T("Der zweite Pfeil trifft %s."), foe)
		case "cleave":
			return fmt.Sprintf(i18n.T("Der Hieb streift auch %s."), foe)
		case "riposte":
			return fmt.Sprintf(i18n.T("%s verfehlt dich, du schlägst zurück."), foe)
		case "last_stand":
			return i18n.T("Letztes Aufbäumen: du fällst nicht, 1 Lebenspunkt bleibt.")
		case "revive":
			return i18n.T("Du kehrst zurück, mit der Hälfte deiner Lebenspunkte. Ein zweites Mal gibt es das nicht.")
		case "traps":
			return fmt.Sprintf(i18n.T("%s tritt in deine Falle."), foe)
		case "debt":
			return fmt.Sprintf(i18n.T("Der Pakt fordert seinen Preis: %s Lebenspunkte."), e.Arg2)
		case "twin":
			return fmt.Sprintf(i18n.T("Der Zauber springt auf %s über."), foe)
		case "surge_dmg":
			return fmt.Sprintf(i18n.T("Wilde Woge: %s Schaden zusätzlich."), e.Arg2)
		case "surge_heal":
			return fmt.Sprintf(i18n.T("Wilde Woge: +%s Lebenspunkte."), e.Arg2)
		case "surge_mana":
			return fmt.Sprintf(i18n.T("Wilde Woge: %s Mana kommen zurück."), e.Arg2)
		}
	}
	return ""
}
