package scene

import (
	"context"
	"image"
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

func demo(t testing.TB) *game.Game {
	g, err := game.New(context.Background(), seed.Seed{Nature: 3, Figure: 7, Number: 137, Sky: 11}, game.Iron, world.Small, time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	h, err := game.NewHero("Ilsa Sturmfels", "elf", "magier", "klosterschueler", [6]int{8, 14, 13, 15, 12, 10}, false)
	if err != nil {
		t.Fatal(err)
	}
	g.SetHero(h, game.Iron)
	return g
}

func TestDraft(t *testing.T) {
	dir := os.Getenv("SCENE_OUT")
	if dir == "" {
		t.Skip()
	}
	g := demo(t)
	// Stelle mit möglichst vielen Landschaften und einer Siedlung
	best, bp := -1, g.S.Pos
	for _, p := range g.W.Places {
		if p.Kind == world.Ruin {
			continue
		}
		for dy := -4; dy <= 4; dy += 2 {
			for dx := -6; dx <= 6; dx += 3 {
				x, y := p.X+dx, p.Y+dy
				if !g.W.In(x, y) || !world.Passable(g.W.At(x, y).Biome) || g.W.PlaceAt(x, y) >= 0 {
					continue
				}
				n := map[world.Biome]int{}
				for j := -7; j <= 7; j++ {
					for i := -13; i <= 13; i++ {
						n[g.W.At(x+i, y+j).Biome]++
					}
				}
				score := 0
				for b, c := range n {
					if b != world.Deep {
						score += min(c, 45)
					}
				}
				if score > best {
					best, bp = score, game.Point{X: x, Y: y}
				}
			}
		}
	}
	g.S.Pos = bp
	k := 0
	for _, d := range [][2]int{{3, -1}, {-4, 1}, {2, 3}, {4, 2}, {-3, -2}} {
		x, y := bp.X+d[0], bp.Y+d[1]
		if b := g.W.At(x, y).Biome; world.Passable(b) && b != world.Water && k < 3 {
			g.S.Roam = append(g.S.Roam, game.Roamer{ID: []string{"wolf", game.Deer, "waldtroll"}[k], X: x, Y: y})
			k++
		}
	}
	t0 := time.Now()
	write(t, dir+"/karte-tag.png", Map(g, 27, 15, 56, 0))
	t.Log("Karte", time.Since(t0))
	write(t, dir+"/karte-nacht.png", Map(g, 27, 15, 56, 1))
	cg := demo(t)
	for _, pl := range cg.W.Places {
		if pl.Kind == world.Ruin {
			cg.S.Pos = world.Point{X: pl.X, Y: pl.Y}
			break
		}
	}
	cg.Key(">")
	if cg.S.Crypt != nil {
		c := cg.S.Crypt
		// Raum mit Truhe suchen und alles rundum aufdecken
		for i := range c.Seen {
			c.Seen[i] = true
		}
		for n, m := range c.Mobs {
			if n > 0 {
				c.Pos = game.Point{X: m.X - 2, Y: m.Y}
				if cg.CryptAt(c.Pos.X, c.Pos.Y) == game.CFloor {
					break
				}
			}
		}
		write(t, dir+"/gruft.png", Crypt(cg, 23, 13, 64))
	}
	bg := demo(t)
	bg.S.Pos = bp
	bg.S.Hero.Level = 6
	bg.S.Hero.Restore()
	if bg.Fight() {
		b := bg.S.Battle
		b.Cells[2*game.ArenaW+8] = game.TFire
		b.Cells[2*game.ArenaW+9] = game.TFire
		b.Cells[6*game.ArenaW+6] = game.TKeg
		e := b.Units[1]
		b.Units = b.Units[:1]
		b.Units[0].X, b.Units[0].Y = 3, 4
		for i, id := range []string{"waldtroll", "wolf", "wegelagerer"} {
			u := e
			u.Enemy, u.X, u.Y = id, []int{10, 7, 11}[i], []int{4, 6, 2}[i]
			u.HP = game.EnemyOf(u).HP * []int{70, 45, 100}[i] / 100
			b.Units = append(b.Units, u)
		}
		b.Target = 1
		write(t, dir+"/kampf.png", Arena(bg, 100, &Bolt{From: game.Point{X: 3, Y: 4}, To: game.Point{X: 10, Y: 4}, At: 0.72}))
	}
}

func write(t *testing.T, p string, m image.Image) {
	t.Helper()
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, m); err != nil {
		t.Fatal(err)
	}
}
