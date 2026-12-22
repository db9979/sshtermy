package view

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/round"
)

var roundNow = time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

func roundShades() []game.Shade {
	return []game.Shade{
		{ID: "a", Player: "Mara", Name: "Brun Eisenfaust", Race: "zwerg", Class: "krieger", Level: 5, End: game.EndDeath, Cause: game.CauseCombat, CauseArg: "salzwolf", Day: 9, Epitaph: 2, At: roundNow.Add(-26 * time.Hour)},
		{ID: "b", Player: "Jonas", Name: "Liriel", Race: "elf", Class: "magier", Level: 8, End: game.EndVictory, Day: 31, At: roundNow.Add(-3 * time.Hour)},
	}
}

func testRound() Round {
	r := &round.Round{Code: "K7QF-3MWA-9XTC-R2HD", Loc: "~/OneDrive/Deimelis", Me: round.Member{ID: "ich", Name: "Dominik"}}
	r.Ran = roundNow.Add(-2 * time.Minute)
	r.Me.Trophies = 7
	r.Me.Now = &game.Shade{Name: "Ilsa Sturmfels", Race: "mensch", Class: "barde", Level: 6, Day: 14, Place: "Graufurt"}
	r.Me.Notes = []game.Note{{ID: "n1", Text: "Der Händler in Graufurt feilscht nie", At: roundNow}, {ID: "n2", Text: "Hütet euch vor dem Moor", At: roundNow}}
	sh := roundShades()
	r.Friends = []round.Member{
		{ID: "j", Name: "Jonas", At: roundNow.Add(-3 * time.Hour), Trophies: 12, Shades: sh[1:], Read: []string{"n1"}},
		{ID: "m", Name: "Mara", At: roundNow.Add(-20 * time.Minute), Trophies: 19, Shades: sh[:1], Read: []string{"n1"},
			Now:   &game.Shade{Name: "Tilda Moorlicht", Race: "elf", Class: "waldlaeufer", Level: 4, Day: 6, Place: "Salzfurt"},
			Daily: []round.Result{{Date: roundNow.Local().Format(time.DateOnly), Score: 640, End: game.EndDaily, Day: 6, Level: 6}},
			Parcels: []round.Parcel{{ID: "p", To: r.Me.ID, From: "Mara", At: roundNow.Add(-5 * time.Hour),
				Item: game.Item{Base: "langschwert", Rar: content.RarRare, Lvl: 4}}}},
	}
	return Round{R: r, Where: r.Loc, Now: roundNow, Folders: []string{"/home/d/OneDrive"}}
}

func roundGame() *game.Game {
	g := lootGame()
	g.SetTraces(roundShades(), []game.Note{{ID: "x", Player: "Mara", Hero: "Brun Eisenfaust", Text: "Hier wohnt ein Bär, der keinen Honig mag", At: roundNow}})
	return g
}

// TestRoundScreen: jeder Reiter, jede Zeile und jede Eingabe passt, das
// Fenster steht still.
func TestRoundScreen(t *testing.T) {
	g := roundGame()
	if len(g.Traces()) != 3 {
		t.Fatalf("%d Spuren", len(g.Traces()))
	}
	for _, sz := range taleSizes {
		for _, o := range []Options{{}, {Plain: true}, {Square: true, English: true}} {
			for tab := -1; tab < RoundTabs; tab++ {
				var outs []string
				d := testRound()
				if d.Tab = tab; tab < 0 {
					d.R, d.Tab = nil, 0
				}
				for i, x := range d.Rows(g) {
					d.Sel, d.Edit, d.Input, d.Err = i, RoundInfo, "", ""
					out := RenderRound(d, g, sz[0], sz[1], pal, o)
					checkFit(t, fmt.Sprint("Runde ", tab, i), out, sz[0], sz[1], o)
					outs = append(outs, out)
					d.Edit, d.Input, d.Err = x.Kind, strings.Repeat("langer Text ", 12)+"Ende", "Fehler"
					checkFit(t, fmt.Sprint("Runde Eingabe ", tab, i), RenderRound(d, g, sz[0], sz[1], pal, o), sz[0], sz[1], o)
				}
				if !o.Plain {
					steadyCheck(t, fmt.Sprint("Runde ", tab, sz), outs)
				}
			}
		}
	}
	d := testRound()
	see := func(want ...string) {
		t.Helper()
		p := ansi.Strip(RenderRound(d, g, 132, 40, pal, Options{}))
		for _, s := range want {
			if !strings.Contains(p, s) {
				t.Errorf("%q fehlt\n%s", s, p)
			}
		}
	}
	d.Sel = 2
	see("Dominik (du)", "Mara", "Tilda Moorlicht", "Erfolge: 19", "Tageslauf heute: 640", "vor 20 min", "Pakete ●")
	d.Tab, d.Sel = RoundTraces, 1
	see("Hütet euch vor dem Moor", "2-mal gefunden", "Grab von Brun Eisenfaust (Mara)", "Denkmal für Liriel (Jonas)", "Stein von Mara")
	d.Tab, d.Sel = RoundParcels, 0
	see("Rabe von Mara: öffnen", "vor 5 h", "Verschicken an: ‹Jonas›")
	d.Tab, d.Sel = RoundSetup, 0
	see("K7QF-3MWA-9XTC-R2HD", "Flaschenpost schreiben", "~/OneDrive/Deimelis", "vor 2 min")
	d.R.Loc = "https://ich:geheim@nas.example/spiel/" // angezeigt wird Where
	if strings.Contains(RenderRound(d, g, 132, 40, pal, Options{}), "geheim") {
		t.Error("Passwort sichtbar")
	}
}

func atTrace(i int) *game.Game {
	g := roundGame()
	g.S.Pos = g.Traces()[i].P
	g.S.UI.Screen, g.S.UI.Sel = game.ScrTrace, 0
	return g
}

func TestTraceScreen(t *testing.T) {
	for _, sz := range taleSizes {
		for _, o := range []Options{{}, {Square: true, English: true}} {
			for i := range 3 {
				g := atTrace(i)
				var outs []string
				for sel := range 3 {
					g.S.UI.Sel = sel
					out := Render(g, sz[0], sz[1], pal, o)
					checkFit(t, "Spur", out, sz[0], sz[1], o)
					outs = append(outs, out)
				}
				steadyCheck(t, fmt.Sprint("Spur ", sz), outs)
			}
		}
	}
	p := ansi.Strip(Render(atTrace(0), 132, 40, pal, Options{}))
	for _, s := range []string{"Grab von Brun Eisenfaust (Mara)", "Totenwache halten", "Den Geist fordern", "Weitergehen", "Stufe 5"} {
		if !strings.Contains(p, s) {
			t.Errorf("%q fehlt\n%s", s, p)
		}
	}
	g := atTrace(0)
	g.Key("2")
	if g.S.Battle == nil {
		t.Fatal("kein Kampf")
	}
	if p := ansi.Strip(Render(g, 132, 40, pal, Options{})); !strings.Contains(p, "Brun Eisenfaust, Geist") {
		t.Errorf("Name des Geistes fehlt\n%s", p)
	}
	g = atTrace(2)
	if p := ansi.Strip(Render(g, 132, 40, pal, Options{})); !strings.Contains(p, "keinen Honig mag") {
		t.Errorf("Nachricht fehlt\n%s", p)
	}
	// daneben: Hinweis im Kasten „Hier“
	g.S.UI.Screen = ""
	if p := ansi.Strip(Render(g, 160, 50, pal, Options{})); !strings.Contains(p, "Stein von Mara") {
		t.Errorf("Hinweis fehlt\n%s", p)
	}
}
