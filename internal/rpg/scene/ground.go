package scene

import "math"

// Mat: Bodenart eines Feldes.
type Mat struct {
	C      col
	Water  bool
	Rough  float32 // Körnung
	Shade  float32 // Licht der Hänge, 1 = normal
	Blades col     // Halme (Rough 0: keine)
	Grass  bool
	Kind   uint8  // matOpen …
	Tex    string // gemalte Kachel (floor.go)
	Pat    uint8  // Bauweise (style.go), Farben C und Blades
	Top    col    // Mauerkrone
	Tall   bool   // Rückwand einer Stube, zwei Felder hoch
}

// solid: Mauer oder Fels.
func (m Mat) solid() bool { return m.Kind == matRock || m.Kind == matFace || m.Kind == matTall }

// ground malt cols × rows Felder mit T Punkten je Feld ab Weltfeld (x0, y0).
// Arten gehen unregelmäßig ineinander über, Ufer bekommen Sand und Schaum.
func (c *Canvas) ground(x0, y0, T int, mat func(x, y int) Mat, phase float64) {
	cols, rows := c.W/T+3, c.H/T+3
	ms := make([]Mat, cols*rows)
	for y := range rows {
		for x := range cols {
			ms[y*cols+x] = mat(x0+x-1, y0+y-1)
		}
	}
	fs := make([]*floor, len(ms))
	for i, m := range ms {
		fs[i] = floorTex(m.Tex, T)
	}
	shore := floorTex("flach", T)
	idx := func(x, y int) int { return min(max(y, 0), rows-1)*cols + min(max(x, 0), cols-1) }
	at := func(x, y int) Mat { return ms[idx(x, y)] }
	ft := float64(T)
	for py := range c.H {
		for px := range c.W {
			wx, wy := float64(px)/ft+float64(x0), float64(py)/ft+float64(y0)
			ux := wx + 0.30*noise(wx*1.6, wy*1.6, 1) + 0.12*noise(wx*4.3, wy*4.3, 2)
			uy := wy + 0.30*noise(wx*1.6, wy*1.6, 3) + 0.12*noise(wx*4.3, wy*4.3, 4)
			gx, gy := ux-0.5-float64(x0)+1, uy-0.5-float64(y0)+1
			ix, iy := int(math.Floor(gx)), int(math.Floor(gy))
			u, v := gx-float64(ix), gy-float64(iy)
			sm := func(t float64) float64 { t = min(max((t-0.22)/0.56, 0), 1); return t * t * (3 - 2*t) }
			su, sv := sm(u), sm(v)
			var land, wet, blade, look, seen col
			var last, sea *floor
			var tw, lw, ww, rough, shade, grass, depth float64
			for k := range 4 {
				m := at(ix+k%2, iy+k/2)
				a, b := 1-su, 1-sv
				la, lb := 1-u, 1-v
				if k%2 == 1 {
					a, la = su, u
				}
				if k/2 == 1 {
					b, lb = sv, v
				}
				f := a * b
				if m.Water {
					if q := fs[idx(ix+k%2, iy+k/2)]; q != nil && f > 0.004 {
						sea = q
					}
					ww += f + 1e-6
					wet = wet.add(m.C.mul(float32(f + 1e-6)))
					depth += la * lb
				} else {
					lw += f + 1e-6
					land = land.add(m.C.mul(float32(f + 1e-6)))
					blade = blade.add(m.Blades.mul(float32(f + 1e-6)))
					if q := fs[idx(ix+k%2, iy+k/2)]; q != nil && f > 0.004 {
						if q != last {
							last, seen = q, q.at(wx, wy)
						}
						look = look.add(seen.mul(float32(f)))
						tw += f
					}
					rough += f * float64(m.Rough)
					if m.Grass {
						grass += f
					}
				}
				shade += f * float64(m.Shade)
			}
			n1 := noise(wx*3.1, wy*3.1, 7)
			n2 := noise(wx*11, wy*11, 8)
			n3 := noise(wx*23, wy*23, 9)
			w := depth + 0.10*n1 + 0.05*n2
			var out col
			if ww > 1e-5 && w > 0.5 {
				out = wet.mul(1 / float32(ww))
				d := float32(min((w-0.5)*2, 1))
				if sea != nil { // gemalte Wellen, zum Ufer hin klares Wasser
					look := sea.sea(wx, wy)
					if shore != nil {
						look = shore.sea(wx, wy).mix(look, d)
					}
					out = look.over(out)
				}
				out = out.mix(hx("#7fc4c0"), 0.45*(1-d)*(1-d))
				// Wellen
				r := math.Sin((wy*5.2+0.9*noise(wx*1.3, wy*2.2, 11))*math.Pi + phase)
				if sea == nil && r > 0.86 && n2 > -0.1 {
					out = out.mix(col{0.85, 0.95, 1}, float32(r-0.86)*1.5)
				}
				if w < 0.555 {
					out = out.mix(col{0.93, 0.97, 0.98}, float32(1-(w-0.5)/0.055)*0.75)
				}
			} else {
				if lw > 1e-5 {
					out = land.mul(1 / float32(lw))
				} else {
					out = wet.mul(1 / float32(max(ww, 1e-5)))
				}
				painted := float32(0)
				if tw > 0 {
					painted = float32(min(tw/lw, 1))
					out = out.mix(look.mul(1/float32(tw)).over(out), painted)
				}
				f := 1 + (1-0.7*painted)*float32(rough)*(0.16*float32(n1)+0.13*float32(n2)+0.10*float32(n3))
				out = out.mul(f)
				if grass > 0.4 {
					// Halme: feine senkrechte Striche in zwei Tönen
					h := noise(wx*44, wy*13, 21) + 0.5*noise(wx*90, wy*30, 22)
					b := blade.mul(1 / float32(max(lw, 1e-5)))
					if painted > 0.5 { // Gras und Halme sind schon gemalt
						h = 0
					}
					if h > 0.25 {
						out = out.mix(b, float32(min(h-0.25, 0.6))*0.7)
					} else if h < -0.35 {
						out = out.mul(0.86)
					}
					// Flecken: Moos, trockenes Gras, blanke Erde
					e := noise(wx*0.9, wy*0.9, 23) + 0.4*noise(wx*3.7, wy*3.7, 24)
					if e > 0.55 {
						out = out.mix(hx("#7a6a48"), float32(min((e-0.55)*1.6, 0.45)))
					}
				}
				if ww > 1e-5 && w > 0.28 { // nasser Rand
					out = out.mix(hx("#c9b27c"), float32(min((w-0.28)/0.14, 1))*0.7)
				}
			}
			c.px[py*c.W+px] = out.grey(0.24).mul(float32(shade) * 0.84)
		}
	}
}
