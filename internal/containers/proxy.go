package containers

import (
	"encoding/json"
	"regexp"
	"sort"
	"strings"
)

// Proxy-Karte: welche Domains über welchen Reverse-Proxy bei welchem
// Container landen und welche Netze sie teilen. Gelesen werden Labels und
// Umgebung (Traefik, caddy-docker-proxy, nginx-proxy, SWAG) und die
// Konfiguration in den Proxy-Containern (Caddyfile, nginx-Dateien, auch
// Nginx Proxy Manager und SWAG). Alles nur lesend.

// MapScript: inspect aller laufenden Container (ein JSON-Feld).
func MapScript(runtime string, sudo bool) string {
	b := runtime
	if sudo {
		b = "sudo -n " + runtime
	}
	return `ids=$(` + b + ` ps -q 2>&1) || { echo "$ids"; exit 0; }
[ -z "$ids" ] && { echo '[]'; exit 0; }
` + b + ` inspect $ids 2>&1
`
}

// MapNode: ein laufender Container für die Karte.
type MapNode struct {
	Name     string
	Service  string
	Project  string
	Image    string
	Labels   map[string]string
	Env      map[string]string
	Networks []NetInfo
	Ports    map[string]string // „80/tcp“ → „8080“ (Host-Port, leer = nur intern)
	Kind     string            // traefik, caddy, nginx, npm, swag, nginx-proxy oder ""
}

// ParseMapNodes liest die inspect-Ausgabe von MapScript.
func ParseMapNodes(out string) ([]MapNode, error) {
	out = strings.TrimSpace(out)
	if i := strings.Index(out, "["); i > 0 {
		out = out[i:]
	}
	var list []struct {
		Name   string
		Config struct {
			Image  string
			Env    []string
			Labels map[string]string
		}
		NetworkSettings struct {
			Ports    map[string][]struct{ HostIp, HostPort string }
			Networks map[string]struct {
				IPAddress string
				Aliases   []string
				DNSNames  []string
			}
		}
	}
	if err := json.Unmarshal([]byte(out), &list); err != nil {
		msg := strings.TrimSpace(strings.SplitN(out, "\n", 2)[0])
		if msg == "" {
			msg = err.Error()
		}
		return nil, errString(msg)
	}
	var nodes []MapNode
	for _, c := range list {
		n := MapNode{Name: strings.TrimPrefix(c.Name, "/"), Image: c.Config.Image, Labels: c.Config.Labels, Env: map[string]string{}, Ports: map[string]string{}}
		if n.Labels == nil {
			n.Labels = map[string]string{}
		}
		n.Service, n.Project = n.Labels["com.docker.compose.service"], n.Labels["com.docker.compose.project"]
		for _, e := range c.Config.Env {
			k, v, _ := strings.Cut(e, "=")
			n.Env[k] = v
		}
		for name, v := range c.NetworkSettings.Networks {
			n.Networks = append(n.Networks, NetInfo{Name: name, IP: v.IPAddress, Aliases: uniq(append(append([]string{}, v.Aliases...), v.DNSNames...))})
		}
		sort.Slice(n.Networks, func(i, j int) bool { return n.Networks[i].Name < n.Networks[j].Name })
		for p, hs := range c.NetworkSettings.Ports {
			host := ""
			if len(hs) > 0 {
				host = hs[0].HostPort
			}
			n.Ports[p] = host
		}
		n.Kind = proxyKind(n.Image)
		nodes = append(nodes, n)
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].Name < nodes[j].Name })
	return nodes, nil
}

type errString string

func (e errString) Error() string { return string(e) }

func proxyKind(image string) string {
	im := strings.ToLower(image)
	switch {
	case strings.Contains(im, "traefik"):
		return "traefik"
	case strings.Contains(im, "nginx-proxy-manager"):
		return "npm"
	case strings.Contains(im, "nginx-proxy") || strings.Contains(im, "jwilder/nginx"):
		return "nginx-proxy"
	case strings.Contains(im, "linuxserver/swag"):
		return "swag"
	case strings.Contains(im, "caddy"):
		return "caddy"
	case strings.Contains(im, "nginx") || strings.Contains(im, "openresty"):
		return "nginx"
	}
	return ""
}

// ConfigScript: Konfiguration der Proxy-Container lesen (cat, nur lesend).
// Jede Datei beginnt mit „@@file name“.
func ConfigScript(runtime string, sudo bool, nodes []MapNode) string {
	b := runtime
	if sudo {
		b = "sudo -n " + runtime
	}
	var sb strings.Builder
	for _, n := range nodes {
		var paths string
		switch n.Kind {
		case "caddy":
			if n.Labels["caddy"] != "" || strings.Contains(strings.ToLower(n.Image), "docker-proxy") {
				continue // caddy-docker-proxy: alles steht in den Labels
			}
			paths = "/etc/caddy/Caddyfile /config/Caddyfile /srv/Caddyfile"
		case "nginx", "nginx-proxy", "swag", "npm":
			paths = "/etc/nginx/conf.d/*.conf /etc/nginx/sites-enabled/* /config/nginx/site-confs/* /config/nginx/proxy-confs/*.conf /data/nginx/proxy_host/*.conf"
		default:
			continue
		}
		sb.WriteString("echo '@@file " + n.Name + "'\n")
		sb.WriteString(b + " exec " + q(n.Name) + " sh -c 'for f in " + paths + "; do [ -f \"$f\" ] && cat \"$f\" && echo; done' 2>/dev/null\n")
	}
	return sb.String()
}

// Route: Domain → Proxy → Ziel.
type Route struct {
	Domain   string
	Proxy    string // Name des Proxy-Containers ("" = unbekannt)
	Via      string // traefik, caddy, nginx, … (woher die Route stammt)
	Target   string // Name des Ziel-Containers ("" = nicht gefunden)
	Upstream string // wie in der Konfiguration („web:80“)
	Port     string // Ziel-Port
	Exposed  string // Ziel ist zusätzlich direkt auf diesem Host-Port erreichbar
}

// Map: alles für die Karte.
type Map struct {
	Nodes  []MapNode
	Routes []Route
}

var (
	traefikHost = regexp.MustCompile("Host(?:SNI)?\\(([^)]*)\\)")
	quoted      = regexp.MustCompile("[`\"']([^`\"']+)[`\"']")
	traefikRule = regexp.MustCompile(`^traefik\.(?:http|tcp)\.routers\.([^.]+)\.rule$`)
	traefikPort = regexp.MustCompile(`^traefik\.http\.services\.[^.]+\.loadbalancer\.server\.port$`)
	caddyLabel  = regexp.MustCompile(`^caddy(_\d+)?$`)
	upstreamsRx = regexp.MustCompile(`\{\{\s*upstreams\s*(?:https?\s+)?(\d*)\s*\}\}`)
)

// BuildMap setzt die Routen aus Labels, Umgebung und Proxy-Konfiguration
// zusammen. configs: Name des Proxy-Containers → Inhalt seiner Dateien.
func BuildMap(nodes []MapNode, configs map[string]string) Map {
	m := Map{Nodes: nodes}
	first := func(kind ...string) string {
		for _, n := range nodes {
			for _, k := range kind {
				if n.Kind == k {
					return n.Name
				}
			}
		}
		return ""
	}
	for _, n := range nodes {
		// Traefik
		if n.Labels["traefik.enable"] != "false" {
			port := ""
			for k, v := range n.Labels {
				if traefikPort.MatchString(k) {
					port = v
				}
			}
			var rks []string
			for k := range n.Labels {
				if traefikRule.MatchString(k) {
					rks = append(rks, k)
				}
			}
			sort.Strings(rks)
			for _, k := range rks {
				for _, h := range traefikHosts(n.Labels[k]) {
					m.Routes = append(m.Routes, Route{Domain: h, Proxy: first("traefik"), Via: "traefik", Target: n.Name, Port: port})
				}
			}
		}
		// caddy-docker-proxy: caddy=a.de, b.de · caddy.reverse_proxy={{upstreams 80}}
		var cks []string
		for k := range n.Labels {
			if caddyLabel.MatchString(k) {
				cks = append(cks, k)
			}
		}
		sort.Strings(cks)
		for _, k := range cks {
			port := ""
			if mm := upstreamsRx.FindStringSubmatch(n.Labels[k+".reverse_proxy"]); mm != nil {
				port = mm[1]
			}
			for _, h := range splitHosts(n.Labels[k]) {
				m.Routes = append(m.Routes, Route{Domain: h, Proxy: first("caddy"), Via: "caddy", Target: n.Name, Port: port})
			}
		}
		// nginx-proxy / acme-companion
		if vh := n.Env["VIRTUAL_HOST"]; vh != "" {
			for _, h := range splitHosts(vh) {
				m.Routes = append(m.Routes, Route{Domain: h, Proxy: first("nginx-proxy", "nginx"), Via: "nginx-proxy", Target: n.Name, Port: n.Env["VIRTUAL_PORT"]})
			}
		}
		// SWAG auto-proxy
		if n.Labels["swag"] == "enable" {
			hs := splitHosts(n.Labels["swag_url"])
			if len(hs) == 0 {
				hs = []string{n.Name + ".*"}
			}
			for _, h := range hs {
				m.Routes = append(m.Routes, Route{Domain: h, Proxy: first("swag"), Via: "swag", Target: n.Name, Port: n.Labels["swag_port"]})
			}
		}
	}
	var proxies []string
	for p := range configs {
		proxies = append(proxies, p)
	}
	sort.Strings(proxies)
	for _, p := range proxies {
		kind := ""
		for _, n := range nodes {
			if n.Name == p {
				kind = n.Kind
			}
		}
		var rs []Route
		if kind == "caddy" {
			rs = ParseCaddyfile(configs[p])
		} else {
			rs = ParseNginx(configs[p])
		}
		for _, r := range rs {
			r.Proxy, r.Via = p, kind
			m.Routes = append(m.Routes, r)
		}
	}
	m.resolve()
	return m
}

func traefikHosts(rule string) []string {
	var out []string
	for _, mm := range traefikHost.FindAllStringSubmatch(rule, -1) {
		for _, q := range quoted.FindAllStringSubmatch(mm[1], -1) {
			out = append(out, q[1])
		}
	}
	return uniq(out)
}

func splitHosts(s string) []string {
	return uniq(strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' }))
}

// resolve: Upstream („web:80“, „http://172.18.0.4:3000“, „localhost:8080“)
// einem Container zuordnen, Ports ergänzen, Doppeltes entfernen.
func (m *Map) resolve() {
	byName := map[string]string{}
	byIP := map[string]string{}
	byHostPort := map[string]string{}
	for _, n := range m.Nodes {
		byName[n.Name] = n.Name
		if n.Service != "" {
			if _, ok := byName[n.Service]; !ok {
				byName[n.Service] = n.Name
			}
		}
		for _, nw := range n.Networks {
			if nw.IP != "" {
				byIP[nw.IP] = n.Name
			}
			for _, a := range nw.Aliases {
				if _, ok := byName[a]; !ok {
					byName[a] = n.Name
				}
			}
		}
		for _, hp := range n.Ports {
			if hp != "" {
				byHostPort[hp] = n.Name
			}
		}
	}
	seen := map[string]bool{}
	var out []Route
	for _, r := range m.Routes {
		if r.Target == "" && r.Upstream != "" {
			host, port := splitUpstream(r.Upstream)
			if r.Port == "" {
				r.Port = port
			}
			switch {
			case byName[host] != "":
				r.Target = byName[host]
			case byIP[host] != "":
				r.Target = byIP[host]
			case isLocal(host) && byHostPort[port] != "":
				r.Target = byHostPort[port]
			}
		}
		if r.Target != "" {
			for _, n := range m.Nodes {
				if n.Name == r.Target {
					r.Exposed = exposed(n, r.Port)
				}
			}
		}
		k := r.Domain + "|" + r.Proxy + "|" + r.Target + "|" + r.Upstream
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, r)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Domain < out[j].Domain })
	m.Routes = out
}

// exposed: veröffentlichter Host-Port des Ziels (der Weg am Proxy vorbei).
func exposed(n MapNode, port string) string {
	var hs []string
	for p, hp := range n.Ports {
		if hp == "" {
			continue
		}
		if port == "" || strings.HasPrefix(p, port+"/") {
			hs = append(hs, hp)
		}
	}
	sort.Strings(hs)
	return strings.Join(uniq(hs), ",")
}

func isLocal(h string) bool {
	switch h {
	case "localhost", "127.0.0.1", "::1", "host.docker.internal", "172.17.0.1", "0.0.0.0":
		return true
	}
	return false
}

func splitUpstream(u string) (host, port string) {
	u = strings.TrimSpace(u)
	if i := strings.Index(u, "://"); i >= 0 {
		u = u[i+3:]
	}
	if i := strings.IndexAny(u, "/ ;"); i >= 0 {
		u = u[:i]
	}
	if strings.HasPrefix(u, "[") { // IPv6
		if i := strings.Index(u, "]"); i > 0 {
			host, port = u[1:i], strings.TrimPrefix(u[i+1:], ":")
			return
		}
	}
	host, port, ok := strings.Cut(u, ":")
	if !ok {
		port = ""
	}
	return host, port
}

// ParseCaddyfile: „a.de, b.de { … reverse_proxy web:80 … }“.
func ParseCaddyfile(s string) []Route {
	var out []Route
	depth := 0
	var sites []string
	for _, raw := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		line := strings.TrimSpace(raw)
		if i := strings.Index(line, " #"); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if depth == 0 && strings.HasSuffix(line, "{") {
			head := strings.TrimSpace(strings.TrimSuffix(line, "{"))
			sites = nil
			if head != "" && !strings.HasPrefix(head, "(") {
				for _, h := range splitHosts(head) {
					h = strings.TrimPrefix(strings.TrimPrefix(h, "https://"), "http://")
					if h != "" && !strings.HasPrefix(h, ":") {
						sites = append(sites, h)
					}
				}
			}
		} else if depth > 0 && len(sites) > 0 {
			f := strings.Fields(line)
			if len(f) >= 2 && f[0] == "reverse_proxy" {
				for _, up := range f[1:] {
					if up == "{" || strings.HasPrefix(up, "/") || strings.HasPrefix(up, "@") || strings.HasPrefix(up, "*") {
						continue
					}
					for _, h := range sites {
						out = append(out, Route{Domain: h, Upstream: up})
					}
					break
				}
			}
		}
		depth += strings.Count(line, "{") - strings.Count(line, "}")
		if depth < 0 {
			depth = 0
		}
	}
	return out
}

var (
	ngServerName = regexp.MustCompile(`^server_name\s+([^;]+);`)
	ngProxyPass  = regexp.MustCompile(`(?:^|[\s{])proxy_pass\s+([^;]+);`)
	ngUpstream   = regexp.MustCompile(`^upstream\s+(\S+)\s*\{`)
	ngServer     = regexp.MustCompile(`^server\s+([^;\s]+)`)
	ngSet        = regexp.MustCompile(`^set\s+\$(server|port|forward_host|upstream_app|upstream_port)\s+"?([^";]+)"?;`)
)

// ParseNginx: server_name + proxy_pass je server-Block, auch upstream-Blöcke
// und die Variablen von Nginx Proxy Manager ($server/$port) und SWAG
// ($upstream_app/$upstream_port).
func ParseNginx(s string) []Route {
	ups := map[string]string{}
	// erst die upstream-Blöcke
	cur := ""
	for _, raw := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		line := strings.TrimSpace(raw)
		if m := ngUpstream.FindStringSubmatch(line); m != nil {
			cur = m[1]
			continue
		}
		if cur != "" {
			if m := ngServer.FindStringSubmatch(line); m != nil && ups[cur] == "" {
				ups[cur] = m[1]
			}
			if strings.HasPrefix(line, "}") {
				cur = ""
			}
		}
	}
	var out []Route
	depth, srvDepth := 0, -1
	var names []string
	vars := map[string]string{}
	var passes []string
	flush := func() {
		for _, p := range passes {
			up := expandNginx(p, vars, ups)
			for _, n := range names {
				out = append(out, Route{Domain: n, Upstream: up})
			}
		}
		names, passes, vars = nil, nil, map[string]string{}
	}
	for _, raw := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		line := strings.TrimSpace(raw)
		if i := strings.Index(line, "#"); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		if line == "" {
			continue
		}
		if srvDepth < 0 && (line == "server {" || line == "server{" || (strings.HasPrefix(line, "server") && strings.HasSuffix(line, "{") && strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, "server"), "{")) == "")) {
			srvDepth = depth
		} else if srvDepth >= 0 {
			if m := ngServerName.FindStringSubmatch(line); m != nil {
				for _, n := range strings.Fields(m[1]) {
					if n != "_" && n != "localhost" && !strings.HasPrefix(n, "~") {
						names = append(names, n)
					}
				}
			}
			if m := ngProxyPass.FindStringSubmatch(line); m != nil {
				passes = append(passes, strings.TrimSpace(m[1]))
			}
			if m := ngSet.FindStringSubmatch(line); m != nil {
				vars[m[1]] = m[2]
			}
		}
		depth += strings.Count(line, "{") - strings.Count(line, "}")
		if srvDepth >= 0 && depth <= srvDepth {
			flush()
			srvDepth = -1
		}
	}
	return out
}

func expandNginx(p string, vars, ups map[string]string) string {
	p = strings.TrimPrefix(strings.TrimPrefix(p, "http://"), "https://")
	p = strings.TrimPrefix(p, "$forward_scheme://")
	p = strings.TrimPrefix(p, "$upstream_proto://")
	for k, v := range vars {
		p = strings.ReplaceAll(p, "$"+k, v)
	}
	host, _, _ := strings.Cut(p, "/")
	if i := strings.Index(host, "$"); i > 0 {
		host = host[:i]
	}
	if u, ok := ups[host]; ok {
		return u
	}
	return host
}

// Peers: Container, die mit n mindestens ein Netz teilen (je Netz).
func (m Map) Peers(name string) map[string][]string {
	out := map[string][]string{}
	var mine []NetInfo
	for _, n := range m.Nodes {
		if n.Name == name {
			mine = n.Networks
		}
	}
	for _, nw := range mine {
		for _, n := range m.Nodes {
			if n.Name == name {
				continue
			}
			for _, o := range n.Networks {
				if o.Name == nw.Name {
					out[nw.Name] = append(out[nw.Name], n.Name)
				}
			}
		}
	}
	return out
}

// NetworkMembers: Netz → Container (sortiert).
func (m Map) NetworkMembers() ([]string, map[string][]string) {
	out := map[string][]string{}
	for _, n := range m.Nodes {
		for _, nw := range n.Networks {
			out[nw.Name] = append(out[nw.Name], n.Name)
		}
	}
	var names []string
	for k := range out {
		names = append(names, k)
	}
	sort.Strings(names)
	return names, out
}
