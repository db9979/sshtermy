package ui

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/netconns"
	"github.com/db9979/sshtermy/internal/psremote"
	"github.com/db9979/sshtermy/internal/safe"
	"github.com/db9979/sshtermy/internal/sshx"
)

// Verbindungs-Blick (F6 o, Palette „Verbindungen“): welche Programme auf dem
// Rechner mit wem reden, live. Idee aus rustnet. Linux über ss und /proc,
// BSD/macOS über lsof, Windows über Get-NetTCPConnection (WinRM oder SSH),
// der eigene Rechner im Tab der lokalen Shell. Nur lesend; der Mitschnitt
// (netconns_capture.go) fragt vorher.

type ncMode int

const (
	ncList ncMode = iota
	ncHealth
)

type ncState struct {
	sid     int
	host    string
	back    screen
	seq     int
	cancel  context.CancelFunc
	tr      *netconns.Tracker
	loaded  bool
	err     string
	windows bool
	local   bool
	paused  bool
	pausedT *netconns.Tracker // eingefrorener Stand

	mode       ncMode
	group      bool
	collapsed  map[string]bool
	sortBy     int
	desc       bool
	showClosed bool
	noNames    bool
	finding    bool
	find       textinput.Model
	query      string
	filter     netconns.Filter
	sel, top   int
	hsel       int
	selKey     string

	mgr     map[string]ncRef  // IP → Verbindung aus dem Manager
	rdns    map[string]string // IP → Name (Reverse-DNS)
	asked   map[string]bool
	lookups int

	capturing bool
}

// ncRef: Verbindung aus dem Manager zu einer Adresse.
type ncRef struct {
	id, alias string
}

type ncSnapMsg struct {
	seq  int
	snap netconns.Snapshot
}

type ncEndMsg struct {
	seq int
	err error
}

type ncMgrMsg struct {
	seq int
	m   map[string]ncRef
}

type ncRDNSMsg struct {
	ip, name string
}

// ncLine: eine Zeile der Liste (Gruppe oder Verbindung).
type ncLine struct {
	group int // >= 0: Gruppenkopf
	view  netconns.View
	in    bool
}

// ncStream: Abfragen als Zeilenstrom (in Tests austauschbar).
var ncStream = func(cl *sshx.Client, ctx context.Context, script string, line func(string)) error {
	if cl == nil {
		return errors.New(i18n.T("Keine Verbindung"))
	}
	return cl.StreamScript(ctx, script, line)
}

// ncWinRun: eine Windows-Abfrage über SSH (in Tests austauschbar).
var ncWinRun = func(cl *sshx.Client, ctx context.Context, script string) (string, error) {
	if cl == nil {
		return "", errors.New(i18n.T("Keine Verbindung"))
	}
	res, err := cl.ExecInput(ctx, psremote.CommandLine(script), nil)
	return string(res.Output), err
}

// ncLocalStream: Skript auf diesem Rechner (lokale Shell).
var ncLocalStream = func(ctx context.Context, script string, line func(string)) error {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "powershell.exe", "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", "-")
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-s")
	}
	cmd.Stdin = strings.NewReader(script)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	scanLines(out, line)
	err = cmd.Wait()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

func scanLines(r io.Reader, line func(string)) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		line(sc.Text())
	}
}

// connsOK: geht der Verbindungs-Blick für diesen Tab?
func (a *App) connsOK(s *session) bool {
	if s == nil || s.state != stConnected {
		return false
	}
	if s.isLocal() || s.isWinRM() {
		return true
	}
	return s.client != nil && !s.netDevice()
}

func (s *session) windowsHost() bool {
	return s.isWinRM() || s.prof.Family == domain.FamilyWindows || s.conn.Profile != nil && s.conn.Profile.Family == domain.FamilyWindows ||
		s.isLocal() && runtime.GOOS == "windows"
}

// openNetConns: Verbindungs-Blick für den Tab öffnen.
func (a *App) openNetConns(s *session) tea.Cmd {
	if !a.connsOK(s) {
		a.flash(i18n.T("Verbindungen gibt es für verbundene Server (SSH, PowerShell) und die lokale Shell"))
		return nil
	}
	d := &a.nc
	back := a.scr
	if back == scrConns {
		back = d.back
	}
	if d.sid != s.id || d.tr == nil {
		a.stopConns()
		find := newInput("", false)
		find.Placeholder = i18n.T("Text, prozess:, port:, ziel:, zustand:, container:, /regex/")
		*d = ncState{sid: s.id, seq: d.seq + 1, collapsed: map[string]bool{}, find: find, rdns: map[string]string{}, asked: map[string]bool{},
			noNames: a.nc.noNames}
	}
	d.host, d.back, d.mode = s.tabName(), back, ncList
	d.windows, d.local = s.windowsHost(), s.isLocal()
	a.scr = scrConns
	if d.cancel != nil {
		return nil
	}
	d.tr = netconns.NewTracker()
	return tea.Batch(a.ncStart(s), a.ncLoadManager())
}

// stopConns: Abfragen beenden.
func (a *App) stopConns() {
	d := &a.nc
	if d.cancel != nil {
		d.cancel()
		d.cancel = nil
	}
	d.seq++
}

func (a *App) leaveConns() {
	a.stopConns()
	a.nc.tr = nil
	a.scr = a.nc.back
	if a.scr == scrConns || a.scr == scrUnlock {
		a.scr = scrTerminal
	}
}

// ncStart: Abfragen im Hintergrund, Ergebnisse über a.events.
func (a *App) ncStart(s *session) tea.Cmd {
	d := &a.nc
	ctx, cancel := context.WithCancel(context.Background())
	d.cancel = cancel
	ev, seq := a.events, d.seq
	send := func(m tea.Msg) {
		select {
		case ev <- m:
		case <-ctx.Done():
		}
	}
	var mu sync.Mutex
	p := netconns.NewParser()
	feed := func(l string) {
		mu.Lock()
		snap, ok := p.Feed(l)
		mu.Unlock()
		if ok {
			send(ncSnapMsg{seq: seq, snap: snap})
		}
	}
	var run func() error
	switch {
	case s.isLocal():
		script := netconns.UnixScript(2)
		if runtime.GOOS == "windows" {
			script = netconns.WindowsLoopScript(2)
		}
		local := ncLocalStream
		run = func() error { return local(ctx, script, feed) }
	case s.isWinRM():
		c, ask := s.conn, a.winrmAsk(s)
		run = func() error {
			pw, err := winrmPassword(c, ask, func(string) {})
			if err != nil {
				return err
			}
			cfg := winrmConfig(c, pw)
			return ncPoll(ctx, 4*time.Second, func(ctx context.Context) (string, error) {
				out, err := psremote.Run(ctx, cfg, netconns.WindowsScript)
				if err != nil && strings.TrimSpace(out) == "" {
					return "", winrmError(err, c)
				}
				return out, nil
			}, feed)
		}
	case s.windowsHost():
		cl, win := s.client, ncWinRun
		run = func() error {
			return ncPoll(ctx, 3*time.Second, func(ctx context.Context) (string, error) { return win(cl, ctx, netconns.WindowsScript) }, feed)
		}
	default:
		cl, stream := s.client, ncStream
		run = func() error { return stream(cl, ctx, netconns.UnixScript(2), feed) }
	}
	safe.Go("ui/netconns.go", func() {
		err := run()
		if ctx.Err() == nil {
			send(ncEndMsg{seq: seq, err: err})
		}
	})
	return nil
}

// ncPoll: Windows-Abfrage regelmäßig wiederholen (WinRM streamt nicht).
func ncPoll(ctx context.Context, every time.Duration, once func(context.Context) (string, error), feed func(string)) error {
	fails := 0
	for {
		rctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		out, err := once(rctx)
		cancel()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil && strings.TrimSpace(out) == "" {
			fails++
			if fails >= 3 {
				return err
			}
		} else {
			fails = 0
			for _, l := range strings.Split(out, "\n") {
				feed(l)
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(every):
		}
	}
}

// ncLoadManager: Adressen der Verbindungen im Manager (Hostnamen aufgelöst),
// damit Gegenstellen ihren Namen aus sshTermy zeigen.
func (a *App) ncLoadManager() tea.Cmd {
	type hc struct{ host, id, alias string }
	var list []hc
	direct := map[string]ncRef{}
	for _, c := range a.st.Connections() {
		h := strings.Trim(strings.TrimSpace(c.Host), "[]")
		if h == "" || c.Protocol == domain.ProtoLocal || c.Protocol == domain.ProtoSerial {
			continue
		}
		if ip := net.ParseIP(h); ip != nil {
			if _, ok := direct[ip.String()]; !ok {
				direct[ip.String()] = ncRef{c.ID, c.Alias}
			}
			continue
		}
		if len(list) < 400 {
			list = append(list, hc{h, c.ID, c.Alias})
		}
	}
	seq := a.nc.seq
	a.nc.mgr = direct
	if len(list) == 0 {
		return nil
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		out := map[string]ncRef{}
		for k, v := range direct {
			out[k] = v
		}
		var mu sync.Mutex
		var wg sync.WaitGroup
		sem := make(chan struct{}, 8)
		for _, x := range list {
			wg.Add(1)
			sem <- struct{}{}
			go func() {
				defer wg.Done()
				defer func() { <-sem }()
				defer safe.Recover("ui/netconns.go")
				ips, err := net.DefaultResolver.LookupHost(ctx, x.host)
				if err != nil {
					return
				}
				mu.Lock()
				for _, ip := range ips {
					if p := net.ParseIP(ip); p != nil {
						if _, ok := out[p.String()]; !ok {
							out[p.String()] = ncRef{x.id, x.alias}
						}
					}
				}
				mu.Unlock()
			}()
		}
		wg.Wait()
		return ncMgrMsg{seq: seq, m: out}
	}
}

// ncLookup: Reverse-DNS für neue Gegenstellen (höchstens 4 zugleich, 300 je Ansicht).
func (a *App) ncLookup(ips []string) tea.Cmd {
	d := &a.nc
	if d.noNames {
		return nil
	}
	var todo []string
	for _, ip := range ips {
		if d.asked[ip] || d.lookups >= 300 || ip == "" {
			continue
		}
		if _, ok := d.mgr[ip]; ok {
			continue
		}
		if p := net.ParseIP(ip); p == nil || p.IsLoopback() || p.IsUnspecified() || p.IsMulticast() {
			continue
		}
		d.asked[ip] = true
		d.lookups++
		todo = append(todo, ip)
	}
	if len(todo) == 0 {
		return nil
	}
	ev := a.events
	safe.Go("ui/netconns.go", func() {
		sem := make(chan struct{}, 4)
		var wg sync.WaitGroup
		for _, ip := range todo {
			wg.Add(1)
			sem <- struct{}{}
			go func() {
				defer wg.Done()
				defer func() { <-sem }()
				defer safe.Recover("ui/netconns.go")
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				names, _ := net.DefaultResolver.LookupAddr(ctx, ip)
				cancel()
				name := ""
				if len(names) > 0 {
					name = strings.TrimSuffix(names[0], ".")
				}
				select {
				case ev <- ncRDNSMsg{ip: ip, name: name}:
				case <-time.After(5 * time.Second):
				}
			}()
		}
		wg.Wait()
	})
	return nil
}

func (a *App) connsMsg(msg tea.Msg) (tea.Cmd, bool) {
	d := &a.nc
	switch m := msg.(type) {
	case ncSnapMsg:
		if m.seq != d.seq || d.tr == nil {
			return nil, true
		}
		d.tr.Update(m.snap)
		d.loaded, d.err = true, ""
		if m.snap.Source == "none" {
			d.err = i18n.T("Weder ss noch lsof gefunden: Paket iproute2 (Linux) oder lsof installieren")
		}
		var ips []string
		for _, c := range m.snap.Conns {
			if c.PeerIP != "" {
				ips = append(ips, c.PeerIP)
			}
		}
		return a.ncLookup(ips), true
	case ncEndMsg:
		if m.seq != d.seq {
			return nil, true
		}
		d.cancel = nil
		if m.err != nil && !errors.Is(m.err, context.Canceled) {
			d.err = i18n.T("Abfrage beendet: ") + humanErr(m.err)
		} else {
			d.err = i18n.T("Abfrage beendet")
		}
		return nil, true
	case ncMgrMsg:
		if m.seq == d.seq {
			d.mgr = m.m
		}
		return nil, true
	case ncRDNSMsg:
		if d.rdns != nil && m.name != "" {
			d.rdns[m.ip] = m.name
		}
		return nil, true
	case ncCapMsg:
		return a.ncCapDone(m), true
	}
	return nil, false
}

// ncTracker: angezeigter Stand (eingefroren bei Pause).
func (a *App) ncTracker() *netconns.Tracker {
	if a.nc.paused && a.nc.pausedT != nil {
		return a.nc.pausedT
	}
	return a.nc.tr
}

// ncName: Name einer Gegenstelle: erst Manager, dann Reverse-DNS.
func (a *App) ncName(ip string) (string, bool) {
	d := &a.nc
	if r, ok := d.mgr[ip]; ok {
		return r.alias, true
	}
	if d.noNames {
		return "", false
	}
	return d.rdns[ip], false
}

// ncViews: Zeilen mit Name, Dienst, Richtung und Klartext, gefiltert und sortiert.
func (a *App) ncViews() []netconns.View {
	d := &a.nc
	tr := a.ncTracker()
	if tr == nil {
		return nil
	}
	listen := tr.ListenPorts()
	rows := tr.Rows()
	if d.showClosed {
		seen := map[string]bool{}
		for _, r := range rows {
			seen[r.Key()] = true
		}
		for _, r := range tr.History() {
			if !seen[r.Key()] {
				seen[r.Key()] = true
				rows = append(rows, r)
			}
		}
	}
	out := make([]netconns.View, 0, len(rows))
	for _, r := range rows {
		v := netconns.View{Row: r, Dir: netconns.Direction(r.Conn, listen)}
		v.PeerName, _ = a.ncName(r.PeerIP)
		port, _ := netconns.ServicePort(r.Conn, listen)
		v.Service = netconns.Service(port)
		if b, ok := netconns.Cleartext(r.Conn, listen); ok {
			v.Clear = i18n.T(b)
		}
		if d.filter.Match(v) {
			out = append(out, v)
		}
	}
	netconns.Sort(out, d.sortBy, d.desc)
	return out
}

// ncLines: was die Liste zeigt (mit Gruppen).
func (a *App) ncLines() ([]ncLine, []netconns.Group) {
	d := &a.nc
	vs := a.ncViews()
	if !d.group {
		out := make([]ncLine, len(vs))
		for i, v := range vs {
			out[i] = ncLine{group: -1, view: v}
		}
		return out, nil
	}
	gs := netconns.Groups(vs)
	var out []ncLine
	for gi, g := range gs {
		out = append(out, ncLine{group: gi})
		if d.collapsed[g.Proc] {
			continue
		}
		for _, v := range g.Rows {
			out = append(out, ncLine{group: -1, view: v, in: true})
		}
	}
	return out, gs
}

func ncLineKey(l ncLine, gs []netconns.Group) string {
	if l.group >= 0 {
		return "g|" + gs[l.group].Proc
	}
	return l.view.Key()
}

// ncFollow: Auswahl bleibt auf derselben Verbindung, auch wenn die Liste sich umsortiert.
func (a *App) ncFollow(lines []ncLine, gs []netconns.Group) {
	d := &a.nc
	if d.selKey != "" {
		for i, l := range lines {
			if ncLineKey(l, gs) == d.selKey {
				d.sel = i
				return
			}
		}
	}
	d.sel = clamp(d.sel, 0, max(0, len(lines)-1))
}

func (a *App) ncMove(n int) {
	d := &a.nc
	if d.mode == ncHealth {
		d.hsel = max(0, d.hsel+n)
		return
	}
	lines, gs := a.ncLines()
	a.ncFollow(lines, gs)
	d.sel = clamp(d.sel+n, 0, max(0, len(lines)-1))
	if len(lines) > 0 {
		d.selKey = ncLineKey(lines[d.sel], gs)
	}
}

// ncCurrent: gewählte Zeile.
func (a *App) ncCurrent() (ncLine, []netconns.Group, bool) {
	lines, gs := a.ncLines()
	if len(lines) == 0 {
		return ncLine{}, gs, false
	}
	a.ncFollow(lines, gs)
	return lines[a.nc.sel], gs, true
}

func (a *App) updateConns(msg tea.Msg) tea.Cmd {
	d := &a.nc
	if mw, ok := msg.(tea.MouseWheelMsg); ok {
		if mw.Button == tea.MouseWheelUp {
			a.ncMove(-3)
		} else if mw.Button == tea.MouseWheelDown {
			a.ncMove(3)
		}
		return nil
	}
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		if d.finding {
			var cmd tea.Cmd
			d.find, cmd = d.find.Update(msg)
			return cmd
		}
		return nil
	}
	key := k.String()
	if d.finding {
		switch key {
		case "esc":
			d.finding, d.query = false, ""
			d.find.SetValue("")
			d.find.Blur()
			d.filter = netconns.ParseFilter("")
		case "enter", "down", "up":
			d.finding = false
			d.find.Blur()
		default:
			var cmd tea.Cmd
			d.find, cmd = d.find.Update(msg)
			d.query, d.sel, d.selKey = d.find.Value(), 0, ""
			d.filter = netconns.ParseFilter(d.query)
			return cmd
		}
		return nil
	}
	s := a.byID(d.sid)
	if key == "esc" || key == "q" {
		switch {
		case d.mode == ncHealth:
			d.mode = ncList
		case d.query != "":
			d.query = ""
			d.find.SetValue("")
			d.filter = netconns.ParseFilter("")
		default:
			a.leaveConns()
		}
		return nil
	}
	if s == nil || s.state != stConnected {
		d.err = i18n.T("Der Tab ist geschlossen")
		return nil
	}
	if d.mode == ncHealth {
		return a.ncHealthKey(s, key)
	}
	line, gs, have := a.ncCurrent()
	switch key {
	case "/":
		d.finding = true
		return d.find.Focus()
	case "up", "k":
		a.ncMove(-1)
	case "down", "j":
		a.ncMove(1)
	case "pgup":
		a.ncMove(-10)
	case "pgdown":
		a.ncMove(10)
	case "home":
		d.sel, d.selKey = 0, ""
	case "end":
		lines, _ := a.ncLines()
		d.sel, d.selKey = max(0, len(lines)-1), ""
	case "s":
		d.sortBy = (d.sortBy + 1) % netconns.SortCount
		a.flash(i18n.T("Sortiert nach ") + ncSortLabel(d.sortBy))
	case "r":
		d.desc = !d.desc
	case "a":
		d.group, d.sel = !d.group, 0
		if have {
			d.selKey = ncLineKey(line, gs)
		}
	case "left", "right":
		if d.group && have {
			proc := ""
			if line.group >= 0 {
				proc = gs[line.group].Proc
			} else {
				proc = line.view.Proc
			}
			d.collapsed[proc] = key == "left"
			if key == "left" {
				d.selKey = "g|" + proc
			}
		}
	case "space":
		if d.group && have && line.group >= 0 {
			p := gs[line.group].Proc
			d.collapsed[p] = !d.collapsed[p]
		}
	case "t":
		d.showClosed = !d.showClosed
		if d.showClosed {
			a.flash(i18n.T("Beendete Verbindungen der letzten 5 Minuten werden gezeigt"))
		}
	case "d":
		d.noNames = !d.noNames
		if !d.noNames {
			var ips []string
			for _, r := range a.nc.tr.Rows() {
				ips = append(ips, r.PeerIP)
			}
			return a.ncLookup(ips)
		}
	case "g":
		d.mode, d.hsel = ncHealth, 0
	case "p":
		d.paused = !d.paused
		if d.paused {
			d.pausedT = d.tr.Clone()
		} else {
			d.pausedT = nil
		}
	case "enter":
		if !have {
			return nil
		}
		if line.group >= 0 {
			p := gs[line.group].Proc
			d.collapsed[p] = !d.collapsed[p]
			return nil
		}
		a.ncShowDetail(line.view)
	case "o":
		if have && line.group < 0 {
			return a.ncOpenPeer(line.view)
		}
	case "m":
		if have && line.group < 0 {
			return a.ncAskCapture(s, line.view)
		}
	case "c":
		return a.ncCopy()
	case "R":
		return a.ncRustnet(s)
	}
	return nil
}

func (a *App) ncHealthKey(s *session, key string) tea.Cmd {
	d := &a.nc
	fs := netconns.Health(a.ncTracker(), time.Now())
	d.hsel = clamp(d.hsel, 0, max(0, len(fs)-1))
	switch key {
	case "up", "k":
		d.hsel = max(0, d.hsel-1)
	case "down", "j":
		d.hsel = min(max(0, len(fs)-1), d.hsel+1)
	case "g", "left":
		d.mode = ncList
	case "enter", "e":
		if len(fs) == 0 || fs[d.hsel].Check == "" {
			return nil
		}
		cmd := fs[d.hsel].Check
		a.leaveConns()
		return a.insertCommand(s, cmd)
	case "c":
		return a.ncCopy()
	}
	return nil
}

func ncSortLabel(i int) string {
	return [...]string{i18n.T("Rate"), i18n.T("Prozess"), i18n.T("Gegenstelle"), i18n.T("Zustand"), "Port", i18n.T("Alter")}[i]
}

// ncShowDetail: alles zu einer Verbindung.
func (a *App) ncShowDetail(v netconns.View) {
	now := time.Now()
	row := func(k, val string) string { return padRight(k, 16) + val }
	var l []string
	l = append(l, row(i18n.T("Protokoll"), strings.ToUpper(v.Proto)), row(i18n.T("Zustand"), v.State))
	if !v.Alive() {
		l = append(l, row("", fmt.Sprintf(i18n.T("beendet vor %s"), shortAge(now.Sub(v.Gone)))))
	}
	l = append(l, row(i18n.T("Lokal"), v.Local()))
	if p := v.Peer(); p != "" {
		name, mgr := a.ncName(v.PeerIP)
		if mgr {
			name += i18n.T(" (Verbindung im Manager, o öffnet sie)")
		}
		l = append(l, row(i18n.T("Gegenstelle"), p), row(i18n.T("Name"), orDefault(name, "—")))
	}
	switch v.Dir {
	case "in":
		l = append(l, row(i18n.T("Richtung"), i18n.T("eingehend")))
	case "out":
		l = append(l, row(i18n.T("Richtung"), i18n.T("ausgehend")))
	}
	if v.Service != "" {
		l = append(l, row(i18n.T("Dienst"), v.Service))
	}
	proc := orDefault(v.Proc, i18n.T("unbekannt (ohne root nur eigene Prozesse)"))
	if v.PID > 0 {
		proc += fmt.Sprintf(" · PID %d", v.PID)
	}
	l = append(l, row(i18n.T("Prozess"), proc))
	if v.Container != "" {
		l = append(l, row("Container", v.Container))
	}
	l = append(l, row(i18n.T("Gesehen seit"), shortAge(now.Sub(v.First))))
	if v.BytesRecv > 0 || v.BytesAcked > 0 {
		l = append(l, row(i18n.T("Empfangen"), humanBytes(v.BytesRecv)+fmt.Sprintf(" · %s/s", dkRate(v.In))),
			row(i18n.T("Gesendet"), humanBytes(v.BytesAcked)+fmt.Sprintf(" · %s/s", dkRate(v.Out))))
	}
	if v.RTT > 0 {
		l = append(l, row("RTT", fmt.Sprintf("%.1f ms", v.RTT)))
	}
	if v.SegsOut > 0 {
		q := 0.0
		if v.SegsOut > 0 {
			q = float64(v.Retrans) / float64(v.SegsOut) * 100
		}
		l = append(l, row(i18n.T("Neu gesendet"), fmt.Sprintf(i18n.T("%d von %d Segmenten (%.1f %%)"), v.Retrans, v.SegsOut, q)))
	}
	if v.RecvQ > 0 || v.SendQ > 0 {
		if v.State == netconns.StListen {
			l = append(l, row(i18n.T("Warteschlange"), fmt.Sprintf(i18n.T("%d wartend, %d Plätze"), v.RecvQ, v.SendQ)))
		} else {
			l = append(l, row("Recv-Q / Send-Q", fmt.Sprintf("%d / %d", v.RecvQ, v.SendQ)))
		}
	}
	if v.Clear != "" {
		l = append(l, "", "▲ "+i18n.T("Unverschlüsselt: Passwörter und Daten sind auf der Leitung lesbar. Besser: ")+v.Clear)
	}
	l = append(l, "", i18n.T("m schneidet diese Verbindung für Wireshark mit"))
	a.modal = textModal(i18n.T("Verbindung"), l)
	a.modal.copy = strings.Join(l, "\n")
}

func shortAge(d time.Duration) string {
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%d s", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%d min", int(d.Minutes()))
	}
	return fmt.Sprintf("%d h %d min", int(d.Hours()), int(d.Minutes())%60)
}

// ncOpenPeer: Gegenstelle als Verbindung aus dem Manager öffnen.
func (a *App) ncOpenPeer(v netconns.View) tea.Cmd {
	r, ok := a.nc.mgr[v.PeerIP]
	if !ok {
		a.flash(i18n.T("Die Gegenstelle steht nicht im Manager"))
		return nil
	}
	c, ok := a.st.Connection(r.id)
	if !ok {
		return nil
	}
	a.leaveConns()
	return a.connect(c)
}

// ncCopy: Liste oder Befunde als Markdown.
func (a *App) ncCopy() tea.Cmd {
	d := &a.nc
	var b strings.Builder
	fmt.Fprintf(&b, i18n.T("## Verbindungen auf %s (%s)")+"\n\n", d.host, time.Now().Format("02.01.2006 15:04"))
	if fs := netconns.Health(a.ncTracker(), time.Now()); len(fs) > 0 {
		b.WriteString("### " + i18n.T("Befunde") + "\n\n")
		for _, f := range fs {
			fmt.Fprintf(&b, "- %s %s", ncLevelMark(f.Level), f.Title)
			if f.Detail != "" {
				b.WriteString(": " + f.Detail)
			}
			if f.Check != "" {
				b.WriteString(" (`" + f.Check + "`)")
			}
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
	b.WriteString("| " + strings.Join([]string{i18n.T("Proto"), i18n.T("Zustand"), i18n.T("Prozess"), i18n.T("Lokal"), i18n.T("Gegenstelle"), i18n.T("Dienst"), "Container"}, " | ") + " |\n")
	b.WriteString("|---|---|---|---|---|---|---|\n")
	for _, v := range a.ncViews() {
		peer := v.Peer()
		if v.PeerName != "" {
			peer += " (" + v.PeerName + ")"
		}
		proc := v.Proc
		if v.PID > 0 {
			proc += fmt.Sprintf(" [%d]", v.PID)
		}
		svc := v.Service
		if v.Clear != "" {
			svc += " ▲"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s | %s |\n", v.Proto, v.State, proc, v.Local(), peer, svc, v.Container)
	}
	txt := b.String()
	go func() { _ = clipWrite(txt) }()
	a.flash(i18n.T("Als Markdown kopiert"))
	return tea.SetClipboard(txt)
}

func ncLevelMark(l netconns.Level) string {
	switch l {
	case netconns.Bad:
		return "●"
	case netconns.Warn:
		return "▲"
	}
	return "·"
}

// ncRustnet: ist rustnet installiert, im Terminal starten (nur eingefügt).
func (a *App) ncRustnet(s *session) tea.Cmd {
	tr := a.ncTracker()
	if tr == nil || !tr.Last.Rustnet {
		a.flash(i18n.T("rustnet ist auf diesem Rechner nicht installiert (github.com/domcyrus/rustnet)"))
		return nil
	}
	cmd := "sudo rustnet"
	if a.nc.windows || s.conn.Username == "root" {
		cmd = "rustnet"
	}
	a.leaveConns()
	return a.insertCommand(s, cmd)
}
