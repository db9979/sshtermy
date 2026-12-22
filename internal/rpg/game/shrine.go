package game

import (
	"slices"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Schreine: in vielen Grüften steht auf einer Ebene ein Altar. Er wirkt
// einmal, hält ein paar Kämpfe an und kostet etwas. Es wirkt immer nur ein
// Segen; ein neuer löst den alten ab.

// ScrShrine: Ansicht vor einem Schrein.
const ScrShrine = "shrine"

// EvShrineSee: Schrein erreicht. EvShrine: gebetet, Arg: Schrein.
// EvShrineNo: geht nicht, Arg: salt oder hp. EvBoonEnd: Segen vorbei, Arg: Schrein.
const (
	EvShrineSee = "shrine_see"
	EvShrine    = "shrine"
	EvShrineNo  = "shrine_no"
	EvBoonEnd   = "boon_end"

	shrineOdds = 45 // Prozent der Ebenen mit einem Schrein
)

// Boon: Segen auf dem Helden.
type Boon struct {
	ID   string `json:"id"`
	Left int    `json:"left"` // Kämpfe
}

// boonEffect: Wirkung k des laufenden Segens.
func (h *Hero) boonEffect(k string) int {
	if h.Boon == nil {
		return 0
	}
	s, _ := content.Get().Shrine(h.Boon.ID)
	return ShrineEffect(s, k, h.Level)
}

// ShrineEffect: Wirkung k eines Schreins auf Heldenstufe lvl.
func ShrineEffect(s content.Shrine, k string, lvl int) int {
	v := s.Effects[k]
	if v > 0 && s.Per > 0 {
		v += lvl / s.Per
	}
	return v
}

// ShrineCost: Preis hier und jetzt, Lebenspunkte und Salz.
func (g *Game) ShrineCost(s content.Shrine) (hp, salt int) {
	h := &g.S.Hero
	return h.MaxHP() * s.Blood / 100, s.Salt * h.Level
}

// shrineKind: welcher Schrein auf dieser Ebene steht (fest je Welt).
func (g *Game) shrineKind(place, floor int) content.Shrine {
	var pool []content.Shrine
	for _, s := range content.Get().Marvels.Shrines {
		if !s.Hidden {
			pool = append(pool, s)
		}
	}
	// der Reihe nach, damit in einer Welt möglichst alle vorkommen
	return pool[(int(g.S.Seed.Value()%uint64(len(pool)))+3*place+floor)%len(pool)]
}

// putShrine: Schrein in eine Ecke eines mittleren Raums.
func (g *Game) putShrine(cells []CTile, rooms []room) {
	c := g.S.Crypt
	r := g.cryptRand(c.Place, c.Floor+200)
	if len(rooms) < 4 || pick(r, 100) >= shrineOdds {
		return
	}
	rm := rooms[1+pick(r, len(rooms)-2)]
	if k := (rm.y+rm.h-1)*CryptW + rm.x + rm.w - 1; cells[k] == CFloor || cells[k] == CBones {
		cells[k] = CShrine
	}
}

// Shrine: der Schrein unter den Füßen des Helden, used: schon benutzt.
func (g *Game) Shrine() (s content.Shrine, used, ok bool) {
	c := g.S.Crypt
	if c == nil || g.CryptAt(c.Pos.X, c.Pos.Y) != CShrine {
		return s, false, false
	}
	return g.shrineKind(c.Place, c.Floor), g.ShrineUsed(), true
}

// ShrineUsed: der Schrein dieser Ebene hat schon gewirkt.
func (g *Game) ShrineUsed() bool {
	c := g.S.Crypt
	return c != nil && slices.Contains(g.S.World.Shrines, chestKey(c.Place, c.Floor))
}

// openShrine: vor den Schrein treten.
func (g *Game) openShrine() bool {
	s, used, ok := g.Shrine()
	if !ok || used {
		return false
	}
	g.log(EvShrineSee, s.ID, "")
	g.S.UI.Screen, g.S.UI.Sel = ScrShrine, 0
	return true
}

// ShrineBlock: warum man hier nicht beten kann ("" = geht).
func (g *Game) ShrineBlock(s content.Shrine) string {
	hp, salt := g.ShrineCost(s)
	switch {
	case hp > 0 && g.S.Hero.HP <= hp:
		return "hp"
	case g.S.Hero.Salt < salt:
		return "salt"
	}
	return ""
}

// Pray: am Schrein beten.
func (g *Game) Pray() bool {
	s, used, ok := g.Shrine()
	if !ok || used {
		return false
	}
	if why := g.ShrineBlock(s); why != "" {
		g.log(EvShrineNo, why, "")
		return true
	}
	c, h := g.S.Crypt, &g.S.Hero
	hp, salt := g.ShrineCost(s)
	h.HP -= hp
	h.Salt -= salt
	g.S.World.Shrines = append(g.S.World.Shrines, chestKey(c.Place, c.Floor))
	g.S.UI.Screen = ""
	g.S.Turn++
	if s.Random {
		r := g.leadRng(0x61)
		switch n := pick(r, 6); n {
		case 0:
			s, _ = content.Get().Shrine("fluch")
		case 1:
			g.log(EvShrine, s.ID, "")
			g.gain(rollItem(r, h.Level+1, content.RarRare, content.RarEpic))
			return true
		default:
			s, _ = content.Get().Shrine([]string{"blut", "stein", "schatten", "wissen"}[n-2])
		}
	}
	g.log(EvShrine, s.ID, "")
	if s.Heal {
		h.Restore()
	}
	if s.Fights > 0 {
		h.Boon = &Boon{ID: s.ID, Left: s.Fights}
		g.clampPools()
	}
	if s.Foe {
		g.feud()
	}
	return true
}

// feud: der Schrein der Fehde ruft einen Anführer.
func (g *Game) feud() {
	r := g.leadRng(0x62)
	pool := g.cryptPool()
	if len(pool) == 0 {
		return
	}
	g.S.Crypt.Fight = -1
	e := pool[pick(r, len(pool))]
	g.leadNext = rollTraits(r, g.S.Hero.Level, e.Level)
	g.battleWith("gruft", e, 1)
}

// cryptPool: die drei stärksten Gruftbewohner, die zum Helden und zur Ebene
// passen.
func (g *Game) cryptPool() []content.Enemy {
	c := g.S.Crypt
	lvl := g.S.Hero.Level
	if g.Deep() {
		lvl = min(lvl, deepLevel(c.Floor)+1)
	}
	if g.InAbyss() {
		lvl = abyssStart // die Tiefe hebt sie an
	}
	var pool []content.Enemy
	for _, e := range content.Get().Enemies {
		if !e.Boss && slices.Contains(e.Biomes, "gruft") && e.Level <= lvl {
			pool = append(pool, e)
		}
	}
	slices.SortStableFunc(pool, func(a, b content.Enemy) int { return b.Level - a.Level })
	return pool[:min(3, len(pool))]
}

// boonFight: ein Kampf ist vorbei, der Segen zählt herunter.
func (g *Game) boonFight() {
	h := &g.S.Hero
	if h.Boon == nil {
		return
	}
	if h.Boon.Left--; h.Boon.Left <= 0 {
		g.log(EvBoonEnd, h.Boon.ID, "")
		h.Boon = nil
		g.clampPools()
	}
}

// boonXP: mehr Erfahrung durch den Segen.
func (g *Game) boonXP(n int64) int64 {
	if b := g.S.Hero.Boon; b != nil {
		s, _ := content.Get().Shrine(b.ID)
		n = n * int64(100+s.XP) / 100
	}
	return n
}

// shrineKey: Tasten vor dem Schrein.
func (g *Game) shrineKey(k string) bool {
	switch k {
	case "enter", "space":
		if _, used, ok := g.Shrine(); !ok || used {
			g.S.UI.Screen = ""
			return true
		}
		return g.Pray()
	case "esc", "q":
		g.S.UI.Screen = ""
		return true
	}
	return false
}

// sanitizeShrine: nach dem Laden.
func (g *Game) sanitizeShrine() {
	h := &g.S.Hero
	if b := h.Boon; b != nil {
		s, ok := content.Get().Shrine(b.ID)
		if !ok || s.Fights == 0 || b.Left <= 0 {
			h.Boon = nil
		} else {
			b.Left = min(b.Left, s.Fights)
		}
	}
	if c := g.S.Crypt; c != nil {
		for i := range c.Mobs {
			c.Mobs[i].Lead = joinTraits(goodTraits(c.Mobs[i].Traits()))
		}
	}
	if b := g.S.Battle; b != nil {
		for i := range b.Units {
			b.Units[i].Traits = goodTraits(b.Units[i].Traits)
		}
	}
	if _, used, ok := g.Shrine(); g.S.UI.Screen == ScrShrine && (!ok || used) {
		g.S.UI.Screen = ""
	}
}

func joinTraits(ts []string) string {
	s := ""
	for i, t := range ts {
		if i > 0 {
			s += ","
		}
		s += t
	}
	return s
}
