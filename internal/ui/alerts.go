package ui

import (
	"context"
	"fmt"
	"net"
	"sort"
	"strings"
	"sync"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/alerts"
	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/safe"
)

// Alarme aus dem Monitoring (Prometheus, Alertmanager, Zabbix)
//
// sshTermy fragt die eingetragenen Quellen im Hintergrund ab (Standard alle
// 2 Minuten) und hängt offene Alarme an die passende Verbindung: Zeile
// „Alarme“ in F6, Marke ▲ im Manager, Abschnitt in der Detailspalte, Liste
// über die Palette (F6 m für einen Host). Neue Alarme ab „Warnung“ melden
// sich mit einer Einblendung (Klick öffnet sie) und, wenn niemand am Rechner
// ist, als Desktop-/Handy-Meldung. Nur lesend: nichts wird quittiert.
//
// Zuordnung (internal/alerts.Match): Labels instance/host/… bzw. Zabbix-Host,
// sichtbarer Name und Schnittstellen-Adressen gegen Alias, Host und die
// aufgelösten Adressen der Verbindung; der kurze Name zählt nur, wenn er
// eindeutig ist.

// alertEveryDefault: Abfragerhythmus, wenn nichts eingestellt ist.
const alertEveryDefault = 2 * time.Minute

type alertState struct {
	busy   bool
	primed bool // erste Runde fertig (vorher keine Einblendungen)
	seq    int
	at     time.Time // letzte fertige Runde
	next   time.Time
	byConn map[string][]alerts.Alert
	other  []alerts.Alert // passt zu keiner Verbindung
	errs   map[string]string
	errMsg map[string]bool // Fehler schon eingeblendet
	seen   map[string]bool // Alarme der letzten Runde (Key)
	filter string          // Liste: nur diese Verbindung ("" = alle)
	cur    string          // Einzelheiten: Key des Alarms
}

type alertMsg struct {
	seq    int
	byConn map[string][]alerts.Alert
	other  []alerts.Alert
	errs   map[string]string
	manual bool
}

// alertSources: eingeschaltete Quellen aus den Einstellungen.
func (a *App) alertSources() []alerts.Source {
	var out []alerts.Source
	for _, s := range a.st.Settings().Alerts.Sources {
		if !s.Off {
			out = append(out, alerts.Source{Kind: s.Kind, Name: s.Name, URL: s.URL, Token: s.Token.Reveal()})
		}
	}
	return out
}

func (a *App) alertEvery() time.Duration {
	m := a.st.Settings().Alerts.EveryMin
	switch {
	case m < 0:
		return 0
	case m == 0:
		return alertEveryDefault
	}
	return time.Duration(m) * time.Minute
}

// alertNames: woran eine Verbindung erkannt wird.
func alertNames(c domain.Connection) []string {
	if c.Protocol.NoHost() {
		return nil
	}
	var out []string
	for _, n := range []string{c.Alias, c.Host} {
		switch alerts.Norm(n) {
		case "", "localhost", "127.0.0.1", "::1":
			continue
		}
		out = append(out, n)
	}
	return out
}

// alertResolve: aufgelöste Adressen merken (eine halbe Stunde), damit
// instance="10.0.0.5:9100" auch zu „web1.example.org“ passt.
var alertDNS = struct {
	sync.Mutex
	m map[string]alertDNSEntry
}{m: map[string]alertDNSEntry{}}

type alertDNSEntry struct {
	ips []string
	at  time.Time
}

// alertLookup: in Tests austauschbar.
var alertLookup = func(ctx context.Context, host string) ([]string, error) {
	return net.DefaultResolver.LookupHost(ctx, host)
}

func alertResolve(ctx context.Context, hosts []string) map[string][]string {
	out := map[string][]string{}
	var todo []string
	alertDNS.Lock()
	for _, h := range hosts {
		if e, ok := alertDNS.m[h]; ok && time.Since(e.at) < 30*time.Minute {
			out[h] = e.ips
		} else {
			todo = append(todo, h)
		}
	}
	alertDNS.Unlock()
	if len(todo) > 300 {
		todo = todo[:300] // sehr große Listen: der Rest kommt in den nächsten Runden
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 16)
	for _, h := range todo {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			c, cancel := context.WithTimeout(ctx, 2*time.Second)
			defer cancel()
			ips, _ := alertLookup(c, h)
			mu.Lock()
			out[h] = ips
			mu.Unlock()
			alertDNS.Lock()
			alertDNS.m[h] = alertDNSEntry{ips: ips, at: time.Now()}
			alertDNS.Unlock()
		}()
	}
	wg.Wait()
	return out
}

// alertFetch: alle Quellen abfragen und zuordnen (läuft im Hintergrund).
func alertFetch(ctx context.Context, srcs []alerts.Source, conns []domain.Connection) (map[string][]alerts.Alert, []alerts.Alert, map[string]string) {
	var mu sync.Mutex
	var all []alerts.Alert
	errs := map[string]string{}
	var wg sync.WaitGroup
	for _, s := range srcs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer safe.Recover("ui/alerts.go")
			list, err := alerts.Fetch(ctx, s)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs[s.Label()] = humanErr(err)
				return
			}
			all = append(all, list...)
		}()
	}
	var hosts []string
	for _, c := range conns {
		if !c.Protocol.NoHost() && net.ParseIP(alerts.Norm(c.Host)) == nil && alerts.Norm(c.Host) != "" {
			hosts = append(hosts, c.Host)
		}
	}
	ips := alertResolve(ctx, hosts)
	wg.Wait()
	var targets []alerts.Target
	for _, c := range conns {
		names := alertNames(c)
		if len(names) == 0 {
			continue
		}
		names = append(names, ips[c.Host]...)
		targets = append(targets, alerts.Target{ID: c.ID, Names: names})
	}
	m := alerts.Match(all, targets)
	other := m[""]
	delete(m, "")
	return m, other, errs
}

// alarmTick (jede Sekunde aus app.go): fällige Abfrage starten.
func (a *App) alarmTick(now time.Time) tea.Cmd {
	al := &a.alr
	srcs := a.alertSources()
	if len(srcs) == 0 {
		if al.byConn != nil || al.other != nil || len(al.errs) > 0 {
			*al = alertState{}
		}
		return nil
	}
	every := a.alertEvery()
	if every == 0 || a.lock != nil || al.busy || now.Before(al.next) {
		return nil
	}
	return a.alertRun(false)
}

// alertRun: jetzt abfragen.
func (a *App) alertRun(manual bool) tea.Cmd {
	al := &a.alr
	srcs := a.alertSources()
	if len(srcs) == 0 || al.busy {
		return nil
	}
	al.busy = true
	al.seq++
	seq, conns, ev := al.seq, a.st.Connections(), a.events
	go func() {
		defer safe.Recover("ui/alerts.go")
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		m, other, errs := alertFetch(ctx, srcs, conns)
		if ev != nil {
			ev <- alertMsg{seq: seq, byConn: m, other: other, errs: errs, manual: manual}
		}
	}()
	return nil
}

func (a *App) alertMsgs(msg tea.Msg) (tea.Cmd, bool) {
	switch m := msg.(type) {
	case alertMsg:
		a.alertDone(m)
		return nil, true
	case alertProbeMsg:
		return a.alertProbeDone(m), true
	}
	return nil, false
}

func (a *App) alertDone(m alertMsg) {
	al := &a.alr
	if m.seq != al.seq {
		return
	}
	al.busy = false
	now := time.Now()
	al.at = now
	every := a.alertEvery()
	if every == 0 {
		every = alertEveryDefault
	}
	al.next = now.Add(every)
	al.byConn, al.other, al.errs = m.byConn, m.other, m.errs
	// Fehler einer Quelle einmal einblenden, bis sie wieder geht
	if al.errMsg == nil {
		al.errMsg = map[string]bool{}
	}
	for src, e := range m.errs {
		if !al.errMsg[src] {
			al.errMsg[src] = true
			a.pushToastOpen(toastWarn, fmt.Sprintf(i18n.T("Alarme: %s nicht abfragbar: %s"), src, e), func() tea.Cmd { return a.openAlertSetup() })
		}
	}
	for src := range al.errMsg {
		if _, bad := m.errs[src]; !bad {
			delete(al.errMsg, src)
		}
	}
	// neu seit der letzten Runde?
	seen := map[string]bool{}
	type fresh struct {
		c  domain.Connection
		al alerts.Alert
	}
	var news []fresh
	for id, list := range al.byConn {
		c, ok := a.st.Connection(id)
		for _, x := range list {
			k := x.Key()
			seen[k] = true
			if ok && al.primed && !al.seen[k] && x.Severity >= alerts.Warn {
				news = append(news, fresh{c, x})
			}
		}
	}
	for _, x := range al.other {
		seen[x.Key()] = true
	}
	al.seen, al.primed = seen, true
	if m.manual {
		a.flash(a.alertCountText())
	}
	if len(news) == 0 || a.st.Settings().Alerts.NoToast {
		return
	}
	sort.SliceStable(news, func(i, j int) bool { return news[i].al.Severity > news[j].al.Severity })
	f := news[0]
	text := fmt.Sprintf(i18n.T("▲ Alarm auf %s: %s (%s)"), f.c.Alias, trunc(alertTitle(f.al), 60), f.al.Source)
	if len(news) > 1 {
		text += fmt.Sprintf(i18n.T(" und %d weitere"), len(news)-1)
	}
	kind := toastWarn
	if f.al.Severity == alerts.Crit {
		kind = toastErr
	}
	id := f.c.ID
	a.pushToastOpen(kind, text, func() tea.Cmd { a.showAlertList(id); return nil })
	a.sendDesktop("sshTermy · "+f.c.Alias, strings.TrimPrefix(text, "▲ "))
}

// ---------------------------------------------------------------- Texte

func alertMark(s alerts.Severity) string {
	switch s {
	case alerts.Crit:
		return "▲"
	case alerts.Warn:
		return "◇"
	}
	return "·"
}

func (a *App) alertStyleFor(s alerts.Severity) func(...string) string {
	switch s {
	case alerts.Crit:
		return a.s.Danger.Render
	case alerts.Warn:
		return a.s.Warn.Render
	}
	return a.s.Muted.Render
}

func alertSevText(s alerts.Severity) string {
	switch s {
	case alerts.Crit:
		return i18n.T("kritisch")
	case alerts.Warn:
		return i18n.T("Warnung")
	}
	return i18n.T("Hinweis")
}

func alertTitle(x alerts.Alert) string {
	if x.Name == "" {
		return x.Summary
	}
	return x.Name
}

func alertSince(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return i18n.T("seit eben")
	case d < time.Hour:
		return fmt.Sprintf(i18n.T("seit %d min"), int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf(i18n.T("seit %d h"), int(d.Hours()))
	}
	return fmt.Sprintf(i18n.T("seit %d Tagen"), int(d.Hours()/24))
}

func (a *App) alertCountText() string {
	al := &a.alr
	n := 0
	for _, l := range al.byConn {
		n += len(l)
	}
	txt := fmt.Sprintf(i18n.T("Alarme: %d an deinen Verbindungen"), n)
	if len(al.other) > 0 {
		txt += fmt.Sprintf(i18n.T(", %d sonst"), len(al.other))
	}
	if len(al.errs) > 0 {
		txt += fmt.Sprintf(i18n.T(" · %d Quelle(n) mit Fehler"), len(al.errs))
	}
	return txt
}

func (a *App) alertSourceNames() string {
	var n []string
	for _, s := range a.alertSources() {
		n = append(n, s.Label())
	}
	return strings.Join(n, ", ")
}

// alertPalHint: rechts am Palette-Eintrag.
func (a *App) alertPalHint() string {
	if len(a.alertSources()) == 0 {
		return i18n.T("einrichten")
	}
	n := 0
	for _, l := range a.alr.byConn {
		n += len(l)
	}
	return fmt.Sprintf(i18n.T("%d offen"), n+len(a.alr.other))
}

// alertSetupHint: eingetragene Quellen.
func (a *App) alertSetupHint() string {
	if names := a.alertSourceNames(); names != "" {
		return trunc(names, 24)
	}
	return i18n.T("keine")
}

// alertsFor: offene Alarme einer Verbindung.
func (a *App) alertsFor(id string) []alerts.Alert { return a.alr.byConn[id] }

// ---------------------------------------------------------------- F6, Manager

// viewAlertRow: Zeile „Alarme“ in F6 (Server und Netzwerkgeräte).
func (a *App) viewAlertRow(b *strings.Builder, s *session, w int) {
	if len(a.alertSources()) == 0 {
		return
	}
	st := a.s
	label := st.Muted.Render(fmt.Sprintf("%-10s ", i18n.T("Alarme")))
	al := &a.alr
	if !al.primed {
		b.WriteString(label + st.Muted.Render(i18n.T("werden abgefragt …")) + "\n")
		return
	}
	list := a.alertsFor(s.conn.ID)
	if len(list) == 0 {
		line := label + st.OK.Render(i18n.T("keine offenen")) + st.Muted.Render(" · "+trunc(a.alertSourceNames(), max(8, w-40))+" · "+ago(al.at))
		if len(al.errs) > 0 {
			line += st.Warn.Render(" · " + i18n.T("Quelle mit Fehler"))
		}
		b.WriteString(line + "\n")
		return
	}
	worst := alerts.Worst(list)
	b.WriteString(label + a.alertStyleFor(worst)(fmt.Sprintf(i18n.T("%d offen"), len(list))) + st.Muted.Render(" · "+ago(al.at)) + "\n")
	for i, x := range list {
		if i == 3 {
			b.WriteString(keyText(st.Muted, fmt.Sprintf(i18n.T("  … %d weitere (m)"), len(list)-3)) + "\n")
			break
		}
		line := "  " + a.alertStyleFor(x.Severity)(alertMark(x.Severity)+" "+trunc(alertTitle(x), max(10, w-30)))
		if since := alertSince(x.Since); since != "" {
			line += st.Muted.Render(" · " + since)
		}
		b.WriteString(line + "\n")
		if x.Summary != "" && x.Summary != x.Name {
			b.WriteString(st.Muted.Render("    "+trunc(x.Summary, max(10, w-6))) + "\n")
		}
	}
}

// alertBadge: Marke hinter dem Namen im Manager ("" = keine Alarme).
func (a *App) alertBadge(c domain.Connection) (plain, styled string) {
	list := a.alertsFor(c.ID)
	if len(list) == 0 {
		return "", ""
	}
	w := alerts.Worst(list)
	plain = alertMark(w) + fmt.Sprint(len(list))
	return plain, a.alertStyleFor(w)(plain)
}

// mgrAlertLines: Abschnitt „Alarme“ in der Detailspalte des Managers.
func (a *App) mgrAlertLines(rb *strings.Builder, c domain.Connection, w int) {
	list := a.alertsFor(c.ID)
	if len(list) == 0 {
		return
	}
	s := a.s
	id := c.ID
	a.mgrSection(rb, i18n.T("Alarme"), s.Muted.Render(a.alertSourceNames()+" · "+ago(a.alr.at)), w)
	for i, x := range list {
		if i == 4 {
			rb.WriteString(s.Muted.Render(fmt.Sprintf(i18n.T("  … %d weitere"), len(list)-4)) + "\n")
			break
		}
		line := "  " + a.alertStyleFor(x.Severity)(alertMark(x.Severity)+" "+trunc(alertTitle(x), max(10, w-22)))
		if since := alertSince(x.Since); since != "" {
			line += s.Muted.Render(" · " + since)
		}
		key := x.Key()
		rb.WriteString(a.z.Click(line, func(tea.Mouse, bool) tea.Cmd {
			a.alr.filter, a.alr.cur = id, key
			a.showAlertDetail()
			return nil
		}) + "\n")
	}
}

// ---------------------------------------------------------------- Liste und Einzelheiten

// openAlerts: Palette/F6. Ohne Quelle erst einrichten.
func (a *App) openAlerts(connID string) tea.Cmd {
	if len(a.alertSources()) == 0 {
		return a.openAlertSetup()
	}
	if !a.alr.primed {
		a.flash(i18n.T("Alarme werden abgefragt …"))
		return a.alertRun(false)
	}
	a.showAlertList(connID)
	return nil
}

type alertRow struct {
	conn domain.Connection
	ok   bool
	x    alerts.Alert
}

func (a *App) alertRows(filter string) []alertRow {
	al := &a.alr
	var rows []alertRow
	for id, list := range al.byConn {
		if filter != "" && id != filter {
			continue
		}
		c, ok := a.st.Connection(id)
		for _, x := range list {
			rows = append(rows, alertRow{c, ok, x})
		}
	}
	if filter == "" {
		for _, x := range al.other {
			rows = append(rows, alertRow{x: x})
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].x.Severity != rows[j].x.Severity {
			return rows[i].x.Severity > rows[j].x.Severity
		}
		if rows[i].ok != rows[j].ok {
			return rows[i].ok
		}
		return rows[i].x.Since.After(rows[j].x.Since)
	})
	return rows
}

func (a *App) showAlertList(filter string) {
	al := &a.alr
	al.filter = filter
	rows := a.alertRows(filter)
	var items []pickItem
	for _, r := range rows {
		host := strings.Join(r.x.Hosts, " ")
		name := i18n.T("(ohne Verbindung)")
		if len(r.x.Hosts) > 0 {
			name = alerts.Norm(r.x.Hosts[0])
		}
		if r.ok {
			name = r.conn.Alias
		}
		label := alertMark(r.x.Severity) + " " + trunc(name, 18) + "  " + trunc(alertTitle(r.x), 50)
		if filter != "" {
			label = alertMark(r.x.Severity) + " " + trunc(alertTitle(r.x), 64)
		}
		items = append(items, pickItem{value: r.x.Key(), label: label, hint: alertSevText(r.x.Severity) + " · " + r.x.Source,
			detail: trunc(alertSince(r.x.Since), 20), search: r.x.Summary + " " + host + " " + r.conn.Alias + " " + r.x.SevText})
	}
	var srcs []string
	for src, e := range al.errs {
		srcs = append(srcs, src)
		items = append(items, pickItem{value: "\x00err", label: "× " + trunc(src+": "+e, 80), disabled: i18n.T("nicht abfragbar")})
	}
	sort.Strings(srcs)
	title := i18n.T("Alarme")
	if c, ok := a.st.Connection(filter); ok && filter != "" {
		title = i18n.T("Alarme: ") + c.Alias
	}
	if len(items) == 0 {
		if filter != "" {
			a.flashOK(fmt.Sprintf(i18n.T("%s: keine offenen Alarme"), title))
		} else {
			a.flashOK(i18n.T("Keine offenen Alarme"))
		}
		return
	}
	p := newPicker(title, i18n.T("Alarm, Host oder Text suchen …"), items, al.cur, func(it pickItem) tea.Cmd {
		al.cur = it.value
		a.showAlertDetail()
		return nil
	})
	p.help = a.alertCountText() + " · " + i18n.T("Stand ") + al.at.Format("15:04") + ". " + i18n.T("Nur lesend: quittieren im Monitoring selbst.")
	p.keys = [][2]string{{"⏎", i18n.T("Einzelheiten")}, {"ctrl+r", i18n.T("neu abfragen")}, {"ctrl+e", i18n.T("Quellen")}, {"Esc", i18n.T("schließen")}}
	p.onKey = func(key string, it *pickItem) (tea.Cmd, bool) {
		switch key {
		case "ctrl+r":
			a.pick = nil
			return a.alertRun(true), true
		case "ctrl+e":
			a.pick = nil
			return a.openAlertSetup(), true
		}
		return nil, false
	}
	a.pick = p
}

func (a *App) alertFind(key string) (alertRow, bool) {
	for _, r := range a.alertRows("") {
		if r.x.Key() == key {
			return r, true
		}
	}
	return alertRow{}, false
}

func (a *App) showAlertDetail() {
	r, ok := a.alertFind(a.alr.cur)
	if !ok {
		a.modal = nil
		a.showAlertList(a.alr.filter)
		return
	}
	st := a.s
	x := r.x
	var lines []string
	var md strings.Builder
	head := alertMark(x.Severity) + " " + alertTitle(x)
	lines = append(lines, a.alertStyleFor(x.Severity)(st.Text.Bold(true).Render(head)))
	fmt.Fprintf(&md, "# %s\n\n", head)
	row := func(k, v string) {
		if v == "" {
			return
		}
		lines = append(lines, st.Muted.Render(fmt.Sprintf("%-12s ", k))+v)
		fmt.Fprintf(&md, "- %s: %s\n", k, v)
	}
	sev := alertSevText(x.Severity)
	if x.SevText != "" {
		sev += " (" + x.SevText + ")"
	}
	row(i18n.T("Stufe"), sev)
	row(i18n.T("Quelle"), x.Source+" · "+alerts.KindLabel(x.Kind))
	if !x.Since.IsZero() {
		row(i18n.T("Seit"), localTime(x.Since)+" · "+alertSince(x.Since))
	}
	if r.ok {
		row(i18n.T("Verbindung"), r.conn.Alias+" ("+r.conn.Host+")")
	} else {
		row(i18n.T("Verbindung"), st.Warn.Render(i18n.T("keine passende gefunden")))
	}
	row(i18n.T("Host"), strings.Join(x.Hosts, ", "))
	if x.Summary != "" && x.Summary != x.Name {
		lines = append(lines, "", x.Summary)
		fmt.Fprintf(&md, "\n%s\n", x.Summary)
	}
	if x.Kind != alerts.Zabbix && len(x.Labels) > 0 {
		var keys []string
		for k := range x.Labels {
			if k != "alertname" {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		lines = append(lines, "", st.Muted.Render(i18n.T("Labels")))
		md.WriteString("\n")
		for _, k := range keys {
			lines = append(lines, "  "+st.Muted.Render(k+"=")+x.Labels[k])
			fmt.Fprintf(&md, "- %s=%s\n", k, x.Labels[k])
		}
	}
	var keys []string
	if r.ok {
		keys = append(keys, i18n.T("v verbinden"))
	}
	if x.Link != "" {
		keys = append(keys, i18n.T("o im Browser"))
		fmt.Fprintf(&md, "\n%s\n", x.Link)
	}
	keys = append(keys, i18n.T("← Liste"), i18n.T("c kopieren"))
	lines = append(lines, "", keyText(st.Muted, strings.Join(keys, " · ")))
	a.modal = textModal(i18n.T("Alarm"), lines)
	a.modal.styled, a.modal.alr, a.modal.copy = true, true, md.String()
}

func (a *App) alertKey(key string) (tea.Cmd, bool) {
	switch key {
	case "left", "backspace":
		a.modal = nil
		a.showAlertList(a.alr.filter)
		return nil, true
	}
	r, ok := a.alertFind(a.alr.cur)
	if !ok {
		return nil, false
	}
	switch key {
	case "v":
		if r.ok {
			a.modal = nil
			return a.alertConnect(r.conn), true
		}
	case "o":
		if r.x.Link != "" {
			return a.openURL(r.x.Link), true
		}
	}
	return nil, false
}

// alertConnect: offenen Tab der Verbindung nehmen, sonst neu verbinden.
func (a *App) alertConnect(c domain.Connection) tea.Cmd {
	for i, s := range a.sessions {
		if s.conn.ID == c.ID && s.state == stConnected {
			a.focusSession(i)
			a.scr = scrTerminal
			return nil
		}
	}
	return a.connect(c)
}

// ---------------------------------------------------------------- Einrichten

func alertEveryLabel(m int) string {
	switch {
	case m < 0:
		return i18n.T("aus")
	case m == 0:
		return fmt.Sprintf(i18n.T("%d Min"), int(alertEveryDefault.Minutes()))
	}
	return fmt.Sprintf(i18n.T("%d Min"), m)
}

func (a *App) cycleAlertEvery(dir int) tea.Cmd {
	vals := []int{0, 1, 5, 15, -1}
	cur := a.st.Settings().Alerts.EveryMin
	i := 0
	for j, v := range vals {
		if v == cur {
			i = j
		}
	}
	next := vals[(i+dir+len(vals))%len(vals)]
	_ = a.st.UpdateSettings(func(s *domain.Settings) { s.Alerts.EveryMin = next })
	a.alr.next = time.Time{}
	return nil
}

func (a *App) toggleAlertToast() tea.Cmd {
	_ = a.st.UpdateSettings(func(s *domain.Settings) { s.Alerts.NoToast = !s.Alerts.NoToast })
	return nil
}

// openAlertSetup: Quellen anlegen, prüfen, abschalten, löschen.
func (a *App) openAlertSetup() tea.Cmd {
	cfg := a.st.Settings().Alerts
	var items []menuItem
	for i, s := range cfg.Sources {
		src := alerts.Source{Kind: s.Kind, Name: s.Name, URL: s.URL}
		state := i18n.T("an")
		switch {
		case s.Off:
			state = i18n.T("aus")
		case a.alr.errs[src.Label()] != "":
			state = "× " + a.alr.errs[src.Label()]
		}
		label := "● " + src.Label()
		if s.Off {
			label = "○ " + src.Label()
		}
		items = append(items, menuItem{label: label, hint: trunc(s.URL, 40) + " · " + trunc(state, 50), run: func() tea.Cmd { return a.alertSourceMenu(i) }})
	}
	items = append(items, menuItem{label: "+ " + i18n.T("Quelle hinzufügen"), hint: "Alertmanager, Prometheus, Zabbix", sep: len(cfg.Sources) > 0,
		run: func() tea.Cmd { return a.alertAddKind() }})
	if len(cfg.Sources) > 0 {
		items = append(items,
			menuItem{label: i18n.T("Abfragen alle: ") + alertEveryLabel(cfg.EveryMin), hint: i18n.T("⏎ wechselt"), sep: true,
				run: func() tea.Cmd { a.cycleAlertEvery(1); return a.openAlertSetup() }},
			menuItem{label: i18n.T("Neue Alarme einblenden: ") + onOff(!cfg.NoToast), hint: i18n.T("ab Warnung, mit Desktop-/Handy-Meldung"),
				run: func() tea.Cmd { a.toggleAlertToast(); return a.openAlertSetup() }},
			menuItem{label: i18n.T("Alarme ansehen"), hint: a.alertCountText(), run: func() tea.Cmd { return a.openAlerts("") }})
	}
	return a.showMenu(i18n.T("Alarme aus dem Monitoring"), items)
}

func onOff(b bool) string {
	if b {
		return i18n.T("an")
	}
	return i18n.T("aus")
}

func (a *App) alertSourceMenu(i int) tea.Cmd {
	cfg := a.st.Settings().Alerts
	if i >= len(cfg.Sources) {
		return a.openAlertSetup()
	}
	s := cfg.Sources[i]
	off := i18n.T("Abschalten")
	if s.Off {
		off = i18n.T("Einschalten")
	}
	items := []menuItem{
		{label: i18n.T("Jetzt abfragen"), hint: i18n.T("zeigt, wie viele Alarme kommen"), run: func() tea.Cmd { return a.alertProbe(s) }},
		{label: i18n.T("Adresse und Token ändern"), hint: trunc(s.URL, 40), run: func() tea.Cmd { return a.askAlertURL(s.Kind, i) }},
		{label: off, run: func() tea.Cmd {
			_ = a.st.UpdateSettings(func(x *domain.Settings) {
				if i < len(x.Alerts.Sources) {
					x.Alerts.Sources[i].Off = !x.Alerts.Sources[i].Off
				}
			})
			a.alr.next = time.Time{}
			return a.openAlertSetup()
		}},
		{label: i18n.T("Löschen"), sep: true, run: func() tea.Cmd {
			_ = a.st.UpdateSettings(func(x *domain.Settings) {
				if i < len(x.Alerts.Sources) {
					x.Alerts.Sources = append(x.Alerts.Sources[:i:i], x.Alerts.Sources[i+1:]...)
				}
			})
			a.alr.next = time.Time{}
			a.flash(i18n.T("Quelle gelöscht"))
			return a.openAlertSetup()
		}},
	}
	return a.showMenu(alerts.Source{Kind: s.Kind, Name: s.Name}.Label(), items)
}

func (a *App) alertAddKind() tea.Cmd {
	var items []menuItem
	for _, k := range alerts.Kinds {
		hint := map[string]string{
			alerts.Alertmanager: i18n.T("empfohlen bei Prometheus: ohne stummgeschaltete Alarme"),
			alerts.Prometheus:   i18n.T("direkt vom Prometheus-Server (ohne Alertmanager)"),
			alerts.Zabbix:       i18n.T("offene Probleme, ab Zabbix 6.4 mit API-Token"),
		}[k]
		items = append(items, menuItem{label: alerts.KindLabel(k), hint: hint, run: func() tea.Cmd { return a.askAlertURL(k, -1) }})
	}
	return a.showMenu(i18n.T("Alarme: Quelle hinzufügen"), items)
}

// askAlertURL: Adresse für eine neue (i < 0) oder vorhandene Quelle.
func (a *App) askAlertURL(kind string, i int) tea.Cmd {
	val := ""
	if cfg := a.st.Settings().Alerts; i >= 0 && i < len(cfg.Sources) {
		val = cfg.Sources[i].URL
	}
	body := map[string]string{
		alerts.Alertmanager: i18n.T("Adresse des Alertmanagers, z. B. http://alertmanager.example.org:9093"),
		alerts.Prometheus:   i18n.T("Adresse des Prometheus-Servers, z. B. http://prometheus.example.org:9090"),
		alerts.Zabbix:       i18n.T("Adresse der Zabbix-Weboberfläche, z. B. https://zabbix.example.org/zabbix"),
	}[kind]
	m := inputModal(i18n.T("Alarme: ")+alerts.KindLabel(kind), body, val, func(u string) tea.Cmd {
		u = strings.TrimSpace(u)
		if err := (alerts.Source{Kind: kind, URL: u}).Check(); err != nil {
			a.flashErr(humanErr(err))
			return a.askAlertURL(kind, i)
		}
		return a.askAlertToken(kind, u, i)
	})
	m.in.Placeholder = "https://"
	a.modal = m
	return m.in.Focus()
}

func (a *App) askAlertToken(kind, u string, i int) tea.Cmd {
	body := i18n.T("Optional: Token (als „Authorization: Bearer …“) oder benutzer:passwort. Leer = ohne Anmeldung.")
	if kind == alerts.Zabbix {
		body = i18n.T("API-Token aus Zabbix (Benutzer › API-Token). Ein Benutzer, der nur lesen darf, genügt.")
	}
	var old domain.Secret
	if cfg := a.st.Settings().Alerts; i >= 0 && i < len(cfg.Sources) && cfg.Sources[i].Token.IsSet() {
		old = cfg.Sources[i].Token
		body += "\n" + i18n.T("Leer lassen behält das gespeicherte Token.")
	}
	m := inputModal(i18n.T("Alarme: Token"), body, "", func(tok string) tea.Cmd {
		t := domain.Secret(strings.TrimSpace(tok))
		if t == "" {
			t = old
		}
		src := domain.AlertSource{Kind: kind, URL: u, Token: t}
		_ = a.st.UpdateSettings(func(s *domain.Settings) {
			if i >= 0 && i < len(s.Alerts.Sources) {
				src.Name, src.Off = s.Alerts.Sources[i].Name, s.Alerts.Sources[i].Off
				s.Alerts.Sources[i] = src
			} else {
				s.Alerts.Sources = append(s.Alerts.Sources, src)
			}
		})
		a.alr.next = time.Time{}
		return a.alertProbe(src)
	})
	m.in.EchoMode = textinput.EchoPassword
	m.in.Placeholder = ""
	a.modal = m
	return m.in.Focus()
}

type alertProbeMsg struct {
	label string
	n     int
	err   error
}

// alertProbe: eine Quelle sofort abfragen und das Ergebnis melden.
func (a *App) alertProbe(s domain.AlertSource) tea.Cmd {
	src := alerts.Source{Kind: s.Kind, Name: s.Name, URL: s.URL, Token: s.Token.Reveal()}
	a.flash(fmt.Sprintf(i18n.T("%s wird abgefragt …"), src.Label()))
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		list, err := alerts.Fetch(ctx, src)
		return alertProbeMsg{label: src.Label(), n: len(list), err: err}
	}
}

func (a *App) alertProbeDone(m alertProbeMsg) tea.Cmd {
	if m.err != nil {
		a.flashErr(m.label + ": " + humanErr(m.err))
		return nil
	}
	a.flashOK(fmt.Sprintf(i18n.T("%s antwortet: %d offene Alarme"), m.label, m.n))
	return a.alertRun(false)
}
