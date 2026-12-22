package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/domain"
)

// TestRPGAlert: im Spiel steht, welcher Tab wartet; F10 geht genau dorthin.
// Ohne Hinweis führt F10 wie immer zurück.
func TestRPGAlert(t *testing.T) {
	a := rpgTestApp(t)
	s1, _ := typedSession(domain.Connection{Alias: "web1"}, "$ ", "")
	s2, _ := typedSession(domain.Connection{Alias: "db1"}, "", "")
	s2.id = 2
	a.sessions, a.cur = []*session{s1, s2}, 0
	a.rpgPress(t, "alt+r")
	if a.rpgAlert() != nil {
		t.Fatal("Hinweis ohne Anlass")
	}
	_, _ = s2.term.Write([]byte("Do you want to continue? [Y/n] "))
	s2.lastOutput = time.Now().Add(-2 * time.Second)
	a.waitTick(s2, time.Now())
	head := strings.Split(ansi.Strip(a.viewRPG()), "\n")[0]
	if !strings.Contains(head, "db1: wartet auf ja/nein") || !strings.Contains(head, "F10") {
		t.Fatalf("Kopfzeile: %q", head)
	}
	a.rpgPress(t, "f10")
	if a.scr != scrTerminal || a.cur != 1 || a.rpg.active {
		t.Fatalf("F10 führt nicht zum Tab: scr=%v cur=%d", a.scr, a.cur)
	}
}
