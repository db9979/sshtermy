package view

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// spotGame: auf der ersten besonderen Stelle dieser Art, Umgebung bekannt.
func spotGame(kind string) *game.Game {
	g := craftGame()
	g.S.Town, g.S.Roam = nil, nil
	g.S.Minute = 12 * 60
	for _, s := range g.Spots() {
		if s.Grand && s.Kind == kind {
			g.S.Pos = s.P
			break
		}
	}
	for i := range g.S.World.Seen {
		g.S.World.Seen[i] = 0xff
	}
	return g
}

// stationTownGame: im Dorf neben der Stelle.
func stationTownGame(kind string) *game.Game {
	g := townGame(world.Village)
	g.S.Hero.Mats, g.S.Hero.Salt = craftGame().S.Hero.Mats, 500
	g.S.Town.NPC = -1
	g.GoStation(kind)
	g.S.UI.Screen = ""
	return g
}

// forgeGame: in einer Gruft auf der verlassenen Schmiede.
func forgeGame() *game.Game {
	g := craftGame()
	g.S.Town = nil
	for i := range g.W.Places {
		for f := range g.CryptDepth(i) {
			g.S.Crypt = &game.Crypt{Place: i, Floor: f, Fight: -1, Seen: make([]bool, game.CryptW*game.CryptH)}
			for k := range g.S.Crypt.Seen {
				g.S.Crypt.Seen[k] = true
			}
			for y := range game.CryptH {
				for x := range game.CryptW {
					if g.CryptAt(x, y) == game.CForge {
						g.S.Crypt.Pos = game.Point{X: x, Y: y}
						return g
					}
				}
			}
		}
	}
	panic("keine Schmiede in dieser Welt")
}

func TestStationScreens(t *testing.T) {
	for _, id := range []string{"n/s_feuer", "n/s_ofen", "n/s_esse", "n/s_kessel", "n/s_schmiede", "i/verband"} {
		if _, ok := content.Get().Sprite(id); !ok {
			t.Error("Bild fehlt:", id)
		}
	}
	games := map[string]*game.Game{"gruft": forgeGame(), "ort": stationTownGame(game.StFire)}
	for _, k := range game.Stations {
		games[k] = spotGame(k)
	}
	for name, g := range games {
		for _, key := range []string{"", "w", "K"} {
			g.S.UI.Screen = ""
			if key != "" {
				g.Key(key)
			}
			for _, sz := range taleSizes {
				for _, o := range []Options{{}, {Plain: true}, {Square: true, English: true}} {
					checkFit(t, fmt.Sprint(name, key), Render(g, sz[0], sz[1], pal, o), sz[0], sz[1], o)
				}
			}
		}
	}
	has := func(name string, g *game.Game, key string, want ...string) {
		t.Helper()
		g.S.UI.Screen = ""
		if key != "" {
			g.Key(key)
		}
		raw := ansi.Strip(Render(g, 132, 40, pal, Options{}))
		flat := strings.Join(strings.Fields(raw), " ")
		for _, s := range want {
			if !strings.Contains(flat, s) {
				t.Errorf("%s %s: %q fehlt\n%s", name, key, s, raw)
			}
		}
	}
	has("esse", games[game.StAnvil], "", "Zwergenesse", "Enter schmieden")
	has("kessel", games[game.StKettle], "w", "Kessel: hier (Hexenkessel)", "zwei Tränke mehr")
	has("ofen", games[game.StFire], "K", "Kochfeuer: hier (alter Backofen)", "drei Kämpfe länger")
	has("gruft", games["gruft"], "", "verlassene Schmiede", "Enter ein Werk schmieden")
	has("gruft", games["gruft"], "K", "draußen,", "kalt essen")
	has("ort", games["ort"], "", "Am Herd: K kochen")
	has("ort", games["ort"], "K", "Kochfeuer: hier (Taverne)", "4 Kämpfe")
	g := spotGame(game.StKettle)
	g.S.Pos.X-- // daneben: Wegweiser mit Taste
	has("nah", g, "w", "Kessel: Hexenkessel, 1 Feld · r hingehen")
	has("karte", g, "m", "Hexenkessel")
}
