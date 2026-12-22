package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/view"
	"github.com/db9979/sshtermy/internal/rpglink"
)

// roundType: Text eingeben und bestätigen.
func (a *App) roundType(t *testing.T, s string) {
	t.Helper()
	a.rpgPress(t, "enter")
	for _, c := range s {
		a.update(tea.KeyPressMsg{Text: string(c), Code: c})
	}
	a.rpgPress(t, "enter")
}

// roundSync: wartenden Abgleich ausführen.
func (a *App) roundSync(t *testing.T) {
	t.Helper()
	a.rpg.roundBusy = false
	cmd := a.rpgRoundSync()
	if cmd == nil {
		t.Fatal("kein Abgleich")
	}
	a.update(cmd())
	if a.rpg.round.Err != "" {
		t.Fatal(a.rpg.round.Err)
	}
}

func roundJoin(t *testing.T, a *App, name, code, dir string) {
	t.Helper()
	a.rpgPress(t, "alt+r", "N")
	if a.rpg.rounds == nil {
		t.Fatal("N öffnet nichts")
	}
	a.rpg.rounds.Loc = ""
	a.roundType(t, name)
	a.roundType(t, code)
	a.roundType(t, dir)
	a.rpgPress(t, "enter")
	if a.rpg.round == nil {
		t.Fatalf("keine Runde: %s", a.rpg.rounds.Err)
	}
}

// TestRPGRound: gründen, beitreten, Paket schicken und öffnen, Stein
// schreiben, Flaschenpost einfügen; alles überlebt ein Schließen.
func TestRPGRound(t *testing.T) {
	dir := t.TempDir()
	a, b := rpgTestApp(t), rpgTestApp(t)
	roundJoin(t, a, "Mara", "", dir)
	code := a.rpg.round.Code
	roundJoin(t, b, "Jonas", strings.ToLower(code), dir)
	a.roundSync(t)
	b.roundSync(t)
	a.roundSync(t)
	if len(a.rpg.round.Friends) != 1 || a.rpg.round.Friends[0].Now == nil || a.rpg.round.Friends[0].Now.Name != "Ilsa" {
		t.Fatalf("Mitspieler: %+v", a.rpg.round.Friends)
	}
	if out := ansi.Strip(a.View().Content); !strings.Contains(out, code) {
		t.Errorf("Ansicht:\n%s", out)
	}
	// Stein und Paket
	a.rpgPress(t, "tab", "tab")
	a.roundType(t, "Meide den N Sumpf")
	if n := a.rpg.round.Me.Notes; len(n) != 1 || n[0].Text != "Meide den N Sumpf" {
		t.Fatalf("Stein: %+v", n)
	}
	town := func(x *App) {
		g := x.rpg.g
		for _, p := range g.W.Places {
			if g.S.Pos = (game.Point{X: p.X, Y: p.Y}); g.InSettlement() {
				return
			}
		}
		t.Fatal("keine Siedlung")
	}
	town(a)
	town(b)
	a.rpg.g.S.Hero.Inv = []game.Item{{Base: "langschwert", Rar: content.RarRare, Lvl: 9, Dur: 30, MaxDur: 40}}
	a.rpgPress(t, "tab", "down", "enter")
	if len(a.rpg.g.S.Hero.Inv) != 0 || len(a.rpg.round.Me.Parcels) != 1 {
		t.Fatalf("Paket nicht verschickt: %q", a.rpg.rounds.Err)
	}
	a.roundSync(t)
	b.roundSync(t)
	if len(b.rpg.g.Traces()) != 1 {
		t.Error("Stein steht nicht in der Welt")
	}
	had := len(b.rpg.g.S.Hero.Inv)
	b.rpg.rounds.Tab, b.rpg.rounds.Sel = view.RoundParcels, 0
	b.rpgPress(t, "enter")
	if inv := b.rpg.g.S.Hero.Inv; len(inv) != had+1 || len(b.rpg.round.Incoming()) != 0 {
		t.Fatalf("Paket nicht geöffnet: %q", b.rpg.rounds.Err)
	}
	// Maus: Reiter und Zeile
	b.rpgRoundPick(view.RoundSetup, -1)
	if b.rpg.rounds.Tab != view.RoundSetup {
		t.Error("Klick auf den Reiter")
	}
	b.rpgRoundPick(view.NoTab, 3)
	if b.rpg.rounds.Sel != 3 {
		t.Error("Klick auf die Zeile")
	}
	// Flaschenpost
	s, err := rpglink.Bottle(b.rpg.round)
	if err != nil {
		t.Fatal(err)
	}
	a.rpg.round.Friends = nil
	a.rpg.rounds.Tab, a.rpg.rounds.Sel = view.RoundSetup, 4
	a.rpgPress(t, "enter")
	a.update(tea.PasteMsg{Content: "Hallo!\n" + s})
	if len(a.rpg.round.Friends) != 1 || !strings.Contains(a.rpg.rounds.Msg, "Jonas") {
		t.Errorf("Flaschenpost: %q", a.rpg.rounds.Err)
	}
	// schließen und neu öffnen; auf der Platte steht nichts Lesbares
	a.leaveRPG()
	a.closeRPG()
	raw, err := os.ReadFile(filepath.Join(a.st.Dir, "rpg", "runde.bin"))
	if err != nil || strings.Contains(string(raw), "Mara") || strings.Contains(string(raw), code) {
		t.Error("Runde lesbar oder weg", err)
	}
	a.rpgPress(t, "alt+r")
	if a.rpg.round == nil || a.rpg.round.Code != code || len(a.rpg.round.Friends) != 1 {
		t.Fatal("Runde vergessen")
	}
	// verlassen
	a.rpgPress(t, "N", "tab", "tab", "tab", "up", "down", "down", "down", "down", "down", "enter")
	if a.rpg.round == nil {
		t.Fatal("ohne Rückfrage verlassen")
	}
	a.rpgPress(t, "enter")
	if a.rpg.round != nil || a.rpg.st.Round() != nil {
		t.Error("nicht verlassen")
	}
}

// TestRPGRoundOffline: fehlt der Ordner, läuft das Spiel weiter.
func TestRPGRoundOffline(t *testing.T) {
	a := rpgTestApp(t)
	f := filepath.Join(t.TempDir(), "datei")
	_ = os.WriteFile(f, nil, 0o600)
	roundJoin(t, a, "Mara", "", filepath.Join(f, "weg"))
	a.rpg.roundBusy = false
	a.update(a.rpgRoundSync()())
	if a.rpg.round.Err == "" {
		t.Fatal("kein Fehler gemeldet")
	}
	turn := a.rpg.g.S.Turn
	a.rpgPress(t, "esc", ".")
	if a.rpg.g.S.Turn == turn {
		t.Error("Spiel steht")
	}
	if a.rpgRoundTick() != nil {
		t.Error("versucht es sofort wieder")
	}
	a.rpg.roundTry = time.Now().Add(-rpgRoundEvery)
	if a.rpgRoundTick() == nil {
		t.Error("versucht es nie wieder")
	}
}
