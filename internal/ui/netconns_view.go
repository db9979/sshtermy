package ui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/netconns"
)

func (a *App) connsKeys() [][2]string {
	d := &a.nc
	if d.finding {
		return [][2]string{{"⏎", i18n.T("fertig")}, {"Esc", i18n.T("Suche löschen")}}
	}
	if d.mode == ncHealth {
		return [][2]string{{"⏎", i18n.T("Prüfbefehl einfügen")}, {"c", i18n.T("kopieren")}, {"g", i18n.T("Verbindungen")}, {"Esc", i18n.T("zurück")}}
	}
	k := [][2]string{{"⏎", i18n.T("Details")}, {"/", i18n.T("filtern")}, {"a", i18n.T("nach Prozess")}, {"s", i18n.T("sortieren")},
		{"g", i18n.T("Gesundheit")}, {"t", i18n.T("beendete")}, {"m", i18n.T("Mitschnitt")}, {"o", i18n.T("Verbindung öffnen")},
		{"d", i18n.T("Namen")}, {"p", i18n.T("anhalten")}, {"c", i18n.T("kopieren")}}
	if tr := a.ncTracker(); tr != nil && tr.Last.Rustnet {
		k = append(k, [2]string{"R", "rustnet"})
	}
	return append(k, [2]string{"Esc", i18n.T("zurück")})
}

// ncCols: Spaltenbreiten; schmale Fenster lassen Spalten weg.
type ncCols struct {
	proto, state, proc, pid, local, peer, svc, rate, rtt, ctr int
}

func connsColumns(w int, rates bool) ncCols {
	c := ncCols{proto: 4, state: 11, proc: 16, pid: 7, local: 22, peer: 30, svc: 12, rate: 9, rtt: 7, ctr: 14}
	if !rates {
		c.rate, c.rtt = 0, 0
	}
	fixed := func() int {
		n := 2 + c.proto + c.state + c.proc + c.peer + c.svc + 5
		for _, x := range []int{c.pid, c.local, c.ctr, c.rtt} {
			if x > 0 {
				n += x + 1
			}
		}
		if c.rate > 0 {
			n += 2*c.rate + 2
		}
		return n
	}
	for fixed() > w && (c.ctr > 0 || c.rtt > 0 || c.pid > 0 || c.local > 0 || c.svc > 8 || c.peer > 20 || c.rate > 0) {
		switch {
		case c.ctr > 0:
			c.ctr = 0
		case c.rtt > 0:
			c.rtt = 0
		case c.pid > 0:
			c.pid = 0
		case c.local > 0:
			c.local = 0
		case c.svc > 8:
			c.svc = 8
		case c.rate > 0:
			c.rate = 0
		default:
			c.peer = 20
		}
	}
	if extra := w - fixed(); extra > 0 {
		c.peer += min(extra, 24)
		if c.ctr > 0 {
			c.ctr += max(0, min(extra-24, 10))
		}
	}
	return c
}

func (c ncCols) header() string {
	h := "  " + padRight("", c.proto) + " " + padRight(i18n.T("Zustand"), c.state) + " " + padRight(i18n.T("Prozess"), c.proc)
	if c.pid > 0 {
		h += " " + fmt.Sprintf("%*s", c.pid, "PID")
	}
	if c.local > 0 {
		h += " " + padRight(i18n.T("Lokal"), c.local)
	}
	h += " " + padRight(i18n.T("Gegenstelle"), c.peer) + " " + padRight(i18n.T("Dienst"), c.svc)
	if c.rate > 0 {
		h += " " + fmt.Sprintf("%*s", c.rate, "↓/s") + " " + fmt.Sprintf("%*s", c.rate, "↑/s")
	}
	if c.rtt > 0 {
		h += " " + fmt.Sprintf("%*s", c.rtt, "RTT")
	}
	if c.ctr > 0 {
		h += " Container"
	}
	return h
}

func ncStateText(v netconns.View, now time.Time) string {
	if !v.Alive() {
		if l := v.Left(now); l > 0 {
			return fmt.Sprintf("▎%s", fmt.Sprintf(i18n.T("zu · %ds"), int(l.Seconds()+0.5)))
		}
		return i18n.T("beendet")
	}
	return v.State
}

func (a *App) ncRow(v netconns.View, c ncCols, in, sel bool, now time.Time) string {
	st := a.s
	proc := orDefault(v.Proc, "?")
	if in {
		proc = "  " + proc
	}
	peer := v.Peer()
	if v.PeerName != "" {
		peer = v.PeerName + " " + peer
	}
	if peer == "" {
		peer = "—"
	}
	dir := " "
	switch v.Dir {
	case "in":
		dir = "←"
	case "out":
		dir = "→"
	}
	svc := v.Service
	mark := " "
	if v.Clear != "" {
		mark = "▲"
	}
	cells := []string{dir, padRight(v.Proto, c.proto), padRight(trunc(ncStateText(v, now), c.state), c.state), padRight(trunc(proc, c.proc), c.proc)}
	if c.pid > 0 {
		pid := ""
		if v.PID > 0 {
			pid = fmt.Sprint(v.PID)
		}
		cells = append(cells, fmt.Sprintf("%*s", c.pid, pid))
	}
	if c.local > 0 {
		cells = append(cells, padRight(trunc(v.Local(), c.local), c.local))
	}
	cells = append(cells, padRight(truncLeftKeep(peer, c.peer), c.peer), mark+padRight(trunc(svc, c.svc-1), c.svc-1))
	if c.rate > 0 {
		in, out := "", ""
		if v.Alive() && (v.BytesRecv > 0 || v.BytesAcked > 0) {
			in, out = ncRate(v.In), ncRate(v.Out)
		}
		cells = append(cells, fmt.Sprintf("%*s", c.rate, in), fmt.Sprintf("%*s", c.rate, out))
	}
	if c.rtt > 0 {
		rtt := ""
		if v.RTT > 0 {
			rtt = fmt.Sprintf("%.1f", v.RTT)
		}
		cells = append(cells, fmt.Sprintf("%*s", c.rtt, rtt))
	}
	if c.ctr > 0 {
		cells = append(cells, trunc(v.Container, c.ctr))
	}
	plain := " " + strings.Join(cells, " ")
	if sel {
		return st.Selected.Render(plain)
	}
	if !v.Alive() {
		return st.Muted.Render(plain)
	}
	// farbig: Zustand und Klartext hervorheben
	stS := st.Muted
	switch v.State {
	case netconns.StEstab:
		stS = st.OK
	case netconns.StSynSent, netconns.StSynRecv, netconns.StCloseWait:
		stS = st.Warn
	}
	var b strings.Builder
	b.WriteString(" " + st.Muted.Render(cells[0]) + " " + st.Muted.Render(cells[1]) + " " + stS.Render(cells[2]) + " " + st.Text.Render(cells[3]))
	i := 4
	if c.pid > 0 {
		b.WriteString(" " + st.Muted.Render(cells[i]))
		i++
	}
	if c.local > 0 {
		b.WriteString(" " + st.Muted.Render(cells[i]))
		i++
	}
	peerS := st.Text
	if v.PeerName != "" {
		if _, mgr := a.ncName(v.PeerIP); mgr {
			peerS = st.Accent
		}
	}
	b.WriteString(" " + peerS.Render(cells[i]))
	i++
	svcS := st.Muted
	if v.Clear != "" {
		svcS = st.Warn
	}
	b.WriteString(" " + svcS.Render(cells[i]))
	i++
	for ; i < len(cells); i++ {
		b.WriteString(" " + st.Text.Render(cells[i]))
	}
	return b.String()
}

// truncLeftKeep: lange Gegenstellen vorne kürzen, damit der Port sichtbar bleibt.
func truncLeftKeep(s string, n int) string {
	if ansi.StringWidth(s) <= n {
		return s
	}
	return truncLeft(s, n)
}

func (a *App) ncGroupRow(g netconns.Group, sel bool) string {
	st := a.s
	arrow := "▾ "
	if a.nc.collapsed[g.Proc] {
		arrow = "▸ "
	}
	name := orDefault(g.Proc, i18n.T("(unbekannter Prozess)"))
	sum := fmt.Sprintf("TCP %d · UDP %d", g.TCP, g.UDP)
	if g.Listen > 0 {
		sum += fmt.Sprintf(i18n.T(" · %d lauschen"), g.Listen)
	}
	if g.In+g.Out >= 1 {
		sum += " · ↓ " + dkRate(g.In) + "/s ↑ " + dkRate(g.Out) + "/s"
	}
	head := arrow + name + fmt.Sprintf(" (%d)", len(g.Rows))
	if sel {
		return st.Selected.Render(padRight(head, 34) + " " + sum)
	}
	return st.Accent.Render(padRight(head, 34)) + " " + st.Muted.Render(sum)
}

func (a *App) viewConns() string {
	if a.nc.mode == ncHealth {
		return a.viewConnsHealth()
	}
	st := a.s
	d := &a.nc
	w := max(40, a.w-2)
	h := max(8, a.h-4)
	now := time.Now()
	tr := a.ncTracker()
	var b strings.Builder
	head := st.Accent.Render(fmt.Sprintf(i18n.T("Verbindungen auf %s"), d.host))
	if d.loaded && tr != nil {
		var est, lis int
		for _, r := range tr.Rows() {
			if !r.Alive() {
				continue
			}
			switch {
			case r.Listening():
				lis++
			case r.State == netconns.StEstab:
				est++
			}
		}
		head += st.Muted.Render(fmt.Sprintf(i18n.T(" · %d verbunden · %d lauschen"), est, lis))
		switch {
		case tr.Last.Root:
			head += st.Muted.Render(i18n.T(" · alle Prozesse"))
		case tr.Last.Source != "windows":
			head += st.Warn.Render(i18n.T(" · nur eigene Prozesse (ohne sudo)"))
		}
		head += st.Muted.Render(" · " + i18n.T("sortiert nach ") + ncSortLabel(d.sortBy))
		if d.desc {
			head += st.Muted.Render(" ↑")
		}
		if d.paused {
			head += st.Warn.Render(" · ■ " + i18n.T("angehalten"))
		}
		if d.capturing {
			head += st.AI.Render(" · " + spinGlyph(now) + " " + i18n.T("Mitschnitt läuft"))
		}
	}
	b.WriteString(ansi.Truncate(head, w, "…") + "\n")
	var fs []netconns.Finding
	if tr != nil {
		fs = netconns.Health(tr, now)
	}
	switch {
	case d.finding || d.query != "":
		d.find.SetWidth(max(10, w-12))
		line := st.Muted.Render(i18n.T("Filter: ")) + d.find.View()
		if d.filter.Err != "" {
			line += st.Warn.Render("  ▲ " + d.filter.Err)
		}
		b.WriteString(line + "\n")
	case !d.loaded:
		b.WriteString(st.AI.Render(spinGlyph(now)+" "+i18n.T("Lese Verbindungen (nur lesend) …")) + "\n")
	case len(fs) > 0 && fs[0].Level > netconns.Info:
		bad := 0
		for _, f := range fs {
			if f.Level > netconns.Info {
				bad++
			}
		}
		style := st.Warn
		if fs[0].Level == netconns.Bad {
			style = st.Danger
		}
		line := style.Render(trunc(fmt.Sprintf("%s %s", ncLevelMark(fs[0].Level), fs[0].Title), w-30)) +
			st.Muted.Render(fmt.Sprintf(i18n.T(" · g zeigt alle Befunde (%d)"), bad))
		b.WriteString(a.z.Click(line, func(tea.Mouse, bool) tea.Cmd { d.mode = ncHealth; return nil }) + "\n")
	case tr != nil && tr.Last.Rustnet:
		b.WriteString(keyText(st.Muted, trunc(i18n.T("rustnet ist hier installiert: R startet es im Terminal (zeigt mehr, braucht root)."), w)) + "\n")
	default:
		b.WriteString(keyText(st.Muted, trunc(i18n.T("← eingehend · → ausgehend · ▲ unverschlüsselt · Akzentfarbe = Verbindung aus dem Manager (o öffnet sie)"), w)) + "\n")
	}
	if d.err != "" {
		b.WriteString(lipgloss.NewStyle().Width(w).Render(st.Danger.Render("× "+d.err)) + "\n")
	}
	if !d.loaded {
		return b.String()
	}
	lines, gs := a.ncLines()
	if len(lines) == 0 {
		if d.query != "" {
			b.WriteString("\n" + st.Muted.Render(i18n.T("Keine Verbindung passt zum Filter.")) + "\n")
		} else {
			b.WriteString("\n" + st.Muted.Render(i18n.T("Keine Verbindungen.")) + "\n")
		}
		return b.String()
	}
	rates := tr != nil && tr.Last.Source == "ss"
	cols := connsColumns(w, rates)
	gfx.MonoLine(cols.header())
	b.WriteString(st.Muted.Render(ansi.Truncate(cols.header(), w, "…")) + "\n")
	a.ncFollow(lines, gs)
	used := strings.Count(b.String(), "\n")
	room := max(3, h-used-1)
	if d.sel < d.top {
		d.top = d.sel
	}
	if d.sel >= d.top+room {
		d.top = d.sel - room + 1
	}
	d.top = clamp(d.top, 0, max(0, len(lines)-room))
	for i := d.top; i < min(len(lines), d.top+room); i++ {
		l := lines[i]
		var row string
		if l.group >= 0 {
			row = a.ncGroupRow(gs[l.group], i == d.sel)
		} else {
			row = a.ncRow(l.view, cols, l.in, i == d.sel, now)
		}
		row = ansi.Truncate(row, w, "…")
		gfx.MonoLine(ansi.Strip(row))
		key := ncLineKey(l, gs)
		idx := i
		b.WriteString(a.z.Click(row, func(_ tea.Mouse, double bool) tea.Cmd {
			d.sel, d.selKey = idx, key
			if double {
				return a.press(tea.KeyPressMsg{Code: tea.KeyEnter})
			}
			return nil
		}) + "\n")
	}
	if rest := len(lines) - (d.top + room); rest > 0 {
		b.WriteString(st.Muted.Render(fmt.Sprintf(i18n.T("  … %d weitere (↓)"), rest)) + "\n")
	}
	return b.String()
}

func (a *App) viewConnsHealth() string {
	st := a.s
	d := &a.nc
	w := max(40, a.w-2)
	now := time.Now()
	var b strings.Builder
	b.WriteString(st.Accent.Render(fmt.Sprintf(i18n.T("Gesundheit des Netzes auf %s"), d.host)) + "\n")
	b.WriteString(keyText(st.Muted, trunc(i18n.T("Nur aus dem, was das System ohnehin zählt (ohne Paketmitschnitt). Zähler über die letzte Minute."), w)) + "\n\n")
	tr := a.ncTracker()
	if tr == nil {
		return b.String()
	}
	fs := netconns.Health(tr, now)
	if span := tr.Span(); span < 10*time.Second {
		b.WriteString(st.AI.Render(spinGlyph(now)+" "+i18n.T("Sammle Zähler … (Fehler- und Reset-Raten nach etwa 10 Sekunden)")) + "\n\n")
	}
	if len(fs) == 0 {
		b.WriteString(st.OK.Render("● "+i18n.T("Nichts Auffälliges: keine hängenden Verbindungsaufbauten, keine vollen Warteschlangen, keine Fehler auf den Netzwerkkarten.")) + "\n")
		return b.String()
	}
	d.hsel = clamp(d.hsel, 0, len(fs)-1)
	for i, f := range fs {
		style := st.Muted
		switch f.Level {
		case netconns.Bad:
			style = st.Danger
		case netconns.Warn:
			style = st.Warn
		}
		title := ncLevelMark(f.Level) + " " + f.Title
		idx := i
		var line string
		if i == d.hsel {
			line = st.Selected.Render(padRight(trunc(title, w-2), w-2))
		} else {
			line = style.Render(trunc(title, w-2))
		}
		b.WriteString(a.z.Click(line, func(_ tea.Mouse, double bool) tea.Cmd {
			d.hsel = idx
			if double {
				return a.press(tea.KeyPressMsg{Code: tea.KeyEnter})
			}
			return nil
		}) + "\n")
		if i == d.hsel {
			if f.Detail != "" {
				b.WriteString(st.Text.Render(ansi.Wrap("   "+f.Detail, w-2, "")) + "\n")
			}
			if f.Check != "" {
				b.WriteString(keyText(st.Muted, "   "+i18n.T("⏎ fügt ein: ")) + st.Accent.Render(trunc(f.Check, w-20)) + "\n")
			}
		}
	}
	return b.String()
}

func ncRate(v float64) string {
	if v < 1 {
		return "·"
	}
	return humanBytes(int64(v))
}
