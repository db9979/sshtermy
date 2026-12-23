package ui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/save"
	"github.com/db9979/sshtermy/internal/rpg/view"
)

// Mehrere Welten nebeneinander (Taste W). Gespielt wird immer der eine
// Spielstand save.File, die übrigen liegen im Regal (save.ShelfDir). Eine
// neue Welt ersetzt darum nichts mehr. Der Sync gleicht nur die laufende
// Welt ab; kommt von dort eine andere, geht die hiesige ins Regal.

// rpgWorldList: laufende Welt zuerst, dann das Regal.
func rpgWorldList(st *save.Store) []view.World {
	var out []view.World
	active := ""
	if m, _ := rpgLocalMeta(st); m != nil {
		out, active = append(out, view.World{Meta: *m, Active: true}), m.ID
	}
	for _, it := range st.Shelf(active) {
		if m, err := game.Peek(it.Data); err == nil {
			out = append(out, view.World{Meta: m, Saved: it.Saved})
		}
	}
	return out
}

// rpgHasWorlds: gibt es außer der laufenden noch andere?
func (a *App) rpgHasWorlds() bool {
	for _, g := range []*game.Game{a.rpg.g, a.rpg.pending} {
		if g != nil { // die Datei kann noch die vorige Welt zeigen, geschrieben wird nebenher
			return len(a.rpg.st.Shelf(g.S.ID)) > 0
		}
	}
	m, _ := rpgLocalMeta(a.rpg.st)
	return m != nil && len(a.rpg.st.Shelf(m.ID)) > 0
}

func (a *App) rpgOpenWorlds() {
	r := a.rpg
	a.rpgFlush()
	r.worlds = &view.Worlds{List: rpgWorldList(r.st)}
}

// rpgFlush: laufenden Stand sofort auf die Platte.
func (a *App) rpgFlush() error {
	r := a.rpg
	if r.w == nil {
		return nil
	}
	a.rpgSubmit()
	return r.w.Flush()
}

// rpgShelveNewer legt eine Welt ins Regal, außer dort liegt schon ein
// späterer Zug derselben Welt.
func rpgShelveNewer(st *save.Store, m game.Meta, raw []byte) error {
	if old, err := st.Shelved(m.ID); err == nil {
		if data, _, err := save.Decode(old); err == nil {
			if om, err := game.Peek(data); err == nil && om.Turn >= m.Turn {
				return nil
			}
		}
	}
	return st.Shelve(m.ID, raw)
}

// rpgShelveDisk: Welt auf der Platte ins Regal, wenn es eine andere als next
// ist und schon jemand darin gelebt hat.
func rpgShelveDisk(st *save.Store, next string) error {
	m, raw := rpgLocalMeta(st)
	if m == nil || m.ID == next || m.Name == "" && (m.Turn == 0 || m.Daily != "") {
		return nil
	}
	return rpgShelveNewer(st, *m, raw)
}

// rpgShelveOther: vor dem ersten Speichern einer neuen Welt.
func (a *App) rpgShelveOther(next string) {
	if a.rpgFlush() != nil {
		return // ein anderes Fenster spielt: nichts anfassen
	}
	if err := rpgShelveDisk(a.rpg.st, next); err != nil {
		a.flashErr(i18n.T("Deimelis nicht gespeichert: ") + err.Error())
	}
}

// rpgInstall: Stand von einem anderen Rechner übernehmen. Die hiesige Welt
// geht ins Regal, wenn sie eine andere ist. Liegt die fremde hier schon mit
// einem späteren Zug im Regal, gilt der.
func rpgInstall(st *save.Store, in *rpgIncoming) error {
	if err := rpgShelveDisk(st, in.meta.ID); err != nil {
		return err
	}
	raw := in.raw
	if old, err := st.Shelved(in.meta.ID); err == nil {
		if data, _, err := save.Decode(old); err == nil {
			if m, err := game.Peek(data); err == nil && m.Turn > in.meta.Turn {
				raw = old
			}
		}
	}
	if err := st.Install(raw); err != nil {
		return err
	}
	return st.Unshelve(in.meta.ID)
}

func (a *App) rpgWorldsKey(key string) tea.Cmd {
	r := a.rpg
	c := r.worlds
	confirm := c.Confirm
	c.Confirm = false
	n := len(c.List)
	switch key {
	case "up", "k":
		c.Sel = max(0, c.Sel-1)
	case "down", "j":
		c.Sel = min(max(0, n-1), c.Sel+1)
	case "esc", "q", "W":
		r.worlds = nil
	case "e":
		a.rpgOpenForge("")
	case "n":
		r.worlds = nil
		r.setup, r.next, r.tales, r.create = newSetup(true), nil, nil, nil
	case "d":
		if c.Sel >= n || c.List[c.Sel].Active {
			return nil
		}
		if !confirm {
			c.Confirm = true
			return nil
		}
		if c.List[c.Sel].Meta.Daily != "" {
			a.rpgQuitDaily(c.List[c.Sel].Meta.ID)
		}
		if err := r.st.Unshelve(c.List[c.Sel].Meta.ID); err != nil {
			a.flashErr(rpgErrText(err))
			return nil
		}
		c.List = rpgWorldList(r.st)
		c.Sel = min(c.Sel, max(0, len(c.List)-1))
	case "enter", "space":
		if c.Sel >= n {
			return nil
		}
		if c.List[c.Sel].Active {
			r.worlds = nil
			return nil
		}
		a.rpgSwitch(c.List[c.Sel].Meta.ID)
	}
	return nil
}

// rpgSwitch: ruhende Welt id weiterspielen, die laufende geht ins Regal.
func (a *App) rpgSwitch(id string) {
	r := a.rpg
	fail := func(err error) { a.flashErr(rpgErrText(err)) }
	if err := a.rpgFlush(); err != nil {
		fail(err)
		return
	}
	raw, err := r.st.Shelved(id)
	if err != nil {
		fail(err)
		return
	}
	data, tampered, err := save.Decode(raw)
	if err != nil {
		fail(err)
		return
	}
	g, err := game.Load(data, tampered) // erst prüfen, dann tauschen
	if err != nil {
		fail(err)
		return
	}
	if err := rpgShelveDisk(r.st, id); err != nil {
		fail(err)
		return
	}
	if err := r.st.Install(raw); err != nil {
		fail(err)
		return
	}
	_ = r.st.Unshelve(id)
	r.worlds = nil
	if r.g != nil { // Fundbuch gehört dem Spieler, nicht der Welt
		g.KeepFinds(r.g.S.Finds)
	}
	a.rpgFromHalls(g)
	a.rpgUse(g)
	a.rpgSubmit()
}

// rpgFromHalls: Eisen-Tod auf einem anderen Rechner gilt auch hier.
func (a *App) rpgFromHalls(g *game.Game) {
	if g == nil || g.NeedsHero() {
		return
	}
	for _, rep := range rpgHalls(a.rpg.st) {
		if g.EndFromHall(rep) {
			return
		}
	}
}
