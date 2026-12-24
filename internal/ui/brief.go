package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/brief"
	"github.com/db9979/sshtermy/internal/broadcast"
	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/psremote"
	"github.com/db9979/sshtermy/internal/safe"
	"github.com/db9979/sshtermy/internal/sshx"
)

// Steckbrief (F6 p, Manager p, Palette): was macht die Maschine? Inventur
// per Skript, nur lesend; Linux über SSH, Windows über WinRM oder OpenSSH,
// Switches aus Übersicht und letzter Konfigurationssicherung. Den Zweck
// vermutet die KI, der Admin bestätigt ihn (o). Gespeichert in brief.enc
// (nur dieser Rechner), Bestätigungen an der Verbindung (gehen mit dem Sync).

type briefHost struct {
	conn   domain.Connection
	b      *brief.Brief // frisch (mit Auszügen für die KI) oder gespeichert
	ai     *brief.AIResult
	err    string
	done   bool
	aiBusy bool
	aiNote string // warum ohne KI
	// KI-Tiefenanalyse (t, brief_deep.go)
	deepBusy bool
	deepNote string
}

type briefState struct {
	seq    int
	busy   bool
	title  string
	single bool
	hosts  []briefHost
	cancel context.CancelFunc
	memo   struct {
		ver int
		id  string
		rec *briefRecord
	}
	ver int // zählt jede Speicherung (Manager-Spalte)
	// purposes: Zweck je Verbindung für die Ordnerliste im Manager
	purposes    map[string]string
	purposesVer int
	// names: Adresse → Alias für „Namen statt IPs“ (brief_deep.go)
	names    map[string]string
	namesVer int
}

// briefRecord: was in brief.enc steht.
type briefRecord struct {
	Brief brief.Brief     `json:"brief"`
	AI    *brief.AIResult `json:"ai,omitempty"`
}

type briefMsg struct {
	seq, i int
	b      *brief.Brief
	err    error
}

type briefAIMsg struct {
	seq, i int
	res    *brief.AIResult
	err    error
}

// briefRunHost: Steckbrief ohne Rückfragen (Manager, Ordner; in Tests austauschbar).
// Wird auf dem UI-Goroutine aufgerufen: alles, was Sitzungen und App-Zustand
// liest (Switch-Übersicht offener Tabs, Dialer), wird hier eingesammelt; die
// gelieferte Funktion läuft danach nebenläufig und fasst a.sessions nicht an.
var briefRunHost = func(a *App) func(ctx context.Context, c domain.Connection) (*brief.Brief, error) {
	live := a.switchLiveAll()
	dial := a.quietDialer()
	return func(ctx context.Context, c domain.Connection) (*brief.Brief, error) {
		return a.briefQuiet(ctx, c, dial, live[c.ID])
	}
}

// briefable: Verbindungen, für die es einen Steckbrief gibt.
func briefable(c domain.Connection) bool {
	switch c.Protocol {
	case domain.ProtoSSH, domain.ProtoWinRM:
		return true
	}
	return isNetConn(c)
}

func connWindows(c domain.Connection) bool {
	return c.Protocol == domain.ProtoWinRM || c.Profile != nil && c.Profile.Family == domain.FamilyWindows
}

// briefQuiet: verbinden, Skript ausführen, auswerten – ohne Rückfragen.
// Switches werden nicht verbunden (gespeicherte Übersicht und Sicherung).
// live: Übersicht aus einem offenen Switch-Tab (vorher auf dem UI-Goroutine
// eingesammelt), nil = keine.
func (a *App) briefQuiet(ctx context.Context, c domain.Connection, dial broadcast.Dialer, live *brief.SwitchInput) (*brief.Brief, error) {
	switch {
	case isNetConn(c):
		return a.briefSwitch(c, live)
	case c.Protocol == domain.ProtoWinRM:
		pw, err := winrmPassword(c, func(label string) (string, error) {
			return "", fmt.Errorf(i18n.T("braucht eine Eingabe (%s), ohne offene Sitzung fragt der Steckbrief nicht"), label)
		}, func(string) {})
		if err != nil {
			return nil, err
		}
		out, err := briefWindows(func(script string) (string, error) {
			return psremote.Run(ctx, winrmConfig(c, pw), script)
		})
		if err != nil {
			return nil, winrmError(err, c)
		}
		return brief.ParseWindows(out, time.Now()), nil
	case c.Protocol != domain.ProtoSSH:
		return nil, errors.New(i18n.T("Steckbrief geht über SSH, WinRM und bei Switches"))
	}
	ex, err := dial(ctx, c)
	if err != nil {
		return nil, err
	}
	defer ex.Close()
	rctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	if connWindows(c) {
		out, err := briefWindows(func(script string) (string, error) {
			res, err := ex.Exec(rctx, psremote.CommandLine(script))
			return string(res.Output), err
		})
		if err != nil {
			return nil, err
		}
		return brief.ParseWindows(out, time.Now()), nil
	}
	if ex.NetDevice() {
		return a.briefSwitch(c, live)
	}
	if r, ok := ex.(stdinRunner); ok {
		out, err := briefLinux(rctx, r, c)
		if out == "" {
			return nil, err
		}
		return brief.ParseLinux(out, time.Now()), err
	}
	res, err := ex.Exec(rctx, "sh -c "+shQuote(brief.LinuxScript()))
	if err != nil && len(res.Output) == 0 {
		return nil, err
	}
	return brief.ParseLinux(string(res.Output), time.Now()), nil
}

// switchLive: was ein offener Switch-Tab über das Gerät weiß (nil = nichts).
// Nur auf dem UI-Goroutine aufrufen (liest s.host.sw).
func switchLive(s *session) *brief.SwitchInput {
	if s == nil || s.host.sw == nil {
		return nil
	}
	sw := s.host.sw
	in := &brief.SwitchInput{Model: sw.Model, Firmware: sw.Firmware, Uptime: sw.Uptime, Name: sw.Name, PortsUp: sw.PortsUp, PortsDown: sw.PortsDown}
	for _, v := range sw.VLANs {
		in.VLANs = append(in.VLANs, strings.TrimSpace(fmt.Sprintf("%d %s", v.ID, v.Name)))
	}
	return in
}

// switchLiveAll: Übersichten aller offenen Switch-Tabs je Verbindungs-ID.
// Nur auf dem UI-Goroutine aufrufen.
func (a *App) switchLiveAll() map[string]*brief.SwitchInput {
	m := map[string]*brief.SwitchInput{}
	for _, x := range a.sessions {
		if in := switchLive(x); in != nil {
			m[x.conn.ID] = in
		}
	}
	return m
}

// briefSwitch: Steckbrief eines Netzwerkgeräts aus dem, was sshTermy weiß.
// live kommt aus switchLive (nil = kein offener Tab); läuft auch nebenläufig,
// liest also nur den Store, keine Sitzungen.
func (a *App) briefSwitch(c domain.Connection, live *brief.SwitchInput) (*brief.Brief, error) {
	in := brief.SwitchInput{CPUPct: -1, MemPct: -1}
	if c.Profile != nil {
		in.Model, in.Firmware, in.OS = c.Profile.Model, c.Profile.Version, c.Profile.OS
	}
	if live != nil {
		in.Model, in.Firmware = orDefault(live.Model, in.Model), orDefault(live.Firmware, in.Firmware)
		in.Uptime, in.Name, in.PortsUp, in.PortsDown = live.Uptime, live.Name, live.PortsUp, live.PortsDown
		in.VLANs = append([]string(nil), live.VLANs...)
	}
	if bs := a.st.Backups(c.ID); len(bs) > 0 {
		if txt, err := a.st.LoadBackup(c.ID, bs[0].ID); err == nil {
			in.Config, in.BackupAt = txt, bs[0].Taken
		}
	}
	if in.Model == "" && in.Firmware == "" && in.Config == "" {
		return nil, errors.New(i18n.T("Noch nichts bekannt: im Tab F6 ⏎ (Übersicht) und b (Config sichern), dann p"))
	}
	return brief.FromSwitch(in, time.Now()), nil
}

// openBrief: F6 p in einem Tab.
func (a *App) openBrief(s *session) tea.Cmd {
	if s == nil {
		return nil
	}
	c := s.conn
	var run func(ctx context.Context) (*brief.Brief, error)
	switch {
	case s.netDevice():
		b, err := a.briefSwitch(c, switchLive(s))
		v := a.briefStart(c.Alias, true, []domain.Connection{c})
		a.showBrief() // sonst zeigt F6 p im Switch-Tab nichts
		return a.briefMsgs1(briefMsg{seq: v.seq, b: b, err: err})
	case s.isWinRM():
		run = func(ctx context.Context) (*brief.Brief, error) {
			out, err := briefWindows(func(script string) (string, error) { return a.winrmRun(ctx, s, script) })
			if err != nil {
				return nil, err
			}
			return brief.ParseWindows(out, time.Now()), nil
		}
	case s.client != nil && s.prof.Family == domain.FamilyWindows:
		cl := s.client
		run = func(ctx context.Context) (*brief.Brief, error) {
			out, err := briefWindows(func(script string) (string, error) {
				res, err := cl.Exec(ctx, psremote.CommandLine(script))
				return string(res.Output), err
			})
			if err != nil {
				return nil, err
			}
			return brief.ParseWindows(out, time.Now()), nil
		}
	case s.client != nil:
		cl := s.client
		run = func(ctx context.Context) (*brief.Brief, error) {
			out, err := briefLinux(ctx, cl, c)
			if out == "" {
				return nil, err
			}
			return brief.ParseLinux(out, time.Now()), err
		}
	default:
		s.host.err = i18n.T("Steckbrief geht über SSH, WinRM und bei Switches")
		return nil
	}
	v := a.briefStart(c.Alias, true, []domain.Connection{c})
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	v.cancel = cancel
	seq := v.seq
	a.showBrief()
	return func() tea.Msg {
		defer cancel()
		b, err := run(ctx)
		return briefMsg{seq: seq, b: b, err: err}
	}
}

// briefLive: Tab kann selbst einen Steckbrief erfassen (SSH nur verbunden).
func (s *session) briefLive() bool {
	return (s.client != nil && s.state == stConnected) || s.isWinRM() || s.netDevice()
}

func (a *App) briefStart(title string, single bool, conns []domain.Connection) *briefState {
	v := &a.brf
	if v.cancel != nil {
		v.cancel()
	}
	ver, memo := v.ver, v.memo
	*v = briefState{seq: v.seq + 1, busy: true, title: title, single: single, ver: ver}
	v.memo = memo
	for _, c := range conns {
		v.hosts = append(v.hosts, briefHost{conn: c})
	}
	return v
}

// runBriefConns: Steckbriefe ohne Rückfragen (Manager p, Ordner).
func (a *App) runBriefConns(title string, single bool, conns []domain.Connection) tea.Cmd {
	if len(conns) == 0 {
		a.flash(i18n.T("Keine Server oder Switches im Ordner"))
		return nil
	}
	v := a.briefStart(title, single, conns)
	if single {
		// gespeicherten zuerst zeigen, bis der frische da ist
		for i := range v.hosts {
			if rec := a.briefRecord(v.hosts[i].conn.ID); rec != nil {
				b := rec.Brief
				v.hosts[i].b, v.hosts[i].ai = &b, rec.AI
			}
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	v.cancel = cancel
	seq, ev, run := v.seq, a.events, briefRunHost(a)
	go func() {
		defer safe.Recover("ui/brief.go")
		defer cancel()
		forHosts(ctx, conns, 4, func(ctx context.Context, i int, c domain.Connection) {
			if ctx.Err() != nil {
				ev <- briefMsg{seq: seq, i: i, err: ctx.Err()}
				return
			}
			b, err := run(ctx, c)
			ev <- briefMsg{seq: seq, i: i, b: b, err: err}
		})
	}()
	a.showBrief()
	return nil
}

func (a *App) openBriefFolder() tea.Cmd {
	return a.folderPicker(i18n.T("Steckbrief: alle Maschinen im Ordner"), briefable,
		i18n.T("Nur lesend, ohne Rückfragen: Hosts, die ein Passwort oder eine Eingabe bräuchten, werden übersprungen. Switches kommen aus der letzten Sicherung, ohne Verbindung."),
		func(folder string) tea.Cmd { return a.runBriefFolder(folder) })
}

func (a *App) runBriefFolder(folder string) tea.Cmd {
	var conns []domain.Connection
	for _, c := range a.st.Connections() {
		if briefable(c) && domain.InFolder(c.Group, folder) {
			conns = append(conns, c)
		}
	}
	where := folder
	if where == "" {
		where = i18n.T("alle Verbindungen")
	}
	return a.runBriefConns(where, false, conns)
}

// ---------------------------------------------------------------- Speichern

func (a *App) briefRecord(connID string) *briefRecord {
	v := &a.brf
	if v.memo.rec != nil && v.memo.id == connID && v.memo.ver == v.ver {
		return v.memo.rec
	}
	raw := a.st.Brief(connID)
	var r *briefRecord
	if len(raw) > 0 {
		r = &briefRecord{}
		if json.Unmarshal(raw, r) != nil {
			r = nil
		}
	}
	v.memo.id, v.memo.ver, v.memo.rec = connID, v.ver, r
	return r
}

func (a *App) saveBrief(connID string, b *brief.Brief, ai *brief.AIResult) {
	rec := briefRecord{Brief: b.Store(), AI: ai}
	rec.Brief.Services, rec.Brief.Deps, rec.Brief.Risks, rec.Brief.Open, rec.Brief.Manage = nil, nil, nil, nil, nil
	if raw, err := json.Marshal(rec); err == nil {
		_ = a.st.SetBrief(connID, raw)
	}
	a.brf.ver++
}

// setFact: Bestätigung an der Verbindung speichern ("" löscht).
func (a *App) setFact(connID, key, text string) error {
	c, ok := a.st.Connection(connID)
	if !ok {
		return errors.New(i18n.T("Verbindung nicht gefunden"))
	}
	f := map[string]string{}
	for k, v := range c.Facts {
		f[k] = v
	}
	if text = strings.TrimSpace(text); text == "" {
		delete(f, key)
	} else {
		f[key] = text
	}
	c.Facts = f
	if len(f) == 0 {
		c.Facts = nil
	}
	c, err := a.st.UpsertConnection(c)
	if err != nil {
		return err
	}
	for _, s := range a.sessions {
		if s.conn.ID == connID {
			s.conn.Facts = c.Facts
		}
	}
	for i := range a.brf.hosts {
		if a.brf.hosts[i].conn.ID == connID {
			a.brf.hosts[i].conn.Facts = c.Facts
		}
	}
	a.brf.ver++
	return nil
}

// ---------------------------------------------------------------- Nachrichten

func (a *App) briefMsgs(msg tea.Msg) (tea.Cmd, bool) {
	switch m := msg.(type) {
	case briefMsg:
		return a.briefMsgs1(m), true
	case briefDeepMsg:
		a.briefDeepMsg(m)
		return nil, true
	case briefAIMsg:
		v := &a.brf
		if m.seq != v.seq || m.i >= len(v.hosts) {
			return nil, true
		}
		x := &v.hosts[m.i]
		x.aiBusy = false
		if m.err != nil {
			x.aiNote = i18n.T("KI: ") + m.err.Error()
		} else if m.res != nil {
			x.ai = m.res
			if x.b != nil {
				a.saveBrief(x.conn.ID, x.b, x.ai)
			}
		}
		a.refreshBrief()
		return nil, true
	}
	return nil, false
}

func (a *App) briefMsgs1(m briefMsg) tea.Cmd {
	v := &a.brf
	if m.seq != v.seq || m.i >= len(v.hosts) {
		return nil
	}
	x := &v.hosts[m.i]
	x.done = true
	if m.err != nil {
		x.err = m.err.Error()
	}
	var cmd tea.Cmd
	if m.b != nil {
		b := m.b
		b.Alias, b.Host = x.conn.Alias, x.conn.Host
		if b.User == "" {
			b.User = sshx.Effective(x.conn).Username
		}
		if prev := a.briefRecord(x.conn.ID); prev != nil {
			b.Delta, b.Changes, b.PrevAt = brief.Diff(&prev.Brief, b), nil, prev.Brief.At
			if len(b.Delta) == 0 && prev.Brief.HasChanges() && b.At.Sub(prev.Brief.At) < 24*time.Hour {
				// kurz danach noch einmal: alte Liste behalten (auch im alten Format)
				b.Delta, b.Changes, b.PrevAt = prev.Brief.Delta, prev.Brief.Changes, prev.Brief.PrevAt
			}
			x.ai = prev.AI
			brief.MergeHistory(&prev.Brief, b, b.At)
			if b.Deep == nil {
				b.Deep = prev.Brief.Deep
			}
		}
		x.b = b
		a.saveBrief(x.conn.ID, b, x.ai)
		cmd = a.briefAI(m.i)
	}
	v.busy = false
	for _, y := range v.hosts {
		if !y.done {
			v.busy = true
		}
	}
	a.refreshBrief()
	return cmd
}

// briefAI: Zweck von der KI (wenn eine erlaubt und erreichbar ist).
func (a *App) briefAI(i int) tea.Cmd {
	v := &a.brf
	x := &v.hosts[i]
	if x.b == nil {
		return nil
	}
	ag, err := a.agentClientFor(x.conn)
	if err != nil {
		x.aiNote = i18n.T("Zweck ohne KI: ") + err.Error()
		return nil
	}
	x.aiBusy, x.aiNote = true, ""
	material, seq := a.finishedBrief(*x, time.Now()).Material(), v.seq // ausgewertet: mit Diensten und Abhängigkeiten
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		res, err := ag.BriefPurposeOf(ctx, material)
		if err != nil {
			return briefAIMsg{seq: seq, i: i, err: err}
		}
		return briefAIMsg{seq: seq, i: i, res: &brief.AIResult{At: time.Now(), Purpose: res.Purpose, Services: res.Services, Scripts: res.Scripts, Open: res.Open}}
	}
}

func (a *App) refreshBrief() {
	if a.modal != nil && a.modal.brf {
		a.showBrief()
	}
}

// ---------------------------------------------------------------- Ansicht

// finished: ausgewerteter Steckbrief eines Hosts (Kopie, Sprache aktuell).
func (a *App) finishedBrief(x briefHost, now time.Time) *brief.Brief {
	if x.b == nil {
		return nil
	}
	b := *x.b
	b.Names = a.briefNames()
	brief.Finish(&b, x.ai, x.conn.Facts, now)
	return &b
}

func (a *App) briefDocs(now time.Time) (string, []brief.Doc) {
	v := &a.brf
	var docs []brief.Doc
	var briefs []*brief.Brief
	failed := map[string]string{}
	for _, x := range v.hosts {
		if b := a.finishedBrief(x, now); b != nil {
			briefs = append(briefs, b)
			docs = append(docs, b.Document(now, brief.Notes(b, x.conn.Facts)))
		} else if x.done {
			failed[x.conn.Alias] = x.err
		}
	}
	if v.single {
		return v.title, docs
	}
	return v.title, append([]brief.Doc{brief.Overview(v.title, briefs, failed, now)}, docs...)
}

func (a *App) showBrief() {
	v := &a.brf
	now := time.Now()
	st := a.s
	width := max(40, min(a.w-10, 190))
	var lines []string
	title := i18n.T("Steckbrief: ") + v.title
	if v.busy {
		n := 0
		for _, x := range v.hosts {
			if x.done {
				n++
			}
		}
		t := i18n.T("Inventur läuft (nur lesend) …")
		if !v.single {
			t += fmt.Sprintf(" %d/%d", n, len(v.hosts))
		}
		lines = append(lines, st.Muted.Render(spinGlyph(now)+" "+t), "")
	}
	_, docs := a.briefDocs(now)
	if v.single && len(v.hosts) == 1 {
		x := v.hosts[0]
		if x.err != "" {
			lines = append(lines, st.Danger.Render("× "+x.err), "")
		}
		switch {
		case x.aiBusy:
			lines = append(lines, st.AI.Render(spinGlyph(now)+" "+i18n.T("KI schreibt den Zweck …")), "")
		case x.aiNote != "":
			lines = append(lines, st.Muted.Render(trunc(x.aiNote, width)), "")
		}
		switch {
		case x.deepBusy:
			lines = append(lines, st.AI.Render(spinGlyph(now)+" "+x.deepNote), "")
		case x.deepNote != "":
			lines = append(lines, st.Muted.Render(trunc(x.deepNote, width)), "")
		}
	}
	for i, d := range docs {
		if i > 0 {
			lines = append(lines, st.Muted.Render(strings.Repeat("─", min(width, 80))))
		}
		lines = append(lines, a.docLines(d, width)...)
	}
	if v.single && len(v.hosts) == 1 && tunScanable(v.hosts[0].conn) {
		lines = append(lines, a.briefTunnelLines(v.hosts[0].conn, width)...)
	}
	if !v.single && !v.busy {
		lines = append(lines, "", keyText(st.Muted, i18n.T("h Steckbrief eines Hosts · e alle als Markdown/HTML/PDF · c kopieren")))
	} else if v.single {
		hint := i18n.T("o offene Punkte bestätigen · z Zweck neu (KI) · r neu erfassen · e Markdown/HTML/PDF · c kopieren")
		if _, linux := a.briefLinuxSingle(); linux {
			hint = i18n.T("o bestätigen · z Zweck neu (KI) · t KI-Tiefenanalyse · s mit sudo · r neu · e Markdown/HTML/PDF · c kopieren")
		}
		lines = append(lines, "", keyText(st.Muted, hint))
	}
	scroll := 0
	if a.modal != nil && a.modal.kind == mText && a.modal.brf {
		scroll = a.modal.scroll
	}
	var md strings.Builder
	for _, d := range docs {
		md.WriteString(d.Markdown())
	}
	a.modal = textModal(title, lines)
	a.modal.styled, a.modal.brf, a.modal.scroll, a.modal.copy = true, true, scroll, md.String()
}

// docLines: Dokument fürs Terminal.
func (a *App) docLines(d brief.Doc, width int) []string {
	st := a.s
	var out []string
	hang := func(prefix string, text string, w int, style func(string) string) {
		pw := ansi.StringWidth(prefix)
		for i, l := range strings.Split(ansi.Wrap(text, max(10, w-pw), " "), "\n") {
			p := prefix
			if i > 0 {
				p = strings.Repeat(" ", pw)
			}
			out = append(out, p+style(strings.TrimRight(l, " ")))
		}
	}
	plain := func(s string) string { return st.Text.Render(s) }
	for _, b := range d.Blocks {
		switch b.Kind {
		case brief.BTitle:
			out = append(out, st.Accent.Bold(true).Render(b.Text))
		case brief.BSub:
			out = append(out, st.Muted.Render(b.Text))
		case brief.BLead:
			out = append(out, "")
			hang("", b.Text, width, func(s string) string { return st.Text.Bold(true).Render(s) })
		case brief.BHead:
			out = append(out, "", a.sectionHead(b.Text, "", max(10, width), nil))
		case brief.BPara:
			hang("", b.Text, width, func(s string) string { return st.Muted.Render(s) })
		case brief.BList:
			for i, it := range b.Items {
				mark, style := "• ", plain
				if i < len(b.Marks) {
					switch b.Marks[i] {
					case brief.LvHigh:
						mark, style = ic("danger")+" ", func(s string) string { return st.Danger.Render(s) }
					case brief.LvWarn:
						mark, style = "! ", func(s string) string { return st.Warn.Render(s) }
					}
				}
				hang(" "+mark, it, width, style)
			}
		case brief.BTable:
			out = append(out, tableLines(st, b.Rows, width)...)
		}
	}
	return out
}

// tableLines: Tabelle mit umbrochenen Zellen. Rows[0] == nil: Schlüssel/Wert.
func tableLines(st Styles, rows [][]string, width int) []string {
	if len(rows) == 0 {
		return nil
	}
	kv := rows[0] == nil
	cols := 0
	for _, r := range rows {
		cols = max(cols, len(r))
	}
	widths := make([]int, cols)
	if kv {
		widths[0] = 12
		for _, r := range rows[1:] {
			widths[0] = max(widths[0], min(16, ansi.StringWidth(r[0])+2))
		}
		if cols > 1 {
			widths[1] = width - widths[0] - 2 // führendes Leerzeichen + Trenner
		}
	} else {
		// Dienst/Zweck/Port: grob 38/30/32 %
		share := []int{38, 30, 32}
		for i := range widths {
			p := 100 / cols
			if cols == 3 {
				p = share[i]
			}
			widths[i] = max(10, (width-2*cols)*p/100)
		}
	}
	// Label hat eine feste Breite (Formulare); hier richtet pad die Spalte aus
	lab := st.Label.UnsetWidth()
	var out []string
	for ri, r := range rows {
		if ri == 0 && kv {
			continue
		}
		head := ri == 0
		cells := make([][]string, cols)
		n := 1
		for i := 0; i < cols; i++ {
			c := ""
			if i < len(r) {
				c = r[i]
			}
			cells[i] = strings.Split(ansi.Wrap(c, max(4, widths[i]-1), " "), "\n")
			n = max(n, len(cells[i]))
		}
		for li := 0; li < n; li++ {
			var line strings.Builder
			line.WriteString(" ")
			for i := 0; i < cols; i++ {
				t := ""
				if li < len(cells[i]) {
					t = strings.TrimRight(cells[i][li], " ")
				}
				pad := strings.Repeat(" ", max(0, widths[i]-ansi.StringWidth(t)))
				switch {
				case head:
					line.WriteString(lab.Render(t) + pad)
				case kv && i == 0:
					line.WriteString(lab.Render(t) + pad)
				case i == 0 && li == 0:
					line.WriteString(st.Text.Bold(true).Render(t) + pad)
				case i == 0:
					line.WriteString(st.Muted.Render(t) + pad)
				default:
					line.WriteString(st.Text.Render(t) + pad)
				}
				if i < cols-1 {
					line.WriteString(" ")
				}
			}
			out = append(out, line.String())
		}
	}
	return out
}

// ---------------------------------------------------------------- Tasten

func (a *App) briefKey(key string) (tea.Cmd, bool) {
	v := &a.brf
	switch key {
	case "e":
		a.exportBrief()
		return nil, true
	case "r":
		if v.busy {
			return nil, true
		}
		if v.single && len(v.hosts) == 1 {
			c := v.hosts[0].conn
			for _, s := range a.sessions {
				if s.conn.ID == c.ID && s.briefLive() {
					return a.openBrief(s), true
				}
			}
			return a.runBriefConns(c.Alias, true, []domain.Connection{c}), true
		}
		var conns []domain.Connection
		for _, x := range v.hosts {
			conns = append(conns, x.conn)
		}
		return a.runBriefConns(v.title, false, conns), true
	case "s":
		return a.askBriefSudo(), true
	case "t":
		return a.briefDeep(), true
	case "z":
		if v.single && len(v.hosts) == 1 && !v.hosts[0].aiBusy {
			cmd := a.briefAI(0)
			a.showBrief()
			return cmd, true
		}
		return nil, true
	case "o":
		if v.single && len(v.hosts) == 1 {
			return a.briefOpenPicker(0), true
		}
		return nil, true
	case "h":
		if !v.single {
			return a.briefHostPicker(), true
		}
		return nil, false
	}
	return nil, false
}

func (a *App) briefHostPicker() tea.Cmd {
	v := &a.brf
	var items []pickItem
	now := time.Now()
	for i, x := range v.hosts {
		it := pickItem{value: fmt.Sprint(i), label: x.conn.Alias}
		if b := a.finishedBrief(x, now); b != nil {
			it.detail = trunc(b.Purpose, 60)
			h, w := b.RiskCount()
			if h+w > 0 {
				it.hint = fmt.Sprintf(i18n.T("%d Risiken"), h+w)
			}
		} else {
			it.disabled = orDefault(x.err, i18n.T("läuft noch"))
		}
		items = append(items, it)
	}
	a.pick = newPicker(i18n.T("Steckbrief eines Hosts"), i18n.T("Host suchen …"), items, "", func(it pickItem) tea.Cmd {
		var i int
		fmt.Sscan(it.value, &i)
		if i < 0 || i >= len(v.hosts) {
			return nil
		}
		x := v.hosts[i]
		if v.cancel != nil {
			v.cancel()
		}
		x.aiBusy, x.aiNote = false, "" // Antwort der alten Ansicht kommt nie an
		ver, memo := v.ver, v.memo
		*v = briefState{seq: v.seq + 1, title: x.conn.Alias, single: true, hosts: []briefHost{x}, ver: ver}
		v.memo = memo
		a.showBrief()
		return nil
	})
	return nil
}

// briefOpenPicker: offene Punkte zum Bestätigen.
func (a *App) briefOpenPicker(i int) tea.Cmd {
	v := &a.brf
	x := v.hosts[i]
	b := a.finishedBrief(x, time.Now())
	if b == nil {
		return nil
	}
	var items []pickItem
	for _, o := range b.Open {
		items = append(items, pickItem{value: o.Key, label: o.Text, detail: trunc(o.Guess, 60)})
	}
	for k, t := range x.conn.Facts {
		items = append(items, pickItem{value: k, label: "✓ " + factLabel(k), detail: trunc(t, 60), hint: i18n.T("bestätigt")})
	}
	if len(items) == 0 {
		a.flashOK(i18n.T("Keine offenen Punkte"))
		return nil
	}
	guess := map[string]string{}
	for _, o := range b.Open {
		guess[o.Key] = o.Guess
		if o.Key == "purpose" {
			guess[o.Key] = b.Purpose
		}
	}
	connID := x.conn.ID
	a.pick = newPicker(i18n.T("Offene Punkte bestätigen"), i18n.T("Punkt suchen …"), items, "", func(it pickItem) tea.Cmd {
		cur := x.conn.Facts[it.value]
		if cur == "" {
			cur = guess[it.value]
		}
		a.modal = inputModal(it.label, i18n.T("Stimmt die Vermutung, ⏎. Sonst korrigieren. Leer lassen und ⏎ nimmt eine Bestätigung zurück. Geht mit dem Sync, nicht ins Team-Paket."),
			cur, func(text string) tea.Cmd {
				if err := a.setFact(connID, it.value, text); err != nil {
					a.flashErr(humanErr(err))
				}
				a.showBrief()
				return nil
			})
		a.modal.in.SetWidth(min(100, max(40, a.w-20)))
		a.modal.in.Placeholder = ""
		return nil
	})
	a.pick.help = i18n.T("⏎ bestätigen oder korrigieren · Esc zurück")
	return nil
}

func factLabel(k string) string {
	if k == "purpose" {
		return i18n.T("Zweck der Maschine")
	}
	if id, ok := strings.CutPrefix(k, "tunnel:"); ok {
		return i18n.T("Tunnel bestätigt: ") + id
	}
	return k
}

// exportTitle: Titel als Teil eines Dateinamens: nur sichere Zeichen und
// höchstens 80 Zeichen (Ordnerpfade können lang sein; Windows und manche
// Dateisysteme scheitern sonst an der Pfadlänge).
func exportTitle(title string) string {
	n := strings.Trim(unsafeName.ReplaceAllString(title, "_"), "_.")
	if len(n) > 80 {
		n = strings.TrimRight(n[:80], "_.-")
	}
	if n == "" {
		n = "x"
	}
	return n
}

// exportBrief: Markdown, HTML und PDF in den Export-Ordner.
func (a *App) exportBrief() {
	title, docs := a.briefDocs(time.Now())
	if len(docs) == 0 {
		a.flash(i18n.T("Noch kein Steckbrief zum Speichern"))
		return
	}
	base := filepath.Join(exportDir(), "sshtermy-"+i18n.T("steckbrief")+"-"+exportTitle(title)+"-"+time.Now().Format("2006-01-02-1504"))
	var md strings.Builder
	for _, d := range docs {
		md.WriteString(d.Markdown())
		md.WriteString("\n")
	}
	err := errors.Join(
		os.WriteFile(base+".md", []byte(md.String()), 0o600),
		os.WriteFile(base+".html", []byte(brief.HTML(title, docs...)), 0o600),
		os.WriteFile(base+".pdf", brief.PDF(title, docs...), 0o600),
	)
	if err != nil {
		a.flash(err.Error())
		return
	}
	a.flashOK(i18n.T("Gespeichert: ") + base + ".pdf (.md, .html)")
}

// ---------------------------------------------------------------- Manager

// mgrBriefOf: letzter Steckbrief einer Verbindung, fertig ausgewertet (nil = keiner).
func (a *App) mgrBriefOf(c domain.Connection, now time.Time) *brief.Brief {
	if !briefable(c) {
		return nil
	}
	rec := a.briefRecord(c.ID)
	if rec == nil {
		return nil
	}
	b := rec.Brief
	b.Names = a.briefNames()
	brief.Finish(&b, rec.AI, c.Facts, now)
	return &b
}

// mgrSection: Abschnittsüberschrift in der rechten Spalte des Managers.
// Ein Stil mit Palette und F6 (sections.go); w = Breite der Spalte.
func (a *App) mgrSection(rb *strings.Builder, title, hint string, w int) {
	rb.WriteString("\n " + a.sectionHead(title, hint, max(10, w-2), nil) + "\n")
}

// mgrPurpose: Zweck der Maschine als Untertitel unter dem Namen.
func (a *App) mgrPurpose(rb *strings.Builder, b *brief.Brief, w int) {
	if b == nil || b.Purpose == "" {
		return
	}
	st := a.s
	lines := strings.Split(ansi.Wrap(b.Purpose, max(10, w-3), " "), "\n")
	if len(lines) > 3 {
		lines = lines[:3]
		lines[2] = ansi.Truncate(lines[2], max(10, w-4), "…")
	}
	for i, l := range lines {
		l = st.Text.Render(strings.TrimRight(l, " "))
		if i == len(lines)-1 && b.PurpSrc != brief.SrcFact {
			tag := st.Muted.Render("  " + i18n.T("(unbestätigt)"))
			if lipgloss.Width(l)+lipgloss.Width(tag) < w-1 {
				l += tag
			} else {
				l += "\n " + tag[2:]
			}
		}
		rb.WriteString(" " + l + "\n")
	}
}

// mgrSystem: Was ist das für ein Rechner – aus dem Steckbrief, sonst aus
// dem beim Verbinden erkannten Systemprofil.
func (a *App) mgrSystem(rb *strings.Builder, c domain.Connection, b *brief.Brief, w int, now time.Time) {
	st := a.s
	hint := ""
	switch {
	case b != nil:
		hint = st.Muted.Render(i18n.T("Steckbrief ")+localTime(b.At)+" · ") + a.keyZone("p", keyText(st.Muted, i18n.T("p ansehen / neu")))
	case briefable(c):
		hint = a.keyZone("p", keyText(st.Muted, i18n.T("p = Steckbrief erstellen (nur lesend)")))
	}
	a.mgrSection(rb, "System", hint, w)
	label := detailLabel(st, w)
	textW := max(10, w-2-label.GetWidth())
	row := func(k, v string, style func(...string) string) {
		if strings.TrimSpace(v) == "" {
			return
		}
		rb.WriteString(" " + label.Render(k) + style(ansi.Truncate(v, textW, "…")) + "\n")
	}
	text := st.Text.Render
	prof := c.Profile
	if prof != nil && prof.Empty() {
		prof = nil
	}
	switch {
	case b != nil && b.Kind == brief.KindSwitch:
		row(i18n.T("Modell"), strings.Trim(b.Model+" · "+b.Firmware, " ·"), text)
		if b.PortsAll > 0 {
			row("Ports", fmt.Sprintf(i18n.T("%d von %d aktiv"), b.PortsUp, b.PortsAll)+" · "+fmt.Sprintf("%d VLANs", len(b.VLANs)), text)
		}
		row("Uplinks", strings.Join(b.Uplinks, "; "), text)
		row("IP", b.IP, text)
	case b != nil:
		osl, style := b.OS, text
		if t := b.SupportText(now); t != "" {
			osl += " · " + t
			if b.HasRisk("eol") {
				style = st.Warn.Render
			}
		}
		row("OS", osl, style)
		row("Hardware", strings.ReplaceAll(strings.TrimPrefix(b.PlatformShort(), i18n.T("Hardware: ")), ", ", " · "), text)
		ip := b.IP
		if b.DNSName != "" {
			ip += " · " + b.DNSName
		}
		row("GPU", b.GPUShort(), text)
		row(i18n.T("Netz"), ip, text)
		row(i18n.T("Läuft"), b.UptimeText(now), text)
		row(i18n.T("Verwaltung"), strings.Join(b.Manage, ", "), text)
		row(i18n.T("Sicherung"), backupShort(b), text)
		if prof != nil {
			var tools []string
			for _, x := range []string{prof.PkgMgr, prof.Init, prof.Shell} {
				if x != "" {
					tools = append(tools, x)
				}
			}
			row(i18n.T("Werkzeuge"), strings.Join(tools, " · "), text)
		}
	default:
		if d := deviceClass(c); d != devUnknown {
			ic, col := a.devIcon(c)
			row(i18n.T("Gerät"), glyph(ic, col, nil)+" "+devName(d), text)
		}
		if prof != nil {
			sum := prof.Summary()
			if prof.Manual {
				sum += i18n.T("  (von Hand)")
			}
			row(i18n.T("Erkannt"), sum, text)
		} else {
			row(i18n.T("Erkannt"), i18n.T("wird beim ersten Verbinden erkannt"), st.Muted.Render)
		}
	}
	if prof != nil {
		row(i18n.T("Notizen"), prof.Notes, text)
		if n := len(prof.Failed); n > 0 {
			row(i18n.T("Gelernt"), plural(n, i18n.T("abgelehnter Befehl"), i18n.T("abgelehnte Befehle"))+i18n.T(" · schlägt die KI nicht mehr vor"), text)
		}
		if n := len(prof.Learned); n > 0 {
			last := prof.Learned[n-1]
			row(i18n.T("Korrigiert"), plural(n, i18n.T("Korrektur"), i18n.T("Korrekturen"))+" · "+last.AI+" → "+last.Fixed, text)
		}
	}
}

// mgrBrief: Dienste, Abhängigkeiten und Risiken aus dem Steckbrief.
func (a *App) mgrBrief(rb *strings.Builder, b *brief.Brief, w int) {
	if b == nil {
		return
	}
	st := a.s
	label := detailLabel(st, w)
	textW := max(10, w-2-label.GetWidth())
	if len(b.Services) > 0 {
		a.mgrSection(rb, i18n.T("Dienste"), "", w)
		type svcRow struct{ name, ports, purpose string }
		var rows []svcRow
		nameW, portW := 0, 0
		for _, s := range b.Services {
			r := svcRow{name: svcShortName(s.Name), ports: shortPorts(s.Ports), purpose: s.Purpose}
			nameW, portW = max(nameW, lipgloss.Width(r.name)), max(portW, lipgloss.Width(r.ports))
			rows = append(rows, r)
		}
		// Name in der Beschriftungsspalte, Ports dort, wo sonst die Werte stehen
		nameW, portW = max(8, label.GetWidth()-2), min(portW, 20)
		for i, r := range rows {
			if i == 10 {
				rb.WriteString(" " + st.Muted.Render(fmt.Sprintf(i18n.T("+%d weitere"), len(rows)-10)) + "\n")
				break
			}
			pt := ansi.Truncate(r.ports, portW, "…")
			if r.purpose != "" {
				pt = padRight(pt, portW)
			}
			line := st.Text.Render(padRight(ansi.Truncate(r.name, nameW, "…"), nameW)) + "  " + st.Accent.Render(pt)
			if r.purpose != "" {
				line += "  " + st.Muted.Render(r.purpose)
			}
			rb.WriteString(" " + strings.TrimRight(ansi.Truncate(line, w-2, "…"), " ") + "\n")
		}
	}
	if len(b.Deps) > 0 {
		a.mgrSection(rb, i18n.T("Abhängig von"), "", w)
		var order []string
		targets := map[string][]string{}
		for _, d := range b.Deps {
			if _, ok := targets[d.Role]; !ok {
				order = append(order, d.Role)
			}
			for _, t := range strings.Split(d.Target, ", ") {
				targets[d.Role] = append(targets[d.Role], depTarget(d.Role, t))
			}
		}
		for i, role := range order {
			if i == 8 {
				rb.WriteString("  " + st.Muted.Render(fmt.Sprintf(i18n.T("+%d weitere"), len(order)-8)) + "\n")
				break
			}
			ts := targets[role]
			v := ts[0]
			if len(ts) > 1 {
				v += st.Muted.Render(fmt.Sprintf(" +%d", len(ts)-1))
			}
			rb.WriteString(" " + label.Render(role) + st.Text.Render(ansi.Truncate(v, textW, "…")) + "\n")
		}
	}
	if us := b.Users(); len(us) > 0 {
		a.mgrSection(rb, i18n.T("Genutzt von"), "", w)
		for i, u := range us {
			if i == 4 {
				rb.WriteString(" " + st.Muted.Render(fmt.Sprintf(i18n.T("+%d weitere"), len(us)-4)) + "\n")
				break
			}
			v := st.Text.Render(u.Target)
			if u.Detail != "" {
				v += st.Muted.Render(" · " + u.Detail)
			}
			rb.WriteString(" " + label.Render(ansi.Truncate(u.Role, label.GetWidth()-1, "…")) + ansi.Truncate(v, textW, "…") + "\n")
		}
	}
	if len(b.Risks) > 0 {
		a.mgrSection(rb, i18n.T("Risiken"), "", w)
		for i, r := range b.Risks {
			if i == 6 {
				rb.WriteString(" " + st.Muted.Render(fmt.Sprintf(i18n.T("+%d weitere"), len(b.Risks)-6)) + "\n")
				break
			}
			mark, style := "· ", st.Muted
			switch r.Level {
			case brief.LvHigh:
				mark, style = ic("danger")+" ", st.Danger
			case brief.LvWarn:
				mark, style = "! ", st.Warn
			}
			rb.WriteString(" " + style.Render(ansi.Truncate(mark+r.Text, w-2, "…")) + "\n")
		}
	}
	var foot []string
	if n := len(b.Open); n > 0 {
		foot = append(foot, plural(n, i18n.T("offener Punkt"), i18n.T("offene Punkte"))+i18n.T(" zu bestätigen (p, dann o)"))
	}
	if lines := b.ChangeLines(); len(lines) > 0 {
		foot = append(foot, fmt.Sprintf(i18n.T("%d Änderungen seit %s"), len(lines), localTime(b.PrevAt)))
	}
	if len(foot) > 0 {
		rb.WriteString("\n " + keyText(st.Muted, ansi.Truncate(strings.Join(foot, " · "), w-2, "…")) + "\n")
	}
}

// svcShortName: „Container portainer_edge_agent“ → „portainer_edge_agent“.
func svcShortName(n string) string {
	for _, p := range []string{i18n.T("Container "), "Docker-Compose "} {
		n = strings.TrimPrefix(n, p)
	}
	return n
}

// shortPorts: nur die Portnummern, Docker-interne als „Docker-intern“.
func shortPorts(ports []string) string {
	var out []string
	for _, p := range ports {
		if strings.Contains(p, strings.TrimSpace(i18n.T(" nur im Docker-Netz"))) {
			out = append(out, i18n.T("Docker-intern"))
			continue
		}
		f := strings.Fields(p)
		if len(f) == 0 {
			continue
		}
		v := f[0]
		if i := strings.LastIndexByte(v, ':'); i >= 0 {
			v = v[i+1:] // 192.168.1.5:3000 → 3000
		}
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	if len(out) > 3 {
		return fmt.Sprintf(i18n.T("%d Ports"), len(out))
	}
	return strings.Join(out, ", ")
}

// depTarget: „185.40.234.77:443“ bei HTTPS → „185.40.234.77“ (Port steckt in der Rolle).
func depTarget(role, t string) string {
	if strings.HasPrefix(role, i18n.T("Port ")) {
		return t
	}
	if i := strings.LastIndexByte(t, ':'); i > 0 && !strings.Contains(t[:i], ":") {
		if _, err := strconv.Atoi(t[i+1:]); err == nil {
			return t[:i]
		}
	}
	return t
}

// briefPurpose: Zweck aus dem letzten Steckbrief (bestätigt oder vermutet), kurz.
func (a *App) briefPurpose(c domain.Connection) string {
	v := &a.brf
	if v.purposes == nil || v.purposesVer != v.ver {
		v.purposes, v.purposesVer = map[string]string{}, v.ver
	}
	if p, ok := v.purposes[c.ID]; ok {
		return p
	}
	p := c.Facts["purpose"]
	if p == "" {
		if raw := a.st.Brief(c.ID); len(raw) > 0 {
			var r briefRecord
			if json.Unmarshal(raw, &r) == nil {
				b := r.Brief
				brief.Finish(&b, r.AI, c.Facts, time.Now())
				p = b.Purpose
			}
		}
	}
	v.purposes[c.ID] = p
	return p
}

// mgrBriefKey: p im Manager (Verbindung: Steckbrief, Ordner: alle darin).
func (a *App) mgrBriefKey(cur mgrRow) tea.Cmd {
	if cur.isFolder() {
		return a.runBriefFolder(cur.node.Path)
	}
	c := cur.conn
	if !briefable(c) {
		a.flash(i18n.T("Steckbrief geht über SSH, WinRM und bei Switches"))
		return nil
	}
	// gespeicherten zuerst zeigen, dann frisch erfassen
	for _, s := range a.sessions {
		if s.conn.ID == c.ID && s.briefLive() {
			return a.openBrief(s)
		}
	}
	return a.runBriefConns(c.Alias, true, []domain.Connection{c})
}

// backupShort: „restic (Timer, 01.12.2026) · borg“ für die Manager-Spalte.
func backupShort(b *brief.Brief) string {
	var out []string
	for _, k := range b.Backups {
		t := k.Tool
		if !k.Last.IsZero() {
			t += " (" + k.Last.Local().Format("02.01.2006") + ")"
		}
		out = append(out, t)
	}
	return strings.Join(out, " · ")
}
