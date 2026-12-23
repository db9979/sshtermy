package ui

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/containers"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/safe"
	"github.com/db9979/sshtermy/internal/sshx"
)

// Container-Zentrale (F6 c, Palette „docker“)
//
// Listet Docker-, Podman-Container und Kubernetes-Pods des Servers über
// eigene, nur lesende Exec-Sitzungen. Laufende Docker-/Podman-Container
// bekommen Live-Werte (CPU, RAM, Netz, Platte, Kurven), Compose-Projekte
// stehen als eine Zeile mit ihren Diensten darunter. Dazu: Logs mehrerer
// Container in einem Strom (docker_logs.go), Details (docker_detail.go),
// Aufräumen mit Vorschau (docker_prune.go), Compose-Datei bearbeiten
// (docker_edit.go), Ereignisse (dockerwatch.go) und die Proxy-Karte
// (docker_map.go). Was etwas verändert, wird nur eingefügt: erst ⏎ im
// Terminal führt es aus.

type dkMode int

const (
	dmList dkMode = iota
	dmLogs
	dmDetail
	dmPrune
	dmMap
	dmEvents
	dmReview
)

// Sortierung der Liste.
const (
	dkSortName = iota
	dkSortCPU
	dkSortMem
	dkSortNet
	dkSortDisk
	dkSortPIDs
	dkSortCount
)

func dkSortLabel(i int) string {
	return [...]string{i18n.T("Name"), "CPU", "RAM", i18n.T("Netz"), i18n.T("Platte"), "PIDs"}[i]
}

type dockerState struct {
	sid     int
	host    string
	back    screen
	mode    dkMode
	seq     int // gehört eine Antwort noch zu dieser Ansicht?
	res     containers.Result
	projs   []containers.Project
	loaded  bool
	loading bool
	err     string
	listAt  time.Time

	live    map[string]*containers.Live // Key() → Messwerte
	round   int
	stats   map[string]context.CancelFunc // Laufzeit → Messstrom
	statErr string

	sortBy    int
	desc      bool
	totals    bool // Netz/Platte als Summe statt pro Sekunde
	flat      bool // ohne Compose-Gruppen
	collapsed map[string]bool
	marked    map[string]bool
	sel, top  int
	finding   bool
	find      textinput.Model
	query     string

	logs   *dkLogs
	det    *dkDetail
	prune  *dkPrune
	mp     *dkMapView
	ev     *dkEventsView
	review *dkReview
}

type dkRow struct {
	proj int // >= 0: Projektzeile
	ctr  int // >= 0: Container (Index in res.List)
	in   bool
}

type dkListMsg struct {
	seq   int
	quiet bool
	res   containers.Result
	err   error
}

type dkRefreshMsg struct{ seq int }

type dkStatsMsg struct {
	seq     int
	runtime string
	stats   []containers.Stat
	errLine string
	at      time.Time
}

type dkStatsEndMsg struct {
	seq     int
	runtime string
	err     error
}

// dkRun: Skript über die eigene Exec-Sitzung des Tabs (in Tests austauschbar).
var dkRun = func(cl *sshx.Client, ctx context.Context, script string) (string, error) {
	if cl == nil {
		return "", errors.New(i18n.T("Keine Verbindung"))
	}
	return cl.RunScript(ctx, script)
}

// dkStream: lang laufendes Skript, jede Zeile an line (in Tests austauschbar).
var dkStream = func(cl *sshx.Client, ctx context.Context, script string, line func(string)) error {
	if cl == nil {
		return errors.New(i18n.T("Keine Verbindung"))
	}
	return cl.StreamScript(ctx, script, line)
}

func (a *App) containersOK(s *session) bool {
	return s != nil && s.state == stConnected && a.hostServerOK(s)
}

// openContainers: Container-Zentrale für den Tab öffnen.
func (a *App) openContainers(s *session) tea.Cmd {
	if !a.containersOK(s) {
		a.flash(i18n.T("Container gibt es nur auf verbundenen Linux-Servern (SSH)"))
		return nil
	}
	d := &a.dk
	back := a.scr
	if back == scrDocker {
		back = d.back
	}
	if d.sid != s.id {
		a.stopDocker()
		find := newInput("", false)
		find.Placeholder = i18n.T("Name, Image, Projekt")
		*d = dockerState{sid: s.id, collapsed: map[string]bool{}, marked: map[string]bool{}, live: map[string]*containers.Live{}, find: find}
	}
	d.host, d.back, d.mode = s.tabName(), back, dmList
	a.scr = scrDocker
	return a.loadContainers(s, false)
}

func (a *App) loadContainers(s *session, quiet bool) tea.Cmd {
	d := &a.dk
	if d.loading {
		return nil
	}
	d.loading = true
	if !quiet {
		d.err = ""
	}
	seq, cl, run := d.seq, s.client, dkRun
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		out, err := run(cl, ctx, containers.Script)
		return dkListMsg{seq: seq, quiet: quiet, res: containers.Parse(out), err: err}
	}
}

// stopDocker: alle Ströme der Ansicht beenden (Messung, Logs, Karte …).
func (a *App) stopDocker() {
	d := &a.dk
	for rt, c := range d.stats {
		c()
		delete(d.stats, rt)
	}
	if d.logs != nil && d.logs.cancel != nil {
		d.logs.cancel()
	}
	d.logs = nil
	d.seq++
}

// leaveDocker: zurück, woher die Ansicht kam.
func (a *App) leaveDocker() {
	a.stopDocker()
	a.scr = a.dk.back
	if a.scr == scrDocker || a.scr == scrUnlock {
		a.scr = scrTerminal
	}
	a.dk.loading = false
}

func (a *App) dockerMsg(msg tea.Msg) (tea.Cmd, bool) {
	d := &a.dk
	switch m := msg.(type) {
	case dkListMsg:
		if m.seq != d.seq {
			return nil, true
		}
		d.loading = false
		s := a.byID(d.sid)
		if s == nil || a.scr != scrDocker {
			return nil, true
		}
		if m.err != nil && len(m.res.List) == 0 {
			if !m.quiet || !d.loaded {
				d.err = i18n.T("Container: ") + m.err.Error()
			}
			return a.dkScheduleRefresh(), true
		}
		d.err = ""
		d.res, d.projs, d.loaded, d.listAt = m.res, containers.Projects(m.res.List), true, time.Now()
		if len(m.res.List) == 0 {
			switch {
			case len(m.res.Errors) > 0:
				d.err = i18n.T("Keine Container lesbar: ") + strings.Join(m.res.Errors, " · ") + containerHint(m.res.Errors)
			case len(m.res.Runtimes) == 0:
				d.err = i18n.T("Kein docker, podman oder kubectl auf ") + s.tabName()
			}
		}
		a.dkStartStats(s)
		var cmds []tea.Cmd
		if d.mode == dmLogs && d.logs != nil {
			cmds = append(cmds, a.dkLogsFollowProject(s))
		}
		cmds = append(cmds, a.dkScheduleRefresh())
		return tea.Batch(cmds...), true
	case dkRefreshMsg:
		if m.seq != d.seq || a.scr != scrDocker {
			return nil, true
		}
		if s := a.byID(d.sid); s != nil && s.state == stConnected {
			return a.loadContainers(s, true), true
		}
		return nil, true
	case dkStatsMsg:
		if m.seq != d.seq {
			return nil, true
		}
		d.round++
		if m.errLine != "" && len(m.stats) == 0 {
			d.statErr = m.errLine
		} else {
			d.statErr = ""
		}
		for _, st := range m.stats {
			for _, c := range d.res.List {
				if c.Runtime == m.runtime && containers.MatchID(c.ID, st.ID) {
					l := d.live[c.Key()]
					if l == nil {
						l = &containers.Live{}
						d.live[c.Key()] = l
					}
					l.Add(st, m.at, d.round)
				}
			}
		}
		return nil, true
	case dkStatsEndMsg:
		if m.seq != d.seq {
			return nil, true
		}
		delete(d.stats, m.runtime)
		if m.err != nil && !errors.Is(m.err, context.Canceled) {
			d.statErr = m.err.Error()
		}
		return nil, true
	}
	if cmd, ok := a.dkLogsMsg(msg); ok {
		return cmd, true
	}
	if cmd, ok := a.dkOtherMsg(msg); ok {
		return cmd, true
	}
	return nil, false
}

// dkScheduleRefresh: die Liste alle 10 s neu lesen (Zustand, Health, neue
// Container), solange die Ansicht offen ist.
func (a *App) dkScheduleRefresh() tea.Cmd {
	seq := a.dk.seq
	return tea.Tick(10*time.Second, func(time.Time) tea.Msg { return dkRefreshMsg{seq: seq} })
}

// dkStartStats: je Laufzeit mit laufenden Containern einen Messstrom.
func (a *App) dkStartStats(s *session) {
	d := &a.dk
	if d.stats == nil {
		d.stats = map[string]context.CancelFunc{}
	}
	want := map[string]bool{}
	sudo := map[string]bool{}
	for _, c := range d.res.List {
		if c.Runtime != "k8s" && c.Running() {
			want[c.Runtime] = true
			sudo[c.Runtime] = sudo[c.Runtime] || c.Sudo
		}
	}
	for rt := range want {
		if d.stats[rt] != nil {
			continue
		}
		ctx, cancel := context.WithCancel(context.Background())
		d.stats[rt] = cancel
		ev, seq, script, cl, stream := a.events, d.seq, containers.StatsScript(rt, sudo[rt]), s.client, dkStream
		send := func(m tea.Msg) {
			select {
			case ev <- m:
			case <-ctx.Done():
			}
		}
		rt := rt
		safe.Go("ui/docker.go", func() {
			var mu sync.Mutex
			var batch []containers.Stat
			errLine := ""
			err := stream(cl, ctx, script, func(l string) {
				mu.Lock()
				defer mu.Unlock()
				if strings.TrimSpace(l) == "@tick" {
					send(dkStatsMsg{seq: seq, runtime: rt, stats: batch, errLine: errLine, at: time.Now()})
					batch, errLine = nil, ""
					return
				}
				if st, ok := containers.ParseStatLine(l); ok {
					batch = append(batch, st)
				} else if t := strings.TrimSpace(strings.TrimPrefix(l, "S|")); t != "" {
					errLine = t
				}
			})
			if ctx.Err() == nil {
				send(dkStatsEndMsg{seq: seq, runtime: rt, err: err})
			}
		})
	}
}

// rows: was die Liste gerade zeigt (Filter, Gruppen, Sortierung).
func (a *App) dkRows() []dkRow {
	d := &a.dk
	list := d.res.List
	q := strings.ToLower(strings.TrimSpace(d.query))
	match := func(c containers.Container) bool {
		if q == "" {
			return true
		}
		return strings.Contains(strings.ToLower(c.Name+" "+c.Image+" "+c.Project+" "+c.Service+" "+c.Namespace+" "+c.Runtime), q)
	}
	var loose []int
	inProj := map[int]bool{}
	var rows []dkRow
	if !d.flat {
		type pg struct {
			p   int
			mem []int
		}
		var groups []pg
		for pi, p := range d.projs {
			var mem []int
			for _, i := range p.Members {
				inProj[i] = true
				if match(list[i]) || (q != "" && strings.Contains(strings.ToLower(p.Name), q)) {
					mem = append(mem, i)
				}
			}
			if len(mem) > 0 {
				a.dkSortIdx(mem)
				groups = append(groups, pg{pi, mem})
			}
		}
		if d.sortBy != dkSortName {
			sort.SliceStable(groups, func(i, j int) bool {
				x, y := a.dkProjKey(groups[i].mem), a.dkProjKey(groups[j].mem)
				if d.desc {
					return x < y
				}
				return x > y
			})
		} else if d.desc {
			for i, j := 0, len(groups)-1; i < j; i, j = i+1, j-1 {
				groups[i], groups[j] = groups[j], groups[i]
			}
		}
		for _, g := range groups {
			rows = append(rows, dkRow{proj: g.p, ctr: -1})
			if d.collapsed[d.projs[g.p].Runtime+"/"+d.projs[g.p].Name] {
				continue
			}
			for _, i := range g.mem {
				rows = append(rows, dkRow{proj: -1, ctr: i, in: true})
			}
		}
	}
	for i, c := range list {
		if !inProj[i] && match(c) {
			loose = append(loose, i)
		}
	}
	a.dkSortIdx(loose)
	for _, i := range loose {
		rows = append(rows, dkRow{proj: -1, ctr: i})
	}
	return rows
}

// dkKey: Sortierwert eines Containers (größer = weiter oben, außer Name).
func (a *App) dkKey(i int) float64 {
	d := &a.dk
	c := d.res.List[i]
	l := d.live[c.Key()]
	if l == nil || !c.Running() {
		return -1
	}
	switch d.sortBy {
	case dkSortCPU:
		return l.Last.CPU
	case dkSortMem:
		return l.Last.Mem
	case dkSortNet:
		if d.totals {
			return l.Last.NetRX + l.Last.NetTX
		}
		return l.NetRate[0] + l.NetRate[1]
	case dkSortDisk:
		if d.totals {
			return l.Last.BlockR + l.Last.BlockW
		}
		return l.DiskRate[0] + l.DiskRate[1]
	case dkSortPIDs:
		return float64(l.Last.PIDs)
	}
	return 0
}

func (a *App) dkProjKey(mem []int) float64 {
	s := 0.0
	for _, i := range mem {
		s += max(0, a.dkKey(i))
	}
	return s
}

func (a *App) dkSortIdx(idx []int) {
	d := &a.dk
	list := d.res.List
	sort.SliceStable(idx, func(x, y int) bool {
		i, j := idx[x], idx[y]
		if d.sortBy == dkSortName {
			ri, rj := list[i].Running(), list[j].Running()
			if ri != rj {
				return ri
			}
			if d.desc {
				return strings.ToLower(list[i].Name) > strings.ToLower(list[j].Name)
			}
			return strings.ToLower(list[i].Name) < strings.ToLower(list[j].Name)
		}
		if d.desc {
			return a.dkKey(i) < a.dkKey(j)
		}
		return a.dkKey(i) > a.dkKey(j)
	})
}

// dkCurrent: gewählte Zeile.
func (a *App) dkCurrent() (dkRow, bool) {
	rows := a.dkRows()
	if len(rows) == 0 {
		return dkRow{}, false
	}
	a.dk.sel = clamp(a.dk.sel, 0, len(rows)-1)
	return rows[a.dk.sel], true
}

// dkProjectOf: Projekt eines Containers (oder -1).
func (a *App) dkProjectOf(i int) int {
	for pi, p := range a.dk.projs {
		for _, m := range p.Members {
			if m == i {
				return pi
			}
		}
	}
	return -1
}

// dkTargets: markierte Container, sonst die Auswahl (Projekt = alle Dienste).
func (a *App) dkTargets(r dkRow) ([]containers.Container, string) {
	d := &a.dk
	var out []containers.Container
	for _, c := range d.res.List {
		if d.marked[c.Key()] {
			out = append(out, c)
		}
	}
	if len(out) > 0 {
		return out, fmt.Sprintf(i18n.T("%d markierte Container"), len(out))
	}
	if r.proj >= 0 {
		p := d.projs[r.proj]
		for _, i := range p.Members {
			out = append(out, d.res.List[i])
		}
		return out, fmt.Sprintf(i18n.T("Projekt %s"), p.Name)
	}
	if r.ctr >= 0 {
		c := d.res.List[r.ctr]
		return []containers.Container{c}, c.Name
	}
	return nil, ""
}

func (a *App) dockerMove(n int) {
	rows := a.dkRows()
	a.dk.sel = clamp(a.dk.sel+n, 0, max(0, len(rows)-1))
}

func (a *App) updateDocker(msg tea.Msg) tea.Cmd {
	d := &a.dk
	switch d.mode {
	case dmLogs:
		return a.updateDkLogs(msg)
	case dmDetail:
		return a.updateDkDetail(msg)
	case dmPrune:
		return a.updateDkPrune(msg)
	case dmMap:
		return a.updateDkMap(msg)
	case dmEvents:
		return a.updateDkEvents(msg)
	case dmReview:
		return a.updateDkReview(msg)
	}
	if mw, ok := msg.(tea.MouseWheelMsg); ok {
		if mw.Button == tea.MouseWheelUp {
			a.dockerMove(-3)
		} else if mw.Button == tea.MouseWheelDown {
			a.dockerMove(3)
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
		case "enter", "down", "up":
			d.finding = false
			d.find.Blur()
		default:
			var cmd tea.Cmd
			d.find, cmd = d.find.Update(msg)
			d.query, d.sel = d.find.Value(), 0
			return cmd
		}
		return nil
	}
	s := a.byID(d.sid)
	if s == nil || s.state != stConnected {
		if key == "esc" || key == "q" {
			a.leaveDocker()
			return nil
		}
		d.err = i18n.T("Der Tab ist geschlossen")
		return nil
	}
	r, have := a.dkCurrent()
	switch key {
	case "esc", "q":
		if d.query != "" {
			d.query = ""
			d.find.SetValue("")
			return nil
		}
		a.leaveDocker()
		return nil
	case "/":
		d.finding = true
		return d.find.Focus()
	case "up":
		a.dockerMove(-1)
	case "down":
		a.dockerMove(1)
	case "pgup":
		a.dockerMove(-10)
	case "pgdown":
		a.dockerMove(10)
	case "home":
		d.sel = 0
	case "end":
		d.sel = max(0, len(a.dkRows())-1)
	case "ctrl+u":
		return a.loadContainers(s, false)
	case "s":
		d.sortBy = (d.sortBy + 1) % dkSortCount
		a.flash(i18n.T("Sortiert nach ") + dkSortLabel(d.sortBy))
	case "r":
		d.desc = !d.desc
	case "t":
		d.totals = !d.totals
	case "v":
		d.flat, d.sel = !d.flat, 0
	case "left", "right":
		if have {
			p := r.proj
			if p < 0 && r.in {
				p = a.dkProjectOf(r.ctr)
			}
			if p >= 0 {
				k := d.projs[p].Runtime + "/" + d.projs[p].Name
				d.collapsed[k] = key == "left"
				if key == "left" {
					for i, row := range a.dkRows() {
						if row.proj == p {
							d.sel = i
						}
					}
				}
			}
		}
	case "space":
		if have && r.ctr >= 0 {
			k := d.res.List[r.ctr].Key()
			d.marked[k] = !d.marked[k]
			if !d.marked[k] {
				delete(d.marked, k)
			}
			a.dockerMove(1)
		}
	case "enter":
		if !have {
			return nil
		}
		if r.proj >= 0 {
			return a.dkOpenLogs(s, r)
		}
		c := d.res.List[r.ctr]
		a.leaveDocker()
		s.panelFocus = false
		return a.sendCommand(s, c.ExecCmd())
	case "l", "ctrl+l":
		if have {
			return a.dkOpenLogs(s, r)
		}
	case "L":
		if have && r.ctr >= 0 {
			c := d.res.List[r.ctr]
			a.leaveDocker()
			s.panelFocus = false
			a.flash(i18n.T("Logs laufen · Strg+C beendet"))
			return a.sendCommand(s, c.LogsCmd())
		}
	case "k", "ctrl+k":
		if have && r.ctr >= 0 {
			c := d.res.List[r.ctr]
			a.leaveDocker()
			return a.containerLogs(s, c)
		}
	case "d":
		if have && r.ctr >= 0 {
			return a.dkOpenDetail(s, d.res.List[r.ctr])
		}
	case "R", "ctrl+r":
		if !have {
			return nil
		}
		cmd := ""
		if r.proj >= 0 {
			cmd = d.projs[r.proj].RestartCmd()
		} else {
			cmd = d.res.List[r.ctr].RestartCmd()
		}
		a.leaveDocker()
		return a.insertCommand(s, cmd)
	case "o", "ctrl+o":
		if !have {
			return nil
		}
		cmd := ""
		if r.proj >= 0 {
			cmd = d.projs[r.proj].StartStopCmd(d.res.List)
		} else {
			cmd = d.res.List[r.ctr].StartStopCmd()
		}
		if cmd == "" {
			a.flash(i18n.T("Pods startet und stoppt Kubernetes selbst · Strg+R löscht den Pod, der Controller legt ihn neu an"))
			return nil
		}
		a.leaveDocker()
		return a.insertCommand(s, cmd)
	case "u":
		p := a.dkRowProject(r, have)
		if p < 0 {
			a.flash(i18n.T("Aktualisieren gibt es für Compose-Projekte"))
			return nil
		}
		cmd := d.projs[p].UpdateCmd()
		if cmd == "" {
			a.flash(i18n.T("Die Compose-Datei des Projekts ist nicht bekannt (Labels fehlen)"))
			return nil
		}
		a.leaveDocker()
		return a.insertCommand(s, cmd)
	case "e":
		p := a.dkRowProject(r, have)
		if p < 0 {
			a.flash(i18n.T("Bearbeiten gibt es für Compose-Projekte"))
			return nil
		}
		return a.dkEditCompose(s, d.projs[p])
	case "X":
		return a.dkOpenPrune(s)
	case "E":
		return a.dkOpenEvents(s)
	case "M":
		return a.dkOpenMap(s)
	case "K":
		a.stopDocker()
		return a.openKube(s)
	}
	return nil
}

// dkRowProject: Projekt der Zeile (Projektzeile oder Container darin).
func (a *App) dkRowProject(r dkRow, have bool) int {
	if !have {
		return -1
	}
	if r.proj >= 0 {
		return r.proj
	}
	if r.ctr >= 0 {
		return a.dkProjectOf(r.ctr)
	}
	return -1
}

// dkRuntime: Laufzeit für Aufräumen und Karte (docker vor podman).
func (a *App) dkRuntime() (string, bool) {
	rt, sudo := "", false
	for _, c := range a.dk.res.List {
		if c.Runtime == "docker" {
			return "docker", c.Sudo
		}
		if c.Runtime == "podman" && rt == "" {
			rt, sudo = "podman", c.Sudo
		}
	}
	if rt == "" {
		for _, r := range a.dk.res.Runtimes {
			if r == "docker" || r == "podman" {
				return r, false
			}
		}
	}
	return rt, sudo
}

// dkOtherMsg: Antworten der Unteransichten und der Ereignis-Wache.
func (a *App) dkOtherMsg(msg tea.Msg) (tea.Cmd, bool) {
	switch m := msg.(type) {
	case dkDetailMsg:
		return a.dkDetailMsg(m), true
	case dkPruneMsg:
		return a.dkPruneMsg(m), true
	case dkMapMsg:
		return a.dkMapMsg(m), true
	case dkEventsMsg:
		return a.dkEventsMsg(m), true
	case dkCheckMsg:
		return a.dkCheckMsg(m), true
	}
	return a.dkWatchMsg(msg)
}
