package scene

import (
	"math"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/paint"
)

// Bauweisen: jede Stube und jede Gruft hat ihren eigenen Boden und ihre
// eigene Mauer. Ein Muster beschreibt die Fugen, die Farbe kommt dazu. Gibt
// es eine gemalte Kachel boden/<tile>, ersetzt sie das Muster.

const (
	patSlab = iota
	patChecker
	patCobble
	patParquet
	patHex
	patEarth
	patBoards
	patBrick // ab hier Mauern
	patBlocks
	patRubble
	patTimber
	patPanel
	patRedBrick
	patCliff // gewachsener Fels
	patSkull // Schädel und Knochen
)

var patTile = [...]string{patSlab: "gruftboden", patChecker: "marmor", patCobble: "kopfstein", patParquet: "parkett", patHex: "sechseck",
	patEarth: "lehm", patBoards: "dielen", patBrick: "gruftwand", patBlocks: "quader", patRubble: "bruchstein", patTimber: "fachwerk",
	patPanel: "taefelung", patRedBrick: "ziegel", patCliff: "felswand", patSkull: "schaedelwand"}

// look: Bauweise eines Raums.
type look struct {
	floor, wall uint8
	fa, fb      col // Boden: zwei Töne
	wa, wb      col // Mauer: zwei Töne
	top         col // Mauerkrone
	glow        col // Umgebungslicht der Gruft
	pool        uint8
	pa          col    // Farbe von Wasser oder Lava
	art         string // Vorsilbe gemalter Kacheln
}

// roomLooks: je Hausart; Wohnhäuser haben mehrere.
var roomLooks = map[string][]look{
	"taverne":    {{floor: patBoards, wall: patTimber, fa: hx("#7a4c28"), fb: hx("#94622f"), wa: hx("#d8bc88"), wb: hx("#4a2c18"), top: hx("#3a2416")}},
	"schmiede":   {{floor: patCobble, wall: patRubble, fa: hx("#58524e"), fb: hx("#6e625a"), wa: hx("#5c5450"), wb: hx("#3c3634"), top: hx("#2a2624")}},
	"laden":      {{floor: patBoards, wall: patPanel, fa: hx("#b08a54"), fb: hx("#c49e66"), wa: hx("#3f6a60"), wb: hx("#2a4a44"), top: hx("#2c3e38")}},
	"tempel":     {{floor: patChecker, wall: patBlocks, fa: hx("#d4cebe"), fb: hx("#7c8ca4"), wa: hx("#ccc6b8"), wb: hx("#a8a498"), top: hx("#8a867e")}},
	"turm":       {{floor: patHex, wall: patBlocks, fa: hx("#4c4474"), fb: hx("#64549a"), wa: hx("#5a5078"), wb: hx("#453c60"), top: hx("#2e2844")}},
	"gildenhaus": {{floor: patParquet, wall: patPanel, fa: hx("#8c5a30"), fb: hx("#a87440"), wa: hx("#6e2c2c"), wb: hx("#481c1e"), top: hx("#3a1e1c")}},
	"haus": {
		{floor: patBoards, wall: patTimber, fa: hx("#94744a"), fb: hx("#a8865a"), wa: hx("#e0d4b4"), wb: hx("#5c402a"), top: hx("#4a3422")},
		{floor: patEarth, wall: patRubble, fa: hx("#86664a"), fb: hx("#987658"), wa: hx("#a89a84"), wb: hx("#84785e"), top: hx("#5c5244")},
		{floor: patParquet, wall: patRedBrick, fa: hx("#8a6242"), fb: hx("#a0754e"), wa: hx("#a4553c"), wb: hx("#84422e"), top: hx("#54301f")},
		{floor: patBoards, wall: patPanel, fa: hx("#6a4a34"), fb: hx("#7c583e"), wa: hx("#a07c4c"), wb: hx("#7c5c34"), top: hx("#4a3620")},
		{floor: patChecker, wall: patTimber, fa: hx("#b8aa8c"), fb: hx("#8a4c34"), wa: hx("#b8c4a4"), wb: hx("#4c3a28"), top: hx("#3e3022")},
	},
}

// roomLook: Bauweise der Stube; v unterscheidet Wohnhäuser.
func roomLook(kind string, v int) look {
	l := roomLooks[kind]
	if len(l) == 0 {
		l = roomLooks["haus"]
	}
	return l[((v%len(l))+len(l))%len(l)]
}

// digLooks: Bauweise je Art der Gruft (game/vaults.go). Gibt es die gemalten
// Kacheln boden/<art>_boden und boden/<art>_wand, liefern sie die Zeichnung.
var digLooks = map[string]look{
	game.VaultCrypt:  {floor: patSlab, wall: patBrick, fa: hx("#6c6678"), fb: hx("#7c7064"), wa: hx("#8a7f94"), wb: hx("#7c8468"), top: hx("#6a6278"), glow: hx("#34344e")},
	game.VaultCave:   {floor: patEarth, wall: patCliff, fa: hx("#7a6a58"), fb: hx("#5c564c"), wa: hx("#86745e"), wb: hx("#5a5046"), top: hx("#4c4238"), glow: hx("#2c4048"), pool: poolWater, pa: hx("#1c5a6c")},
	game.VaultMine:   {floor: patEarth, wall: patTimber, fa: hx("#8a6c48"), fb: hx("#6c5438"), wa: hx("#6c5a48"), wb: hx("#8a6034"), top: hx("#54432f"), glow: hx("#443828")},
	game.VaultCellar: {floor: patCobble, wall: patRedBrick, fa: hx("#746c64"), fb: hx("#8a7c6c"), wa: hx("#98503a"), wb: hx("#74382a"), top: hx("#5c3428"), glow: hx("#40342e"), pool: poolWater, pa: hx("#3c5a34")},
	game.VaultIce:    {floor: patHex, wall: patCliff, fa: hx("#8cb0cc"), fb: hx("#b0ccdc"), wa: hx("#a8cce4"), wb: hx("#6c98c0"), top: hx("#88a8c4"), glow: hx("#38506c"), pool: poolIce, pa: hx("#3c84b4")},
	game.VaultEmber:  {floor: patHex, wall: patRubble, fa: hx("#4a4242"), fb: hx("#5c4c48"), wa: hx("#5c4844"), wb: hx("#3c302e"), top: hx("#3a2c2a"), glow: hx("#4c2c24"), pool: poolLava, pa: hx("#ff6414")},
	game.VaultDwarf:  {floor: patChecker, wall: patBlocks, fa: hx("#3c6c5c"), fb: hx("#a89c7c"), wa: hx("#8c8468"), wb: hx("#6c7464"), top: hx("#7c6838"), glow: hx("#443e34")},
	game.VaultBog:    {floor: patCobble, wall: patRubble, fa: hx("#566444"), fb: hx("#6c6c50"), wa: hx("#66744c"), wb: hx("#46563c"), top: hx("#3c4a30"), glow: hx("#2c4430"), pool: poolWater, pa: hx("#486024")},
	game.VaultBones:  {floor: patSlab, wall: patSkull, fa: hx("#948872"), fb: hx("#80745e"), wa: hx("#d4c8a8"), wb: hx("#a89878"), top: hx("#7c705a"), glow: hx("#3c3a3c")},
}

// Was statt Fels unter den Kammern liegt.
const (
	poolNone = iota
	poolWater
	poolIce
	poolLava
)

// digLook: Bauweise einer Gruft der Art kind.
func digLook(kind string) look {
	l, ok := digLooks[kind]
	if !ok {
		kind, l = game.VaultCrypt, digLooks[game.VaultCrypt]
	}
	l.art = kind
	return l
}

func (l look) tex(part string) string {
	if n := l.art + part; l.art != "" && paint.Has("boden/"+n) {
		return n
	}
	return ""
}

func (l look) floorMat() Mat {
	return Mat{Kind: matSlab, Pat: l.floor, C: l.fa, Blades: l.fb, Tex: l.tex("_boden")}
}

func (l look) wallMat(kind uint8) Mat {
	return Mat{Kind: kind, Pat: l.wall, C: l.wa, Blades: l.wb, Top: l.top, Tex: l.tex("_wand")}
}

func (l look) poolMat() Mat { return Mat{Kind: matPool, Pat: l.pool, C: l.pa} }

// tile: gemalte Kachel dieses Bodens oder dieser Mauer.
func (m Mat) tile(T int) *floor {
	if m.Tex != "" {
		return floorTex(m.Tex, T)
	}
	return floorTex(patTile[m.Pat], T)
}

func frac(x float64) float64 { return x - math.Floor(x) }

// stones: unregelmäßige Steine; Nummer des Steins und Abstand zur Fuge.
func stones(x, y float64, seed int) (id int, edge float64) {
	ix, iy := int(math.Floor(x)), int(math.Floor(y))
	d1, d2 := 9.0, 9.0
	for j := -1; j <= 1; j++ {
		for i := -1; i <= 1; i++ {
			cx, cy := ix+i, iy+j
			px := float64(cx) + 0.18 + 0.64*hash(cx, cy, seed)
			py := float64(cy) + 0.18 + 0.64*hash(cx, cy, seed+1)
			d := math.Hypot(px-x, py-y)
			if d < d1 {
				d1, d2, id = d, d1, cx*7919+cy*131
			} else if d < d2 {
				d2 = d
			}
		}
	}
	return id, d2 - d1
}

// pattern: Farbe eines Bodens am Weltpunkt.
func pattern(p uint8, a, b col, x, y float64) col {
	grain := 0.08*noise(x*7, y*7, 62) + 0.05*noise(x*20, y*20, 63)
	switch p {
	case patChecker:
		cx, cy := int(math.Floor(x*2)), int(math.Floor(y*2))
		c := a
		if (cx+cy)&1 != 0 {
			c = b
		}
		u, v := frac(x*2), frac(y*2)
		f := 0.88 + 0.12*hash(cx, cy, 81) + grain
		vein := math.Abs(noise(x*2.2+hash(cx, cy, 82)*9, y*2.2, 83)) // Adern im Marmor
		if vein < 0.05 {
			f *= 0.86
		}
		if min(u, v, 1-u, 1-v) < 0.035 {
			f *= 0.6
		}
		return c.mul(float32(f))
	case patCobble:
		id, e := stones(x*2.7, y*2.7, 84)
		f := 0.78 + 0.34*hash(id, 1, 85) + grain
		c := a.mix(b, float32(hash(id, 2, 86)))
		switch {
		case e < 0.09:
			return c.mul(0.34)
		case e < 0.24:
			f *= 0.72 + 1.5*(e-0.05)
		}
		return c.mul(float32(f))
	case patParquet: // Fischgrät
		const n = 4.0
		cx, cy := int(math.Floor(x*n)), int(math.Floor(y*n))
		k := ((cx-cy)%4 + 4) % 4
		u, v := frac(x*n), frac(y*n)
		id, e, along := 0, 0.0, 0.0
		if k < 2 { // liegend
			id, e = (cx-k)*31+cy*977, min(v, 1-v)
			along = (float64(k) + u) / 2
		} else {
			id, e = cx*577+(cy+k-3)*53, min(u, 1-u)
			along = (float64(3-k) + v) / 2
		}
		f := 0.80 + 0.26*hash(id, 3, 87) + grain
		if k < 2 {
			f += 0.08 * noise(x*6, y*50, 88)
		} else {
			f = f*0.90 + 0.08*noise(x*50, y*6, 88)
		}
		if e < 0.06 || along < 0.03 || along > 0.97 {
			f *= 0.5
		}
		return a.mix(b, float32(hash(id, 4, 89))).mul(float32(f))
	case patHex:
		const s = 2.3
		hx, hy := x*s, y*s*2/math.Sqrt(3)
		best, second, id := 9.0, 9.0, 0
		for j := int(math.Floor(hy)) - 1; j <= int(math.Floor(hy))+1; j++ {
			off := 0.5 * float64(j&1)
			i0 := int(math.Floor(hx - off))
			for i := i0 - 1; i <= i0+2; i++ {
				d := math.Hypot(float64(i)+off-hx, (float64(j)-hy)*math.Sqrt(3)/2)
				if d < best {
					best, second, id = d, best, i*31+j*977
				} else if d < second {
					second = d
				}
			}
		}
		e := second - best
		f := 0.84 + 0.22*hash(id, 5, 90) + grain
		if e < 0.07 {
			f *= 0.45
		} else if e < 0.14 {
			f *= 1.16
		}
		return a.mix(b, float32(hash(id, 6, 91))).mul(float32(f))
	case patEarth:
		f := 0.90 + 0.16*noise(x*1.7, y*1.7, 92) + 0.10*noise(x*6, y*6, 93) + grain
		if id, e := stones(x*1.9, y*1.9, 94); hash(id, 7, 95) > 0.80 && e > 0.42 { // einzelne Steine
			return b.mix(hx("#9a948a"), 0.5).mul(float32(0.75 + 0.5*(e-0.3)))
		}
		return a.mix(b, float32(0.5+0.5*noise(x*0.9, y*0.9, 96))).mul(float32(f))
	case patBoards:
		q := y * 3
		row := int(math.Floor(q))
		v := q - math.Floor(q)
		l := x/2.1 + 7.3*hash(row, 0, 97)
		id := row*613 + int(math.Floor(l))
		f := 0.80 + 0.26*hash(id, 1, 71) + 0.10*noise(x*3, y*30, 72)
		if v < 0.07 || frac(l) < 0.012 {
			f *= 0.42
		}
		return a.mix(b, float32(hash(id, 2, 98))).mul(float32(f))
	}
	return a
}

// facade: Farbe einer Mauer; v läuft von oben (0) nach unten (1).
func facade(p uint8, a, b col, x, v float64, y int) col {
	fall := 1.02 - 0.24*v
	grain := 0.08*noise(x*12, (v+float64(y))*12, 66) + 0.04*noise(x*30, (v+float64(y))*30, 66)
	switch p {
	case patBlocks: // große Quader
		row := int(v * 2)
		q := x*1.25 + 0.5*float64(row&1)
		id := int(math.Floor(q))*31 + row + y*7
		f := fall + 0.16*(hash(id, 1, 65)-0.5) + grain
		if u, w := frac(q), frac(v*2); u < 0.03 || w < 0.05 {
			f *= 0.5
		} else if u < 0.07 || w < 0.13 {
			f *= 1.14
		}
		return a.mix(b, float32(0.6*hash(id, 2, 99))).mul(float32(f))
	case patRubble:
		id, e := stones(x*2.6, (v+float64(y))*2.8, 100)
		f := fall*(0.80+0.36*hash(id, 1, 101)) + grain
		if e < 0.09 {
			f *= 0.38
		} else if e < 0.22 {
			f *= 0.8 + 0.9*(e-0.08)
		}
		return a.mix(b, float32(hash(id, 2, 102))).mul(float32(f))
	case patTimber: // Putz zwischen Balken
		post, u := int(math.Floor(x/1.5)), frac(x/1.5)*1.5
		brace := post&1 == 0 && math.Abs((u-0.14)/1.36-(1-v)) < 0.07
		if u < 0.14 || v < 0.13 || v > 0.90 || brace {
			f := 0.92*fall + 0.12*noise(x*30, v*4, 103)
			if math.Abs(u-0.14) < 0.02 || math.Abs(v-0.13) < 0.02 {
				f *= 0.6
			}
			return b.mul(float32(f))
		}
		return a.mul(float32(fall*0.94 + 0.10*noise(x*3, v*3, 104) + grain*0.6))
	case patPanel: // Täfelung unten, Tuch darüber
		if v < 0.46 {
			f := fall*0.95 + 0.05*noise(x*24, v*24, 105)
			p, q := math.Abs(frac(x*2)-0.5), math.Abs(frac(v*6)-0.5)
			if d := p + q; d < 0.10 || d > 0.40 && d < 0.46 { // Tuch mit Rautenmuster
				f *= 1.16
			}
			return a.mul(float32(f))
		}
		u := frac(x * 2)
		f := 0.95*fall + 0.12*noise(x*40, v*5, 106)
		wood := b.mix(hx("#7a5232"), 0.65)
		if v < 0.52 {
			return wood.mul(1.35)
		}
		if u < 0.05 || u > 0.95 {
			f *= 0.45
		} else if u < 0.16 || u > 0.84 || v > 0.92 || v < 0.60 {
			f *= 1.18
		}
		return wood.mul(float32(f))
	}
	switch p {
	case patCliff: // Schichten und Risse
		wy := v + float64(y)
		n := noise(x*1.6, wy*1.6, 108)
		f := fall*(0.86+0.30*noise(x*2.3+n, wy*5+2*n, 109)) + grain
		if c := math.Abs(noise(x*1.9+3, wy*1.1, 110)); c < 0.05 {
			f *= 0.45 + 9*c
		}
		if q := frac(wy*2.4 + 0.5*n); q < 0.10 {
			f *= 0.72
		} else if q < 0.22 {
			f *= 1.16
		}
		return a.mix(b, float32(0.5+0.5*n)).mul(float32(f))
	case patSkull: // Reihen von Schädeln, dazwischen Knochen
		const n = 3.0
		row := int(v * n)
		q := x*3 + 0.5*float64(row&1)
		id := int(math.Floor(q))*31 + row + y*7
		u, w := frac(q)-0.5, frac(v*n)-0.5
		f := fall*(0.86+0.24*hash(id, 1, 111)) + grain*0.6
		d := math.Hypot(u*1.05, (w+0.06)*1.05)
		if jaw := math.Abs(u) < 0.22 && w > 0.2 && w < 0.44; d > 0.42 && !jaw {
			return b.mul(float32(0.34 * fall))
		}
		if math.Hypot(math.Abs(u)-0.17, w+0.02) < 0.105 || math.Hypot(u*1.6, w-0.17) < 0.06 {
			return b.mul(float32(0.22 * fall))
		}
		if w > 0.28 && frac(u*9) < 0.25 {
			f *= 0.5
		}
		return a.mul(float32(f * (1.12 - 0.9*d)))
	}
	rows, len := 3.0, 2.0
	if p == patRedBrick {
		rows, len = 5, 3
	}
	row := int(v * rows)
	q := (x + float64(row&1)*0.5/len) * len
	u, w := frac(q), frac(v*rows)
	id := int(math.Floor(q))*31 + row + y*7
	f := fall + 0.22*(hash(id, 1, 65)-0.5) + grain
	if u < 0.05 || w < 0.11 {
		f *= 0.5
	} else if w < 0.25 {
		f *= 1.14
	}
	k := a.mix(b, float32(hash(id, 2, 107))*0.7)
	if p == patBrick { // Moos statt zweier Ziegelfarben
		k = a.mix(b, float32(max(0, noise(x*2, (v+float64(y))*2, 69)-0.35)))
	}
	return k.mul(float32(f))
}
