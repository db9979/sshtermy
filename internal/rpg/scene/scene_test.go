package scene

import (
	"context"
	"image"
	"image/png"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/figure"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

func demo(t testing.TB) *game.Game { return demoSeed(t, 3) }

func demoSeed(t testing.TB, nature int) *game.Game {
	t.Helper()
	g, err := game.New(context.Background(), seed.Seed{Nature: nature, Figure: 7, Number: 137, Sky: 11}, game.Iron, world.Small, time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC))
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
				for h := range pl.Buildings {
					g.S.Town.House = h + 1
					in := g.TownPlanNow()
					g.S.Town.X, g.S.Town.Y = in.Entry.X, in.Entry.Y
					write(t, "s_haus_"+in.Kind, shot(g, Window{Plane: "ort", X0: (in.W - 22) / 2, Y0: (in.H - 12) / 2, CW: 6, CH: 3, Cols: 22, Rows: 12}, 18, 3*time.Second, 2))
				}
				break
			}
		}
	})
	t.Run("dorf", func(t *testing.T) {
		g := demo(t)
		n := 0
		for i, p := range g.W.Places {
			if p.Kind != world.Town && p.Kind != world.Village || n == 2 {
				continue
			}
			pl := g.Plan(i)
			g.S.Town = &game.TownVisit{Place: i, X: pl.W / 2, Y: pl.H / 2, NPC: -1}
			g.S.Minute = 12 * 60
			write(t, "s_dorf_"+strconv.Itoa(n), shot(g, Window{Plane: "ort", X0: 0, Y0: 0, CW: 6, CH: 3, Cols: float64(pl.W), Rows: float64(pl.H)}, 12, 3*time.Second, 2))
			n++
		}
	})
	t.Run("gruft", func(t *testing.T) {
		done := map[string]bool{}
		for n := range 60 {
			if len(done) == len(game.VaultKinds) {
				break
			}
			g := demoSeed(t, 3+n)
			for i, p := range g.W.Places {
				kind := g.VaultAt(i, 0)
				if g.CryptDepth(i) == 0 || done[kind] {
					continue
				}
				g.S.Pos = game.Point{X: p.X, Y: p.Y}
				g.S.Crypt = nil
				if g.Key("enter"); !g.InCrypt() { // das letzte Tor ist zu
					continue
				}
				done[kind] = true
				c := g.S.Crypt
				if len(c.Mobs) > 0 { // nicht nur die Eingangskammer
					q := c.Mobs[0]
					c.Pos = game.Point{X: q.X, Y: q.Y}
					c.Mobs = c.Mobs[1:]
				}
				for k := range c.Seen {
					c.Seen[k] = true
				}
				x0 := min(max(c.Pos.X-11, 0), game.CryptW-22)
				y0 := min(max(c.Pos.Y-6, 0), game.CryptH-12)
				write(t, "s_gruft_"+kind, shot(g, Window{Plane: "gruft", X0: x0, Y0: y0, CW: 6, CH: 3, Cols: 22, Rows: 12}, 12, 3*time.Second, 2))
			}
		}
		for _, k := range game.VaultKinds {
			if !done[k] {
				t.Error("nicht getroffen:", k)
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

// TestFigures: alles, was auftreten kann, hat eine räumliche Figur.
func TestFigures(t *testing.T) {
	c := content.Get()
	for _, e := range c.Enemies {
		if !figure.Known(e.ID) {
			t.Errorf("Gegner %s ohne Figur", e.ID)
		}
	}
	for _, r := range c.Towns.Roles {
		if !figure.Known("p/" + r.ID) {
			t.Errorf("Rolle %s ohne Figur", r.ID)
		}
	}
	for _, p := range c.Pals {
		if !figure.Known("c/" + p.ID) {
			t.Errorf("Gefährte %s ohne Figur", p.ID)
		}
	}
	for _, id := range []string{game.Deer, "hase"} {
		if !figure.Known(id) {
			t.Errorf("Wild %s ohne Figur", id)
		}
	}
}

// TestSpellFx: jeder Zauber hat einen eigenen Stil und ist zu sehen.
func TestSpellFx(t *testing.T) {
	gfx.Enable()
	gfx.SetMotion(2)
	t.Cleanup(gfx.Disable)
	pics := newLib() // die Figuren sind immer dieselben
	pics.inner = true
	for _, sp := range content.Get().Spells.List {
		a := game.Act{Kind: sp.Kind, Spell: sp.ID, El: sp.Element, Radius: sp.Radius}
		if actStyle(a) == "" {
			t.Errorf("%s ohne Stil", sp.ID)
			continue
		}
		s := NewStage()
		s.lib = pics
		s.Set(arenaModel(), t0)
		v := gfx.View{W: 7 * 4 * 8, H: 3 * 2 * 16, CellW: 8, CellH: 16, Motion: 2}
		calm := s.Compose(v, t0.Add(time.Second))
		m := arenaModel()
		m.Seq = 1
		m.Acts = []Act{{By: "u0", From: [2]float64{1.5, 1.93}, To: [2]float64{4.5, 1.93}, Kind: sp.Kind, Style: actStyle(a), Radius: sp.Radius}}
		s.Set(m, t0.Add(time.Second))
		hit, _ := timing(sp.Kind, 3)
		most := 0
		for _, q := range []time.Duration{hit / 2, hit + 60*time.Millisecond, hit + 200*time.Millisecond} {
			f := s.Compose(v, t0.Add(time.Second+q))
			most = max(most, len(f.Glow)+len(f.Base)+len(f.Lights)-len(calm.Glow)-len(calm.Base)-len(calm.Lights))
		}
		if most <= 0 {
			t.Errorf("%s (%s): nichts zu sehen", sp.ID, sp.Kind)
		}
	}
}

// TestPlanes: alle vier Ansichten lassen sich bauen und malen; ohne
// Bewegung steht das Bild, dieselbe Zeit ergibt dasselbe Bild.
func TestPlanes(t *testing.T) {
	g := demo(t)
	explore(g)
	win := func(plane string, x, y int) Window {
		return Window{Plane: plane, X0: x, Y0: y, CW: 4, CH: 2, Cols: 14, Rows: 8}
	}
	check := func(name string, w Window) {
		t.Helper()
		v := gfx.View{W: 14 * 4 * 5, H: 8 * 2 * 10, CellW: 5, CellH: 10}
		pics := newLib()
		pics.inner = true
		for motion := range 3 {
			v.Motion = motion
			var last *gfx.Frame
			for range 2 {
				s := NewStage()
				s.lib = pics
				s.Set(Build(g, w), t0)
				s.Compose(v, t0)
				f := s.Compose(v, t0.Add(5*time.Second))
				if f == nil || len(f.Base) == 0 || f.Mask == nil {
					t.Fatalf("%s: leeres Bild", name)
				}
				if motion == 0 && f.Next != 0 {
					t.Errorf("%s: ohne Bewegung steht das Bild nicht (%v)", name, f.Next)
				}
				if last != nil && (len(last.Base) != len(f.Base) || len(last.Glow) != len(f.Glow) || len(last.Texts) != len(f.Texts)) {
					t.Errorf("%s: zweimal gebaut, zwei Bilder", name)
				}
				last = f
			}
			Raster(last, int(v.W), int(v.H))
		}
	}
	check("welt", win("welt", g.S.Pos.X-7, g.S.Pos.Y-4))
	g.S.Pos.X += 2
	if !g.Fight() {
		t.Fatal("kein Kampf")
	}
	check("kampf", win("kampf", 0, 0))
	g.S.Battle = nil
	for i, p := range g.W.Places {
		if p.Kind == world.Town {
			pl := g.Plan(i)
			g.S.Town = &game.TownVisit{Place: i, X: pl.W / 2, Y: pl.H / 2, NPC: -1}
			check("ort", win("ort", pl.W/2-7, 2))
			g.S.Town = nil
			break
		}
	}
	for _, p := range g.W.Places {
		if p.Kind == world.Ruin {
			g.S.Pos = game.Point{X: p.X, Y: p.Y}
			g.Key(">")
			if g.S.Crypt == nil {
				t.Fatal("keine Gruft")
			}
			check("gruft", win("gruft", g.S.Crypt.Pos.X-7, g.S.Crypt.Pos.Y-4))
			break
		}
	}
}

func BenchmarkBuildCompose(b *testing.B) {
	g := demo(b)
	explore(g)
	s := NewStage()
	s.lib.inner = true
	w := Window{Plane: "welt", X0: g.S.Pos.X - 16, Y0: g.S.Pos.Y - 9, CW: 4, CH: 2, Cols: 32, Rows: 18}
	v := gfx.View{W: 1280, H: 720, CellW: 10, CellH: 20, Motion: 2}
	s.Set(Build(g, w), t0)
	s.Compose(v, t0)
	b.Run("build", func(b *testing.B) {
		for b.Loop() {
			s.Set(Build(g, w), t0)
		}
	})
	b.Run("compose", func(b *testing.B) {
		for i := 0; b.Loop(); i++ {
			s.Compose(v, t0.Add(time.Duration(i)*16*time.Millisecond))
		}
	})
}
