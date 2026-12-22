package ui

import (
	"context"
	"fmt"
	"maps"
	"net"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/netscan"
	"github.com/db9979/sshtermy/internal/safe"
	"github.com/db9979/sshtermy/internal/store"
)

// Netzwerk-Scan (Manager: f): ein Subnetz nach SSH-Geräten durchsuchen und
// die Funde als Verbindungen anlegen. Am SSH-Banner wird erkannt, ob es ein
// Switch/Router ist; dann wird die Verbindung gleich als Netzwerkgerät
// gespeichert (keine Systemabfrage, kein EOF bei Aruba & Co.).
//
// Schalter „Windows“: auch WinRM (5985/5986) und Remotedesktop (3389)
// prüfen. Windows-Rechner ohne SSH werden als PowerShell-Verbindung (WinRM)
// angelegt; Rechner mit nur Remotedesktop zeigt die Liste an, wählbar sind
// sie nicht (RDP kann sshTermy nicht).

type scanPhase int

const (
	scSetup scanPhase = iota
	scRun
)

type scanState struct {
	phase   scanPhase
	f       *form
	hosts   []netscan.Host
	picked  map[string]bool
	known   map[string]string // ip:port (bzw. name:port) → Alias einer vorhandenen Verbindung
	skipped []string          // Funde, die schon als Verbindung gespeichert sind (Alias)
	cur     int
	done    int
	total   int
	running bool
	cancel  context.CancelFunc
	seq     int
	started time.Time
	elapsed time.Duration
	spec    string
}

type scanFoundMsg struct {
	seq int
	h   netscan.Host
}
type scanProgMsg struct {
	seq, done, total int
}
type scanDoneMsg struct{ seq int }
type scanSkipMsg struct {
	seq   int
	alias string
}

func hostKey(ip string, port int) string { return fmt.Sprintf("%s:%d", ip, port) }

func (a *App) openScan() tea.Cmd {
	prev := a.scan
	sc := &scanState{picked: map[string]bool{}}
	if prev != nil {
		sc.seq = prev.seq
	}
	f := &form{title: i18n.T("Netzwerk-Scan: Server und Geräte finden")}
	subnet := ""
	if l := netscan.LocalSubnets(); len(l) > 0 {
		subnet = l[0]
	}
	user := os.Getenv("USER")
	if user == "" {
		user = os.Getenv("USERNAME")
	}
	auth, keypath, group := string(domain.AuthAgent), "", i18n.T("Netzwerk-Scan")
	windows, winuser := true, ""
	if prev != nil && prev.f != nil {
		subnet, user, auth, keypath, group = prev.f.str("subnet"), prev.f.str("user"), prev.f.sel("auth"), prev.f.str("keypath"), prev.f.str("group")
		windows, winuser = prev.f.flag("windows"), prev.f.str("winuser")
	}
	f.text("subnet", i18n.T("Subnetz"), subnet, i18n.T("z. B. 192.168.1.0/24 · 10.0.0.10-50 · mehrere mit Komma (höchstens 4096 Adressen)"))
	port := 22
	if prev != nil && prev.f != nil && prev.f.num("port") > 0 {
		port = prev.f.num("port")
	}
	f.number("port", "Port", port, i18n.T("SSH, Standard 22"))
	f.toggle("windows", "Windows", windows, i18n.T("auch WinRM (5985/5986) und Remotedesktop (3389) prüfen"))
	f.text("user", i18n.T("Benutzer"), user, i18n.T("für die neuen Verbindungen"))
	noWin := func(f *form) bool { return !f.flag("windows") }
	f.text("winuser", i18n.T("Windows-Benutzer"), winuser, i18n.T("für PowerShell-Verbindungen, z. B. Administrator oder FIRMA\\name (leer = Benutzer oben)")).hidden = noWin
	f.choice("auth", i18n.T("Anmeldung"), []string{"agent", "keyfile", "password"}, auth, i18n.T("agent = ssh-agent (empfohlen) · Passwort fragt beim Verbinden"))
	f.text("keypath", "Keyfile", keypath, i18n.T("z. B. ~/.ssh/id_ed25519")).hidden = func(f *form) bool { return f.sel("auth") != "keyfile" }
	f.text("group", i18n.T("Ordner"), group, i18n.T("Ordner der neuen Verbindungen, „A / B“ verschachtelt (leer = oberste Ebene)"))
	sc.f = f
	a.scan = sc
	a.scr = scrScan
	return f.setFocus(0)
}

func (a *App) scanStart() tea.Cmd {
	sc := a.scan
	f := sc.f
	f.err = ""
	addrs, err := netscan.ParseTargets(f.str("subnet"))
	if err != nil {
		f.err = err.Error()
		return nil
	}
	if f.str("user") == "" {
		f.err = i18n.T("Benutzer fehlt (wird für die neuen Verbindungen gebraucht)")
		return nil
	}
	port := f.num("port")
	if port <= 0 || port > 65535 {
		port = 22
	}
	if sc.cancel != nil {
		sc.cancel()
	}
	sc.seq++
	seq := sc.seq
	ctx, cancel := context.WithCancel(context.Background())
	sc.cancel, sc.running, sc.started, sc.elapsed = cancel, true, time.Now(), 0
	sc.hosts, sc.picked, sc.cur, sc.done, sc.total = nil, map[string]bool{}, 0, 0, len(addrs)
	sc.spec = f.str("subnet")
	sc.skipped = nil
	sc.known = map[string]string{}
	var named []domain.Connection // Verbindungen mit Hostnamen statt IP
	for _, c := range a.st.Connections() {
		if c.Protocol == domain.ProtoSerial || c.Protocol == domain.ProtoLocal || c.Host == "" {
			continue
		}
		sc.known[hostKey(strings.ToLower(c.Host), scanPort(c))] = c.Alias
		if !looksLikeIP(c.Host) && c.JumpHostID == "" {
			named = append(named, c)
		}
	}
	known := maps.Clone(sc.known)
	sc.phase = scRun
	windows := f.flag("windows")
	ev := a.events
	go func() {
		defer safe.Recover("ui/scan.go")
		// Hostnamen vorhandener Verbindungen auflösen, damit ein Fund per IP
		// auch dann als vorhanden gilt, wenn die Verbindung einen Namen trägt.
		for k, v := range resolveKnown(ctx, named) {
			if _, ok := known[k]; !ok {
				known[k] = v
			}
		}
		last := time.Time{}
		netscan.Scan(ctx, addrs, netscan.Options{Port: port, Windows: windows},
			func(d, n int) {
				// Fortschritt höchstens 10× pro Sekunde, das Ende immer.
				if d == n || time.Since(last) > 100*time.Millisecond {
					last = time.Now()
					select {
					case ev <- scanProgMsg{seq, d, n}:
					default:
					}
				}
			},
			func(h netscan.Host) {
				if alias, ok := scanKnown(known, h); ok {
					ev <- scanSkipMsg{seq, alias}
					return
				}
				ev <- scanFoundMsg{seq, h}
			})
		ev <- scanDoneMsg{seq}
	}()
	return nil
}

func (a *App) scanMsg(msg tea.Msg) (tea.Cmd, bool) {
	sc := a.scan
	switch m := msg.(type) {
	case scanFoundMsg:
		if sc != nil && m.seq == sc.seq {
			if _, known := scanKnown(sc.known, m.h); known {
				return nil, true
			}
			sc.hosts = append(sc.hosts, m.h)
			sortHosts(sc.hosts)
			sc.picked[hostKey(m.h.IP, m.h.Port)] = m.h.Connectable()
		}
		return nil, true
	case scanSkipMsg:
		if sc != nil && m.seq == sc.seq {
			sc.skipped = append(sc.skipped, m.alias)
		}
		return nil, true
	case scanProgMsg:
		if sc != nil && m.seq == sc.seq {
			sc.done, sc.total = max(sc.done, m.done), m.total
		}
		return nil, true
	case scanDoneMsg:
		if sc != nil && m.seq == sc.seq {
			sc.running, sc.done = false, sc.total
			sc.elapsed = time.Since(sc.started)
			msg := fmt.Sprintf(i18n.T("Scan fertig: %s gefunden"), plural(len(sc.hosts), i18n.T("neues Gerät"), i18n.T("neue Geräte")))
			if n := scanRDPOnly(sc.hosts); n > 0 {
				msg += fmt.Sprintf(i18n.T(", %d nur mit Remotedesktop"), n)
			}
			if n := len(sc.skipped); n > 0 {
				msg += fmt.Sprintf(i18n.T(", %d schon gespeichert"), n)
			}
			a.flash(msg)
		}
		return nil, true
	}
	return nil, false
}

func scanPort(c domain.Connection) int {
	if c.Port > 0 {
		return c.Port
	}
	return c.DefaultPort()
}

// scanRDPOnly: Funde, die nur Remotedesktop haben (nicht verbindbar).
func scanRDPOnly(hosts []netscan.Host) int {
	n := 0
	for _, h := range hosts {
		if !h.Connectable() {
			n++
		}
	}
	return n
}

// scanKnown: Ist der Fund schon als Verbindung gespeichert? Verglichen werden
// IP, voller Reverse-DNS-Name und Kurzname, jeweils mit Port (bei
// Windows-Rechnern SSH- und WinRM-Port).
func scanKnown(known map[string]string, h netscan.Host) (string, bool) {
	var keys []string
	n := strings.ToLower(strings.TrimSuffix(h.Name, "."))
	for _, p := range h.Ports() {
		keys = append(keys, hostKey(h.IP, p))
		if n != "" {
			keys = append(keys, hostKey(n, p))
			if i := strings.Index(n, "."); i > 0 && !looksLikeIP(n) {
				keys = append(keys, hostKey(n[:i], p))
			}
		}
	}
	for _, k := range keys {
		if alias, ok := known[k]; ok {
			return alias, true
		}
	}
	return "", false
}

// resolveKnown löst die Hostnamen vorhandener Verbindungen parallel auf
// (höchstens 2 s) und liefert ip:port → Alias.
func resolveKnown(ctx context.Context, conns []domain.Connection) map[string]string {
	out := map[string]string{}
	if len(conns) == 0 {
		return out
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 16)
	for _, c := range conns {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer safe.Recover("ui/scan.go resolve")
			sem <- struct{}{}
			defer func() { <-sem }()
			ips, err := net.DefaultResolver.LookupHost(ctx, c.Host)
			if err != nil {
				return
			}
			mu.Lock()
			for _, ip := range ips {
				out[hostKey(ip, scanPort(c))] = c.Alias
			}
			mu.Unlock()
		}()
	}
	wg.Wait()
	return out
}

func sortHosts(h []netscan.Host) {
	sort.SliceStable(h, func(i, j int) bool { return ipLess(h[i].IP, h[j].IP) })
}

func ipLess(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	if len(pa) != 4 || len(pb) != 4 {
		return a < b
	}
	for i := range pa {
		var x, y int
		fmt.Sscan(pa[i], &x)
		fmt.Sscan(pb[i], &y)
		if x != y {
			return x < y
		}
	}
	return false
}

// scanConnection: aus einem Fund wird eine Verbindung. Windows-Rechner ohne
// SSH werden PowerShell-Verbindungen (WinRM) mit winuser (leer = user);
// das Passwort fragt sshTermy beim Verbinden.
func scanConnection(h netscan.Host, user string, auth domain.AuthMethod, keypath, group, winuser string) domain.Connection {
	alias := h.IP
	if h.Name != "" {
		alias = h.Name
		if i := strings.Index(alias, "."); i > 0 && !looksLikeIP(alias) {
			alias = alias[:i]
		}
	}
	c := domain.Connection{Alias: alias, Host: h.IP, Port: h.Port, Username: user, Auth: auth, Group: group, Tags: []string{"scan"}}
	if auth == domain.AuthKeyFile {
		c.KeyPath = keypath
	}
	if h.Network {
		c.Device = domain.DeviceNetwork
	}
	if !h.SSH() && h.WinRM > 0 {
		c.Protocol, c.Port, c.WinRMHTTPS = domain.ProtoWinRM, h.WinRM, h.TLS
		c.Auth, c.KeyPath = domain.AuthPassword, ""
		if winuser != "" {
			c.Username = winuser
		}
		c.Tags = append(c.Tags, "windows")
	}
	return c
}

func looksLikeIP(s string) bool {
	return strings.Trim(s, "0123456789.") == ""
}

func (a *App) scanCreate() tea.Cmd {
	sc := a.scan
	f := sc.f
	auth := domain.AuthMethod(f.sel("auth"))
	n, nets, wins := 0, 0, 0
	var firstErr error
	for _, h := range sc.hosts {
		k := hostKey(h.IP, h.Port)
		if !sc.picked[k] || !h.Connectable() {
			continue
		}
		c := scanConnection(h, f.str("user"), auth, f.str("keypath"), f.str("group"), f.str("winuser"))
		if err := store.Validate(c); err != nil {
			firstErr = err
			continue
		}
		if _, err := a.st.UpsertConnection(c); err != nil {
			firstErr = err
			continue
		}
		sc.known[k] = c.Alias
		sc.picked[k] = false
		sc.skipped = append(sc.skipped, c.Alias)
		n++
		if h.Network {
			nets++
		}
		if c.Protocol == domain.ProtoWinRM {
			wins++
		}
	}
	switch {
	case firstErr != nil:
		a.flashErr(i18n.T("Nicht alle angelegt: ") + humanErr(firstErr))
	case n == 0:
		a.flash(i18n.T("Nichts gewählt (Leertaste wählt, a = alle)"))
		return nil
	default:
		msg := plural(n, i18n.T("Verbindung"), i18n.T("Verbindungen")) + i18n.T(" angelegt")
		if nets > 0 {
			msg += fmt.Sprintf(i18n.T(", davon %d als Netzwerkgerät"), nets)
		}
		if wins > 0 {
			msg += fmt.Sprintf(i18n.T(", davon %d als PowerShell (WinRM)"), wins)
		}
		a.flash(msg)
	}
	if n > 0 {
		a.scr = scrManager
		a.mgr.search.SetValue("")
		a.mgr.tag = ""
		if g := domain.NormPath(f.str("group")); g != "" {
			a.expandTo(g)
			a.mgr.want = "f:" + g
		}
	}
	return nil
}

func (a *App) updateScan(msg tea.Msg) tea.Cmd {
	sc := a.scan
	if sc == nil {
		a.scr = scrManager
		return nil
	}
	if sc.phase == scSetup {
		if k, ok := msg.(tea.KeyPressMsg); ok && k.String() == "esc" {
			a.scr = scrManager
			return nil
		}
		submit, cmd := sc.f.update(msg)
		if submit {
			return a.scanStart()
		}
		return cmd
	}
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	n := len(sc.hosts)
	switch k.String() {
	case "esc":
		if sc.running {
			sc.cancel()
		}
		a.scr = scrManager
	case "up", "k":
		sc.cur = max(0, sc.cur-1)
	case "down", "j":
		sc.cur = min(n-1, sc.cur+1)
	case "space":
		if sc.cur < n {
			sc.toggle(sc.hosts[sc.cur])
		}
	case "a":
		all := false
		for _, h := range sc.hosts {
			if h.Connectable() && !sc.picked[hostKey(h.IP, h.Port)] {
				all = true
			}
		}
		for _, h := range sc.hosts {
			sc.picked[hostKey(h.IP, h.Port)] = all && h.Connectable()
		}
	case "enter", "ctrl+s":
		return a.scanCreate()
	case "x":
		if sc.running {
			sc.cancel()
		}
	case "r", "e":
		if sc.running {
			sc.cancel()
		}
		sc.phase = scSetup
		return sc.f.setFocus(0)
	case "f1":
		a.modal = a.helpModal()
	}
	return nil
}

// toggle wählt einen Fund an oder ab. Rechner mit nur Remotedesktop bleiben
// abgewählt, sshTermy kann sie nicht verbinden.
func (sc *scanState) toggle(h netscan.Host) {
	k := hostKey(h.IP, h.Port)
	sc.picked[k] = !sc.picked[k] && h.Connectable()
}

func (a *App) scanKeys() [][2]string {
	if a.scan == nil || a.scan.phase == scSetup {
		return [][2]string{{"Tab", i18n.T("weiter")}, {"←/→", i18n.T("wählen")}, {"Strg+S", i18n.T("Scan starten")}, {"Esc", i18n.T("abbrechen")}, {a.keys.label(actHelp), i18n.T("Hilfe")}}
	}
	k := [][2]string{{"Space", i18n.T("wählen")}, {"a", i18n.T("alle")}, {"⏎", i18n.T("anlegen")}}
	if a.scan.running {
		k = append(k, [2]string{"x", i18n.T("stoppen")})
	}
	return append(k, [2]string{"r", i18n.T("neu scannen")}, [2]string{"Esc", i18n.T("zum Manager")}, [2]string{a.keys.label(actHelp), i18n.T("Hilfe")})
}

func (a *App) viewScan() string {
	sc, s := a.scan, a.s
	if sc == nil {
		return ""
	}
	w := min(110, a.w-4)
	if sc.phase == scSetup {
		var o strings.Builder
		title := sc.f.title
		sc.f.title = ""
		o.WriteString(sc.f.view(s, w-4, &a.z))
		sc.f.title = title
		o.WriteString("\n" + s.Muted.Render(i18n.T("Gesucht wird nur nach offenem SSH-Port und der SSH-Kennung (ohne Anmeldung).\nSchon gespeicherte Verbindungen werden übersprungen.\n")+
			i18n.T("Switches und Router (Aruba, Cisco, MikroTik …) werden am Banner erkannt.")) + "\n")
		if sc.f.flag("windows") {
			o.WriteString(s.Muted.Render(i18n.T("Windows: WinRM wird als PowerShell-Verbindung angelegt (Passwort beim Verbinden).\nRechner mit nur Remotedesktop (RDP) werden angezeigt, aber nicht angelegt.")) + "\n")
		}
		if l := netscan.LocalSubnets(); len(l) > 1 {
			o.WriteString(s.Muted.Render(i18n.T("Eigene Netze: ")+strings.Join(l, ", ")) + "\n")
		}
		o.WriteString("\n" + a.keyZone("Strg+S", keyText(s.Muted, i18n.T("Strg+S oder ⏎ im letzten Feld startet den Scan"))))
		return a.formPlace(s.panelTitled("/", title, "", w, o.String()))
	}

	var o strings.Builder
	o.WriteString(s.Accent.Render(i18n.T("/ Netzwerk-Scan ")) + s.Text.Render(trunc(sc.spec, 40)) + s.Muted.Render(fmt.Sprintf(i18n.T("  Port %d"), sc.f.num("port"))) + "\n")
	// Fortschrittsbalken
	barW := max(10, w-40)
	frac := 0.0
	if sc.total > 0 {
		frac = float64(sc.done) / float64(sc.total)
	}
	fill := int(frac * float64(barW))
	bar := s.OK.Render(strings.Repeat("█", fill)) + s.Muted.Render(strings.Repeat("░", barW-fill))
	status := fmt.Sprintf(" %d/%d · %s", sc.done, sc.total, plural(len(sc.hosts), i18n.T("Fund"), i18n.T("Funde")))
	if n := len(sc.skipped); n > 0 {
		status += fmt.Sprintf(i18n.T(" · %d schon gespeichert"), n)
	}
	if !sc.running {
		status += " · " + bcDur(sc.elapsed)
	}
	o.WriteString(bar + s.Muted.Render(status) + "\n\n")

	picked := 0
	for _, h := range sc.hosts {
		if sc.picked[hostKey(h.IP, h.Port)] {
			picked++
		}
	}
	if len(sc.hosts) == 0 {
		if sc.running {
			o.WriteString(s.Muted.Render(i18n.T("  suche …")) + "\n")
		} else {
			if len(sc.skipped) > 0 {
				o.WriteString(s.Muted.Render(i18n.T("  Keine neuen Geräte: alle Funde sind schon gespeichert.")) + "\n")
			} else {
				o.WriteString(keyText(s.Muted, i18n.T("  Keine Geräte gefunden. Subnetz oder Port prüfen (r).")) + "\n")
			}
		}
	} else {
		o.WriteString(s.Muted.Render(fmt.Sprintf(i18n.T("  %d gewählt · Ordner „%s“ · Benutzer %s"), picked, orDefault(domain.NormPath(sc.f.str("group")), i18n.T("oberste Ebene")), sc.f.str("user"))) + "\n")
	}
	rows := max(3, a.h-2-12)
	start := 0
	if sc.cur >= rows {
		start = sc.cur - rows + 1
	}
	for i := start; i < len(sc.hosts) && i < start+rows; i++ {
		h := sc.hosts[i]
		k := hostKey(h.IP, h.Port)
		box := s.Muted.Render("[ ]")
		if sc.picked[k] {
			box = s.OK.Render("[x]")
		} else if !h.Connectable() {
			box = s.Muted.Render(" - ")
		}
		kind := s.Text.Render("Server       ")
		switch {
		case h.Network:
			kind = s.Warn.Render(i18n.T("Netzwerkgerät"))
		case h.Windows():
			kind = s.Accent.Render("Windows      ")
		}
		extra := ""
		if alias, ok := sc.known[k]; ok {
			extra = s.Muted.Render(i18n.T(" · angelegt: ") + alias)
		} else if !h.Connectable() {
			extra = s.Muted.Render(i18n.T(" · nur Remotedesktop, nicht verbindbar"))
		} else if !h.SSH() {
			extra = s.Muted.Render(i18n.T(" · als PowerShell"))
		}
		line := fmt.Sprintf("  %s %-15s %-22s %s  %s%s", box, h.IP, trunc(h.Name, 22), kind, s.Muted.Render(trunc(h.Label(), 30)), extra)
		if i == sc.cur {
			line = s.Selected.Width(w - 4).Render(ansi.Truncate(ansi.Strip(line), w-4, "…"))
		} else {
			line = ansi.Truncate(line, w-4, "…")
		}
		i, k := i, k
		line = a.z.Click(line, func(tea.Mouse, bool) tea.Cmd { sc.cur = i; sc.toggle(h); return nil })
		o.WriteString(line + "\n")
	}
	return lipgloss.Place(a.w, a.h-2, lipgloss.Center, lipgloss.Center, s.Panel.Width(w).Render(o.String()))
}
