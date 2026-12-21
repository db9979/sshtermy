package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
)

// Tab bei exit schließen: Endet die Shell sauber (exit, logout, Strg+D,
// lokale Shell beendet), geht der Tab gleich zu – wie in jedem anderen
// Terminal. Bricht die Leitung ab, bleibt er mit Meldung stehen (⏎ verbindet
// neu). Der letzte Tab führt zurück in den Manager. Geschlossene Tabs holt
// „Tabs zurück“ wieder (closedtabs.go).

// exitGrace: Endet eine Sitzung so kurz nach dem Aufbau von selbst (z. B.
// „This account is currently not available“), bleibt der Tab offen, damit
// die Meldung lesbar ist.
const exitGrace = 3 * time.Second

func (a *App) closeTabOnExit() bool { return a.st == nil || !a.st.Settings().KeepTabOnExit }

func (a *App) toggleCloseTabOnExit() tea.Cmd {
	on := !a.closeTabOnExit()
	if err := a.st.UpdateSettings(func(s *domain.Settings) { s.KeepTabOnExit = !on }); err != nil {
		a.flashErr(i18n.T("Einstellung nicht gespeichert: ") + humanErr(err))
		return nil
	}
	if on {
		a.flash(i18n.T("exit schließt den Tab jetzt gleich"))
	} else {
		a.flash(i18n.T("Nach exit bleibt der Tab stehen (x schließt)"))
	}
	return nil
}

// exitClosesTab: Soll das Ende dieser Sitzung den Tab schließen?
func (a *App) exitClosesTab(s *session, m shellClosedMsg) bool {
	if !a.closeTabOnExit() || m.dropped || s.conn.Protocol == domain.ProtoWatch {
		return false // Abriss oder Zuschauen: Tab mit Meldung stehen lassen
	}
	if !s.wantedEnd() && time.Since(s.connectedAt) < exitGrace {
		return false // gleich wieder zu, ohne dass jemand exit tippte
	}
	return true
}

// closeOnExit schließt den Tab nach einem sauberen Ende und meldet es kurz.
func (a *App) closeOnExit(s *session, m shellClosedMsg) bool {
	if !a.exitClosesTab(s, m) {
		return false
	}
	name := s.tabName()
	a.closeTab(s)
	a.flash(i18n.F("%s: Sitzung beendet, Tab geschlossen", name))
	return true
}
