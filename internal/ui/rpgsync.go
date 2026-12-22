package ui

// Deimelis im Sync: Spielstand und Hallen liegen als eigene verschlüsselte
// Dateien im Archiv-Ordner neben der Sync-Datei (syncx.GetGame/PutGame),
// unabhängig vom Archiv-Schalter und nie im Team-Paket.
//
//   - Hallen: beide Seiten werden vereinigt.
//   - Spielstand: wer seit dem letzten Abgleich (save.SyncBase) weiter-
//     gespielt hat, gewinnt. Haben beide weitergespielt, gewinnt in Eisen
//     der höhere Zug ohne Rückfrage; sonst fragt das Spiel beim Öffnen.
//   - Hochladen geschieht im Hintergrund; übernommen wird ein fremder Stand
//     nur, solange das Spiel hier nicht läuft (sonst beim Parken/Öffnen).

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/save"
	"github.com/db9979/sshtermy/internal/rpg/view"
	"github.com/db9979/sshtermy/internal/syncx"
)

// Kennungen der Spieldateien im Archiv.
const (
	rpgSyncSave  = "spielstand"
	rpgSyncHalls = "hallen"
)

// rpgIncoming: Spielstand von einem anderen Rechner, noch nicht übernommen.
type rpgIncoming struct {
	raw    []byte // Hülle wie auf der Platte
	meta   game.Meta
	device string
}

// rpgSyncDone: Ergebnis des Abgleichs (aus dem Hintergrund).
type rpgSyncDone struct {
	in    *rpgIncoming
	halls bool // Hallen haben Neues bekommen
	err   error
}

// Entscheidungen beim Abgleich.
const (
	rpgKeep = ""     // nichts zu tun
	rpgUp   = "up"   // eigener Stand hoch
	rpgTake = "take" // fremden Stand übernehmen
	rpgAsk  = "ask"  // beide weitergespielt: nachfragen
)

// rpgDecide: wer gewinnt? base ist der Stand beim letzten Abgleich.
func rpgDecide(l, r *game.Meta, base save.SyncBase) string {
	switch {
	case l == nil && r == nil:
		return rpgKeep
	case r == nil:
		return rpgUp
	case l == nil:
		return rpgTake
	}
	if l.ID == r.ID {
		if l.Turn == r.Turn {
			return rpgKeep
		}
		lc := base.ID != l.ID || l.Turn > base.Turn
		rc := base.ID != r.ID || r.Turn > base.Turn
		switch {
		case l.Turn > r.Turn && !rc:
			return rpgUp
		case r.Turn > l.Turn && !lc:
			return rpgTake
		case l.Mode == game.Iron || r.Mode == game.Iron:
			if l.Turn > r.Turn {
				return rpgUp
			}
			return rpgTake
		}
		return rpgAsk
	}
	// verschiedene Welten
	switch {
	case base.ID == r.ID && r.Turn <= base.Turn:
		return rpgUp // hier wurde eine neue Welt angefangen
	case base.ID == l.ID && l.Turn <= base.Turn:
		return rpgTake // dort wurde eine neue Welt angefangen
	}
	return rpgAsk
}

// rpgLocalMeta: Kopfdaten des Spielstands auf der Platte (nil: keiner).
func rpgLocalMeta(st *save.Store) (*game.Meta, []byte) {
	raw, err := st.Raw()
	if err != nil {
		return nil, nil
	}
	data, _, err := save.Decode(raw)
	if err != nil {
		return nil, nil
	}
	m, err := game.Peek(data)
	if err != nil {
		return nil, nil
	}
	return &m, raw
}

// runRPGSync gleicht Spielstand und Hallen ab (läuft im Hintergrund).
func runRPGSync(ctx context.Context, b syncx.Backend, k *syncx.Key, dataDir string) (done rpgSyncDone) {
	ar, ok := b.(syncx.Archiver)
	if !ok {
		return done
	}
	a := ar.Archive()
	st, err := save.Open(dataDir)
	if err != nil {
		done.err = err
		return done
	}
	dev := deviceName()

	// Hallen: vereinigen, in beide Richtungen
	it, err := syncx.GetGame(ctx, a, k, rpgSyncHalls)
	if err != nil {
		done.err = err
		return done
	}
	var remote []game.Report
	if it != nil {
		_ = json.Unmarshal(it.Data, &remote)
	}
	var merged []game.Report
	upHalls := false
	err = st.UpdateHalls(time.Now(), func(old []byte) ([]byte, bool) {
		var local []game.Report
		_ = json.Unmarshal(old, &local)
		var changed bool
		merged, changed = game.MergeHalls(local, remote)
		_, upHalls = game.MergeHalls(remote, local)
		upHalls = upHalls || (it == nil && len(merged) > 0)
		done.halls = changed
		data, _ := json.Marshal(merged)
		return data, changed
	})
	if err != nil {
		done.err = err
		return done
	}
	if upHalls {
		data, _ := json.Marshal(merged)
		if err := syncx.PutGame(ctx, a, k, rpgSyncHalls, data, dev); err != nil {
			done.err = err
			return done
		}
	}

	// Spielstand
	lm, lraw := rpgLocalMeta(st)
	it, err = syncx.GetGame(ctx, a, k, rpgSyncSave)
	if err != nil {
		done.err = err
		return done
	}
	var rm *game.Meta
	var in *rpgIncoming
	if it != nil {
		if data, _, err := save.Decode(it.Data); err == nil {
			if m, err := game.Peek(data); err == nil {
				rm = &m
				in = &rpgIncoming{raw: it.Data, meta: m, device: it.Device}
			}
		}
	}
	switch rpgDecide(lm, rm, st.Base()) {
	case rpgUp:
		if err := syncx.PutGame(ctx, a, k, rpgSyncSave, lraw, dev); err != nil {
			done.err = err
			return done
		}
		_ = st.SetBase(save.SyncBase{ID: lm.ID, Turn: lm.Turn})
	case rpgTake, rpgAsk:
		done.in = in
	default:
		if lm != nil {
			_ = st.SetBase(save.SyncBase{ID: lm.ID, Turn: lm.Turn})
		}
	}
	return done
}

// rpgSyncIn: Ergebnis des Abgleichs übernehmen (Oberfläche).
func (a *App) rpgSyncIn(d rpgSyncDone) {
	if d.err != nil {
		if e := i18n.T("Sync Deimelis: ") + d.err.Error(); e != a.sync.lastErr {
			a.flash(e)
			a.sync.lastErr = e
		}
	}
	if d.in == nil {
		return
	}
	a.rpgIn = d.in
	if r := a.rpg; r == nil || !r.active {
		a.rpgTakeIncoming(nil)
	}
}

// rpgTakeIncoming: fremden Stand übernehmen, wenn er gewinnt. st: Store mit
// eigener Sperre (Spiel wird gerade geöffnet) oder nil. ask: beide Seiten
// haben weitergespielt, das Spiel fragt.
func (a *App) rpgTakeIncoming(st *save.Store) (ask bool) {
	in := a.rpgIn
	if in == nil {
		return false
	}
	if st == nil {
		if a.rpg != nil {
			st = a.rpg.st
		} else {
			var err error
			if st, err = save.Open(a.st.Dir); err != nil {
				return false
			}
		}
	}
	lm, _ := rpgLocalMeta(st)
	switch rpgDecide(lm, &in.meta, st.Base()) {
	case rpgTake:
		if rpgInstall(st, in) != nil {
			return false // anderes Fenster spielt: später
		}
		_ = st.SetBase(save.SyncBase{ID: in.meta.ID, Turn: in.meta.Turn})
		a.rpgIn = nil
		if a.rpg != nil {
			a.rpg.g = nil // beim Fortsetzen neu von der Platte
		}
		a.flash(fmt.Sprintf(i18n.T("Deimelis: Stand von %s übernommen"), in.device))
	case rpgAsk:
		return true
	default:
		a.rpgIn = nil
	}
	return false
}

// rpgConflictKey: Entscheidung bei zwei Ständen (1 hier, 2 dort, Esc später).
func (a *App) rpgConflictKey(key string) tea.Cmd {
	r := a.rpg
	in := a.rpgIn
	if in == nil {
		r.conflict = false
		return nil
	}
	switch key {
	case "1", "h", "left":
		// eigenen Stand behalten: der fremde gilt als gesehen, der eigene
		// bekommt einen höheren Zug und geht beim nächsten Abgleich hoch
		_ = r.st.SetBase(save.SyncBase{ID: in.meta.ID, Turn: in.meta.Turn})
		if m, _ := rpgLocalMeta(r.st); m != nil && m.ID != in.meta.ID {
			rpgShelveNewer(r.st, in.meta, in.raw) // andere Welt: ins Regal
		}
		if r.g != nil && r.g.S.ID == in.meta.ID && r.g.S.Turn <= in.meta.Turn {
			r.g.S.Turn = in.meta.Turn + 1
		}
		a.rpgSubmit()
		a.rpgIn, r.conflict = nil, false
		return a.scheduleSync(syncDebounce)
	case "2", "l", "right":
		if r.w != nil {
			r.w.Flush()
		}
		if err := rpgInstall(r.st, in); err != nil {
			a.flashErr(rpgErrText(err))
			return nil
		}
		_ = r.st.SetBase(save.SyncBase{ID: in.meta.ID, Turn: in.meta.Turn})
		a.rpgIn, r.conflict = nil, false
		g, err := rpgLoad(r.st)
		if err != nil || g == nil {
			a.flashErr(rpgErrText(err))
			return nil
		}
		a.rpgUse(g)
		g.Synced(in.device)
		a.rpgSubmit()
	case "esc":
		r.conflict = false // weiter mit dem eigenen Stand, beim nächsten Abgleich wieder
	}
	return nil
}

// rpgConflictView: beide Stände nebeneinander.
func (a *App) rpgConflictView() view.Conflict {
	c := view.Conflict{Remote: a.rpgIn.meta, Device: a.rpgIn.device}
	if m, _ := rpgLocalMeta(a.rpg.st); m != nil {
		c.Local = *m
	}
	if g := a.rpg.g; g != nil {
		if data, err := g.Marshal(); err == nil {
			if m, err := game.Peek(data); err == nil {
				c.Local = m
			}
		}
	}
	return c
}
