package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/nettools"
	"github.com/db9979/sshtermy/internal/safe"
)

// Netz-Helfer (Idee aus Netrix, Werkzeugkasten): Subnetzrechner,
// Cron-Vorschau und Port-Check. In der Palette und in F6 unter „n“, zusammen
// mit dem TLS-Prüfer (tlsview.go). Alles läuft auf diesem Rechner; nur der
// Port-Check und der TLS-Prüfer bauen Verbindungen auf.

// netToolsMenu: F6 n.
func (a *App) netToolsMenu() *modal {
	items := []menuItem{
		{label: i18n.T("TLS-Zertifikat prüfen …"), hint: "443", run: func() tea.Cmd { return a.openTLSCheck() }},
		{label: i18n.T("Port-Check …"), hint: "22, 443, 3389 …", run: func() tea.Cmd { return a.openPortCheck() }},
		{label: i18n.T("Subnetzrechner …"), hint: "/24", run: func() tea.Cmd { return a.openSubnetCalc() }},
		{label: i18n.T("Cron-Vorschau …"), hint: "*/15 * * * *", run: func() tea.Cmd { return a.openCronPreview() }},
	}
	return &modal{kind: mMenu, title: i18n.T("Netz-Helfer"), items: items}
}

// currentHost: Host des vorderen Tabs bzw. der Auswahl im Manager.
func (a *App) currentHost() string {
	if a.scr == scrTerminal {
		if s := a.current(); s != nil && !s.conn.Protocol.NoHost() {
			return s.conn.Host
		}
	}
	if c, ok := a.selectedConn(); ok && !c.Protocol.NoHost() {
		return c.Host
	}
	return ""
}

func (a *App) openSubnetCalc() tea.Cmd {
	val := ""
	if h := a.currentHost(); h != "" && looksLikeIP(h) {
		val = h + "/24"
	}
	a.modal = inputModal(i18n.T("Subnetzrechner"), i18n.T("Adresse mit Präfix oder Maske, z. B. 10.0.20.17/23 oder 192.168.1.5 255.255.255.0"), val, func(in string) tea.Cmd {
		r, err := nettools.ParseSubnet(in)
		if err != nil {
			a.flashErr(i18n.T("Nicht verstanden: ") + humanErr(err))
			return nil
		}
		a.modal = textModal(i18n.T("Subnetzrechner"), a.subnetLines(r))
		a.modal.styled = true
		a.modal.copy = strings.Join(subnetPlain(r), "\n")
		return nil
	})
	return nil
}

func subnetPlain(r nettools.Subnet) []string {
	rows := [][2]string{{i18n.T("Netz"), r.Prefix.String()}}
	if r.Mask != "" {
		rows = append(rows, [2]string{i18n.T("Maske"), r.Mask}, [2]string{"Wildcard", r.Wildcard})
	}
	if r.Broadcast != "" {
		rows = append(rows, [2]string{"Broadcast", r.Broadcast})
	}
	rows = append(rows, [2]string{i18n.T("Erste Adresse"), r.First}, [2]string{i18n.T("Letzte Adresse"), r.Last}, [2]string{i18n.T("Nutzbare Adressen"), r.Hosts})
	var out []string
	for _, x := range rows {
		out = append(out, fmt.Sprintf("%-18s %s", x[0], x[1]))
	}
	return out
}

func (a *App) subnetLines(r nettools.Subnet) []string {
	st := a.s
	out := []string{st.Muted.Render(i18n.T("Eingabe:")+" ") + st.Text.Render(r.Input), ""}
	for _, l := range subnetPlain(r) {
		k, v := l[:18], l[19:]
		out = append(out, st.Muted.Render(k)+" "+st.Accent.Bold(true).Render(v))
	}
	if r.Prefix.Bits() == 31 && r.Addr.Is4() {
		out = append(out, "", st.Muted.Render(i18n.T("/31: Punkt-zu-Punkt, beide Adressen nutzbar (RFC 3021)")))
	}
	return out
}

func (a *App) openCronPreview() tea.Cmd {
	a.modal = inputModal(i18n.T("Cron-Vorschau"), i18n.T("crontab-Zeile, z. B. */15 2-4 * * mon-fri /usr/local/bin/backup.sh"), "", func(in string) tea.Cmd {
		c, err := nettools.ParseCron(in)
		if err != nil {
			a.flashErr(i18n.T("Nicht verstanden: ") + humanErr(err))
			return nil
		}
		st := a.s
		lines := []string{st.Muted.Render(i18n.T("Zeitplan:")+" ") + st.Accent.Bold(true).Render(c.Expr)}
		if c.Command != "" {
			lines = append(lines, st.Muted.Render(i18n.T("Befehl:")+" ")+st.Text.Render(c.Command))
		}
		lines = append(lines, "")
		if c.Reboot {
			lines = append(lines, st.Text.Render(i18n.T("Läuft einmal nach jedem Neustart.")))
		} else {
			now := time.Now()
			next := c.Next(now, 10)
			if len(next) == 0 {
				lines = append(lines, st.Danger.Render(i18n.T("Läuft in den nächsten vier Jahren nie.")))
			}
			lines = append(lines, st.Muted.Render(i18n.T("Nächste Läufe (Ortszeit dieses Rechners):")))
			for _, t := range next {
				lines = append(lines, "  "+st.Text.Render(t.Format("Mon 2006-01-02 15:04"))+"  "+st.Muted.Render(i18n.T("in ")+humanDur(t.Sub(now))))
			}
			lines = append(lines, "", st.Muted.Render(i18n.T("Der Server rechnet in seiner eigenen Zeitzone (timedatectl).")))
		}
		a.modal = textModal(i18n.T("Cron-Vorschau"), lines)
		a.modal.styled = true
		return nil
	})
	return nil
}

// humanDur: „3 Min.“, „2 Std. 5 Min.“, „4 Tg. 2 Std.“
func humanDur(d time.Duration) string {
	m := int(d.Round(time.Minute).Minutes())
	switch {
	case m < 60:
		return fmt.Sprintf(i18n.T("%d Min."), m)
	case m < 24*60:
		return fmt.Sprintf(i18n.T("%d Std. %d Min."), m/60, m%60)
	}
	return fmt.Sprintf(i18n.T("%d Tg. %d Std."), m/(24*60), (m/60)%24)
}

type portCheckMsg struct {
	host string
	res  []nettools.PortResult
}

func (a *App) openPortCheck() tea.Cmd {
	val := a.currentHost()
	a.modal = inputModal(i18n.T("Port-Check"), i18n.T("Host und Ports, z. B. switch01 22,80,443 oder srv 8000-8010. Ohne Ports: die üblichen (SSH, Telnet, HTTP(S), RDP, WinRM, Proxmox)."), val, func(in string) tea.Cmd {
		f := strings.Fields(in)
		if len(f) == 0 {
			return nil
		}
		host := strings.TrimSuffix(strings.TrimPrefix(f[0], "["), "]")
		ports, err := nettools.ParsePorts(strings.Join(f[1:], ","))
		if err != nil {
			a.flashErr(i18n.T("Ports nicht verstanden: ") + humanErr(err))
			return nil
		}
		a.flash(i18n.F("Prüfe %d Ports auf %s …", len(ports), host))
		return func() tea.Msg {
			defer safe.Recover("ui/nettools.go")
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			return portCheckMsg{host: host, res: nettools.CheckPorts(ctx, host, ports, 2*time.Second)}
		}
	})
	return nil
}

func (a *App) portCheckMsgs(msg tea.Msg) (tea.Cmd, bool) {
	m, ok := msg.(portCheckMsg)
	if !ok {
		return nil, false
	}
	st := a.s
	okS := lipgloss.NewStyle().Foreground(st.T.OK)
	var lines []string
	open, closed, filtered := 0, 0, 0
	var rest []string
	for _, r := range m.res {
		name := nettools.PortNames[r.Port]
		switch r.State {
		case nettools.PortOpen:
			open++
			lines = append(lines, okS.Render(fmt.Sprintf("● %5d  %-12s", r.Port, name))+st.Muted.Render(fmt.Sprintf(i18n.T("offen · %d ms"), r.RTT.Milliseconds())))
		case nettools.PortClosed:
			closed++
			if len(m.res) <= 16 {
				lines = append(lines, st.Muted.Render(fmt.Sprintf("○ %5d  %-12s", r.Port, name)+i18n.T("zu (abgelehnt)")))
			}
		default:
			filtered++
			if len(m.res) <= 16 {
				rest = append(rest, lipgloss.NewStyle().Foreground(st.T.Warn).Render(fmt.Sprintf("? %5d  %-12s", r.Port, name))+st.Muted.Render(i18n.T("keine Antwort (Firewall?)")))
			}
		}
	}
	lines = append(lines, rest...)
	lines = append([]string{st.Text.Render(fmt.Sprintf(i18n.T("%d offen · %d zu · %d ohne Antwort"), open, closed, filtered)), ""}, lines...)
	lines = append(lines, "", st.Muted.Render(i18n.T("Geprüft von diesem Rechner aus (TCP).")))
	a.modal = textModal(i18n.F("Port-Check · %s", m.host), lines)
	a.modal.styled = true
	return nil, true
}
