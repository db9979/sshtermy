package game

import (
	"slices"

	"github.com/db9979/sshtermy/internal/rpg/cellar"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Arten der Gewölbe: jede Gruft hat eine, passend zum Gelände. Sie bestimmt
// Grundriss, Wände, Boden, Licht und das Bild dahinter, nie die Werte.
const (
	VaultCrypt  = "gruft"
	VaultCave   = "hoehle"
	VaultMine   = "mine"
	VaultCellar = "keller"
	VaultIce    = "eisgruft"
	VaultEmber  = "glutgrube"
	VaultDwarf  = "zwergenhalle"
	VaultBog    = "sumpfgruft"
	VaultBones  = "beinhaus"
)

// VaultKinds: alle Arten.
var VaultKinds = []string{VaultCrypt, VaultCave, VaultMine, VaultCellar, VaultIce, VaultEmber, VaultDwarf, VaultBog, VaultBones}

var vaultShape = map[string]cellar.Shape{VaultCave: cellar.Cave, VaultIce: cellar.Cave, VaultBog: cellar.Cave, VaultEmber: cellar.Cave,
	VaultMine: cellar.Mine, VaultCellar: cellar.Canal, VaultDwarf: cellar.Hall, VaultBones: cellar.Niche}

// vaultsAt: was zu einem Gelände passt.
var vaultsAt = [world.NumBiomes][]string{
	world.Deep:   {VaultCave, VaultCellar},
	world.Water:  {VaultCave, VaultCellar},
	world.Sand:   {VaultCave, VaultCellar, VaultCrypt},
	world.Plain:  {VaultCellar, VaultCrypt, VaultBones, VaultMine},
	world.Steppe: {VaultBones, VaultEmber, VaultCrypt},
	world.Forest: {VaultCave, VaultCrypt, VaultBog},
	world.Swamp:  {VaultBog, VaultBones},
	world.Hill:   {VaultMine, VaultCave, VaultDwarf, VaultIce},
	world.Mount:  {VaultDwarf, VaultIce, VaultMine, VaultEmber},
	world.Snow:   {VaultIce},
}

// Im Schacht und im Abgrund wechselt die Art mit der Tiefe.
var (
	shaftVaults = []string{VaultMine, VaultCave, VaultCrypt, VaultBog, VaultDwarf, VaultIce, VaultBones, VaultEmber}
	abyssVaults = []string{VaultEmber, VaultBones, VaultIce, VaultDwarf, VaultBog}
)

const (
	shaftBand = 4 // so viele Ebenen gleicher Art im Schacht
	abyssBand = 3
)

// VaultHere: Art des Gewölbes, in dem der Held gerade ist (leer: in keinem).
func (g *Game) VaultHere() string {
	c := g.S.Crypt
	if c == nil {
		return ""
	}
	return g.VaultAt(c.Place, c.Floor)
}

// VaultAt: Art des Gewölbes an Ort place auf Ebene floor.
func (g *Game) VaultAt(place, floor int) string {
	switch {
	case floor >= AbyssBase:
		return abyssVaults[(floor-AbyssBase)/abyssBand%len(abyssVaults)]
	case g.Deep():
		return shaftVaults[floor/shaftBand%len(shaftVaults)]
	}
	if len(g.vaults) != len(g.W.Places) {
		g.vaults = g.assignVaults()
	}
	if place < 0 || place >= len(g.vaults) {
		return VaultCrypt
	}
	return g.vaults[place]
}

// assignVaults verteilt die Arten: unter denen, die zum Gelände passen,
// gewinnt die bisher seltenste. So gleichen sich benachbarte Grüfte nicht.
func (g *Game) assignVaults() []string {
	out, used := make([]string, len(g.W.Places)), map[string]int{}
	for i, p := range g.W.Places {
		out[i] = VaultCrypt
		if p.Kind != world.Ruin && p.Kind != world.Tower {
			continue
		}
		var near [world.NumBiomes]int
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				if g.W.In(p.X+dx, p.Y+dy) {
					near[g.W.At(p.X+dx, p.Y+dy).Biome]++
				}
			}
		}
		main := slices.Index(near[:], slices.Max(near[:]))
		fit := vaultsAt[main]
		from := pick(g.cryptRand(i, 700), len(fit))
		best := fit[from]
		for k := range fit {
			if v := fit[(from+k)%len(fit)]; used[v] < used[best] {
				best = v
			}
		}
		out[i] = best
		used[best]++
	}
	return out
}
