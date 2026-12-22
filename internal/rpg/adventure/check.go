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
	NoGoal    Trouble = "ziel"       // Ort eines Schritts fehlt, passt nicht oder ist unerreichbar
	NoLair    Trouble = "finale"     // kein erreichbarer Turm für das Finale
	SameLair  Trouble = "doppelt"    // Schritt verlangt den Herrn im Turm des Finales
	NoTitle   Trouble = "titel"      // Schritt ohne Titel
	OneOption Trouble = "antworten"  // Entscheidung mit nur einer Antwort
	NoTower   Trouble = "turm"       // kein Turm für den Endgegner
	Homeless  Trouble = "heimat"     // Figur ohne Heimat begegnet niemandem
	Plain     Trouble = "wirkung"    // Gegenstand ohne Wirkung
	NoWay     Trouble = "weg"        // gebaute Ebene ohne Weg von Treppe zu Treppe
	Sealed    Trouble = "vermauert"  // etwas auf einer Ebene ist nicht zu erreichen
	NoHoard   Trouble = "hort"       // Gruft eines Gegenstands fehlt
)

// MinCrypts: so viele Grüfte braucht „Das verlorene Salz“.
const MinCrypts = 7

// Finding: ein Mangel. Place ist der Ort (-1: die ganze Welt). Stops: so lässt
// sich das Abenteuer nicht spielen.
type Finding struct {
	Kind  Trouble
	Place int
	Step  int // Schritt der Geschichte (1 …), 0 = keiner
	Floor int // Ebene einer gebauten Gruft (1 …), 0 = keine
	Own   int // Zeile der Werkstatt (1 …), 0 = keine
	Stops bool
}

// CheckWorld: alles, was beim Spielen stören würde. s darf fehlen.
func CheckWorld(ctx context.Context, w *world.World, s *Story, c Cast) ([]Finding, error) {
	out, err := checkLand(ctx, w, s)
	if err != nil {
		return nil, err
	}
	return append(out, checkCast(w, c)...), nil
}

func checkLand(ctx context.Context, w *world.World, s *Story) ([]Finding, error) {
	reach, err := w.Reach(ctx, w.Start)
	if err != nil {
		return nil, err
	}
	var out []Finding
	if !world.Passable(w.At(w.Start.X, w.Start.Y).Biome) {
		out = append(out, Finding{Kind: NoStart, Place: -1, Stops: true})
	}
	homes, crypts, towers, bad := 0, 0, 0, map[int]bool{}
	for i, p := range w.Places {
		switch {
		case !world.Passable(w.At(p.X, p.Y).Biome):
			bad[i] = true
			out = append(out, Finding{Kind: Drowned, Place: i, Stops: false})
			continue
		case !reach[p.Y*w.W+p.X]:
			bad[i] = true
			out = append(out, Finding{Kind: CutOff, Place: i, Stops: false})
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
		out = append(out, Finding{Kind: NoVillage, Place: -1, Stops: true})
	}
	if towers == 0 {
		out = append(out, Finding{Kind: NoTower, Place: -1, Stops: true})
	}
	if s != nil {
		return append(out, checkStory(w, s, bad)...), nil
	}
	if crypts < MinCrypts {
		out = append(out, Finding{Kind: FewCrypts, Place: -1, Stops: false})
	}
	return out, nil
}
