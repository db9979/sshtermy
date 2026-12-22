package scene

import "github.com/db9979/sshtermy/internal/rpg/game"

// Was in einer Art Gewölbe steht, hängt und leuchtet (game/vaults.go).

// stand stellt etwas auf ein Feld, auf Wunsch mit Licht.
func (m *Model) stand(x, y int, p Prop, l Lamp) {
	p.X, p.Y = float64(x)+0.5, float64(y)+0.85
	m.Props = append(m.Props, p)
	if l.R > 0 {
		l.X, l.Y, l.Flicker = p.X, p.Y-0.4, true
		m.Lamps = append(m.Lamps, l)
	}
}

// column: was dort steht, wo eine Wand allein im Raum ist.
func (m *Model) column(l look, x, y int) {
	v := (x*7 + y) % 6
	switch l.art {
	case game.VaultDwarf:
		m.stand(x, y, Prop{Fig: "saeule", Size: 1.15}, Lamp{})
	case game.VaultIce:
		m.stand(x, y, Prop{Fig: "eiskristall", V: v, Size: 1.5}, Lamp{R: 2.4, C: hx("#8cd0ff"), A: 0.6, Halo: 0.15})
	case game.VaultEmber:
		m.stand(x, y, Prop{Fig: "glutstein", V: v, Size: 1.4}, Lamp{R: 2.4, C: hx("#ff7830"), A: 0.7, Halo: 0.12})
	case game.VaultCave, game.VaultBog:
		m.stand(x, y, Prop{Fig: "tropfstein", V: v, Size: 1.4}, Lamp{})
	case game.VaultBones:
		m.stand(x, y, Prop{Fig: "schaedelberg", V: v, Size: 1.4}, Lamp{})
	default:
		m.stand(x, y, Prop{Fig: "fels", V: v, Size: 1.4}, Lamp{})
	}
}

// wallThing: was an einer Wand hängt oder vor ihr brennt.
func (m *Model) wallThing(l look, x, y int) {
	h := hash(x, y, 75)
	torch := Prop{Fig: "fackel", Size: 1, Fire: 0.42, FireY: 0.22}
	fire := Lamp{R: 3.8, C: hx("#ffb060"), A: 0.95, Halo: 0.12}
	switch l.art {
	case game.VaultCave, game.VaultBog, game.VaultIce, game.VaultEmber: // hier war nie jemand, der Fackeln steckt
		if l.art == game.VaultBog && h > 0.60 {
			m.stand(x, y, Prop{Fig: "wurzeln", V: (x + y) % 6, Size: 1.1}, Lamp{})
		}
	case game.VaultMine:
		if h > 0.80 {
			fire.C, fire.R = hx("#ffc878"), 3.2
			m.stand(x, y, torch, fire)
		}
	case game.VaultBones:
		if h > 0.80 {
			fire.C = hx("#a8f0b0")
			m.stand(x, y, torch, fire)
		}
	case game.VaultDwarf:
	default:
		if h > 0.82 {
			m.stand(x, y, torch, fire)
		}
	}
}

// floorThing: was auf dem Boden liegt. back: dahinter ist eine Wand, side:
// links oder rechts ist eine.
func (m *Model) floorThing(l look, x, y int, back, side bool) {
	h, v := hash(x, y, 76), (x+y*3)%6
	edge := back || side
	put := func(fig string, size float64) { m.stand(x, y, Prop{Fig: fig, V: v, Size: size}, Lamp{}) }
	lit := func(fig string, size float64, c string, r float64) {
		m.stand(x, y, Prop{Fig: fig, V: v, Size: size}, Lamp{R: r, C: hx(c), A: 0.85, Halo: 0.18})
	}
	switch l.art {
	case game.VaultCave:
		switch {
		case edge && h > 0.86:
			lit("leuchtpilze", 1, "#50e8d0", 3.0)
		case edge && h > 0.72:
			put("tropfstein", 0.9)
		}
	case game.VaultMine:
		switch {
		case back && h > 0.80:
			put("stuetze", 1.15)
		case edge && h > 0.74:
			put("lore", 1.05)
		case edge && h > 0.68:
			put("fass", 0.9)
		}
	case game.VaultCellar:
		switch {
		case back && h > 0.78:
			put("fass", 1)
		case h > 0.975:
			put("stein", 0.4)
		}
	case game.VaultIce:
		switch {
		case edge && h > 0.84:
			lit("eiskristall", 1.05, "#80c8ff", 2.8)
		case back && h > 0.76:
			put("sarg", 1.05)
		}
	case game.VaultEmber:
		if edge && h > 0.84 {
			lit("glutstein", 0.95, "#ff7830", 2.6)
		}
	case game.VaultDwarf:
		switch {
		case edge && h > 0.88:
			m.stand(x, y, Prop{Fig: "feuerschale", V: v, Size: 1.05, Fire: 0.45, FireY: 0.55}, Lamp{R: 4, C: hx("#ffc070"), A: 1, Halo: 0.2})
		case back && h > 0.82:
			put("amboss", 0.9)
		}
	case game.VaultBog:
		switch {
		case edge && h > 0.88:
			lit("leuchtpilze", 0.95, "#a8f060", 2.6)
		case edge && h > 0.70:
			m.stand(x, y, Prop{Fig: "schilf", V: v, Size: 0.95, Sway: true}, Lamp{})
		}
	case game.VaultBones:
		switch {
		case back && h > 0.80:
			put("schaedelberg", 1)
		case back && h > 0.70:
			put("sarg", 1.05)
		case h > 0.95:
			put("knochen", 1)
		}
	default:
		switch {
		case back && h > 0.90:
			put("sarg", 1.05)
		case h > 0.965:
			put("stein", 0.45)
		}
	}
}
