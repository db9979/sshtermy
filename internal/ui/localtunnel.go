package ui

// localhost-Link → Tunnel (Idee aus opencode-manager)
//
// Gibt ein Programm auf dem Server `http://localhost:3000` aus, öffnet
// Strg+Klick die Seite über einen Schnelltunnel: sshTermy lauscht lokal auf
// demselben Port (oder einem freien), leitet über die SSH-Verbindung an
// 127.0.0.1:3000 am Server und öffnet den Browser. Schnelltunnel stehen im
// Tunnel-Panel (F4) unter den gespeicherten und enden mit der Verbindung.
//
// Im Tunnel-Panel zeigt l die Dienste, die auf dem Server lauschen (ss -ltn,
// nur lesend); ⏎ öffnet einen davon genauso.

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/sshx"
)

// quickTunPrefix: ID-Anfang der Schnelltunnel (nicht gespeichert).
const quickTunPrefix = "auto:"

// localURLHost: zeigt die Adresse auf den Server selbst?
func localURLHost(h string) bool {
	h = strings.Trim(strings.ToLower(h), "[]")
	if h == "localhost" || strings.HasSuffix(h, ".localhost") || h == "0.0.0.0" || h == "::" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// canQuickTunnel: kann diese Sitzung einen Schnelltunnel aufmachen?
func canQuickTunnel(s *session) bool { return s != nil && s.tunnels != nil && s.client != nil }

// quickTunnelURL: Ziel-Port und Weg einer localhost-Adresse.
func quickTunnelURL(raw string) (*url.URL, int, bool) {
	u, err := url.Parse(raw)
	if err != nil || !localURLHost(u.Hostname()) || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, 0, false
	}
	port, _ := strconv.Atoi(u.Port())
	if port == 0 {
		port = map[string]int{"http": 80, "https": 443}[u.Scheme]
	}
	if port <= 0 || port > 65535 {
		return nil, 0, false
	}
	return u, port, true
}

// startQuickTunnel: Schnelltunnel zu port am Server (vorhandenen wiederverwenden).
func (a *App) startQuickTunnel(s *session, scheme string, port int) (*sshx.ActiveTunnel, error) {
	id := quickTunPrefix + strconv.Itoa(port)
	if at := s.tunnels.Get(id); at != nil {
		return at, nil
	}
	t := domain.Tunnel{ID: id, Name: "localhost:" + strconv.Itoa(port), ConnectionID: s.conn.ID, Kind: domain.TunnelLocal,
		BindHost: "127.0.0.1", BindPort: port, TargetHost: "127.0.0.1", TargetPort: port, WebScheme: scheme}
	if port < 1024 {
		t.BindPort = 0 // niedrige Ports gehen lokal meist nicht ohne Adminrechte
	}
	at, err := s.tunnels.Start(t)
	if err != nil && t.BindPort != 0 {
		t.BindPort = 0 // Port hier belegt: freien nehmen
		at, err = s.tunnels.Start(t)
	}
	return at, err
}

// openViaTunnel: localhost-Adresse vom Server hier im Browser öffnen.
func (a *App) openViaTunnel(s *session, raw string) tea.Cmd {
	u, port, ok := quickTunnelURL(raw)
	if !ok {
		return a.openURL(raw)
	}
	if !canQuickTunnel(s) {
		if s != nil && s.isLocal() {
			return a.openURL(raw) // lokale Shell: localhost ist hier
		}
		a.flash(i18n.T("Schnelltunnel gehen nur über eine SSH-Verbindung"))
		return nil
	}
	at, err := a.startQuickTunnel(s, u.Scheme, port)
	if err != nil {
		a.flashErr(i18n.T("Tunnel: ") + humanErr(err))
		return nil
	}
	v := *u
	v.Host = at.Addr
	a.flashOK(fmt.Sprintf(i18n.T("Schnelltunnel %s → Server-Port %d, öffne im Browser"), at.Addr, port))
	return a.openURL(v.String())
}

// quickTunnels: laufende Schnelltunnel der Sitzung, nach Port.
func quickTunnels(s *session) []*sshx.ActiveTunnel {
	if s.tunnels == nil {
		return nil
	}
	var out []*sshx.ActiveTunnel
	for _, t := range s.tunnels.List() {
		if strings.HasPrefix(t.Spec.ID, quickTunPrefix) {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Spec.TargetPort < out[j].Spec.TargetPort })
	return out
}

// viewQuickTunnels: Abschnitt im Tunnel-Panel.
func (a *App) viewQuickTunnels(b *strings.Builder, s *session, w int) {
	qs := quickTunnels(s)
	if len(qs) == 0 {
		return
	}
	st := a.s
	b.WriteString(st.Muted.Render(i18n.T("SCHNELLTUNNEL")) + "\n")
	for _, t := range qs {
		id := t.Spec.ID
		stop := a.z.Click(st.OK.Render("● ")+st.Muted.Render("×"), func(tea.Mouse, bool) tea.Cmd {
			s.tunnels.Stop(id)
			a.flash(i18n.T("Schnelltunnel gestoppt: ") + t.Spec.Name)
			return nil
		})
		u := t.URL()
		b.WriteString(stop + " " + a.z.Click(st.Accent.Underline(true).Render(trunc(u, max(4, w-6))), func(tea.Mouse, bool) tea.Cmd {
			_ = sshx.OpenBrowser(u)
			return nil
		}) + "\n")
		b.WriteString("  " + st.Muted.Render(trunc(fmt.Sprintf(i18n.T("Server-Port %d · %d offen"), t.Spec.TargetPort, t.Conns.Load()), w-2)) + "\n")
	}
	b.WriteString(keyText(st.Muted, i18n.T("Klick auf × stoppt. Enden mit der Verbindung.")) + "\n\n")
}

// ---------------------------------------------------------------- lauschende Dienste

// listenPort: ein Dienst, der auf dem Server lauscht.
type listenPort struct {
	port  int
	addrs []string
	proc  string
}

var rxSSProc = regexp.MustCompile(`\(\("([^"]+)"`)

// parseListening liest `ss -ltnpH` oder `netstat -ltnp`.
func parseListening(out string) []listenPort {
	by := map[int]*listenPort{}
	for _, l := range strings.Split(out, "\n") {
		f := strings.Fields(l)
		if len(f) < 4 {
			continue
		}
		local, proc := "", ""
		switch {
		case strings.HasPrefix(f[0], "LISTEN") && len(f) >= 4: // ss
			local = f[3]
			if m := rxSSProc.FindStringSubmatch(l); m != nil {
				proc = m[1]
			}
		case strings.HasPrefix(f[0], "tcp") && len(f) >= 6 && f[5] == "LISTEN": // netstat
			local = f[3]
			if len(f) >= 7 {
				if _, p, ok := strings.Cut(f[6], "/"); ok {
					proc = p
				}
			}
		default:
			continue
		}
		i := strings.LastIndex(local, ":")
		if i < 0 {
			continue
		}
		port, err := strconv.Atoi(local[i+1:])
		if err != nil || port <= 0 {
			continue
		}
		addr := strings.Trim(local[:i], "[]")
		if j := strings.Index(addr, "%"); j >= 0 {
			addr = addr[:j] // 127.0.0.53%lo
		}
		x := by[port]
		if x == nil {
			x = &listenPort{port: port}
			by[port] = x
		}
		if !containsStr(x.addrs, addr) {
			x.addrs = append(x.addrs, addr)
		}
		if x.proc == "" {
			x.proc = proc
		}
	}
	var res []listenPort
	for _, x := range by {
		res = append(res, *x)
	}
	sort.Slice(res, func(i, j int) bool { return res[i].port < res[j].port })
	return res
}

func containsStr(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

type listenMsg struct {
	sid   int
	ports []listenPort
	err   error
}

// openListening (l im Tunnel-Panel): lauschende Dienste am Server.
func (a *App) openListening(s *session) tea.Cmd {
	if !canQuickTunnel(s) || s.netDevice() || a.safetyKind(s) != "unix" {
		a.flash(i18n.T("Lauschende Dienste gibt es nur auf Linux- und Unix-Servern über SSH"))
		return nil
	}
	cl, sid := s.client, s.id
	a.flash(i18n.T("Lese lauschende Dienste (ss -ltn) …"))
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		res, err := cl.Exec(ctx, "ss -ltnpH 2>/dev/null || netstat -ltnp 2>/dev/null")
		return listenMsg{sid: sid, ports: parseListening(string(res.Output)), err: err}
	}
}

func listenScheme(port int) string {
	switch port {
	case 443, 8443, 9443, 10443:
		return "https"
	}
	return "http"
}

func (a *App) listenDone(m listenMsg) tea.Cmd {
	s := a.byID(m.sid)
	if s == nil {
		return nil
	}
	if len(m.ports) == 0 {
		if m.err != nil {
			a.flashErr(i18n.T("Lauschende Dienste: ") + humanErr(m.err))
		} else {
			a.flash(i18n.T("Keine lauschenden TCP-Dienste gefunden (ss oder netstat fehlt?)"))
		}
		return nil
	}
	var items []pickItem
	for _, p := range m.ports {
		where := strings.Join(p.addrs, ", ")
		only := true
		for _, ad := range p.addrs {
			if !localURLHost(ad) {
				only = false
			}
		}
		hint := where
		if only {
			hint = i18n.T("nur am Server · ") + where
		}
		items = append(items, pickItem{value: strconv.Itoa(p.port), label: fmt.Sprintf("%5d", p.port), detail: orDefault(p.proc, "?"), hint: trunc(hint, 40)})
	}
	p := newPicker(i18n.T("Dienste auf ")+s.conn.Alias, i18n.T("Port oder Programm"), items, "\x00", func(it pickItem) tea.Cmd {
		port, _ := strconv.Atoi(it.value)
		return a.openViaTunnel(s, fmt.Sprintf("%s://localhost:%d/", listenScheme(port), port))
	})
	p.help = i18n.T("Dienste, die auf dem Server lauschen (ss -ltn). ⏎ öffnet einen Schnelltunnel und den Browser. Programmnamen sieht man nur für eigene Prozesse oder als root.")
	p.keys = [][2]string{{"⏎", i18n.T("Tunnel + Browser")}, {"Esc", i18n.T("zurück")}}
	return a.openPicker(p)
}
