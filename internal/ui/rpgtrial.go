package ui

import (
	"bytes"
	"context"
	"errors"
	"runtime"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/view"
)

// Probespiel im Editor: Testspieler spielen das Abenteuer im Hintergrund.

type rpgTrial struct {
	view.Trial
	open bool
	of   []byte // das Abenteuer, das gespielt wird
	stop context.CancelFunc
}

type rpgTrialMsg struct {
	of  *rpgTrial
	i   int
	r   game.Trial
	err error
}

// rpgTrialGate: so viele Testspieler gleichzeitig, ein Kern bleibt frei.
var rpgTrialGate = make(chan struct{}, min(max(runtime.NumCPU()-1, 1), 3))

// rpgTrialOpen zeigt das Probespiel. Hat sich das Abenteuer seither geändert,
// spielen die Testspieler neu.
func (a *App) rpgTrialOpen() tea.Cmd {
	r := a.rpg
	if !r.edit.Playable() {
		a.flashErr(i18n.T("So lässt sich die Welt noch nicht spielen, siehe Prüfung rechts."))
		return nil
	}
	adv := r.edit.Result()
	of, err := adv.Encode()
	if err != nil {
		a.flashErr(err.Error())
		return nil
	}
	if t := r.trial; t != nil && t.Err == "" && bytes.Equal(t.of, of) {
		t.open = true
		return nil
	}
	return a.rpgTrialStart(of)
}

func (a *App) rpgTrialStart(of []byte) tea.Cmd {
	r := a.rpg
	r.endTrial()
	ctx, stop := context.WithCancel(context.Background())
	t := &rpgTrial{Trial: view.Trial{Runs: make([]*game.Trial, len(game.TrialClasses))}, open: true, of: of, stop: stop}
	r.trial = t
	var cmds []tea.Cmd
	for i, cl := range game.TrialClasses {
		cmds = append(cmds, func() tea.Msg {
			select {
			case rpgTrialGate <- struct{}{}:
				defer func() { <-rpgTrialGate }()
			case <-ctx.Done():
				return nil
			}
			// jeder mit eigener Kopie, im Editor wird derweil weitergebaut
			adv, err := adventure.Decode(of)
			if err != nil {
				return rpgTrialMsg{of: t, i: i, err: err}
			}
			res, err := game.Try(ctx, adv, cl)
			return rpgTrialMsg{of: t, i: i, r: res, err: err}
		})
	}
	return tea.Batch(cmds...)
}

func (r *rpgState) endTrial() {
	if r.trial != nil {
		r.trial.stop()
		r.trial = nil
	}
}

func (a *App) rpgTrialMsg(m rpgTrialMsg) {
	r := a.rpg
	if r == nil || r.trial != m.of || errors.Is(m.err, context.Canceled) {
		return
	}
	if m.err != nil {
		r.trial.Err = i18n.T("Das Probespiel ging nicht: ") + m.err.Error()
		return
	}
	r.trial.Runs[m.i] = &m.r
	if r.trial.Ready() {
		r.trial.stop()
	}
}

func (a *App) rpgTrialKey(key string) tea.Cmd {
	t, e := a.rpg.trial, a.rpg.edit
	n := len(t.Runs) + 1
	switch key {
	case "up", "k":
		t.Sel = (t.Sel + n - 1) % n
	case "down", "j":
		t.Sel = (t.Sel + 1) % n
	case "d":
		if !t.Ready() {
			a.flashErr(i18n.T("Erst müssen alle Testspieler fertig sein."))
			return nil
		}
		if h := game.TrialHard(t.Done()); e.A.Hard != h {
			e.A.Hard, e.Dirty = h, true
			// die Angabe ändert am Spiel nichts, das Ergebnis gilt weiter
			if of, err := e.Result().Encode(); err == nil {
				t.of = of
			}
		}
		a.flashOK(i18n.T("Schwierigkeit übernommen."))
	case "esc", "q", "o":
		t.open = false
	}
	return nil
}
