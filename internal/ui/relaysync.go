package ui

import (
	"context"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/relay"
)

// Vermittler im Sync: Adresse, Name und Zertifikat gehen mit, der
// Geräteschlüssel nie. Ein anderer Rechner sieht den Vermittler als
// „bekannt, nicht gekoppelt“ und kann
//
//   - über den Sync anfragen: ein Rechner mit Verwaltungsrecht holt beim
//     nächsten Abgleich eine Kopplungszeile (10 Minuten gültig) und legt sie
//     verschlüsselt in die Sync-Datei, der anfragende Rechner koppelt sich
//     damit selbst. Jeder Rechner bleibt beim Vermittler einzeln sperrbar.
//   - oder wie bisher eine Kopplungszeile einfügen.
//
// In beiden Fällen bekommt der Vermittler dieselbe ID wie auf den anderen
// Rechnern, damit gesyncte Verbindungen über ihn (Connection.RelayID) passen.

// relayAskStep: nach jedem Abgleich offene Anfragen bearbeiten.
func (a *App) relayAskStep() tea.Cmd {
	if a.relayAskBusy == nil {
		a.relayAskBusy = map[string]bool{}
	}
	me := deviceName()
	var cmds []tea.Cmd
	for _, q := range a.st.RelayAsks() {
		if q.Done || a.relayAskBusy[q.Key()] {
			continue
		}
		mine := strings.EqualFold(q.Device, me)
		switch {
		case !mine && q.Line == "":
			if r, ok := a.st.Relay(q.RelayID); ok && r.Admin {
				cmds = append(cmds, a.answerRelayAsk(r, q))
			}
		case mine && q.Line != "":
			if _, ok := a.st.Relay(q.RelayID); ok {
				q.Done, q.At = true, time.Now().UTC()
				_ = a.st.PutRelayAsk(q)
				continue
			}
			cmds = append(cmds, a.pairFromAsk(q))
		}
	}
	return tea.Batch(cmds...)
}

// answerRelayAsk: als Rechner mit Verwaltungsrecht eine Kopplungszeile holen.
func (a *App) answerRelayAsk(r domain.Relay, q domain.RelayAsk) tea.Cmd {
	a.relayAskBusy[q.Key()] = true
	return func() tea.Msg {
		cl, _, err := a.relayClient(r.ID)
		line := ""
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			line, err = cl.NewPairLine(ctx, relay.CodeClient)
			cancel()
		}
		return relayMsg{func(a *App) tea.Cmd {
			delete(a.relayAskBusy, q.Key())
			q.At, q.By = time.Now().UTC(), deviceName()
			if err != nil {
				q.Err = humanErr(err)
			} else {
				q.Line, q.Err = domain.Secret(line), ""
			}
			_ = a.st.PutRelayAsk(q)
			if err == nil {
				a.flash(i18n.T("Vermittler „") + r.Name + i18n.T("“: Kopplungscode für ") + q.Device + i18n.T(" in den Sync gelegt"))
			}
			return a.scheduleSync(syncDebounce)
		}}
	}
}

// pairFromAsk: mit der Zeile aus dem Sync selbst koppeln.
func (a *App) pairFromAsk(q domain.RelayAsk) tea.Cmd {
	a.relayAskBusy[q.Key()] = true
	info := domain.RelayInfo{ID: q.RelayID}
	for _, x := range a.st.RelayInfos() {
		if x.ID == q.RelayID {
			info = x
		}
	}
	device := deviceName()
	return func() tea.Msg {
		pl, err := relay.ParseLine(q.Line.Reveal())
		var pr relay.PairResult
		var cl *relay.Client
		if err == nil {
			cl, err = relay.NewClient(pl.Base, "", pl.FP)
		}
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			pr, err = cl.Pair(ctx, pl.Code, device)
			cancel()
		}
		return relayMsg{func(a *App) tea.Cmd {
			delete(a.relayAskBusy, q.Key())
			q.At = time.Now().UTC()
			if err != nil {
				// Code abgelaufen o. Ä.: neu anfragen
				q.Line, q.Err = "", humanErr(err)
				_ = a.st.PutRelayAsk(q)
				return a.scheduleSync(syncDebounce)
			}
			kind := orDefault(pr.Kind, orDefault(info.Kind, relay.KindSSHTermy))
			r, err := a.st.UpsertRelay(domain.Relay{ID: q.RelayID, Name: orDefault(info.Name, orDefault(pr.Name, cl.Base)), Kind: kind,
				Base: cl.Base, FP: pl.FP, Key: domain.Secret(pr.Key), Device: device, Admin: pr.Admin})
			if err != nil {
				a.flashErr(humanErr(err))
				return nil
			}
			q.Done, q.Line, q.Err = true, "", ""
			_ = a.st.PutRelayAsk(q)
			a.pushToast(toastOK, i18n.T("Gekoppelt mit Vermittler „")+r.Name+i18n.T("“ (über den Sync)"))
			return nil
		}}
	}
}

// askRelayViaSync: Kopplung für diesen Rechner anfragen.
func (a *App) askRelayViaSync(info domain.RelayInfo) tea.Cmd {
	if !a.st.SyncConfig().Enabled() {
		a.flash(i18n.T("Dafür muss der Sync eingerichtet sein"))
		return nil
	}
	if err := a.st.PutRelayAsk(domain.RelayAsk{RelayID: info.ID, Device: deviceName(), At: time.Now().UTC()}); err != nil {
		a.flashErr(humanErr(err))
		return nil
	}
	a.flash(i18n.T("Angefragt: Ein Rechner mit Verwaltungsrecht für „") + info.Name + i18n.T("“ holt beim nächsten Abgleich den Code, dann koppelt sich dieser Rechner selbst"))
	return a.scheduleSync(syncDebounce)
}

// relayAskState: Stand der eigenen Anfrage für das Menü.
func (a *App) relayAskState(id string) string {
	for _, q := range a.st.RelayAsks() {
		if q.RelayID != id || !strings.EqualFold(q.Device, deviceName()) || q.Done {
			continue
		}
		if q.Err != "" {
			return i18n.T("Fehler: ") + q.Err
		}
		return i18n.T("angefragt ") + ago(q.At)
	}
	return ""
}

// relayInfoItems: Menüeinträge für Vermittler, die nur aus dem Sync bekannt sind.
func (a *App) relayInfoItems() []menuItem {
	var items []menuItem
	for _, info := range a.st.RelayInfos() {
		hint := orDefault(a.relayAskState(info.ID), i18n.T("über Sync"))
		items = append(items,
			menuItem{label: i18n.T("Koppeln (anderer Rechner holt den Code): ") + info.Name, hint: hint, sep: len(items) == 0,
				run: func() tea.Cmd { return a.askRelayViaSync(info) }},
			menuItem{label: i18n.T("Koppeln mit Kopplungszeile: ") + info.Name, hint: info.Base,
				run: func() tea.Cmd { return a.openRelayFormFor(info) }},
			menuItem{label: i18n.T("Auf allen Rechnern vergessen: ") + info.Name, hint: i18n.T("Sync"), run: func() tea.Cmd {
				a.modal = confirmModal(i18n.T("Vermittler vergessen?"),
					i18n.T("„")+info.Name+i18n.T("“ verschwindet aus der Liste aller Rechner, die ihn nicht gekoppelt haben. Gekoppelte Rechner behalten ihn."),
					func() tea.Cmd {
						if err := a.st.ForgetRelayInfo(info.ID); err != nil {
							a.flashErr(humanErr(err))
						}
						return nil
					})
				return nil
			}})
	}
	return items
}

// openRelayFormFor: Kopplungsformular für einen Vermittler aus dem Sync.
func (a *App) openRelayFormFor(info domain.RelayInfo) tea.Cmd {
	cmd := a.openRelayForm()
	a.relayPairID = info.ID
	return cmd
}

// relayIDFor: ID für eine neue Kopplung (gleiche Adresse wie ein Vermittler
// aus dem Sync → dessen ID, sonst neu).
func (a *App) relayIDFor(base string) string {
	if id := a.relayPairID; id != "" {
		return id
	}
	for _, x := range a.st.RelayInfos() {
		if strings.EqualFold(strings.TrimRight(x.Base, "/"), strings.TrimRight(base, "/")) {
			return x.ID
		}
	}
	return ""
}
