package view

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// „Krieg der drei Banner“: Heerkarte als Liste, Farben der Banner auf den
// Karten.

var bannerFg = map[string]rgb{"salzgilde": hexc("#e0b84a"), "grauer_orden": hexc("#c9cfe0"), "haintreue": hexc("#7fbf5c")}

// bannerStyle: Farbe eines Banners.
func bannerStyle(f string) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(bannerFg[f].hex()))
}

// placeFg: Farbe eines Ortes auf der Karte, im Krieg die seines Banners.
func placeFg(g *game.Game, i int) rgb {
	if k := g.WarIndex(i); k >= 0 {
		return bannerFg[g.War().Own[k]]
	}
	return placeColor(g.W.Places[i].Kind)
}

// warBar: Anteile der drei Banner als Balken.
func warBar(g *game.Game, w int, o Options) string {
	n := max(1, len(g.War().Own))
	each := max(1, w/n)
	full := map[string]string{"salzgilde": "█", "grauer_orden": "█", "haintreue": "█"}
	if o.Plain {
		full = map[string]string{"salzgilde": "S", "grauer_orden": "O", "haintreue": "H"}
	}
	var b strings.Builder
	order := []string{g.Banner()}
	for _, f := range game.Banners {
		if f != g.Banner() {
			order = append(order, f)
		}
	}
	for _, f := range order {
		if c := g.Held(f); c > 0 {
			b.WriteString(bannerStyle(f).Render(strings.Repeat(full[f], c*each)))
		}
	}
	return b.String()
}

func warScreen(g *game.Game, w, h int, st sty, o Options) []string {
	war := g.War()
	if war == nil {
		return nil
	}
	if g.Banner() == "" {
		return bannerChoice(g, w, h, st, o)
	}
	here := g.WarHere()
	body := func(w, h int) []string {
		t := func(s string) string { return ansi.Truncate(s, w, "…") }
		out := []string{warBar(g, min(w, 48), o)}
		var parts []string
		for _, f := range game.Banners {
			parts = append(parts, bannerStyle(f).Render(fmt.Sprintf("%s %d", FactionName(f), g.Held(f))))
		}
		out = append(out, ansi.Truncate(strings.Join(parts, st.muted.Render(" · ")), w, "…"))
		line := fmt.Sprintf(i18n.T("Nächster Gegenschlag: %s"), daysText(war.Next-g.Day()))
		s := st.muted
		if war.Next-g.Day() <= 1 {
			s = st.danger
		}
		out = append(out, s.Render(t(line)))
		switch p := g.MongerPct(); {
		case p > 0:
			out = append(out, st.danger.Render(t(fmt.Sprintf(i18n.T("Kriegstreiber: %d %% mehr Leben"), p))))
		case p < 0:
			out = append(out, st.ok.Render(t(fmt.Sprintf(i18n.T("Kriegstreiber: %d %% weniger Leben"), -p))))
		default:
			out = append(out, st.muted.Render(t(i18n.T("Kriegstreiber: bei voller Kraft"))))
		}
		out = append(out, "")
		// was hier möglich ist
		var foot []string
		add := func(s lipgloss.Style, x string) {
			for _, l := range wrap(x, w) {
				foot = append(foot, st.keys(s, l))
			}
		}
		switch {
		case here < 0:
			add(st.muted, i18n.T("Reise in eine der Siedlungen, um sie zu stürmen, zu gewinnen oder zu befestigen."))
		case war.Own[here] == g.Banner():
			switch {
			case war.Forts[here]:
				add(st.ok, i18n.T("Hier stehen Palisaden. Sie halten den nächsten Angriff auf."))
			case g.CanFort():
				add(st.gold, fmt.Sprintf(i18n.T("Enter baut Palisaden (%d Salz)"), g.FortCost()))
			default:
				add(st.muted, fmt.Sprintf(i18n.T("Palisaden kosten %d Salz, du hast %d."), g.FortCost(), g.S.Hero.Salt))
			}
		default:
			add(st.gold, fmt.Sprintf(i18n.T("Enter stürmt: %d Verteidiger, Stufe %d"), g.GarrisonN(here), g.GarrisonLevel(here)))
			switch g.ParleyState(here) {
			case "":
				add(st.gold, fmt.Sprintf(i18n.T("v verhandelt: %d %% Aussicht, %d Salz bei Erfolg"), g.ParleyChance(here), g.ParleyCost()))
			case "foe":
				add(st.muted, i18n.T("Verhandeln: Diese Leute hassen dich zu sehr."))
			case "today":
				add(st.muted, i18n.T("Verhandeln: heute nicht mehr, morgen wieder."))
			case "salt":
				add(st.muted, fmt.Sprintf(i18n.T("Verhandeln kostet %d Salz, du hast %d."), g.ParleyCost(), g.S.Hero.Salt))
			}
		}
		ps := g.WarPlaces()
		rows := max(1, h-len(out)-len(foot)-1)
		sel := min(max(g.S.UI.Sel, 0), len(ps)-1)
		from := max(0, min(sel-rows/2, len(ps)-rows))
		nw := min(18, max(8, w-34))
		for k := from; k < len(ps) && k < from+rows; k++ {
			mark := "  "
			if k == sel {
				mark = "▶ "
			}
			f := war.Own[k]
			name := g.W.Places[ps[k]].Name
			if k == here {
				name = "@ " + name
			}
			state := fmt.Sprintf(i18n.T("Stufe %d"), g.GarrisonLevel(k))
			ss := dangerStyle(g.Danger(g.GarrisonLevel(k), false))
			if f == g.Banner() {
				state, ss = i18n.T("dein"), st.ok
			}
			wall := "  "
			if war.Forts[k] {
				wall = "# "
			}
			row := mark + bannerStyle(f).Render("█ ") + st.text.Render(padCell(name, nw)+" ") + ss.Render(padCell(state, 9)) + st.gold.Render(wall) + st.muted.Render(wayTo(g, ps[k]))
			out = append(out, st.pick(k == sel, row, w, NoTab, k))
		}
		return append(append(out, ""), foot...)
	}
	keys := i18n.T("↑↓ Siedlungen · # Palisaden · Esc zurück")
	switch {
	case here >= 0 && war.Own[here] != g.Banner() && g.ParleyState(here) == "":
		keys = i18n.T("Enter stürmen · v verhandeln · ↑↓ Siedlungen · Esc zurück")
	case here >= 0 && war.Own[here] != g.Banner():
		keys = i18n.T("Enter stürmen · ↑↓ Siedlungen · Esc zurück")
	case g.CanFort():
		keys = i18n.T("Enter befestigen · ↑↓ Siedlungen · Esc zurück")
	}
	return taleScreen(g, w, h, 62, st, o, body, keys)
}

// bannerPitch: womit ein Banner wirbt.
func bannerPitch(f string) string {
	switch f {
	case "salzgilde":
		return i18n.T("„Ordnung kostet. Wir haben die Straßen gebaut, auf denen die anderen marschieren.“")
	case "grauer_orden":
		return i18n.T("„Wir wollen nicht herrschen. Wir wollen nur, dass jemand aufpasst, und dieser Jemand sind wir.“")
	}
	return i18n.T("„Das Land gehört niemandem. Dafür kämpfen wir, notfalls gegen alle, die es besitzen wollen.“")
}

// bannerChoice: Wahl des Banners, für immer.
func bannerChoice(g *game.Game, w, h int, st sty, o Options) []string {
	body := func(w, h int) []string {
		out := []string{st.accent.Render(ansi.Truncate(i18n.T("Unter welchem Banner kämpfst du?"), w, "…")), ""}
		sel := min(max(g.S.UI.Sel, 0), len(game.Banners)-1)
		all := h >= 20
		for i, f := range game.Banners {
			mark := "  "
			if i == sel {
				mark = "▶ "
			}
			out = append(out, st.pick(i == sel, mark+bannerStyle(f).Bold(true).Render("█ "+padCell(FactionName(f), 14))+st.muted.Render(fmt.Sprintf(i18n.T("%d Siedlungen"), g.Held(f))), w, NoTab, i))
			if all || i == sel {
				for _, l := range wrap(bannerPitch(f), w-4) {
					out = append(out, "    "+st.text.Render(l))
				}
			}
			if all {
				out = append(out, "")
			}
		}
		return append(out, wrapStyled(st.muted, i18n.T("Die Wahl gilt für immer. Bei den anderen beiden sinkt dein Ruf."), w)...)
	}
	keys := i18n.T("↑↓ wählen · Enter entscheiden (für immer) · Esc später")
	if strings.HasPrefix(g.S.UI.Confirm, "banner") {
		keys = i18n.T("Noch einmal Enter: endgültig entscheiden. Andere Taste bricht ab.")
	}
	return taleScreen(g, w, h, 62, st, o, body, keys)
}

func wrapStyled(s lipgloss.Style, x string, w int) []string {
	var out []string
	for _, l := range wrap(x, w) {
		out = append(out, s.Render(l))
	}
	return out
}

// warEntry: Protokolltexte des Krieges.
func warEntry(e game.Entry) string {
	switch e.Kind {
	case game.EvBanner:
		return fmt.Sprintf(i18n.T("Du trägst jetzt das Banner: %s."), FactionName(e.Arg))
	case game.EvTaken:
		if e.Arg2 == "talked" {
			return fmt.Sprintf(i18n.T("%s wechselt die Farbe, ohne dass ein Schwert gezogen wurde."), e.Arg)
		}
		return fmt.Sprintf(i18n.T("Die Besatzung von %s gibt auf. Dein Banner weht über dem Tor."), e.Arg)
	case game.EvParleyNo:
		return fmt.Sprintf(i18n.T("In %s hat man dir zugehört, mehr nicht. Morgen vielleicht."), e.Arg)
	case game.EvLost:
		return fmt.Sprintf(i18n.T("%s ist verloren: %s hat den Ort genommen."), e.Arg, FactionName(e.Arg2))
	case game.EvWallHeld:
		return fmt.Sprintf(i18n.T("Die Palisaden von %s haben gehalten, aber sie sind hin. Angreifer: %s."), e.Arg, FactionName(e.Arg2))
	case game.EvFort:
		return fmt.Sprintf(i18n.T("%s hat jetzt Palisaden. Sie halten einen Angriff aus."), e.Arg)
	case game.EvRaid:
		return fmt.Sprintf(i18n.T("%s wechselt den Besitzer: %s."), e.Arg, FactionName(e.Arg2))
	case game.EvWarOpen:
		return i18n.T("Genug Banner: Die Rechnungen führen alle zum selben Turm, und sein Tor steht offen.")
	case game.EvGateWar:
		return fmt.Sprintf(i18n.T("Söldner aller drei Seiten bewachen das Tor. Erst mit %s Siedlungen kommst du hier durch, du hast %s."), e.Arg2, e.Arg)
	case game.EvSiege:
		return fmt.Sprintf(i18n.T("Sturm auf %s!"), e.Arg)
	}
	return ""
}

// warFill: Platzhalter der Akte.
func warFill(g *game.Game) []string {
	k := max(0, g.WarIndex(g.StoryGoal()))
	return []string{"have", fmt.Sprint(g.Held(g.Banner())), "need", fmt.Sprint(g.WarGoal()), "level", fmt.Sprint(g.GarrisonLevel(k))}
}
