package ui

import (
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/view"
)

// TestRPGLook: Zeichen sind der Anfang, V wechselt zu den gemalten Bildern,
// und die Wahl bleibt nach dem Schließen.
func TestRPGLook(t *testing.T) {
	a := rpgTestApp(t)
	a.rpgPress(t, "alt+r")
	a.View()
	if !view.Board() {
		t.Fatal("anfangs nicht in Zeichen")
	}
	turn := a.rpg.g.S.Turn
	a.rpgPress(t, "V")
	a.View()
	if view.Board() || a.rpg.g.S.Turn != turn {
		t.Fatal("V schaltet nicht auf gemalte Bilder um")
	}
	a.rpg.tell = rpgTell{}
	a.rpgLoadTell()
	if a.rpgBoard() {
		t.Error("Wahl nicht gespeichert")
	}
	a.rpgPress(t, "V")
	if !a.rpgBoard() {
		t.Error("V schaltet nicht zurück")
	}
}
