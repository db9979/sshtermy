package ui

// Host-Übersicht (F6) und Config-Sicherung.
//
// Server: Beim Verbinden läuft ein kleines, nur lesendes sh-Skript in einer
// eigenen Exec-Sitzung (CPU, RAM, Platte, Laufzeit, offene Updates). Das
// Ergebnis steht kurz in der Kopfzeile und dauerhaft als Plakette in der
// Sitzungsleiste.
//
// Netzwerkgeräte: Exec-Kanäle sind tabu (Aruba/ProCurve beenden dann die
// ganze Verbindung). Abgefragt wird deshalb nur auf Abruf und sichtbar über
// die interaktive Shell: sshTermy tippt die show-Befehle am Prompt, blättert
// "-- MORE --" selbst weiter und liest die Ausgabe mit. "show running-config"
// wird verschlüsselt gesichert und mit dem letzten Stand verglichen.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/audit"
	"github.com/db9979/sshtermy/internal/cmdset"
	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/hostinfo"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/store"
)

// hostState: Daten des F6-Panels einer Sitzung.
type hostState struct {
	busy      bool
	step      string
	err       string
	seq       int
	cancelFn  context.CancelFunc
	srv       *hostinfo.Server
	sw        *hostinfo.Switch
	vendor    hostinfo.Vendor
	pagingOff bool // "no page" o. Ä. in dieser Sitzung schon gesendet
	backups   []store.Backup
	sel       int
	note      string           // Ergebnis der letzten Sicherung
	viol      string           // verletzte Config-Regeln der letzten Sicherung
	alerts    []hostinfo.Alert // Kennzahlen über der Warnschwelle
	lastTry   time.Time        // letzte Server-Abfrage (auch fehlgeschlagene)
	live      liveState        // Live-Graphen (hostlive.go)
	week      bool             // Verlaufskurven über 7 Tage statt 24 h (trend.go)
}

func (h *hostState) cancel() {
	if h.cancelFn != nil {
		h.cancelFn()
		h.cancelFn = nil
	}
}

// shellCap schneidet den PTY-Strom mit, solange eine Abfrage läuft.
type shellCap struct {
	mu   sync.Mutex
	on   bool
	buf  bytes.Buffer
	last time.Time
	// held: eine Folge von Befehlen läuft (auch zwischen zwei Befehlen);
	// solange nimmt der Tab keine Tasten an, sonst mischten sich deine
	// Eingaben in die Zeile, die sshTermy gerade tippt (shelllock.go).
	held    int
	stopped bool // Esc: Folge abbrechen
}

func (c *shellCap) hold() {
	c.mu.Lock()
	c.held++
	c.stopped = false
	c.mu.Unlock()
}

func (c *shellCap) release() {
	c.mu.Lock()
	if c.held > 0 {
		c.held--
	}
	c.mu.Unlock()
}

// active: tippt sshTermy gerade in diese Shell?
func (c *shellCap) active() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.on || c.held > 0
}

func (c *shellCap) abort() {
	c.mu.Lock()
	c.stopped = true
	c.mu.Unlock()
}

func (c *shellCap) aborted() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.stopped
}

func (c *shellCap) feed(p []byte) {
	c.mu.Lock()
	if c.on && c.buf.Len() < 4<<20 {
		c.buf.Write(p)
		c.last = time.Now()
	}
	c.mu.Unlock()
}

func (c *shellCap) begin() {
	c.mu.Lock()
	c.on, c.last = true, time.Now()
	c.buf.Reset()
	c.mu.Unlock()
}

func (c *shellCap) end() {
	c.mu.Lock()
	c.on = false
	c.buf.Reset()
	c.mu.Unlock()
}

func (c *shellCap) peek() (string, time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.buf.String(), c.last
}

// Nachrichten
type hostSrvMsg struct {
	sid, seq int
	srv      hostinfo.Server
	err      error
	mode     hostMode
}

// hostMode: warum der Server abgefragt wird.
type hostMode int

const (
	hostManual  hostMode = iota // r im Panel bzw. Panel geöffnet
	hostConnect                 // nach dem Verbinden: Zusammenfassung als Toast
	hostAuto                    // Überwachung im Hintergrund: nur Warnungen melden
)

type netResult struct {
	vendor    hostinfo.Vendor
	pagingOff bool
	sw        *hostinfo.Switch
	backup    *store.Backup
	unchanged bool
	prev      *store.Backup
	added     int
	removed   int
	model     string // aus der Konfiguration (ProCurve)
	viol      []hostinfo.Violation
	err       error
}

type hostNetMsg struct {
	sid, seq int
	res      netResult
}

// ---------------------------------------------------------------- Ablauf

// hostOnConnect: nach dem Verbinden. Server werden sofort abgefragt,
// bei Netzwerkgeräten nur die vorhandenen Sicherungen gelistet.
func (a *App) hostOnConnect(s *session) tea.Cmd {
	if s.netDevice() {
		s.host.backups = a.st.Backups(s.conn.ID)
		return nil
	}
	if !a.hostServerOK(s) {
		return nil
	}
	return a.hostServerCmd(s, hostConnect)
}

// hostServerOK: darf der Server per Exec-Sitzung abgefragt werden? Nie bei
// Netzwerkgeräten (Aruba/ProCurve trennen sonst die Verbindung), auch nicht,
// wenn nur das Systemprofil sie als solche kennt, und nicht bei Windows
// (kein sh).
func (a *App) hostServerOK(s *session) bool {
	return s.client != nil && !s.netDevice() && s.prof.Family != domain.FamilyWindows
}

// monLimits: Warnschwellen aus den Einstellungen.
func (a *App) monLimits() hostinfo.Limits {
	c, r, d := a.st.Settings().Monitor.Limits()
	return hostinfo.Limits{CPU: c, RAM: r, Disk: d}
}

// monitorTick (jede Sekunde): Server im eingestellten Abstand still
// nachfragen. Netzwerkgeräte nie, dort tippt sshTermy sichtbar am Prompt.
func (a *App) monitorTick(s *session) tea.Cmd {
	h := &s.host
	every := a.st.Settings().Monitor.Every()
	if every <= 0 || h.busy || s.state != stConnected || !a.hostServerOK(s) || h.lastTry.IsZero() {
		return nil
	}
	if time.Since(h.lastTry) < every {
		return nil
	}
	return a.hostServerCmd(s, hostAuto)
}

func (a *App) hostServerCmd(s *session, mode hostMode) tea.Cmd {
	h := &s.host
	h.cancel()
	h.seq++
	h.lastTry = time.Now()
	h.busy, h.err, h.step = true, "", i18n.T("Kennzahlen abfragen …")
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	h.cancelFn = cancel
	sid, seq, cl := s.id, h.seq, s.client
	var extras []cmdset.Extra
	if set := cmdset.Resolve(s.prof.Dialect, s.prof.Model, s.prof.Version); set != nil && set.EffFamily() != cmdset.FamilyNetwork {
		extras = set.Commands.Extra // geprüft: nur Lesebefehle
	}
	return func() tea.Msg {
		defer cancel()
		out, err := cl.RunScript(ctx, hostinfo.ServerScript)
		if err != nil {
			return hostSrvMsg{sid: sid, seq: seq, err: err, mode: mode}
		}
		srv, err := hostinfo.ParseServer(out)
		for _, e := range extras {
			eo, err := cl.RunScript(ctx, e.Cmd+" 2>/dev/null\n")
			if err != nil {
				continue
			}
			if v := hostinfo.ExtraValue(e, eo); v != "" {
				srv.Extras = append(srv.Extras, hostinfo.Extra{Label: hostinfo.ExtraLabel(e), Value: v})
			}
		}
		return hostSrvMsg{sid: sid, seq: seq, srv: srv, err: err, mode: mode}
	}
}

// hostNetCmd fragt ein Netzwerkgerät über die sichtbare Shell ab: info =
// Übersicht, backup = running-config sichern.
func (a *App) hostNetCmd(s *session, info, backup bool) tea.Cmd {
	h := &s.host
	if h.busy {
		return nil
	}
	if s.shell == nil || s.term == nil {
		return nil
	}
	prompt := strings.TrimSpace(s.term.CursorLine())
	if s.term.AltScreen() || !hostinfo.IsPrompt(prompt) {
		h.err = i18n.T("Abfrage nur an einem leeren Prompt (z. B. switch#). Bitte erst Eingabe beenden oder ⏎ drücken.")
		return nil
	}
	if configPrompt(prompt) {
		h.err = i18n.T("Der Switch ist im Konfigurationsmodus. Erst mit end bzw. exit zurück an den normalen Prompt.")
		return nil
	}
	h.seq++
	h.busy, h.err, h.note = true, "", ""
	if backup {
		h.viol = ""
		a.auditAdd(audit.EvConfig, auditConn(s.conn), "Konfiguration sichern")
	}
	h.step = i18n.T("Übersicht abfragen …")
	if backup && !info {
		h.step = i18n.T("Konfiguration sichern …")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	h.cancelFn = cancel
	sid, seq := s.id, h.seq
	vendor, pagingOff := h.vendor, h.pagingOff
	if vendor == hostinfo.VendorUnknown {
		vendor = hostVendor(s.prof) // aus dem Systemprofil
	}
	model, firmware := s.prof.Model, s.prof.Version
	st := a.st
	connID := s.conn.ID
	rules := a.configRules()
	s.cap.hold() // ab jetzt keine Tasten an diese Shell, bis alles getippt ist
	return func() tea.Msg {
		defer s.cap.release()
		defer cancel()
		r := netResult{vendor: vendor, pagingOff: pagingOff}
		run := func(cmd string, limit time.Duration) (string, error) {
			lines, err := shellRun(ctx, s, prompt, cmd, limit)
			return strings.Join(lines, "\n"), err
		}
		fail := func(err error) tea.Msg { r.err = err; return hostNetMsg{sid, seq, r} }

		var ver string
		if info || r.vendor == hostinfo.VendorUnknown {
			vcmd := hostinfo.SetOf(r.vendor, model, firmware).Commands.Version
			if vcmd == "" {
				vcmd = r.vendor.VersionCommand()
			}
			out, err := run(vcmd, 20*time.Second)
			if err != nil {
				return fail(err)
			}
			ver = out
			if v := hostinfo.DetectVendor(out); v != hostinfo.VendorUnknown {
				r.vendor = v
			}
			// Modell und Firmware entscheiden über die Variante des Satzes.
			if sw := hostinfo.ParseWith(hostinfo.SetOf(r.vendor, "", ""), ver, "", "", ""); sw.Model != "" || sw.Firmware != "" {
				model, firmware = orDefault(sw.Model, model), orDefault(sw.Firmware, firmware)
			}
		}
		set := hostinfo.SetOf(r.vendor, model, firmware)
		if p := set.Commands.PagingOff; p != "" && !r.pagingOff {
			if _, err := run(p, 10*time.Second); err != nil {
				return fail(err)
			}
			r.pagingOff = true
		}
		if info {
			c := set.Commands
			outs := make([]string, 4)
			for i, cmd := range []string{c.System, c.Ports, c.VLANs, c.Memory} {
				if cmd == "" {
					continue
				}
				out, err := run(cmd, 30*time.Second)
				if err != nil {
					return fail(err)
				}
				outs[i] = out
			}
			system := outs[0]
			if outs[3] != "" {
				system += "\n" + outs[3]
			}
			sw := hostinfo.ParseWith(set, ver, system, outs[1], outs[2])
			for _, e := range c.Extra {
				out, err := run(e.Cmd, 30*time.Second)
				if err != nil {
					continue
				}
				if v := hostinfo.ExtraValue(e, out); v != "" {
					sw.Extras = append(sw.Extras, hostinfo.Extra{Label: hostinfo.ExtraLabel(e), Value: v})
				}
			}
			r.sw = &sw
		}
		if backup {
			cfgCmd := set.Commands.Config
			if cfgCmd == "" {
				return fail(errors.New(i18n.T("Für dieses Gerät kennt der Befehlssatz keinen Befehl für die Konfiguration (Einstellungen › Befehlssätze).")))
			}
			cfg, err := run(cfgCmd, 2*time.Minute)
			if err != nil {
				return fail(err)
			}
			if err := checkConfig(cfg, cfgCmd); err != nil {
				return fail(err)
			}
			cfg = strings.TrimRight(cfg, "\n") + "\n"
			r.model = hostinfo.ModelFromConfig(cfg)
			r.viol = hostinfo.CheckConfig(cfg, rules)
			if list := st.Backups(connID); len(list) > 0 {
				prev := list[0]
				r.prev = &prev
				if old, err := st.LoadBackup(connID, prev.ID); err == nil {
					if hostinfo.SameConfig(old, cfg) {
						r.unchanged = true
						return hostNetMsg{sid, seq, r}
					}
					_, r.added, r.removed = hostinfo.Diff(hostinfo.ConfigLines(old), hostinfo.ConfigLines(cfg), 0)
				}
			}
			b, err := st.SaveBackup(connID, cfg)
			if err != nil {
				return fail(err)
			}
			r.backup = &b
		}
		return hostNetMsg{sid, seq, r}
	}
}

// checkConfig: hat das Gerät wirklich eine Konfiguration geliefert?
func checkConfig(cfg, cmd string) error {
	l := strings.ToLower(cfg)
	switch {
	case strings.Count(cfg, "\n") < 2:
		return errors.New(i18n.T("keine Konfiguration erhalten"))
	case strings.Contains(l, "invalid input") || strings.Contains(l, "unknown command") || strings.Contains(l, "invalid command"):
		return fmt.Errorf(i18n.T("Gerät kennt „%s“ nicht"), cmd)
	}
	return nil
}

// shellRun tippt einen Befehl in die Shell und liest bis zum nächsten Prompt
// mit. "-- MORE --" wird mit Leertaste beantwortet.
func shellRun(ctx context.Context, s *session, prompt, cmd string, limit time.Duration) ([]string, error) {
	s.cap.begin()
	defer s.cap.end()
	if _, err := s.shell.Write([]byte(cmd + "\r")); err != nil {
		return nil, err
	}
	start, answered := time.Now(), 0
	t := time.NewTicker(80 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil, errors.New(i18n.T("abgebrochen"))
		case <-t.C:
		}
		if s.cap.aborted() {
			return nil, errors.New(i18n.T("abgebrochen"))
		}
		raw, last := s.cap.peek()
		if len(raw) > answered && hostinfo.HasMore(raw) {
			if _, err := s.shell.Write([]byte(" ")); err != nil {
				return nil, err
			}
			answered = len(raw)
			continue
		}
		lines, done := hostinfo.Output(raw, cmd, prompt)
		idle := time.Since(last)
		switch {
		case done && idle > 300*time.Millisecond:
			return lines, nil
		case raw != "" && idle > 800*time.Millisecond && time.Since(start) > time.Second && atPrompt(s, prompt):
			// Der Emulator sieht den Prompt wieder, auch wenn die Ausgabe
			// anders aussieht als erwartet (Cursor-Sprünge, Neuzeichnen).
			return trimPromptLines(lines, prompt), nil
		case raw != "" && idle > 800*time.Millisecond && time.Since(start) > time.Second && s.term != nil &&
			hostinfo.IsPrompt(strings.TrimSpace(s.term.CursorLine())):
			// anderer Prompt: der Befehl hat den Modus gewechselt
			// (configure terminal → switch(config)#, end → switch#)
			return trimPromptLines(lines, strings.TrimSpace(s.term.CursorLine())), nil
		case raw == "" && time.Since(start) > 10*time.Second:
			return nil, fmt.Errorf(i18n.T("„%s“: keine Antwort"), cmd)
		case time.Since(start) > limit || (raw != "" && idle > 10*time.Second):
			return lines, fmt.Errorf(i18n.T("„%s“: Prompt kam nicht zurück"), cmd)
		}
	}
}

// atPrompt: steht der Cursor wieder hinter dem leeren Prompt?
func atPrompt(s *session, prompt string) bool {
	return s.term != nil && strings.TrimSpace(s.term.CursorLine()) == prompt
}

// trimPromptLines: Prompt-Zeilen am Ende weg (auch „prompt# befehl“).
func trimPromptLines(lines []string, prompt string) []string {
	for len(lines) > 0 {
		l := strings.TrimSpace(lines[len(lines)-1])
		if l != prompt && !strings.HasSuffix(l, prompt) {
			break
		}
		lines = lines[:len(lines)-1]
	}
	return lines
}

// hostMsg verarbeitet die Ergebnisse.
func (a *App) hostMsg(msg tea.Msg) (tea.Cmd, bool) {
	switch m := msg.(type) {
	case liveEventMsg:
		return a.liveMsg(m), true
	case hostSrvMsg:
		s := a.byID(m.sid)
		if s == nil || m.seq != s.host.seq {
			return nil, true
		}
		h := &s.host
		h.busy, h.cancelFn = false, nil
		if m.err != nil {
			h.err = i18n.T("Abfrage fehlgeschlagen: ") + m.err.Error()
			return nil, true
		}
		srv := m.srv
		h.srv = &srv
		a.recordMetrics(s.conn.ID, s.conn.Alias, srv)
		fresh := a.setAlerts(s, srv.Alerts(a.monLimits()))
		switch {
		case len(fresh) > 0:
			a.pushToast(toastWarn, s.conn.Alias+": "+hostinfo.AlertsText(fresh))
		case m.mode == hostConnect && s == a.current() && a.scr == scrTerminal:
			a.flash(s.conn.Alias + ": " + srv.Summary())
		}
		return nil, true
	case hostNetMsg:
		s := a.byID(m.sid)
		if s == nil || m.seq != s.host.seq {
			return nil, true
		}
		h, r := &s.host, m.res
		h.busy, h.cancelFn = false, nil
		h.vendor, h.pagingOff = r.vendor, r.pagingOff
		if r.sw != nil {
			h.sw = r.sw
		}
		if h.sw != nil && h.sw.Model == "" && r.model != "" {
			h.sw.Model = r.model
		}
		a.profileFromSwitch(s, r.vendor, h.sw)
		if r.sw != nil {
			if fresh := a.setAlerts(s, r.sw.Alerts(a.monLimits())); len(fresh) > 0 {
				a.pushToast(toastWarn, s.conn.Alias+": "+hostinfo.AlertsText(fresh))
			}
		}
		switch {
		case r.err != nil:
			h.err = r.err.Error()
		case r.unchanged:
			h.note = i18n.T("Unverändert seit ") + localTime(r.prev.Taken) + i18n.T(", nichts Neues gespeichert.")
		case r.backup != nil && r.prev != nil:
			h.note = fmt.Sprintf(i18n.T("Gesichert: +%d −%d Zeilen gegenüber %s. d zeigt den Diff."), r.added, r.removed, localTime(r.prev.Taken))
		case r.backup != nil:
			h.note = i18n.T("Erste Sicherung gespeichert (") + plural(r.backup.Lines, i18n.T("Zeile"), i18n.T("Zeilen")) + ")."
		}
		if r.backup != nil || r.unchanged {
			h.backups, h.sel = a.st.Backups(s.conn.ID), 0
			h.viol = ""
			if len(r.viol) > 0 {
				h.viol = fmt.Sprintf(i18n.T("Regeln verletzt (%d): "), len(r.viol)) + violationText(r.viol)
				a.pushToast(toastWarn, s.conn.Alias+": "+h.viol)
			} else {
				a.flash(s.conn.Alias + ": " + firstSentence(h.note))
			}
		}
		return nil, true
	}
	return nil, false
}

// setAlerts übernimmt die aktuellen Warnungen und liefert die, die neu
// dazugekommen sind (eine Warnung meldet sich nur einmal, bis der Wert
// wieder unter die Schwelle fällt).
func (a *App) setAlerts(s *session, now []hostinfo.Alert) (fresh []hostinfo.Alert) {
	for _, al := range now {
		if !hostinfo.Has(s.host.alerts, al) {
			fresh = append(fresh, al)
		}
	}
	s.host.alerts = now
	return fresh
}

func firstSentence(s string) string {
	if i := strings.Index(s, ". "); i > 0 {
		return s[:i+1]
	}
	return s
}

func localTime(t time.Time) string {
	lt := t.Local()
	if y, m, d := lt.Date(); time.Now().Year() == y && time.Now().Month() == m && time.Now().Day() == d {
		return i18n.T("heute ") + lt.Format("15:04")
	}
	return lt.Format("02.01.06 15:04")
}

// ---------------------------------------------------------------- Tasten

func (a *App) hostOpened(s *session) tea.Cmd {
	if s.netDevice() {
		s.host.backups = a.st.Backups(s.conn.ID)
		return nil
	}
	if !a.hostServerOK(s) {
		return nil
	}
	var live tea.Cmd
	if a.liveWant(s) && s.host.live.cancel == nil {
		live = a.liveStart(s)
	}
	if s.host.srv == nil && !s.host.busy {
		return tea.Batch(a.hostServerCmd(s, hostManual), live)
	}
	return live
}

func (a *App) hostKey(s *session, k tea.KeyPressMsg) tea.Cmd {
	h := &s.host
	net := s.netDevice() // auch Junos u. a. hinter OpenSSH, wenn das Profil sie erkannt hat
	switch k.String() {
	case "x":
		if h.busy {
			h.cancel()
			h.busy, h.err = false, i18n.T("Abgebrochen.")
		}
	case "r", "enter":
		if h.busy {
			return nil
		}
		if net {
			s.panelFocus = false // Ausgabe läuft sichtbar im Terminal
			return a.hostNetCmd(s, true, false)
		}
		if !a.hostServerOK(s) {
			return nil
		}
		return a.hostServerCmd(s, hostManual)
	case "g":
		if !h.busy {
			return a.openMonitorForm()
		}
	case "z":
		if !net && h.live.hasLive() {
			h.live.wide = !h.live.wide
		}
	case "t":
		if !net && h.live.hasLive() {
			h.live.hour = !h.live.hour
		}
	case "c":
		if !net && a.containersOK(s) {
			return a.openContainers(s)
		}
	case "K":
		if !net && a.containersOK(s) {
			return a.openKube(s)
		}
	case "l":
		if !h.busy {
			return a.openLogScan(s)
		}
	case "s":
		if net {
			return a.openFirmware(s)
		}
		return a.openVuln(s)
	case "h":
		if !net {
			return a.openHarden(s)
		}
	case "a":
		if !net {
			return a.openKeyinvHost(s)
		}
	case "u":
		if !net {
			return a.openTunnels(s)
		}
	case "i":
		if !net {
			return a.openInventory(s)
		}
	case "o":
		if !net {
			return a.openNetConns(s)
		}
	case "p":
		if !h.busy {
			return a.openBrief(s)
		}
	case "w":
		if !net {
			h.week = !h.week
		}
	case "n":
		s.panelFocus = false
		a.modal = a.netToolsMenu()
		return nil
	case "m":
		return a.openAlerts(s.conn.ID)
	case "b":
		if net && !h.busy {
			s.panelFocus = false
			return a.hostNetCmd(s, false, true)
		}
	case "up", "k":
		h.sel = max(0, h.sel-1)
	case "down", "j":
		h.sel = min(max(0, len(h.backups)-1), h.sel+1)
	case "d":
		a.showBackupDiff(s)
	case "v":
		a.showBackup(s)
	}
	return nil
}

// showBackupDiff: gewählter Stand gegen den davor.
func (a *App) showBackupDiff(s *session) {
	h := &s.host
	if h.sel < 0 || h.sel+1 >= len(h.backups) {
		h.err = i18n.T("Für einen Vergleich braucht es mindestens zwei Sicherungen.")
		return
	}
	cur, prev := h.backups[h.sel], h.backups[h.sel+1]
	newTxt, err1 := a.st.LoadBackup(s.conn.ID, cur.ID)
	oldTxt, err2 := a.st.LoadBackup(s.conn.ID, prev.ID)
	if err := errors.Join(err1, err2); err != nil {
		h.err = err.Error()
		return
	}
	lines, add, del := hostinfo.Diff(hostinfo.ConfigLines(oldTxt), hostinfo.ConfigLines(newTxt), 3)
	st := a.s
	var out []string
	for _, l := range lines {
		switch l.Op {
		case hostinfo.DiffHunk:
			out = append(out, st.AI.Render(l.Text))
		case hostinfo.DiffAdd:
			out = append(out, st.OK.Render("+ "+l.Text))
		case hostinfo.DiffDel:
			out = append(out, st.Danger.Render("- "+l.Text))
		default:
			out = append(out, st.Muted.Render("  "+l.Text))
		}
	}
	if len(out) == 0 {
		out = []string{st.Muted.Render(i18n.T("Keine inhaltlichen Änderungen."))}
	}
	title := fmt.Sprintf(i18n.T("Diff %s · %s → %s  "), s.conn.Alias, localTime(prev.Taken), localTime(cur.Taken)) +
		st.OK.Render(fmt.Sprintf("+%d", add)) + " " + st.Danger.Render(fmt.Sprintf("−%d", del))
	a.modal = textModal(title, out)
}

func (a *App) showBackup(s *session) {
	h := &s.host
	if h.sel < 0 || h.sel >= len(h.backups) {
		return
	}
	b := h.backups[h.sel]
	txt, err := a.st.LoadBackup(s.conn.ID, b.ID)
	if err != nil {
		h.err = err.Error()
		return
	}
	a.modal = textModal(i18n.T("Konfiguration ")+s.conn.Alias+" · "+localTime(b.Taken), strings.Split(strings.TrimRight(txt, "\n"), "\n"))
}

func (a *App) hostPanelKeys(s *session) [][2]string {
	if s.host.busy {
		return [][2]string{{"x", i18n.T("abbrechen")}, {"Esc", "Terminal"}, {a.keys.label(actHost), i18n.T("schließen")}}
	}
	if s.netDevice() {
		k := [][2]string{{"⏎", i18n.T("abfragen")}, {"b", i18n.T("Config sichern")}}
		if len(s.host.backups) > 1 {
			k = append(k, [2]string{"d", "Diff"})
		}
		if len(s.host.backups) > 0 {
			k = append(k, [2]string{"↑↓", i18n.T("Stand")}, [2]string{"v", i18n.T("ansehen")})
		}
		return append(k, [2]string{"p", i18n.T("Steckbrief")}, [2]string{"l", "Logs"}, [2]string{"s", i18n.T("Sicherheit")}, [2]string{"g", i18n.T("Grenzwerte")}, [2]string{"n", i18n.T("Netz")}, [2]string{"Esc", "Terminal"}, [2]string{a.keys.label(actHost), i18n.T("schließen")})
	}
	k := [][2]string{{"r", i18n.T("aktualisieren")}}
	if s.host.live.hasLive() {
		span, size := i18n.T("1 h"), i18n.T("groß")
		if s.host.live.hour {
			span = i18n.T("5 min")
		}
		if s.host.live.wide {
			size = i18n.T("schmal")
		}
		k = append(k, [2]string{"t", span}, [2]string{"z", size})
	}
	if len(a.metricsHistory(s.conn.ID).Samples) >= 2 {
		span := i18n.T("7 Tage")
		if s.host.week {
			span = i18n.T("24 h")
		}
		k = append(k, [2]string{"w", span})
	}
	return append(k, [2]string{"l", "Logs"}, [2]string{"s", i18n.T("Sicherheit")}, [2]string{"h", i18n.T("Härtung")}, [2]string{"a", i18n.T("Schlüssel")}, [2]string{"u", i18n.T("Tunnel")}, [2]string{"i", i18n.T("Inventar")}, [2]string{"p", i18n.T("Steckbrief")}, [2]string{"c", i18n.T("Container")}, [2]string{"K", "Kubernetes"}, [2]string{"o", i18n.T("Verbindungen")}, [2]string{"g", i18n.T("Grenzwerte")}, [2]string{"Esc", "Terminal"}, [2]string{a.keys.label(actHost), i18n.T("schließen")})
}

// ---------------------------------------------------------------- Ansicht

// hostBadge: Plakette in der Sitzungsleiste (Klick öffnet F6).
func (a *App) hostBadge(s *session) string {
	st := a.s
	h := s.host
	if h.srv == nil && h.sw == nil && !h.busy && !s.netDevice() {
		return ""
	}
	key := a.keys.label(actHost)
	// Warnung: getönte Marke mit der ersten Kennzahl über der Grenze, nie
	// gekürzt; weitere nur als Zahl. Sonst nur ein kleines Symbol, Klick
	// öffnet F6 (dort stehen alle Werte).
	if len(h.alerts) > 0 && !h.busy {
		txt := "▲ " + alertShort(h.alerts[0])
		if n := len(h.alerts) - 1; n > 0 {
			txt += fmt.Sprintf(" +%d", n)
		}
		return a.keyZone(key, a.alertChip(st.T.Warn, txt))
	}
	txt := "▤"
	if h.busy {
		txt = "▤ …"
	}
	return a.keyZone(key, a.infoChip(st.T.OK, txt))
}

// alertShort: „CPU 97 %“, „/srv/data 91 %“ (ohne Grenze, für die Kopfzeile).
func alertShort(al hostinfo.Alert) string {
	label := al.Metric.Label()
	if al.Metric == hostinfo.MetricDisk && al.Mount != "" {
		label = al.Mount
	}
	return fmt.Sprintf("%s %d %%", trunc(label, 16), al.Pct)
}

func (a *App) viewHost(b *strings.Builder, s *session, w int) {
	st := a.s
	h := &s.host
	b.WriteString(st.PanelTitle.Foreground(st.T.Accent).Render(titled(i18n.T("▤ Host-Übersicht"))) + "\n\n")
	row := func(k, v string) {
		b.WriteString(st.Muted.Render(fmt.Sprintf("%-10s ", k)) + st.Text.Render(trunc(v, w-11)) + "\n")
	}
	net := s.netDevice()

	if h.busy {
		b.WriteString(st.Warn.Render("◌ "+h.step) + "\n")
		if net {
			b.WriteString(st.Muted.Render(i18n.T("Die Befehle laufen sichtbar im Terminal.")) + "\n")
		}
		b.WriteString("\n")
	}
	if h.err != "" {
		b.WriteString(wrap(keyText(st.Danger, h.err), w) + "\n\n")
	}
	// Ausgehandelte SSH-Verfahren: alte (SHA-1, CBC …) gelb, ML-KEM = quantensicher
	sshRow := func(b *strings.Builder, w int) {
		c := s.client
		if c == nil || c.Algos.KeyExchange == "" {
			return
		}
		v := c.Algos.KeyExchange + " · " + c.Algos.Write.Cipher
		switch {
		case len(c.Weak) > 0:
			b.WriteString(st.Muted.Render(fmt.Sprintf("%-10s ", "SSH")) + st.Warn.Render(trunc(i18n.T("alt: ")+strings.Join(c.Weak, ", "), w-11)) + "\n")
		case c.PostQuantum():
			b.WriteString(st.Muted.Render(fmt.Sprintf("%-10s ", "SSH")) + st.Text.Render(trunc(v+i18n.T(" · quantensicher"), w-11)) + "\n")
		default:
			b.WriteString(st.Muted.Render(fmt.Sprintf("%-10s ", "SSH")) + st.Text.Render(trunc(v, w-11)) + "\n")
		}
	}
	a.viewAlertRow(b, s, w) // Alarme aus Prometheus/Zabbix (alerts.go), Server und Switches

	if !net {
		srv := h.srv
		if srv == nil {
			sshRow(b, w)
			if !h.busy {
				b.WriteString(keyText(st.Muted, i18n.T("Noch keine Daten. r = abfragen")) + "\n")
			}
			return
		}
		// Karten: Kopf (Maschine), Live-Kacheln, Platten, Zustand
		iw := max(10, w-4)
		crow := func(cb *strings.Builder, k, v string) {
			cb.WriteString(st.Muted.Render(fmt.Sprintf("%-10s ", k)) + st.Text.Render(trunc(v, iw-11)) + "\n")
		}
		lim := a.monLimits()
		live := h.live.hasLive()
		var hb strings.Builder
		if s.client != nil && s.client.Remote.OS != "" {
			crow(&hb, "System", s.client.Remote.OS)
		}
		cpu := fmt.Sprintf(i18n.T("%d Kerne"), srv.CPUs)
		if srv.HasLoad {
			cpu += fmt.Sprintf(i18n.T(" · Last %.2f %.2f %.2f"), srv.Load[0], srv.Load[1], srv.Load[2])
		}
		crow(&hb, "CPU", cpu)
		if srv.CPUPct >= 0 && !live {
			hb.WriteString(strings.Repeat(" ", 11) + a.bar(srv.CPUPct, iw-11, lim.CPU) + "\n")
		}
		if srv.MemTotal > 0 {
			crow(&hb, "RAM", fmt.Sprintf("%s / %s", hostinfo.Bytes(srv.MemTotal-min(srv.MemFree, srv.MemTotal)), hostinfo.Bytes(srv.MemTotal)))
			if !live {
				hb.WriteString(strings.Repeat(" ", 11) + a.bar(srv.MemPct(), iw-11, lim.RAM) + "\n")
			}
		}
		sshRow(&hb, iw)
		up := ""
		if srv.Uptime > 0 {
			up = st.Muted.Render(i18n.T("läuft ")) + st.Text.Render(hostinfo.Duration(srv.Uptime))
		}
		b.WriteString(a.card(trunc(s.conn.Alias, max(6, w/2)), up, hb.String(), "", w, false) + "\n")

		a.viewLive(b, s, w)

		if disks := srv.DiskList(); len(disks) > 0 {
			var db strings.Builder
			a.viewDisks(&db, disks, iw, lim.Disk)
			full := false
			for _, d := range disks {
				full = full || (lim.Disk > 0 && d.Pct() >= lim.Disk)
			}
			b.WriteString(a.card(i18n.T("Platten"), a.sectionCount(fmt.Sprint(len(disks))), db.String(), "", w, full) + "\n")
		}
		if tr := a.trendCard(s, w); tr != "" {
			b.WriteString(tr + "\n")
		}

		var zb strings.Builder
		switch {
		case srv.UpdateTool == "":
			crow(&zb, "Updates", i18n.T("unbekannt"))
		case srv.Updates < 0:
			crow(&zb, "Updates", i18n.T("unbekannt (")+srv.UpdateTool+")")
		case srv.Updates == 0:
			zb.WriteString(st.Muted.Render(fmt.Sprintf("%-10s ", "Updates")) + st.OK.Render(i18n.T("aktuell")) + st.Muted.Render(" · "+srv.UpdateTool) + "\n")
		default:
			v := plural(srv.Updates, i18n.T("Paket"), i18n.T("Pakete"))
			if srv.Security > 0 {
				v += fmt.Sprintf(i18n.T(" (%d Sicherheit)"), srv.Security)
			}
			zb.WriteString(st.Muted.Render(fmt.Sprintf("%-10s ", "Updates")) + st.Warn.Render(v) + st.Muted.Render(" · "+srv.UpdateTool) + "\n")
		}
		if srv.RebootNeeded {
			zb.WriteString(st.Warn.Render(i18n.T("◌ Neustart erforderlich")) + "\n")
		}
		a.viewVulnRow(&zb, s, iw)
		a.viewHardenRow(&zb, s, iw)
		a.viewTunnelRow(&zb, s, iw)
		a.viewInventoryRow(&zb, s, iw)
		for _, e := range srv.Extras {
			crow(&zb, trunc(e.Label, 10), e.Value)
		}
		a.viewAlerts(&zb, s, iw)
		b.WriteString(a.card(i18n.T("Zustand"), "", zb.String(), "", w, len(h.alerts) > 0) + "\n")

		b.WriteString(keyText(st.Muted, i18n.T("Stand ")+srv.At.Format("15:04:05")+i18n.T(" · r aktualisieren")) + "\n")
		b.WriteString(wrap(keyText(st.Muted, a.monitorLine(false)), w) + "\n")
		if srv.UpdateTool == "apt" {
			b.WriteString(wrap(keyText(st.Muted, i18n.T("Updates laut lokaler Paketliste (ohne apt update).")), w) + "\n")
		}
		return
	}
	sshRow(b, w)

	// Netzwerkgerät
	if sw := h.sw; sw != nil {
		row(i18n.T("Gerät"), sw.Vendor.Name())
		if sw.Name != "" {
			row("Name", sw.Name)
		}
		if sw.Model != "" {
			row(i18n.T("Modell"), sw.Model)
		}
		row("Firmware", orDefault(sw.Firmware, "?"))
		a.viewFirmwareRow(b, s, w)
		if sw.Uptime != "" {
			row(i18n.T("Laufzeit"), sw.Uptime)
		}
		if n := sw.PortsUp + sw.PortsDown; n > 0 {
			b.WriteString(st.Muted.Render(fmt.Sprintf("%-10s ", "Ports")) + st.OK.Render(fmt.Sprintf(i18n.T("%d aktiv"), sw.PortsUp)) +
				st.Muted.Render(fmt.Sprintf(i18n.T(" · %d inaktiv"), sw.PortsDown)) + "\n")
		}
		lim := a.monLimits()
		if sw.CPUPct >= 0 {
			b.WriteString(st.Muted.Render(fmt.Sprintf("%-10s ", "CPU")) + a.bar(sw.CPUPct, w-11, lim.CPU) + "\n")
		}
		if sw.MemPct >= 0 {
			b.WriteString(st.Muted.Render(fmt.Sprintf("%-10s ", "RAM")) + a.bar(sw.MemPct, w-11, lim.RAM) + "\n")
		}
		if len(sw.VLANs) > 0 {
			var vs []string
			for _, v := range sw.VLANs {
				vs = append(vs, fmt.Sprintf("%d %s", v.ID, v.Name))
			}
			b.WriteString(st.Muted.Render(fmt.Sprintf("%-10s ", "VLANs")) + st.Text.Render(lipgloss.NewStyle().Width(w-11).Render(trunc(strings.Join(vs, ", "), 3*(w-11)))) + "\n")
		}
		for _, e := range sw.Extras {
			row(trunc(e.Label, 10), e.Value)
		}
		a.viewAlerts(b, s, w)
		b.WriteString(st.Muted.Render(i18n.T("Stand ")+sw.At.Format("15:04:05")) + "\n")
		b.WriteString(wrap(keyText(st.Muted, a.monitorLine(true)), w) + "\n")
	} else if !h.busy {
		b.WriteString(keyText(st.Text, wrap(i18n.T("⏎ fragt Firmware, Ports und VLANs ab. sshTermy tippt dafür show-Befehle sichtbar am Prompt (keine versteckte Sitzung, die den Switch trennen könnte)."), w)) + "\n")
	}

	b.WriteString("\n" + a.sectionHead(titled(i18n.T("▣ Config-Sicherung")), a.sectionCount(fmt.Sprint(len(h.backups))), w, nil) + "\n")
	if h.note != "" {
		b.WriteString(wrap(keyText(st.OK, h.note), w) + "\n")
	}
	if h.viol != "" {
		b.WriteString(wrap(keyText(st.Warn, h.viol), w) + "\n")
	}
	if len(h.backups) == 0 {
		b.WriteString(keyText(st.Muted, wrap(i18n.T("Noch keine Sicherung. b sichert „show running-config“ verschlüsselt auf diesem Rechner."), w)) + "\n")
		return
	}
	for i, bk := range h.backups {
		if i >= 8 {
			b.WriteString(st.Muted.Render(fmt.Sprintf(i18n.T("  … %d ältere"), len(h.backups)-8)) + "\n")
			break
		}
		line := fmt.Sprintf("%s  %s", localTime(bk.Taken), plural(bk.Lines, i18n.T("Zeile"), i18n.T("Zeilen")))
		mark := "  "
		if i == h.sel {
			mark = st.Accent.Render("▸ ")
			line = st.Selected.Render(line)
		} else {
			line = st.Text.Render(line)
		}
		i := i
		b.WriteString(a.z.Click(mark+line, func(_ tea.Mouse, double bool) tea.Cmd {
			s.panelFocus, h.sel = true, i
			if double {
				a.showBackupDiff(s)
			}
			return nil
		}) + "\n")
	}
}

// maxDisks: so viele Platten zeigt die Host-Übersicht, der Rest wird gezählt.
// Platten über der Grenze stehen immer in der Liste.
const maxDisks = 8

// viewDisks: eine Platte wie bisher (Zeile + Balken), mehrere je eine Zeile
// mit Einhängepunkt, Balken und – wenn Platz ist – Größe.
func (a *App) viewDisks(b *strings.Builder, disks []hostinfo.Disk, w, limit int) {
	st := a.s
	if len(disks) == 0 {
		return
	}
	if len(disks) == 1 {
		d := disks[0]
		label, val := i18n.T("Platte /"), fmt.Sprintf("%s / %s", hostinfo.Bytes(d.Used), hostinfo.Bytes(d.Total))
		if d.Mount != "/" {
			label, val = i18n.T("Platte"), d.Mount+" · "+val
		}
		b.WriteString(st.Muted.Render(fmt.Sprintf("%-10s ", label)) + st.Text.Render(trunc(val, w-11)) + "\n")
		b.WriteString(strings.Repeat(" ", 11) + a.bar(d.Pct(), w-11, limit) + "\n")
		return
	}
	shown, hidden := pickDisks(disks, limit)
	size := func(d hostinfo.Disk) string { return hostinfo.Bytes(d.Used) + " / " + hostinfo.Bytes(d.Total) }
	sizeW := 0
	for _, d := range shown {
		sizeW = max(sizeW, len(size(d)))
	}
	// Alle Balken gleich breit; die Größe nur, wenn der Balken daneben
	// mindestens 10 breit bleibt (bar zieht 6 für " 100%" ab).
	// Einhängepunkte möglichst ganz zeigen (/opt/claude-code statt
	// …aude-code), solange der Balken breit genug bleibt
	labW := 10
	for _, d := range shown {
		labW = max(labW, len([]rune(d.Mount)))
	}
	labW = min(labW, 18, max(10, w-1-16))
	barW := w - labW - 1
	withSize := barW-sizeW-1 >= 10+6
	if withSize {
		barW = min(barW-sizeW-1, 30)
	}
	for _, d := range shown {
		line := st.Muted.Render(fmt.Sprintf("%-*s ", labW, truncLeft(d.Mount, labW))) + a.bar(d.Pct(), barW, limit)
		if withSize {
			pad := max(0, 4-len(fmt.Sprint(d.Pct()))) // Prozent rechtsbündig halten
			line += strings.Repeat(" ", pad) + st.Muted.Render(size(d))
		}
		b.WriteString(line + "\n")
	}
	if hidden > 0 {
		b.WriteString(strings.Repeat(" ", 11) + st.Muted.Render(fmt.Sprintf(i18n.T("+%d weitere"), hidden)) + "\n")
	}
}

// pickDisks: höchstens maxDisks Platten in der gewohnten Reihenfolge ("/"
// zuerst, dann nach Pfad); passen nicht alle, haben volle Platten Vorrang.
func pickDisks(disks []hostinfo.Disk, limit int) ([]hostinfo.Disk, int) {
	if len(disks) <= maxDisks {
		return disks, 0
	}
	keep := make([]bool, len(disks))
	n := 0
	for i, d := range disks { // zuerst alle über der Grenze
		if n < maxDisks && limit > 0 && d.Pct() >= limit {
			keep[i], n = true, n+1
		}
	}
	for i := range disks {
		if n < maxDisks && !keep[i] {
			keep[i], n = true, n+1
		}
	}
	var out []hostinfo.Disk
	for i, d := range disks {
		if keep[i] {
			out = append(out, d)
		}
	}
	return out, len(disks) - len(out)
}

// viewAlerts: Warnzeilen über der Schwelle.
func (a *App) viewAlerts(b *strings.Builder, s *session, w int) {
	for _, al := range s.host.alerts {
		b.WriteString(wrap(keyText(a.s.Warn, "▲ "+al.Text()), w) + "\n")
	}
}

// monitorLine: eingestellte Schwellen und Prüfrhythmus.
func (a *App) monitorLine(net bool) string {
	m := a.st.Settings().Monitor
	c, r, d := m.Limits()
	var txt string
	if net {
		txt = fmt.Sprintf(i18n.T("Warnung ab CPU %d %% · RAM %d %% · nur auf Abruf (⏎)"), c, r)
	} else {
		txt = fmt.Sprintf(i18n.T("Warnung ab CPU %d %% · RAM %d %% · Platte %d %%"), c, r, d)
		if e := m.Every(); e > 0 {
			txt += fmt.Sprintf(i18n.T(" · prüft alle %d Min"), int(e.Minutes()))
		} else {
			txt += i18n.T(" · automatische Prüfung aus")
		}
	}
	return txt + i18n.T(" · g ändern")
}

// bar: Belegungsbalken, ab der Warnschwelle gelb.
func (a *App) bar(pct, w, limit int) string {
	w = max(4, min(w-6, 24))
	n := min(w, max(0, pct*w/100))
	style := a.s.OK
	if limit > 0 && pct >= limit {
		style = a.s.Warn
	}
	return style.Render(strings.Repeat("█", n)) + a.s.Muted.Render(strings.Repeat("░", w-n)) + a.s.Muted.Render(fmt.Sprintf(" %d%%", pct))
}

// ---------------------------------------------------------------- Textanzeige

// textModal: großer, blätterbarer Text (Diff, Konfiguration).
// keyHint markiert eine Hinweiszeile im Textfenster („c kopieren · e …“):
// textView zeigt ihre Tasten als Knöpfe. Server-Daten in anderen Zeilen
// bleiben unberührt.
func keyHint(s string) string { return hintMark + s }

const hintMark = "\x00keys\x00"

func textModal(title string, lines []string) *modal {
	return &modal{kind: mText, title: title, lines: lines}
}

func (m *modal) textView(s Styles, w, h int) string {
	width := dialog{maxW: 200}.innerMax(w)
	maxBody := max(3, h-2-dialogChrome)
	total := len(m.lines)
	m.scroll = max(0, min(m.scroll, total-maxBody))
	end := min(total, m.scroll+maxBody)
	var body []string
	for _, l := range m.lines[m.scroll:end] {
		if h, ok := strings.CutPrefix(l, hintMark); ok {
			body = append(body, keyText(s.Muted, trunc(h, width)))
			continue
		}
		if m.styled {
			body = append(body, ansi.Truncate(l, width, "…"))
			continue
		}
		body = append(body, trunc(l, width))
	}
	keys := [][2]string{{"Esc", i18n.T("schließen")}}
	if m.copy != "" {
		keys = append([][2]string{{"c", i18n.T("kopieren")}}, keys...)
	}
	if m.mail != "" {
		keys = append([][2]string{{"m", i18n.T("per E-Mail")}}, keys...)
	}
	info := ""
	if total > maxBody {
		info = fmt.Sprintf(i18n.T("Zeile %d–%d von %d"), m.scroll+1, end, total)
		keys = append([][2]string{{"↑↓", i18n.T("blättern")}, {"Bild↑", ""}, {"Bild↓", ""}, {"Pos1", ""}, {"Ende", ""}}, keys...)
	}
	return s.dialog(dialog{title: m.title, body: strings.Join(body, "\n"), info: info, keys: keys, width: width, maxW: 200}, w)
}

func (m *modal) textKey(key string) (closeIt bool) {
	switch key {
	case "up", "k":
		m.scroll = max(0, m.scroll-1)
	case "down", "j":
		m.scroll++
	case "pgup":
		m.scroll = max(0, m.scroll-20)
	case "pgdown", "space":
		m.scroll += 20
	case "home", "g":
		m.scroll = 0
	case "end", "G":
		m.scroll = len(m.lines)
	case "c":
		if m.copy != "" {
			txt := m.copy
			go func() { _ = clipWrite(txt) }()
		}
	case "m":
		if m.mail != "" {
			u := m.mail
			go func() { _ = openMail(u) }()
		}
	case "esc", "q", "enter":
		return true
	}
	return false
}

// hostHang: Wert rechts der Bezeichnung, lange Werte umbrechen statt
// abschneiden; Folgezeilen beginnen unter dem Wert.
func hostHang(style lipgloss.Style, text string, w int) string {
	room := max(10, w-11)
	var lines []string
	// Tasten werden zu Knöpfen und damit breiter („s“ → „ s “): so lange
	// schmaler umbrechen, bis jede Zeile samt Knöpfen passt.
	for x := room; ; x-- {
		lines = strings.Split(wrap(text, x), "\n")
		fits := true
		for i, l := range lines {
			lines[i] = keyText(style, strings.TrimRight(l, " "))
			fits = fits && lipgloss.Width(lines[i]) <= room
		}
		if fits || x <= 10 {
			break
		}
	}
	return strings.Join(lines, "\n"+strings.Repeat(" ", 11))
}
