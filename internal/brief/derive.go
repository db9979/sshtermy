package brief

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/i18n"
)

// AIResult: was die KI zum Zweck geschrieben hat (immer Vermutung).
type AIResult struct {
	At       time.Time         `json:"at"`
	Purpose  string            `json:"purpose,omitempty"`
	Services map[string]string `json:"services,omitempty"` // Service.Key oder Name → Zweck
	Scripts  map[string]string `json:"scripts,omitempty"`  // Pfad → was es tut
	Open     []string          `json:"open,omitempty"`     // offene Fragen
}

// Fertig ausgewertet: Finish setzt Dienste, Zweck, Abhängigkeiten,
// Verwaltung, Risiken und offene Punkte aus den Rohdaten, der KI und den
// Bestätigungen des Admins. Läuft bei jeder Anzeige neu (Sprache!).
func Finish(b *Brief, ai *AIResult, facts map[string]string, now time.Time) {
	b.Services, b.Deps, b.Manage, b.Risks, b.Open = nil, nil, nil, nil, nil
	b.Purpose, b.PurpSrc = "", ""
	if b.Kind == KindSwitch {
		finishSwitch(b)
	} else {
		b.services()
		b.deps()
		b.manage()
		b.versions()
	}
	b.deepDeps()
	b.rulePurpose()
	b.applyAI(ai)
	b.applyFacts(facts)
	b.risks(now)
	b.open(ai, facts)
}

// ---------------------------------------------------------------- Dienste

type listenPort struct {
	proc string
	port int
	addr string // „*“ = alle Schnittstellen
	text string
}

func (b *Brief) listenPorts() []listenPort {
	var out []listenPort
	seen := map[string]bool{}
	for _, l := range b.Listen {
		f := strings.Fields(l)
		if len(f) < 2 || !strings.HasPrefix(f[0], "tcp") {
			continue // UDP nur, wenn es einem bekannten Dienst gehört
		}
		addr := f[1]
		i := strings.LastIndexByte(addr, ':')
		if i < 0 {
			continue
		}
		port, _ := strconv.Atoi(addr[i+1:])
		host := addr[:i]
		if j := strings.IndexByte(host, '%'); j >= 0 { // [fe80::1]%eth0
			host = host[:j]
		}
		host = strings.Trim(host, "[]")
		if port == 0 || strings.HasPrefix(host, "127.") || host == "::1" {
			continue
		}
		proc := ""
		if len(f) >= 3 {
			proc = f[2]
		}
		if proc == "" { // ohne root zeigt ss den Prozess nicht
			proc = guessProc(host, port)
		}
		key := proc + "/" + strconv.Itoa(port)
		if seen[key] {
			continue
		}
		seen[key] = true
		lp := listenPort{proc: proc, port: port, addr: host}
		lp.text = strconv.Itoa(port)
		if host != "*" && host != "0.0.0.0" && host != "::" {
			lp.text = host + ":" + lp.text
		}
		out = append(out, lp)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].port < out[j].port })
	return out
}

// guessProc: Prozess hinter einem Port, wenn ss ihn nicht zeigt (ohne root).
func guessProc(host string, port int) string {
	switch {
	case port == 22:
		return "sshd"
	case isTailscale(host):
		return "tailscaled" // lauscht nur auf der eigenen Tailscale-Adresse
	}
	return ""
}

// isTailscale: 100.64.0.0/10 oder fd7a:115c:a1e0::/48.
func isTailscale(host string) bool {
	if strings.HasPrefix(strings.ToLower(host), "fd7a:115c:a1e0:") {
		return true
	}
	var a, b int
	if n, _ := fmt.Sscanf(host, "%d.%d.", &a, &b); n == 2 {
		return a == 100 && b >= 64 && b < 128
	}
	return false
}

func (b *Brief) services() {
	ports := b.listenPorts()
	used := map[int]bool{}
	type group struct {
		name     string
		units    []string
		purposes []string
		infra    bool
		ports    []string
	}
	var groups []*group
	byName := map[string]*group{}
	addUnit := func(unit string, p product) *group {
		g := byName[p.Name]
		if g == nil {
			g = &group{name: p.Name, infra: true}
			byName[p.Name] = g
			groups = append(groups, g)
		}
		g.units = addUniq(g.units, unit)
		if p.Purpose != "" {
			g.purposes = addUniq(g.purposes, i18n.T(p.Purpose))
		}
		if !p.Infra {
			g.infra = false
		}
		return g
	}
	for _, u := range b.Running {
		if p, ok := lookup(u); ok && !strings.HasPrefix(p.Name, "Docker") && p.Name != "containerd" && p.Name != "Podman" {
			addUnit(u, p)
		}
	}
	// Ports den Diensten zuordnen (Prozessname = Dienstname oder bekannt)
	var loose []listenPort
	for _, lp := range ports {
		if lp.proc == "docker-proxy" || lp.proc == "conmon" || lp.proc == "rootlessport" {
			continue // gehört zu Containern
		}
		var g *group
		if p, ok := lookup(lp.proc); ok {
			g = byName[p.Name]
			if g == nil && !strings.HasPrefix(p.Name, "Docker") {
				g = addUnit(lp.proc, p)
			}
		}
		if g == nil {
			for _, x := range groups {
				for _, u := range x.units {
					if strings.EqualFold(u, lp.proc) {
						g = x
					}
				}
			}
		}
		if g == nil {
			loose = append(loose, lp)
			continue
		}
		g.ports = addUniq(g.ports, b.portLabel(lp))
		used[lp.port] = true
	}
	for _, g := range groups {
		if g.infra && len(g.ports) == 0 {
			continue
		}
		s := Service{Key: "svc:" + strings.ToLower(g.name), Name: strings.Join(g.units, " / "), Ports: g.ports,
			Purpose: strings.Join(g.purposes, ", ")}
		if g.name == "Samba" && len(b.Shares) > 0 {
			var sh []string
			for _, x := range b.Shares {
				sh = append(sh, x.Name+" ("+x.Path+")")
			}
			s.Detail = i18n.T("Freigaben: ") + strings.Join(sh, ", ")
		}
		if g.name == "nginx" || g.name == "Apache" || g.name == "Caddy" || g.name == "IIS" {
			if len(b.VHosts) > 0 {
				s.Detail = strings.Join(firstN(b.VHosts, 6), ", ")
			}
		}
		b.Services = append(b.Services, s)
	}
	// Container nach Compose-Projekt
	b.containerServices()
	// Ports ohne bekannten Dienst
	byProc := map[string][]string{}
	var procs []string
	for _, lp := range loose {
		if used[lp.port] {
			continue
		}
		name := lp.proc
		if name == "" {
			name = i18n.T("unbekannter Prozess")
		}
		if _, ok := byProc[name]; !ok {
			procs = append(procs, name)
		}
		byProc[name] = append(byProc[name], b.portLabel(lp))
	}
	for _, p := range procs {
		b.Services = append(b.Services, Service{Key: "svc:" + strings.ToLower(p), Name: p, Ports: byProc[p], Guess: true})
	}
	// Windows-Rollen ohne eigenen Dienst
	for _, r := range b.Roles {
		dup := false
		for _, s := range b.Services {
			if strings.EqualFold(s.Purpose, r) {
				dup = true
			}
		}
		if !dup {
			b.Services = append(b.Services, Service{Key: "role:" + strings.ToLower(r), Name: r, Purpose: i18n.T("Windows-Rolle")})
		}
	}
}

func (b *Brief) portLabel(lp listenPort) string {
	if lp.addr == "*" || lp.addr == "0.0.0.0" || lp.addr == "::" {
		if dbPorts[lp.port] {
			return fmt.Sprintf(i18n.T("%d (alle Schnittstellen)"), lp.port)
		}
	}
	return lp.text
}

// staleAge: ab wann ein beendeter Container als alt gilt.
const staleAge = 90 * 24 * time.Hour

func (b *Brief) containerServices() {
	type proj struct {
		name, dir string
		cts       []Container
	}
	var order []string
	projs := map[string]*proj{}
	for _, c := range b.Containers {
		if c.State != "running" && c.State != "restarting" && c.State != "paused" {
			continue
		}
		key := c.Project
		if key == "" {
			key = "\x00" + c.Name
		}
		p := projs[key]
		if p == nil {
			p = &proj{name: c.Project, dir: c.Dir}
			projs[key] = p
			order = append(order, key)
		}
		p.cts = append(p.cts, c)
	}
	for _, k := range order {
		p := projs[k]
		var names, ports, inner, purposes []string
		for _, c := range p.cts {
			n := c.Name
			if c.Service != "" {
				n = c.Service
			}
			prod, ver, ok := imageProduct(c.Image)
			if ok && ver != "" && ver != "latest" {
				n += " (" + ver + ")"
			}
			names = append(names, n)
			if ok && prod.Purpose != "" && !prod.Infra {
				purposes = addUniq(purposes, i18n.T(prod.Purpose))
			}
			pub := publishedPorts(c.Ports)
			label := c.Service
			if label == "" {
				label = c.Name
			}
			if ok {
				label = prod.Name
			}
			for _, pp := range pub {
				t := pp.port
				switch {
				case pp.all:
					t += " (" + label + ", " + i18n.T("alle Schnittstellen") + ")"
				case pp.host != "":
					t = pp.host + ":" + t + " (" + label + ")"
				default:
					t += " (" + label + ")"
				}
				ports = addUniq(ports, t)
			}
			if len(pub) == 0 {
				inner = append(inner, label)
			}
		}
		if len(inner) > 0 && len(inner) <= 3 {
			ports = append(ports, strings.Join(inner, ", ")+i18n.T(" nur im Docker-Netz"))
		} else if len(inner) > 3 {
			ports = append(ports, fmt.Sprintf(i18n.T("%d Container nur im Docker-Netz"), len(inner)))
		}
		s := Service{Ports: ports, Purpose: strings.Join(firstN(purposes, 3), ", ")}
		if p.name != "" {
			s.Key = "compose:" + p.name
			s.Name = "Docker-Compose " + p.name
			if p.dir != "" {
				s.Detail = "(" + strings.TrimSuffix(p.dir, "/") + "/) "
			}
			s.Detail += i18n.T("Container ") + strings.Join(names, ", ")
		} else {
			c := p.cts[0]
			s.Key = "ct:" + c.Name
			s.Name = i18n.T("Container-Dienst ") + c.Name
			s.Detail = c.Image
		}
		if s.Purpose == "" {
			s.Guess = true
		}
		b.Services = append(b.Services, s)
	}
}

type pubPort struct {
	host, port string
	all        bool
}

// publishedPorts: „0.0.0.0:3000->3000/tcp, :::3000->3000/tcp“.
func publishedPorts(s string) []pubPort {
	var out []pubPort
	seen := map[string]bool{}
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		hostSide, _, ok := strings.Cut(part, "->")
		if !ok {
			continue
		}
		i := strings.LastIndexByte(hostSide, ':')
		if i < 0 {
			continue
		}
		h, p := strings.Trim(hostSide[:i], "[]"), hostSide[i+1:]
		all := h == "0.0.0.0" || h == "::" || h == ""
		key := p
		if !all {
			key = h + ":" + p
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		pp := pubPort{port: p, all: all}
		if !all {
			pp.host = h
		}
		out = append(out, pp)
	}
	return out
}

// ---------------------------------------------------------------- Abhängigkeiten

func (b *Brief) deps() {
	dc := b.AD.DCIP
	if dc == "" {
		dc = b.AD.DC
	}
	if b.AD.Domain != "" || b.AD.Realm != "" {
		d := Dep{Role: "AD/DC", Target: orStr(dc, "?")}
		if b.AD.Via != "" {
			d.Detail = b.AD.Via
		}
		b.Deps = append(b.Deps, d)
	}
	if len(b.DNSServers) > 0 {
		d := Dep{Role: "DNS", Target: strings.Join(b.DNSServers, ", ")}
		if dc != "" && contains(b.DNSServers, dc) {
			d.Detail = i18n.T("über DCs")
		}
		b.Deps = append(b.Deps, d)
	}
	if b.Gateway != "" {
		b.Deps = append(b.Deps, Dep{Role: "Gateway", Target: b.Gateway})
	}
	if b.NTPServer != "" {
		b.Deps = append(b.Deps, Dep{Role: "NTP", Target: b.NTPServer})
	}
	if b.AptProxy != "" {
		b.Deps = append(b.Deps, Dep{Role: i18n.T("Paket-Proxy"), Target: b.AptProxy})
	}
	if b.Relay != "" {
		b.Deps = append(b.Deps, Dep{Role: i18n.T("Mail-Relay"), Target: b.Relay})
	}
	for _, m := range b.Mounts {
		b.Deps = append(b.Deps, Dep{Role: i18n.T("Netzlaufwerk"), Target: m})
	}
	peers := append([]Peer(nil), b.Peers...)
	sort.SliceStable(peers, func(i, j int) bool { return peers[i].Count > peers[j].Count })
	n := 0
	for _, p := range peers {
		if p.Port == 53 && contains(b.DNSServers, p.Addr) {
			continue
		}
		if (p.Addr == dc || p.Addr == b.AD.DCIP) && (p.Port == 389 || p.Port == 88 || p.Port == 445 || p.Port == 135 || p.Port == 636 || p.Port == 3268) {
			continue
		}
		role := portNames[p.Port]
		if role == "" {
			role = i18n.T("Port ") + strconv.Itoa(p.Port)
		}
		d := Dep{Role: role, Target: p.Addr + ":" + strconv.Itoa(p.Port)}
		if p.Count > 1 {
			d.Detail = fmt.Sprintf(i18n.T("%d Verbindungen"), p.Count)
		}
		b.Deps = append(b.Deps, d)
		if n++; n >= 10 {
			break
		}
	}
}

func finishSwitch(b *Brief) {
	b.Deps = append([]Dep(nil), b.NetDeps...)
	if b.Gateway != "" {
		b.Deps = append([]Dep{{Role: "Gateway", Target: b.Gateway}}, b.Deps...)
	}
	if b.NTPServer != "" {
		b.Deps = append(b.Deps, Dep{Role: "NTP", Target: b.NTPServer})
	}
	if len(b.DNSServers) > 0 {
		b.Deps = append(b.Deps, Dep{Role: "DNS", Target: strings.Join(b.DNSServers, ", ")})
	}
	// doppelte aus FromSwitch vermeiden
	var out []Dep
	seen := map[string]bool{}
	for _, d := range b.Deps {
		k := d.Role + "|" + d.Target
		if !seen[k] {
			seen[k] = true
			out = append(out, d)
		}
	}
	b.Deps = out
}

// ---------------------------------------------------------------- Verwaltung

func (b *Brief) manage() {
	var m []string
	for _, x := range append(append(append([]string(nil), b.Running...), b.Procs...), b.ProcAgents...) {
		if p, ok := lookup(x); ok && p.Manage {
			m = addUniq(m, p.Name)
		}
	}
	for _, d := range b.OptDirs {
		if n, ok := optDirs[d]; ok {
			m = addUniq(m, n)
		}
	}
	if b.User != "" {
		via := "SSH"
		if b.Kind == KindWindows {
			via = i18n.T("Anmeldung")
		}
		m = append(m, via+" "+b.User)
	}
	switch {
	case b.AD.Via == "winbind":
		m = append(m, fmt.Sprintf(i18n.T("Samba/winbind im AD (%s)"), orStr(b.AD.Domain, b.AD.Realm)))
	case b.AD.Via == "sssd":
		m = append(m, fmt.Sprintf(i18n.T("sssd im AD (%s)"), orStr(b.AD.Realm, b.AD.Domain)))
	case b.AD.Domain != "" || b.AD.Realm != "":
		m = append(m, fmt.Sprintf(i18n.T("Domäne %s"), orStr(b.AD.Domain, b.AD.Realm)))
	}
	b.Manage = m
}

// ---------------------------------------------------------------- Zweck

func (b *Brief) rulePurpose() {
	if b.Kind == KindSwitch {
		if len(b.VLANs) > 0 || b.PortsAll > 0 {
			b.Purpose = i18n.T("Netzwerk-Switch")
			if len(b.Uplinks) > 0 {
				b.Purpose = i18n.T("Netzwerk-Switch mit Uplinks zu anderen Geräten")
			}
			b.PurpSrc = SrcRule
		}
		return
	}
	// Besondere Zwecke (DMARC-Berichte, Druckdienst …) vor allgemeinen
	// (Datenbank, Dashboards …); Infrastruktur zählt nicht.
	var special, general []string
	for _, s := range b.Services {
		if s.Purpose == "" || s.Purpose == i18n.T("Administration") || s.Purpose == i18n.T("Windows-Rolle") {
			continue
		}
		for _, p := range strings.Split(s.Purpose, ", ") {
			switch {
			case infraPurpose[i18n.German(p)]:
			case genericPurpose[i18n.German(p)]:
				general = addUniq(general, p)
			default:
				special = addUniq(special, p)
			}
		}
	}
	ps := append(special, general...)
	if len(ps) > 0 {
		b.Purpose = strings.Join(firstN(ps, 4), ", ")
		b.PurpSrc = SrcRule
	}
}

func (b *Brief) applyAI(ai *AIResult) {
	if ai == nil {
		return
	}
	if ai.Purpose != "" {
		b.Purpose, b.PurpSrc = ai.Purpose, SrcAI
	}
	for i := range b.Services {
		s := &b.Services[i]
		if t := ai.Services[s.Key]; t != "" {
			s.Purpose, s.Guess = t, true
		} else if t := ai.Services[s.Name]; t != "" {
			s.Purpose, s.Guess = t, true
		}
	}
}

func (b *Brief) applyFacts(f map[string]string) {
	if t := f["purpose"]; t != "" {
		b.Purpose, b.PurpSrc = t, SrcFact
	}
	for i := range b.Services {
		s := &b.Services[i]
		if t := f[s.Key]; t != "" {
			s.Purpose, s.Guess = t, false
		}
	}
}

// ---------------------------------------------------------------- Risiken

func (b *Brief) add(id string, lv int, unsure bool, text string) {
	b.Risks = append(b.Risks, Risk{ID: id, Level: lv, Text: text, Unsure: unsure})
}

func (b *Brief) risks(now time.Time) {
	if b.Kind != KindSwitch {
		b.osRisk(now)
	}
	// RAM
	if b.MemKB > 0 {
		freePct := int(b.MemFreeKB * 100 / b.MemKB)
		swapMB := b.SwapUseKB / 1024
		if freePct < 20 || swapMB >= 512 {
			lv := LvWarn
			if freePct < 8 {
				lv = LvHigh
			}
			txt := i18n.T("RAM knapp")
			var parts []string
			for _, p := range b.TopMem {
				if pct := int(p.RSSKB * 100 / b.MemKB); pct >= 20 {
					parts = append(parts, fmt.Sprintf(i18n.T("%s belegt ~%d %%"), b.procLabel(p.Name), pct))
				}
			}
			if swapMB >= 100 {
				parts = append(parts, fmt.Sprintf(i18n.T("%d MB Swap in Gebrauch"), swapMB))
			}
			if len(parts) == 0 {
				parts = append(parts, fmt.Sprintf(i18n.T("nur %d %% frei"), freePct))
			}
			b.add("ram", lv, false, txt+": "+strings.Join(parts, ", ")+".")
		}
	}
	for _, d := range b.Disks {
		switch p := d.Pct(); {
		case p >= 90:
			b.add("disk:"+d.Mount, LvHigh, false, fmt.Sprintf(i18n.T("Platte %s zu %d %% voll."), d.Mount, p))
		case p >= 80:
			b.add("disk:"+d.Mount, LvWarn, false, fmt.Sprintf(i18n.T("Platte %s zu %d %% voll."), d.Mount, p))
		}
	}
	// Container
	stale := map[string][]Container{}
	var staleIDs []string
	for _, c := range b.Containers {
		label := c.Service
		if label == "" {
			label = c.Name
		}
		switch {
		case c.State == "restarting" || c.Restarts >= 3:
			b.add("loop:"+c.Name, LvWarn, false, fmt.Sprintf(i18n.T("Container %s startet immer wieder neu (%d Neustarts)."), label, c.Restarts))
		case c.State == "running" && !c.Started.IsZero() && b.At.Sub(c.Started) < 2*time.Minute && !c.Created.IsZero() && b.At.Sub(c.Created) > 24*time.Hour:
			b.add("loop:"+c.Name, LvWarn, true, fmt.Sprintf(i18n.T("Container %s lief bei der Inventur erst %d s – möglicher Neustart-Loop (unbestätigt)."),
				label, int(b.At.Sub(c.Started).Seconds())))
		case (c.State == "exited" || c.State == "created" || c.State == "dead") && !c.Created.IsZero() && b.At.Sub(c.Created) > staleAge:
			id := c.ImageID
			if id == "" {
				id = c.Image
			}
			if _, ok := stale[id]; !ok {
				staleIDs = append(staleIDs, id)
			}
			stale[id] = append(stale[id], c)
		}
	}
	for _, id := range staleIDs {
		cs := stale[id]
		months := int(b.At.Sub(cs[0].Created).Hours() / 24 / 30)
		b.add("stale:"+id, LvNote, false, fmt.Sprintf(i18n.T("%d alte, beendete Container (Image %s, %d Monate) – aufräumbar."), len(cs), id, months))
	}
	if b.NTP == "no" {
		b.add("ntp", LvWarn, false, i18n.T("Zeit nicht NTP-synchron."))
	}
	for _, c := range b.Creds {
		kind := i18n.T("Passwort-Eintrag")
		switch c.Kind {
		case "url":
			kind = i18n.T("Benutzer:Passwort in einer URL")
		case "weak":
			b.add("cred:"+c.File, LvWarn, false, i18n.T("Schwache Zugangsdaten in der Konfiguration (SNMP public/private oder Klartext-Passwort)."))
			continue
		}
		b.add("cred:"+c.File, LvWarn, false, fmt.Sprintf(i18n.T("Klartext-Zugangsdaten in %s (%s), siehe Offene Punkte."), c.File, kind))
	}
	for _, lp := range b.listenPorts() {
		if dbPorts[lp.port] && (lp.addr == "*" || lp.addr == "0.0.0.0" || lp.addr == "::") {
			b.add(fmt.Sprintf("open:%d", lp.port), LvWarn, false, fmt.Sprintf(i18n.T("Datenbank-Port %d lauscht auf allen Schnittstellen (%s)."), lp.port, orStr(prettyProc(lp.proc), "?")))
		}
	}
	if len(b.Failed) > 0 {
		b.add("failed", LvWarn, false, i18n.T("Fehlgeschlagene Dienste: ")+strings.Join(firstN(b.Failed, 6), ", ")+".")
	}
	if b.DNSChecked && b.DNSName == "" && b.IP != "" {
		b.add("dns", LvNote, false, fmt.Sprintf(i18n.T("Kein DNS-Eintrag für %s."), b.IP))
	}
	if b.Reboot {
		b.add("reboot", LvNote, false, i18n.T("Neustart ausstehend (Updates)."))
	}
	if !b.Boot.IsZero() && b.At.Sub(b.Boot) > 400*24*time.Hour {
		b.add("uptime", LvNote, false, fmt.Sprintf(i18n.T("Seit %d Tagen kein Neustart – Kernel-Updates greifen erst danach."), int(b.At.Sub(b.Boot).Hours()/24)))
	}
	if b.Kind == KindSwitch {
		switch {
		case b.LastBackup.IsZero():
			b.add("backup", LvWarn, false, i18n.T("Keine Sicherung der Konfiguration in sshTermy (F6 › b)."))
		case now.Sub(b.LastBackup) > 90*24*time.Hour:
			b.add("backup", LvNote, false, fmt.Sprintf(i18n.T("Letzte Sicherung der Konfiguration vor %d Tagen."), int(now.Sub(b.LastBackup).Hours()/24)))
		}
	}
	b.deepRisks(now)
	sort.SliceStable(b.Risks, func(i, j int) bool { return b.Risks[i].Level > b.Risks[j].Level })
}

func (b *Brief) osRisk(now time.Time) {
	s := SupportFor(b.OSID, b.OSVer)
	if !s.Known {
		return
	}
	name := orStr(b.OS, b.OSID+" "+b.OSVer)
	switch {
	case now.After(s.End) && b.Pro == "true" && s.ExtEnd.After(now):
		b.add("eol", LvNote, false, fmt.Sprintf(i18n.T("%s: Standard-Support seit %s beendet, Updates über %s bis %s."), name, monthYear(s.End), s.Ext, monthYear(s.ExtEnd)))
	case now.After(s.End):
		txt := fmt.Sprintf(i18n.T("%s ohne Support (seit %s)."), name, monthYear(s.End))
		if s.Ext != "" && s.ExtEnd.After(now) {
			txt += " " + fmt.Sprintf(i18n.T("Verlängerung über %s bis %s möglich."), s.Ext, monthYear(s.ExtEnd))
		}
		b.add("eol", LvHigh, false, txt)
	case s.End.Sub(now) < 180*24*time.Hour:
		b.add("eol", LvWarn, false, fmt.Sprintf(i18n.T("%s: Support endet %s."), name, monthYear(s.End)))
	}
}

// SupportText: Zusatz zur OS-Zeile, z. B. „Standard-Support seit 05/2025 beendet, kein Ubuntu Pro“.
func (b *Brief) SupportText(now time.Time) string {
	s := SupportFor(b.OSID, b.OSVer)
	if !s.Known {
		return ""
	}
	if now.After(s.End) {
		t := fmt.Sprintf(i18n.T("Standard-Support seit %s beendet"), monthYear(s.End))
		switch {
		case b.Pro == "true" && s.Ext != "":
			t += ", " + fmt.Sprintf(i18n.T("%s aktiv bis %s"), s.Ext, monthYear(s.ExtEnd))
		case b.Pro == "false" && s.Ext != "":
			t += ", " + fmt.Sprintf(i18n.T("kein %s"), s.Ext)
		}
		return t
	}
	return fmt.Sprintf(i18n.T("Support bis %s"), monthYear(s.End))
}

// ---------------------------------------------------------------- Offene Punkte

func (b *Brief) open(ai *AIResult, f map[string]string) {
	if b.PurpSrc != SrcFact {
		b.Open = append(b.Open, Open{Key: "purpose", Text: i18n.T("Zweck der Maschine bestätigen"), Guess: b.Purpose})
	}
	for _, s := range b.Services {
		if f[s.Key] == "" && (s.Guess || s.Purpose == "") {
			b.Open = append(b.Open, Open{Key: s.Key, Text: fmt.Sprintf(i18n.T("Zweck von %s"), s.Name), Guess: s.Purpose})
		}
	}
	for _, sh := range b.Shares {
		k := "share:" + sh.Name
		if f[k] == "" {
			b.Open = append(b.Open, Open{Key: k, Text: fmt.Sprintf(i18n.T("Zweck der Freigabe %s (%s)"), sh.Name, sh.Path)})
		}
	}
	for _, p := range b.Scripts() {
		k := "cron:" + p
		if f[k] == "" {
			g := ""
			if ai != nil {
				g = ai.Scripts[p]
			}
			b.Open = append(b.Open, Open{Key: k, Text: fmt.Sprintf(i18n.T("Was macht %s?"), p), Guess: g})
		}
	}
	for _, c := range b.Creds {
		k := "cred:" + c.File
		if f[k] == "" && c.Kind != "weak" {
			b.Open = append(b.Open, Open{Key: k, Text: fmt.Sprintf(i18n.T("Zugangsdaten in %s: noch nötig? In einen Tresor verschieben oder Rechte einschränken."), c.File)})
		}
	}
	b.deepOpen(f)
	if ai != nil {
		for _, q := range ai.Open {
			k := "q:" + shortKey(q)
			if f[k] == "" {
				b.Open = append(b.Open, Open{Key: k, Text: q})
			}
		}
	}
}

// Scripts: eigene Skripte aus Cron (nicht aus Systemordnern).
func (b *Brief) Scripts() []string {
	var out []string
	for _, f := range b.Files {
		for _, c := range b.Cron {
			if strings.Contains(c, f) {
				out = addUniq(out, f)
			}
		}
	}
	return out
}

// Notes: bestätigte Antworten zu Freigaben, Skripten und Fragen.
func Notes(b *Brief, f map[string]string) []string {
	var keys []string
	for k := range f {
		if strings.HasPrefix(k, "share:") || strings.HasPrefix(k, "cron:") || strings.HasPrefix(k, "q:") || strings.HasPrefix(k, "cred:") || strings.HasPrefix(k, "note:") {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	var out []string
	for _, k := range keys {
		what := k[strings.IndexByte(k, ':')+1:]
		if strings.HasPrefix(k, "q:") || strings.HasPrefix(k, "note:") {
			out = append(out, f[k])
			continue
		}
		out = append(out, what+": "+f[k])
	}
	return out
}

func shortKey(s string) string {
	var h uint32 = 2166136261
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 16777619
	}
	return strconv.FormatUint(uint64(h), 36)
}

// ---------------------------------------------------------------- Hilfen

var genericPurpose = map[string]bool{"Dashboards": true, "Suchindex / Datenspeicher": true, "Datenbank": true, "Cache": true,
	"Cache / Warteschlange": true, "Reverse-Proxy": true, "Webserver / Reverse-Proxy": true, "Messwerte sammeln": true,
	"Zeitreihen-Datenbank": true, "Logs sammeln": true, "Lastverteiler": true}

var infraPurpose = map[string]bool{"AD-Mitgliedschaft": true, "AD/LDAP-Anmeldung": true, "Container-Laufzeit": true, "Zeitdienst": true,
	"SNMP-Abfrage": true, "Überwachung": true, "Fernwartung": true}

func monthYear(t time.Time) string { return t.Format("01/2006") }

func orStr(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

func contains(xs []string, v string) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

func firstN(xs []string, n int) []string {
	if len(xs) > n {
		return xs[:n]
	}
	return xs
}

// procLabel: „java“ heißt Elasticsearch, wenn ein solcher Container läuft.
func (b *Brief) procLabel(p string) string {
	if p == "java" {
		for _, c := range b.Containers {
			if prod, _, ok := imageProduct(c.Image); ok && c.State == "running" && (prod.Name == "Elasticsearch" || prod.Name == "OpenSearch") {
				return prod.Name
			}
		}
	}
	return prettyProc(p)
}

func prettyProc(p string) string {
	if prod, ok := lookup(p); ok {
		return prod.Name
	}
	if p == "java" {
		return "Java"
	}
	return p
}

// Material: Text für die KI (ohne Hostnamen und Adressen; Auszüge roh,
// der Aufrufer schwärzt Geheimnisse).
func (b *Brief) Material() string {
	var w strings.Builder
	fmt.Fprintf(&w, "Art: %s\nSystem: %s\nPlattform: %s\n", b.Kind, b.OS, b.Platform())
	if b.Kind == KindSwitch {
		fmt.Fprintf(&w, "Modell: %s, Firmware %s, VLANs: %s, Uplinks: %s\n", b.Model, b.Firmware, strings.Join(b.VLANs, ", "), strings.Join(b.Uplinks, "; "))
	}
	if len(b.Roles) > 0 {
		fmt.Fprintf(&w, "Windows-Rollen: %s\n", strings.Join(b.Roles, ", "))
	}
	w.WriteString("Dienste (Schlüssel | Name | Details | Ports):\n")
	for _, s := range b.Services {
		fmt.Fprintf(&w, "- %s | %s | %s | %s\n", s.Key, s.Name, s.Detail, strings.Join(s.Ports, ", "))
	}
	if rest := b.otherRunning(); len(rest) > 0 {
		fmt.Fprintf(&w, "Weitere laufende Dienste: %s\n", strings.Join(firstN(rest, 30), ", "))
	}
	for _, c := range b.Containers {
		fmt.Fprintf(&w, "Container %s: Image %s, %s\n", c.Name, c.Image, c.Status)
	}
	for _, c := range b.Cron {
		fmt.Fprintf(&w, "Cron: %s\n", c)
	}
	for _, t := range b.Tasks {
		fmt.Fprintf(&w, "Aufgabe: %s\n", t)
	}
	for _, s := range b.Shares {
		fmt.Fprintf(&w, "Freigabe %s: %s\n", s.Name, s.Path)
	}
	if len(b.VHosts) > 0 {
		fmt.Fprintf(&w, "Webseiten: %s\n", strings.Join(firstN(b.VHosts, 10), ", "))
	}
	for _, d := range b.Deps {
		fmt.Fprintf(&w, "Abhängigkeit: %s %s\n", d.Role, d.Detail)
	}
	var files []string
	for f := range b.Excerpts {
		files = append(files, f)
	}
	sort.Strings(files)
	for _, f := range files {
		fmt.Fprintf(&w, "\nDatei %s (Anfang):\n%s", f, b.Excerpts[f])
	}
	return w.String()
}
