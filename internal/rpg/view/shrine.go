package view

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Schreine und Anführer.

// traitLines: „◆ flink: geht ein Feld weiter“ je Eigenschaft.
func traitLines(ts []string, w int, st sty) []string {
	var out []string
	for _, id := range ts {
		x, ok := content.Get().LeadTrait(id)
		if !ok {
			continue
		}
		for k, l := range wrap(x.Name.S()+": "+x.Desc.S(), max(4, w-2)) {
			lead := "◆ "
			if k > 0 {
				lead = "  "
			}
			out = append(out, st.gold.Render(lead+l))
		}
	}
	return out
}

// traitNames: „flink, giftig“ aus Kennungen mit Komma.
func traitNames(s string) string {
	var out []string
	for _, id := range strings.Split(s, ",") {
		if x, ok := content.Get().LeadTrait(id); ok {
			out = append(out, x.Name.S())
		}
	}
	return strings.Join(out, ", ")
}

func shrineName(id string) string {
	s, _ := content.Get().Shrine(id)
	return s.Name.S()
}

func fightsText(n int) string {
	if n == 1 {
		return i18n.T("noch 1 Kampf")
	}
	return fmt.Sprintf(i18n.T("noch %d Kämpfe"), n)
}

// boonLine: laufender Segen oder Fluch in der Heldenspalte.
func boonLine(h *game.Hero, w int, st sty) string {
	s, _ := content.Get().Shrine(h.Boon.ID)
	style := st.accent
	if s.Hidden {
		style = st.danger
	}
	tail := " · " + fightsText(h.Boon.Left)
	name := ansi.Truncate(s.Name.S(), max(4, w-2-ansi.StringWidth(tail)), "…")
	return style.Render("† "+name) + st.muted.Render(tail)
}

// shrineEffects: Wirkungen in Zahlen, Gutes und Schlechtes getrennt.
func shrineEffects(g *game.Game, s content.Shrine) (good, bad []string) {
	for _, k := range []string{"dmg", "spell_dmg", "hit", "ac", "dmg_reduce", "dodge", "initiative"} {
		switch v := game.ShrineEffect(s, k, g.S.Hero.Level); {
		case v > 0:
			good = append(good, effectText(k, v))
		case v < 0:
			bad = append(bad, effectText(k, v))
		}
	}
	if s.XP > 0 {
		good = append(good, fmt.Sprintf(i18n.T("+%d %% Erfahrung"), s.XP))
	}
	hp, salt := g.ShrineCost(s)
	if hp > 0 {
		bad = append(bad, fmt.Sprintf(i18n.T("−%d Lebenspunkte (du hast %d)"), hp, g.S.Hero.HP))
	}
	if salt > 0 {
		bad = append(bad, fmt.Sprintf(i18n.T("−%d Salz (du hast %d)"), salt, g.S.Hero.Salt))
	}
	return good, bad
}

// shrineScreen: Bild, Segen und Preis nebeneinander, dann die Entscheidung.
func shrineScreen(g *game.Game, w, h int, st sty, o Options) []string {
	s, _, ok := g.Shrine()
	if !ok {
		return nil
	}
	why := g.ShrineBlock(s)
	keys := i18n.T("Enter beten · Esc weitergehen")
	if why != "" {
		keys = i18n.T("Esc weitergehen")
	}
	h = min(h, 20)
	iw := min(w-4, content.PanelW+4+50)
	foot := append([]string{""}, st.keyRows(st.muted, keys, iw)...)
	room := h - 2 - len(foot)
	body := func(w, h int) []string {
		add := func(out []string, style func(...string) string, lead, x string) []string {
			for k, l := range wrap(x, max(4, w-ansi.StringWidth(lead))) {
				if k > 0 {
					lead = strings.Repeat(" ", ansi.StringWidth(lead))
				}
				out = append(out, style(lead+l))
			}
			return out
		}
		good, bad := shrineEffects(g, s)
		var out []string
		if h >= 14 {
			out = append(add(out, st.muted.Render, "", s.Lore.S()), "")
		}
		out = add(out, st.ok.Render, "◆ ", s.Gain.S())
		if len(good) > 0 {
			out = add(out, st.text.Render, "  ", strings.Join(good, " · "))
		}
		if h >= 12 {
			out = append(out, "")
		}
		out = add(out, st.danger.Render, "◇ ", s.Price.S())
		if len(bad) > 0 {
			out = add(out, st.text.Render, "  ", strings.Join(bad, " · "))
		}
		if h >= 12 {
			out = append(out, "")
		}
		if s.Fights > 0 {
			out = add(out, st.muted.Render, "", fmt.Sprintf(i18n.T("Hält %d Kämpfe. Jeder Schrein wirkt nur einmal."), s.Fights))
		} else {
			out = add(out, st.muted.Render, "", i18n.T("Jeder Schrein wirkt nur einmal."))
		}
		if b := g.S.Hero.Boon; b != nil && (s.Fights > 0 || s.Random) {
			out = add(out, st.gold.Render, "", fmt.Sprintf(i18n.T("Löst ab: %s (%s)"), shrineName(b.ID), fightsText(b.Left)))
		}
		switch why {
		case "hp":
			out = add(out, st.danger.Render, "", i18n.T("Das würdest du nicht überleben."))
		case "salt":
			out = add(out, st.danger.Render, "", i18n.T("Dafür hast du nicht genug Salz."))
		}
		return out
	}
	var lines []string
	pic := panelLines("s_"+s.ID, st.base)
	switch {
	case iw >= widePanel+4+36 && room >= sceneRows(widePanel) && hasScene("s_"+s.ID):
		pic = sceneTop("t/s_"+s.ID, widePanel, room, st)
		lines = joinH(steady(pic, nil, len(pic)), steady(body(iw-widePanel-4, room), nil, room), 4)
	case iw >= content.PanelW+4+30:
		lines = joinH(steady(pic, nil, min(room, content.PanelH/2)), steady(body(iw-content.PanelW-4, room), nil, room), 4)
	case room >= content.PanelH/2+13 && iw >= content.PanelW:
		lines = append(append(pic, ""), body(iw, room-content.PanelH/2-1)...)
	default:
		lines = body(iw, room)
	}
	return frame(steady(lines, foot, h-2), iw, s.Name.S(), st, o)
}

// shrineEntry: Protokolltexte zu Schreinen und Anführern.
func shrineEntry(e game.Entry) string {
	switch e.Kind {
	case game.EvShrineSee:
		return fmt.Sprintf(i18n.T("Im Fackelschein steht ein Altar: %s."), shrineName(e.Arg))
	case game.EvShrine:
		if e.Arg == "zufall" {
			return i18n.T("Die Würfel zeigen zwei Sechsen. In der Nische liegt etwas.")
		}
		return fmt.Sprintf(i18n.T("Du spürst es in den Knochen: %s."), shrineName(e.Arg))
	case game.EvShrineNo:
		if e.Arg == "salt" {
			return i18n.T("Dafür hast du nicht genug Salz.")
		}
		return i18n.T("Das würdest du nicht überleben.")
	case game.EvBoonEnd:
		return fmt.Sprintf(i18n.T("Vorbei: %s."), shrineName(e.Arg))
	case game.EvLeader:
		return fmt.Sprintf(i18n.T("Ein Anführer! %s: %s."), EnemyName(e.Arg), traitNames(e.Arg2))
	case game.EvLeadDown:
		return fmt.Sprintf(i18n.T("Der Anführer ist gefallen (%s). Er hatte etwas Gutes dabei."), EnemyName(e.Arg))
	case game.EvLeadBlink:
		return fmt.Sprintf(i18n.T("%s blinzelt und steht plötzlich neben dir."), EnemyName(e.Arg))
	case game.EvLeadDrain:
		return fmt.Sprintf(i18n.T("%s trinkt dein Blut und heilt %s."), EnemyName(e.Arg), e.Arg2)
	case game.EvLeadThorn:
		return fmt.Sprintf(i18n.T("Dornen! %s verletzt dich mit %s."), EnemyName(e.Arg), e.Arg2)
	case game.EvLeadRegen:
		return fmt.Sprintf(i18n.T("Die Wunden schließen sich: %s heilt %s."), EnemyName(e.Arg), e.Arg2)
	}
	return ""
}
