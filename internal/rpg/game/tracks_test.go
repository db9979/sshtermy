package game

import (
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/world"
)

// TestTracks: etwa jedes sechzehnte Feld trägt Spuren; im Schnitt bleibt
// die Begegnungschance gleich; wer auf Spuren angegriffen wird, trifft den,
// der sie hinterließ.
func TestTracks(t *testing.T) {
	g := newGame(t, s1, world.Small)
	n, all := 0, 0
	for y := 0; y < g.W.H; y++ {
		for x := 0; x < g.W.W; x++ {
			b := g.W.At(x, y).Biome
			if !world.Passable(b) || b == world.Mount || g.W.PlaceAt(x, y) >= 0 {
				continue
			}
			all++
			if g.Track(x, y) {
				n++
			}
		}
	}
	if share := n * 1000 / all; share < TrackPermille*2/3 || share > TrackPermille*4/3 {
		t.Fatalf("Spuren auf %d ‰ der Felder", share)
	}
	if avg := TrackPermille*trackOn + (1000-TrackPermille)*trackOff; avg < 97000 || avg > 103000 {
		t.Fatalf("Begegnungen im Schnitt %d %%", avg/1000)
	}
	// auf eine Spur stellen und kämpfen
	for y := 0; y < g.W.H; y++ {
		for x := 0; x < g.W.W; x++ {
			if id := g.TrackEnemy(x, y); id != "" {
				g.S.Pos = Point{X: x, Y: y}
				if !g.startBattle(g.W.At(x, y).Biome) {
					t.Fatal("keine Begegnung")
				}
				if g.S.Battle.Units[1].Enemy != id && g.S.World.Nemesis == nil {
					t.Fatalf("auf Spuren von %s kam %s", id, g.S.Battle.Units[1].Enemy)
				}
				return
			}
		}
	}
	t.Fatal("keine Spuren gefunden")
}
