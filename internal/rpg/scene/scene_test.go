package scene

import (
	"context"
	"image"
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

func demo(t testing.TB) *game.Game {
	t.Helper()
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

var t0 = time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

// shot: Szene fertig malen, cell = Höhe einer Zeile in Bildpunkten.
func shot(g *game.Game, w Window, cell float64, after time.Duration, motion int) *image.NRGBA {
	s := NewStage()
	s.lib.inner = true
	s.Set(Build(g, w), t0)
	return frameOf(s, w, cell, after, motion)
}

func frameOf(s *Stage, w Window, cell float64, after time.Duration, motion int) *image.NRGBA {
	v := gfx.View{W: w.Cols * float64(w.CW) * cell / 2, H: w.Rows * float64(w.CH) * cell, CellW: cell / 2, CellH: cell, Motion: motion}
	f := s.Compose(v, t0.Add(after))
	return Raster(f, int(v.W), int(v.H))
}

func write(t *testing.T, name string, img image.Image) {
	t.Helper()
	f, err := os.Create(os.Getenv("SCENE_OUT") + "/" + name + ".png")
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func explore(g *game.Game) {
	for i := range g.S.World.Seen {
		g.S.World.Seen[i] = 0xff
	}
}

// TestShots: Bilder zum Ansehen (SCENE_OUT=Ordner).
func TestShots(t *testing.T) {
	if os.Getenv("SCENE_OUT") == "" {
		t.Skip()
	}
	at := func(g *game.Game, cw, ch int, cols, rows float64) Window {
		return Window{Plane: "welt", X0: g.S.Pos.X - int(cols/2), Y0: g.S.Pos.Y - int(rows/2), CW: cw, CH: ch, Cols: cols, Rows: rows}
	}
	t.Run("welt", func(t *testing.T) {
		g := demo(t)
		explore(g)
		g.S.Pos.X += 2
		for i, d := range [][2]int{{3, -1}, {-3, 1}, {2, 2}} {
			g.S.Roam = append(g.S.Roam, game.Roamer{ID: []string{"wolf", game.Deer, "waldtroll"}[i], X: g.S.Pos.X + d[0], Y: g.S.Pos.Y + d[1]})
		}
		g.S.Minute = 12 * 60
		write(t, "s_welt", shot(g, at(g, 6, 3, 25, 14), 18, 3*time.Second, 2))
		g.S.Minute = 23 * 60
		write(t, "s_nacht", shot(g, at(g, 6, 3, 25, 14), 18, 3*time.Second, 2))
	})
	t.Run("ort", func(t *testing.T) {
		g := demo(t)
		for i, p := range g.W.Places {
			if p.Kind == world.Town {
				pl := g.Plan(i)
				g.S.Town = &game.TownVisit{Place: i, X: pl.W/2 - 2, Y: pl.H / 2, NPC: -1}
				g.S.Minute = 18*60 + 40
				write(t, "s_ort", shot(g, Window{Plane: "ort", X0: pl.W/2 - 14, Y0: 0, CW: 6, CH: 3, Cols: 28, Rows: 15}, 18, 3*time.Second, 2))
				break
			}
		}
	})
	t.Run("zauber", func(t *testing.T) {
		for _, id := range []string{"feuerball", "frostnova", "kettenblitz", "lichtkreis", "dunkelwoge", "rote_ernte", "wurzelgriff", "runenkreis", "schallwelle", "giftwolke", "feuerpfeil", "eislanze", "linderung", "segensschild", "schattengriff", "messerhagel"} {
			sp, ok := content.Get().Spell(id)
			if !ok {
				t.Fatal(id)
			}
			s := NewStage()
			s.lib.inner = true
			m := arenaModel()
			s.Set(m, t0)
			gfx.Enable()
			gfx.SetMotion(2)
			m2 := arenaModel()
			m2.Seq = 1
			a := game.Act{Kind: sp.Kind, Spell: id, El: sp.Element, Radius: sp.Radius}
			to := [2]float64{4.5, 1.93}
			if !sp.Targeted() {
				to = [2]float64{1.5, 1.93}
			}
			m2.Acts = []Act{{By: "u0", From: [2]float64{1.5, 1.93}, To: to, Kind: sp.Kind, Style: actStyle(a), Radius: sp.Radius}}
			w := Window{CW: 8, CH: 4, Cols: 7, Rows: 3}
			frameOf(s, w, 18, time.Second, 2)
			s.Set(m2, t0.Add(time.Second))
			hit, end := timing(sp.Kind, 3)
			frameOf(s, w, 18, time.Second+hit*7/10, 2)
			write(t, "z_"+id+"_1", frameOf(s, w, 18, time.Second+hit*7/10, 2))
			write(t, "z_"+id+"_2", frameOf(s, w, 18, time.Second+hit+(end-hit)*3/10, 2))
			gfx.Disable()
		}
	})
}

func arenaModel() *Model {
	m := &Model{Plane: "kampf", Key: "probe", CW: 8, CH: 4, RX: -7, RY: -7, RW: 21, RH: 21, Ambient: col{0.8, 0.8, 0.85}, Grid: true}
	m.Ground, m.Vis = make([]Mat, 21*21), make([]float32, 21*21)
	m.fill(func(x, y int) (Mat, float32) { return arenaMat[game.TFloor], 1 })
	m.Actors = []Actor{{ID: "u0", Hero: true, Friend: true, Look: &content.Look{Race: "elf", Class: "magier", Weapon: "runenstab"}, X: 1.5, Y: 1.93, Size: 1.4, HP: 0.8},
		{ID: "u1", Fig: "skelett", X: 4.5, Y: 1.93, Size: 1.38, HP: 0.6, Target: true, Left: true}}
	return m
}
