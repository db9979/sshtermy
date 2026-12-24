package scene

import (
	"image"
	"image/draw"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// boardShot: Zeichenansicht, Zelle 10 × 20 Punkte.
func boardShot(g *game.Game, w Window) *image.NRGBA {
	w.Board = true
	s := NewBoard()
	s.lib.inner = true
	now := time.Unix(1000, 0)
	s.Set(Build(g, w), now)
	v := gfx.View{W: w.Cols * float64(w.CW) * 10, H: w.Rows * float64(w.CH) * 20, CellW: 10, CellH: 20, Motion: 2}
	f := s.Compose(v, now.Add(3*time.Second))
	return Raster(f, int(v.W), int(v.H))
}

func boardWindow(plane string, x, y int, cols, rows float64) Window {
	return Window{Plane: plane, X0: x, Y0: y, CW: 4, CH: 3, Cols: cols, Rows: rows}
}

// TestBoardShots: Bilder zum Ansehen (SCENE_OUT=Ordner).
func TestBoardShots(t *testing.T) {
	if os.Getenv("SCENE_OUT") == "" {
		t.Skip()
	}
	t.Run("welt", func(t *testing.T) {
		t.Parallel()
		g := demo(t)
		explore(g)
		g.S.Pos.X += 2
		for i, d := range [][2]int{{3, -1}, {-3, 1}, {2, 2}} {
			g.S.Roam = append(g.S.Roam, game.Roamer{ID: []string{"wolf", game.Deer, "waldtroll"}[i], X: g.S.Pos.X + d[0], Y: g.S.Pos.Y + d[1]})
		}
		g.S.Minute = 12 * 60
		write(t, "b_welt", boardShot(g, boardWindow("welt", g.S.Pos.X-14, g.S.Pos.Y-7, 28, 14)))
	})
	t.Run("ort", func(t *testing.T) {
		t.Parallel()
		g := demo(t)
		for i, p := range g.W.Places {
			if p.Kind != world.Town {
				continue
			}
			pl := g.Plan(i)
			g.S.Town = &game.TownVisit{Place: i, X: pl.W/2 - 2, Y: pl.H / 2, NPC: -1}
			g.S.Minute = 12 * 60
			write(t, "b_ort", boardShot(g, boardWindow("ort", 0, 0, float64(min(pl.W, 34)), float64(min(pl.H, 18)))))
			for h := range min(3, len(pl.Buildings)) {
				g.S.Town.House = h + 1
				in := g.TownPlanNow()
				g.S.Town.X, g.S.Town.Y = in.Entry.X, in.Entry.Y
				write(t, "b_haus_"+strconv.Itoa(h), boardShot(g, boardWindow("ort", -1, -1, float64(in.W+2), float64(in.H+2))))
			}
			return
		}
	})
	t.Run("gruft", func(t *testing.T) {
		t.Parallel()
		done := map[string]bool{}
		for n := range 40 {
			g := demoSeed(t, 3+n)
			for i := range g.W.Places {
				kind := g.VaultAt(i, 0)
				if g.CryptDepth(i) == 0 || done[kind] || len(done) == 4 {
					continue
				}
				done[kind] = true
				cryptAt(g, i)
				p := g.S.Crypt.Pos
				write(t, "b_gruft_"+kind, boardShot(g, boardWindow("gruft", min(max(p.X-14, 0), game.CryptW-28), min(max(p.Y-7, 0), game.CryptH-14), 28, 14)))
			}
			if len(done) == 4 {
				return
			}
		}
	})
	t.Run("kampf", func(t *testing.T) {
		t.Parallel()
		g := demo(t)
		g.S.Pos.X += 2
		if g.Fight(); g.S.Battle == nil {
			t.Skip()
		}
		write(t, "b_kampf", boardShot(g, Window{Plane: "kampf", CW: 4, CH: 3, Cols: game.ArenaW, Rows: game.ArenaH}))
	})
}

// cryptAt: Gruft eines Orts, ganz erkundet, der Held bei den ersten Gegnern.
func cryptAt(g *game.Game, i int) {
	p := g.W.Places[i]
	g.S.Pos, g.S.Crypt = game.Point{X: p.X, Y: p.Y}, nil
	if g.Key("enter"); !g.InCrypt() {
		g.S.Crypt = &game.Crypt{Place: i, Fight: -1, Seen: make([]bool, game.CryptW*game.CryptH)}
	}
	c := g.S.Crypt
	if len(c.Mobs) > 0 {
		q := c.Mobs[0]
		c.Pos = game.Point{X: q.X, Y: q.Y}
		c.Mobs = c.Mobs[1:]
	}
	for k := range c.Seen {
		c.Seen[k] = true
	}
}

// TestMosaicSheet: alle Zeichen auf einen Blick (SCENE_OUT=Ordner).
func TestMosaicSheet(t *testing.T) {
	if os.Getenv("SCENE_OUT") == "" {
		t.Skip()
	}
	var ms []mosaic
	for _, f := range boardThings() {
		ms = append(ms, thingMosaic(f, 0))
	}
	for len(ms)%20 != 0 {
		ms = append(ms, mosaic{})
	}
	for _, a := range boardActors() {
		ms = append(ms, actorMosaic(&a))
	}
	const k = 3
	img := image.NewNRGBA(image.Rect(0, 0, 20*18*k, (len(ms)+19)/20*26*k))
	for i := range img.Pix {
		img.Pix[i] = []uint8{0x0f, 0x33, 0x33, 255}[i%4]
	}
	for i := range ms {
		p := ms[i].draw(mosW*k, mosH*k, ms[i].c1, ms[i].c2, false)
		draw.Draw(img, p.Bounds().Add(image.Pt(i%20*18*k+k, i/20*26*k+k)), p, image.Point{}, draw.Over)
	}
	write(t, "b_blatt", img)
	t.Log(boardThings())
}

// boardThings: alle Dinge, die auf einem Feld stehen können.
func boardThings() []string {
	out := []string{"laubbaum", "tanne", "herbstbaum", "schneebaum", "schneetanne", "totbaum", "schilf", "busch", "berg", "schneeberg", "huegel", "fels", "stein", "haus", "turm", "ruine",
		"grab", "zelt", "wegweiser", "feuerstelle", "bett_quer", "sarg", "saeule", "leuchtpilze", "tropfstein", "stuetze", "lore", "eiskristall", "glutstein", "feuerschale", "schaedelberg", "wurzeln", "pilze",
		"fackel", "treppe_hinauf", "treppe_hinab", "truhe", "knochen", "schrein", "raetsel", "tuer", "flamme",
		"sockel_waffe", "sockel_ruestung", "sockel_schmuck", "sockel_buch", "sockel_zu", "sockel_leer"}
	seen := map[string]bool{}
	for _, f := range out {
		seen[f] = true
	}
	var more []string
	for _, q := range yardFigs {
		more = append(more, q.fig)
	}
	for _, q := range roomFigs {
		more = append(more, q)
	}
	slices.Sort(more)
	for _, f := range more {
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	return out
}

// boardActors: alle Figuren, Helden je Klasse einmal.
func boardActors() []Actor {
	var out []Actor
	c := content.Get()
	for _, k := range c.Classes {
		out = append(out, Actor{Look: &content.Look{Race: "mensch", Class: k.ID}})
	}
	for _, r := range c.Towns.Roles {
		out = append(out, Actor{Fig: "p/" + r.ID})
	}
	for _, p := range c.Pals {
		out = append(out, Actor{Fig: "c/" + p.ID})
	}
	for _, v := range []string{"huhn", "katze", "hund", "schaf"} {
		out = append(out, Actor{Fig: "v/" + v})
	}
	for _, e := range c.Enemies {
		out = append(out, Actor{Fig: e.ID})
	}
	return append(out, Actor{Fig: game.Deer}, Actor{Fig: "hase"})
}

// TestMosaics: jedes Ding und jede Figur hat ein Zeichen, das man sieht, in
// zwei verschiedenen Farben.
func TestMosaics(t *testing.T) {
	check := func(name string, m mosaic) {
		n := 0
		for _, row := range m.px {
			for _, v := range row {
				n += int(b2f(v > 0))
			}
		}
		if n < 14 {
			t.Errorf("%s: nur %d Punkte", name, n)
		}
		if m.c1 == m.c2 || kin[m.c1] == m.c2 && crowns[name][0] == 0 && dyes[name][0] == 0 {
			t.Errorf("%s: Farben %d und %d kaum zu unterscheiden", name, m.c1, m.c2)
		}
	}
	for _, f := range boardThings() {
		if _, drawn := drawnMosaics[f]; !drawn {
			check(f, thingMosaic(f, 0))
		}
	}
	for _, a := range boardActors() {
		name := a.Fig
		if a.Look != nil {
			name = a.Look.Class
		}
		check(name, actorMosaic(&a))
	}
}

// TestBoardStill: in der Zeichenansicht bewegt sich ohne Zug nichts, und
// jedes Feld liegt dort, wo ein Klick es sucht.
func TestBoardStill(t *testing.T) {
	g := demo(t)
	explore(g)
	w := boardWindow("welt", g.S.Pos.X-10, g.S.Pos.Y-5, 20, 10)
	w.Board = true
	s := NewBoard()
	s.lib.inner = true
	now := time.Unix(1000, 0)
	s.Set(Build(g, w), now)
	v := gfx.View{W: 800, H: 600, CellW: 10, CellH: 20, Motion: 2}
	a := s.Compose(v, now.Add(2*time.Second))
	if a.Next != 0 {
		t.Errorf("Bild steht nicht, nächstes nach %s", a.Next)
	}
	one, two := Raster(a, 800, 600), Raster(s.Compose(v, now.Add(5*time.Second)), 800, 600)
	if !slices.Equal(one.Pix, two.Pix) {
		t.Error("ohne Zug verändert sich das Bild")
	}
	// sein Feld ist heller hinterlegt
	if c := one.NRGBAAt(10*40+1, 5*60+1); c.G <= inks[inkGround].G+8 {
		t.Errorf("Held steht nicht auf seinem Feld: %v", c)
	}
}

// TestChartBoard: jedes Gelände ist auf der Landkarte zu sehen, Unbekanntes
// bleibt leer.
func TestChartBoard(t *testing.T) {
	count := func(kind world.Biome, seen bool) int {
		c := &game.Chart{W: 12, H: 12, Wide: 12, High: 12, Cells: make([]game.ChartCell, 144)}
		for i := range c.Cells {
			c.Cells[i] = game.ChartCell{C: [3]uint8{80, 120, 60}, Kind: kind, Seen: seen}
		}
		img, n := chartBoard(c, 320, 480, 24), 0
		for y := range 480 {
			for x := range 320 {
				n += int(b2f(img.NRGBAAt(x, y) != inks[inkGround]))
			}
		}
		return n
	}
	for b := range chartInks {
		if n := count(b, true); n < 300 {
			t.Errorf("Gelände %d: nur %d Bildpunkte", b, n)
		}
	}
	if n := count(world.Forest, false); n > 0 {
		t.Errorf("Unbekanntes ist zu sehen: %d", n)
	}
}
