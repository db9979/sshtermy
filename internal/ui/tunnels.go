package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"sort"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/audit"
	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/psremote"
	"github.com/db9979/sshtermy/internal/safe"
	"github.com/db9979/sshtermy/internal/sshx"
	"github.com/db9979/sshtermy/internal/tunnels"
)

// Tunnel-Suche (F6 u, Palette „Tunnel aufspüren“, Ordner): welche Tunnel
// halten die Maschinen offen? Lesen ist nur lesend (internal/tunnels).
// Bestätigen speichert einen Grund an der Verbindung (Connection.Facts,
// gesynct). Abschalten ist Gefahr: zeigt die Befehle und den Rückweg, fragt
// mit j zweimal und ist gesperrt, wenn sshTermy selbst über den Tunnel
// verbunden ist. u nimmt das Abschalten zurück.

type tunHost struct {
	conn domain.Connection
	host *tunnels.Host
	ips  []string // aufgelöste Adressen der Verbindung (eigene Leitung erkennen)
	err  string
	done bool
}

type tunState struct {
	seq    int
	busy   bool
	title  string
	single bool
	hosts  []tunHost
	cancel context.CancelFunc
	// gewählter Fund (Detailansicht)
	curConn, curID string
	ai             map[string]string // connID|ID → KI-Einschätzung
	aiBusy         string            // connID|ID, für den die KI gerade schreibt
	actBusy        string            // connID|ID, der gerade abgeschaltet wird
	// Tunnel-Wache
	watchAt   map[string]time.Time // connID → letzte Prüfung
	watchBusy map[string]bool
}

type tunMsg struct {
	seq   int
	i     int
	host  *tunnels.Host
	ips   []string
	err   error
	watch string // connID: Ergebnis der Tunnel-Wache
}

type tunActMsg struct {
	connID, id string
	act        tunnels.Action
	undo       bool
	out        string
	err        error
}

type tunAIMsg struct {
	key, text string
	err       error
}

// tunUndo: Rückweg eines Abschaltens (lokal je Verbindung).
type tunUndo struct {
	At      time.Time      `json:"at"`
	ID      string         `json:"id"`
	Label   string         `json:"label"`
	Action  tunnels.Action `json:"action"`
	Windows bool           `json:"windows,omitempty"`
}

// tunScanable: Server über SSH oder WinRM (keine Switches).
func tunScanable(c domain.Connection) bool {
	if isNetConn(c) || c.Device == domain.DeviceNetwork || c.Profile != nil && c.Profile.Family == domain.FamilyNetwork {
		return false
	}
	return c.Protocol == domain.ProtoSSH || c.Protocol == domain.ProtoWinRM || c.Protocol == ""
}

// tunExec: Skript auf dem Host ausführen. Linux wenn möglich als root, Windows
// über PowerShell. Nutzt einen offenen Tab, sonst eine stille Verbindung.
// quiet: nie nachfragen (Tunnel-Wache). Nur auf dem UI-Goroutine aufrufen;
// das Ergebnis läuft in jeder Goroutine.
// In Tests austauschbar.
var tunExec = func(a *App, c domain.Connection, quiet bool) func(ctx context.Context, script string, windows bool) (sshx.RunResult, bool, error) {
	var live *session
	for _, s := range a.sessions {
		if s.conn.ID == c.ID && s.state == stConnected && (s.client != nil || s.isWinRM()) {
			live = s
			break
		}
	}
	dial := patchDial(a)
	return func(ctx context.Context, script string, windows bool) (sshx.RunResult, bool, error) {
		if c.Protocol == domain.ProtoWinRM {
			var out string
			var err error
			if live != nil && live.isWinRM() && !quiet {
				out, err = a.winrmRun(ctx, live, script)
			} else {
				pw, perr := winrmPassword(c, func(label string) (string, error) {
					return "", fmt.Errorf(i18n.T("braucht eine Eingabe (%s), die Tunnel-Suche fragt ohne offenen Tab nicht"), label)
				}, func(string) {})
				if perr != nil {
					return sshx.RunResult{}, false, perr
				}
				out, err = psremote.Run(ctx, winrmConfig(c, pw), script)
				if err != nil {
					err = winrmError(err, c)
				}
			}
			exit := 0
			if err != nil {
				exit = 1
			}
			return sshx.RunResult{Output: []byte(out), Exit: exit}, strings.Contains(out, "root=1"), err
		}
		var r stdinRunner
		if live != nil && live.client != nil {
			r = live.client
		} else {
			cl, err := dial(ctx, c)
			if err != nil {
				return sshx.RunResult{}, false, err
			}
			defer cl.Close()
			r = cl
		}
		if windows {
			res, err := r.ExecInput(ctx, psremote.CommandLine(script), nil)
			return res, strings.Contains(string(res.Output), "root=1"), err
		}
		return privLinux(ctx, r, c, script)
	}
}

// openTunnels: F6 u am Server.
func (a *App) openTunnels(s *session) tea.Cmd {
	if s == nil || !tunScanable(s.conn) || s.netDevice() {
		if s != nil {
			s.host.err = i18n.T("Tunnel-Suche geht bei Servern über SSH oder WinRM")
		}
		return nil
	}
	c := s.conn
	if s.prof.Family == domain.FamilyWindows && c.Profile == nil {
		c.Profile = &domain.SystemProfile{Family: domain.FamilyWindows}
	}
	return a.runTunnels(c.Alias, true, []domain.Connection{c})
}

// openTunnelsFolder: Palette/Manager: alle Server im Ordner.
func (a *App) openTunnelsFolder() tea.Cmd {
	return a.folderPicker(i18n.T("Tunnel aufspüren: Ordner wählen"), tunScanable,
		i18n.T("Nur lesend, ohne Rückfragen: Hosts, die ein Passwort oder eine Eingabe bräuchten, werden übersprungen. Mit sudo ohne Passwort sieht die Suche alle Prozesse."),
		func(folder string) tea.Cmd {
			where := folder
			if where == "" {
				where = i18n.T("alle Verbindungen")
			}
			var conns []domain.Connection
			for _, c := range a.st.Connections() {
				if tunScanable(c) && domain.InFolder(c.Group, folder) {
					conns = append(conns, c)
				}
			}
			return a.runTunnels(where, false, conns)
		})
}

func (a *App) runTunnels(title string, single bool, conns []domain.Connection) tea.Cmd {
	if len(conns) == 0 {
		a.flash(i18n.T("Keine Server im Ordner"))
		return nil
	}
	t := &a.tun
	if t.cancel != nil {
		t.cancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	ai := t.ai
	watchAt, watchBusy := t.watchAt, t.watchBusy
	*t = tunState{seq: t.seq + 1, busy: true, title: title, single: single, cancel: cancel, ai: ai, watchAt: watchAt, watchBusy: watchBusy}
	runs := make([]func(context.Context, string, bool) (sshx.RunResult, bool, error), len(conns))
	for i, c := range conns {
		t.hosts = append(t.hosts, tunHost{conn: c})
		runs[i] = tunExec(a, c, false)
	}
	seq, ev := t.seq, a.events
	go func() {
		defer safe.Recover("ui/tunnels.go")
		defer cancel()
		forHosts(ctx, conns, 4, func(ctx context.Context, i int, c domain.Connection) {
			h, ips, err := tunScanOne(ctx, c, runs[i])
			ev <- tunMsg{seq: seq, i: i, host: h, ips: ips, err: err}
		})
	}()
	if single {
		a.flash(fmt.Sprintf(i18n.T("Tunnel-Suche auf %s (nur lesend) …"), title))
	} else {
		a.flash(fmt.Sprintf(i18n.T("Tunnel-Suche: lese %d Hosts …"), len(conns)))
	}
	return nil
}

// tunScanOne: Skript ausführen, auswerten, Adressen der Verbindung auflösen.
func tunScanOne(ctx context.Context, c domain.Connection, run func(context.Context, string, bool) (sshx.RunResult, bool, error)) (*tunnels.Host, []string, error) {
	if ctx.Err() != nil {
		return nil, nil, ctx.Err()
	}
	win := connWindows(c)
	script := tunnels.LinuxScript()
	if win {
		script = tunnels.WindowsScript()
	}
	rctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	res, root, err := run(rctx, script, win)
	out := string(res.Output)
	if err != nil && !errors.Is(err, errSudoTyped) && strings.TrimSpace(out) == "" {
		return nil, nil, err
	}
	h := tunnels.Parse(out, time.Now())
	h.Root = h.Root || root
	var ips []string
	if net.ParseIP(c.Host) == nil && c.Host != "" {
		lctx, lcancel := context.WithTimeout(ctx, 3*time.Second)
		ips, _ = net.DefaultResolver.LookupHost(lctx, c.Host)
		lcancel()
	}
	return &h, ips, nil
}

func (a *App) tunMsgs(msg tea.Msg) (tea.Cmd, bool) {
	switch m := msg.(type) {
	case tunMsg:
		if m.watch != "" {
			a.tunWatchDone(m)
			return nil, true
		}
		t := &a.tun
		if m.seq != t.seq || m.i >= len(t.hosts) {
			return nil, true
		}
		x := &t.hosts[m.i]
		x.done, x.host, x.ips = true, m.host, m.ips
		if m.err != nil {
			x.err = humanErr(m.err)
		}
		if m.host != nil {
			a.saveTunnels(x.conn.ID, m.host, m.ips)
		}
		t.busy = false
		for _, y := range t.hosts {
			if !y.done {
				t.busy = true
			}
		}
		if !t.busy {
			a.showTunnelList()
		}
		return nil, true
	case tunActMsg:
		a.tunActDone(m)
		return nil, true
	case tunAIMsg:
		t := &a.tun
		if t.aiBusy == m.key {
			t.aiBusy = ""
		}
		if t.ai == nil {
			t.ai = map[string]string{}
		}
		if m.err != nil {
			t.ai[m.key] = "× " + humanErr(m.err)
		} else {
			t.ai[m.key] = m.text
		}
		if a.modal != nil && a.modal.tun {
			a.showTunnelDetail()
		}
		return nil, true
	}
	return nil, false
}

// ---------------------------------------------------------------- Speicher

type tunRecord struct {
	Host tunnels.Host `json:"host"`
	IPs  []string     `json:"ips,omitempty"`
}

func (a *App) saveTunnels(connID string, h *tunnels.Host, ips []string) {
	if raw, err := json.Marshal(tunRecord{Host: *h, IPs: ips}); err == nil {
		_ = a.st.SetExtraReport("tn", connID, raw)
	}
}

func (a *App) storedTunnels(connID string) *tunRecord {
	raw := a.st.ExtraReport("tn", connID)
	if len(raw) == 0 {
		return nil
	}
	var r tunRecord
	if json.Unmarshal(raw, &r) != nil {
		return nil
	}
	return &r
}

func (a *App) tunUndos(connID string) []tunUndo {
	var us []tunUndo
	if raw := a.st.ExtraReport("tnu", connID); len(raw) > 0 {
		_ = json.Unmarshal(raw, &us)
	}
	return us
}

func (a *App) setTunUndos(connID string, us []tunUndo) {
	if len(us) > 20 {
		us = us[len(us)-20:]
	}
	var raw []byte
	if len(us) > 0 {
		raw, _ = json.Marshal(us)
	}
	_ = a.st.SetExtraReport("tnu", connID, raw)
}

// ---------------------------------------------------------------- Einordnen

// tunCtx: was sshTermy über die Verbindung weiß.
func (a *App) tunCtx(c domain.Connection, ips []string) tunnels.Context {
	ctx := tunnels.Context{
		AutoRelay:   !a.st.Settings().TunnelAskRelay,
		ConnUser:    c.Username,
		Confirmed:   map[string]string{},
		ViaRelay:    c.RelayID != "",
		ConnHost:    c.Host,
		ConnHostIPs: ips,
	}
	for _, r := range a.st.Relays() {
		ctx.Relays = append(ctx.Relays, tunnels.RelayRef{Name: r.Name, Base: r.Base, FP: r.FP})
	}
	for _, t := range a.st.Tunnels(c.ID) {
		if t.Kind == domain.TunnelRemote {
			ctx.OwnRemote = append(ctx.OwnRemote, t.BindPort)
		}
	}
	// aktuelle Bestätigungen (Facts können sich seit dem Lesen geändert haben)
	if cur, ok := a.st.Connection(c.ID); ok {
		c = cur
	}
	for k, v := range c.Facts {
		if id, ok := strings.CutPrefix(k, "tunnel:"); ok {
			ctx.Confirmed[id] = v
		}
	}
	return ctx
}

func (a *App) tunRated(x tunHost) []tunnels.Rated {
	if x.host == nil {
		return nil
	}
	return tunnels.Classify(*x.host, a.tunCtx(x.conn, x.ips))
}

// tunMark: Ampelzeichen.
func tunMark(l tunnels.Level) string {
	switch l {
	case tunnels.Own:
		return "✓"
	case tunnels.Confirmed:
		return "●"
	case tunnels.Suspicious:
		return "▲"
	}
	return "×"
}

func tunLevelText(l tunnels.Level) string {
	switch l {
	case tunnels.Own:
		return i18n.T("eigen")
	case tunnels.Confirmed:
		return i18n.T("bestätigt")
	case tunnels.Suspicious:
		return i18n.T("verdächtig")
	}
	return i18n.T("unbekannt")
}

// tunCountText: „2 unbekannt · 1 bestätigt · 1 eigen“.
func tunCountText(rs []tunnels.Rated) string {
	if len(rs) == 0 {
		return i18n.T("keine Tunnel gefunden")
	}
	own, ok, bad, sus := tunnels.Counts(rs)
	var p []string
	if sus > 0 {
		p = append(p, fmt.Sprintf(i18n.T("%d verdächtig"), sus))
	}
	if bad-sus > 0 {
		p = append(p, fmt.Sprintf(i18n.T("%d unbekannt"), bad-sus))
	}
	if ok > 0 {
		p = append(p, fmt.Sprintf(i18n.T("%d bestätigt"), ok))
	}
	if own > 0 {
		p = append(p, fmt.Sprintf(i18n.T("%d eigen"), own))
	}
	return strings.Join(p, " · ")
}

func tunTitle(r tunnels.Rated) string {
	s := r.Tool
	if r.Kind == tunnels.KindShell {
		s += " (" + i18n.T("Shell am Socket") + ")"
	}
	if tgt := tunTarget(r); tgt != "" {
		s += " → " + tgt
	}
	return s
}

func tunTarget(r tunnels.Rated) string {
	switch {
	case r.Toward != "":
		return r.Toward + " (" + r.Target + ")"
	case r.Target != "":
		return r.Target
	case len(r.Remotes) > 0:
		return r.Remotes[0]
	}
	return ""
}

// ---------------------------------------------------------------- Ansicht

// showTunnelList: alle Funde als Auswahlliste, schlimmste zuerst.
func (a *App) showTunnelList() {
	t := &a.tun
	type row struct {
		x tunHost
		r tunnels.Rated
	}
	var rows []row
	var errs []string
	notRoot := 0
	var hostsRated []tunnels.HostRated
	for _, x := range t.hosts {
		if x.err != "" {
			errs = append(errs, x.conn.Alias+": "+x.err)
		}
		if x.host != nil && !x.host.Root {
			notRoot++
		}
		rs := a.tunRated(x)
		hostsRated = append(hostsRated, tunnels.HostRated{Name: x.conn.Alias, Rated: rs})
		for _, r := range rs {
			rows = append(rows, row{x, r})
		}
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].r.Level > rows[j].r.Level })
	var items []pickItem
	if !t.single && len(rows) > 0 {
		items = append(items, pickItem{value: "\x00map", label: "▸ " + i18n.T("Karte: wer tunnelt wohin"), hint: fmt.Sprint(len(tunnels.Edges(hostsRated)))})
	}
	for _, rw := range rows {
		label := tunMark(rw.r.Level) + " " + trunc(tunTitle(rw.r), 60)
		if !t.single {
			label = tunMark(rw.r.Level) + " " + trunc(rw.x.conn.Alias, 18) + "  " + trunc(tunTitle(rw.r), 50)
		}
		hint := tunLevelText(rw.r.Level)
		if rw.r.Lifeline {
			hint += " · " + i18n.T("deine Leitung")
		}
		items = append(items, pickItem{value: rw.x.conn.ID + "\x00" + rw.r.ID, label: label, hint: hint,
			detail: trunc(tunnels.StartText(rw.r.Start), 50), search: rw.r.Cmd + " " + rw.r.User + " " + rw.x.conn.Alias})
	}
	for _, e := range errs {
		items = append(items, pickItem{value: "\x00err", label: "× " + trunc(e, 80), disabled: i18n.T("nicht erreichbar")})
	}
	var all []tunnels.Rated
	for _, h := range hostsRated {
		all = append(all, h.Rated...)
	}
	help := tunCountText(all)
	if len(t.hosts) > 1 {
		help = fmt.Sprintf(i18n.T("%d Hosts gelesen"), len(t.hosts)-len(errs)) + " · " + help
	}
	if notRoot > 0 {
		help += ". " + i18n.T("Ohne sudo: fremde Prozesse ohne Verbindungen und Startweg.")
	}
	if len(items) == 0 {
		a.flashOK(fmt.Sprintf(i18n.T("%s: keine Tunnel gefunden"), t.title))
		return
	}
	title := i18n.T("Tunnel: ") + t.title
	p := newPicker(title, i18n.T("Werkzeug, Ziel, Benutzer oder Host suchen …"), items, t.curConn+"\x00"+t.curID, func(it pickItem) tea.Cmd {
		if it.value == "\x00map" {
			a.showTunnelMap()
			return nil
		}
		conn, id, _ := strings.Cut(it.value, "\x00")
		t.curConn, t.curID = conn, id
		a.showTunnelDetail()
		return nil
	})
	p.help = help + ". " + i18n.T("⏎ Einzelheiten: dort bestätigen, abschalten, KI fragen.")
	p.keys = [][2]string{{"⏎", i18n.T("Einzelheiten")}, {"ctrl+r", i18n.T("neu lesen")}, {"Esc", i18n.T("schließen")}}
	p.onKey = func(key string, it *pickItem) (tea.Cmd, bool) {
		if key == "ctrl+r" && !t.busy {
			a.pick = nil
			return a.tunRescan(), true
		}
		return nil, false
	}
	a.pick = p
}

// tunRescan: dieselben Hosts noch einmal lesen.
func (a *App) tunRescan() tea.Cmd {
	t := &a.tun
	var conns []domain.Connection
	for _, x := range t.hosts {
		if c, ok := a.st.Connection(x.conn.ID); ok {
			if x.conn.Profile != nil && c.Profile == nil {
				c.Profile = x.conn.Profile
			}
			conns = append(conns, c)
		}
	}
	return a.runTunnels(t.title, t.single, conns)
}

// tunFind: gewählter Fund.
func (a *App) tunFind(connID, id string) (tunHost, tunnels.Rated, bool) {
	for _, x := range a.tun.hosts {
		if x.conn.ID != connID {
			continue
		}
		for _, r := range a.tunRated(x) {
			if r.ID == id {
				return x, r, true
			}
		}
	}
	return tunHost{}, tunnels.Rated{}, false
}

// showTunnelDetail: ein Fund mit allem, was bekannt ist.
func (a *App) showTunnelDetail() {
	t := &a.tun
	x, r, ok := a.tunFind(t.curConn, t.curID)
	if !ok {
		a.modal = nil
		a.showTunnelList()
		return
	}
	st := a.s
	var lines []string
	var md strings.Builder
	head := tunMark(r.Level) + " " + tunTitle(r)
	lines = append(lines, st.Text.Bold(true).Render(head))
	fmt.Fprintf(&md, "# %s\n\n", head)
	tone := st.Danger
	switch r.Level {
	case tunnels.Own:
		tone = st.OK
	case tunnels.Confirmed:
		tone = st.Warn
	}
	lines = append(lines, tone.Render(tunLevelText(r.Level)+": "+r.Why))
	fmt.Fprintf(&md, "%s: %s\n\n", tunLevelText(r.Level), r.Why)
	if r.Note != "" {
		lines = append(lines, st.Muted.Render(i18n.T("Grund: "))+r.Note)
		fmt.Fprintf(&md, "%s%s\n\n", i18n.T("Grund: "), r.Note)
	}
	if r.Lifeline {
		lines = append(lines, st.Warn.Render("▲ "+i18n.T("sshTermy ist gerade über diesen Tunnel verbunden. Abschalten ist gesperrt, sonst sperrst du dich aus.")))
	}
	lines = append(lines, "")
	row := func(k, v string) {
		if v == "" {
			return
		}
		lines = append(lines, st.Muted.Render(fmt.Sprintf("%-12s ", k))+v)
		fmt.Fprintf(&md, "- **%s** %s\n", k, v)
	}
	row(i18n.T("Host"), x.conn.Alias)
	row(i18n.T("Art"), tunnels.KindText(r.Kind))
	row(i18n.T("Ziel"), tunTarget(r))
	row(i18n.T("Leitet"), strings.Join(r.Forwards, ", "))
	row(i18n.T("Verbunden"), strings.Join(r.Remotes, ", "))
	row(i18n.T("Lauscht"), strings.Join(r.Listens, ", "))
	row(i18n.T("Gestartet"), tunnels.StartText(r.Start))
	if r.Start.Line != "" {
		row(i18n.T("Cron-Zeile"), trunc(tunnels.Redact(r.Start.Line), 160))
	}
	if r.Start.File != "" && r.Start.How != "cron" {
		row(i18n.T("Datei"), r.Start.File)
	}
	if r.Start.Restart != "" {
		row(i18n.T("Neustart"), r.Start.Restart)
	}
	who := r.User
	if r.PID > 0 {
		who = strings.TrimSpace(fmt.Sprintf("%s (PID %d)", r.User, r.PID))
	}
	row(i18n.T("Benutzer"), who)
	if !r.Since.IsZero() {
		row(i18n.T("Läuft seit"), localTime(r.Since)+" ("+ago(r.Since)+")")
	}
	row(i18n.T("Schnittstelle"), strings.Join(r.Ifaces, ", "))
	row(i18n.T("Konfiguration"), r.Config)
	if r.Cmd != "" {
		lines = append(lines, "", st.Muted.Render("$ ")+trunc(r.Cmd, 400))
		fmt.Fprintf(&md, "\n```\n%s\n```\n", r.Cmd)
	}
	if len(r.Signs) > 0 {
		lines = append(lines, "", st.Danger.Render("▲ "+tunnels.SignText(r.Signs)))
	}
	key := t.curConn + "|" + t.curID
	switch {
	case t.aiBusy == key:
		lines = append(lines, "", st.AI.Render(spinGlyph(time.Now())+" "+i18n.T("KI schätzt ein …")))
	case t.ai[key] != "":
		lines = append(lines, "", st.AI.Render(i18n.T("KI-Einschätzung:")))
		for _, l := range strings.Split(t.ai[key], "\n") {
			lines = append(lines, "  "+l)
		}
		fmt.Fprintf(&md, "\n%s\n\n%s\n", i18n.T("KI-Einschätzung:"), t.ai[key])
	}
	if t.actBusy == key {
		lines = append(lines, "", st.Warn.Render(spinGlyph(time.Now())+" "+i18n.T("schaltet ab …")))
	}
	if us := a.tunUndoFor(x.conn.ID, r.ID); len(us) > 0 {
		u := us[len(us)-1]
		lines = append(lines, "", keyText(st.Muted, fmt.Sprintf(i18n.T("Abgeschaltet %s (%s) · u nimmt es zurück"), localTime(u.At), tunnels.StageText(u.Action.Stage))))
	}
	keys := i18n.T("o bestätigen · x abschalten · z KI-Einschätzung · ← Liste · c kopieren")
	if r.Level == tunnels.Own {
		keys = i18n.T("x abschalten · z KI-Einschätzung · ← Liste · c kopieren")
	}
	if len(a.tunUndos(x.conn.ID)) > 0 {
		keys = i18n.T("u zurücknehmen") + " · " + keys
	}
	lines = append(lines, "", st.Muted.Render(keys))
	scroll := 0
	if a.modal != nil && a.modal.kind == mText && a.modal.tun {
		scroll = a.modal.scroll
	}
	a.modal = textModal(i18n.T("Tunnel"), lines)
	a.modal.styled, a.modal.tun, a.modal.scroll, a.modal.copy = true, true, scroll, md.String()
}

// showTunnelMap: Karte über alle gelesenen Hosts.
func (a *App) showTunnelMap() {
	t := &a.tun
	var hosts []tunnels.HostRated
	for _, x := range t.hosts {
		hosts = append(hosts, tunnels.HostRated{Name: x.conn.Alias, Rated: a.tunRated(x)})
	}
	edges := tunnels.Edges(hosts)
	lines := []string{i18n.T("Wer tunnelt wohin (rot zuerst): ✓ eigen · ● bestätigt · × unbekannt · ▲ verdächtig"), ""}
	lines = append(lines, tunnels.MapLines(edges, tunMark)...)
	lines = append(lines, "", keyHint(i18n.T("← zurück zur Liste · c kopieren")))
	a.modal = textModal(i18n.T("Tunnel-Karte: ")+t.title, lines)
	a.modal.tun = true
	a.modal.copy = strings.ReplaceAll(strings.Join(lines, "\n"), hintMark, "")
	t.curID = ""
}

// ---------------------------------------------------------------- Tasten

func (a *App) tunKey(key string) (tea.Cmd, bool) {
	t := &a.tun
	switch key {
	case "left", "backspace":
		a.modal = nil
		a.showTunnelList()
		return nil, true
	}
	if t.curID == "" {
		return nil, false // Karte
	}
	x, r, ok := a.tunFind(t.curConn, t.curID)
	if !ok {
		return nil, false
	}
	switch key {
	case "o":
		if r.Level == tunnels.Own {
			a.flash(i18n.T("Eigener Tunnel, braucht keine Bestätigung"))
			return nil, true
		}
		a.askTunnelConfirm(x, r)
		return nil, true
	case "x":
		return a.askTunnelOff(x, r), true
	case "u":
		return a.askTunnelUndo(x.conn.ID), true
	case "z":
		return a.tunnelAI(x, r), true
	case "r":
		a.modal = nil
		return a.tunRescan(), true
	}
	return nil, false
}

// askTunnelConfirm: Grund eingeben, leer nimmt die Bestätigung zurück.
func (a *App) askTunnelConfirm(x tunHost, r tunnels.Rated) {
	connID, id := x.conn.ID, r.ID
	body := fmt.Sprintf(i18n.T("%s auf %s als bekannt bestätigen. Kurzer Grund (z. B. „Wartungszugang Firma X“). Leer lassen nimmt die Bestätigung zurück.\n\nGilt für dieses Werkzeug mit diesem Ziel. Ändert sich das Ziel, meldet sich der Tunnel neu."), tunTitle(r), x.conn.Alias)
	m := inputModal(i18n.T("Tunnel bestätigen"), body, r.Note, func(text string) tea.Cmd {
		if err := a.setFact(connID, tunnels.FactKey(id), text); err != nil {
			a.flashErr(err.Error())
		} else if text == "" {
			a.flash(i18n.T("Bestätigung zurückgenommen"))
		} else {
			a.flashOK(i18n.T("Tunnel bestätigt"))
			a.audit.Add(audit.EvSettings, x.conn.Alias, "Tunnel bestätigt: "+id+" ("+text+")")
		}
		for i := range a.tun.hosts {
			if c, ok := a.st.Connection(a.tun.hosts[i].conn.ID); ok {
				a.tun.hosts[i].conn.Facts = c.Facts
			}
		}
		a.showTunnelDetail()
		return nil
	})
	m.in.Placeholder = i18n.T("Grund")
	m.onCancel = func() tea.Cmd { a.showTunnelDetail(); return nil }
	a.modal = m
}

// askTunnelOff: Stufe wählen, dann Befehle zeigen und zweimal bestätigen.
func (a *App) askTunnelOff(x tunHost, r tunnels.Rated) tea.Cmd {
	if r.Lifeline {
		a.flashErr(i18n.T("Darüber ist sshTermy gerade verbunden: Abschalten würde dich aussperren"))
		return nil
	}
	if a.tun.actBusy != "" {
		a.flash(i18n.T("Ein Abschalten läuft noch"))
		return nil
	}
	win := connWindows(x.conn) || x.host != nil && x.host.Windows
	stamp := time.Now().Format("20060102-150405")
	var items []pickItem
	for _, st := range []tunnels.Stage{tunnels.Stop, tunnels.Disable, tunnels.Quarantine} {
		act, err := tunnels.Plan(r, st, stamp, win)
		it := pickItem{value: fmt.Sprint(int(st)), label: tunnels.StageText(st)}
		if err != nil {
			it.disabled = err.Error()
		} else {
			it.detail = trunc(strings.Join(act.Steps, " ; "), 70)
			if len(act.Undo) == 0 {
				it.hint = i18n.T("ohne Rückweg")
			} else {
				it.hint = i18n.T("mit Rückweg")
			}
		}
		items = append(items, it)
	}
	p := newPicker(fmt.Sprintf(i18n.T("Abschalten: %s auf %s"), r.Tool, x.conn.Alias), i18n.T("Stufe …"), items, "1", func(it pickItem) tea.Cmd {
		var st tunnels.Stage
		fmt.Sscan(it.value, (*int)(&st))
		act, err := tunnels.Plan(r, st, stamp, win)
		if err != nil {
			a.flashErr(err.Error())
			return nil
		}
		a.askTunnelRun(x, r, act)
		return nil
	})
	p.help = i18n.T("Beenden hält ihn nur jetzt an. Deaktivieren sorgt dafür, dass er nicht wiederkommt. Sperren benennt zusätzlich die Konfiguration um bzw. maskiert den Dienst.")
	return a.openPicker(p)
}

func (a *App) askTunnelRun(x tunHost, r tunnels.Rated, act tunnels.Action) {
	var b strings.Builder
	if isProduction(x.conn) {
		b.WriteString(i18n.T("PRODUKTIV") + " · ")
	}
	fmt.Fprintf(&b, "%s (%s@%s)\n%s\n\n", x.conn.Alias, x.conn.Username, x.conn.ShowAddr(), tunTitle(r))
	b.WriteString(i18n.T("Läuft auf dem Server (mit sudo, wenn nötig):") + "\n")
	for _, s := range act.Steps {
		b.WriteString("  $ " + trunc(s, 200) + "\n")
	}
	if len(act.Undo) > 0 {
		b.WriteString("\n" + i18n.T("Rückweg (u):") + "\n")
		for _, s := range act.Undo {
			b.WriteString("  $ " + trunc(s, 200) + "\n")
		}
	} else {
		b.WriteString("\n" + i18n.T("Kein Rückweg.") + "\n")
	}
	if act.Note != "" {
		b.WriteString("\n" + act.Note + "\n")
	}
	b.WriteString("\n" + i18n.T("j zweimal = abschalten · n = abbrechen"))
	m := confirmModal(i18n.T("▲ Tunnel abschalten?"), b.String(), func() tea.Cmd { return a.runTunnelAction(x, r, act, false) })
	m.twice = true
	m.onCancel = func() tea.Cmd { a.showTunnelDetail(); return nil }
	a.modal = m
}

func (a *App) runTunnelAction(x tunHost, r tunnels.Rated, act tunnels.Action, undo bool) tea.Cmd {
	key := x.conn.ID + "|" + r.ID
	a.tun.actBusy = key
	run := tunExec(a, x.conn, false)
	script := act.Script()
	if undo {
		script = act.UndoScript()
		a.audit.Add(audit.EvConfig, x.conn.Alias, "Tunnel wieder eingeschaltet: "+r.ID)
	} else {
		a.audit.Add(audit.EvConfig, x.conn.Alias, "Tunnel abgeschaltet ("+tunnels.StageText(act.Stage)+"): "+r.ID+" · "+strings.Join(act.Steps, " ; "))
	}
	connID, id, win := x.conn.ID, r.ID, act.Windows
	a.flash(fmt.Sprintf(i18n.T("%s: %s …"), x.conn.Alias, tunnels.StageText(act.Stage)))
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		res, root, err := run(ctx, script, win)
		out := strings.TrimSpace(string(res.Output))
		if err == nil && res.Exit != 0 {
			err = fmt.Errorf("exit %d: %s", res.Exit, lastLine(out))
			if !root && !win {
				err = fmt.Errorf("%w (%s)", err, i18n.T("ohne root-Rechte: sudo-Passwort an der Verbindung speichern"))
			}
		}
		return tunActMsg{connID: connID, id: id, act: act, undo: undo, out: out, err: err}
	}
}

func (a *App) tunActDone(m tunActMsg) {
	t := &a.tun
	t.actBusy = ""
	c, _ := a.st.Connection(m.connID)
	if m.err != nil {
		a.flashErr(c.Alias + ": " + humanErr(m.err))
		if a.modal != nil && a.modal.tun {
			a.showTunnelDetail()
		}
		return
	}
	us := a.tunUndos(m.connID)
	if m.undo {
		var keep []tunUndo
		dropped := false
		for i := len(us) - 1; i >= 0; i-- {
			if !dropped && us[i].ID == m.id {
				dropped = true
				continue
			}
			keep = append([]tunUndo{us[i]}, keep...)
		}
		a.setTunUndos(m.connID, keep)
		a.flashOK(fmt.Sprintf(i18n.T("%s: Tunnel wieder eingeschaltet"), c.Alias))
	} else {
		if len(m.act.Undo) > 0 {
			label := m.id
			if _, r, ok := a.tunFind(m.connID, m.id); ok {
				label = tunTitle(r)
			}
			us = append(us, tunUndo{At: time.Now(), ID: m.id, Label: label, Action: m.act, Windows: m.act.Windows})
			a.setTunUndos(m.connID, us)
		}
		a.flashOK(fmt.Sprintf(i18n.T("%s: %s erledigt"), c.Alias, tunnels.StageText(m.act.Stage)))
	}
	// Ergebnis prüfen: den Host neu lesen
	for i, x := range t.hosts {
		if x.conn.ID == m.connID {
			run := tunExec(a, x.conn, false)
			seq, ev, conn := t.seq, a.events, x.conn
			t.hosts[i].done = false
			t.busy = true
			go func() {
				defer safe.Recover("ui/tunnels.go")
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
				defer cancel()
				h, ips, err := tunScanOne(ctx, conn, run)
				ev <- tunMsg{seq: seq, i: i, host: h, ips: ips, err: err}
			}()
		}
	}
	a.modal = nil
}

func (a *App) tunUndoFor(connID, id string) []tunUndo {
	var out []tunUndo
	for _, u := range a.tunUndos(connID) {
		if u.ID == id {
			out = append(out, u)
		}
	}
	return out
}

// askTunnelUndo: Rückweg wählen und ausführen.
func (a *App) askTunnelUndo(connID string) tea.Cmd {
	us := a.tunUndos(connID)
	if len(us) == 0 {
		a.flash(i18n.T("Nichts zurückzunehmen"))
		return nil
	}
	c, ok := a.st.Connection(connID)
	if !ok {
		return nil
	}
	var items []pickItem
	for i := len(us) - 1; i >= 0; i-- {
		u := us[i]
		items = append(items, pickItem{value: fmt.Sprint(i), label: trunc(u.Label, 60), detail: trunc(strings.Join(u.Action.Undo, " ; "), 60),
			hint: localTime(u.At) + " · " + tunnels.StageText(u.Action.Stage)})
	}
	p := newPicker(fmt.Sprintf(i18n.T("Zurücknehmen auf %s"), c.Alias), i18n.T("Tunnel suchen …"), items, "", func(it pickItem) tea.Cmd {
		var i int
		fmt.Sscan(it.value, &i)
		if i < 0 || i >= len(us) {
			return nil
		}
		u := us[i]
		body := fmt.Sprintf("%s\n%s\n\n", c.Alias, u.Label)
		for _, s := range u.Action.Undo {
			body += "  $ " + trunc(s, 200) + "\n"
		}
		body += "\n" + i18n.T("j = wieder einschalten · n = abbrechen")
		x := tunHost{conn: c}
		r := tunnels.Rated{Tunnel: tunnels.Tunnel{ID: u.ID}}
		a.modal = confirmModal(i18n.T("Tunnel wieder einschalten?"), body, func() tea.Cmd { return a.runTunnelAction(x, r, u.Action, true) })
		return nil
	})
	return a.openPicker(p)
}

// tunnelAI: KI schätzt den Fund ein (nur geschwärzte Angaben).
func (a *App) tunnelAI(x tunHost, r tunnels.Rated) tea.Cmd {
	t := &a.tun
	key := x.conn.ID + "|" + r.ID
	if t.aiBusy != "" {
		return nil
	}
	ag, err := a.agentClientFor(x.conn)
	if err != nil {
		if t.ai == nil {
			t.ai = map[string]string{}
		}
		t.ai[key] = "× " + err.Error()
		a.showTunnelDetail()
		return nil
	}
	sys := ""
	if x.host != nil && x.host.Windows {
		sys = "Windows"
	} else if x.conn.Profile != nil {
		sys = strings.TrimSpace(x.conn.Profile.Family + " " + x.conn.Profile.OS)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "System: %s\nWerkzeug: %s (%s)\nZiel: %s\nWeiterleitungen: %s\nVerbindungen nach außen: %s\nLauscht: %s\n",
		sys, r.Tool, tunnels.KindText(r.Kind), tunTarget(r), strings.Join(r.Forwards, ", "), strings.Join(r.Remotes, ", "), strings.Join(r.Listens, ", "))
	fmt.Fprintf(&b, "Gestartet: %s\nBenutzer: %s\nBefehlszeile: %s\n", tunnels.StartText(r.Start), r.User, r.Cmd)
	if r.Start.Line != "" {
		fmt.Fprintf(&b, "Cron-Zeile: %s\n", tunnels.Redact(r.Start.Line))
	}
	if len(r.Signs) > 0 {
		fmt.Fprintf(&b, "Hinweise: %s\n", tunnels.SignText(r.Signs))
	}
	fmt.Fprintf(&b, "Einordnung bisher: %s (%s)\n", tunLevelText(r.Level), r.Why)
	material := b.String()
	t.aiBusy = key
	a.showTunnelDetail()
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		text, err := ag.TunnelJudge(ctx, material)
		return tunAIMsg{key: key, text: text, err: err}
	}
}

// ---------------------------------------------------------------- F6, Manager, Steckbrief

// tunStoredRated: letzter gespeicherter Stand einer Verbindung, eingeordnet.
func (a *App) tunStoredRated(c domain.Connection) ([]tunnels.Rated, time.Time, bool) {
	rec := a.storedTunnels(c.ID)
	if rec == nil {
		return nil, time.Time{}, false
	}
	return a.tunRated(tunHost{conn: c, host: &rec.Host, ips: rec.IPs}), rec.Host.At, true
}

// viewTunnelRow: Zeile „Tunnel“ in F6.
func (a *App) viewTunnelRow(b *strings.Builder, s *session, w int) {
	st := a.s
	label := st.Muted.Render(fmt.Sprintf("%-10s ", i18n.T("Tunnel")))
	rs, at, ok := a.tunStoredRated(s.conn)
	if !ok {
		b.WriteString(label + hostHang(st.Muted, i18n.T("nicht geprüft · u sucht (nur lesend)"), w) + "\n")
		return
	}
	_, _, bad, _ := tunnels.Counts(rs)
	style := st.OK
	if bad > 0 {
		style = st.Danger
	}
	b.WriteString(label + style.Render(trunc(tunCountText(rs), w-23)) + st.Muted.Render(" · "+ago(at)) + "\n")
}

// mgrTunnelLine: unter „Tunnel“ in der Manager-Spalte.
func (a *App) mgrTunnelLine(c domain.Connection) string {
	if !tunScanable(c) {
		return ""
	}
	s := a.s
	rs, at, ok := a.tunStoredRated(c)
	if !ok {
		return ""
	}
	_, _, bad, _ := tunnels.Counts(rs)
	style := s.Muted
	if bad > 0 {
		style = s.Danger
	}
	line := "  " + style.Render(i18n.T("Auf dem Server: ")+tunCountText(rs)) + s.Muted.Render(" · "+ago(at))
	return a.z.Click(line, func(tea.Mouse, bool) tea.Cmd { return a.runTunnels(c.Alias, true, []domain.Connection{c}) }) + "\n"
}

// briefTunnelLines: Abschnitt im Steckbrief (letzter Stand der Tunnel-Suche).
func (a *App) briefTunnelLines(c domain.Connection, width int) []string {
	st := a.s
	rs, at, ok := a.tunStoredRated(c)
	if !ok {
		return []string{"", st.Text.Bold(true).Render(i18n.T("Tunnel")), keyText(st.Muted, i18n.T("noch nicht gesucht · F6 › u (nur lesend)"))}
	}
	out := []string{"", st.Text.Bold(true).Render(i18n.T("Tunnel")) + st.Muted.Render(" · "+tunCountText(rs)+" · "+ago(at))}
	sort.SliceStable(rs, func(i, j int) bool { return rs[i].Level > rs[j].Level })
	for i, r := range rs {
		if i == 8 {
			out = append(out, keyText(st.Muted, fmt.Sprintf(i18n.T("  … %d weitere (F6 › u)"), len(rs)-8)))
			break
		}
		out = append(out, "  "+tunMark(r.Level)+" "+trunc(tunTitle(r), width-30)+st.Muted.Render(" · "+tunnels.StartText(r.Start)))
	}
	return out
}

// ---------------------------------------------------------------- Tunnel-Wache

const tunWatchEvery = 15 * time.Minute

func tunWatchLabel(v int) string {
	switch v {
	case -1:
		return i18n.T("aus")
	case 1:
		return i18n.T("alle Server")
	}
	return i18n.T("offene Tabs")
}

func (a *App) cycleTunWatch(dir int) tea.Cmd {
	vals := []int{0, 1, -1}
	cur := a.st.Settings().TunnelWatch
	i := 0
	for j, v := range vals {
		if v == cur {
			i = j
		}
	}
	next := vals[(i+dir+len(vals))%len(vals)]
	_ = a.st.UpdateSettings(func(s *domain.Settings) { s.TunnelWatch = next })
	return nil
}

func (a *App) toggleTunAskRelay() tea.Cmd {
	_ = a.st.UpdateSettings(func(s *domain.Settings) { s.TunnelAskRelay = !s.TunnelAskRelay })
	return nil
}

// tunWatchTick (jede Sekunde aus app.go): fällige Hosts still prüfen.
func (a *App) tunWatchTick(now time.Time) {
	mode := a.st.Settings().TunnelWatch
	if mode < 0 || a.lock != nil {
		return
	}
	t := &a.tun
	if t.watchAt == nil {
		t.watchAt, t.watchBusy = map[string]time.Time{}, map[string]bool{}
	}
	if len(t.watchBusy) >= 2 {
		return
	}
	var cand []domain.Connection
	seen := map[string]bool{}
	for _, s := range a.sessions {
		if s.state == stConnected && tunScanable(s.conn) && !s.netDevice() && (s.client != nil || s.isWinRM()) && !seen[s.conn.ID] {
			seen[s.conn.ID] = true
			c := s.conn
			if s.prof.Family == domain.FamilyWindows && c.Profile == nil {
				c.Profile = &domain.SystemProfile{Family: domain.FamilyWindows}
			}
			cand = append(cand, c)
		}
	}
	if mode == 1 {
		for _, c := range a.st.Connections() {
			if tunScanable(c) && !seen[c.ID] {
				cand = append(cand, c)
			}
		}
	}
	for _, c := range cand {
		if t.watchBusy[c.ID] {
			continue
		}
		last, ok := t.watchAt[c.ID]
		if !ok {
			// erster Lauf: gespeicherter Stand zählt, damit nicht alle auf einmal starten
			if rec := a.storedTunnels(c.ID); rec != nil {
				last = rec.Host.At
			} else {
				last = now.Add(-tunWatchEvery + time.Minute) // in einer Minute
			}
			t.watchAt[c.ID] = last
		}
		if now.Sub(last) < tunWatchEvery {
			continue
		}
		t.watchAt[c.ID], t.watchBusy[c.ID] = now, true
		run, ev, conn := tunExec(a, c, true), a.events, c
		go func() {
			defer safe.Recover("ui/tunnels.go")
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			defer cancel()
			h, ips, err := tunScanOne(ctx, conn, run)
			ev <- tunMsg{watch: conn.ID, host: h, ips: ips, err: err}
		}()
		if len(t.watchBusy) >= 2 {
			return
		}
	}
}

// tunWatchDone: neue unbekannte oder verdächtige Tunnel melden.
func (a *App) tunWatchDone(m tunMsg) {
	t := &a.tun
	delete(t.watchBusy, m.watch)
	if m.err != nil || m.host == nil {
		return
	}
	c, ok := a.st.Connection(m.watch)
	if !ok {
		return
	}
	old := map[string]bool{}
	if rec := a.storedTunnels(c.ID); rec != nil {
		for _, x := range rec.Host.Tunnels {
			old[x.ID] = true
		}
	}
	a.saveTunnels(c.ID, m.host, m.ips)
	var fresh []tunnels.Rated
	for _, r := range a.tunRated(tunHost{conn: c, host: m.host, ips: m.ips}) {
		if !old[r.ID] && r.Level >= tunnels.Unknown {
			fresh = append(fresh, r)
		}
	}
	// Liste offen? nachführen
	for i := range t.hosts {
		if t.hosts[i].conn.ID == c.ID {
			t.hosts[i].host, t.hosts[i].ips = m.host, m.ips
		}
	}
	if len(fresh) == 0 {
		return
	}
	r := fresh[0]
	text := fmt.Sprintf(i18n.T("▲ Neuer Tunnel auf %s: %s (%s)"), c.Alias, trunc(tunTitle(r), 60), tunLevelText(r.Level))
	if len(fresh) > 1 {
		text += fmt.Sprintf(i18n.T(" und %d weitere"), len(fresh)-1)
	}
	kind := toastWarn
	if r.Level == tunnels.Suspicious {
		kind = toastErr
	}
	conn := c
	a.pushToastOpen(kind, text, func() tea.Cmd {
		cmd := a.runTunnels(conn.Alias, true, []domain.Connection{conn})
		return cmd
	})
	a.sendDesktop("sshTermy · "+c.Alias, strings.TrimPrefix(text, "▲ "))
}
