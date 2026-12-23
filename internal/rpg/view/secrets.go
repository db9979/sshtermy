package view

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Geheimnisse (G): Liste, darunter, was man damit anfangen kann. Beim Barden
// oder Hehler verkauft Enter, sonst setzt es eine Wegmarke aufs Versteck.

func secretTitle(g *game.Game, s game.Secret) string {
	switch s.Kind {
	case game.SecWeak:
		e, _ := g.BossOf(s.Place)
		return fmt.Sprintf(i18n.T("Schwäche: %s"), e.Name.S())
	case game.SecStash:
		return fmt.Sprintf(i18n.T("Versteck: %d Felder nach %s"), game.Dist(g.S.Pos, game.Point{X: s.X, Y: s.Y}), DirName(game.DirKey(s.X-g.S.Pos.X, s.Y-g.S.Pos.Y)))
	}
	return fmt.Sprintf(i18n.T("Klatsch: %s"), FactionName(s.Faction))
}

func secretUse(g *game.Game, s game.Secret) string {
	switch s.Kind {
	case game.SecWeak:
		return fmt.Sprintf(i18n.T("Behalten: Der Herr von %s hat eine Lücke in der Deckung. Solange du davon weißt, zählt seine Rüstung 1 weniger."), g.W.Places[s.Place].Name)
	case game.SecStash:
		return fmt.Sprintf(i18n.T("Selbst graben: Dort liegen %d Salz und ein ungewöhnliches oder seltenes Stück. Geh hin, dann hast du es."), g.StashSalt())
	}
	return i18n.T("Weitersagen: Feinde der Fraktion zahlen die Hälfte mehr, das kostet dort 3 Ruf. In einem Ort der Fraktion selbst bringt dein Schweigen 6 Ruf statt Salz.")
}

func secretScreen(g *game.Game, w, h int, st sty, o Options) []string {
	iw, full := roomW(w, 84), h
	h = min(h, 22)
	if len(g.S.Hero.Secrets) == 0 {
		h = min(full, 34)
	}
	ss := g.S.Hero.Secrets
	sel := min(max(g.S.UI.Sel, 0), max(0, len(ss)-1))
	buyer := g.SecretBuyer()
	keys := i18n.T("↑↓ wählen · Enter Wegmarke aufs Versteck · Esc zurück")
	if buyer != "" {
		keys = i18n.T("↑↓ wählen · Enter verkaufen · Esc zurück")
	}
	foot := append([]string{""}, st.keyRows(st.muted, keys, iw)...)
	room := h - 2 - len(foot)
	head := fmt.Sprintf(i18n.T("Im Kopf: %d von %d"), len(ss), game.MaxSecrets)
	if buyer != "" {
		ro, _ := content.Get().Role(buyer)
		head += " · " + fmt.Sprintf(i18n.T("%s hört zu"), ro.Name.S())
	}
	out := []string{st.gold.Render(ansi.Truncate(head, iw, "…")), ""}
	add := func(style func(...string) string, s string) {
		for _, l := range wrap(s, iw) {
			out = append(out, style(l))
		}
	}
	if len(ss) == 0 {
		add(st.text.Render, i18n.T("Noch weißt du nichts, was andere nicht wissen dürften."))
		out = append(out, "")
		add(st.muted.Render, i18n.T("Geheimnisse verraten Gegner, die du zum Abzug überredest, Barden gegen Salz und manchmal ein Brunnen, ein Baum oder ein Schädel, wenn man nett fragt (a)."))
		if p := sceneTop("t/v_brunnen", iw, room-len(out)-1, st); p != nil {
			out = append(append(out, ""), p...)
		} else {
			h = min(h, 22)
		}
		return frame(steady(out, foot, h-2), iw, i18n.T("Geheimnisse · G"), st, o)
	}
	for i, s := range ss {
		mark, ns := "  ", st.text
		if i == sel {
			mark, ns = st.accent.Render("▶ "), st.accent
		}
		price := fmt.Sprintf(i18n.T("%d Salz"), g.SecretValue(s))
		if g.SecretHush(s) {
			price = i18n.T("+6 Ruf")
		}
		name := ansi.Truncate(secretTitle(g, s), max(4, iw-4-ansi.StringWidth(price)), "…")
		gap := strings.Repeat(" ", max(1, iw-2-ansi.StringWidth(name)-ansi.StringWidth(price)))
		out = append(out, st.pick(i == sel, mark+ns.Render(name)+gap+st.gold.Render(price), iw, NoTab, i))
	}
	out = append(out, "")
	add(st.text.Render, secretUse(g, ss[sel]))
	if buyer == "" && room-len(out) >= 2 {
		add(st.muted.Render, i18n.T("Verkaufen: im Gespräch mit einem Barden oder einem Hehler (der zahlt ein Viertel mehr). Danach weiß es jeder, auch der Betroffene."))
	}
	return frame(steady(out, foot, h-2), iw, i18n.T("Geheimnisse · G"), st, o)
}

// secretAbout: „eine Schwäche von …“ fürs Protokoll.
func secretAbout(kind, about string) string {
	switch kind {
	case game.SecWeak:
		return fmt.Sprintf(i18n.T("eine Schwäche von %s"), EnemyName(about))
	case game.SecStash:
		return i18n.T("ein Versteck")
	}
	if about == "" {
		return i18n.T("etwas Klatsch")
	}
	return fmt.Sprintf(i18n.T("etwas Peinliches über %s"), FactionName(about))
}

func parleyEntry(e game.Entry) string {
	p := content.Get().Parley
	switch e.Kind {
	case game.EvPersuade:
		return EnemyName(e.Arg) + ": " + p.Foes[e.Arg].S()
	case game.EvPersuadeYes:
		t, ok := p.Yes[e.Arg]
		if !ok {
			t = p.Yes[""]
		}
		return t.S() + " " + fmt.Sprintf(i18n.T("+%s EP, keine Beute."), e.Arg2)
	case game.EvPersuadeNo:
		t, ok := p.No[e.Arg]
		if !ok {
			t = p.No[""]
		}
		return t.S()
	case game.EvPersuadeOne:
		return i18n.T("Geredet ist genug. In diesem Kampf hört niemand mehr zu.")
	case game.EvThing:
		ls := p.Things[e.Arg]
		if n, _ := strconv.Atoi(e.Arg2); n >= 0 && n < len(ls) {
			return ls[n].S()
		}
	case game.EvSecLearn:
		return fmt.Sprintf(i18n.T("Du kennst jetzt %s (G)."), secretAbout(e.Arg, e.Arg2))
	case game.EvSold:
		return fmt.Sprintf(i18n.T("Verkauft: %s für %s Salz."), secretAbout(e.Arg, ""), e.Arg2)
	case game.EvHush:
		return fmt.Sprintf(i18n.T("Du schweigst, und %s vergisst dir das nicht: +6 Ruf."), FactionName(e.Arg))
	case game.EvDig:
		return fmt.Sprintf(i18n.T("Du gräbst und findest ein Bündel mit %s Salz."), e.Arg)
	case game.EvSecretPin:
		return fmt.Sprintf(i18n.T("Wegmarke %s zeigt aufs Versteck."), e.Arg)
	}
	return ""
}
