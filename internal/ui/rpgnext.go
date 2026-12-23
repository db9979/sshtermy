package ui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/view"
)

// rpgOpenNext: der Lauf in r.pending ist zu Ende. Neues Spiel, neuer Held in
// derselben Welt oder eine andere Welt?
func (a *App) rpgOpenNext() {
	r := a.rpg
	r.setup, r.tales, r.create = nil, nil, nil
	r.next = view.NewNext(r.pending, a.rpgHasWorlds(), i18n.English())
}

func (a *App) rpgNextKey(key string) tea.Cmd {
	r := a.rpg
	c := r.next
	switch key {
	case "left", "up", "k", "shift+tab":
		c.Sel = cycle(c.Sel, -1, len(c.List))
	case "right", "down", "j", "l", "tab":
		c.Sel = cycle(c.Sel, 1, len(c.List))
	case "n", "ctrl+n":
		a.rpgNextGo(view.NextNew)
	case "h":
		a.rpgNextGo(view.NextHere)
	case "W":
		a.rpgNextGo(view.NextOther)
	case "H":
		r.halls = &view.Halls{List: rpgHalls(r.st), Tell: a.rpgTellOn(view.TellSaga)}
	case "enter", "space":
		a.rpgNextGo(c.List[c.Sel])
	}
	return nil
}

func (a *App) rpgNextGo(k view.NextKind) {
	r := a.rpg
	switch k {
	case view.NextNew:
		r.next, r.setup = nil, newSetup(true)
	case view.NextHere:
		r.next = nil
		a.rpgNewHero(true)
	case view.NextOther:
		if a.rpgHasWorlds() {
			a.rpgOpenWorlds()
		}
	}
}
