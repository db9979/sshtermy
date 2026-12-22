package view

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

const testSaga = "Ilsa Sturmfels kam im Herbst nach Graufurt, mit einem Bogen, der älter war als sie, und einem Beutel, in dem das Salz kaum den Boden bedeckte. Niemand hielt sie auf, und niemand hieß sie willkommen.\n\n" +
	"Im Moor traf sie auf den Fahlzahn. Er schlug sie nieder, und sie stand wieder auf. Beim zweiten Mal blieb er liegen, und die Leute von Salzfurt sprachen leiser, wenn sie vorbeiging.\n\n" +
	"Am Ende stand sie vor dem Turm. Sie fand dort kein Gold und keinen König, nur einen Stuhl, der auf jemanden wartete. Sie setzte sich nicht."

func askGame() *game.Game {
	g := townGame(world.Town)
	g.Voice.On = true
	g.S.Town.NPC, g.S.Town.Say = 0, "ask"
	g.Voice.Answer = strings.Repeat("Im Moor haust etwas, das keinen Namen will, und wer es ruft, dem antwortet es. ", 4)[:300]
	return g
}

func TestTellScreens(t *testing.T) {
	for _, sz := range taleSizes {
		for _, o := range []Options{{}, {Plain: true}, {Square: true, English: true}} {
			var outs []string
			for i := range TellCount {
				for k := range 3 {
					d := Tell{Sel: i, Ready: k > 0, Own: k > 1, Where: "claude-sonnet-5-6 · api.anthropic.com"}
					d.On[i] = k == 1
					out := RenderTell(d, sz[0], sz[1], pal, o)
					checkFit(t, "KI", out, sz[0], sz[1], o)
					outs = append(outs, out)
				}
			}
			if !o.Plain {
				steadyCheck(t, fmt.Sprint("KI ", sz), outs)
			}
			for _, d := range []Saga{{R: testRound().R.Friends[0].Shades[0].Report()}, {Busy: true}, {Can: true, Err: "Fehler"}, {R: game.Report{Name: "Ilsa", Race: "elf", Class: "magier", Level: 3, Saga: testSaga}, Top: 3}} {
				checkFit(t, "Saga", RenderSaga(d, sz[0], sz[1], pal, o), sz[0], sz[1], o)
			}
			g := askGame()
			out := Render(g, sz[0], sz[1], pal, o)
			checkFit(t, "Gespräch", out, sz[0], sz[1], o)
			if p := ansi.Strip(out); sz[0] >= 100 && !strings.Contains(p, OptionText(g, "bye")) {
				t.Errorf("%v: Antworten verdrängt\n%s", sz, p)
			}
			g.Voice.Typing, g.Voice.Input = true, strings.Repeat("Was weißt du? ", 11)
			checkFit(t, "Frage", Render(g, sz[0], sz[1], pal, o), sz[0], sz[1], o)
		}
	}
}

// TestPrompts: jeder Auftrag nennt die Spieldaten und die Grenzen.
func TestPrompts(t *testing.T) {
	g := askGame()
	g.S.World.Nemesis = &game.Nemesis{Enemy: "wolf", Name: "Narbe", Kills: 2, Last: g.S.Hero.Name}
	p, ok := NPCPrompt(g, "Wer bist du?")
	if !ok || !strings.Contains(p.User, g.S.Hero.Name) || !strings.HasSuffix(p.User, "Wer bist du?") || !strings.Contains(p.System, "Erfinde keine") {
		t.Errorf("%+v", p)
	}
	if len(p.User) > 4000 {
		t.Errorf("%d Zeichen", len(p.User))
	}
	f, ok := FoePrompt(g)
	if !ok || !strings.Contains(f.User, "genau diesen Helden") {
		t.Errorf("%+v", f)
	}
	s := SagaPrompt(g, game.Report{Run: g.S.Hero.Run, Name: "Ilsa", Race: "elf", Class: "magier", Level: 3, Day: 7, End: game.EndDeath, Cause: game.CauseFall})
	if !strings.Contains(s.User, "abgestürzt") {
		t.Errorf("%+v", s)
	}
	for _, k := range []string{"#0", "#2", "#fled1", "Eigener Spruch"} {
		if tauntText(k) == "" || strings.HasPrefix(tauntText(k), "#") {
			t.Error(k)
		}
	}
}
