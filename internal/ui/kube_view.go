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
	"github.com/db9979/sshtermy/internal/kube"
)

func (a *App) kubeKeys() [][2]string {
	d := &a.kb
	if d.finding {
		return [][2]string{{"⏎", i18n.T("fertig")}, {"Esc", i18n.T("Suche löschen")}}
	}
	var k [][2]string
	switch d.tab {
	case kbWorkloads:
		k = [][2]string{{"⏎", "Pods"}, {"l", i18n.T("Logs")}, {"d", i18n.T("beschreiben")}, {"s", i18n.T("skalieren")}, {"R", i18n.T("Neustart")},
			{"U", i18n.T("zurückrollen")}, {"w", i18n.T("Rollout verfolgen")}, {"e", i18n.T("bearbeiten")}}
	case kbPods:
		k = [][2]string{{"⏎", "Shell"}, {"l", i18n.T("Logs")}, {"d", i18n.T("beschreiben")}, {"k", i18n.T("KI fragen")}, {"R", i18n.T("löschen")},
			{"p", i18n.T("Port weiterleiten")}, {"e", i18n.T("bearbeiten")}}
	case kbServices:
		k = [][2]string{{"⏎", i18n.T("Port weiterleiten")}, {"d", i18n.T("beschreiben")}, {"e", i18n.T("bearbeiten")}}
	case kbNodes:
		k = [][2]string{{"⏎", "Pods"}, {"d", i18n.T("beschreiben")}, {"o", i18n.T("sperren/freigeben")}, {"D", i18n.T("leeren")}}
	case kbEvents:
		k = [][2]string{{"⏎", i18n.T("zum Objekt")}, {"d", i18n.T("beschreiben")}}
	}
	return append(k, [2]string{"Tab", i18n.T("Reiter")}, [2]string{"n", "Namespace"}, [2]string{"c", i18n.T("Kontext")},
		[2]string{"f", i18n.T("nur Probleme")}, [2]string{"/", i18n.T("suchen")}, [2]string{"Esc", i18n.T("zurück")})
}

// kbTabsRow: Reiterleiste mit Anzahl, klickbar.
func (a *App) kbTabsRow() string {
	st := a.s
	d := &a.kb
	pods, nodes, wls := d.cl.Problems()
	n := [kbTabCount]int{len(d.cl.Workloads), len(d.cl.Pods), len(d.cl.Services), len(d.cl.Nodes), len(d.cl.Events)}
	bad := [kbTabCount]int{wls, pods, 0, nodes, 0}
	var parts []string
	for t := 0; t < kbTabCount; t++ {
		lbl := fmt.Sprintf(" %d %s %d ", t+1, kbTabName(t), n[t])
		if bad[t] > 0 {
			lbl = fmt.Sprintf(" %d %s %d · %d ▲ ", t+1, kbTabName(t), n[t], bad[t])
		}
		var r string
		if t == d.tab {
			r = lipgloss.NewStyle().Background(st.T.Accent).Foreground(inkOn(st.T, st.T.Accent)).Bold(true).Render(lbl)
		} else if bad[t] > 0 || (t == kbEvents && n[t] > 0) {
			r = lipgloss.NewStyle().Background(st.T.Surface2).Foreground(st.T.Warn).Render(lbl)
		} else {
			r = lipgloss.NewStyle().Background(st.T.Surface2).Foreground(st.T.Muted).Render(lbl)
		}
		t := t
		parts = append(parts, a.z.Click(r, func(tea.Mouse, bool) tea.Cmd {
			a.kbSetTab(t)
			return nil
		}))
	}
	return strings.Join(parts, " ")
}

func (a *App) viewKube() string {
	st := a.s
	d := &a.kb
	w := max(40, a.w-2)
	h := max(8, a.h-4)
	var b strings.Builder
	head := st.Accent.Render(fmt.Sprintf(i18n.T("Kubernetes auf %s"), d.host))
	if d.loaded && !d.cl.None {
		ctx := d.ctx
		if ctx == "" {
			ctx = d.cl.Context
		}
		if ctx != "" {
			head += st.Muted.Render(i18n.T(" · Kontext ")) + st.Text.Render(ctx)
		}
		ns := i18n.T("alle Namespaces")
		if d.cl.Scope != "" {
			ns = d.cl.Scope
		} else if d.ns != "" {
			ns = d.ns
		}
		head += st.Muted.Render(" · ") + st.Text.Render(ns)
		ready := 0
		for _, n := range d.cl.Nodes {
			if n.Ready {
				ready++
			}
		}
		if len(d.cl.Nodes) > 0 {
			head += st.Muted.Render(fmt.Sprintf(i18n.T(" · %d/%d Knoten bereit"), ready, len(d.cl.Nodes)))
		}
		if strings.Contains(d.cl.Tool, "sudo") || strings.Contains(d.cl.Tool, " kubectl") {
			head += st.Muted.Render(" · " + d.cl.Tool)
		}
		if d.problems {
			head += st.Warn.Render(i18n.T(" · nur Probleme"))
		}
	}
	b.WriteString(ansi.Truncate(head, w, "…") + "\n")
	switch {
	case d.finding || d.query != "":
		d.find.SetWidth(max(10, w-12))
		b.WriteString(st.Muted.Render(i18n.T("Suche: ")) + d.find.View() + "\n")
	case d.loading && !d.loaded:
		b.WriteString(st.AI.Render(spinGlyph(time.Now())+" "+i18n.T("Frage kubectl …")) + "\n")
	case d.loaded && len(d.cl.Errors) > 0:
		b.WriteString(st.Warn.Render(trunc("▲ "+strings.Join(d.cl.Errors, " · ")+kubeHint(d.cl.Errors), w)) + "\n")
	default:
		b.WriteString(ansi.Truncate(keyText(st.Muted, i18n.T("Nur lesend abgefragt. Was etwas ändert, wird nur eingefügt: ⏎ im Terminal führt es aus.")), w, "…") + "\n")
	}
	if d.err != "" {
		b.WriteString(lipgloss.NewStyle().Width(w).Render(st.Danger.Render("× "+d.err)) + "\n")
	}
	if !d.loaded || d.cl.None {
		return b.String()
	}
	b.WriteString(ansi.Truncate(a.kbTabsRow(), w, "…") + "\n")
	if d.tab == kbPods && (d.onlyWL != nil || d.onlyNode != "") {
		what := ""
		if d.onlyWL != nil {
			what = d.onlyWL.Kind + " " + d.onlyWL.Name
		} else {
			what = i18n.T("Knoten ") + d.onlyNode
		}
		b.WriteString(ansi.Truncate(keyText(st.Muted, fmt.Sprintf(i18n.T("Pods von %s · Esc zeigt wieder alle"), what)), w, "…") + "\n")
	}
	rows := a.kbRows()
	if len(rows) == 0 {
		msg := i18n.T("Nichts zu zeigen.")
		switch {
		case d.query != "":
			msg = i18n.T("Nichts passt zur Suche.")
		case d.problems:
			msg = i18n.T("Keine Probleme.")
		case d.tab == kbEvents:
			msg = i18n.T("Keine Warnungen in der letzten Stunde.")
		case d.tab == kbNodes && d.cl.Scope != "":
			msg = i18n.T("Knoten sind mit den Rechten dieses Benutzers nicht lesbar.")
		}
		b.WriteString("\n" + st.Muted.Render(msg) + "\n")
		return b.String()
	}
	header, render := a.kbTable(w)
	gfx.MonoLine(header)
	b.WriteString(st.Muted.Render(ansi.Truncate(header, w, "…")) + "\n")
	used := strings.Count(b.String(), "\n")
	room := max(3, h-used-1)
	sel := clamp(d.sel[d.tab], 0, len(rows)-1)
	d.sel[d.tab] = sel
	top := d.top[d.tab]
	if sel < top {
		top = sel
	}
	if sel >= top+room {
		top = sel - room + 1
	}
	top = clamp(top, 0, max(0, len(rows)-room))
	d.top[d.tab] = top
	for r := top; r < min(len(rows), top+room); r++ {
		r := r
		line := ansi.Truncate(render(rows[r], r == sel), w, "…")
		gfx.MonoLine(ansi.Strip(line))
		b.WriteString(a.z.Click(line, func(_ tea.Mouse, double bool) tea.Cmd {
			d.sel[d.tab] = r
			if double {
				return a.press(tea.KeyPressMsg{Code: tea.KeyEnter})
			}
			return nil
		}) + "\n")
	}
	if rest := len(rows) - (top + room); rest > 0 {
		b.WriteString(st.Muted.Render(fmt.Sprintf(i18n.T("  … %d weitere (↓)"), rest)) + "\n")
	}
	return b.String()
}

// kbLine: Zeile mit Auswahlbalken.
func (a *App) kbLine(sel bool, dot lipgloss.Style, glyph string, cells ...string) string {
	st := a.s
	body := strings.Join(cells, " ")
	if sel {
		return st.Accent.Render("▶") + dot.Render(glyph) + " " + lipgloss.NewStyle().Background(st.T.Surface2).Foreground(st.T.Text).Render(body)
	}
	return " " + dot.Render(glyph) + " " + st.Text.Render(body)
}

// kbTable: Kopfzeile und Zeilenbauer des aktuellen Reiters.
func (a *App) kbTable(w int) (string, func(i int, sel bool) string) {
	st := a.s
	d := &a.kb
	now := time.Now()
	nsW := 0
	if d.ns == "" && d.cl.Scope == "" {
		nsW = 16
	}
	ns := func(s string) string {
		if nsW == 0 {
			return ""
		}
		return padRight(trunc(s, nsW), nsW)
	}
	nsH := ""
	if nsW > 0 {
		nsH = padRight("Namespace", nsW)
	}
	cell := func(s string, n int) string { return padRight(trunc(s, n), n) }
	right := func(s string, n int) string { return fmt.Sprintf("%*s", n, trunc(s, n)) }
	join := func(parts ...string) string {
		var out []string
		for _, p := range parts {
			if p != "" {
				out = append(out, p)
			}
		}
		return strings.Join(out, " ")
	}
	nameW := clamp(w/4, 18, 44)
	switch d.tab {
	case kbWorkloads:
		hdr := "   " + join(cell(i18n.T("Name"), nameW), nsH, cell(i18n.T("Art"), 11), right(i18n.T("Bereit"), 7), right(i18n.T("Aktuell"), 7), right(i18n.T("Alter"), 5), "Images")
		return hdr, func(i int, sel bool) string {
			x := d.cl.Workloads[i]
			dot := st.OK
			switch {
			case x.Desired == 0:
				dot = st.Muted
			case x.Ready == 0:
				dot = st.Danger
			case !x.Healthy():
				dot = st.Warn
			}
			kind := x.Kind
			if x.Rolling() {
				kind += " …"
			}
			return a.kbLine(sel, dot, "●", join(cell(x.Name, nameW), ns(x.NS), cell(kind, 11),
				right(fmt.Sprintf("%d/%d", x.Ready, x.Desired), 7), right(fmt.Sprint(x.Updated), 7), right(kube.Age(x.Created, now), 5), strings.Join(x.Images, " ")))
		}
	case kbPods:
		res := d.cl.Metrics
		hdr := "   " + join(cell(i18n.T("Name"), nameW), nsH, cell(i18n.T("Zustand"), 18), right(i18n.T("Bereit"), 6), right(i18n.T("Neustarts"), 9))
		if res {
			hdr += " " + right("CPU", 6) + " " + right("RAM", 7)
		}
		hdr += " " + join(right(i18n.T("Alter"), 5), i18n.T("Knoten"))
		return hdr, func(i int, sel bool) string {
			p := d.cl.Pods[i]
			dot, glyph := st.OK, "●"
			switch {
			case p.Deleting:
				dot = st.Muted
			case p.Done():
				dot, glyph = st.Muted, "○"
			case p.Problem() != "":
				dot = st.Danger
				if p.Problem() == "Pending" || p.Problem() == "NotReady" {
					dot = st.Warn
				}
			}
			rs := fmt.Sprint(p.Restarts)
			line := join(cell(p.Name, nameW), ns(p.NS), cell(p.Status(), 18), right(fmt.Sprintf("%d/%d", p.Ready, p.Total), 6), right(rs, 9))
			if res {
				line += " " + right(p.CPU, 6) + " " + right(p.Mem, 7)
			}
			line += " " + join(right(kube.Age(p.Created, now), 5), p.Node)
			return a.kbLine(sel, dot, glyph, line)
		}
	case kbServices:
		hdr := "   " + join(cell(i18n.T("Name"), nameW), nsH, cell(i18n.T("Typ"), 12), cell("Cluster-IP", 15), cell("Ports", 24), i18n.T("Extern"))
		return hdr, func(i int, sel bool) string {
			s := d.cl.Services[i]
			var ps []string
			for _, p := range s.Ports {
				ps = append(ps, p.String())
			}
			dot := st.Muted
			if s.Type == "LoadBalancer" || s.Type == "NodePort" {
				dot = st.Accent
			}
			return a.kbLine(sel, dot, "◆", join(cell(s.Name, nameW), ns(s.NS), cell(s.Type, 12), cell(s.ClusterIP, 15), cell(strings.Join(ps, ","), 24), s.External))
		}
	case kbNodes:
		res := d.cl.Metrics
		hdr := "   " + join(cell(i18n.T("Name"), nameW), cell(i18n.T("Rollen"), 14), cell("Version", 12))
		if res {
			hdr += " " + right("CPU", 5) + " " + right("RAM", 5)
		}
		hdr += " " + join(cell(i18n.T("Kapazität"), 16), cell("IP", 15), right(i18n.T("Alter"), 5))
		return hdr, func(i int, sel bool) string {
			n := d.cl.Nodes[i]
			dot, state := st.OK, ""
			switch {
			case !n.Ready:
				dot, state = st.Danger, i18n.T(" nicht bereit")
			case n.Unschedulable:
				dot, state = st.Warn, i18n.T(" gesperrt")
			}
			line := join(cell(n.Name+state, nameW), cell(n.Roles, 14), cell(n.Version, 12))
			if res {
				pc := func(v int) string {
					if v < 0 {
						return right("–", 5)
					}
					return a.dkBarColor(float64(v) / 100).Render(right(fmt.Sprintf("%d%%", v), 5))
				}
				line += " " + pc(n.CPUPct) + " " + pc(n.MemPct)
			}
			line += " " + join(cell(n.CPU+" CPU · "+memShort(n.Mem), 16), cell(n.IP, 15), right(kube.Age(n.Created, now), 5))
			return a.kbLine(sel, dot, "●", line)
		}
	case kbEvents:
		hdr := "   " + join(right(i18n.T("Zeit"), 5), nsH, cell(i18n.T("Grund"), 18), cell(i18n.T("Objekt"), nameW), i18n.T("Meldung"))
		return hdr, func(i int, sel bool) string {
			e := d.cl.Events[i]
			msg := e.Message
			if e.Count > 1 {
				msg = fmt.Sprintf("%d× ", e.Count) + msg
			}
			return a.kbLine(sel, st.Warn, "▲", join(right(kube.Age(e.At, now), 5), ns(e.NS), cell(e.Reason, 18), cell(e.Object, nameW), msg))
		}
	}
	return "", func(int, bool) string { return "" }
}

// memShort: „16367484Ki“ → „15.6 Gi“.
func memShort(s string) string {
	s = strings.TrimSpace(s)
	units := []struct {
		suf string
		mul float64
	}{{"Ki", 1 << 10}, {"Mi", 1 << 20}, {"Gi", 1 << 30}, {"Ti", 1 << 40}}
	for _, u := range units {
		if v, ok := strings.CutSuffix(s, u.suf); ok {
			var n float64
			if _, err := fmt.Sscan(v, &n); err == nil {
				return fmt.Sprintf("%.1f Gi", n*u.mul/(1<<30))
			}
		}
	}
	return s
}
