package game

import (
	"math/rand/v2"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Draft baut den Ablauf einer Geschichte für dieses Abenteuer. Wie stark die
// Herren der Grüfte sind, weiß nur das Spiel.
func Draft(a *adventure.Adventure, r *rand.Rand) (*adventure.Story, error) {
	w, err := a.Land.World()
	if err != nil {
		return nil, err
	}
	b := *a
	b.Story = adventure.NewStory(w, "x", "x", "x")
	g, err := NewModule(&b, Normal, time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))
	if err != nil {
		return nil, err
	}
	g.ChooseTale(TaleOwn, HardNormal)
	return adventure.NewDraft(w, a.Cast, r, func(at world.Point) int {
		if i := g.W.PlaceAt(at.X, at.Y); i >= 0 && g.CryptDepth(i) > 0 {
			if e, ok := g.BossOf(i); ok {
				return e.Level
			}
		}
		return 0
	})
}
