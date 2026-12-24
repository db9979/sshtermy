package ui

// F6 als Dashboard: Solange die Host-Übersicht eines Linux-Servers offen ist,
// läuft ein kleines, nur lesendes Skript (hostinfo.LiveScript) in einer
// eigenen Exec-Sitzung und liefert alle zwei Sekunden CPU, RAM, Netz und
// Platte. Daraus werden Braille-Graphen (graph.go) über 5 Minuten oder eine
// Stunde. Panel zu = Skript beendet; der Verlauf bleibt bis zum Trennen.
// Netzwerkgeräte nie (Exec-Kanäle trennen dort die Verbindung).

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/hostinfo"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/safe"
)

const (
	liveFineMax   = 300 // 10 min, alle 2 s
	liveCoarseN   = 12  // 12 × 2 s = 24 s je Punkt in der Stundenansicht
	liveCoarseMax = 150 // 1 h
)

type liveState struct {
	cancel context.CancelFunc
	seq    int
	fine   []hostinfo.LivePoint
	coarse []hostinfo.LivePoint
	acc    []hostinfo.LivePoint
	hour   bool   // Zeitraum 1 h statt 5 min
	wide   bool   // ganze Breite statt Seitenpanel
	off    bool   // Gegenstelle ohne /proc
	err    string // letzter Abbruch
	failAt time.Time
}

func (l *liveState) stop() {
	if l.cancel != nil {
		l.cancel()
		l.cancel = nil
	}
}

type liveEvent struct {
	p      hostinfo.LivePoint
	noLive bool
	err    error
	done   bool
}

// liveWant: soll für diese Sitzung gerade gemessen werden?
func (a *App) liveWant(s *session) bool {
	return s.panel == panelHost && a.scr == scrTerminal && s.state == stConnected && a.hostServerOK(s) &&
		!s.host.live.off && a.lock == nil && !a.blurred
}

// liveTick (jede Sekunde): Messung starten oder beenden.
func (a *App) liveTick(s *session) tea.Cmd {
	l := &s.host.live
	if !a.liveWant(s) {
		l.stop()
		return nil
	}
	if l.cancel != nil || time.Since(l.failAt) < 30*time.Second {
		return nil
	}
	return a.liveStart(s)
}

func (a *App) liveStart(s *session) tea.Cmd {
	l := &s.host.live
	l.stop()
	l.seq++
	ctx, cancel := context.WithCancel(context.Background())
	l.cancel = cancel
	ch := make(chan liveEvent, 8)
	cl := s.client
	go func() {
		defer safe.Recover("ui/hostlive.go")
		defer close(ch)
		var p hostinfo.LiveParser
		var prev *hostinfo.LiveSample
		err := cl.StreamScript(ctx, hostinfo.LiveScript, func(line string) {
			smp, ok := p.Line(line)
			if p.NoLive {
				select {
				case ch <- liveEvent{noLive: true}:
				default:
				}
				return
			}
			if !ok {
				return
			}
			if prev != nil {
				if pt, ok := hostinfo.Rates(*prev, smp); ok {
					select {
					case ch <- liveEvent{p: pt}:
					default: // Oberfläche hängt hinterher: Punkt auslassen
					}
				}
			}
			prev = &smp
		})
		if ctx.Err() == nil {
			ch <- liveEvent{err: err, done: true}
		}
	}()
	return liveWait(s.id, l.seq, ch)
}

func liveWait(sid, seq int, ch <-chan liveEvent) tea.Cmd {
	return func() tea.Msg {
		ev, ok := <-ch
		if !ok {
			return nil
		}
		return liveEventMsg{sid: sid, seq: seq, ev: ev, ch: ch}
	}
}

type liveEventMsg struct {
	sid, seq int
	ev       liveEvent
	ch       <-chan liveEvent
}

func (a *App) liveMsg(m liveEventMsg) tea.Cmd {
	s := a.byID(m.sid)
	if s == nil || m.seq != s.host.live.seq {
		return nil
	}
	l := &s.host.live
	switch {
	case m.ev.noLive:
		l.off = true
		l.stop()
		return nil
	case m.ev.done:
		l.cancel = nil
		l.failAt = time.Now()
		if m.ev.err != nil {
			l.err = m.ev.err.Error()
		}
		return nil
	}
	l.err = ""
	l.add(m.ev.p)
	return liveWait(m.sid, m.seq, m.ch)
}

func (l *liveState) add(p hostinfo.LivePoint) {
	l.fine = append(l.fine, p)
	if len(l.fine) > liveFineMax {
		l.fine = l.fine[len(l.fine)-liveFineMax:]
	}
	l.acc = append(l.acc, p)
	if len(l.acc) >= liveCoarseN {
		var avg hostinfo.LivePoint
		for _, x := range l.acc {
			avg.CPU += x.CPU
			avg.Mem += x.Mem
			avg.Net += x.Net
			avg.NetRx += x.NetRx
			avg.NetTx += x.NetTx
			avg.Disk += x.Disk
		}
		n := float64(len(l.acc))
		avg.CPU, avg.Mem, avg.Net, avg.NetRx, avg.NetTx, avg.Disk = avg.CPU/n, avg.Mem/n, avg.Net/n, avg.NetRx/n, avg.NetTx/n, avg.Disk/n
		avg.At, avg.HasDisk = p.At, p.HasDisk
		l.coarse = append(l.coarse, avg)
		if len(l.coarse) > liveCoarseMax {
			l.coarse = l.coarse[len(l.coarse)-liveCoarseMax:]
		}
		l.acc = l.acc[:0]
	}
}

// points: Punkte des gewählten Zeitraums.
func (l *liveState) points() ([]hostinfo.LivePoint, time.Duration) {
	if l.hour {
		return l.coarse, liveCoarseN * hostinfo.LiveEvery
	}
	if len(l.fine) > 150 {
		return l.fine[len(l.fine)-150:], hostinfo.LiveEvery
	}
	return l.fine, hostinfo.LiveEvery
}

// hasLive: gibt es schon Graphen?
func (l *liveState) hasLive() bool { return len(l.fine) >= 2 }

// viewLive: Graphen für CPU, RAM, Netz und Platte. Schmal untereinander,
// breit (z) im Raster 2 × 2 mit den Prozessen darunter.
func (a *App) viewLive(b *strings.Builder, s *session, w int) {
	st := a.s
	l := &s.host.live
	if l.off {
		return
	}
	pts, step := l.points()
	if len(pts) < 2 {
		if l.cancel != nil {
			b.WriteString(st.Muted.Render(spinGlyph(time.Now())+" "+i18n.T("Live-Graphen starten …")) + "\n")
		} else if l.hour && len(l.fine) >= 2 {
			b.WriteString(keyText(st.Muted, i18n.T("1 h: der erste Punkt kommt nach 24 s · t = 5 min")) + "\n")
		}
		return
	}
	lim := a.monLimits()
	cur := pts[len(pts)-1]
	get := func(f func(hostinfo.LivePoint) float64) []float64 {
		out := make([]float64, len(pts))
		for i, p := range pts {
			out[i] = f(p)
		}
		return out
	}
	cpu := get(func(p hostinfo.LivePoint) float64 { return p.CPU })
	mem := get(func(p hostinfo.LivePoint) float64 { return p.Mem })
	net := get(func(p hostinfo.LivePoint) float64 { return p.Net })
	dsk := get(func(p hostinfo.LivePoint) float64 { return p.Disk })
	type graph struct {
		name, val string
		vals      []float64
		warn      bool
		short     string // kürzerer Wert, wenn val nicht in die Kante passt
		pct       bool   // Anteil 0 … 1: Skala zoomt bei kleinen Werten (zoomPct)
	}
	gs := []graph{
		{"CPU", fmt.Sprintf("%d %%", int(cur.CPU*100+0.5)), cpu, lim.CPU > 0 && cur.CPU*100 >= float64(lim.CPU), "", true},
		{"RAM", fmt.Sprintf("%d %%", int(cur.Mem*100+0.5)), mem, lim.RAM > 0 && cur.Mem*100 >= float64(lim.RAM), "", true},
		{i18n.T("Netz"), "↓ " + hostinfo.Rate(cur.NetRx) + "  ↑ " + hostinfo.Rate(cur.NetTx), scaleTo(net, 64<<10), false, "↕ " + strings.ReplaceAll(hostinfo.Rate(cur.Net), " ", ""), false},
	}
	if cur.HasDisk {
		gs = append(gs, graph{i18n.T("Platte"), hostinfo.Rate(cur.Disk), scaleTo(dsk, 1<<20), false, strings.ReplaceAll(hostinfo.Rate(cur.Disk), " ", ""), false})
	}
	// Kacheln: zwei nebeneinander (ab 40 Spalten), Titel und Wert in der
	// oberen Kante, Zeitachse in der unteren. Eine Farblogik für alle:
	// Akzent → KI, über der Warnschwelle Gelb → Rot.
	per, rows := 1, 2
	if w >= 40 {
		per = 2
	}
	if l.wide && w >= 70 {
		rows = 4
	}
	tileW := func(i int) int {
		if per == 1 {
			return w
		}
		if i%2 == 0 {
			return (w - 1) / 2
		}
		return w - 1 - (w-1)/2
	}
	tile := func(i int, g graph) string {
		tw := tileW(i)
		gw := max(4, tw-4)
		span := time.Duration(min(len(pts), 2*gw)) * step
		lo, hi := st.T.Accent, st.T.AI
		val := st.Text.Bold(true).Render(g.val)
		if g.warn {
			lo, hi = st.T.Warn, st.T.Danger
			val = st.Warn.Bold(true).Render("▲ " + g.val)
		}
		vals, scale := g.vals, ""
		if g.pct {
			vals, scale = zoomPct(g.vals)
		}
		foot := st.Muted.Render("−" + fmtSpan(span))
		right := st.Muted.Render(i18n.T("jetzt"))
		if scale != "" {
			right = st.Muted.Render(scale) + st.Muted.Render(" · ") + right
		}
		fw := gw // Zeitachse unter der Kurve, so breit wie sie
		gap := fw - lipgloss.Width(foot) - lipgloss.Width(right)
		if gap < 1 && scale != "" { // eng: Skala statt Zeitspanne links
			foot, right = st.Muted.Render(scale), st.Muted.Render(i18n.T("jetzt"))
			gap = fw - lipgloss.Width(foot) - lipgloss.Width(right)
		}
		if gap >= 1 {
			foot += strings.Repeat(" ", gap) + right
		}
		if g.short != "" && lipgloss.Width(g.val)+lipgloss.Width(g.name)+9 > tw { // passt nicht in die Kante
			val = st.Text.Bold(true).Render(g.short)
		}
		// Zeitachse als letzte Zeile in der Karte, nicht in der Kante: das
		// eigene Fenster erkennt nur Rahmen mit freier unterer Kante als Karte
		return a.card(g.name, val, graphBlock(vals, gw, rows, lo, hi)+"\n"+foot, "", tw, g.warn)
	}
	for i := 0; i < len(gs); i += per {
		var row []string
		for j := i; j < min(len(gs), i+per); j++ {
			row = append(row, tile(j, gs[j]))
		}
		b.WriteString(cardsRow(row...) + "\n")
	}
	if !l.wide || w < 70 {
		return // Top-Prozesse nur in der großen Ansicht (z)
	}
	b.WriteString("\n")
	if len(cur.TopProcs) > 0 {
		b.WriteString(a.sectionHead(i18n.T("Top-Prozesse"), a.sectionCount(i18n.T("Anteil an der ganzen Maschine")), w, nil) + "\n")
		for _, p := range cur.TopProcs {
			bw := 20
			b.WriteString(st.Text.Render(fmt.Sprintf("%-18s ", trunc(p.Name, 18))) +
				smoothBar(p.Pct, bw, mixColor(st.T.Accent, st.T.AI, p.Pct), st.T.Surface2) +
				st.Muted.Render(fmt.Sprintf(" %5.1f %%", p.Pct*100)) + "\n")
		}
		b.WriteString("\n")
	}
}

// fmtSpan: 2 min, 40 s, 1 h.
func fmtSpan(d time.Duration) string {
	switch {
	case d >= time.Hour:
		return fmt.Sprintf("%d h", int(d.Hours()+0.5))
	case d >= 2*time.Minute:
		return fmt.Sprintf("%d min", int(d.Minutes()+0.5))
	}
	return fmt.Sprintf("%d s", int(d.Seconds()))
}

// zoomPct: Anteile (0 … 1) mit kleinen Werten würden als flacher Strich am
// Boden kleben (RAM 6 %). Dann geht die Skala nur bis zur nächsten
// Viertelstufe über dem Höchstwert; scale nennt sie („bis 25 %“), "" =
// volle Skala.
func zoomPct(vals []float64) ([]float64, string) {
	hi := 0.0
	for _, v := range vals {
		hi = max(hi, v)
	}
	top := 1.0
	for _, t := range []float64{0.1, 0.25, 0.5} {
		if hi*1.15 <= t {
			top = t
			break
		}
	}
	if top >= 1 {
		return vals, ""
	}
	out := make([]float64, len(vals))
	for i, v := range vals {
		out[i] = v / top
	}
	return out, fmt.Sprintf(i18n.T("bis %d %%"), int(top*100+0.5))
}
