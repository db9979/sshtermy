package view

import (
	"fmt"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Phasen der Herren (game/phase.go): was sich ab halben Lebenspunkten
// ändert und was dagegen hilft.

func phaseText(kind string, shield int) string {
	switch kind {
	case game.PhaseRage:
		return i18n.T("Raserei: schneller, +2 Schaden, aber Rüstung −2. Jetzt zuschlagen.")
	case game.PhaseWard:
		if shield > 0 {
			return fmt.Sprintf(i18n.T("Panzer: Rüstung +4, noch %d Runden. Abwarten und heilen, danach ist er erschöpft."), shield)
		}
		return i18n.T("Erschöpft: Rüstung −2. Jetzt zuschlagen.")
	case game.PhaseBlink:
		return i18n.T("Nebel: springt weg, wenn du neben ihm stehst. Halte einen Fernangriff bereit.")
	case game.PhaseFire:
		return i18n.T("Feuerring: brennt im Abstand von zwei Feldern. Dicht dran oder weit weg bleiben.")
	case game.PhaseFrost:
		return i18n.T("Eisring: im Abstand von zwei Feldern rutschst du (Rüstung −2). Dicht dran bleiben.")
	case game.PhaseLeech:
		return i18n.T("Blutdurst: seine Treffer heilen ihn. Abstand hilft.")
	case game.PhasePull:
		return i18n.T("Sog: zieht dich alle drei Runden heran.")
	}
	return ""
}

func phaseLines(u game.Unit, w int, st sty) []string {
	var out []string
	if k := game.PhaseOf(u); k != "" {
		for _, l := range wrap(phaseText(k, game.PhaseShield(u)), max(4, w)) {
			out = append(out, st.gold.Render(l))
		}
	}
	return out
}

// phaseEntry: Phasen im Protokoll.
func phaseEntry(e game.Entry) string {
	name := EnemyName(e.Arg)
	switch e.Kind {
	case game.EvPhase:
		en, _ := content.Get().Enemy(e.Arg)
		if en.Phase == nil {
			return ""
		}
		return fmt.Sprintf(i18n.T("%s: „%s“ %s"), name, en.Phase.Shout.S(), phaseText(e.Arg2, 3))
	case game.EvPull:
		return fmt.Sprintf(i18n.T("%s zieht dich heran."), name)
	case game.EvBlink:
		return fmt.Sprintf(i18n.T("%s verschwindet und steht plötzlich woanders."), name)
	}
	return fmt.Sprintf(i18n.T("%s heilt sich an dir um %s."), name, e.Arg2)
}
