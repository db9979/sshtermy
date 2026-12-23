package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/containers"
	"github.com/db9979/sshtermy/internal/i18n"
)

// Container-Logs für die KI (k in der Container-Zentrale, docker.go).

type containerLogsMsg struct {
	sid  int
	name string
	text string
	err  error
}

func (a *App) containerMsg(msg tea.Msg) (tea.Cmd, bool) {
	switch m := msg.(type) {
	case containerLogsMsg:
		s := a.byID(m.sid)
		if s == nil {
			return nil, true
		}
		if m.err != nil && strings.TrimSpace(m.text) == "" {
			a.flashErr(i18n.T("Logs: ") + humanErr(m.err))
			return nil, true
		}
		if strings.TrimSpace(m.text) == "" {
			a.flash(i18n.T("Der Container hat keine Logs"))
			return nil, true
		}
		return a.diagnoseWith(s, m.text, fmt.Sprintf(i18n.T("Logs von %s (%s)"), m.name, plural(countLines(m.text), i18n.T("Zeile"), i18n.T("Zeilen")))), true
	}
	if cmd, ok := a.kubeMsg(msg); ok {
		return cmd, true
	}
	return a.dockerMsg(msg)
}

// containerHint: Tipp zu typischen Fehlern.
func containerHint(errs []string) string {
	all := strings.ToLower(strings.Join(errs, " "))
	if strings.Contains(all, "permission denied") {
		return i18n.T(" · Tipp: Benutzer in die Gruppe docker aufnehmen oder sudo ohne Passwort erlauben")
	}
	return ""
}

// insertCommand: Befehl an den Prompt schreiben, ohne ihn auszuführen.
func (a *App) insertCommand(s *session, cmd string) tea.Cmd {
	if s.state != stConnected || s.term == nil {
		return nil
	}
	s.panelFocus = false
	s.term.SendText(cmd)
	a.flash(i18n.T("Eingefügt · ⏎ führt aus, Strg+C verwirft"))
	return nil
}

// containerLogs holt die letzten Log-Zeilen über Exec und gibt sie der KI.
func (a *App) containerLogs(s *session, c containers.Container) tea.Cmd {
	if !a.st.LLM().SendScreen {
		a.flash(i18n.T("Terminal-Inhalt an die KI ist in den KI-Einstellungen ausgeschaltet"))
		return nil
	}
	a.flash(fmt.Sprintf(i18n.T("Hole Logs von %s …"), c.Name))
	sid, cl := s.id, s.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		out, err := cl.RunScript(ctx, c.FetchLogs(diagnoseLines))
		return containerLogsMsg{sid: sid, name: c.Name, text: out, err: err}
	}
}
