package ui

import (
	"context"
	"encoding/json"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/save"
	"github.com/db9979/sshtermy/internal/rpg/view"
)

// Tageslauf (Taste D): eine eigene Welt im Regal, für alle gleich. Die
// eigentliche Welt geht so lange ins Regal und kommt danach zurück.

// rpgDailyMsg: Welt des Tages ist fertig.
type rpgDailyMsg struct {
	date string
	g    *game.Game
	err  error
}

// rpgDailyWorld: Kennung des angefangenen Laufs von heute im Regal bzw. ob
// er gerade gespielt wird.
func (a *App) rpgDailyWorld(date string) (id string, active bool) {
	for _, w := range rpgWorldList(a.rpg.st) {
		if w.Meta.Daily == date && w.Meta.Name != "" {
			return w.Meta.ID, w.Active
		}
	}
	return "", false
}

func (a *App) rpgOpenDaily() {
	r := a.rpg
	a.rpgFlush()
	d := &view.Daily{Today: game.DailyDate(time.Now()), Halls: rpgHalls(r.st)}
	if r.round != nil {
		d.Halls = append(d.Halls, r.round.Reports()...)
	}
	id, _ := a.rpgDailyWorld(d.Today)
	d.Running = id != ""
	r.daily = d
}

func (a *App) rpgDailyKey(key string) tea.Cmd {
	r := a.rpg
	d := r.daily
	switch key {
	case "esc", "q", "D":
		if !d.Busy {
			r.daily = nil
		}
	case "left", "h":
		d.Back = min(d.Back+1, view.DailyBack)
	case "right", "l":
		d.Back = max(d.Back-1, 0)
	case "enter", "space":
		if !d.CanStart() {
			return nil
		}
		if id, active := a.rpgDailyWorld(d.Today); id != "" {
			r.daily = nil
			if !active {
				a.rpgSwitch(id)
			}
			return nil
		}
		d.Busy, d.Err = true, ""
		date := d.Today
		return func() tea.Msg {
			g, err := game.NewDaily(context.Background(), date, time.Now())
			return rpgDailyMsg{date: date, g: g, err: err}
		}
	}
	return nil
}

// rpgDailyReady: die laufende Welt ins Regal, der Tageslauf beginnt.
func (a *App) rpgDailyReady(m rpgDailyMsg) {
	r := a.rpg
	if r == nil || r.daily == nil || !r.daily.Busy || r.daily.Today != m.date {
		return // inzwischen geschlossen
	}
	r.daily.Busy = false
	if m.err != nil {
		r.daily.Err = rpgErrText(m.err)
		return
	}
	if !r.active { // geparkt, während die Welt entstand
		return
	}
	a.rpgShelveOther(m.g.S.ID)
	r.daily = nil
	r.g, r.lastAct = m.g, time.Now()
	a.rpgSubmit()
}

// rpgDailyOver: der Lauf ist vorbei und der Bericht gelesen. Zurück in die
// zuletzt gespielte eigene Welt, davor die Bestenliste.
func (a *App) rpgDailyOver() {
	r := a.rpg
	r.finds = r.g.S.Finds
	next := ""
	for _, it := range r.st.Shelf(r.g.S.ID) {
		if m, err := game.Peek(it.Data); err == nil && m.Daily == "" {
			next = it.ID
			break
		}
	}
	if next != "" {
		a.rpgSwitch(next)
	} else {
		r.g, r.setup = nil, newSetup(false)
	}
	a.rpgOpenDaily()
}

// rpgQuitDaily: ein angefangener Tageslauf im Regal wird gelöscht. Der
// Versuch zählt, sonst ließe sich der Tag beliebig oft wiederholen.
func (a *App) rpgQuitDaily(id string) {
	r := a.rpg
	raw, err := r.st.Shelved(id)
	if err != nil {
		return
	}
	data, tampered, err := save.Decode(raw)
	if err != nil {
		return
	}
	g, err := game.Load(data, tampered)
	if err != nil {
		return
	}
	done := g.QuitDaily()
	if len(done) == 0 {
		return
	}
	if r.g != nil {
		r.g.KeepFinds(g.S.Finds)
	}
	if err := rpgToHalls(r.st, done); err != nil {
		a.flashErr(rpgErrText(err))
	}
}

// rpgToHalls: beendete Läufe in die Hallen schreiben.
func rpgToHalls(st *save.Store, done []game.Report) error {
	now := time.Now().UTC()
	for i := range done {
		done[i].At, done[i].Device = now, deviceName()
	}
	return st.UpdateHalls(now, func(old []byte) ([]byte, bool) {
		var list []game.Report
		_ = json.Unmarshal(old, &list)
		list, _ = game.MergeHalls(list, done)
		data, err := json.Marshal(list)
		return data, err == nil
	})
}
