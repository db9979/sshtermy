package ui

import (
	"context"
	"errors"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/pairsync"
)

// Neuen Rechner per Code koppeln (Vorschlag 13): Der Rechner mit Sync zeigt
// einen Code, der neue tippt ihn ein und bekommt Ort, Zugang und
// Sync-Schlüssel verschlüsselt (pairsync). Gespeichert wird erst im
// Sync-Assistenten, damit man den Ort auf dem neuen Rechner prüfen kann.

type pairHostDoneMsg struct {
	hello pairsync.Hello
	err   error
}

type pairGuestDoneMsg struct {
	offer pairsync.Offer
	err   error
}

// pairHostTitle erkennt den Warte-Dialog wieder.
func pairHostTitle() string { return i18n.T("Neuen Rechner koppeln") }

// openPairHost zeigt den Code und wartet auf den neuen Rechner.
func (a *App) openPairHost() tea.Cmd {
	cfg := a.st.SyncConfig()
	if !cfg.Enabled() {
		a.flash(i18n.T("Erst den Sync einrichten (y), dann kann ein neuer Rechner dazukommen"))
		return nil
	}
	code := pairsync.NewCode()
	h, err := pairsync.Listen(code)
	if err != nil {
		a.flashErr(humanErr(err))
		return nil
	}
	home, _ := os.UserHomeDir()
	offer := pairsync.Offer{From: deviceName(), OS: domain.ThisOS(), Cfg: pairsync.Portable(cfg, home)}
	ctx, cancel := context.WithCancel(context.Background())
	a.modal = &modal{kind: mBusy, title: pairHostTitle(),
		body: i18n.T("Am neuen Rechner: Strg+Leertaste → „Diesen Rechner mit dem Sync koppeln …“ und diesen Code eingeben:") +
			"\n\n      " + a.s.Accent.Render(code.String()) + "\n\n" +
			i18n.T("Gilt 10 Minuten und für genau einen Versuch, beide Rechner im selben Netz. Esc bricht ab."),
		stop: func() { cancel(); h.Close() }}
	return func() tea.Msg {
		defer cancel()
		hello, err := h.Serve(ctx, offer)
		return pairHostDoneMsg{hello, err}
	}
}

func (a *App) pairHostDone(m pairHostDoneMsg) tea.Cmd {
	if a.modal != nil && a.modal.kind == mBusy && a.modal.title == pairHostTitle() {
		a.modal = nil
	}
	switch {
	case errors.Is(m.err, context.Canceled):
		return nil
	case errors.Is(m.err, context.DeadlineExceeded):
		a.flash(i18n.T("Koppeln: Code abgelaufen, bitte neu anfordern"))
	case errors.Is(m.err, pairsync.ErrWrongCode):
		a.flashErr(i18n.T("Koppeln: falscher Code, die Einladung ist jetzt zu (bitte neu anfordern)"))
	case m.err != nil:
		a.flashErr(i18n.T("Koppeln: ") + humanErr(m.err))
	default:
		name := m.hello.Device
		if name == "" {
			name = i18n.T("Der neue Rechner")
		}
		a.flashOK(i18n.F("„%s“ hat die Sync-Einstellungen bekommen und gleicht nach dem Speichern mit ab", name))
	}
	return nil
}

// openPairGuest fragt den Code und holt die Sync-Einstellungen.
func (a *App) openPairGuest() tea.Cmd {
	a.modal = inputModal(i18n.T("Diesen Rechner mit dem Sync koppeln"),
		i18n.T("Am Rechner mit Sync: Strg+Leertaste → „Neuen Rechner koppeln (Code zeigen) …“. Den Code hier eingeben, z. B. 42-taube-kompass-ofen."),
		"", func(v string) tea.Cmd {
			code, err := pairsync.ParseCode(v)
			if err != nil {
				a.flashErr(err.Error())
				return nil
			}
			ctx, cancel := context.WithTimeout(context.Background(), pairsync.TTL)
			a.modal = &modal{kind: mBusy, title: i18n.T("Koppeln"), body: i18n.T("Suche den Rechner im lokalen Netz …"), stop: cancel}
			hello := pairsync.Hello{Device: deviceName(), OS: domain.ThisOS()}
			return func() tea.Msg {
				defer cancel()
				o, err := pairsync.Join(ctx, code, hello)
				if ctx.Err() == context.Canceled {
					err = context.Canceled
				}
				return pairGuestDoneMsg{o, err}
			}
		})
	a.modal.in.Placeholder = "42-taube-kompass-ofen"
	return nil
}

func (a *App) pairGuestDone(m pairGuestDoneMsg) tea.Cmd {
	if a.modal != nil && a.modal.kind == mBusy && a.modal.title == i18n.T("Koppeln") {
		a.modal = nil
	}
	if errors.Is(m.err, context.Canceled) {
		return nil
	}
	if m.err != nil {
		a.flashErr(i18n.T("Koppeln: ") + humanErr(m.err))
		return nil
	}
	cfg := pairedConfig(m.offer.Cfg)
	cmd := a.openSyncWith(cfg, true)
	a.flashOK(i18n.F("Sync-Einstellungen von „%s“ übernommen: Ort prüfen, dann Strg+S", m.offer.From))
	return cmd
}

// pairedConfig: Ordner unter ~ auf diesen Rechner übertragen; gibt es ihn
// hier nicht (anderes System, anderer Cloud-Pfad), schlägt der Assistent
// einen vor.
func pairedConfig(c domain.SyncConfig) domain.SyncConfig {
	if c.Backend == domain.SyncFolder && c.Folder != "" {
		home, _ := os.UserHomeDir()
		c.Folder = domain.ExpandKeyPath(c.Folder, home)
		if st, err := os.Stat(c.Folder); err != nil || !st.IsDir() {
			c.Folder = ""
		}
	}
	return c
}
