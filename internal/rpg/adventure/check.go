package adventure

import (
	"context"

	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Trouble: Art eines Mangels in einer Welt.
type Trouble string

const (
	NoStart   Trouble = "start"      // Start liegt nicht auf begehbarem Land
	NoVillage Trouble = "siedlung"   // keine Siedlung erreichbar
	FewCrypts Trouble = "gruefte"    // zu wenige Grüfte für die Hauptgeschichte
	Drowned   Trouble = "wasser"     // Ort liegt auf unbegehbarem Gelände
	CutOff    Trouble = "abgetrennt" // Ort ist vom Start aus nicht erreichbar
	NoTower   Trouble = "turm"       // kein Turm für den Endgegner
)

// MinCrypts: so viele Grüfte braucht „Das verlorene Salz“.
const MinCrypts = 7

// Finding: ein Mangel. Place ist der Ort (-1: die ganze Welt). Stops: so lässt
// sich das Abenteuer nicht spielen.
type Finding struct {
	Kind  Trouble
	Place int
	Stops bool
}

// CheckWorld: alles, was beim Spielen stören würde.
func CheckWorld(ctx context.Context, w *world.World) ([]Finding, error) {
	reach, err := w.Reach(ctx, w.Start)
	if err != nil {
		return nil, err
	}
	var out []Finding
	if !world.Passable(w.At(w.Start.X, w.Start.Y).Biome) {
		out = append(out, Finding{NoStart, -1, true})
	}
	homes, crypts, towers := 0, 0, 0
	for i, p := range w.Places {
		switch {
		case !world.Passable(w.At(p.X, p.Y).Biome):
			out = append(out, Finding{Drowned, i, false})
			continue
		case !reach[p.Y*w.W+p.X]:
			out = append(out, Finding{CutOff, i, false})
			continue
		}
		switch p.Kind {
		case world.Village, world.Town:
			homes++
		case world.Tower:
			towers++
			crypts++
		case world.Ruin:
			crypts++
		}
	}
	if homes == 0 {
		out = append(out, Finding{NoVillage, -1, true})
	}
	if towers == 0 {
		out = append(out, Finding{NoTower, -1, true})
	}
	if crypts < MinCrypts {
		out = append(out, Finding{FewCrypts, -1, false})
	}
	return out, nil
}
