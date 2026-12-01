package ui

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/containers"
	"github.com/db9979/sshtermy/internal/i18n"
)

// Proxy-Karte (M): welche Domain über welchen Reverse-Proxy bei welchem
// Container landet, dazu die Netze. Gelesen wird nur: Labels/Umgebung aus
// docker inspect und die Konfiguration in den Proxy-Containern (cat).
// Tab wechselt Wege ↔ Netze, t verfolgt den gewählten Container.

type dkMapView struct {
	busy  bool
	err   string
	m     containers.Map
	nets  bool   // Netze statt Wege
	trace string // nur dieser Container
	sel   int
	top   int
	seq   int
}

type dkMapMsg struct {
	seq int
	m   containers.Map
	err error
}

func (a *App) dkOpenMap(s *session) tea.Cmd {
	d := &a.dk
	rt, sudo := a.dkRuntime()
	if rt == "" {
		a.flash(i18n.T("Die Karte gibt es für Docker und Podman"))
		return nil
	}
	seq, cl, run := d.seq, s.client, dkRun
	d.mp = &dkMapView{busy: true, seq: seq}
	d.mode = dmMap
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		out, err := run(cl, ctx, containers.MapScript(rt, sudo))
		nodes, perr := containers.ParseMapNodes(out)
		if perr != nil {
			if err == nil {
				err = perr
			}
			return dkMapMsg{seq: seq, err: err}
		}
		configs := map[string]string{}
		if sc := containers.ConfigScript(rt, sudo, nodes); sc != "" {
			cout, _ := run(cl, ctx, sc)
			cur := ""
			var b strings.Builder
			flush := func() {
				if cur != "" {
					configs[cur] = b.String()
				}
				b.Reset()
			}
			for _, l := range strings.Split(cout, "\n") {
				if strings.HasPrefix(l, "@@file ") {
					flush()
					cur = strings.TrimSpace(strings.TrimPrefix(l, "@@file "))
					continue
				}
				b.WriteString(l + "\n")
			}
			flush()
		}
		return dkMapMsg{seq: seq, m: containers.BuildMap(nodes, configs)}
	}
}

func (a *App) dkMapMsg(m dkMapMsg) tea.Cmd {
	mv := a.dk.mp
	if mv == nil || m.seq != mv.seq {
		return nil
	}
	mv.busy = false
	if m.err != nil {
		mv.err = m.err.Error()
		return nil
	}
	mv.m = m.m
	return nil
}

func (a *App) dkMapKeys() [][2]string {
	mv := a.dk.mp
	k := [][2]string{{"↑↓", i18n.T("wählen")}}
	if mv != nil && !mv.nets {
		if mv.trace != "" {
			k = append(k, [2]string{"t", i18n.T("alle Wege")})
		} else {
			k = append(k, [2]string{"t", i18n.T("Container verfolgen")})
		}
	}
	tab := i18n.T("Netze")
	if mv != nil && mv.nets {
		tab = i18n.T("Wege")
	}
	return append(k, [2]string{"Tab", tab}, [2]string{"c", i18n.T("kopieren")}, [2]string{"Esc", i18n.T("zurück")})
}

func (mv *dkMapView) routes() []containers.Route {
	if mv.trace == "" {
		return mv.m.Routes
	}
	var out []containers.Route
	for _, r := range mv.m.Routes {
		if r.Target == mv.trace || r.Proxy == mv.trace {
			out = append(out, r)
		}
	}
	return out
}

// dkMapText: Karte als Text (für c und die Ansicht ohne Farben).
func (a *App) dkMapText() string {
	mv := a.dk.mp
	var b strings.Builder
	b.WriteString("# " + i18n.T("Proxy-Karte · ") + a.dk.host + "\n\n")
	for _, r := range mv.m.Routes {
		b.WriteString(dkRouteText(r) + "\n")
	}
	names, mem := mv.m.NetworkMembers()
	b.WriteString("\n## " + i18n.T("Netze") + "\n")
	for _, n := range names {
		b.WriteString(n + ": " + strings.Join(mem[n], ", ") + "\n")
	}
	return b.String()
}

func dkRouteText(r containers.Route) string {
	target := r.Target
	if target == "" {
		target = "? " + r.Upstream
	}
	if r.Port != "" {
		target += ":" + r.Port
	}
	proxy := orDefault(r.Proxy, r.Via)
	s := r.Domain + " → " + proxy + " → " + target
	if r.Exposed != "" {
		s += fmt.Sprintf(i18n.T("  (auch direkt auf Host-Port %s)"), r.Exposed)
	}
	return s
}

func (a *App) viewDkMap() string {
	st := a.s
	d := &a.dk
	mv := d.mp
	w := max(40, a.w-2)
	h := max(8, a.h-4)
	var b strings.Builder
	title := i18n.T("Proxy-Karte · ") + d.host
	if mv.nets {
		title = i18n.T("Netze · ") + d.host
	}
	b.WriteString(st.Accent.Render(title))
	if mv.trace != "" {
		b.WriteString(st.Muted.Render(i18n.T(" · nur ")) + st.Accent.Render(mv.trace))
	}
	b.WriteString("\n")
	switch {
	case mv.busy:
		b.WriteString(st.AI.Render(spinGlyph(time.Now()) + " " + i18n.T("Lese Labels und Proxy-Konfiguration (nur lesend) …")))
		return b.String()
	case mv.err != "":
		b.WriteString(st.Danger.Render("× " + mv.err))
		return b.String()
	}
	if mv.nets {
		return b.String() + a.viewDkNets(w, h-1)
	}
	routes := mv.routes()
	b.WriteString(st.Muted.Render(trunc(i18n.T("Domain → Proxy → Container. Quelle: Traefik-/Caddy-Labels, VIRTUAL_HOST, Caddyfile, nginx (auch NPM, SWAG)."), w)) + "\n\n")
	if len(routes) == 0 {
		b.WriteString(st.Muted.Render(i18n.T("Keine Wege gefunden: kein bekannter Reverse-Proxy oder keine Domains in Labels und Konfiguration.")))
		return b.String()
	}
	domW, proxW := 12, 8
	for _, r := range routes {
		domW = max(domW, min(36, len([]rune(r.Domain))))
		proxW = max(proxW, min(20, len([]rune(orDefault(r.Proxy, r.Via)))))
	}
	var detail []string
	mv.sel = clamp(mv.sel, 0, len(routes)-1)
	if r := routes[mv.sel]; r.Target != "" {
		detail = a.dkTraceLines(r.Target, w)
	}
	used := strings.Count(b.String(), "\n")
	room := max(3, h-used-1-len(detail))
	if mv.sel < mv.top {
		mv.top = mv.sel
	}
	if mv.sel >= mv.top+room {
		mv.top = mv.sel - room + 1
	}
	mv.top = clamp(mv.top, 0, max(0, len(routes)-room))
	for i := mv.top; i < min(len(routes), mv.top+room); i++ {
		i := i
		r := routes[i]
		arrow := st.Muted.Render(" ─▶ ")
		target := st.Text.Render(r.Target)
		if r.Target == "" {
			target = st.Warn.Render("? " + r.Upstream + i18n.T(" (kein Container gefunden)"))
		}
		if r.Port != "" && r.Target != "" {
			target += st.Muted.Render(":" + r.Port)
		}
		proxy := orDefault(r.Proxy, r.Via)
		line := st.Accent.Render(padRight(trunc(r.Domain, domW), domW)) + arrow + st.AI.Render(padRight(trunc(proxy, proxW), proxW)) + arrow + target
		if r.Exposed != "" {
			line += st.Warn.Render(fmt.Sprintf(i18n.T("  ▲ auch direkt auf Port %s"), r.Exposed))
		}
		if i == mv.sel {
			line = st.Selected.Render(ansi.Strip(line))
		}
		b.WriteString(a.z.Click(ansi.Truncate(line, w, "…"), func(_ tea.Mouse, double bool) tea.Cmd {
			mv.sel = i
			if double {
				return a.press(tea.KeyPressMsg{Code: 't', Text: "t"})
			}
			return nil
		}) + "\n")
	}
	if len(detail) > 0 {
		b.WriteString(strings.Join(detail, "\n"))
	}
	return b.String()
}

// dkTraceLines: Netze und Nachbarn eines Containers.
func (a *App) dkTraceLines(name string, w int) []string {
	st := a.s
	mv := a.dk.mp
	out := []string{st.Muted.Render(strings.Repeat("─", w))}
	for _, n := range mv.m.Nodes {
		if n.Name != name {
			continue
		}
		var nets []string
		for _, nw := range n.Networks {
			s := nw.Name
			if nw.IP != "" {
				s += " " + nw.IP
			}
			nets = append(nets, s)
		}
		out = append(out, st.Text.Render(name)+st.Muted.Render(" · "+i18n.T("Netze: ")+strings.Join(nets, " · ")))
		var pub []string
		for p, hp := range n.Ports {
			if hp != "" {
				pub = append(pub, hp+"→"+p)
			}
		}
		if len(pub) > 0 {
			out = append(out, st.Warn.Render(trunc(i18n.T("Host-Ports: ")+strings.Join(pub, ", "), w)))
		}
	}
	peers := mv.m.Peers(name)
	nets := make([]string, 0, len(peers))
	for n := range peers {
		nets = append(nets, n)
	}
	sort.Strings(nets)
	for _, net := range nets {
		out = append(out, st.Muted.Render(trunc(fmt.Sprintf(i18n.T("erreicht über %s: %s"), net, strings.Join(peers[net], ", ")), w)))
		if len(out) > 6 {
			break
		}
	}
	return out
}

func (a *App) viewDkNets(w, h int) string {
	st := a.s
	mv := a.dk.mp
	names, mem := mv.m.NetworkMembers()
	var lines []string
	for _, n := range names {
		lines = append(lines, st.Accent.Render(n)+st.Muted.Render(fmt.Sprintf(" · %d", len(mem[n]))))
		lines = append(lines, "  "+ansi.Truncate(st.Text.Render(strings.Join(mem[n], "  ")), w-2, "…"))
	}
	if len(lines) == 0 {
		return st.Muted.Render(i18n.T("Keine laufenden Container."))
	}
	mv.top = clamp(mv.top, 0, max(0, len(lines)-h))
	return strings.Join(lines[mv.top:min(len(lines), mv.top+h)], "\n")
}

func (a *App) updateDkMap(msg tea.Msg) tea.Cmd {
	d := &a.dk
	mv := d.mp
	if mw, ok := msg.(tea.MouseWheelMsg); ok {
		if mw.Button == tea.MouseWheelUp {
			mv.sel, mv.top = mv.sel-3, max(0, mv.top-3)
		} else if mw.Button == tea.MouseWheelDown {
			mv.sel, mv.top = mv.sel+3, mv.top+3
		}
		return nil
	}
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	switch k.String() {
	case "esc", "q":
		if mv.trace != "" {
			mv.trace, mv.sel = "", 0
			return nil
		}
		d.mp, d.mode = nil, dmList
	case "tab":
		mv.nets, mv.top, mv.sel = !mv.nets, 0, 0
	case "up":
		mv.sel--
		if mv.nets {
			mv.top = max(0, mv.top-1)
		}
	case "down":
		mv.sel++
		if mv.nets {
			mv.top++
		}
	case "t", "enter":
		if mv.nets || mv.busy {
			return nil
		}
		if mv.trace != "" {
			mv.trace, mv.sel = "", 0
			return nil
		}
		rs := mv.routes()
		if len(rs) > 0 {
			if t := rs[clamp(mv.sel, 0, len(rs)-1)].Target; t != "" {
				mv.trace, mv.sel = t, 0
			}
		}
	case "c":
		if !mv.busy && mv.err == "" {
			a.flash(i18n.T("Karte als Text kopiert"))
			return tea.SetClipboard(a.dkMapText())
		}
	}
	if mv.sel < 0 {
		mv.sel = 0
	}
	return nil
}
