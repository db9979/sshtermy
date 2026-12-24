package scene

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Window: der Ausschnitt, den die Ansicht zeigt.
type Window struct {
	Plane      string
	X0, Y0     int     // Feld links oben
	CW, CH     int     // Zeichen je Feld
	Cols, Rows float64 // sichtbare Felder
	Board      bool    // für die Zeichenansicht (board.go)
}

// Build übersetzt den Spielstand in eine Szene. Nur lesen, nichts merken:
// das Fenster malt nebenher, während das Spiel weitergeht.
func Build(g *game.Game, w Window) *Model {
	m := newModel(w)
	switch w.Plane {
	case "kampf":
		buildArena(g, m)
	case "gruft":
		buildCrypt(g, m)
	case "ort":
		buildTown(g, m)
	default:
		buildWorld(g, m)
	}
	return m
}

func newModel(w Window) *Model {
	m := &Model{board: w.Board, Plane: w.Plane, X0: float64(w.X0), Y0: float64(w.Y0), CW: w.CW, CH: w.CH, Ambient: col{1, 1, 1}}
	const edge = 4 // so viel Rand, dass der Blick gleiten kann
	fl := func(v int) int { return int(math.Floor(float64(v)/chunkN)) * chunkN }
	m.RX, m.RY = fl(w.X0-edge)-1, fl(w.Y0-edge)-1
	m.RW = fl(w.X0+int(w.Cols+1)+edge) + chunkN + 1 - m.RX
	m.RH = fl(w.Y0+int(w.Rows+1)+edge) + chunkN + 1 - m.RY
	m.Ground = make([]Mat, m.RW*m.RH)
	m.Vis = make([]float32, m.RW*m.RH)
	return m
}

// fill: Boden und Sicht je Feld.
func (m *Model) fill(fn func(x, y int) (Mat, float32)) {
	for y := range m.RH {
		for x := range m.RW {
			q, v := fn(m.RX+x, m.RY+y)
			if q.Shade == 0 {
				q.Shade = 1
			}
			m.Ground[y*m.RW+x], m.Vis[y*m.RW+x] = q, v
		}
	}
}

// each: alle Felder im Bereich.
func (m *Model) each(fn func(x, y int)) {
	for y := m.RY; y < m.RY+m.RH; y++ {
		for x := m.RX; x < m.RX+m.RW; x++ {
			fn(x, y)
		}
	}
}

func heroLook(h *game.Hero) *content.Look {
	l := h.Look()
	l.Muts = slices.Clone(l.Muts)
	return &l
}

// daylight: Grundlicht der Uhrzeit.
func daylight(minute int64, weather string) col {
	h := float64(minute%(24*60)) / 60
	night, day := hx("#3a4672"), col{1, 1, 1}
	dawn, dusk := hx("#d8b0a0"), hx("#e8a878")
	keys := []struct {
		h float64
		c col
	}{{0, night}, {4.5, night}, {6, dawn}, {8, day}, {17.5, day}, {19.5, dusk}, {21, hx("#5a5a88")}, {22, night}, {24, night}}
	c := night
	for i := 1; i < len(keys); i++ {
		if h <= keys[i].h {
			a, b := keys[i-1], keys[i]
			c = a.c.mix(b.c, float32((h-a.h)/(b.h-a.h)))
			break
		}
	}
	switch weather {
	case game.WRain:
		c = c.grey(0.4).mul(0.82)
	case game.WStorm:
		c = c.grey(0.5).mul(0.66)
	case game.WFog:
		c = c.grey(0.6).mul(0.90)
	}
	return c
}

func (m *Model) sky(g *game.Game) {
	m.Outdoor, m.Weather, m.Winter, m.Night = true, g.Weather(), g.Season() == game.Winter, g.Night()
	m.Ambient = daylight(g.S.Minute, m.Weather)
}

var (
	cGold  = color.RGBA{240, 208, 120, 255}
	cQuest = color.RGBA{255, 215, 95, 255}
	cStory = color.RGBA{255, 190, 90, 255}
	cName  = color.RGBA{236, 226, 204, 255}
	cCalm  = color.RGBA{190, 200, 214, 255}
	danger = []color.RGBA{{168, 206, 128, 255}, {236, 214, 120, 255}, {240, 158, 88, 255}, {240, 104, 96, 255}}
)

func dangerRGB(d int) color.RGBA { return danger[min(max(d, 0), len(danger)-1)] }

func toCol(c color.RGBA) col {
	return col{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255}
}

// ---------------------------------------------------------------- Gegend

func seasonMat(b world.Biome, s int, q Mat) Mat {
	switch s {
	case game.Autumn:
		switch b {
		case world.Forest:
			q.C, q.Blades = q.C.mix(hx("#8a5a2a"), 0.40), q.Blades.mix(hx("#c88a3a"), 0.5)
		case world.Plain, world.Swamp, world.Hill:
			q.C, q.Blades = q.C.mix(hx("#9a7a3a"), 0.30), q.Blades.mix(hx("#d0a858"), 0.4)
		}
	case game.Winter:
		switch b {
		case world.Water, world.Deep:
			if b == world.Water { // zugefroren
				return Mat{C: hx("#b4cede"), Rough: 0.2, Shade: q.Shade}
			}
		case world.Mount:
			q.C = q.C.mix(hx("#e0e6ee"), 0.45)
		case world.Snow:
		default:
			q.C, q.Blades = q.C.mix(hx("#e2e8f0"), 0.72), q.Blades.mix(hx("#c8d0d8"), 0.7)
		}
	case game.Summer:
		if b == world.Plain || b == world.Steppe {
			q.C, q.Blades = q.C.mix(hx("#b0a048"), 0.16), q.Blades.mix(hx("#e0d070"), 0.2)
		}
	}
	return q
}

func buildWorld(g *game.Game, m *Model) {
	m.Key = "welt:" + g.S.ID
	m.sky(g)
	m.HeroGlow = true
	season, frost := g.Season(), g.FrostMap()
	known := func(x, y int) bool { return g.W.In(x, y) && g.Seen(x, y) }
	m.fill(func(x, y int) (Mat, float32) {
		if g.Mist(x, y) {
			return Mat{C: hx("#3a4048"), Rough: 0.3}, 0.35
		}
		if !g.W.In(x, y) {
			return biomeMat[world.Deep], 0
		}
		cell := g.W.At(x, y)
		q := biomeMat[cell.Biome]
		q.Shade = 1 + (float32(cell.Shade)/100-1)*0.6
		q = seasonMat(cell.Biome, season, q)
		if frost(x, y) {
			q.C, q.Blades = q.C.mix(hx("#a8c8e0"), 0.55), q.Blades.mix(hx("#d8ecf8"), 0.6)
		}
		if z := g.Zone(x, y); z >= game.ZoneBad { // gefährliches Land wirkt verdorben
			q.C, q.Blades = q.C.mix(hx("#5a3034"), 0.16*float32(z-game.ZoneBad+1)), q.Blades.mix(hx("#7a4038"), 0.3)
		}
		switch {
		case !g.Seen(x, y):
			return q, 0
		case !g.Visible(x, y):
			return q, 0.46
		}
		return q, 1
	})
	places := map[game.Point]int{}
	for i, p := range g.W.Places {
		if g.Found(i) {
			places[game.Point{X: p.X, Y: p.Y}] = i
		}
	}
	spots := map[game.Point]game.Spot{}
	for _, s := range g.Spots() {
		spots[s.P] = s
	}
	tree := func(x, y int, conifer bool) string {
		switch {
		case season == game.Winter || frost(x, y):
			return map[bool]string{true: "schneetanne", false: "schneebaum"}[conifer]
		case conifer:
			return "tanne"
		case season == game.Autumn:
			return "herbstbaum"
		}
		return "laubbaum"
	}
	m.each(func(x, y int) {
		if !known(x, y) || g.Mist(x, y) {
			return
		}
		b := g.W.At(x, y).Biome
		fx, fy := float64(x)+0.5, float64(y)+0.85
		seed := (x*7919 + y*104729) & 0xffff
		put := func(fig string, x, y, size float64, v int, sway bool) {
			if m.board {
				x, y = fx, fy
			}
			m.Props = append(m.Props, Prop{Fig: fig, V: v % 6, X: x, Y: y, Size: size, Sway: sway})
		}
		if i, ok := places[game.Point{X: x, Y: y}]; ok {
			m.place(g, i, fx, fy, seed)
			return
		}
		if s, ok := spots[game.Point{X: x, Y: y}]; ok {
			m.spot(s.Kind, s.Grand, fx, fy)
			return
		}
		near := false // vor Siedlungen und dem Helden kein Baum
		for _, d := range [][2]int{{0, -1}, {1, 0}, {-1, 0}, {1, -1}, {-1, -1}} {
			p := game.Point{X: x + d[0], Y: y + d[1]}
			_, ok := places[p]
			_, ok2 := spots[p]
			near = near || ok || ok2
		}
		switch b {
		case world.Forest, world.Plain, world.Swamp:
			n := 0
			if b == world.Forest && !near {
				n = 2
			} else if b != world.Forest && hash(x, y, 40) > 0.88 {
				n = 1
			}
			for k := range n {
				tx := fx + (hash(x, y, 41+k)-0.5+float64(k)*0.5-0.25)*0.8
				ty := fy + (hash(x, y, 44+k)-0.7)*0.6
				if b == world.Swamp {
					put("totbaum", tx, ty, 0.95, seed+k, false)
					continue
				}
				put(tree(x, y, g.W.At(x, y).Elev > 150 || hash(x/6, y/6, 50) > 0.6), tx, ty, 0.95+0.33*hash(x, y, 47+k), seed+k, true)
			}
			if b == world.Swamp && hash(x, y, 54) > 0.5 {
				put("schilf", fx, fy, 1, seed, true)
			}
			if b == world.Plain && n == 0 && hash(x, y, 62) > 0.90 {
				put("busch", fx, fy, 0.8, seed, true)
			}
		case world.Mount:
			if hash(x, y, 55) > 0.62 { // lückenhaft und versetzt, sonst stehen die Gipfel in Reihen
				return
			}
			inner := 0
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {2, 0}, {-2, 0}, {0, 2}, {0, -2}} {
				if q := g.W.At(x+d[0], y+d[1]).Biome; q == world.Mount || q == world.Snow {
					inner++
				}
			}
			fig := "berg"
			if inner >= 7 || season == game.Winter {
				fig = "schneeberg"
			}
			put(fig, fx+(hash(x, y, 56)-0.5)*0.8, fy+(hash(x, y, 57)-0.5)*0.7, 0.80+0.115*float64(inner)+0.35*hash(x, y, 58), seed, false)
		case world.Snow:
			if hash(x, y, 52) > 0.6 {
				put("schneetanne", fx, fy, 1, seed, true)
			}
		case world.Hill:
			if hash(x, y, 53) > 0.45 {
				put("huegel", fx+(hash(x, y, 59)-0.5)*0.7, fy+(hash(x, y, 60)-0.5)*0.6, 0.8+0.6*hash(x, y, 61), seed, false)
			}
		case world.Steppe:
			if hash(x, y, 62) > 0.93 {
				put("fels", fx, fy, 0.7, seed, false)
			}
		}
	})
	in := func(p game.Point) bool { return known(p.X, p.Y) && !g.Mist(p.X, p.Y) }
	for _, q := range g.S.World.Graves {
		if in(game.Point{X: q.X, Y: q.Y}) {
			m.Props = append(m.Props, Prop{Fig: "grab", X: float64(q.X) + 0.5, Y: float64(q.Y) + 0.8, Size: 0.9})
		}
	}
	for _, t := range g.Traces() {
		if in(t.P) {
			fig := "grab"
			if t.Note != nil {
				fig = "stein"
			}
			m.Props = append(m.Props, Prop{Fig: fig, V: 1, X: float64(t.P.X) + 0.5, Y: float64(t.P.Y) + 0.8, Size: 0.9})
			m.Lamps = append(m.Lamps, Lamp{X: float64(t.P.X) + 0.5, Y: float64(t.P.Y) + 0.4, R: 1.4, C: hx("#90e0d0"), A: 0.5, Halo: 0.3})
		}
	}
	if c := g.S.Hero.Camp; c != nil && in(game.Point{X: c.X, Y: c.Y}) {
		m.Props = append(m.Props, Prop{Fig: "zelt", X: float64(c.X) + 0.4, Y: float64(c.Y) + 0.6, Size: 1.3})
		m.spot(game.StFire, false, float64(c.X)+0.75, float64(c.Y)+0.95)
	}
	for _, p := range g.S.World.Pins {
		if in(game.Point{X: p.X, Y: p.Y}) && g.W.PlaceAt(p.X, p.Y) < 0 {
			m.Props = append(m.Props, Prop{Fig: "wegweiser", X: float64(p.X) + 0.5, Y: float64(p.Y) + 0.9, Size: 0.9})
		}
	}
	m.each(func(x, y int) { // frische Fährten
		if known(x, y) && g.Visible(x, y) && g.Track(x, y) {
			e, _ := content.Get().Enemy(g.TrackEnemy(x, y))
			m.Tiles = append(m.Tiles, Tile{X: x, Y: y, C: toCol(dangerRGB(g.Danger(e.Level, false))).mul(0.8), A: 0.85, Kind: tileTrack})
		}
	})
	for _, r := range g.S.Roam {
		if !g.Visible(r.X, r.Y) || !in(game.Point{X: r.X, Y: r.Y}) {
			continue
		}
		a := Actor{Fig: r.ID, X: float64(r.X) + 0.5, Y: float64(r.Y) + 0.9, Size: 1.5, HP: -1, Left: r.X > g.S.Pos.X}
		a.Wind = r.Mood == game.MoodHunt
		m.Actors = append(m.Actors, a)
		if e, ok := content.Get().Enemy(r.ID); ok {
			m.Labels = append(m.Labels, Label{X: a.X, Y: a.Y + 0.25, Text: e.Name.S(), C: dangerRGB(g.Danger(g.WildLevel(e, r.X, r.Y), false)), Small: true})
		}
	}
	m.Actors = append(m.Actors, Actor{ID: "held", Hero: true, Friend: true, Look: heroLook(&g.S.Hero), X: float64(g.S.Pos.X) + 0.5, Y: float64(g.S.Pos.Y) + 0.95, Size: 1.6, HP: -1})
	if m.Night {
		m.HeroLamp = []Lamp{{R: 4.6, C: warm, A: 0.85}}
	}
	if g.NeedsHero() {
		return
	}
	goals := map[string]bool{}
	sign := func(place int, mark string, c color.RGBA) {
		if place < 0 || place >= len(g.W.Places) {
			return
		}
		p := g.W.Places[place]
		k := mark + strconv.Itoa(place)
		if goals[k] {
			return
		}
		goals[k] = true
		m.Signs = append(m.Signs, Sign{X: float64(p.X) + 0.5, Y: float64(p.Y) + 0.5, Mark: mark, C: c, Dist: game.Dist(g.S.Pos, game.Point{X: p.X, Y: p.Y})})
	}
	sign(g.StoryGoal(), "◎", cStory)
	for _, q := range g.S.Quests {
		sign(q.QuestGoal(), "!", cQuest)
	}
}

// place: Siedlung, Ruine, Turm oder Schrein auf der Karte.
func (m *Model) place(g *game.Game, i int, x, y float64, seed int) {
	p := g.W.Places[i]
	put := func(fig string, dx, dy, s float64, v int) {
		m.Props = append(m.Props, Prop{Fig: fig, V: (seed + v) % 6, X: x + dx, Y: y + dy, Size: s, Smoke: fig == "haus" && v == 0 && !g.FrozenPlace(i), FireY: 0.9})
	}
	lit := true
	if m.board {
		m.boardPlace(p.Kind, x, y, seed)
		c := cName
		if g.WarIndex(i) >= 0 {
			c = cQuest
		}
		m.Labels = append(m.Labels, Label{X: x, Y: y + 0.55, Text: p.Name, C: c})
		return
	}
	switch p.Kind {
	case world.Ruin:
		put("ruine", 0, 0, 1.25, 0)
		lit = false
	case world.Tower:
		put("turm", 0, 0, 1.35, 0)
	case world.Shrine:
		put("schrein", 0, 0, 1.25, 0)
		m.Lamps = append(m.Lamps, Lamp{X: x, Y: y - 0.5, R: 2.2, C: hx("#80d0ff"), A: 0.5, Halo: 0.25})
		lit = false
	case world.Town:
		put("haus", -0.85, -0.50, 1.0, 1)
		put("haus", 0.92, -0.45, 1.0, 2)
		put("turm", 0, -0.35, 1.15, 0)
		put("haus", -0.75, 0.22, 1.15, 0)
		put("haus", 0.70, 0.28, 1.15, 3)
	default:
		put("haus", 0.52, -0.42, 1.0, 1)
		put("haus", -0.60, -0.08, 1.15, 0)
		put("haus", 0.60, 0.28, 1.0, 2)
	}
	if lit && !g.FrozenPlace(i) {
		m.Lamps = append(m.Lamps, Lamp{X: x, Y: y - 0.2, R: 3.0, C: warm, A: 0.75 * (1.15 - lum(m.Ambient)), Flicker: true})
	}
	c := cName
	if k := g.WarIndex(i); k >= 0 {
		c = cQuest
	}
	m.Labels = append(m.Labels, Label{X: x, Y: y + 0.55, Text: p.Name, C: c})
}

// spot: Feuerstelle, Amboss oder Kessel.
func (m *Model) spot(kind string, grand bool, x, y float64) {
	p := Prop{Fig: "feuerstelle", X: x, Y: y, Size: 1.1}
	switch kind {
	case game.StAnvil:
		p.Fig = "amboss"
	case game.StKettle:
		p.Fig = "kessel"
	default:
		p.Fire, p.FireY = 0.7, 0.10
	}
	l := Lamp{X: x, Y: y - 0.3, R: 2.6, C: warm, A: 0.7, Flicker: true}
	if grand {
		p.Size, l.R, l.A, l.C, l.Halo = 1.45, 3.4, 0.9, hx("#ffd070"), 0.35
	}
	m.Props = append(m.Props, p)
	m.Lamps = append(m.Lamps, l)
}

// ---------------------------------------------------------------- Gruft

// vault: Wände, Boden und Dinge eines Gewölbes. sight ist die Sicht je Feld,
// used sagt, was schon verbraucht ist.
func (m *Model) vault(l look, at func(x, y int) game.CTile, sight func(x, y int) float32, used func(game.CTile) bool) {
	open := func(x, y int) bool { return at(x, y) != game.CWall }
	// eine Säule: Wand, um die man ringsum herumgehen kann
	column := func(x, y int) bool {
		return !open(x, y) && open(x-1, y) && open(x+1, y) && open(x, y-1) && open(x, y+1)
	}
	wet := func(x, y int) bool {
		return l.pool != poolNone && !open(x, y) && !open(x, y+1) && noise(float64(x)*0.23, float64(y)*0.31, 121) > -0.12
	}
	pool := func(x, y int) bool { // kein einzelnes Feld
		return wet(x, y) && (wet(x-1, y) || wet(x+1, y) || wet(x, y-1) || wet(x, y+1))
	}
	ground, wall, face, deep := l.floorMat(), l.wallMat(matRock), l.wallMat(matFace), l.poolMat()
	m.fill(func(x, y int) (Mat, float32) {
		v := sight(x, y)
		switch {
		case open(x, y) || column(x, y):
			return ground, v
		case pool(x, y):
			for d := 1; d <= 2 && v == 0; d++ { // man sieht darüber hinweg
				for _, q := range [][2]int{{0, -d}, {-d, 0}, {d, 0}, {0, d}} {
					if pool(x+q[0], y+q[1]) {
						v = max(v, sight(x+q[0], y+q[1]))
					}
				}
			}
			return deep, v
		case open(x, y+1):
			return face, v
		}
		return wall, v
	})
	m.each(func(x, y int) {
		if sight(x, y) == 0 {
			return
		}
		if column(x, y) {
			m.column(l, x, y)
			return
		}
		if pool(x, y) {
			if l.pool == poolLava && hash(x, y, 122) > 0.45 {
				m.Lamps = append(m.Lamps, Lamp{X: float64(x) + 0.5, Y: float64(y) + 0.5, R: 2.6, C: hx("#ff7028"), A: 0.75, Flicker: true, Halo: 0.10})
			}
			return
		}
		fx, fy := float64(x)+0.5, float64(y)+0.85
		put := func(p Prop) { p.X, p.Y = fx, fy; m.Props = append(m.Props, p) }
		light := func(r float64, c string, a float32, halo float32) {
			m.Lamps = append(m.Lamps, Lamp{X: fx, Y: fy - 0.4, R: r, C: hx(c), A: a, Flicker: true, Halo: halo})
		}
		dim := float32(0)
		switch at(x, y) {
		case game.CWall:
			if at(x, y+1) == game.CFloor {
				m.wallThing(l, x, y)
			}
		case game.CUp:
			put(Prop{Fig: "treppe_hinauf", Size: 1})
			light(2.0, "#a8c0ff", 0.55, 0)
		case game.CDown:
			put(Prop{Fig: "treppe_hinab", Size: 1})
		case game.CChest:
			put(Prop{Fig: "truhe", Size: 1.2})
			light(1.3, "#ffd070", 0.45, 0.10)
		case game.CAltar:
			put(Prop{Fig: "altar", Size: 1.25})
			light(2.8, "#ff7a50", 0.85, 0.15)
		case game.CBones:
			put(Prop{Fig: "knochen", V: (x*13 + y) % 6, Size: 1})
		case game.CShrine:
			if used(game.CShrine) {
				dim = 0.45
			} else {
				light(2.6, "#70d0ff", 0.95, 0.25)
			}
			put(Prop{Fig: "schrein", Size: 1.1, Dim: dim})
		case game.CRiddle:
			if used(game.CRiddle) {
				dim = 0.45
			} else {
				light(2.2, "#c0a0ff", 0.8, 0.2)
			}
			put(Prop{Fig: "raetsel", Size: 1.1, Dim: dim})
		case game.CPlinth:
			m.plinth(x, y, fx, fy)
		case game.CForge:
			if used(game.CForge) {
				dim = 0.45
			} else {
				light(3, "#ff8040", 1, 0.15)
			}
			put(Prop{Fig: "schmiede", Size: 1.15, Dim: dim})
		case game.CFloor:
			m.floorThing(l, x, y, !open(x, y-1), open(x-1, y) != open(x+1, y))
		}
	})
}

// hoardFigs: wie die Podeste der Schatzkammer gerade aussehen. Genommen ist
// eins leer, über den anderen sitzt der Käfig.
func hoardFigs(g *game.Game) func(x, y int) (fig string, open bool) {
	kinds, h := g.HoardKinds(), g.Hoard()
	return func(x, y int) (string, bool) {
		i := g.Plinth(x, y)
		switch {
		case !g.HoardDone():
			return "sockel_" + kinds[max(i, 0)], true
		case i == h.Took-1:
			return "sockel_leer", false
		}
		return "sockel_zu", false
	}
}

// plinth: Podest mit seinem Schatz in goldenem Licht.
func (m *Model) plinth(x, y int, fx, fy float64) {
	fig, open := "sockel_leer", false
	if m.hoard != nil {
		fig, open = m.hoard(x, y)
	}
	p := Prop{Fig: fig, X: fx, Y: fy, Size: 1.1}
	if open {
		m.Lamps = append(m.Lamps, Lamp{X: fx, Y: fy - 0.7, R: 2.0, C: hx("#ffd070"), A: 0.75, Flicker: true, Halo: 0.16})
	} else {
		p.Dim = 0.25
	}
	m.Props = append(m.Props, p)
}

func buildCrypt(g *game.Game, m *Model) {
	c := g.S.Crypt
	m.Key = fmt.Sprint("gruft:", g.S.ID, ":", c.Place, ":", c.Floor)
	l := digLook(g.VaultHere())
	m.Ambient = l.glow
	if g.InAbyss() {
		m.Ambient = m.Ambient.mix(hx("#402a48"), 0.5)
	}
	m.hoard = hoardFigs(g)
	m.vault(l, g.CryptAt, func(x, y int) float32 {
		switch {
		case x < 0 || y < 0 || x >= game.CryptW || y >= game.CryptH || !g.CryptSeen(x, y):
			return 0
		case !g.CryptVisible(x, y):
			return 0.42
		}
		return 1
	}, func(t game.CTile) bool {
		return t == game.CShrine && g.ShrineUsed() || t == game.CRiddle && g.RiddleDone() || t == game.CForge && g.ForgeUsed()
	})
	for _, b := range c.Mobs {
		if !g.CryptVisible(b.X, b.Y) {
			continue
		}
		a := Actor{Fig: b.Enemy, X: float64(b.X) + 0.5, Y: float64(b.Y) + 0.92, Size: 1.45, HP: -1, Boss: b.Boss || b.Lead != "", Left: b.X > c.Pos.X, Wind: b.Awake}
		if b.Boss {
			a.Size = 1.6
		}
		m.Actors = append(m.Actors, a)
		if e, ok := content.Get().Enemy(b.Enemy); ok {
			t := e.Name.S()
			if b.N > 1 {
				t = fmt.Sprintf("%d× %s", b.N, t)
			}
			m.Labels = append(m.Labels, Label{X: a.X, Y: a.Y + 0.25, Text: t, C: dangerRGB(g.Danger(g.MobLevel(b), b.Boss)), Small: true})
		}
	}
	m.Actors = append(m.Actors, Actor{ID: "held", Hero: true, Friend: true, Look: heroLook(&g.S.Hero), X: float64(c.Pos.X) + 0.5, Y: float64(c.Pos.Y) + 0.92, Size: 1.5, HP: -1})
	m.HeroLamp = []Lamp{{R: float64(max(g.CryptLight(), 2)) * 1.15, C: warm.mix(col{1, 1, 1}, 0.25), A: 1.1}}
}

// BuildDig: eine Ebene des Gruft-Baukastens, ganz ausgeleuchtet. Wen das
// Spiel wählt, vertritt ein Schatten.
func BuildDig(d adventure.DigView, w Window) *Model {
	m := newModel(w)
	m.Key = "bau:" + d.Key
	m.Ambient, m.Grid = hx("#b4acc4"), w.CH > 1
	at := func(x, y int) game.CTile {
		t := d.Level.At(x, y)
		if t == game.CDown && d.Last {
			t = game.CAltar
		}
		return t
	}
	m.vault(digLook(game.VaultCrypt), at, func(x, y int) float32 {
		if x < 0 || y < 0 || x >= game.CryptW || y >= game.CryptH {
			return 0
		}
		return 1
	}, func(game.CTile) bool { return false })
	actor := func(id, fig string, x, y, n int, size float64) {
		note := ""
		if fig == "" {
			fig, note, size = "schatten", "?", size*0.85
		} else if n > 1 {
			note = strconv.Itoa(n) + "×"
		}
		m.Actors = append(m.Actors, Actor{ID: id, Fig: fig, X: float64(x) + 0.5, Y: float64(y) + 0.92, Size: size, HP: -1, Boss: id == "herr"})
		if note != "" {
			m.Labels = append(m.Labels, Label{X: float64(x) + 0.5, Y: float64(y) + 1.15, Text: note, C: cGold, Small: true})
		}
	}
	for i, f := range d.Level.Foes {
		actor("g"+strconv.Itoa(i), d.Figs[i], f.X, f.Y, f.N, 1.4)
	}
	if p, ok := d.Level.Find(game.CDown); ok && d.Last {
		actor("herr", d.Lord, p.X, p.Y, 1, 1.6)
	}
	for _, p := range d.Mark {
		m.Tiles = append(m.Tiles, Tile{X: p.X, Y: p.Y, C: hx("#ffe49a").mul(1.6), A: 0.62, Warn: true})
	}
	return m
}

// ---------------------------------------------------------------- Ort

// buildingName: Schild am Haus.
func buildingName(kind string) string {
	if t, ok := content.Get().Towns.Buildings[kind]; ok {
		return t.S()
	}
	return ""
}

func buildTown(g *game.Game, m *Model) {
	t, p := g.S.Town, g.TownPlanNow()
	m.Key = fmt.Sprint("ort:", g.S.ID, ":", t.Place, ":", p.House)
	m.HeroGlow = true
	if p.House > 0 {
		m.room(g, p)
	} else {
		m.village(g, p)
	}
	m.townsfolk(g, p)
	m.Actors = append(m.Actors, Actor{ID: "held", Hero: true, Friend: true, Look: heroLook(&g.S.Hero), X: float64(t.X) + 0.5, Y: float64(t.Y) + 0.95, Size: 1.55, HP: -1})
	if m.Night && p.House == 0 {
		m.HeroLamp = []Lamp{{R: 4, C: warm, A: 0.75}}
	}
}

// yardFigs: was in einem Ort herumsteht.
var yardFigs = map[game.TTile]struct {
	fig  string
	size float64
}{
	game.OBoard: {"tafel", 1.2}, game.OWell: {"brunnen", 1.4}, game.OFence: {"zaun", 1}, game.OGarden: {"beet", 1},
	game.OStall: {"marktstand", 1}, game.OLamp: {"laterne", 1}, game.OHay: {"heu", 1}, game.OWood: {"holz", 1}, game.OCart: {"karren", 1},
}

func (m *Model) village(g *game.Game, p *game.TownPlan) {
	t := g.S.Town
	m.sky(g)
	frozen := g.FrozenPlace(t.Place)
	winter := m.Winter || frozen
	grass := seasonMat(world.Plain, g.Season(), biomeMat[world.Plain])
	if frozen {
		grass = seasonMat(world.Plain, game.Winter, grass)
	}
	road := Mat{C: hx("#9a8260"), Rough: 0.9, Kind: matRoad, Tex: "weg"}
	if winter {
		road.C = road.C.mix(hx("#e0e4ea"), 0.4)
	}
	plaza := road // Kopfsteinpflaster auf dem Markt
	plaza.C, plaza.Tex = hx("#8c8478"), "kopfstein"
	if winter {
		plaza.C = plaza.C.mix(hx("#e0e4ea"), 0.4)
	}
	inPlan := func(x, y int) bool { return x >= 0 && y >= 0 && x < p.W && y < p.H }
	roadAt := func(x, y int) bool { // die Straßen laufen über den Rand hinaus
		return p.At(min(max(x, 0), p.W-1), min(max(y, 0), p.H-1)) == game.ORoad
	}
	square := func(x, y int) bool { // mitten in einer breiten Fläche aus Weg
		n := 0
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				if inPlan(x+dx, y+dy) {
					switch p.At(x+dx, y+dy) {
					case game.ORoad, game.OWell, game.OStall, game.OBoard, game.OLamp:
						n++
					}
				}
			}
		}
		return n >= 20
	}
	m.fill(func(x, y int) (Mat, float32) {
		if roadAt(x, y) {
			if square(x, y) {
				return plaza, 1
			}
			return road, 1
		}
		if !inPlan(x, y) {
			return grass, 0.75
		}
		switch p.At(x, y) {
		case game.OWell, game.OStall:
			if square(x, y) {
				return plaza, 1
			}
			return road, 1
		case game.OPond:
			if winter {
				return arenaMat[game.TIce], 1
			}
			return biomeMat[world.Water], 1
		case game.OGarden:
			return Mat{C: hx("#5a4030"), Rough: 0.9}, 1
		}
		return grass, 1
	})
	for i, b := range p.Buildings {
		if m.board {
			m.boardHouse(b, i)
			continue
		}
		mid := float64(b.X) + float64(b.W)/2
		smoke, high := b.Kind != "tempel" && b.Kind != "turm", 2.2
		if q, ok := homePic(b.Kind, i); ok {
			if smoke = q.smoke > 0; smoke {
				high = q.smoke * min(q.wide, float64(b.W)-0.1)
			}
		}
		m.Props = append(m.Props, Prop{House: &House{Kind: b.Kind, W: b.W, Door: float64(b.Door.X) + 0.5 - mid, Front: true}, V: i,
			X: mid, Y: float64(b.Y) + 2.12, Size: 1, Smoke: smoke && !frozen, FireY: high})
		if !frozen {
			m.Lamps = append(m.Lamps, Lamp{X: float64(b.Door.X) + 0.5, Y: float64(b.Y+b.H) - 0.2, R: float64(b.W)*0.5 + 1.2, C: warm, A: 0.85 * (1.1 - lum(m.Ambient)), Flicker: true})
		}
		if n := buildingName(b.Kind); n != "" && b.Kind != "haus" {
			m.Labels = append(m.Labels, Label{X: float64(b.Door.X) + 0.5, Y: float64(b.Y) + 1.0, Text: n, C: cGold})
		}
	}
	tr := "laubbaum"
	switch {
	case winter:
		tr = "schneebaum"
	case g.Season() == game.Autumn:
		tr = "herbstbaum"
	}
	m.each(func(x, y int) {
		fx, fy, seed := float64(x)+0.5, float64(y)+0.85, (x*31+y*997)&0xffff
		if !inPlan(x, y) {
			if !roadAt(x, y) && hash(x, y, 77) > 0.72 {
				m.Props = append(m.Props, Prop{Fig: tr, V: seed % 6, X: fx, Y: fy, Size: 1.3 + 0.4*hash(x, y, 78), Sway: true})
			}
			return
		}
		tile := p.At(x, y)
		if q, ok := yardFigs[tile]; ok {
			pr := Prop{Fig: q.fig, X: fx, Y: fy, Size: q.size}
			if tile == game.OLamp && !frozen {
				m.Lamps = append(m.Lamps, Lamp{X: fx, Y: fy - 1.0, R: 3.4, C: warm, A: 0.9 * (1.1 - lum(m.Ambient)), Halo: 0.25 * (1.1 - lum(m.Ambient)), Flicker: true})
			}
			m.Props = append(m.Props, pr)
			return
		}
		switch tile {
		case game.OTree:
			m.Props = append(m.Props, Prop{Fig: tr, V: seed % 6, X: fx, Y: fy, Size: 1.35, Sway: true})
		case game.OPond:
			if hash(x, y, 80) > 0.6 && p.At(x, y-1) != game.OPond && !winter {
				m.Props = append(m.Props, Prop{Fig: "schilf", V: seed % 6, X: fx, Y: fy - 0.5, Size: 0.7, Sway: true})
			}
		case game.OGrass:
			if hash(x, y, 79) > 0.92 {
				m.Props = append(m.Props, Prop{Fig: "busch", V: seed % 6, X: fx, Y: fy, Size: 0.7, Sway: true})
			}
		}
	})
}

// roomFigs: Möbel einer Stube.
var roomFigs = map[game.TTile]string{
	game.ITable: "tisch", game.IBench: "bank", game.ICounter: "theke", game.IHearth: "kamin", game.IShelf: "regal", game.IBooks: "buecher",
	game.IBed: "bett", game.ILoom: "webstuhl", game.ISacks: "saecke", game.IRack: "waffen", game.ICandle: "kerzen", game.IBanner: "banner",
	game.IChest: "kiste", game.IKettle: "kessel", game.IAnvil: "amboss", game.IForge: "schmiede", game.IAltar: "altar", game.IBarrel: "fass",
}

// room: Stube von innen. Betten sind zwei Felder groß und stehen einmal da.
func (m *Model) room(g *game.Game, p *game.TownPlan) {
	m.Ambient = hx("#8a7a6c")
	if g.Night() {
		m.Ambient = hx("#5c5058")
	}
	l := roomLook(p.Kind, p.Place+p.House)
	ground, wall, face := l.floorMat(), l.wallMat(matRock), l.wallMat(matFace)
	face.Tall = true
	foot := face
	foot.Kind = matTall
	m.fill(func(x, y int) (Mat, float32) {
		inner := x > 0 && x < p.W-1                   // zwischen den Seitenwänden
		if y == -1 && x >= 0 && x < p.W && !m.board { // die Rückwand ist zwei Felder hoch
			if inner {
				return face, 1
			}
			return wall, 1
		}
		if x < 0 || y < 0 || x >= p.W || y >= p.H {
			return wall, 0
		}
		switch t := p.At(x, y); {
		case t == game.OWall && y == 0 && inner:
			return foot, 1
		case t == game.OWall:
			return wall, 1
		}
		return ground, 1
	})
	light := func(x, y, r float64, c string, a, halo float32) {
		m.Lamps = append(m.Lamps, Lamp{X: x, Y: y, R: r, C: hx(c), A: a, Halo: halo, Flicker: true})
	}
	for y := range p.H {
		for x := range p.W {
			t := p.At(x, y)
			fx, fy := float64(x)+0.5, float64(y)+0.88
			fig, ok := roomFigs[t]
			n := (x*7 + y*3) % 6 // Spielart, bei der Theke ihre Länge
			hang := t == game.IBanner && y == 1
			if back := p.At(x, y-1) == game.OWall && y == 1; back && t != game.OFloor {
				fy = float64(y) + 0.46 // steht an der Rückwand
			}
			if hang {
				fy = float64(y) - 0.28
			}
			switch t {
			case game.ODoor:
				light(fx, fy, 2.2, "#cfe0ff", 0.7*lum(m.Ambient), 0)
			case game.IHearth, game.IForge:
				light(fx, fy-0.3, 5, "#ff9a50", 1.0, 0.22)
			case game.ICandle:
				light(fx, fy-0.9, 3.2, "#ffc470", 0.8, 0.22)
			case game.IAltar:
				light(fx, fy-0.4, 3.4, "#ffe0a0", 0.9, 0.2)
			case game.IKettle:
				light(fx, fy-0.4, 2, "#80ffb0", 0.6, 0.12)
			case game.IBed:
				switch {
				case p.At(x-1, y) == game.IBed: // quer: das linke Feld malt beide
					ok = false
				case p.At(x+1, y) == game.IBed:
					fig = "bett_quer"
					fx += 0.5
				case p.At(x, y+1) == game.IBed: // längs: das untere Feld malt beide
					ok = false
				}
			case game.ICounter: // eine Theke aus einem Stück
				n = 0
				for p.At(x-1, y) != t && p.At(x+n, y) == t {
					n++
				}
				ok = n > 0
				fx += float64(n-1) / 2
			}
			if w := landSize[fig][0]; w > 1 && fig != "bett_quer" { // nicht in die Seitenwand
				switch {
				case p.At(x-1, y) == game.OWall:
					fx += (w - 1) / 2
				case p.At(x+1, y) == game.OWall:
					fx -= (w - 1) / 2
				}
			}
			if ok {
				m.Props = append(m.Props, Prop{Fig: fig, V: n, X: fx, Y: fy, Size: 1, Hang: hang})
			}
		}
	}
	m.rug(p)
	light(float64(p.W)/2, float64(p.H)/2, float64(p.W), "#ffcf98", 0.35, 0)
}

// rug: ein Teppich je Stube, das größte volle Rechteck seiner Felder.
func (m *Model) rug(p *game.TownPlan) {
	best, at := Rug{}, game.Point{}
	for y0 := range p.H {
		for x0 := range p.W {
			w := p.W - x0
			for y := y0; y < p.H && w > 0; y++ {
				n := 0
				for n < w && p.At(x0+n, y) == game.IRug {
					n++
				}
				if w = n; w*(y-y0+1) > best.W*best.H {
					best, at = Rug{W: w, H: y - y0 + 1}, game.Point{X: x0, Y: y0}
				}
			}
		}
	}
	if best.W == 0 {
		return
	}
	best.C = hx("#8a2c30")
	switch p.Kind {
	case "tempel":
		best.C = hx("#304a86")
	case "gildenhaus":
		best.C = hx("#2c6048")
	case "turm":
		best.C = hx("#5a2c80")
	}
	m.Rugs = append(m.Rugs, Prop{Rug: &best, X: float64(at.X), Y: float64(at.Y)})
}

// beastSize: so groß sind Tiere gegen einen Menschen.
var beastSize = map[string]float64{"huhn": 0.55, "katze": 0.6, "hund": 0.85, "schaf": 0.95}

// townsfolk: Leute mit Namen, Leute auf der Straße und Tiere.
func (m *Model) townsfolk(g *game.Game, p *game.TownPlan) {
	t := g.S.Town
	if g.FrozenPlace(t.Place) {
		return
	}
	for i, n := range p.NPCs {
		if g.NPCAt(p, n.X, n.Y) != i {
			continue
		}
		a := Actor{ID: "p" + strconv.Itoa(i), Fig: "p/" + n.Role, X: float64(n.X) + 0.5, Y: float64(n.Y) + 0.92, Size: 1.5, HP: -1, Friend: true, Bright: t.NPC == i, Left: n.X > t.X}
		m.Actors = append(m.Actors, a)
		c := cCalm
		if a.Bright {
			c = cGold
		}
		ro, _ := content.Get().Role(n.Role)
		m.Labels = append(m.Labels, Label{X: a.X, Y: a.Y + 0.27, Text: ro.Name.S(), C: c, Small: true})
	}
	for i, f := range p.Folk {
		q, ok := g.FolkSpot(p, i)
		if !ok {
			continue
		}
		a := Actor{ID: "v" + strconv.Itoa(i), Fig: f.Look, X: float64(q.X) + 0.5, Y: float64(q.Y) + 0.92, Size: 1.4, HP: -1, Friend: true, Bright: t.Folk == i+1, Left: q.X > t.X && t.Folk == i+1}
		if f.Beast {
			a.Fig, a.Size = "v/"+f.Look, beastSize[f.Look]
			if cutout(&a) == "" {
				continue // noch nicht gemalt
			}
		}
		m.Actors = append(m.Actors, a)
		if s := content.Get().Towns.Note(t.Note); a.Bright && s != "" { // spricht: der Satz steht über dem Kopf
			for i, l := range speech(s) {
				m.Labels = append(m.Labels, Label{X: a.X, Y: a.Y - 1.75*a.Size/1.4 - 0.42*float64(i), Text: l, C: cGold, Small: true})
			}
		}
	}
}

// speech: Satz in kurzen Zeilen, die unterste zuerst.
func speech(s string) []string {
	var out []string
	line := ""
	for _, w := range strings.Fields(s) {
		if line != "" && len([]rune(line))+len([]rune(w)) >= 30 {
			out = append(out, line)
			line = ""
		}
		line = strings.TrimSpace(line + " " + w)
	}
	out = append(out, line)
	slices.Reverse(out)
	return out
}

// ---------------------------------------------------------------- Kampf

func buildArena(g *game.Game, m *Model) {
	b := g.S.Battle
	first := game.Unit{} // Herbeigerufene kommen später dazu: nur wer von Anfang an da ist
	if len(b.Units) > 1 {
		first = b.Units[1]
	}
	m.Key = fmt.Sprint("kampf:", g.S.ID, ":", g.S.Pos, ":", first.Enemy, first.N, ":", b.Units[0].Init, first.Init, ":", b.Tally.StartHP, b.Tally.StartMP, b.Tally.StartSP)
	m.Grid = true
	tile := func(x, y int) game.Terrain {
		return game.Terrain(b.Cells[min(max(y, 0), game.ArenaH-1)*game.ArenaW+min(max(x, 0), game.ArenaW-1)])
	}
	dig := digLook(g.VaultHere())
	if g.InCrypt() {
		m.Ambient = hx("#a49cac").mix(dig.glow.mul(2.6), 0.35)
	} else {
		m.sky(g)
		m.Ambient = m.Ambient.mix(col{1, 1, 1}, 0.35) // Kampf bleibt auch nachts lesbar
	}
	m.fill(func(x, y int) (Mat, float32) {
		t := tile(x, y)
		switch t { // was darauf steht, ist ein Ding; der Boden läuft durch
		case game.TRock, game.TKeg, game.TFire:
			for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, 1}, {0, -1}} {
				if n := tile(x+d[0], y+d[1]); n != game.TRock && n != game.TKeg && n != game.TFire && n != game.TWater {
					t = n
					break
				}
			}
		}
		q, v := arenaMat[t], float32(1)
		if g.InCrypt() && (q.C == arenaMat[game.TFloor].C) {
			q = dig.floorMat()
		}
		if x < 0 || y < 0 || x >= game.ArenaW || y >= game.ArenaH {
			v = 0.6
		}
		return q, v
	})
	hero := game.Point{X: b.Units[0].X, Y: b.Units[0].Y}
	reach := g.RangedReach()
	target := b.Target > 0 && b.Target < len(b.Units) && b.Units[b.Target].Alive()
	for y := range game.ArenaH {
		for x := range game.ArenaW {
			fx, fy, seed := float64(x)+0.5, float64(y)+0.88, (x*31+y*997)&0xffff
			switch tile(x, y) {
			case game.TTree:
				m.Props = append(m.Props, Prop{Fig: map[bool]string{true: "schneebaum", false: "laubbaum"}[m.Winter], V: seed % 6, X: fx, Y: fy, Size: 1.15, Sway: true})
			case game.TRock:
				m.Props = append(m.Props, Prop{Fig: "fels", V: seed % 6, X: fx, Y: fy, Size: 1.15})
			case game.TFire:
				m.Props = append(m.Props, Prop{Fig: "stein", V: seed % 6, X: fx, Y: fy, Size: 0.2, Fire: 1.0})
				m.Lamps = append(m.Lamps, Lamp{X: fx, Y: fy - 0.4, R: 2.4, C: hx("#ff7a40"), A: 0.6, Flicker: true})
			case game.TKeg:
				m.Props = append(m.Props, Prop{Fig: "fass", X: fx, Y: fy, Size: 1})
			case game.TSpore:
				m.Props = append(m.Props, Prop{Fig: "pilze", V: seed % 6, X: fx, Y: fy, Size: 1})
			}
			p := game.Point{X: x, Y: y}
			if game.Dist(hero, p) <= reach && g.HeroSight(hero, p) { // Reichweite
				m.Tiles = append(m.Tiles, Tile{X: x, Y: y, C: hx("#a8c0ff"), A: 0.07})
			}
		}
	}
	if target {
		to := game.Point{X: b.Units[b.Target].X, Y: b.Units[b.Target].Y}
		c := hx("#ffe49a")
		if game.Dist(hero, to) > reach || !g.HeroSight(hero, to) {
			c = hx("#ff6a5a")
		}
		for _, p := range game.Line(hero, to) {
			if p != to && p != hero {
				m.Tiles = append(m.Tiles, Tile{X: p.X, Y: p.Y, C: c, A: 0.9, Kind: tileDot})
			}
		}
	}
	set := content.Get()
	for i, u := range b.Units {
		a := Actor{ID: "u" + strconv.Itoa(i), Fig: u.Enemy, X: float64(u.X) + 0.5, Y: float64(u.Y) + 0.93, Size: 1.38, Dead: !u.Alive()}
		if i == 0 {
			a.Hero, a.Friend, a.Look, a.Size, a.Dead = true, true, heroLook(&g.S.Hero), 1.45, false
			a.HP = float64(g.S.Hero.HP) / float64(max(1, g.S.Hero.MaxHP()))
		} else {
			e, _ := set.Enemy(u.Enemy)
			a.HP = float64(u.HP) / float64(max(1, game.EnemyOf(u).HP))
			a.Target, a.Boss = target && i == b.Target, e.Boss || len(u.Traits) > 0
			a.Frozen = u.Frozen > 0 || u.Cond[game.CondFreeze] > 0
			a.Wind = u.Wind
			a.Left = u.X > hero.X
			if u.Alive() && u.Wind {
				for _, p := range u.Area {
					m.Tiles = append(m.Tiles, Tile{X: p.X, Y: p.Y, C: hx("#e0382c"), A: 0.38, Warn: true})
				}
			}
		}
		m.Actors = append(m.Actors, a)
	}
	if p := g.S.Hero.Pal; b.Pal != nil && p != nil {
		a := Actor{ID: "pal", Fig: "c/" + p.Kind, X: float64(b.Pal.X) + 0.5, Y: float64(b.Pal.Y) + 0.93, Size: 1.38, Friend: true, HP: -1}
		if top := g.PalStats(*p).HP; top > 0 {
			a.HP = float64(p.HP) / float64(top)
		}
		m.Actors = append(m.Actors, a)
	}
	m.Seq = b.Seq
	who := func(by int) string {
		if by == game.ByPal {
			return "pal"
		}
		return "u" + strconv.Itoa(by)
	}
	mid := func(p game.Point) [2]float64 { return [2]float64{float64(p.X) + 0.5, float64(p.Y) + 0.93} }
	for _, a := range b.Acts {
		m.Acts = append(m.Acts, Act{By: who(a.By), From: mid(a.From), To: mid(a.To), Kind: a.Kind, Style: actStyle(a), Radius: a.Radius})
	}
	for _, f := range b.Fx {
		if f.Unit < 0 || f.Unit >= len(b.Units) {
			continue
		}
		u := b.Units[f.Unit]
		h := Hit{Who: "u" + strconv.Itoa(f.Unit), X: float64(u.X) + 0.5, Y: float64(u.Y) + 0.93, Kind: f.Kind, Act: f.Act - 1}
		switch f.Kind {
		case game.FxMiss:
			h.Text = i18n.T("daneben")
		case game.FxHeal:
			h.Text = "+" + strconv.Itoa(f.Dmg)
		default:
			h.Text = "−" + strconv.Itoa(f.Dmg)
		}
		m.Hits = append(m.Hits, h)
	}
}

// actStyle: Aussehen einer Aktion: Schule des Zaubers, sonst sein Element.
func actStyle(a game.Act) string {
	if a.Spell != "" {
		if sp, ok := content.Get().Spell(a.Spell); ok {
			if sp.School == "natur" && a.El == "poison" {
				return "gift"
			}
			if _, ok := styles[sp.School]; ok && (sp.School != "kniffe" || a.El == "") {
				return sp.School
			}
		}
	}
	switch a.El {
	case "fire":
		return "feuer"
	case "cold":
		return "eis"
	case "lightning":
		return "blitz"
	case "radiant":
		return "licht"
	case "necrotic":
		return "schatten"
	case "poison":
		return "gift"
	case "force", "wild":
		return "rune"
	case "sonic":
		return "klang"
	}
	return "stahl"
}
