package scene

import (
	"image"
	"image/color"
	"math"
	"sort"
	"strconv"
	"time"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/rpg/figure"
)

// maxTile: feiner wird nicht gemalt, sondern vergrößert (sehr dichte
// Bildschirme).
const maxTile = 84

// frame sammelt die Zeichenbefehle eines Bildes.
type frame struct {
	*gfx.Frame
	st     *stampSet
	fw, fh float64 // Feld in Bildpunkten
	x, y   float64 // Blick in Bildpunkten
	W, H   float64
	t      float64 // Sekunden seit Beginn
	motion int
	cell   float64 // Breite eines Zeichens
	lights []gfx.Op
	fading bool // Sicht blendet noch um
	magic  []spark
	dim    col // Tageslicht
}

func (f *frame) pos(x, y float64) (float64, float64) { return x*f.fw - f.x, y*f.fh - f.y }

func tint(c col) [3]float32 { return [3]float32{c.r, c.g, c.b} }

func (f *frame) out(x, y, r float64) bool { return x+r < 0 || y+r < 0 || x-r > f.W || y-r > f.H }

// base, glow: Stempel img an (x, y) in Bildpunkten.
func (f *frame) base(img *image.NRGBA, x, y, w, h, rot float64, c col, a float32) {
	if a <= 0.004 || f.out(x, y, max(w, h)) {
		return
	}
	f.Base = append(f.Base, gfx.Op{Img: img, X: x, Y: y, W: w, H: h, Rot: rot, A: min(a, 1), Tint: tint(c)})
}

func (f *frame) glow(img *image.NRGBA, x, y, w, h, rot float64, c col, a float32, add bool) {
	if a <= 0.004 || f.out(x, y, max(w, h)) {
		return
	}
	f.Glow = append(f.Glow, gfx.Op{Img: img, X: x, Y: y, W: w, H: h, Rot: rot, A: min(a, 1), Tint: tint(c), Add: add})
}

// light: Lichtquelle mit Radius r (Bildpunkte).
func (f *frame) light(x, y, r float64, c col, a float32) {
	if a <= 0.004 || f.out(x, y, r) {
		return
	}
	f.lights = append(f.lights, gfx.Op{Img: f.st.lamp, X: x, Y: y, W: 2 * r, H: 2 * r, A: 1, Tint: tint(c.mul(a)), Add: true})
}

// drawn: ein Bild der Bühne mit Fußpunkt, nach y sortiert.
type drawn struct {
	y  float64
	op gfx.Op
}

// Compose: Bild zum Zeitpunkt now.
func (s *Stage) Compose(v gfx.View, now time.Time) *gfx.Frame {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.m
	if m == nil {
		return nil
	}
	if s.board {
		return s.composeBoard(v, now)
	}
	live := s.step(now, v.Motion)
	f := &frame{Frame: &gfx.Frame{}, st: stamps(), W: v.W, H: v.H, motion: v.Motion, cell: v.CellW, t: now.Sub(s.t0).Seconds()}
	f.dim = m.Ambient
	f.fw, f.fh = float64(m.CW)*v.CellW, float64(m.CH)*v.CellH
	f.x, f.y = math.Round(s.x*f.fw), math.Round(s.y*f.fh)
	if v.Motion == 0 {
		f.t = 0
	} else {
		f.magic = s.sparksNow(now)
	}
	if v.Motion > 1 { // feste Kacheln wandern mit, nichts verzerrt
		dx, dy := s.shake(now)
		f.x, f.y = f.x+math.Round(dx*f.fw), f.y+math.Round(dy*f.fh)
	}
	T := min(int(f.fh+0.5), maxTile)
	s.ground(f, T, now)
	s.rugs(f, T, now)
	s.tiles(f)
	if m.Outdoor && v.Motion > 1 {
		f.clouds(m)
	}
	s.bodies(f, T, now)
	s.effects(f, now)
	s.lighting(f)
	s.weather(f)
	s.texts(f, now)
	show := s.herald(f, now)
	f.Lights = append(f.Lights, f.lights...)
	switch {
	case live || f.fading || show:
		f.Next = 16 * time.Millisecond
	case v.Motion > 1:
		f.Next = 45 * time.Millisecond // Feuer, Wasser, Wetter
	}
	return f.Frame
}

// ground: Bodenkacheln. Ist eine neue noch nicht fertig, bleibt die alte.
func (s *Stage) ground(f *frame, T int, now time.Time) {
	m := s.m
	x0, y0 := int(math.Floor(f.x/f.fw/chunkN)), int(math.Floor(f.y/f.fh/chunkN))
	x1, y1 := int(math.Floor((f.x+f.W)/f.fw/chunkN)), int(math.Floor((f.y+f.H)/f.fh/chunkN))
	for cy := y0; cy <= y1; cy++ {
		for cx := x0; cx <= x1; cx++ {
			k := &chunkKey{x: cx * chunkN, y: cy * chunkN, t: T}
			full := true
			for j := range chunkN + 2 {
				for i := range chunkN + 2 {
					q, ok := m.at(k.x+i-1, k.y+j-1)
					full = full && ok
					k.m[j*(chunkN+2)+i] = q
				}
			}
			w := chunkAt{m.Key, cx, cy}
			var p *pic
			if full {
				p = s.lib.get(*k, 0, now, k.paint)
			}
			if p == nil {
				p = s.last[w]
			} else {
				s.last[w] = p
			}
			px0, py0 := math.Round(float64(k.x)*f.fw-f.x), math.Round(float64(k.y)*f.fh-f.y)
			px1, py1 := math.Round(float64(k.x+chunkN)*f.fw-f.x), math.Round(float64(k.y+chunkN)*f.fh-f.y)
			if p != nil {
				f.Base = append(f.Base, gfx.Op{Img: p.img, X: (px0 + px1) / 2, Y: (py0 + py1) / 2, W: px1 - px0 + 1, H: py1 - py0 + 1, A: 1, Tint: [3]float32{1, 1, 1}})
				continue
			}
			for j := range chunkN { // noch nichts da: einfarbige Felder
				for i := range chunkN {
					q := k.m[(j+1)*(chunkN+2)+i+1]
					x, y := f.pos(float64(k.x+i)+0.5, float64(k.y+j)+0.5)
					f.base(f.st.white, x, y, f.fw+1, f.fh+1, 0, q.C.grey(0.24).mul(q.Shade*0.8), 1)
				}
			}
		}
	}
	if m.Grid {
		for x := math.Ceil(f.x / f.fw); x*f.fw < f.x+f.W; x++ {
			f.base(f.st.white, math.Round(x*f.fw-f.x)+0.5, f.H/2, 1, f.H, 0, col{}, 0.16)
		}
		for y := math.Ceil(f.y / f.fh); y*f.fh < f.y+f.H; y++ {
			f.base(f.st.white, f.W/2, math.Round(y*f.fh-f.y)+0.5, f.W, 1, 0, col{}, 0.16)
		}
	}
	if f.motion > 1 { // Glitzern auf dem Wasser
		for y := int(f.y / f.fh); y <= int((f.y+f.H)/f.fh); y++ {
			for x := int(f.x / f.fw); x <= int((f.x+f.W)/f.fw); x++ {
				q, _ := m.at(x, y)
				if !q.Water || m.vis(x, y) < 0.3 {
					continue
				}
				for i := range 2 {
					ph := hash(x, y, 90+i)*6.28 + f.t*(0.7+0.6*hash(x, y, 92+i))
					a := math.Sin(ph)
					if a <= 0.1 {
						continue
					}
					px, py := f.pos(float64(x)+hash(x, y, 94+i)+0.10*math.Sin(f.t*0.5+ph), float64(y)+hash(x, y, 96+i))
					f.base(f.st.soft, px, py, f.fw*0.55, f.fh*0.07, 0, col{0.8, 0.92, 1}, float32(a*0.35))
				}
			}
		}
	}
}

// rugs: Teppiche, unter allem, was steht und geht.
func (s *Stage) rugs(f *frame, T int, now time.Time) {
	for _, p := range s.m.Rugs {
		r := *p.Rug
		pc := s.lib.get(figKey{fig: "teppich:" + s.m.Key, v: r.W*100 + r.H, px: T}, 1, now, func() (*image.NRGBA, float64, float64) { return paintRug(r, T), 0, 0 })
		if pc == nil {
			continue
		}
		x, y := f.pos(p.X+float64(r.W)/2, p.Y+float64(r.H)/2)
		k, b := f.fh/float64(T), pc.img.Bounds()
		w, h := float64(b.Dx())*k, float64(b.Dy())*k
		f.base(f.st.white, x, y+f.fh*0.02, w+2, h+2, 0, col{0.02, 0.02, 0.04}, 0.35)
		f.base(pc.img, x, y, w, h, 0, col{1, 1, 1}, 1)
	}
}

func (s *Stage) tiles(f *frame) {
	pulse := float32(0.85)
	if f.motion > 0 {
		pulse = float32(0.8 + 0.2*math.Sin(f.t*5))
	}
	for _, t := range s.m.Tiles {
		x, y := f.pos(float64(t.X)+0.5, float64(t.Y)+0.5)
		a := t.A
		if t.Warn {
			a *= pulse
		}
		switch t.Kind {
		case tileFill:
			f.base(f.st.white, x, y, f.fw-2, f.fh-2, 0, t.C, a)
			if t.Warn { // Rand, damit das Feld auch ohne Farbe auffällt
				for _, q := range [][4]float64{{0, -0.5, 1, 0}, {0, 0.5, 1, 0}, {-0.5, 0, 0, 1}, {0.5, 0, 0, 1}} {
					f.base(f.st.white, x+q[0]*(f.fw-4), y+q[1]*(f.fh-4), q[2]*(f.fw-2)+2, q[3]*(f.fh-2)+2, 0, t.C.mix(col{1, 1, 1}, 0.4), a*1.3)
				}
			}
		case tileDot:
			f.base(f.st.disc, x, y, f.fh*0.14, f.fh*0.14, 0, t.C, a)
		case tileTrack:
			f.base(f.st.track, x, y, f.fh*0.55, f.fh*0.55, 0.4, t.C, a)
		}
	}
}

func (f *frame) clouds(m *Model) {
	if m.Night {
		return
	}
	for i := range 5 {
		w := f.fh * (7 + 4*hash(i, 1, 100))
		span := f.W + 2*w
		x := math.Mod(hash(i, 2, 100)*span+f.t*f.fh*0.22-f.x+span*64, span) - w
		y := math.Mod(hash(i, 3, 100)*(f.H+w)-f.y+(f.H+w)*64, f.H+w) - w/2
		f.base(f.st.soft, x, y, w*1.8, w, 0, col{}, 0.20)
	}
}

// foot: Bild p mit dem Fuß auf (x, y), Feldgröße unit, geneigt um rot.
func (f *frame) foot(p *pic, x, y, k float64, flip bool, rot float64, a float32, c col) gfx.Op {
	b := p.img.Bounds()
	w, h := float64(b.Dx())*k, float64(b.Dy())*k
	dx, dy := float64(b.Dx())/2*k-p.x*k, h/2-p.y*k
	if flip {
		dx = -dx
	}
	if rot != 0 {
		sn, cs := math.Sincos(rot)
		dx, dy = dx*cs-dy*sn, dx*sn+dy*cs
	}
	return gfx.Op{Img: p.img, X: x + dx, Y: y + dy, W: w, H: h, Rot: rot, A: a, Tint: tint(c), Flip: flip}
}

func (s *Stage) bodies(f *frame, T int, now time.Time) {
	m := s.m
	var ds []drawn
	var hx0, hy0 float64 = -99, -99
	for _, id := range s.sorted() {
		if p := s.cast[id]; p.Hero {
			hx0, hy0 = p.x, p.y
		}
	}
	wind := 0.0
	if f.motion > 1 && m.Outdoor {
		wind = 0.010
		if m.Weather == "sturm" {
			wind = 0.028
		}
	}
	for i := range m.Props {
		p := &m.Props[i]
		x, y := f.pos(p.X, p.Y)
		if f.out(x, y, f.fh*(2+p.Size*2)) || p.House != nil && f.out(x, y, f.fh*7) {
			continue
		}
		unit := float64(T)
		var pc *pic
		if h := p.House; h != nil {
			hh, v := *h, p.V
			get := func(px, rank int) *pic {
				q, ok := homePic(h.Kind, v)
				return s.lib.get(figKey{fig: "haus:" + q.pic + h.Kind, look: string(rune('a' + h.W)), v: v, px: px, pos: int(h.Door*4) + int(b2f(h.Front))*1000}, rank, now, func() (*image.NRGBA, float64, float64) {
					if ok && hh.Front {
						return paintedHouse(q, hh, float64(px))
					}
					return paintPic(figure.Building(hh.Kind, hh.W, hh.Door, hh.Front, v, float64(px)))
				})
			}
			if pc = get(T, 5); pc == nil && T > houseDraft && !s.lib.inner { // erst grob, dann fein
				pc, unit = get(houseDraft, 2), houseDraft
			}
		} else {
			q := max(8, int(float64(T)*p.Size/6+0.5)*6)
			fig, v := p.Fig, p.V
			name := landPic(fig, v)
			pc = s.lib.get(figKey{fig: "ding:" + name + fig, v: v, px: q}, 3, now, func() (*image.NRGBA, float64, float64) {
				if name != "" {
					return paintedThing(name, fig, v, float64(q))
				}
				t, ok := figure.Thing(fig, v, float64(q))
				if !ok {
					t, _ = figure.Thing("fels", v, float64(q))
				}
				return paintPic(t)
			})
			unit = float64(q) / p.Size
		}
		if pc == nil {
			continue
		}
		k := f.fh / unit
		a := float32(1)
		if f.motion > 0 && !pc.born.IsZero() {
			a = float32(min(now.Sub(pc.born).Seconds()/0.25, 1))
		}
		w := float64(pc.img.Bounds().Dx()) * k
		op := f.foot(pc, x, y, k, false, 0, 1, col{})
		switch q := pc.ground(); {
		case p.Hang: // Schatten auf der Wand dahinter
			f.base(pc.img, op.X+f.fh*0.05, op.Y+f.fh*0.05, op.W, op.H, 0, col{}, 0.45*a)
		case p.House == nil && !p.Sway && q != nil:
			f.base(q.img, op.X+q.x*k, op.Y+q.y*k, q.w*k, q.h*k, 0, col{0.02, 0.02, 0.05}, 0.80*a)
		case p.House == nil:
			f.base(f.st.soft, x+f.fh*0.10*p.Size, y, w*1.15, w*0.42, 0, col{0.02, 0.02, 0.05}, 0.75*a)
		default:
			f.base(f.st.soft, x+f.fh*0.25, y+f.fh*0.35, w*1.10, f.fh*1.5, 0, col{0.02, 0.02, 0.05}, 0.6*a)
		}
		rot := 0.0
		if p.Sway {
			rot = wind * (math.Sin(f.t*1.3+p.X*0.7+p.Y*0.4) + 0.4*math.Sin(f.t*3.1+p.X*2))
			// ein Baum vor dem Helden lässt ihn durchscheinen
			if d := p.Y - hy0; d > 0 && d < 1.9 && math.Abs(p.X-hx0) < 0.75 {
				a *= 0.45
			}
		}
		if p.Fade {
			a *= 0.16
		}
		c := col{1, 1, 1}
		if p.Dim > 0 {
			c = c.mul(1 - p.Dim)
		}
		ds = append(ds, drawn{y, f.foot(pc, x, y, k, false, rot, a, c)})
		if p.Fire > 0 {
			f.flame(x, y-p.FireY*f.fh, p.Fire*f.fh, int(p.X*7+p.Y*13))
		}
		if p.Smoke && f.motion > 1 {
			for i := range 5 {
				q := math.Mod(f.t*0.16+float64(i)/5+hash(int(p.X), int(p.Y), 101), 1)
				f.glow(f.st.smoke, x+f.fh*(0.25*math.Sin(q*4+float64(i))+q*0.9), y-p.FireY*f.fh-q*f.fh*2.2, f.fh*(0.35+q*0.9), f.fh*(0.35+q*0.9), q*2, col{0.55, 0.55, 0.58}.mul(lum(m.Ambient)), float32(0.34*math.Sin(q*math.Pi)), false)
			}
		}
	}
	for _, id := range s.sorted() {
		p := s.cast[id]
		a := p.alpha(now, f.motion)
		if a <= 0 {
			continue
		}
		if !p.Hero && !p.Friend {
			a *= min(1, s.seenAt(p.x, p.y)*1.6)
		}
		ds = append(ds, s.actor(f, p, T, a, now)...)
	}
	sort.SliceStable(ds, func(i, j int) bool { return ds[i].y < ds[j].y })
	for _, d := range ds {
		f.Base = append(f.Base, d.op)
	}
}

// houseDraft: Bildpunkte je Feld, in denen ein Haus vorab gemalt wird.
const houseDraft = 22

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func lum(c col) float32 { return min(c.r*0.3+c.g*0.59+c.b*0.11, 1) }

func (s *Stage) seenAt(x, y float64) float32 {
	i, j := int(math.Floor(x)), int(math.Floor(y-0.05))
	if v, ok := s.vis[[2]int{i, j}]; ok {
		return v
	}
	return s.m.vis(i, j)
}

// actor: eine Figur samt Schatten, Ring und Balken.
func (s *Stage) actor(f *frame, p *player, T int, a float32, now time.Time) []drawn {
	x, y := f.pos(p.x, p.y)
	if f.out(x, y, f.fh*3) {
		return nil
	}
	unit := float64(T) * p.Size
	pose, rank := 0, 1
	if p.Hero {
		rank = -1
	}
	if p.walk > 0 {
		pose = 1 + int(p.walk*walkPoses)%walkPoses
	}
	// Ausfallschritt zum Ziel und Zurückzucken beim Treffer
	move := rest
	for i := range s.acts {
		c := &s.acts[i]
		if c.By != p.ID || p.ID == "" || now.Before(c.at) {
			continue
		}
		q := now.Sub(c.at).Seconds() / max(c.end.Sub(c.at).Seconds(), 0.01)
		dx, dy := c.To[0]-p.x, c.To[1]-p.y
		if d := math.Hypot(dx, dy); d > 0.01 {
			hit := c.hit.Sub(c.at).Seconds() / max(c.end.Sub(c.at).Seconds(), 0.01)
			if f.motion > 0 {
				move = move.add(strike(c.Kind, q, min(max(hit, 0.1), 0.8), dx/d, dy/d))
			}
			if math.Abs(dx) > 0.3 {
				p.flip = dx < 0
			}
		}
		if q < 0.75 {
			pose = strikePose
		}
	}
	hurt := now.Sub(p.struck).Seconds()
	flash := float32(0)
	if hurt >= 0 && hurt < 0.28 && f.motion > 0 {
		flash = float32(1 - hurt/0.28)
	}
	if f.motion > 0 && !p.struck.IsZero() {
		r := reel(now.Sub(p.struck), p.kx, p.ky)
		if p.kx != 0 && (p.kx < 0) == p.flip { // von hinten getroffen: nach vorn
			r.rot = -r.rot
		}
		move = move.add(r)
	}
	x, y = x+move.dx*f.fw, y+move.dy*f.fh
	cut := cutout(&p.Actor) // gemalte Figur: eine Haltung, Bewegung durch Neigen und Hüpfen
	lean, hop := move.rot, 0.0
	if cut != "" {
		if pose != strikePose && pose != 0 && f.motion > 0 {
			q := p.walk * 2 * math.Pi
			lean += 0.045*math.Sin(q) + 0.03
			hop = math.Abs(math.Sin(q)) * f.fh * p.Size * 0.05
		}
		pose = 0
	}
	pc := s.figure(&p.Actor, unit, pose, rank, now)
	if cut != "" {
		// kein Vorrat an Haltungen nötig
	} else if pc == nil && pose != 0 {
		pc = s.figure(&p.Actor, unit, 0, rank, now)
	} else if pose == 0 && f.motion > 0 && (p.Hero || s.m.Plane == "kampf") { // Schlag schon einmal malen
		if s.m.Plane == "kampf" {
			s.figure(&p.Actor, unit, strikePose, 6, now)
		} else {
			for i := 1; i <= walkPoses; i++ {
				s.figure(&p.Actor, unit, i, 4+i, now)
			}
		}
	}
	r := f.fh * 0.5 * max(p.Size/1.5, 0.6)
	f.base(f.st.soft, x, y-r*0.05, r*2.2, r*0.9, 0, col{0.02, 0.02, 0.05}, 0.85*a)
	if p.Target && !p.Dead {
		f.base(f.st.target, x, y-r*0.05, r*2.5, r*1.25, 0, hx("#ffcf5a"), 0.95*a)
	}
	if p.Boss && !p.Dead {
		f.base(f.st.ring, x, y-r*0.05, r*3, r*1.4, 0, hx("#d8483c"), 0.75*a)
	}
	if p.Hero && s.m.HeroGlow {
		f.base(f.st.soft, x, y-f.fh*0.4, f.fh*2.4, f.fh*2.0, 0, hx("#ffe6a0"), 0.20)
		f.base(f.st.ring, x, y-r*0.05, r*2.0, r*0.9, 0, hx("#ffdf90"), 0.65)
	}
	if p.Bright {
		f.base(f.st.ring, x, y-r*0.05, r*2.2, r*1.0, 0, hx("#ffcf5a"), 0.9)
	}
	h := f.fh * p.Size
	var out []drawn
	if pc != nil {
		k := f.fh * p.Size / pc.px
		c := col{1, 1, 1}
		if p.Frozen {
			c = col{0.62, 0.86, 1.15}
		}
		rot := lean
		if p.flip {
			rot = -rot
		}
		if p.Dead {
			d := now.Sub(p.fallAt())
			c = c.mul(1 - 0.35*float32(min(fall(d), 1)))    // Fell und Stahl verlieren ihr Licht
			if b := pc.img.Bounds(); b.Dx()*10 > b.Dy()*9 { // Vierbeiner brechen zusammen
				q := fall(d) / (math.Pi / 2)
				move.sx, move.sy, rot = 1+0.10*q, 1-0.52*q, 0.14*q
			} else { // nach hinten, weg vom Schlag; der Körper bleibt auf seinem Feld
				rot = -fall(d)
				x += h * 0.30 * math.Sin(-rot) * map[bool]float64{true: -1, false: 1}[p.flip]
			}
			if p.flip {
				rot = -rot
			}
		}
		op := f.foot(pc, x, y-hop, k, p.flip, rot, a, c)
		if move.sx != 1 || move.sy != 1 { // strecken und stauchen, der Fuß bleibt stehen
			op.X, op.Y = x+(op.X-x)*move.sx, y-hop+(op.Y-y+hop)*move.sy
			op.W, op.H = op.W*move.sx, op.H*move.sy
		}
		if f.motion > 1 && pose == 0 && hop == 0 && lean == 0 { // Atem
			g := 1 + 0.010*math.Sin(f.t*2.2+float64(len(p.Fig))+p.X)
			op.Y -= op.H * (g - 1) / 2
			op.H *= g
		}
		out = append(out, drawn{y + 0.5, op})
		if p.Look != nil && !p.Dead { // besondere Stücke werfen Licht
			if r, g, b, sh := figure.Shine(*p.Look); sh > 0 {
				c, sx := col{r, g, b}, x-h*0.20
				if p.flip {
					sx = x + h*0.20
				}
				if f.motion > 1 {
					sh *= float32(0.85 + 0.15*math.Sin(f.t*2.4))
				}
				f.glow(f.st.halo, sx, y-h*0.66, h*1.0, h*1.3, 0, c, sh, true)
				f.light(x, y-h*0.4, f.fh*2.2, c, sh*0.9*a)
			}
		}
		h = float64(pc.img.Bounds().Dy()) * k * min(1, pc.y/float64(pc.img.Bounds().Dy()))
		if c, k := lit(f.magic, p.x, p.y); k > 0.02 && !p.Dead {
			o := op
			o.Add, o.A, o.Tint = true, 0.75*k*a, tint(c)
			out = append(out, drawn{y + 0.55, o})
		}
		if p.Dead && f.motion > 0 {
			f.dust(x, y, h, now.Sub(p.fallAt())-fallTime, p.flip, int(p.X*7+p.Y*13))
		}
		if flash > 0 {
			o := op
			o.Add, o.A = true, flash*0.8*a
			out = append(out, drawn{y + 0.6, o})
		}
	}
	if p.HP >= 0 && !p.Dead {
		w, b := f.fw*0.78, max(3, f.fh*0.085)
		by := y - h - b*1.6
		by = max(by, b*1.2)
		c := hx("#c23a3a")
		if p.Friend {
			c = hx("#5aa84c")
		}
		f.glow(f.st.white, x, by, w+2, b+2, 0, hx("#0c0a10"), 0.9, false)
		f.glow(f.st.white, x, by, w, b, 0, hx("#3a2226"), 1, false)
		q := min(max(p.hp, 0), 1)
		f.glow(f.st.white, x-w*(1-q)/2, by, w*q, b, 0, c, 1, false)
		f.glow(f.st.white, x-w*(1-q)/2, by-b*0.25, w*q, b*0.35, 0, c.mix(col{1, 1, 1}, 0.45), 0.7, false)
	}
	if p.Wind { // holt aus
		g := float32(0.55)
		if f.motion > 0 {
			g = float32(0.55 + 0.35*math.Sin(f.t*7))
		}
		f.glow(f.st.halo, x, y-h*0.5, h*1.5, h*1.5, 0, hx("#ff5030"), g*0.6, true)
	}
	return out
}

// dust: Staub, wenn eine Figur aufschlägt, t danach.
func (f *frame) dust(x, y, h float64, t time.Duration, right bool, seed int) {
	q := t.Seconds() / 0.55
	if q <= 0 || q >= 1 {
		return
	}
	side := -1.0
	if right {
		side = 1
	}
	for i := range 9 {
		d := (hash(seed, i, 151) - 0.2) * h * 1.1
		w := h * (0.16 + 0.30*q) * (0.6 + 0.7*hash(seed, i, 152))
		f.glow(f.st.smoke, x+side*d*(0.8+0.4*q), y-h*0.05-q*h*0.16*hash(seed, i, 153), w, w*0.7, float64(i)+q, hx("#a08a6c").mul(max(lum(f.dim), 0.55)), float32((1-q)*0.75), false)
	}
}

// flame: lodernde Flamme der Höhe h mit Schein.
func (f *frame) flame(x, y, h float64, seed int) {
	i := 0
	if f.motion > 1 {
		i = int(f.t*16+float64(((seed*5)%flameN+flameN)%flameN)) % flameN
	} else {
		i = ((seed*5)%flameN + flameN) % flameN
	}
	f.glow(f.st.halo, x, y-h*0.35, h*2.2, h*2.0, 0, hx("#ff7a28"), 0.28, true)
	f.glow(f.st.flame[i], x, y-h*0.45, h*0.85, h, 0, col{1, 1, 1}, 1, false)
	if f.motion > 1 { // Funken
		for k := range 3 {
			q := math.Mod(f.t*(0.5+0.2*float64(k))+hash(seed, k, 102), 1)
			f.glow(f.st.disc, x+h*0.35*math.Sin(q*5+float64(k)*2), y-h*(0.4+q*1.1), h*0.05, h*0.05, 0, hx("#ffb050"), float32(1-q), true)
		}
	}
}

func (s *Stage) lighting(f *frame) {
	m := s.m
	f.Ambient = tint(m.Ambient)
	for i, l := range m.Lamps {
		x, y := f.pos(l.X, l.Y)
		a := l.A
		if l.Flicker && f.motion > 1 {
			a *= float32(0.93 + 0.05*math.Sin(f.t*9+float64(i)*2) + 0.03*math.Sin(f.t*23+float64(i)*5))
		}
		a *= min(1, 0.25+s.seenAt(l.X, l.Y))
		f.light(x, y, l.R*f.fh, l.C, a)
		if l.Halo > 0 {
			f.glow(f.st.halo, x, y, f.fh*2.2, f.fh*2.2, 0, l.C, l.Halo*a, true)
		}
	}
	// der Held trägt sein Licht mit sich
	for _, id := range s.sorted() {
		if p := s.cast[id]; p.Hero {
			for _, l := range m.HeroLamp {
				x, y := f.pos(p.x, p.y-0.5)
				a := l.A
				if f.motion > 1 {
					a *= float32(0.95 + 0.04*math.Sin(f.t*8) + 0.02*math.Sin(f.t*19))
				}
				f.light(x, y, l.R*f.fh, l.C, a)
			}
		}
	}
	// Sicht: unbekannt ist dunkel, Bekanntes außer Sicht gedämpft; weich
	// zwischen den Feldern und in der Zeit
	img := image.NewNRGBA(image.Rect(0, 0, m.RW, m.RH))
	fresh := make(map[[2]int]float32, len(m.Vis))
	step := float32(1)
	if f.motion > 0 {
		step = 0.22
	}
	for y := range m.RH {
		for x := range m.RW {
			k := [2]int{x + m.RX, y + m.RY}
			to := m.Vis[y*m.RW+x]
			q, ok := s.vis[k]
			if !ok {
				q = to
			}
			if q += (to - q) * step; math.Abs(float64(q-to)) < 0.01 {
				q = to
			} else {
				f.fading = true
			}
			fresh[k] = q
			b := uint8(q*255 + 0.5)
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = b, b, b, 255
		}
	}
	s.vis = fresh
	x, y := f.pos(float64(m.RX)+float64(m.RW)/2, float64(m.RY)+float64(m.RH)/2)
	f.Mask = &gfx.Op{Img: img, X: x, Y: y, W: float64(m.RW) * f.fw, H: float64(m.RH) * f.fh, A: 1, Tint: [3]float32{1, 1, 1}}
}

func (s *Stage) weather(f *frame) {
	m := s.m
	if !m.Outdoor {
		return
	}
	area := f.W * f.H / (f.fh * f.fh)
	switch m.Weather {
	case "regen", "sturm":
		n, storm := int(min(area*0.5, 150)), m.Weather == "sturm"
		if storm {
			n = int(min(area*0.9, 260))
		}
		sz := f.fh
		for i := range n {
			h1, h2, h3 := hash(i, 1, 110), hash(i, 2, 110), hash(i, 3, 110)
			if m.Winter {
				sp := 0.10 + 0.08*h3
				if storm {
					sp *= 2.2
				}
				y := math.Mod(h2+f.t*sp, 1) * f.H
				x := math.Mod(h1+0.03*math.Sin(f.t*0.9+h3*9)+f.t*0.02*(1+3*b2f(storm))+1, 1) * f.W
				d := sz * (0.05 + 0.07*h3)
				f.glow(f.st.soft, x, y, d*2, d*2, 0, col{1, 1, 1}, 0.85, false)
				continue
			}
			sp := 1.5 + 0.8*h3
			y := math.Mod(h2+f.t*sp, 1)*(f.H+sz) - sz/2
			x := math.Mod(h1-f.t*0.12*sp+8, 1) * f.W
			rot := math.Pi/2 + 0.16
			if storm {
				rot += 0.2
			}
			f.glow(f.st.streak, x, y, sz*(0.4+0.3*h3), max(1.2, sz*0.028), rot, hx("#b8c8dc"), 0.42, false)
		}
		if !m.Winter && f.motion > 1 { // Tropfen am Boden
			for i := range n / 3 {
				q := math.Mod(f.t*1.7+hash(i, 4, 110), 1)
				k := int(f.t*1.7 + hash(i, 4, 110))
				f.base(f.st.ring, hash(i, k, 111)*f.W, hash(i, k, 112)*f.H, sz*0.35*q, sz*0.16*q, 0, hx("#c8d8e8"), float32(0.5*(1-q)))
			}
		}
		if storm && !m.Winter && f.motion > 1 { // fernes Wetterleuchten, weich, nie grell
			if q := math.Mod(f.t, 11); q < 0.5 {
				a := float32(math.Sin(q/0.5*math.Pi)) * 0.28
				f.Lights = append(f.Lights, gfx.Op{Img: f.st.white, X: f.W / 2, Y: f.H / 2, W: f.W, H: f.H, A: 1, Tint: tint(col{0.7, 0.8, 1}.mul(a)), Add: true})
			}
		}
	case "nebel":
		for i := range 9 {
			w := f.fh * (6 + 5*hash(i, 5, 110))
			span := f.W + w*2
			x := math.Mod(hash(i, 6, 110)*span+f.t*f.fh*(0.10+0.12*hash(i, 7, 110)), span) - w
			f.glow(f.st.smoke, x, hash(i, 8, 110)*f.H, w*2, w, 0, col{0.72, 0.75, 0.80}.mul(0.4+0.6*lum(m.Ambient)), 0.30, false)
		}
	}
}

var hitColor = map[string]color.RGBA{"hit": {255, 214, 94, 255}, "hurt": {255, 110, 100, 255}, "heal": {130, 230, 130, 255}, "miss": {200, 206, 222, 255}}

func (s *Stage) texts(f *frame, now time.Time) {
	m := s.m
	for _, l := range m.Labels {
		x, y := f.pos(l.X, l.Y)
		if f.out(x, y, f.fh) {
			continue
		}
		sz := 1.0
		if l.Small {
			sz = 0.85
		}
		f.Texts = append(f.Texts, gfx.SceneText{X: x, Y: y, S: l.Text, Size: sz, C: l.C, A: 1, Plate: true})
	}
	for _, g := range m.Signs { // Wegweiser am Rand
		x, y := f.pos(g.X, g.Y)
		edge := f.fh * 0.45
		if x > edge && y > edge && x < f.W-edge && y < f.H-edge {
			f.Texts = append(f.Texts, gfx.SceneText{X: x, Y: y - f.fh*1.5, S: g.Mark, Size: 1.3, C: g.C, A: 1, Plate: true})
			continue
		}
		cx, cy := f.W/2, f.H/2
		dx, dy := x-cx, y-cy
		q := 1.0
		if dx != 0 {
			q = min(q, (cx-f.fh*0.9)/math.Abs(dx))
		}
		if dy != 0 {
			q = min(q, (cy-f.fh*0.5)/math.Abs(dy))
		}
		arrow := []string{"→", "↘", "↓", "↙", "←", "↖", "↑", "↗"}[(int(math.Round(math.Atan2(dy, dx)/(math.Pi/4)))+8)%8]
		f.Texts = append(f.Texts, gfx.SceneText{X: cx + dx*q, Y: cy + dy*q, S: g.Mark + " " + arrow + " " + strconv.Itoa(g.Dist), Size: 1, C: g.C, A: 1, Plate: true})
	}
	for i, h := range s.hits {
		q := now.Sub(h.at).Seconds() / hitTime.Seconds()
		if q < 0 {
			continue
		}
		x, y := h.X, h.Y
		if p := s.cast[h.Who]; p != nil {
			x, y = p.x, p.y
		}
		px, py := f.pos(x, y)
		sz := 1.45 + 0.5*math.Max(0, 1-q*7)
		a := float32(min((1-q)*2.5, 1))
		f.Texts = append(f.Texts, gfx.SceneText{X: px + f.fw*0.18*float64(i%3-1), Y: max(py-f.fh*(1.2+0.8*(1-math.Pow(1-q, 3))), f.fh*0.3), S: h.Text, Size: sz, C: hitColor[h.Kind], A: a})
	}
}
