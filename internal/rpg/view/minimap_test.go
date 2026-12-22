package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// TestMinimap: die Minikarte steht in der Ecke, o klappt sie weg, ihre
// Beschriftung passt hinein, und ein Klick trifft nur Bekanntes.
func TestMinimap(t *testing.T) {
	g := cryptGame(t)
	has := func(w, h int) bool {
		return strings.Contains(ansi.Strip(Render(g, w, h, pal, Options{})), "Karte ·")
	}
	if !has(200, 60) || !has(132, 40) {
		t.Error("Minikarte fehlt")
	}
	if has(44, 12) {
		t.Error("Minikarte verdeckt ein kleines Fenster")
	}
	g.Key("o")
	if has(200, 60) {
		t.Error("o klappt nicht zu")
	}
	g.Key("o")
	const legend = "@ Du  < zurück  > weiter  □ Truhe  ● Feind"
	for _, en := range []bool{false, true} {
		if en {
			i18n.Set(i18n.EN)
			defer i18n.Set(i18n.DE)
		}
		if n := ansi.StringWidth(i18n.T(legend)); n > game.CryptW {
			t.Errorf("Beschriftung %d breit, Platz %d", n, game.CryptW)
		}
	}
	for _, k := range []int{1, 2} {
		p, ok := MiniAt(g, Grid{Scale: float64(k)}, g.S.Crypt.Pos.X/k, g.S.Crypt.Pos.Y/(2*k))
		if !ok || !g.CryptSeen(p.X, p.Y) || g.CryptAt(p.X, p.Y) == game.CWall || game.Dist(p, g.S.Crypt.Pos) > 2*k {
			t.Errorf("Klick auf den Helden trifft %v", p)
		}
	}
	clear(g.S.Crypt.Seen)
	if _, ok := MiniAt(g, Grid{Scale: 1}, 5, 5); ok {
		t.Error("Klick trifft Unbekanntes")
	}
}
