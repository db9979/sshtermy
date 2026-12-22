package view

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Eigene Geschichten (game/own.go): Texte stammen vom Verfasser, Ziele und
// Knöpfe vom Spiel.

// stepPic: Bildtafel eines Schritts, sonst eine passende zum Ziel.
func stepPic(pic string, goal adventure.Goal) string {
	if pic != "" {
		return pic
	}
	switch goal {
	case adventure.GoalLord:
		return "hinab"
	case adventure.GoalHunt:
		return "b_jagd"
	case adventure.GoalDeliver:
		return "s_quell"
	case adventure.GoalChoose:
		return "n_ruf"
	case adventure.GoalVisit:
		return "h_rand"
	}
	return "n_turm"
}

func ownPic(g *game.Game) string {
	if p := g.OwnStep(); p != nil {
		return stepPic(p.Pic, p.Goal)
	}
	if g.StoryGoal() < 0 {
		return "w_ende"
	}
	return stepPic(g.Story().Final.Pic, "")
}

func ownText(g *game.Game) string {
	if g.StoryGoal() < 0 && g.OwnStep() == nil {
		return g.OwnEnd().Text
	}
	if p := g.OwnStep(); p != nil {
		return p.Text
	}
	return g.Story().Final.Text
}

// ownTalk: was die Leute zum offenen Schritt sagen.
func ownTalk(g *game.Game) string {
	talk := ""
	if p := g.OwnStep(); p != nil {
		talk = p.Talk
	} else {
		talk = g.Story().Final.Talk
	}
	if talk == "" {
		return i18n.T("Man redet viel und weiß wenig. Halt dich an das, was du schon gehört hast.")
	}
	return talk
}

func ownGoalText(g *game.Game) string {
	name := "—"
	if i := g.StoryGoal(); i >= 0 {
		name = g.W.Places[i].Name
	}
	p := g.OwnStep()
	if p == nil {
		if name == "—" {
			return i18n.T("Die Geschichte ist erzählt.")
		}
		return fmt.Sprintf(i18n.T("Steig in den Turm %s und besiege den Endgegner: %s."), name, EnemyName(g.Story().Final.Boss))
	}
	return goalText(p, name, EnemyName(p.Enemy), g.OwnHave())
}

// goalText: Ziel eines Schritts als Satz. have < 0: ohne Fortschritt.
func goalText(p *adventure.Step, place, foe string, have int) string {
	switch p.Goal {
	case adventure.GoalVisit:
		return fmt.Sprintf(i18n.T("Reise nach %s."), place)
	case adventure.GoalLord:
		return fmt.Sprintf(i18n.T("Besiege, wer ganz unten in der Gruft %s wartet."), place)
	case adventure.GoalHunt:
		if have < 0 {
			return fmt.Sprintf(i18n.T("Erlege %d × %s."), p.N, foe)
		}
		return fmt.Sprintf(i18n.T("Erlege %s: %d von %d."), foe, have, p.N)
	case adventure.GoalDeliver:
		return fmt.Sprintf(i18n.T("Bring %d Salz nach %s und übergib es dort (g)."), p.N, place)
	}
	return i18n.T("Entscheide dich (g).")
}

// ownScreen: Geschichte (g) mit Fortschritt und Entscheidung.
func ownScreen(g *game.Game, w, h int, st sty, o Options) []string {
	opts := g.OwnOptions()
	sel := min(max(g.S.UI.Sel, 0), max(0, len(opts)-1))
	body := func(w, h int) []string {
		n, all := g.OwnPos()
		full, none := "◆", "◇"
		if o.Plain {
			full, none = "#", "-"
		}
		done := n - 1
		if g.StoryGoal() < 0 && g.OwnStep() == nil {
			done = all
		}
		out := []string{
			st.accent.Render(ansi.Truncate(g.S.Module.Title, w, "…")),
			st.gold.Render(strings.Repeat(full, done)) + st.muted.Render(strings.Repeat(none, all-done)),
		}
		if a := g.S.Module.Author; a != "" {
			out = append(out, st.muted.Render(ansi.Truncate(i18n.T("Von ")+a, w, "…")))
		}
		if os := g.S.Module.Origins; len(os) > 0 {
			out = append(out, wrapStyled(st.muted, i18n.T("Nach einer Vorlage von ")+strings.Join(os, ", "), w)...)
		}
		out = append(out, "")
		for i, op := range opts {
			mark, style := "  ", st.text
			if i == sel {
				mark, style = "▶ ", st.gold
			}
			for k, l := range wrap(op.Text, w-2) {
				if k > 0 {
					mark = "  "
				}
				out = append(out, st.pick(i == sel, mark+style.Render(l), w, NoTab, i))
			}
		}
		if g.OwnCanGive() {
			out = append(out, st.keyRows(st.gold, i18n.T("Enter Salz übergeben"), w)...)
		}
		if g.S.Module.Note != "" && len(opts) == 0 {
			out = append(out, wrapStyled(st.muted, g.S.Module.Note, w)...)
		}
		return out[:min(len(out), max(h, 0))]
	}
	keys := i18n.T("Esc zurück")
	switch {
	case len(opts) > 0 && g.S.UI.Confirm != "":
		keys = i18n.T("Noch einmal Enter: endgültig entscheiden. Andere Taste bricht ab.")
	case len(opts) > 0:
		keys = i18n.T("↑↓ wählen · Enter entscheiden (für immer) · Esc später")
	case g.OwnCanGive():
		keys = i18n.T("Enter Salz übergeben · Esc zurück")
	}
	return taleScreen(g, w, h, 48, st, o, body, keys)
}

func ownEntry(e game.Entry) string {
	switch e.Kind {
	case game.EvChapter:
		return fmt.Sprintf(i18n.T("Die Geschichte geht weiter: %s (g)."), e.Arg)
	case game.EvOwnDone:
		return fmt.Sprintf(i18n.T("Geschafft: %s."), e.Arg)
	case game.EvOwnStep:
		return fmt.Sprintf(i18n.T("Für die Geschichte erlegt: %s von %s."), e.Arg, e.Arg2)
	case game.EvGateOwn:
		return i18n.T("Das Tor bleibt zu. Erst muss die Geschichte so weit sein (g).")
	}
	return ""
}
