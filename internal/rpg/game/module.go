package game

import (
	"slices"
	"strconv"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
)

// Selbst gebaute Abenteuer (Paket adventure): eine Welt aus dem Editor oder
// von Freunden. Gespielt wird sie wie jede andere, ihre Helden kommen aber
// nicht in die Hallen: Dort zählt nur, was für alle gleich schwer war.

// Module: Herkunft der laufenden Welt.
type Module struct {
	ID      string           `json:"id"`
	Title   string           `json:"title"`
	Author  string           `json:"author,omitempty"`
	Origins []string         `json:"origins,omitempty"`
	Note    string           `json:"note,omitempty"`
	Hard    int              `json:"hard,omitempty"`  // Angabe des Verfassers, 1 … 3
	Story   *adventure.Story `json:"story,omitempty"` // eigene Geschichte (own.go)
}

// NewModule: neue Welt aus einem Abenteuer.
func NewModule(a *adventure.Adventure, mode Mode, now time.Time) (*Game, error) {
	w, err := a.Land.World()
	if err != nil {
		return nil, err
	}
	g := begin(w, a.Land.Seed, mode, now)
	g.S.ID += "-" + strconv.FormatUint(hashText(a.ID)&0xffffff, 36) // nie dieselbe Kennung wie die Welt aus dem Seed
	g.S.Module = &Module{ID: a.ID, Title: a.Title, Author: a.Author, Origins: slices.Clone(a.Origins), Note: a.Note, Hard: a.Hard, Story: a.Story}
	if a.Story != nil {
		g.S.World.Story.ID = TaleOwn
	}
	return g, nil
}

// toHalls merkt einen Bericht für die Hallen vor.
func (g *Game) toHalls(r Report) {
	if g.S.Module == nil {
		g.S.HallPending = append(g.S.HallPending, r)
	}
}
