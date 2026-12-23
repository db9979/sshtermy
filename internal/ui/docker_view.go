package ui

import (
	"fmt"
	"math"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/containers"
	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/i18n"
)

func (a *App) dockerKeys() [][2]string {
	d := &a.dk
	switch d.mode {
	case dmLogs:
		return a.dkLogsKeys()
	case dmDetail:
		return a.dkDetailKeys()
	case dmPrune:
		return a.dkPruneKeys()
	case dmMap:
		return a.dkMapKeys()
	case dmEvents:
		return a.dkEventsKeys()
	case dmReview:
		return a.dkReviewKeys()
	}
	if d.finding {
		return [][2]string{{"⏎", i18n.T("fertig")}, {"Esc", i18n.T("Suche löschen")}}
	}
	k := [][2]string{{"⏎", i18n.T("Shell / Projekt-Logs")}, {"l", i18n.T("Logs")}, {"d", i18n.T("Details")}, {"X", i18n.T("aufräumen")},
		{"E", i18n.T("Ereignisse")}, {"M", i18n.T("Karte")}, {"s", i18n.T("sortieren")}, {"␣", i18n.T("markieren")}, {"R", i18n.T("Neustart")},
		{"u", i18n.T("Update")}, {"e", i18n.T("Compose bearbeiten")}, {"/", i18n.T("suchen")}}
	if containsStr(d.res.Runtimes, "kubectl") || containsStr(d.res.Runtimes, "k8s") {
		k = append(k, [2]string{"K", "Kubernetes"})
	}
	return append(k, [2]string{"Esc", i18n.T("zurück")})
}

func (a *App) viewDocker() string {
	switch a.dk.mode {
	case dmLogs:
		return a.viewDkLogs()
	case dmDetail:
		return a.viewDkDetail()
	case dmPrune:
		return a.viewDkPrune()
	case dmMap:
		return a.viewDkMap()
	case dmEvents:
		return a.viewDkEvents()
	case dmReview:
		return a.viewDkReview()
	}
	return a.viewDkList()
}

// dkCols: Spaltenbreiten der Liste; schmale Fenster lassen Spalten weg.
type dkCols struct {
	name, status, bar, net, disk, pids, image int
}

func dockerColumns(w int) dkCols {
	c := dkCols{name: 26, status: 24, bar: 8, net: 17, disk: 17, pids: 5}
	fixed := func() int {
		n := 2 + c.name + 1 + c.status + 1 + 2*(c.bar+8) + 2
		if c.net > 0 {
			n += c.net + 1
		}
		if c.disk > 0 {
			n += c.disk + 1
		}
		if c.pids > 0 {
			n += c.pids + 1
		}
		return n
	}
	for fixed() > w && (c.disk > 0 || c.pids > 0 || c.net > 0 || c.status > 12 || c.bar > 4) {
		switch {
		case c.disk > 0:
			c.disk = 0
		case c.pids > 0:
			c.pids = 0
		case c.net > 0:
			c.net = 0
		case c.status > 12:
			c.status = 12
		default:
			c.bar = 4
		}
	}
	c.image = max(0, w-fixed()-1)
	if c.image > 40 {
		c.name += min(10, c.image-40)
		c.image = w - fixed() - 1
	}
	return c
}

func (c dkCols) header(totals bool) string {
	net, disk := i18n.T("Netz ↓/↑ /s"), i18n.T("Platte r/w /s")
	if totals {
		net, disk = i18n.T("Netz ↓/↑ ges."), i18n.T("Platte r/w ges.")
	}
	h := "  " + padRight(i18n.T("Name"), c.name) + " " + padRight(i18n.T("Zustand"), c.status) + " " +
		padRight("CPU", c.bar+8) + " " + padRight("RAM", c.bar+8)
	if c.net > 0 {
		h += " " + padRight(net, c.net)
	}
	if c.disk > 0 {
		h += " " + padRight(disk, c.disk)
	}
	if c.pids > 0 {
		h += " " + fmt.Sprintf("%*s", c.pids, "PIDs")
	}
	if c.image > 6 {
		h += "  " + i18n.T("Image")
	}
	return h
}

// dkBarColor: grün, ab 60 % gelb, ab 85 % rot.
func (a *App) dkBarColor(f float64) lipgloss.Style {
	switch {
	case f >= 0.85:
		return a.s.Danger
	case f >= 0.6:
		return a.s.Warn
	}
	return a.s.OK
}

func (a *App) dkBar(f float64, w int, label string) string {
	st := a.s
	f = math.Max(0, math.Min(1, f))
	col := a.dkBarColor(f).GetForeground()
	return smoothBar(f, w, col, st.T.Surface2) + " " + a.dkBarColor(f).Render(fmt.Sprintf("%7s", label))
}

func dkRate(v float64) string {
	if v < 1 {
		return "0"
	}
	return humanBytes(int64(v))
}

func (a *App) dkHealthDot(c containers.Container) string {
	st := a.s
	if !c.Running() {
		return st.Muted.Render("○")
	}
	switch c.Health() {
	case "unhealthy":
		return st.Danger.Render("●")
	case "starting":
		return st.Warn.Render("●")
	}
	return st.OK.Render("●")
}

func (a *App) dkContainerRow(c containers.Container, cols dkCols, in, sel bool) string {
	st := a.s
	d := &a.dk
	mark := " "
	if d.marked[c.Key()] {
		mark = "✓"
	}
	name := c.Name
	if in {
		name = "  " + orDefault(c.Service, c.Name)
	}
	if c.Runtime == "k8s" {
		name = c.Namespace + "/" + c.Name
	}
	state := c.Status
	if c.Runtime != "docker" {
		state += " · " + c.Runtime
	}
	l := d.live[c.Key()]
	stale := l == nil || !c.Running() || d.round-l.Seen > 2
	var cpu, mem, net, disk, pids string
	if stale {
		dash := st.Muted.Render(padRight("  —", cols.bar+8))
		cpu, mem = dash, dash
		net, disk, pids = st.Muted.Render(padRight("  —", cols.net)), st.Muted.Render(padRight("  —", cols.disk)), st.Muted.Render(fmt.Sprintf("%*s", cols.pids, "—"))
	} else {
		cpu = a.dkBar(l.Last.CPU/100, cols.bar, fmt.Sprintf("%.1f%%", l.Last.CPU))
		memF := l.Last.MemPct / 100
		mem = a.dkBar(memF, cols.bar, humanBytes(int64(l.Last.Mem)))
		rx, tx, r, w := l.NetRate[0], l.NetRate[1], l.DiskRate[0], l.DiskRate[1]
		if d.totals {
			rx, tx, r, w = l.Last.NetRX, l.Last.NetTX, l.Last.BlockR, l.Last.BlockW
		}
		net = st.Text.Render(padRight(dkRate(rx)+" / "+dkRate(tx), cols.net))
		disk = st.Text.Render(padRight(dkRate(r)+" / "+dkRate(w), cols.disk))
		pids = st.Text.Render(fmt.Sprintf("%*d", cols.pids, l.Last.PIDs))
	}
	nameS := st.Text
	if d.marked[c.Key()] {
		nameS = st.Accent
	}
	stateS := st.Muted
	switch {
	case c.Health() == "unhealthy":
		stateS = st.Danger
	case !c.Running() && strings.Contains(c.Status, "Exited (") && !strings.Contains(c.Status, "Exited (0)"):
		stateS = st.Warn
	}
	if sel {
		plain := mark + ansi.Strip(a.dkHealthDot(c)) + " " + padRight(trunc(name, cols.name-2), cols.name-2) + "  " + padRight(trunc(state, cols.status), cols.status)
		return st.Selected.Render(plain) + " " + cpu + " " + mem + a.dkTail(cols, net, disk, pids, c.Image)
	}
	return st.Accent.Render(mark) + a.dkHealthDot(c) + " " + nameS.Render(padRight(trunc(name, cols.name-2), cols.name-2)) + "  " +
		stateS.Render(padRight(trunc(state, cols.status), cols.status)) + " " + cpu + " " + mem + a.dkTail(cols, net, disk, pids, c.Image)
}

func (a *App) dkTail(cols dkCols, net, disk, pids, image string) string {
	out := ""
	if cols.net > 0 {
		out += " " + net
	}
	if cols.disk > 0 {
		out += " " + disk
	}
	if cols.pids > 0 {
		out += " " + pids
	}
	if cols.image > 6 {
		out += "  " + a.s.Muted.Render(trunc(image, cols.image))
	}
	return out
}

func (a *App) dkProjectRow(pi int, cols dkCols, sel bool) string {
	st := a.s
	d := &a.dk
	p := d.projs[pi]
	run, tot, bad := p.Counts(d.res.List)
	arrow := "▾ "
	if d.collapsed[p.Runtime+"/"+p.Name] {
		arrow = "▸ "
	}
	sum := fmt.Sprintf(i18n.T("%d/%d läuft"), run, tot)
	if bad > 0 {
		sum += fmt.Sprintf(i18n.T(" · %d ungesund"), bad)
	}
	var cpu, mem, rx, tx float64
	measured := false
	for _, i := range p.Members {
		if l := d.live[d.res.List[i].Key()]; l != nil && d.res.List[i].Running() && d.round-l.Seen <= 2 {
			measured = true
			cpu += l.Last.CPU
			mem += l.Last.Mem
			if d.totals {
				rx, tx = rx+l.Last.NetRX, tx+l.Last.NetTX
			} else {
				rx, tx = rx+l.NetRate[0], tx+l.NetRate[1]
			}
		}
	}
	vals := ""
	if measured {
		vals = fmt.Sprintf("CPU %.1f%% · RAM %s", cpu, humanBytes(int64(mem)))
		if cols.net > 0 {
			vals += " · " + i18n.T("Netz ") + dkRate(rx) + " / " + dkRate(tx)
		}
	}
	head := arrow + p.Name
	nw := cols.name + 1
	plain := padRight(trunc(head, nw), nw) + " " + padRight(trunc(sum, cols.status), cols.status) + " " + vals
	if sel {
		return st.Selected.Render(plain)
	}
	sumS := st.OK
	switch {
	case bad > 0:
		sumS = st.Danger
	case run < tot:
		sumS = st.Warn
	}
	if run == 0 {
		sumS = st.Muted
	}
	return st.Accent.Render(padRight(trunc(head, nw), nw)) + " " + sumS.Render(padRight(trunc(sum, cols.status), cols.status)) + " " + st.Muted.Render(vals)
}

// dkGraphs: CPU- und RAM-Kurve des gewählten Containers (zwei Minuten).
func (a *App) dkGraphs(c containers.Container, w int) []string {
	st := a.s
	d := &a.dk
	l := d.live[c.Key()]
	if l == nil || len(l.CPUHist) == 0 || !c.Running() {
		return nil
	}
	half := max(20, (w-4)/2)
	gw := half - 2
	cpuMax := math.Max(100, containers.Peak(l.CPUHist))
	norm := func(h []float64, top float64) []float64 {
		out := make([]float64, len(h))
		for i, v := range h {
			out[i] = v / top
		}
		return out
	}
	cv, mv := norm(l.CPUHist, cpuMax), norm(l.MemHist, 100)
	cg, mg := brailleGraph(cv, gw, 2), brailleGraph(mv, gw, 2)
	noteChart(cg, cv, gw, st.T.AI, st.T.AI)
	noteChart(mg, mv, gw, st.T.Accent, st.T.Accent)
	cpuT := fmt.Sprintf(i18n.T("CPU · Schnitt %.1f%% · Spitze %.1f%%"), containers.Avg(l.CPUHist), containers.Peak(l.CPUHist))
	memT := fmt.Sprintf(i18n.T("RAM · Schnitt %.0f%% · Spitze %.0f%% von %s"), containers.Avg(l.MemHist), containers.Peak(l.MemHist), humanBytes(int64(l.Last.MemLimit)))
	out := []string{st.Muted.Render(padRight(trunc(cpuT, half), half)) + "  " + st.Muted.Render(trunc(memT, half))}
	for i := range cg {
		out = append(out, st.AI.Render(padRight(cg[i], half))+"  "+st.Accent.Render(mg[i]))
	}
	return out
}

func (a *App) viewDkList() string {
	st := a.s
	d := &a.dk
	w := max(40, a.w-2)
	h := max(8, a.h-4)
	var b strings.Builder
	title := fmt.Sprintf(i18n.T("Container auf %s"), d.host)
	run, tot := 0, len(d.res.List)
	for _, c := range d.res.List {
		if c.Running() {
			run++
		}
	}
	head := st.Accent.Render(title)
	if d.loaded {
		head += st.Muted.Render(fmt.Sprintf(i18n.T(" · %d von %d laufen"), run, tot))
		if len(d.projs) > 0 {
			head += st.Muted.Render(" · " + plural(len(d.projs), i18n.T("Projekt"), i18n.T("Projekte")))
		}
		head += st.Muted.Render(" · " + i18n.T("sortiert nach ") + dkSortLabel(d.sortBy))
		if d.desc {
			head += st.Muted.Render(" ↑")
		}
	}
	b.WriteString(ansi.Truncate(head, w, "…") + "\n")
	switch {
	case d.finding || d.query != "":
		d.find.SetWidth(max(10, w-12))
		b.WriteString(st.Muted.Render(i18n.T("Suche: ")) + d.find.View() + "\n")
	case d.loading && !d.loaded:
		b.WriteString(st.AI.Render(spinGlyph(time.Now())+" "+i18n.T("Suche Container (docker, podman, kubectl) …")) + "\n")
	case len(d.res.Errors) > 0:
		b.WriteString(st.Warn.Render(trunc("▲ "+strings.Join(d.res.Errors, " · ")+containerHint(d.res.Errors), w)) + "\n")
	case d.statErr != "":
		b.WriteString(st.Warn.Render(trunc("▲ "+i18n.T("Live-Werte: ")+d.statErr, w)) + "\n")
	default:
		b.WriteString(keyText(st.Muted, trunc(i18n.T("● läuft · ○ gestoppt · Farbe des Punkts = Health. Was etwas ändert, wird nur eingefügt: ⏎ im Terminal führt es aus."), w)) + "\n")
	}
	if d.err != "" {
		b.WriteString(lipgloss.NewStyle().Width(w).Render(st.Danger.Render("× "+d.err)) + "\n")
	}
	if !d.loaded {
		return b.String()
	}
	rows := a.dkRows()
	if len(rows) == 0 {
		if d.query != "" {
			b.WriteString("\n" + st.Muted.Render(i18n.T("Kein Container passt zur Suche.")) + "\n")
		} else if d.err == "" {
			b.WriteString("\n" + st.Muted.Render(i18n.T("Keine Container auf ")+d.host) + "\n")
		}
		return b.String()
	}
	cols := dockerColumns(w)
	gfx.MonoLine(cols.header(d.totals)) // Tabelle einheitlich in Festbreitenschrift
	b.WriteString(st.Muted.Render(cols.header(d.totals)) + "\n")
	d.sel = clamp(d.sel, 0, len(rows)-1)
	var graphs []string
	if r := rows[d.sel]; r.ctr >= 0 {
		graphs = a.dkGraphs(d.res.List[r.ctr], w)
	}
	used := strings.Count(b.String(), "\n")
	room := max(3, h-used-1-len(graphs))
	if d.sel < d.top {
		d.top = d.sel
	}
	if d.sel >= d.top+room {
		d.top = d.sel - room + 1
	}
	d.top = clamp(d.top, 0, max(0, len(rows)-room))
	for i := d.top; i < min(len(rows), d.top+room); i++ {
		i := i
		r := rows[i]
		var line string
		if r.proj >= 0 {
			line = a.dkProjectRow(r.proj, cols, i == d.sel)
		} else {
			line = a.dkContainerRow(d.res.List[r.ctr], cols, r.in, i == d.sel)
		}
		line = ansi.Truncate(line, w, "…")
		gfx.MonoLine(ansi.Strip(line))
		b.WriteString(a.z.Click(line, func(_ tea.Mouse, double bool) tea.Cmd {
			d.sel = i
			if double {
				return a.press(tea.KeyPressMsg{Code: tea.KeyEnter})
			}
			return nil
		}) + "\n")
	}
	if rest := len(rows) - (d.top + room); rest > 0 {
		b.WriteString(st.Muted.Render(fmt.Sprintf(i18n.T("  … %d weitere (↓)"), rest)) + "\n")
	}
	if len(graphs) > 0 {
		b.WriteString(strings.Join(graphs, "\n"))
	}
	return b.String()
}
