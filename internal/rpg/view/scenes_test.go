package view

import (
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/paint"
)

// Jeder große Augenblick hat eine gemalte Szene.
func TestMomentScenes(t *testing.T) {
	for _, k := range []string{game.EvBossDown, game.EvDeepLord, game.EvAbyssLord, game.EvVictoryRun, game.EvDuelWon, game.EvNemesisDown} {
		if n := momentScene(game.Entry{Kind: k}); n == "" || !paint.Has("szene/e_"+n) && n != "erzfeind" {
			t.Errorf("%s: Szene %q fehlt", k, n)
		}
	}
	if n := momentScene(game.Entry{Kind: game.EvLevel}); n != "" {
		t.Errorf("Stufe zeigt %q", n)
	}
	if deathScene(game.Report{End: game.EndDeath}) != "tod" {
		t.Error("Tod ohne Szene")
	}
}

// Das Ziel bleibt auch mit Tasten als Knöpfen in seiner Spalte.
func TestGoalFits(t *testing.T) {
	g := afterGame(t)
	for w := 24; w <= 60; w++ {
		for _, l := range goalLines(g, w, styles(pal)) {
			if lipgloss.Width(l) > w {
				t.Errorf("Breite %d: %d", w, lipgloss.Width(l))
			}
		}
	}
}
