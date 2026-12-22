package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/round"
	"github.com/db9979/sshtermy/internal/rpg/view"
	"github.com/db9979/sshtermy/internal/rpglink"
	"github.com/db9979/sshtermy/internal/syncx"
)

// Runde (Taste N): Mitspieler über einen gemeinsamen Ordner oder per
// Flaschenpost (internal/rpg/round). Der Abgleich läuft neben dem Spiel und
// hält es nie auf.

const (
	rpgRoundAAD   = "sshtermy/v1/deimelis/runde"
	rpgRoundEvery = 5 * time.Minute
	rpgRoundSoon  = 15 * time.Second // nach einer eigenen Änderung
	rpgRoundLimit = 45 * time.Second
)

// rpgRoundMsg: Abgleich fertig.
type rpgRoundMsg struct {
	key string
	out round.Round
	err error
}

// rpgLoadRound: Runde dieses Rechners lesen (nil: keine).
func (a *App) rpgLoadRound() {
	r := a.rpg
	r.round = nil
	raw := r.st.Round()
	if raw == nil {
		return
	}
	data, err := a.st.V.OpenBlob(raw, []byte(rpgRoundAAD))
	if err != nil {
		return
	}
	if rd, err := rpglink.Parse(data); err == nil {
		r.round = rd
	}
}

// rpgSaveRound: Runde verschlüsselt ablegen.
func (a *App) rpgSaveRound() {
	r := a.rpg
	var raw []byte
	if r.round != nil {
		data, err := r.round.Marshal()
		if err == nil {
			raw, err = a.st.V.SealBlob(data, []byte(rpgRoundAAD))
		}
		if err != nil {
			a.flashErr(i18n.T("Runde nicht gespeichert: ") + humanErr(err))
			return
		}
	}
	if err := r.st.SetRound(raw); err != nil {
		a.flashErr(i18n.T("Runde nicht gespeichert: ") + humanErr(err))
	}
}

// rpgShareRound: eigenen Stand eintragen: lebender Held, beendete Läufe,
// Erfolge, besuchte Spuren. Merkt sich, ob etwas neu ist.
func (a *App) rpgShareRound() {
	r := a.rpg
	if r == nil || r.round == nil {
		return
	}
	me := &r.round.Me
	before, _ := json.Marshal(me)
	at := me.At
	r.round.Share(rpgHalls(r.st))
	if g := r.g; g != nil {
		r.round.MarkRead(g.S.Met, at)
		if g.S.Daily == "" {
			me.Now = nil
			if !g.NeedsHero() {
				h := &g.S.Hero
				me.Now = &game.Shade{ID: "jetzt", Name: h.Name, Race: h.Race, Class: h.Class, Level: h.Level, Day: g.Day(), Place: g.NearPlace(), Player: me.Name}
			}
		}
		_, me.Trophies = g.Trophies()
	}
	me.Marks = round.JoinMarks(me.Marks, a.rpgLibrary().Marks(round.MaxMarks))
	me.At = at
	if after, _ := json.Marshal(me); string(after) != string(before) {
		me.At = time.Now().UTC()
		r.roundDirty = true
		a.rpgSaveRound()
	}
}

// rpgPlaceTraces: Spuren der anderen in die laufende Welt stellen.
func (a *App) rpgPlaceTraces() {
	r := a.rpg
	if r == nil || r.g == nil || r.g.S.UI.Screen == game.ScrTrace && len(r.g.Traces()) > 0 {
		return
	}
	if r.round == nil {
		r.g.SetTraces(nil, nil)
		return
	}
	r.g.SetTraces(r.round.Shades(), r.round.Notes())
}

// rpgRoundTick: Abgleich anstoßen, wenn es Zeit ist (nach jeder Nachricht).
func (a *App) rpgRoundTick() tea.Cmd {
	r := a.rpg
	if r != nil && r.round != nil && r.g != r.traced && (r.g == nil || !r.g.NeedsHero()) {
		r.traced = r.g // andere Welt oder neuer Held: Spuren neu verteilen
		a.rpgPlaceTraces()
	}
	if r == nil || r.round == nil || r.roundBusy || r.round.Loc == "" || a.lock != nil {
		return nil
	}
	since := time.Since(r.roundTry)
	if since < rpgRoundSoon || since < rpgRoundEvery && !r.roundDirty || !r.active && !r.roundDirty {
		return nil
	}
	return a.rpgRoundSync()
}

// rpgRoundSync: Abgleich jetzt starten.
func (a *App) rpgRoundSync() tea.Cmd {
	r := a.rpg
	if r == nil || r.round == nil || r.roundBusy || r.round.Loc == "" {
		return nil
	}
	a.rpgShareRound()
	r.roundBusy, r.roundDirty, r.roundTry = true, false, time.Now()
	rd := *r.round
	return func() tea.Msg {
		ctx, stop := context.WithTimeout(context.Background(), rpgRoundLimit)
		defer stop()
		out, err := rpglink.Sync(ctx, rd, time.Now().UTC())
		return rpgRoundMsg{key: rd.Key, out: out, err: err}
	}
}

// rpgRoundReady: Ergebnis des Abgleichs übernehmen und Neues melden.
func (a *App) rpgRoundReady(m rpgRoundMsg) {
	r := a.rpg
	if r == nil {
		return
	}
	r.roundBusy = false
	if r.round == nil || r.round.Key != m.key {
		return
	}
	if m.err != nil {
		r.round.Err = i18n.T("Kein Abgleich: ") + humanErr(m.err)
		r.roundDirty = false // nicht im Sekundentakt weiter versuchen
		if d := r.rounds; d != nil {
			d.Err = r.round.Err
		}
		return
	}
	a.rpgRoundNews(func() { r.round.Adopt(m.out) })
	if d := r.rounds; d != nil && d.Tab == view.RoundSetup {
		d.Msg, d.Err = i18n.T("Abgeglichen"), ""
	}
}

// rpgRoundNews: Änderung an der Runde übernehmen und sagen, was Neues kam.
func (a *App) rpgRoundNews(change func()) {
	r := a.rpg
	r.round.Err = ""
	parcels := map[string]bool{}
	for _, p := range r.round.Incoming() {
		parcels[p.ID] = true
	}
	shades := map[string]bool{}
	for _, s := range r.round.Shades() {
		shades[s.ID] = true
	}
	first := len(r.round.Friends) == 0
	change()
	a.rpgSaveRound()
	a.rpgPlaceTraces()
	if !r.active {
		return
	}
	for _, p := range r.round.Incoming() {
		if !parcels[p.ID] {
			a.pushToast(toastOK, fmt.Sprintf(i18n.T("Ein Rabe von %s wartet in der nächsten Siedlung (N)"), p.From))
			break
		}
	}
	if first {
		return // beim Beitritt nicht alle alten Tode melden
	}
	for _, s := range r.round.Shades() {
		if !shades[s.ID] && s.End == game.EndDeath {
			a.pushToast(toastOK, fmt.Sprintf(i18n.T("%s von %s ist gefallen. Das Grab steht in deiner Welt."), s.Name, s.Player))
			break
		}
	}
}

func (a *App) rpgOpenRound() tea.Cmd {
	r := a.rpg
	r.rounds = &view.Round{R: r.round, Folders: syncx.SuggestFolders()}
	if r.round == nil {
		if r.g != nil && len(r.rounds.Folders) > 0 {
			r.rounds.Loc = r.rounds.Folders[0]
		}
		return nil
	}
	a.rpgPlaceTraces()
	if r.round.Err != "" {
		r.rounds.Err = r.round.Err
	}
	return a.rpgRoundSync()
}

// rpgRoundView: Stand für die Anzeige.
func (a *App) rpgRoundView() view.Round {
	d := *a.rpg.rounds
	d.R, d.Busy, d.Now = a.rpg.round, a.rpg.roundBusy, time.Now()
	d.Where = rpglink.HideLoc(d.Loc)
	if d.R != nil {
		d.Where = rpglink.HideLoc(d.R.Loc)
	}
	return d
}

func (a *App) rpgRoundPaste(s string) tea.Cmd {
	d := a.rpg.rounds
	switch d.Edit {
	case view.RoundInfo:
		return nil
	case view.RoundUncork:
		d.Input = s
		return a.rpgRoundDone()
	}
	a.rpgRoundType(s)
	return nil
}

func (a *App) rpgRoundType(s string) {
	d := a.rpg.rounds
	limit := map[view.RoundKind]int{view.RoundName: round.NameLen, view.RoundWrite: round.TextLen, view.RoundCode: 24, view.RoundLoc: 300, view.RoundUncork: 1 << 16}[d.Edit]
	for _, c := range s {
		if len([]rune(d.Input)) >= limit {
			return
		}
		if c >= ' ' && c != 0x7f {
			d.Input += string(c)
		}
	}
}

func (a *App) rpgRoundKey(k tea.KeyPressMsg) tea.Cmd {
	r := a.rpg
	d := r.rounds
	d.R = r.round
	key := k.String()
	if d.Edit != view.RoundInfo {
		switch key {
		case "esc":
			d.Edit, d.Input = view.RoundInfo, ""
		case "enter":
			return a.rpgRoundDone()
		case "backspace":
			if rs := []rune(d.Input); len(rs) > 0 {
				d.Input = string(rs[:len(rs)-1])
			}
		case "ctrl+u":
			d.Input = ""
		default:
			a.rpgRoundType(k.Text)
		}
		return nil
	}
	n := len(d.Rows(r.g))
	row := d.Row(r.g)
	if key != "enter" && key != "space" {
		d.Confirm = false
	}
	switch key {
	case "esc", "q", "N":
		r.rounds = nil
	case "up", "k":
		d.Sel = max(0, min(d.Sel, n-1)-1)
	case "down", "j":
		d.Sel = min(d.Sel+1, n-1)
	case "tab":
		a.rpgRoundTab(d.Tab + 1)
	case "shift+tab":
		a.rpgRoundTab(d.Tab - 1)
	case "left", "right":
		step := 1
		if key == "left" {
			step = -1
		}
		switch {
		case d.R == nil && row.Kind == view.RoundLoc && len(d.Folders) > 0:
			d.Loc = d.Folders[cycle(max(0, slices.Index(d.Folders, d.Loc)), step, len(d.Folders))]
		case d.R != nil && d.Tab == view.RoundParcels && len(d.R.Friends) > 0:
			d.To = cycle(d.To, step, len(d.R.Friends))
		}
	case "enter", "space":
		return a.rpgRoundDo(row)
	}
	return nil
}

func (a *App) rpgRoundTab(i int) {
	d := a.rpg.rounds
	if a.rpg.round == nil {
		return
	}
	d.Tab, d.Sel, d.Msg, d.Err, d.Confirm = (i+view.RoundTabs)%view.RoundTabs, 0, "", "", false
}

// rpgRoundPick: Klick auf Reiter tab oder Zeile i.
func (a *App) rpgRoundPick(tab, i int) tea.Cmd {
	d := a.rpg.rounds
	switch {
	case d.Edit != view.RoundInfo:
		return nil
	case tab >= 0:
		a.rpgRoundTab(tab)
	case d.Sel == i:
		return a.pressKey("Enter")
	default:
		d.Sel, d.Confirm = i, false
	}
	return nil
}

// rpgRoundDo: Enter auf einer Zeile.
func (a *App) rpgRoundDo(x view.RoundRow) tea.Cmd {
	r := a.rpg
	d := r.rounds
	d.Msg, d.Err = "", ""
	fail := func(err error) { d.Err = humanErr(err) }
	switch x.Kind {
	case view.RoundName, view.RoundCode, view.RoundLoc, view.RoundWrite, view.RoundUncork:
		d.Edit = x.Kind
		switch {
		case x.Kind == view.RoundName:
			d.Input = d.Name
		case x.Kind == view.RoundCode:
			d.Input = d.Code
		case x.Kind == view.RoundLoc && d.R == nil:
			d.Input = d.Loc
		case x.Kind == view.RoundLoc:
			d.Input = d.R.Loc
		default:
			d.Input = ""
		}
	case view.RoundGo:
		return a.rpgRoundJoin()
	case view.RoundFriend:
		if s, ok := view.FriendSaga(r.round.Friends[x.I]); ok {
			r.saga = &view.Saga{R: s.Report()}
		}
	case view.RoundIn:
		in := r.round.Incoming()
		if x.I >= len(in) || r.g == nil {
			return nil
		}
		if !r.g.CanCollect() {
			d.Err = i18n.T("Raben landen nur in Siedlungen.")
			return nil
		}
		p := in[x.I]
		if !r.g.Collect(p.Item, p.From) {
			d.Err = i18n.T("Dein Gepäck ist voll.")
			return nil
		}
		r.round.Me.Got, r.round.Me.At = append(r.round.Me.Got, p.ID), time.Now().UTC()
		d.Msg = fmt.Sprintf(i18n.T("Von %s: %s"), p.From, view.ItemName(p.Item))
		a.rpgRoundMoved()
	case view.RoundItem:
		to, ok := d.Recipient()
		if err := r.round.CanSend(time.Now()); err != nil {
			fail(err)
			return nil
		}
		if !ok || r.g == nil || !r.g.CanParcel(x.I) {
			d.Err = i18n.T("Das geht nur in einer Siedlung und nicht mit mythischen Stücken.")
			return nil
		}
		it, ok := r.g.SendParcel(x.I, to.Name)
		if !ok {
			return nil
		}
		r.round.Send(it, to.ID, time.Now().UTC())
		d.Msg = fmt.Sprintf(i18n.T("Der Rabe trägt %s zu %s."), view.ItemName(it), to.Name)
		d.Sel = 0
		a.rpgRoundMoved()
	case view.RoundCopy:
		return a.rpgRoundCopy(r.round.Code, i18n.T("Rundencode kopiert"))
	case view.RoundBottle:
		a.rpgShareRound()
		s, err := rpglink.Bottle(r.round)
		if err != nil {
			fail(err)
			return nil
		}
		return a.rpgRoundCopy(s, fmt.Sprintf(i18n.T("Flaschenpost kopiert (%d Zeichen). Jetzt im Chat einfügen."), len(s)))
	case view.RoundSync:
		if r.round.Loc == "" {
			d.Err = i18n.T("Noch kein Ordner gewählt.")
			return nil
		}
		return a.rpgRoundSync()
	case view.RoundLeave:
		if !d.Confirm {
			d.Confirm = true
			return nil
		}
		r.round = nil
		a.rpgSaveRound()
		a.rpgPlaceTraces()
		r.rounds = &view.Round{Folders: d.Folders}
	}
	return nil
}

// rpgRoundMoved: Gepäck und Runde haben sich geändert: beides sichern.
func (a *App) rpgRoundMoved() {
	a.rpgFlush()
	a.rpgSaveRound()
	a.rpg.roundDirty = true
}

func (a *App) rpgRoundCopy(s, msg string) tea.Cmd {
	go func() { _ = clipWrite(s) }()
	a.rpg.rounds.Msg = msg
	return tea.SetClipboard(s)
}

// rpgRoundJoin: Runde gründen oder beitreten.
func (a *App) rpgRoundJoin() tea.Cmd {
	r := a.rpg
	d := r.rounds
	founded := strings.TrimSpace(d.Code) == ""
	rd, err := rpglink.New(d.Code, d.Name)
	if err != nil {
		d.Err = humanErr(err)
		return nil
	}
	rd.Loc = strings.TrimSpace(d.Loc)
	if rd.Loc != "" {
		if _, err := rpglink.Open(rd.Loc); err != nil {
			d.Err = humanErr(err)
			return nil
		}
	}
	r.round = rd
	a.rpgSaveRound()
	r.roundTry = time.Time{}
	r.rounds = &view.Round{R: rd, Folders: d.Folders, Tab: view.RoundSetup}
	r.rounds.Msg = i18n.T("Du bist dabei.")
	if founded {
		r.rounds.Msg = i18n.T("Runde gegründet. Kopiere den Code für deine Freunde.")
	}
	a.rpgShareRound()
	return a.rpgRoundSync()
}

// rpgRoundDone: Eingabe fertig.
func (a *App) rpgRoundDone() tea.Cmd {
	r := a.rpg
	d := r.rounds
	kind, in := d.Edit, d.Input
	d.Edit, d.Input, d.Msg, d.Err = view.RoundInfo, "", "", ""
	switch kind {
	case view.RoundName:
		d.Name = round.Clean(in, round.NameLen)
		d.Sel++
	case view.RoundCode:
		d.Code = strings.TrimSpace(in)
		if d.Code != "" {
			code, err := round.NormCode(d.Code)
			if err != nil {
				d.Err = humanErr(err)
				return nil
			}
			d.Code = code
		}
		d.Sel++
	case view.RoundLoc:
		in = strings.TrimSpace(in)
		if d.R == nil {
			d.Loc = in
			d.Sel++
			return nil
		}
		if in != "" {
			if _, err := rpglink.Open(in); err != nil {
				d.Err = humanErr(err)
				return nil
			}
		}
		r.round.Loc, r.round.Err = in, ""
		a.rpgSaveRound()
		return a.rpgRoundSync()
	case view.RoundWrite:
		hero := ""
		if r.g != nil && !r.g.NeedsHero() {
			hero = r.g.S.Hero.Name
		}
		if r.round.Write(in, hero, time.Now().UTC()) {
			d.Msg = i18n.T("Der Stein ist beschrieben.")
			r.roundDirty = true
			a.rpgSaveRound()
		}
	case view.RoundUncork:
		var who string
		var err error
		a.rpgRoundNews(func() { who, err = rpglink.Uncork(r.round, in) })
		if err != nil {
			d.Err = humanErr(err)
			return nil
		}
		d.Msg = fmt.Sprintf(i18n.T("Flaschenpost von %s geöffnet."), who)
	}
	return nil
}
