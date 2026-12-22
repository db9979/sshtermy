package ui

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/cellar"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/save"
	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/view"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Eigene Abenteuer: Liste (Taste e bei den Welten) und Welt-Editor. Jedes
// Abenteuer ist eine Datei in <rpg>/abenteuer (save.Adventures).

// rpgForgeMsg: das Land für ein neues Abenteuer ist erzeugt.
type rpgForgeMsg struct {
	seq  int
	seed seed.Seed
	w    *world.World
	err  error
}

func rpgForgeList(st *save.Store) []view.ForgeItem {
	var out []view.ForgeItem
	for _, it := range st.Adventures(adventure.MaxFile) {
		if a, err := adventure.Decode(it.Data); err == nil && a.ID == it.ID {
			out = append(out, view.ForgeItem{A: a, Saved: it.Saved})
		}
	}
	return out
}

func (a *App) rpgOpenForge(id string) {
	r := a.rpg
	f := &view.Forge{List: rpgForgeList(r.st)}
	for i, it := range f.List {
		if it.A.ID == id {
			f.Sel = i
		}
	}
	r.endTrial()
	r.forge, r.edit, r.worlds, r.setup, r.tales, r.create, r.pending, r.forged = f, nil, nil, nil, nil, nil, nil, ""
}

func (a *App) rpgForgeKey(key string) tea.Cmd {
	r := a.rpg
	f := r.forge
	confirm := f.Confirm
	f.Confirm = false
	n := len(f.List)
	switch key {
	case "up", "k":
		f.Sel = max(0, f.Sel-1)
	case "down", "j":
		f.Sel = min(max(0, n-1), f.Sel+1)
	case "esc", "q":
		r.forge = nil
		a.rpgOpenWorlds()
	case "n":
		r.forge = nil
		r.setup = newSetup(true)
		r.setup.Forge = true
	case "e":
		if f.Sel < n {
			a.rpgOpenEdit(f.List[f.Sel].A)
		}
	case "d":
		if f.Sel >= n {
			return nil
		}
		if !confirm {
			f.Confirm = true
			return nil
		}
		if err := r.st.DropAdventure(f.List[f.Sel].A.ID); err != nil {
			a.flashErr(rpgErrText(err))
			return nil
		}
		f.List = rpgForgeList(r.st)
		f.Sel = min(f.Sel, max(0, len(f.List)-1))
	case "enter", "space":
		if f.Sel < n {
			a.rpgPlayAdventure(f.List[f.Sel].A)
		}
	}
	return nil
}

func (a *App) rpgOpenEdit(adv *adventure.Adventure) {
	e, err := adventure.NewEditor(adv)
	if err != nil {
		a.flashErr(i18n.T("Dieses Abenteuer lässt sich nicht öffnen."))
		return
	}
	e.Words = adventure.Words{Step: i18n.T("Neuer Schritt"), Final: i18n.T("Das Finale"), Ending: i18n.T("Das Ende"), Option: i18n.T("Neue Antwort"), Beast: i18n.T("Neue Figur"), Relic: i18n.T("Neuer Gegenstand")}
	a.rpg.edit, a.rpg.forge, a.rpg.setup = e, nil, nil
}

// rpgEditSave speichert den Editor, wenn sich etwas geändert hat.
func (a *App) rpgEditSave() bool {
	r := a.rpg
	if r == nil || r.edit == nil || !r.edit.Dirty {
		return true
	}
	adv := r.edit.Result()
	data, err := adv.Encode()
	if err == nil {
		err = r.st.PutAdventure(adv.ID, data)
	}
	if err != nil {
		a.flashErr(i18n.T("Abenteuer nicht gespeichert: ") + err.Error())
		return false
	}
	r.edit.Dirty = false
	return true
}

func (a *App) rpgEditKey(k tea.KeyPressMsg) tea.Cmd {
	e := a.rpg.edit
	key := k.String()
	if t := a.rpg.trial; t != nil && t.open {
		return a.rpgTrialKey(key)
	}
	if e.Field != adventure.NoField {
		if cmd, ok := a.rpgMuseKey(key); ok {
			return cmd
		}
		if k.Text != "" {
			e.Type(k.Text)
		} else {
			e.Key(key)
		}
		return nil
	}
	if e.Plot != nil || e.Shop != nil || e.Dig != nil {
		e.Key(key)
		return nil
	}
	switch key {
	case "esc", "q":
		if a.rpgEditSave() { // sonst bleibt der Editor offen, nichts geht verloren
			a.rpgOpenForge(e.A.ID)
		}
	case "enter":
		if !e.Playable() {
			a.flashErr(i18n.T("So lässt sich die Welt noch nicht spielen, siehe Prüfung rechts."))
			return nil
		}
		if a.rpgEditSave() {
			a.rpgPlayAdventure(e.Result())
		}
	case "o":
		return a.rpgTrialOpen()
	default:
		e.Key(key)
	}
	return nil
}

// rpgPlayAdventure: neue Welt aus einem Abenteuer, danach Geschichte und Held
// wählen. Die laufende Welt geht erst ins Regal, wenn der Held aufbricht.
func (a *App) rpgPlayAdventure(adv *adventure.Adventure) {
	r := a.rpg
	w, err := adv.Land.World()
	if err == nil {
		var list []adventure.Finding
		list, err = adventure.CheckWorld(context.Background(), w, adv.Story, adv.Cast)
		for _, f := range list {
			if f.Stops {
				a.flashErr(i18n.T("Diese Welt lässt sich noch nicht spielen. Öffne sie mit e und sieh dir die Prüfung an."))
				return
			}
		}
	}
	var g *game.Game
	if err == nil {
		g, err = game.NewModule(adv, game.Normal, time.Now())
	}
	if err != nil {
		a.flashErr(i18n.T("Dieses Abenteuer lässt sich nicht öffnen."))
		return
	}
	r.endTrial()
	r.edit, r.forge, r.setup = nil, nil, nil
	r.pending, r.forged = g, adv.ID
	a.rpgNewHero(true)
}

// rpgForgeStart: Land für ein neues Abenteuer erzeugen.
func (a *App) rpgForgeStart(sd seed.Seed) tea.Cmd {
	r := a.rpg
	ctx, stop := context.WithCancel(context.Background())
	r.genStop = stop
	r.genSeq++
	r.setup.Busy, r.setup.Err = true, ""
	seq, size := r.genSeq, r.setup.Size
	return func() tea.Msg {
		w, err := world.Generate(ctx, sd.Value(), size)
		return rpgForgeMsg{seq: seq, seed: sd, w: w, err: err}
	}
}

func (a *App) rpgForgeReady(m rpgForgeMsg) {
	r := a.rpg
	if r == nil || m.seq != r.genSeq || r.setup == nil || !r.setup.Forge {
		return
	}
	if r.genStop != nil {
		r.genStop()
		r.genStop = nil
	}
	r.setup.Busy = false
	switch {
	case errors.Is(m.err, context.Canceled):
		return
	case m.err != nil:
		r.setup.Err = rpgErrText(m.err)
		return
	}
	a.rpgOpenEdit(&adventure.Adventure{
		ID: fmt.Sprintf("abenteuer-%012x", rand.Uint64()>>16), Title: i18n.T("Mein Abenteuer"), Land: adventure.FromWorld(m.seed, m.w),
	})
	if r.edit != nil {
		r.edit.Dirty = true
	}
}

// rpgForgeMap: kleine Karte zur gewählten Zeile, gemerkt bis zum Wechsel.
func (a *App) rpgForgeMap(p view.Palette) func(i, iw, ih int) []string {
	r := a.rpg
	return func(i, iw, ih int) []string {
		key := fmt.Sprintf("%s %v %d %d %v", r.forge.List[i].A.ID, r.forge.List[i].Saved, iw, ih, p.Bg)
		if r.forgeKey != key {
			w, err := r.forge.List[i].A.Land.World()
			if err != nil {
				return nil
			}
			r.forgeKey, r.forgeMap = key, view.MiniMap(w, iw, ih, p)
		}
		return r.forgeMap
	}
}

// rpgEditClick: Klick auf die Karte des Editors: hingehen und anwenden.
func (a *App) rpgEditClick(gr view.Grid, dx, row int) tea.Cmd {
	if r := a.rpg; r != nil && r.edit != nil && r.edit.Field == adventure.NoField {
		z := max(1, int(gr.Scale))
		if x, y := gr.X0+dx*z, gr.Y0+row*z; r.edit.W.In(x, y) {
			r.edit.Goto(x, y)
			r.edit.Apply()
		}
	}
	return nil
}

// rpgDigClick: Klick in den Gruft-Baukasten: hingehen und bauen.
func (a *App) rpgDigClick(gr view.Grid, dx, row int) tea.Cmd {
	if r := a.rpg; r != nil && r.edit != nil && r.edit.Dig != nil && r.edit.Field == adventure.NoField {
		x, y := gr.X0+(dx-int(gr.OX))/max(1, gr.CW), gr.Y0+(row-int(gr.OY))/max(1, gr.CH)
		if x > 0 && y > 0 && x < cellar.W-1 && y < cellar.H-1 && dx >= int(gr.OX) && row >= int(gr.OY) {
			r.edit.DigGoto(x, y)
			r.edit.DigApply()
		}
	}
	return nil
}
