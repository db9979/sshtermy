package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/audit"
	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
)

// Werte, die seit „möglichst alles im Sync“ mitgehen und nach einem Abgleich
// hier etwas auslösen: Audit für alle Rechner, Angebot für den MCP-Zugriff,
// Schriftgröße des eigenen Fensters je Betriebssystem.

// afterSyncSettings: nach dem Entsperren und nach jedem Abgleich.
func (a *App) afterSyncSettings() {
	set := a.st.Settings()
	if set.AuditNow() && a.audit == nil {
		a.startAudit()
	}
	a.offerMCP(set)
	a.applyFontOS(set)
}

// ---------------------------------------------------------------- Audit

// toggleAuditAll: Audit-Protokoll auf allen Rechnern im Sync.
func (a *App) toggleAuditAll() tea.Cmd {
	on := !a.st.Settings().AuditAll
	if err := a.st.UpdateSettings(func(s *domain.Settings) { s.AuditAll = on }); err != nil {
		a.flashErr(humanErr(err))
		return nil
	}
	if on {
		a.startAudit()
		if a.audit != nil {
			a.audit.Add(audit.EvSettings, "", "Audit-Protokoll auf allen Rechnern an")
		}
		a.flash(i18n.T("Audit-Protokoll auf allen Rechnern an (nach deren nächstem Sync)"))
		return nil
	}
	if a.audit != nil {
		a.audit.Add(audit.EvSettings, "", "Audit-Protokoll auf allen Rechnern aus")
	}
	if !a.st.Settings().Audit {
		a.stopAudit()
	}
	a.flash(i18n.T("Audit-Protokoll für alle Rechner aus · Rechner, auf denen es selbst eingeschaltet ist, schreiben weiter"))
	return nil
}

// ---------------------------------------------------------------- MCP

// offerMCP: Ist der MCP-Zugriff auf einem anderen Rechner an, hier aber aus,
// fragt sshTermy einmal per Meldung (Klick schaltet ihn „nur lesen“ ein).
// Von selbst geht er nie an: sonst wäre die Fernsteuerung plötzlich auf
// jedem Gerät offen.
func (a *App) offerMCP(set domain.Settings) {
	from := set.MCPOffer
	if from == "" || strings.EqualFold(from, deviceName()) || set.MCP != mcpOff || set.MCPOfferSeen == from {
		return
	}
	_ = a.st.UpdateSettings(func(s *domain.Settings) { s.MCPOfferSeen = from })
	a.pushToastOpen(toastInfo, i18n.T("MCP-Zugriff ist auf ")+from+i18n.T(" an · klicken: hier auch einschalten"), func() tea.Cmd {
		a.modal = confirmModal(i18n.T("MCP-Zugriff"),
			i18n.T("KI-Clients auf diesem Rechner dürfen sshTermy dann lesend nutzen (Verbindungen, Ausgaben). Andere Befehle bleiben gesperrt; „mit Rückfrage“ lässt sich danach in den Einstellungen wählen."),
			func() tea.Cmd { return a.setMCP(mcpRead) })
		return nil
	})
}

// ---------------------------------------------------------------- Schrift

// SetFontHook: das eigene Fenster bekommt Schriftgrößen aus dem Sync.
func (a *App) SetFontHook(f func(float64)) { a.fontHook = f }

// WindowFontMsg: im eigenen Fenster wurde die Schrift größer/kleiner gestellt.
type WindowFontMsg struct{ Size float64 }

// WindowFont meldet eine Größe aus dem Fenster (beliebige Goroutine).
func (a *App) WindowFont(size float64) {
	select {
	case a.events <- WindowFontMsg{size}:
	default:
	}
}

func (a *App) windowFontChanged(size float64) {
	a.fontSent = size
	if a.st.Settings().FontHere {
		return
	}
	_ = a.st.UpdateSettings(func(s *domain.Settings) {
		next := map[string]float64{}
		for k, v := range s.FontOS {
			next[k] = v
		}
		next[domain.ThisOS()] = size
		s.FontOS = next
	})
}

// applyFontOS: Größe dieses Betriebssystems ans Fenster geben.
func (a *App) applyFontOS(set domain.Settings) {
	size := set.FontOS[domain.ThisOS()]
	if a.fontHook == nil || set.FontHere || size == 0 || size == a.fontSent {
		return
	}
	a.fontSent = size
	a.fontHook(size)
}

// toggleFontHere: eigene Schriftgröße nur für diesen Rechner.
func (a *App) toggleFontHere() tea.Cmd {
	on := !a.st.Settings().FontHere
	_ = a.st.UpdateSettings(func(s *domain.Settings) { s.FontHere = on })
	if on {
		a.flash(i18n.T("Schriftgröße im Fenster: nur dieser Rechner"))
	} else {
		a.fontSent = 0
		a.applyFontOS(a.st.Settings())
		a.flash(i18n.T("Schriftgröße im Fenster: wie ") + scopeLabel(domain.ScopeOS))
	}
	return nil
}
