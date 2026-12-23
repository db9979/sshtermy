package ui

// Desktop öffnen (RDP/VNC): sshTermy startet das Remotedesktop-Programm des
// Rechners. Bei SSH-Verbindungen läuft der Desktop durch einen Tunnel über
// genau diese Verbindung (Ziel localhost am Server, wie ssh -L), bei
// PowerShell-/Telnet-Verbindungen mit Jump-Host durch den Jump-Host, sonst
// direkt. Der Tunnel schließt sich von selbst, wenn das Programm fertig ist.

import (
	"context"
	"fmt"
	"net"
	"runtime"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rdesk"
	"github.com/db9979/sshtermy/internal/sshx"
)

// Wartezeiten des Desktop-Tunnels: so lange darf das Programm zum ersten
// Verbinden brauchen (Passwort eintippen) bzw. nach dem Schließen still sein
// (RDP baut beim Größe-Ändern neu auf).
const (
	deskFirstWait = 3 * time.Minute
	deskGrace     = 45 * time.Second
)

// deskLaunch, deskDial: Variablen für Tests.
var (
	deskLaunch = rdesk.Launch
	deskDial   = sshx.Dial
)

// deskRoute: wie der Desktop erreicht wird.
type deskRoute struct {
	kind rdesk.Kind
	port int
	via  domain.Connection // SSH-Verbindung für den Tunnel (ID leer = direkt)
	host string            // Ziel, vom Tunnel-Ende bzw. von hier aus gesehen
}

// deskWindows: Gegenstelle ist ein Windows-Rechner (dann RDP statt VNC).
func deskWindows(c domain.Connection) bool {
	if c.Protocol == domain.ProtoWinRM {
		return true
	}
	if c.Profile != nil && c.Profile.Family == "windows" {
		return true
	}
	return slices.ContainsFunc(c.Tags, func(t string) bool { return strings.EqualFold(t, "windows") })
}

// deskSpec: Einstellung der Verbindung (Fehler = ungültiges Feld).
func deskSpec(c domain.Connection) (rdesk.Spec, error) { return rdesk.Parse(c.Desktop) }

// deskAvailable: Desktop lässt sich für c überhaupt öffnen.
func deskAvailable(c domain.Connection) bool {
	if c.Protocol.NoHost() || c.Protocol == domain.ProtoSerial || c.Device == domain.DeviceNetwork {
		return false
	}
	sp, err := deskSpec(c)
	return err == nil && !sp.Off
}

// route: Art, Port und Weg für c.
func (a *App) deskRouteFor(c domain.Connection) (deskRoute, error) {
	sp, err := deskSpec(c)
	if err != nil {
		return deskRoute{}, err
	}
	if sp.Off || !deskAvailable(c) {
		return deskRoute{}, fmt.Errorf(i18n.T("%s hat keinen Desktop (Feld „Desktop“ in der Verbindung)"), c.Alias)
	}
	k := sp.Kind
	if k == "" {
		k = rdesk.VNC
		if deskWindows(c) {
			k = rdesk.RDP
		}
	}
	r := deskRoute{kind: k, port: sp.PortFor(k), host: strings.Trim(c.Host, "[]")}
	switch {
	case sp.Direct:
	case c.Protocol == domain.ProtoSSH:
		r.via, r.host = c, "localhost" // durch den Server selbst
	case c.JumpHostID != "":
		j, ok := a.st.Connection(c.JumpHostID)
		if !ok {
			return deskRoute{}, fmt.Errorf(i18n.T("Jump-Host von %s nicht gefunden"), c.Alias)
		}
		r.via = j
	}
	return r, nil
}

// deskTarget: wohin das Programm verbindet.
func deskTarget(c domain.Connection, r deskRoute, local string) rdesk.Target {
	t := rdesk.Target{Kind: r.kind, Host: r.host, Port: r.port, User: sshx.Effective(c).Username, Title: c.Alias}
	if local != "" {
		h, p, _ := net.SplitHostPort(local)
		t.Host, t.Tunneled = h, true
		fmt.Sscanf(p, "%d", &t.Port)
	}
	if r.kind == rdesk.VNC {
		t.User = "" // VNC fragt nur ein Passwort
	}
	return t
}

// deskBind: Windows' mstsc verweigert 127.0.0.1 („schon eine
// Konsolensitzung“), 127.0.0.2 ist dort ebenso nur lokal erreichbar.
func deskBind() string {
	if runtime.GOOS == "windows" {
		return "127.0.0.2"
	}
	return "127.0.0.1"
}

type deskDoneMsg struct {
	alias, kind, local string
	err                error
}

// openDesktop: Desktop der Verbindung öffnen.
func (a *App) openDesktop(c domain.Connection) tea.Cmd {
	if cur, ok := a.st.Connection(c.ID); ok {
		c = cur
	}
	r, err := a.deskRouteFor(c)
	if err != nil {
		a.flashErr(humanErr(err))
		return nil
	}
	kind := strings.ToUpper(string(r.kind))
	if r.via.ID == "" { // direkt
		t := deskTarget(c, r, "")
		alias := c.Alias
		return func() tea.Msg { return deskDoneMsg{alias, kind, "", deskLaunch(t)} }
	}
	tun := domain.Tunnel{ID: "desk-" + c.ID, Name: kind + " " + c.Alias, ConnectionID: r.via.ID, Kind: domain.TunnelLocal,
		BindHost: deskBind(), TargetHost: r.host, TargetPort: r.port}
	// Läuft schon ein Tab dieser Verbindung, nimmt der Tunnel dessen Leitung:
	// keine zweite Anmeldung, und er steht im Tunnel-Panel.
	for _, s := range a.sessions {
		if s.conn.ID != r.via.ID || s.state != stConnected || s.client == nil || s.tunnels == nil {
			continue
		}
		at, err := s.tunnels.Start(tun)
		if err != nil {
			a.flashErr(fmt.Sprintf(i18n.T("Desktop-Tunnel: %v"), humanErr(err)))
			return nil
		}
		s.tunnels.StopWhenIdle(tun.ID, deskFirstWait, deskGrace, nil)
		t := deskTarget(c, r, at.Addr)
		alias, local, tm := c.Alias, at.Addr, s.tunnels
		return func() tea.Msg {
			err := deskLaunch(t)
			if err != nil {
				tm.Stop(tun.ID)
			}
			return deskDoneMsg{alias, kind, local, err}
		}
	}
	// Sonst eigene Verbindung nur für den Tunnel (Rückfragen wie beim Tab).
	opts := a.dialOpts()
	via := r.via
	a.flash(fmt.Sprintf(i18n.T("%s: verbinde %s für den Desktop …"), kind, via.Alias))
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		cl, err := deskDial(ctx, via, opts)
		if err != nil {
			return deskDoneMsg{c.Alias, kind, "", fmt.Errorf("%s: %w", via.Alias, err)}
		}
		tm := sshx.NewTunnelManager(cl)
		at, err := tm.Start(tun)
		if err != nil {
			cl.Close()
			return deskDoneMsg{c.Alias, kind, "", err}
		}
		tm.StopWhenIdle(tun.ID, deskFirstWait, deskGrace, func() { cl.Close() })
		err = deskLaunch(deskTarget(c, r, at.Addr))
		if err != nil {
			tm.Stop(tun.ID)
		}
		return deskDoneMsg{c.Alias, kind, at.Addr, err}
	}
}

func (a *App) onDeskDone(m deskDoneMsg) {
	if m.err != nil {
		a.flashErr(fmt.Sprintf(i18n.T("%s für %s: %v"), m.kind, m.alias, humanErr(m.err)))
		return
	}
	if m.local != "" {
		a.flashOK(fmt.Sprintf(i18n.T("%s für %s geöffnet, verschlüsselt über SSH (%s). Der Tunnel schließt sich, wenn das Fenster zu ist."), m.kind, m.alias, m.local))
		return
	}
	a.flashOK(fmt.Sprintf(i18n.T("%s für %s geöffnet."), m.kind, m.alias))
}

// deskConn: Verbindung für die Taste (Tab vorn bzw. Auswahl im Manager).
func (a *App) deskConn() (domain.Connection, bool) {
	if a.scr == scrTerminal {
		if s := a.current(); s != nil {
			if c, ok := a.st.Connection(s.conn.ID); ok {
				return c, true
			}
			return s.conn, s.conn.Host != ""
		}
		return domain.Connection{}, false
	}
	return a.selectedConn()
}

// desktopKey: Taste „Desktop öffnen“.
func (a *App) desktopKey() tea.Cmd {
	c, ok := a.deskConn()
	if !ok {
		a.flash(i18n.T("Erst eine Verbindung im Manager wählen oder verbinden"))
		return nil
	}
	return a.openDesktop(c)
}

// deskHint: kurze Angabe für Menüs, z. B. „RDP · Tunnel“.
func (a *App) deskHint(c domain.Connection) string {
	r, err := a.deskRouteFor(c)
	if err != nil {
		return ""
	}
	h := strings.ToUpper(string(r.kind))
	if r.port != rdesk.DefaultPort(r.kind) {
		h += fmt.Sprintf(":%d", r.port)
	}
	if r.via.ID != "" {
		return h + i18n.T(" · über SSH")
	}
	return h + i18n.T(" · direkt")
}
