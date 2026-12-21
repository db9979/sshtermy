package ui

import (
	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
)

// Geltungsbereich eines Werts im Sync (domain.Scope): alle Rechner, alle mit
// diesem Betriebssystem, nur dieser Rechner.

// scopeLabel: kurze Bezeichnung, z. B. „alle macOS-Rechner“.
func scopeLabel(s domain.Scope) string {
	switch s {
	case domain.ScopeOS:
		return i18n.T("alle ") + domain.OSLabel(domain.ThisOS()) + i18n.T("-Rechner")
	case domain.ScopeHere:
		return i18n.T("nur dieser Rechner")
	}
	return i18n.T("alle Rechner")
}

// scopeOptions: Auswahl für Formulare, Index = domain.Scope.
func scopeOptions() []string {
	return []string{scopeLabel(domain.ScopeAll), scopeLabel(domain.ScopeOS), scopeLabel(domain.ScopeHere)}
}

func scopeFromLabel(l string) domain.Scope {
	for i, o := range scopeOptions() {
		if o == l {
			return domain.Scope(i)
		}
	}
	return domain.ScopeAll
}
