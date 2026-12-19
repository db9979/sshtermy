package ui

import (
	"context"
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/safe"
	"github.com/db9979/sshtermy/internal/sshx"
	"github.com/db9979/sshtermy/internal/tlscheck"
)

// TLS-Prüfer (Idee aus Netrix): Zertifikat einer Weboberfläche von außen
// ansehen (Aussteller, Namen, Laufzeit, Kette). Einzeln für host:port oder
// für alle Hosts eines Ordners (Ports 443, 8443, 8006, 9443), sortiert nach
// Dringlichkeit: abgelaufen, läuft in unter 30 Tagen ab, nicht
// vertrauenswürdig. Ist der Port von hier nicht erreichbar, aber ein Tab mit
// dem Host offen, geht die Prüfung durch diese SSH-Verbindung.

type tlsHost struct {
	conn domain.Connection
	res  []tlscheck.Result
	err  string
	done bool
}

type tlsState struct {
	seq    int
	busy   bool
	title  string
	hosts  []tlsHost
	cancel context.CancelFunc
}

type tlsMsg struct {
	seq    int
	i      int // -1 = Einzelprüfung
	res    []tlscheck.Result
	err    error
	target string
}

// tlsTarget: Vorschlag für die Eingabe (aktueller Tab bzw. Auswahl im Manager).
func (a *App) tlsTarget() (string, *sshx.Client) {
	if a.scr == scrTerminal {
		if s := a.current(); s != nil && !s.conn.Protocol.NoHost() && s.conn.Host != "" {
			cl := s.client
			if s.state != stConnected {
				cl = nil
			}
			return s.conn.Host + ":443", cl
		}
	}
	if c, ok := a.selectedConn(); ok && c.Host != "" && !c.Protocol.NoHost() {
		return c.Host + ":443", a.clientFor(c.ID)
	}
	return "", nil
}

// clientFor: SSH-Verbindung eines offenen Tabs zu dieser Verbindung.
func (a *App) clientFor(id string) *sshx.Client {
	for _, s := range a.sessions {
		if s.conn.ID == id && s.state == stConnected && s.client != nil {
			return s.client
		}
	}
	return nil
}

func splitHostPort(t string) (string, int, bool) {
	t = strings.TrimSpace(t)
	t = strings.TrimPrefix(strings.TrimPrefix(t, "https://"), "http://")
	if i := strings.IndexAny(t, "/?"); i >= 0 {
		t = t[:i]
	}
	if t == "" {
		return "", 0, false
	}
	h, p, err := net.SplitHostPort(t)
	if err != nil {
		return strings.Trim(t, "[]"), 443, true
	}
	n, err := strconv.Atoi(p)
	if err != nil || n <= 0 || n > 65535 {
		return "", 0, false
	}
	return h, n, true
}

// openTLSCheck: Eingabe host:port, dann Ergebnis.
func (a *App) openTLSCheck() tea.Cmd {
	val, cl := a.tlsTarget()
	a.modal = inputModal(i18n.T("TLS-Zertifikat prüfen"), i18n.T("Adresse der Weboberfläche, z. B. switch01:443, ilo-srv3:443 oder pve:8006"), val, func(t string) tea.Cmd {
		host, port, ok := splitHostPort(t)
		if !ok {
			a.flashErr(i18n.T("Adresse nicht verstanden"))
			return nil
		}
		return a.runTLSOne(host, port, cl)
	})
	return nil
}

func (a *App) runTLSOne(host string, port int, cl *sshx.Client) tea.Cmd {
	a.tlsc.seq++
	seq := a.tlsc.seq
	target := net.JoinHostPort(host, strconv.Itoa(port))
	a.flash(i18n.F("Prüfe %s …", target))
	return func() tea.Msg {
		defer safe.Recover("ui/tlsview.go")
		r, err := tlscheck.Check(context.Background(), nil, host, port, 6*time.Second)
		if err != nil && cl != nil {
			// Port von hier zu: über die offene SSH-Verbindung, vom Server aus gesehen
			via := func(ctx context.Context, network, _ string) (net.Conn, error) {
				return cl.Dial(network, net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
			}
			if r2, err2 := tlscheck.Check(context.Background(), via, host, port, 6*time.Second); err2 == nil {
				r, err = r2, nil
			}
		}
		if err != nil {
			return tlsMsg{seq: seq, i: -1, err: err, target: target}
		}
		return tlsMsg{seq: seq, i: -1, res: []tlscheck.Result{r}, target: target}
	}
}

func (a *App) openTLSFolder() tea.Cmd {
	return a.folderPicker(i18n.T("TLS-Zertifikate: alle Hosts im Ordner"), func(c domain.Connection) bool {
		return c.Host != "" && !c.Protocol.NoHost()
	}, i18n.T("Prüft je Host die Ports 443, 8443, 8006 und 9443 von diesem Rechner aus. Nichts wird am Gerät geändert."),
		func(folder string) tea.Cmd { return a.runTLSFolder(folder) })
}

func (a *App) runTLSFolder(folder string) tea.Cmd {
	var conns []domain.Connection
	seen := map[string]bool{}
	for _, c := range a.st.Connections() {
		if c.Host == "" || c.Protocol.NoHost() || seen[c.Host] {
			continue
		}
		if folder != "" && c.Group != folder && !strings.HasPrefix(c.Group, folder+domain.PathSep) {
			continue
		}
		seen[c.Host] = true
		conns = append(conns, c)
	}
	if len(conns) == 0 {
		a.flash(i18n.T("Keine passenden Verbindungen"))
		return nil
	}
	t := &a.tlsc
	if t.cancel != nil {
		t.cancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	where := folder
	if where == "" {
		where = i18n.T("alle Verbindungen")
	}
	*t = tlsState{seq: t.seq + 1, busy: true, title: where, cancel: cancel}
	for _, c := range conns {
		t.hosts = append(t.hosts, tlsHost{conn: c})
	}
	seq, ev := t.seq, a.events
	go func() {
		defer safe.Recover("ui/tlsview.go")
		defer cancel()
		forHosts(ctx, conns, 8, func(ctx context.Context, i int, c domain.Connection) {
			var res []tlscheck.Result
			var last error
			for _, p := range tlscheck.Ports {
				if ctx.Err() != nil {
					break
				}
				r, err := tlscheck.Check(ctx, nil, c.Host, p, 3*time.Second)
				if err != nil {
					last = err
					continue
				}
				res = append(res, r)
			}
			if len(res) > 0 {
				last = nil
			}
			ev <- tlsMsg{seq: seq, i: i, res: res, err: last}
		})
	}()
	a.showTLSFolder()
	return nil
}

func (a *App) tlsMsgs(msg tea.Msg) (tea.Cmd, bool) {
	m, ok := msg.(tlsMsg)
	if !ok {
		return nil, false
	}
	t := &a.tlsc
	if m.seq != t.seq {
		return nil, true
	}
	if m.i < 0 {
		if m.err != nil {
			a.modal = textModal(i18n.T("TLS-Zertifikat"), []string{m.target, "", i18n.T("Keine TLS-Verbindung: ") + m.err.Error()})
			return nil, true
		}
		a.modal = textModal(i18n.T("TLS-Zertifikat"), a.tlsLines(m.res[0], true))
		a.modal.styled = true
		return nil, true
	}
	if m.i >= len(t.hosts) {
		return nil, true
	}
	x := &t.hosts[m.i]
	x.done, x.res = true, m.res
	if m.err != nil {
		x.err = m.err.Error()
	}
	t.busy = false
	for _, y := range t.hosts {
		if !y.done {
			t.busy = true
		}
	}
	if !t.busy {
		now, warn := time.Now(), 0
		for _, y := range t.hosts {
			for _, r := range y.res {
				if r.DaysLeft(now) < 30 {
					warn++
				}
			}
		}
		if warn > 0 {
			a.flashErr(i18n.F("%d Zertifikat(e) abgelaufen oder bald fällig", warn))
		}
	}
	if a.modal != nil && a.modal.tls {
		a.showTLSFolder()
	}
	return nil, true
}

// tlsLines: Ergebnis einer Prüfung als gestaltete Zeilen.
func (a *App) tlsLines(r tlscheck.Result, full bool) []string {
	st := a.s
	now := time.Now()
	ok := lipgloss.NewStyle().Foreground(st.T.OK)
	warn := lipgloss.NewStyle().Foreground(st.T.Warn)
	lvl := []lipgloss.Style{ok, warn, st.Danger}[r.Level(now)]
	d := r.DaysLeft(now)
	left := i18n.F("noch %d Tage", d)
	if d < 0 {
		left = i18n.F("seit %d Tagen abgelaufen", -d)
	}
	trust := ok.Render("✓ " + i18n.T("gültig, Name passt"))
	switch r.VerifyErr {
	case "":
	case "untrusted":
		trust = warn.Render("! " + i18n.T("nicht vertrauenswürdig (selbst signiert oder eigene CA)"))
	case "name":
		trust = warn.Render("! " + i18n.T("Name passt nicht zum Zertifikat"))
	case "expired":
		trust = st.Danger.Render("× " + i18n.T("abgelaufen"))
	default:
		trust = warn.Render("! " + r.VerifyErr)
	}
	issuer := r.Issuer
	if r.SelfSigned {
		issuer += " · " + i18n.T("selbst signiert")
	}
	target := net.JoinHostPort(r.Host, strconv.Itoa(r.Port))
	lines := []string{
		st.Text.Bold(true).Render(target) + "  " + lvl.Render(left),
		st.Muted.Render(i18n.T("Gültig:")+" ") + r.NotBefore.Format("2006-01-02") + " – " + lvl.Render(r.NotAfter.Format("2006-01-02")),
		st.Muted.Render(i18n.T("Vertrauen:")+" ") + trust,
	}
	if full {
		names := r.Names
		if len(names) > 8 {
			names = append(names[:8:8], fmt.Sprintf("+%d", len(r.Names)-8))
		}
		lines = append(lines,
			st.Muted.Render(i18n.T("Ausgestellt für:")+" ")+st.Text.Render(r.Subject),
			st.Muted.Render(i18n.T("Namen:")+" ")+st.Text.Render(strings.Join(names, ", ")),
			st.Muted.Render(i18n.T("Aussteller:")+" ")+st.Text.Render(issuer),
			st.Muted.Render("TLS: ")+st.Text.Render(r.Version+" · "+r.Cipher),
		)
	}
	return lines
}

func (a *App) showTLSFolder() {
	t := &a.tlsc
	st := a.s
	now := time.Now()
	type row struct {
		r     tlscheck.Result
		alias string
	}
	var rows []row
	var none, fail []string
	done := 0
	for _, h := range t.hosts {
		if !h.done {
			continue
		}
		done++
		if len(h.res) == 0 {
			if h.err != "" {
				fail = append(fail, h.conn.Alias)
			} else {
				none = append(none, h.conn.Alias)
			}
			continue
		}
		for _, r := range h.res {
			rows = append(rows, row{r, h.conn.Alias})
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		li, lj := rows[i].r.Level(now), rows[j].r.Level(now)
		if li != lj {
			return li > lj
		}
		return rows[i].r.NotAfter.Before(rows[j].r.NotAfter)
	})
	var lines []string
	if t.busy {
		lines = append(lines, st.Muted.Render(i18n.F("Prüfe … %d von %d Hosts", done, len(t.hosts))), "")
	}
	for _, x := range rows {
		ls := a.tlsLines(x.r, false)
		lines = append(lines, st.Accent.Render(x.alias)+"  "+ls[0], "  "+ls[1], "  "+ls[2], "")
	}
	if len(rows) == 0 && !t.busy {
		lines = append(lines, i18n.T("Keine Weboberfläche mit TLS gefunden."), "")
	}
	if len(fail) > 0 {
		lines = append(lines, st.Muted.Render(i18n.T("Kein TLS auf 443/8443/8006/9443: ")+strings.Join(fail, ", ")))
	}
	title := i18n.T("TLS-Zertifikate") + " · " + t.title
	if a.modal != nil && a.modal.tls {
		a.modal.title, a.modal.lines = title, lines
		return
	}
	a.modal = textModal(title, lines)
	a.modal.styled, a.modal.tls = true, true
}
