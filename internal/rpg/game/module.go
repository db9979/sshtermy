package game

import (
	"slices"
	"strconv"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Selbst gebaute Abenteuer (Paket adventure): eine Welt aus dem Editor oder
// von Freunden. Gespielt wird sie wie jede andere, ihre Helden kommen aber
// nicht in die Hallen: Dort zählt nur, was für alle gleich schwer war.

// Module: Herkunft der laufenden Welt.
type Module struct {
	ID             string           `json:"id"`
	Title          string           `json:"title"`
	Author         string           `json:"author,omitempty"`
	Origins        []string         `json:"origins,omitempty"`
	Note           string           `json:"note,omitempty"`
	Hard           int              `json:"hard,omitempty"`  // Angabe des Verfassers, 1 … 3
	Story          *adventure.Story `json:"story,omitempty"` // eigene Geschichte (own.go)
	adventure.Cast                  // eigene Figuren und Gegenstände

	foes []content.Enemy // Cast, fertig gerechnet
}

// NewModule: neue Welt aus einem Abenteuer.
func NewModule(a *adventure.Adventure, mode Mode, now time.Time) (*Game, error) {
	w, err := a.Land.World()
	if err != nil {
		return nil, err
	}
	cast := a.Cast
	if err := cast.Clean(); err != nil {
		return nil, err
	}
	g := begin(w, a.Land.Seed, mode, now)
	g.S.ID += "-" + strconv.FormatUint(hashText(a.ID)&0xffffff, 36) // nie dieselbe Kennung wie die Welt aus dem Seed
	g.S.Module = &Module{ID: a.ID, Title: a.Title, Author: a.Author, Origins: slices.Clone(a.Origins), Note: a.Note, Hard: a.Hard, Story: a.Story.Cast(cast), Cast: cast}
	g.S.Module.learn()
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

func (m *Module) learn() {
	m.Learn()
	m.foes = m.Enemies()
}

// sanitizeModule: nach dem Laden, vor allem, was Kennungen nachschlägt.
func (g *Game) sanitizeModule() {
	m := g.S.Module
	if m == nil {
		return
	}
	if m.Clean() != nil {
		m.Cast = adventure.Cast{}
	}
	m.learn()
}

// wildlife: alle Gegner dieser Welt, die des Spiels und eigene.
func (g *Game) wildlife() []content.Enemy {
	all := content.Get().Enemies
	if m := g.S.Module; m != nil && len(m.foes) > 0 {
		return slices.Concat(all, m.foes)
	}
	return all
}

// ownTwice: eigene Figuren zählen beim Würfeln doppelt, damit man dem, was
// der Verfasser gebaut hat, auch begegnet.
func ownTwice(pool []content.Enemy) []content.Enemy {
	for _, e := range pool {
		if content.IsOwn(e.ID) {
			pool = append(pool, e)
		}
	}
	return pool
}

// relicItem: eigener Gegenstand als Fund. Tragen kann ihn erst, wer seine
// Stufe erreicht hat.
func relicItem(r adventure.Relic) Item {
	u := r.Unique()
	it := newItem(u.Base, content.RarUnique, u.Level)
	it.Uniq, it.Need = u.ID, u.Level
	return it
}

// unseen: gab es diesen Gegenstand in dieser Welt noch nicht?
func (g *Game) unseen(r adventure.Relic) bool {
	return !contains(g.S.World.Given, r.Ref)
}

func (g *Game) give(r adventure.Relic) Item {
	g.S.World.Given = append(g.S.World.Given, r.Ref)
	return relicItem(r)
}

// hoard: was der Verfasser dem Herrn dieser Gruft anvertraut hat, tritt an
// die Stelle seiner Beute it.
func (g *Game) hoard(it Item) Item {
	m, c := g.S.Module, g.S.Crypt
	if m == nil || c == nil || c.Place < 0 || c.Place >= len(g.W.Places) {
		return it
	}
	p := g.W.Places[c.Place]
	for _, r := range m.Relics {
		if r.At != (Point{}) && r.At == (Point{X: p.X, Y: p.Y}) && g.unseen(r) {
			return g.give(r)
		}
	}
	return g.ownLoot(it)
}

// ownLoot: findet der Held etwas Besonderes, ist es jedes zweite Mal ein
// eigener Gegenstand, solange einer zu seiner Stufe passt.
func (g *Game) ownLoot(it Item) Item {
	m := g.S.Module
	if m == nil || it.Rar < content.RarLegendary || it.Mythic() || content.IsOwn(it.Uniq) {
		return it
	}
	var pool []adventure.Relic
	for _, r := range m.Relics {
		if r.At == (Point{}) && !g.asGift(r.Ref) && r.Level <= it.Lvl+2 && g.unseen(r) {
			pool = append(pool, r)
		}
	}
	if len(pool) == 0 || pick(g.rng, 2) == 0 {
		return it
	}
	return g.give(pool[pick(g.rng, len(pool))])
}

// asGift: ist der Gegenstand Dank für einen Schritt der Geschichte?
func (g *Game) asGift(ref string) bool {
	s := g.Story()
	return s != nil && slices.ContainsFunc(s.Steps, func(p adventure.Step) bool { return p.Gift == ref })
}

// thank: Dank für einen Schritt, jeden Gegenstand gibt es nur einmal.
func (g *Game) thank(ref string) {
	if r, ok := g.S.Module.Relic(ref); ok && g.unseen(r) {
		g.gain(g.give(r))
	}
}
