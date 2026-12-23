package ui

// In VS Code öffnen: VS Code verbindet sich mit der Erweiterung Remote-SSH
// selbst (OpenSSH). sshTermy legt dafür die Verbindung samt Jump-Host-Kette
// in ~/.ssh/sshtermy_config an (internal/vscode) und startet VS Code im
// Ordner, in dem das Terminal gerade steht.

import (
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rdesk"
	"github.com/db9979/sshtermy/internal/sshx"
	"github.com/db9979/sshtermy/internal/vscode"
)

// vsStart, vsOpenURL, vsWrite: Variablen für Tests.
var (
	vsStart   = rdesk.Start
	vsOpenURL = sshx.OpenBrowser
	vsWrite   = vscode.Write
	vsTaken   = vscode.Taken
	vsNeedInc = vscode.NeedsInclude
)

type vscodeDoneMsg struct {
	alias, host, note string
	err               error
}

// vsAvailable: Verbindung lässt sich in VS Code öffnen.
func vsAvailable(c domain.Connection) bool {
	return (c.Protocol == domain.ProtoSSH && !c.ViaRelay() && c.Device != domain.DeviceNetwork) || c.Protocol == domain.ProtoLocal
}

// vsKeyPath: Schlüsseldatei auf diesem Rechner ("" = eingebettet, Agent, Passwort).
func vsKeyPath(c domain.Connection) string {
	if c.Auth != domain.AuthKeyFile || c.KeyPEM.IsSet() {
		return ""
	}
	home, _ := os.UserHomeDir()
	for _, p := range domain.KeyPathCandidates(c.KeyPath, home) {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// vsPath: Ordner, in dem das Terminal steht ("" = unbekannt, VS Code
// öffnet dann das Home bzw. fragt).
func vsPath(s *session) string {
	if s == nil || s.term == nil {
		return ""
	}
	if s.files.remote != nil {
		if p := termCwd(s, s.files.remote); p != "" {
			return p
		}
	}
	p := s.term.Cwd()
	if p == "" && s.term.AtIdlePrompt() {
		p = cwdFromPrompt(s.term.CursorLine())
	}
	if strings.HasPrefix(p, "/") || (len(p) > 2 && p[1] == ':') {
		return p
	}
	return "" // „~/…“ ohne Home des Servers: lieber VS Code wählen lassen
}

// openVSCode: Verbindung c in VS Code öffnen, path = Ordner ("" = Terminal-Ordner bzw. Home).
func (a *App) openVSCode(c domain.Connection, path string) tea.Cmd {
	if cur, ok := a.st.Connection(c.ID); ok {
		c = cur
	}
	if !vsAvailable(c) {
		switch {
		case c.ViaRelay():
			a.flashErr(i18n.T("Verbindungen über einen Vermittler kann VS Code nicht öffnen (VS Code verbindet selbst mit OpenSSH)"))
		case c.Device == domain.DeviceNetwork:
			a.flashErr(i18n.T("Netzwerkgeräte lassen sich nicht in VS Code öffnen"))
		default:
			a.flashErr(i18n.T("In VS Code öffnen geht nur mit SSH-Verbindungen"))
		}
		return nil
	}
	if path == "" && a.scr == scrTerminal {
		if s := a.current(); s != nil && s.conn.ID == c.ID {
			path = vsPath(s)
		}
	}
	if c.Protocol == domain.ProtoLocal {
		dir := path
		if dir == "" {
			dir = c.LocalDir
		}
		alias := c.Alias
		return func() tea.Msg { return vscodeDoneMsg{alias: alias, err: vscode.OpenLocal(dir, vsStart)} }
	}
	eff := func(x domain.Connection) domain.Connection { return sshx.Effective(x) }
	resolve := func(id string) (domain.Connection, bool) {
		x, ok := a.st.Connection(id)
		return eff(x), ok
	}
	hosts, err := vscode.Hosts(eff(c), resolve, vsKeyPath, vsTaken())
	if err != nil {
		a.flashErr(humanErr(err))
		return nil
	}
	note := ""
	if c.Auth == domain.AuthPassword || c.KeyPEM.IsSet() || (c.Auth == domain.AuthKeyFile && hosts[0].Identity == "") {
		note = i18n.T(" VS Code fragt selbst nach dem Passwort bzw. nimmt den SSH-Agenten (eingebettete Schlüssel bleiben in sshTermy).")
	}
	user := hosts[0].User
	run := func() tea.Cmd {
		alias, host := c.Alias, hosts[0].Name
		return func() tea.Msg {
			if err := vsWrite(hosts); err != nil {
				return vscodeDoneMsg{alias: alias, err: err}
			}
			return vscodeDoneMsg{alias, host, note, vscode.Open(host, path, user, vsStart, vsOpenURL)}
		}
	}
	if vsNeedInc() {
		body := i18n.T("VS Code verbindet sich selbst (Erweiterung „Remote - SSH“) und liest dafür ~/.ssh/config.\n\nsshTermy legt die Verbindung deshalb in ~/.ssh/sshtermy_config an (ohne Passwörter) und trägt oben in ~/.ssh/config einmal die Zeile „Include sshtermy_config“ ein. Deine übrigen Einträge bleiben unverändert.\n\nWeiter?")
		a.modal = confirmModal(i18n.T("In VS Code öffnen"), body, run)
		return nil
	}
	return run()
}

func (a *App) onVSCodeDone(m vscodeDoneMsg) {
	if m.err != nil {
		a.flashErr(i18n.T("VS Code: ") + humanErr(m.err))
		return
	}
	if m.host == "" {
		a.flashOK(i18n.T("VS Code geöffnet."))
		return
	}
	a.flashOK(i18n.F("%s öffnet sich in VS Code (ssh %s).", m.alias, m.host) + m.note)
}

// vscodeKey: Taste „In VS Code öffnen“.
func (a *App) vscodeKey() tea.Cmd {
	c, ok := a.deskConn()
	if !ok {
		a.flash(i18n.T("Erst eine Verbindung im Manager wählen oder verbinden"))
		return nil
	}
	return a.openVSCode(c, "")
}
