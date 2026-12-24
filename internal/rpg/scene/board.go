package scene

import (
	"image"
	"math"
	"strconv"
	"time"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Zeichenansicht (mosaic.go): derselbe Stand wie auf der gemalten Bühne, aber
// jedes Feld ist ein Zeichen in zwei Farben auf dunklem Grund. Nichts gleitet
// oder schwankt, wer zieht, steht sofort auf dem nächsten Feld.

// NewBoard: leere Bühne für die Zeichenansicht.
func NewBoard() *Stage {
	s := NewStage()
	s.board = true
	return s
}

// Board: zeigt diese Bühne Zeichen?
func (s *Stage) Board() bool { return s.board }

// boardPlace: Siedlung, Ruine, Turm oder Schrein auf der Karte.
func (m *Model) boardPlace(k world.PlaceKind, x, y float64, seed int) {
	put := func(fig string, dx float64, v int) {
		m.Props = append(m.Props, Prop{Fig: fig, V: (seed + v) % 6, X: x + dx, Y: y, Size: 2})
	}
	switch k {
	case world.Ruin:
		put("ruine", 0, 0)
	case world.Tower:
		put("turm", 0, 0)
	case world.Shrine:
		put("schrein", 0, 0)
	case world.Town:
		put("haus", -1, 1)
		put("turm", 0, 0)
		put("haus", 1, 2)
	default:
		put("haus", 0, 0)
	}
}

// boardHouse: ein Gebäude als Dach über einer Mauer mit Tür und Fenstern,
// darauf ein Zeichen dafür, was es ist.
func (m *Model) boardHouse(b game.Building, n int) {
	type paintwork struct {
		roof, wall string
		sign       string
	}
	q, ok := map[string]paintwork{
		"taverne": {"#e8a020", "#988460", "fass"}, "schmiede": {"#d84420", "#b0c8c0", "amboss"}, "laden": {"#40a4b8", "#988460", "kiste"},
		"tempel": {"#ffffff", "#b0c8c0", "kerzen"}, "turm": {"#ac58d0", "#b0c8c0", "buecher"}, "gildenhaus": {"#2058c0", "#988460", "banner"},
	}[b.Kind]
	if !ok {
		q = []paintwork{{"#a84c30", "#988460", ""}, {"#988460", "#b0c8c0", ""}, {"#d0c048", "#988460", ""}, {"#a84c30", "#b0c8c0", ""}}[n%4]
	}
	front := b.Y + b.H - 1
	for y := b.Y; y < b.Y+b.H; y++ {
		for x := b.X; x < b.X+b.W; x++ {
			mat := Mat{Kind: matRoof, C: hx(q.roof), Shade: 1}
			if y == front {
				mat = Mat{Kind: matFace, Pat: patTimber, C: hx(q.wall), Shade: 1}
				if (x-b.X)%2 == 1 && x != b.Door.X && x < b.X+b.W-1 {
					mat.Tex = texWindow
				}
			}
			if i, j := x-m.RX, y-m.RY; i >= 0 && j >= 0 && i < m.RW && j < m.RH {
				m.Ground[j*m.RW+i] = mat
			}
		}
	}
	m.Props = append(m.Props, Prop{Fig: "tuer", X: float64(b.Door.X) + 0.5, Y: float64(b.Door.Y) + 0.9, Size: 2})
	if q.sign != "" {
		m.Props = append(m.Props, Prop{Fig: q.sign, X: float64(b.Door.X) + 0.5, Y: float64(front) - 0.1, Size: 2})
		m.Labels = append(m.Labels, Label{X: float64(b.X) + float64(b.W)/2, Y: float64(b.Y) + 0.3, Text: buildingName(b.Kind), C: cGold, Small: true})
	}
}

// texWindow: Mauer mit Fenster.
const texWindow = "fenster"

type boardKey struct {
	kind   string
	name   string
	v      int
	w, h   int
	c1, c2 inkID
	x, y   int
	near   uint8
}

// tile: fertiges Bild eines Zeichens, beim ersten Mal nebenher gemalt.
func (s *Stage) tile(k boardKey, rank int, now time.Time, fn func() *image.NRGBA) *image.NRGBA {
	p := s.lib.get(k, rank, now, func() (*image.NRGBA, float64, float64) { return fn(), 0, 0 })
	if p == nil {
		return nil
	}
	return p.img
}

// composeBoard: das ganze Bild in Zeichen.
func (s *Stage) composeBoard(v gfx.View, now time.Time) *gfx.Frame {
	m := s.m
	live := s.step(now, v.Motion)
	s.x, s.y = m.X0, m.Y0 // der Blick springt feldweise
	f := &frame{Frame: &gfx.Frame{Ambient: [3]float32{1, 1, 1}}, st: stamps(), W: v.W, H: v.H, motion: v.Motion, cell: v.CellW, t: now.Sub(s.t0).Seconds()}
	f.fw, f.fh = math.Round(float64(m.CW)*v.CellW), math.Round(float64(m.CH)*v.CellH)
	if float64(m.CW)*v.CellW != f.fw || float64(m.CH)*v.CellH != f.fh { // Klicks rechnen in Zeichen
		f.fw, f.fh = float64(m.CW)*v.CellW, float64(m.CH)*v.CellH
	}
	f.x, f.y = math.Round(s.x*f.fw), math.Round(s.y*f.fh)
	w, h := int(math.Ceil(f.fw)), int(math.Ceil(f.fh))
	white := col{1, 1, 1}
	f.base(f.st.white, f.W/2, f.H/2, f.W, f.H, 0, inkGround.col(), 1)

	x0, y0 := int(math.Floor(f.x/f.fw)), int(math.Floor(f.y/f.fh))
	x1, y1 := int(math.Floor((f.x+f.W-1)/f.fw)), int(math.Floor((f.y+f.H-1)/f.fh))
	put := func(img *image.NRGBA, x, y int, dx, dy float64, flip bool) {
		if img == nil {
			return
		}
		px, py := math.Floor(float64(x)*f.fw-f.x+dx), math.Floor(float64(y)*f.fh-f.y+dy)
		f.Base = append(f.Base, gfx.Op{Img: img, X: px + float64(w)/2, Y: py + float64(h)/2, W: float64(w), H: float64(h), A: 1, Tint: tint(white), Flip: flip})
	}
	at := func(x, y float64) [2]int { return [2]int{int(math.Floor(x)), int(math.Floor(y - 0.05))} }

	// was auf welchem Feld steht: das größte Ding, Figuren gehen vor
	props := map[[2]int]*Prop{}
	for i := range m.Props {
		p := &m.Props[i]
		if p.House != nil {
			continue
		}
		q := at(p.X, p.Y)
		if o := props[q]; o == nil || p.Size > o.Size {
			props[q] = p
		}
	}
	busy := map[[2]int]bool{}
	for _, p := range s.cast {
		if p.gone.IsZero() {
			busy[at(p.X, p.Y)] = true
		}
	}
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			sight := m.vis(x, y)
			if sight <= 0.01 {
				continue
			}
			mat, _ := m.at(x, y)
			dim := sight < 0.55
			q := [2]int{x, y}
			if mat.Kind == matPool || mat.Water {
				if !dim {
					bg := inkGround.col().mix(hx("#0a3a68"), 0.75)
					if mat.Kind == matPool && mat.Pat == poolLava {
						bg = inkGround.col().mix(hx("#7a1c08"), 0.8)
					}
					cx, cy := f.pos(float64(x)+0.5, float64(y)+0.5)
					f.base(f.st.white, cx, cy, f.fw+1, f.fh+1, 0, bg, 1)
				}
			}
			p := props[q]
			if busy[q] || p != nil && !mat.solid() && mat.Kind != matRoof {
				continue
			}
			put(s.groundTile(m, x, y, mat, dim, w, h, now), x, y, 0, 0, false)
		}
	}
	s.tiles(f)
	for q, p := range props {
		sight := m.vis(q[0], q[1])
		if sight <= 0.01 || busy[q] {
			continue
		}
		fig, n := p.Fig, p.V
		if p.Fire > 0 && fig != "feuerstelle" && fig != "fackel" {
			fig = "flamme"
		}
		dim, used := sight < 0.55, p.Dim > 0
		if mat, _ := m.at(q[0], q[1]); mat.solid() || mat.Kind == matRoof { // Zeichen auf der Mauer: Grund frei machen
			cx, cy := f.pos(float64(q[0])+0.5, float64(q[1])+0.5)
			f.base(f.st.white, cx, cy, f.fw, f.fh, 0, inkGround.col(), 1)
		}
		k := boardKey{kind: "ding", name: fig + "|" + landPic(fig, n), v: n, w: w, h: h, x: int(b2f(dim)) + 2*int(b2f(used))}
		put(s.tile(k, 2, now, func() *image.NRGBA {
			mo := thingMosaic(fig, n)
			c1, c2 := mo.c1, mo.c2
			if used {
				c1, c2 = inkBrown, inkDim
			}
			if dim {
				c1, c2 = inkDim, inkDim
			}
			return mo.draw(w, h, c1, c2, false)
		}), q[0], q[1], 0, 0, false)
	}
	for _, id := range s.sorted() {
		s.boardActor(f, s.cast[id], w, h, now, put)
	}
	for i := range s.acts {
		s.boardAct(f, &s.acts[i], now)
	}
	s.texts(f, now)
	if live || s.lib.waiting() {
		f.Next = 30 * time.Millisecond
	}
	return f.Frame
}

// boardActor: eine Figur auf ihrem Feld, mit Balken und Klammern.
func (s *Stage) boardActor(f *frame, p *player, w, h int, now time.Time, put func(*image.NRGBA, int, int, float64, float64, bool)) {
	if p.alpha(now, f.motion) < 0.5 || f.out((p.X)*f.fw-f.x, p.Y*f.fh-f.y, f.fh*2) {
		return
	}
	x, y := int(math.Floor(p.X)), int(math.Floor(p.Y-0.05))
	if !p.Hero && !p.Friend && s.m.vis(x, y) < 0.5 {
		return
	}
	hit := false
	if d := now.Sub(p.struck); f.motion > 0 && d >= 0 && d < 160*time.Millisecond {
		hit = true
	}
	fell := p.Dead && !now.Before(p.fallAt())
	state := 0
	switch {
	case fell:
		state = 1
	case hit:
		state = 2
	case p.Frozen:
		state = 3
	}
	// ein Ausfall um ein Viertelfeld zeigt, wer zuschlägt
	var dx, dy float64
	for i := range s.acts {
		a := &s.acts[i]
		if a.By != p.ID || p.ID == "" || now.Before(a.at) || now.After(a.hit.Add(90*time.Millisecond)) || f.motion == 0 {
			continue
		}
		ex, ey := a.To[0]-p.X, a.To[1]-p.Y
		if d := math.Hypot(ex, ey); d > 0.01 {
			dx, dy = math.Round(ex/d*f.fw*0.25), math.Round(ey/d*f.fh*0.25)
			if math.Abs(ex) > 0.3 {
				p.flip = ex < 0
			}
		}
	}
	cx, cy := f.pos(float64(x)+0.5, float64(y)+0.5)
	if p.Hero {
		f.base(f.st.white, cx+dx, cy+dy, f.fw, f.fh, 0, inkDim.col(), 0.75)
	}
	a := p.Actor
	name := cutout(&a)
	k := boardKey{kind: "figur", name: a.Fig + "|" + name, w: w, h: h, x: state}
	if a.Look != nil && name == "" {
		k.name = "held|" + StillSpec{Look: a.Look}.Key()
	}
	put(s.tile(k, 0, now, func() *image.NRGBA {
		mo := actorMosaic(&a)
		c1, c2 := mo.c1, mo.c2
		switch state {
		case 1:
			c1, c2 = inkDim, inkRust
		case 2:
			c1, c2 = inkWhite, inkRed
		case 3:
			c1, c2 = inkIce, inkSky
		}
		return mo.draw(w, h, c1, c2, false)
	}), x, y, dx, dy, p.flip)
	if fell {
		return
	}
	corners := func(c inkID) {
		l, t := math.Round(f.fw*0.22), max(2, math.Round(f.fh/mosH))
		for _, sx := range []float64{-1, 1} {
			for _, sy := range []float64{-1, 1} {
				ex, ey := cx+sx*(f.fw-t)/2, cy+sy*(f.fh-t)/2
				f.glow(f.st.white, ex-sx*(l-t)/2, ey, l, t, 0, c.col(), 1, false)
				f.glow(f.st.white, ex, ey-sy*(l-t)/2, t, l, 0, c.col(), 1, false)
			}
		}
	}
	switch {
	case p.Target:
		corners(inkYellow)
	case p.Boss:
		corners(inkRed)
	case p.Bright:
		corners(inkAmber)
	}
	if p.Wind { // holt aus oder jagt: Ausrufezeichen
		f.Texts = append(f.Texts, gfx.SceneText{X: cx + f.fw*0.36, Y: cy - f.fh*0.32, S: "!", Size: 1.1, C: hitColor["hurt"], A: 1})
	}
	if p.HP >= 0 {
		bw, bh := math.Round(f.fw*0.86), max(3, math.Round(f.fh*0.07))
		by, c := cy-f.fh/2+bh, inkRed
		if p.Friend {
			c = inkGreen
		}
		q := min(max(p.hp, 0), 1)
		f.glow(f.st.white, cx, by, bw+2, bh+2, 0, col{}, 0.8, false)
		f.glow(f.st.white, cx-bw*(1-q)/2, by, bw*q, bh, 0, c.col(), 1, false)
	}
}

// boardAct: Geschosse und Flächen eines Zuges, ebenfalls in Zeichen.
func (s *Stage) boardAct(f *frame, a *playing, now time.Time) {
	if now.Before(a.at) || f.motion == 0 {
		return
	}
	c := styleOf(a.Style).main
	fly := now.Sub(a.at).Seconds() / max(a.hit.Sub(a.at).Seconds(), 0.001)
	after := now.Sub(a.hit).Seconds() / max(a.end.Sub(a.hit).Seconds(), 0.001)
	square := func(x, y float64, k float64, al float32) {
		px, py := f.pos(math.Floor(x)+0.5, math.Floor(y-0.05)+0.5)
		f.glow(f.st.white, px, py, f.fw*k, f.fh*k, 0, c, al, false)
	}
	switch a.Kind {
	case "melee", "push", "leap":
	case "shot", "throw", "bolt", "drain", "chain":
		if fly < 1 {
			n := max(math.Abs(a.To[0]-a.From[0]), math.Abs(a.To[1]-a.From[1]), 1)
			for i := range 3 { // drei Felder Spur
				q := math.Floor(fly*n)/n - float64(i)/n
				if q <= 0 {
					continue
				}
				x, y := a.From[0]+(a.To[0]-a.From[0])*q, a.From[1]+(a.To[1]-a.From[1])*q
				square(x, y, 0.42-0.12*float64(i), 1-0.25*float32(i))
			}
		}
	}
	if after >= 0 && after < 0.45 {
		r := a.Radius
		al := float32(0.55 * (1 - after/0.45))
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				square(a.To[0]+float64(dx), a.To[1]+float64(dy), 0.92, al)
			}
		}
	}
}

// ---------------------------------------------------------------- Boden

// groundTile: Boden oder Mauer eines Feldes.
func (s *Stage) groundTile(m *Model, x, y int, q Mat, dim bool, w, h int, now time.Time) *image.NRGBA {
	k := boardKey{kind: "boden", w: w, h: h, v: int(q.Kind), x: ((x % 4) + 4) % 4, y: ((y % 4) + 4) % 4}
	k.name = strconv.Itoa(int(q.Pat))
	solid := q.solid() || q.Kind == matRoof
	switch {
	case solid:
		for i, d := range [][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}} { // offene Seiten bekommen eine Kante
			n, _ := m.at(x+d[0], y+d[1])
			if !(n.solid() || n.Kind == matRoof) || q.Kind == matRoof && n.Kind != matRoof {
				k.near |= 1 << i
			}
		}
		if k.near == 0 && q.Kind == matRock { // mitten im Fels
			near := false
			for _, d := range [][2]int{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
				n, _ := m.at(x+d[0], y+d[1])
				near = near || !n.solid()
			}
			if !near {
				return nil
			}
		}
		k.c1 = wallInk(q.C)
		k.c2 = inkDim
		if q.Tex == texWindow {
			k.name, k.c2 = k.name+"f", inkYellow
		}
	case q.Water || q.Kind == matPool:
		k.name, k.c1, k.c2 = "wasser", inkBlue, inkSky
		if q.Kind == matPool && q.Pat == poolLava {
			k.c1, k.c2 = inkRed, inkAmber
		} else if q.Kind == matPool && q.Pat != poolLava && q.C.g > q.C.b {
			k.c1, k.c2 = inkMoss, inkGreen
		}
	case q.Kind == matRoad:
		k.name, k.c1, k.c2 = "weg", inkBrown, inkDim
	case q.Kind == matSlab:
		k.name, k.c1, k.c2 = "platte", inkDim, inkDim
	case q.Grass:
		c := q.Blades
		k.name, k.c1, k.c2 = "gras", inkFor(c.mul(0.745/max(c.r, c.g, c.b, 0.05)), inkGround), inkMoss
		if k.c1 == inkGreen {
			k.c1 = inkMoss
		}
	default:
		k.name, k.c1, k.c2 = "sand", inkFor(q.C.mul(0.745/max(q.C.r, q.C.g, q.C.b, 0.05)), inkGround), inkBrown
		if k.c1 == inkWhite {
			k.c1 = inkGrey
		}
	}
	if !solid { // verstreute Halme und Steine: genug Spielarten, damit nichts als Muster auffällt
		k.x, k.y = int(hash(x, y, 141)*24), 0
	}
	if dim {
		k.c1, k.c2 = inkDim, inkDim
		if k.name == "wasser" { // aus der Erinnerung nur einzelne Wellen
			if k.near = 1; k.x%3 > 0 {
				return nil
			}
		}
	}
	return s.tile(k, 1, now, func() *image.NRGBA {
		mo := groundMosaic(k, q)
		return mo.draw(w, h, k.c1, k.c2, true)
	})
}

// groundMosaic zeichnet das Muster.
func groundMosaic(k boardKey, q Mat) mosaic {
	var m mosaic
	set := func(x, y int, v uint8) {
		if x >= 0 && y >= 0 && x < mosW && y < mosH {
			m.px[y][x] = v
		}
	}
	r := func(i int) float64 { return hash(k.x, i, 151) }
	switch k.name {
	case "wasser":
		for i := range 3 - 2*int(k.near) {
			ox, oy := int(r(i)*10), 3+i*8+int(r(i+5)*4)
			for j, d := range []int{1, 0, 0, 1, 2, 2, 1} {
				set((ox+j)%mosW, oy+d, uint8(1+int(b2f(r(i+9) > 0.6))))
			}
		}
		return m
	case "gras":
		if r(0) < 0.25 {
			return m
		}
		for i := range 1 + int(r(1)*3) {
			ox, oy := 2+int(r(i*3+2)*11), 7+int(r(i*3+3)*15)
			for j := range 2 + int(r(i+20)*2) {
				set(ox, oy-j, 1)
			}
			set(ox-1, oy-3, 1)
			set(ox+2, oy, uint8(1+int(b2f(r(i+30) > 0.5))))
			set(ox+2, oy-1, uint8(1+int(b2f(r(i+30) > 0.5))))
			set(ox+3, oy-2, 1)
		}
		return m
	case "weg":
		for i := range 7 {
			ox, oy := int(r(i*2+1)*15), int(r(i*2+2)*23)
			v := uint8(1 + int(b2f(i > 2)))
			set(ox, oy, v)
			set(ox+1, oy, v)
		}
		return m
	case "platte":
		if r(0) < 0.5 {
			set(3+int(r(1)*10), 5+int(r(2)*14), 1)
		}
		set(7, 12, 1)
		set(8, 12, 1)
		return m
	case "sand":
		for i := range 2 + int(r(0)*4) {
			set(int(r(i*2+1)*16), int(r(i*2+2)*24), uint8(1+i%2))
		}
		return m
	}
	// Mauer oder Dach: das Muster läuft über die Felder weiter
	for y := range mosH {
		for x := range mosW {
			wx, wy := k.x*mosW+x, k.y*mosH+y
			v := uint8(1)
			switch {
			case q.Kind == matRoof: // Schindeln
				row := wy / 4
				if wy%4 == 3 || (wx+row%2*4)%8 == 0 {
					v = 0
				}
			case q.Pat == patTimber || q.Pat == patPanel:
				if wx%8 == 7 || y == 11 && q.Pat == patPanel {
					v = 0
				}
				if y < 2 {
					v = 1
				}
			case q.Pat == patCliff || q.Pat == patRubble || q.Pat == patSkull:
				_, e := stones(float64(wx)/7, float64(wy)/7, 5)
				if e < 0.13 {
					v = 0
				}
			case q.Pat == patBlocks:
				row := wy / 12
				if wy%12 == 11 || (wx+row%2*8)%16 == 0 {
					v = 0
				}
			default:
				row := wy / 6
				if wy%6 == 5 || (wx+row%2*4)%8 == 0 {
					v = 0
				}
			}
			if q.Tex == texWindow && x >= 4 && x < 12 && y >= 7 && y < 17 { // Fenster
				v = 2
				if x == 4 || x == 11 || y == 7 || y == 16 || x == 7 || y == 12 {
					v = 0
				}
			}
			m.px[y][x] = v
		}
	}
	for y := range mosH { // Kanten zur offenen Seite, davor ein Punkt Abstand
		for x := range mosW {
			for i, d := range []int{y, mosW - 1 - x, mosH - 1 - y, x} {
				if k.near&(1<<i) != 0 {
					switch d {
					case 0:
						m.px[y][x] = 0
					case 1:
						m.px[y][x] = 1
					}
				}
			}
		}
	}
	return m
}
