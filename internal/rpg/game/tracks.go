package game

import "github.com/db9979/sshtermy/internal/rpg/world"

// Gegnerspuren: frische Spuren auf der Karte zeigen, wo Begegnungen
// wahrscheinlicher sind und mit wem. Wer ihnen folgt, findet Kampf, wer
// sie meidet, kommt ruhiger durch. Fest aus Seed, Feld und Tag; im Schnitt
// bleibt die Zahl der Begegnungen gleich.

const (
	// TrackPermille: Anteil der Felder mit Spuren.
	TrackPermille = 40
	// trackOn/trackOff: Begegnungschance auf bzw. neben Spuren (Prozent).
	trackOn, trackOff = 340, 90
)

// Track: frische Spuren auf Feld x/y (heute)?
func (g *Game) Track(x, y int) bool {
	if g.Deep() {
		return false
	}
	return g.TrackEnemy(x, y) != ""
}

// TrackEnemy: wessen Spuren auf Feld x/y liegen ("" = keine).
func (g *Game) TrackEnemy(x, y int) string {
	if !g.W.In(x, y) || g.W.PlaceAt(x, y) >= 0 || g.NeedsHero() {
		return ""
	}
	b := g.W.At(x, y).Biome
	if !world.Passable(b) || b == world.Mount {
		return ""
	}
	day := uint64(g.S.Minute / (24 * 60))
	h := splitmix(g.S.Seed.Value() ^ uint64(x)<<8 ^ uint64(y)<<28 ^ day<<44 ^ 0x7ac5)
	if h%1000 >= TrackPermille {
		return ""
	}
	cs := g.candidatesIn(biomeKey(b), g.Zone(x, y))
	if len(cs) == 0 {
		return ""
	}
	return cs[(h>>20)%uint64(len(cs))].ID
}

// trackChance: Begegnungschance c auf dem Feld des Helden, nach Spuren.
func (g *Game) trackChance(c int) int {
	if g.Track(g.S.Pos.X, g.S.Pos.Y) {
		return c * trackOn / 100
	}
	return c * trackOff / 100
}
