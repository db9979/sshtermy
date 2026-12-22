package view

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/game"
)

func testWorlds(n int) Worlds {
	var c Worlds
	for i := range n {
		tale := []string{"", game.TaleWinter, game.TaleCrime}[i%3]
		m := game.Meta{ID: fmt.Sprint(i), Turn: 40, Mode: game.Normal, Minute: int64(i) * 3000, Name: []string{"Ilsa Sturmfels", "Brun", ""}[i%3], Level: i + 1,
			Race: "zwerg", Class: "krieger", Tale: tale, Hard: i%3 - 1, Place: "Graufurt"}
		c.List = append(c.List, World{Meta: m, Active: i == 0, Saved: time.Date(2026, 12, 20, 18, 30, 0, 0, time.Local)})
	}
	return c
}

func TestWorldsScreen(t *testing.T) {
	for _, sz := range taleSizes {
		for _, n := range []int{0, 1, 3, 40} {
			for _, o := range []Options{{}, {Plain: true}, {Square: true, English: true}} {
				var outs []string
				for sel := range max(1, n) {
					c := testWorlds(n)
					c.Sel, c.Confirm = sel, sel%2 == 1
					out := RenderWorlds(c, sz[0], sz[1], pal, o)
					checkFit(t, "Welten", out, sz[0], sz[1], o)
					outs = append(outs, out)
				}
				if !o.Plain {
					steadyCheck(t, fmt.Sprint("Welten ", sz, n), outs)
				}
			}
		}
	}
	c := testWorlds(40)
	c.Sel = 37
	for _, sz := range [][2]int{{132, 40}, {80, 24}} {
		out := ansi.Strip(RenderWorlds(c, sz[0], sz[1], pal, Options{}))
		for _, s := range []string{"▶", "Brun", "Stufe 38", "Der lange Winter", "löschen", "neue Welt"} {
			if !strings.Contains(out, s) {
				t.Errorf("%v: %q fehlt\n%s", sz, s, out)
			}
		}
	}
}
