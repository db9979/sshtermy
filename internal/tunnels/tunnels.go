// Package tunnels: Tunnel auf verwalteten Maschinen aufspüren, einordnen und
// abschalten.
//
// Ein nur lesendes Skript (Linux: ps, ss, cgroup, systemd, cron, Docker;
// Windows: Prozesse, Verbindungen, Dienste, Aufgaben) sammelt Fakten. Hier
// wird daraus eine Liste von Tunneln: ssh -L/-R/-D/-w, autossh, sshuttle,
// cloudflared, ngrok, frp, chisel, bore, rathole, Tailscale, ZeroTier,
// WireGuard, OpenVPN, socat/ncat, der eigene sshTermy-Anker und Shells, die an
// einem Netzwerk-Socket hängen (Reverse-Shell). Jeder Fund sagt, wer ihn
// gestartet hat, wohin er geht, seit wann er läuft und ob er nach einem
// Neustart wiederkommt.
//
// Einordnen (classify.go), Abschalten mit Rückweg (plan.go) und die Karte
// über mehrere Hosts (overview.go) liegen daneben.
package tunnels

import (
	"net"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Kind: Art des Tunnels.
type Kind string

const (
	KindSSH     Kind = "ssh"     // ssh -L/-R/-D/-w, autossh, sshuttle
	KindExpose  Kind = "expose"  // Dienst ins Internet stellen (cloudflared, ngrok, bore …)
	KindProxy   Kind = "proxy"   // Weiterleiter (frp, chisel, rathole, socat …)
	KindVPN     Kind = "vpn"     // Tailscale, ZeroTier, WireGuard, OpenVPN …
	KindRelay   Kind = "relay"   // sshTermy-Anker oder -Vermittler
	KindInbound Kind = "inbound" // jemand hat per ssh -R einen Port auf DIESER Maschine geöffnet
	KindShell   Kind = "shell"   // Shell mit Netzwerk-Socket (Reverse-Shell)
)

// Start: wie der Tunnel gestartet wird und ob er wiederkommt.
type Start struct {
	How       string `json:"how"`                 // systemd, user-systemd, cron, docker, service, task, hand
	Unit      string `json:"unit,omitempty"`      // systemd-Unit oder Windows-Dienst
	Enabled   string `json:"enabled,omitempty"`   // enabled, disabled, static, masked; Windows: Auto, Manual, Disabled
	Restart   string `json:"restart,omitempty"`   // systemd Restart= bzw. Docker-Restart-Policy
	File      string `json:"file,omitempty"`      // Cron-Datei bzw. Unit-Datei
	Line      string `json:"line,omitempty"`      // Cron-Zeile
	Container string `json:"container,omitempty"` // Docker: Name
	ID        string `json:"id,omitempty"`        // Docker: Container-ID
	Task      string `json:"task,omitempty"`      // Windows: geplante Aufgabe
}

// Persistent: kommt der Tunnel nach einem Neustart von selbst wieder?
func (s Start) Persistent() bool {
	switch s.How {
	case "systemd", "user-systemd":
		return s.Enabled == "enabled" || s.Enabled == "enabled-runtime" || s.Enabled == "static" || s.Enabled == "alias"
	case "cron", "task":
		return true
	case "docker":
		return s.Restart != "" && s.Restart != "no"
	case "service":
		return strings.EqualFold(s.Enabled, "Auto") || strings.EqualFold(s.Enabled, "Automatic")
	}
	return false
}

// Tunnel: ein Fund.
type Tunnel struct {
	ID       string    `json:"id"` // Werkzeug|Ziel, bleibt gleich, solange sich das Ziel nicht ändert
	Tool     string    `json:"tool"`
	Kind     Kind      `json:"kind"`
	PID      int       `json:"pid,omitempty"`
	User     string    `json:"user,omitempty"`
	Cmd      string    `json:"cmd,omitempty"` // Befehlszeile, Geheimnisse geschwärzt
	Target   string    `json:"target,omitempty"`
	Forwards []string  `json:"forwards,omitempty"` // -R 8080:localhost:80 …
	Remotes  []string  `json:"remotes,omitempty"`  // offene Verbindungen nach außen
	Listens  []string  `json:"listens,omitempty"`  // lauschende Ports des Prozesses
	Since    time.Time `json:"since,omitempty"`
	Start    Start     `json:"start"`
	Ifaces   []string  `json:"ifaces,omitempty"` // eigene Netzwerkschnittstellen (VPN)
	Config   string    `json:"config,omitempty"` // Konfigurationsdatei aus der Befehlszeile
	Relay    string    `json:"relay,omitempty"`  // Anker/Vermittler: Adresse des Vermittlers
	RelayFP  string    `json:"relay_fp,omitempty"`
	Signs    []string  `json:"signs,omitempty"` // Hinweise auf eine Reverse-Shell oder einen verdeckten Kanal
}

// Iface: Netzwerkschnittstelle eines VPN.
type Iface struct {
	Name string `json:"name"`
	CIDR string `json:"cidr"`
}

// Host: Ergebnis einer Maschine.
type Host struct {
	At      time.Time         `json:"at"`
	Root    bool              `json:"root,omitempty"` // mit root/Administrator gelesen
	Windows bool              `json:"windows,omitempty"`
	NoSS    bool              `json:"no_ss,omitempty"` // ss fehlt: Verbindungen unbekannt
	Tunnels []Tunnel          `json:"tunnels"`
	Ifaces  []Iface           `json:"ifaces,omitempty"`
	SSHD    map[string]string `json:"sshd,omitempty"` // Weiterleitungs-Einstellungen von sshd
}

// Marker steht im Skript; Prozesse mit diesem Text sind das Skript selbst.
const Marker = "SSHTERMY_TUNNELSCAN"

// ---------------------------------------------------------------- bekannte Werkzeuge

type toolInfo struct {
	name string
	kind Kind
}

// known: Programmname (ohne Pfad, ohne .exe) → Werkzeug.
var known = map[string]toolInfo{
	"ssh": {"ssh", KindSSH}, "autossh": {"autossh", KindSSH}, "sshuttle": {"sshuttle", KindSSH}, "plink": {"plink", KindSSH},
	"cloudflared": {"cloudflared", KindExpose}, "ngrok": {"ngrok", KindExpose}, "zrok": {"zrok", KindExpose},
	"bore": {"bore", KindExpose}, "tunnelto": {"tunnelto", KindExpose}, "tmole": {"tunnelmole", KindExpose},
	"frpc": {"frp", KindProxy}, "frps": {"frp (Server)", KindProxy}, "chisel": {"chisel", KindProxy},
	"rathole": {"rathole", KindProxy}, "inlets": {"inlets", KindProxy}, "gost": {"gost", KindProxy},
	"ligolo": {"ligolo", KindProxy}, "ligolo-ng": {"ligolo", KindProxy}, "ligolo-agent": {"ligolo", KindProxy},
	"socat": {"socat", KindProxy}, "ncat": {"ncat", KindProxy}, "nc": {"nc", KindProxy}, "netcat": {"nc", KindProxy},
	"stunnel": {"stunnel", KindProxy}, "stunnel4": {"stunnel", KindProxy}, "microsocks": {"microsocks", KindProxy},
	"3proxy": {"3proxy", KindProxy}, "iodine": {"iodine", KindProxy}, "dnscat": {"dnscat", KindProxy},
	"dnscat2": {"dnscat", KindProxy}, "ptunnel": {"ptunnel", KindProxy}, "ptunnel-ng": {"ptunnel", KindProxy},
	"udp2raw":    {"udp2raw", KindProxy},
	"tailscaled": {"Tailscale", KindVPN}, "zerotier-one": {"ZeroTier", KindVPN}, "zerotier-one_x64": {"ZeroTier", KindVPN},
	"openvpn": {"OpenVPN", KindVPN}, "nebula": {"Nebula", KindVPN}, "netbird": {"NetBird", KindVPN},
	"tincd": {"tinc", KindVPN}, "wireguard-go": {"WireGuard", KindVPN}, "boringtun": {"WireGuard", KindVPN},
	"wireguard": {"WireGuard", KindVPN}, "openconnect": {"OpenConnect", KindVPN}, "vpnc": {"vpnc", KindVPN},
	"sshtermy": {"sshTermy", KindRelay},
}

// covert: Werkzeuge, die Verkehr in DNS/ICMP verstecken.
var covert = map[string]bool{"iodine": true, "dnscat": true, "ptunnel": true, "udp2raw": true}

// ProcRegex: Programmnamen für das Skript (awk/PowerShell).
func ProcRegex() string {
	var ns []string
	for n := range known {
		ns = append(ns, regexp.QuoteMeta(n))
	}
	sort.Strings(ns)
	return "^(" + strings.Join(ns, "|") + ")$"
}

// shellNames: Programme, die als Reverse-Shell an einem Socket hängen können.
const shellNames = "bash|sh|dash|zsh|ksh|ash|busybox|python|python2|python3|perl|php|ruby|lua|node|nc|ncat|socat|telnet|pwsh"

// signsRe: Befehlszeilen, die nach Reverse-Shell aussehen.
var signsRe = []struct {
	re  *regexp.Regexp
	why string
}{
	{regexp.MustCompile(`/dev/(tcp|udp)/`), "/dev/tcp"},
	{regexp.MustCompile(`(^|[\s/])(nc|ncat|netcat)(\.\w+)?\s.*(-e|-c)\s`), "nc -e"},
	{regexp.MustCompile(`pty\.spawn`), "pty.spawn"},
	{regexp.MustCompile(`os\.dup2|dup2\(`), "dup2"},
	{regexp.MustCompile(`mkfifo\s.*\|\s*(nc|ncat|telnet|openssl)`), "mkfifo | nc"},
	{regexp.MustCompile(`socat\s.*exec:.*(sh|bash)`), "socat exec:sh"},
	{regexp.MustCompile(`(?i)Net\.Sockets\.TCPClient`), "TCPClient"},
}

// SuspectPattern: dasselbe als grobes ERE für das Skript.
const SuspectPattern = `/dev/(tcp|udp)/|(^|[ /])(nc|ncat|netcat) .*-[ec] |pty[.]spawn|os[.]dup2|dup2[(]|mkfifo .*[|] *(nc|ncat|telnet|openssl)|socat .*exec:|Net[.]Sockets[.]TCPClient`

// ---------------------------------------------------------------- Einlesen

type proc struct {
	pid, ppid int
	user      string
	age       int // Sekunden, -1 = unbekannt
	args      string
	sock      bool // fd 0 und 1 sind Sockets (rs=)
}

type unitInfo struct {
	enabled, restart, file string
}

type container struct {
	id, name, image, restart string
}

type cronLine struct {
	file, line string
}

type winSvc struct {
	name, state, mode, path string
	pid                     int
}

type winTask struct {
	name, state, action string
}

type estConn struct {
	pid           int
	local, remote string
}

type anchorCfg struct {
	file, base, fp string
}

type raw struct {
	root, windows, noSS bool
	self                map[int]bool
	procs               map[int]*proc
	order               []int
	cgroup              map[int]string
	units               map[string]unitInfo
	est                 []estConn
	lis                 []estConn // remote leer
	crons               []cronLine
	cts                 []container
	ifaces              []Iface
	wgEP                map[string][]string
	anchors             []anchorCfg
	sshd                map[string]string
	svcs                []winSvc
	tasks               []winTask
}

// Parse liest die Ausgabe von LinuxScript bzw. WindowsScript.
func Parse(out string, now time.Time) Host {
	r := raw{self: map[int]bool{}, procs: map[int]*proc{}, cgroup: map[int]string{}, units: map[string]unitInfo{},
		wgEP: map[string][]string{}, sshd: map[string]string{}}
	for _, ln := range strings.Split(out, "\n") {
		ln = strings.TrimRight(ln, "\r")
		k, v, ok := strings.Cut(ln, "=")
		if !ok {
			continue
		}
		f := strings.Split(v, "|")
		switch k {
		case "root":
			r.root = strings.TrimSpace(v) == "1"
		case "windows":
			r.windows = true
		case "noss":
			r.noSS = true
		case "self":
			for _, x := range strings.Fields(v) {
				if n, err := strconv.Atoi(x); err == nil {
					r.self[n] = true
				}
			}
		case "p", "rs":
			if len(f) < 5 {
				continue
			}
			pid, err := strconv.Atoi(strings.TrimSpace(f[0]))
			if err != nil || strings.Contains(v, Marker) {
				continue
			}
			p := r.procs[pid]
			if p == nil {
				p = &proc{pid: pid, age: -1}
				r.procs[pid] = p
				r.order = append(r.order, pid)
			}
			p.ppid, _ = strconv.Atoi(strings.TrimSpace(f[1]))
			p.user = strings.TrimSpace(f[2])
			if a, err := strconv.Atoi(strings.TrimSpace(f[3])); err == nil {
				p.age = a
			}
			p.args = strings.TrimSpace(strings.Join(f[4:], "|"))
			if k == "rs" {
				p.sock = true
			}
		case "cg":
			if len(f) >= 2 {
				if pid, err := strconv.Atoi(f[0]); err == nil {
					r.cgroup[pid] = strings.Join(f[1:], "|")
				}
			}
		case "unit":
			if len(f) >= 4 {
				r.units[f[0]] = unitInfo{enabled: f[1], file: f[2], restart: f[3]}
			}
		case "est", "lis":
			if len(f) < 3 {
				continue
			}
			pid, _ := strconv.Atoi(strings.TrimSpace(f[0]))
			c := estConn{pid: pid, local: strings.TrimSpace(f[1]), remote: strings.TrimSpace(f[2])}
			if k == "est" {
				r.est = append(r.est, c)
			} else {
				r.lis = append(r.lis, c)
			}
		case "cron":
			if len(f) >= 2 {
				r.crons = append(r.crons, cronLine{file: f[0], line: strings.Join(f[1:], "|")})
			}
		case "ct":
			if len(f) >= 4 {
				r.cts = append(r.cts, container{id: f[0], name: strings.TrimPrefix(f[1], "/"), image: f[2], restart: f[3]})
			}
		case "ifa":
			if len(f) >= 2 && f[0] != "" {
				r.ifaces = append(r.ifaces, Iface{Name: strings.TrimSuffix(f[0], ":"), CIDR: f[1]})
			}
		case "wgep":
			if len(f) >= 2 && f[1] != "" && f[1] != "(none)" {
				r.wgEP[f[0]] = append(r.wgEP[f[0]], f[1])
			}
		case "anchor":
			if len(f) >= 2 && f[1] != "" {
				a := anchorCfg{file: f[0], base: f[1]}
				if len(f) >= 3 {
					a.fp = f[2]
				}
				r.anchors = append(r.anchors, a)
			}
		case "sshd":
			if a, b, ok := strings.Cut(strings.TrimSpace(v), " "); ok {
				r.sshd[strings.ToLower(a)] = strings.ToLower(strings.TrimSpace(b))
			}
		case "svc":
			if len(f) >= 5 {
				pid, _ := strconv.Atoi(f[3])
				r.svcs = append(r.svcs, winSvc{name: f[0], state: f[1], mode: f[2], pid: pid, path: strings.Join(f[4:], "|")})
			}
		case "task":
			if len(f) >= 3 {
				r.tasks = append(r.tasks, winTask{name: f[0], state: f[1], action: strings.Join(f[2:], "|")})
			}
		}
	}
	return r.build(now)
}

func (r *raw) build(now time.Time) Host {
	h := Host{At: now, Root: r.root, Windows: r.windows, NoSS: r.noSS, Ifaces: r.ifaces}
	if len(r.sshd) > 0 {
		h.SSHD = r.sshd
	}
	estBy := map[int][]string{}
	for _, c := range r.est {
		if !loopback(c.remote) {
			estBy[c.pid] = addUniq(estBy[c.pid], c.remote)
		}
	}
	lisBy := map[int][]string{}
	for _, c := range r.lis {
		lisBy[c.pid] = addUniq(lisBy[c.pid], c.local)
	}
	used := map[int]bool{}
	for _, pid := range r.order {
		p := r.procs[pid]
		if r.self[pid] || r.self[p.ppid] || used[pid] {
			continue
		}
		t, ok := r.fromProc(p, now)
		if !ok {
			continue
		}
		used[pid] = true
		t.Remotes = estBy[pid]
		t.Listens = lisBy[pid]
		r.start(&t, p)
		h.Tunnels = append(h.Tunnels, t)
	}
	// ssh -R von außen: sshd-Kinder, die lauschen
	h.Tunnels = append(h.Tunnels, r.inbound(now)...)
	// WireGuard im Kernel: kein Prozess, nur Schnittstelle
	h.Tunnels = append(h.Tunnels, r.wireguard(h.Tunnels)...)
	// Windows: Dienste und Aufgaben ohne laufenden Prozess
	h.Tunnels = append(h.Tunnels, r.winIdle(h.Tunnels)...)
	// Container, deren Prozess nicht sichtbar war
	h.Tunnels = append(h.Tunnels, r.idleContainers(h.Tunnels)...)
	for i := range h.Tunnels {
		t := &h.Tunnels[i]
		if t.Kind == KindVPN {
			t.Ifaces = r.vpnIfaces(*t)
		}
		if t.ID == "" {
			t.ID = MakeID(t.Tool, t.Target)
		}
	}
	// Doppelte IDs (zwei ssh mit gleichem Ziel) zusammenhalten, aber unterscheidbar
	seen := map[string]int{}
	for i := range h.Tunnels {
		id := h.Tunnels[i].ID
		seen[id]++
		if n := seen[id]; n > 1 {
			h.Tunnels[i].ID = id + "#" + strconv.Itoa(n)
		}
	}
	sort.SliceStable(h.Tunnels, func(i, j int) bool { return h.Tunnels[i].Kind < h.Tunnels[j].Kind })
	return h
}

// MakeID: Werkzeug|Ziel, klein und ohne Leerraum.
func MakeID(tool, target string) string {
	return strings.ToLower(strings.ReplaceAll(tool+"|"+target, " ", ""))
}

// base: Programmname ohne Pfad und .exe.
func base(arg0 string) string {
	arg0 = strings.Trim(arg0, `"'`)
	if i := strings.LastIndexAny(arg0, `/\`); i >= 0 {
		arg0 = arg0[i+1:]
	}
	arg0 = strings.TrimSuffix(strings.ToLower(arg0), ".exe")
	return arg0
}

// splitArgs: Befehlszeile in Wörter (einfache Anführungszeichen-Regeln).
func splitArgs(s string) []string {
	var out []string
	var cur strings.Builder
	q := rune(0)
	in := false
	for _, r := range s {
		switch {
		case q != 0:
			if r == q {
				q = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '"' || r == '\'':
			q, in = r, true
		case r == ' ' || r == '\t':
			if in {
				out = append(out, cur.String())
				cur.Reset()
				in = false
			}
		default:
			cur.WriteRune(r)
			in = true
		}
	}
	if in {
		out = append(out, cur.String())
	}
	return out
}

func (r *raw) fromProc(p *proc, now time.Time) (Tunnel, bool) {
	args := splitArgs(p.args)
	if len(args) == 0 {
		return Tunnel{}, false
	}
	b := base(args[0])
	// „sshd: alice@pts/0“ und „python3.11“
	if strings.HasPrefix(b, "python") {
		b = "python"
	}
	t := Tunnel{PID: p.pid, User: p.user, Cmd: Redact(p.args)}
	if p.age >= 0 {
		t.Since = now.Add(-time.Duration(p.age) * time.Second).Truncate(time.Second)
	}
	signs := cmdSigns(p.args)
	if p.sock {
		signs = append([]string{"socket"}, signs...)
	}
	info, isKnown := known[b]
	switch {
	case len(signs) > 0 && (p.sock || !isKnown || info.kind == KindProxy):
		t.Tool, t.Kind, t.Signs = b, KindShell, signs
		t.Target = "" // aus den Verbindungen
		r.targetFromEst(&t)
		t.ID = MakeID("shell", t.Target)
		return t, true
	case !isKnown:
		return Tunnel{}, false
	}
	t.Tool, t.Kind = info.name, info.kind
	if covert[b] {
		t.Signs = append(t.Signs, "covert")
	}
	switch b {
	case "ssh", "autossh", "plink":
		dest, fw, tunnel := sshArgs(args[1:], b == "autossh")
		if !tunnel {
			return Tunnel{}, false // gewöhnliche ssh-Sitzung
		}
		t.Target, t.Forwards = dest, fw
	case "sshuttle":
		for i, a := range args {
			if (a == "-r" || a == "--remote") && i+1 < len(args) {
				t.Target = args[i+1]
			} else if strings.HasPrefix(a, "--remote=") {
				t.Target = strings.TrimPrefix(a, "--remote=")
			} else if i > 0 && strings.Contains(a, "/") && !strings.HasPrefix(a, "-") && net.ParseIP(strings.Split(a, "/")[0]) != nil {
				t.Forwards = append(t.Forwards, a)
			}
		}
	case "cloudflared":
		t.Target = "Cloudflare"
		for i, a := range args {
			if a == "--url" && i+1 < len(args) {
				t.Forwards = append(t.Forwards, args[i+1])
			}
			if a == "run" && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				t.Target = "Cloudflare: " + args[i+1]
			}
			if a == "--hostname" && i+1 < len(args) {
				t.Target = "Cloudflare: " + args[i+1]
			}
		}
		if strings.Contains(p.args, "--token") && t.Target == "Cloudflare" {
			t.Target = "Cloudflare (Token)"
		}
	case "ngrok":
		t.Target = "ngrok"
		if len(args) >= 3 && (args[1] == "http" || args[1] == "tcp" || args[1] == "tls") {
			t.Forwards = append(t.Forwards, args[1]+" "+args[2])
		}
	case "bore":
		t.Target = "bore.pub"
		for i, a := range args {
			if a == "--to" && i+1 < len(args) {
				t.Target = args[i+1]
			}
			if a == "local" && i+1 < len(args) {
				t.Forwards = append(t.Forwards, "local "+args[i+1])
			}
		}
	case "chisel":
		if len(args) >= 3 && args[1] == "client" {
			rest := nonFlags(args[2:])
			if len(rest) > 0 {
				t.Target, t.Forwards = hostOf(rest[0]), rest[1:]
			}
		} else if len(args) >= 2 && args[1] == "server" {
			t.Tool = "chisel (Server)"
		}
	case "sshtermy":
		joined := " " + strings.Join(args[1:], " ") + " "
		switch {
		case strings.Contains(joined, " anker ") || strings.Contains(joined, " anchor "):
			t.Tool = "sshTermy-Anker"
		case strings.Contains(joined, " vermittler ") || strings.Contains(joined, " relay "):
			t.Tool = "sshTermy-Vermittler"
			for i, a := range args {
				if a == "--url" && i+1 < len(args) {
					t.Relay = args[i+1]
				}
			}
		default:
			return Tunnel{}, false // sshTermy selbst (Terminal), kein Tunnel
		}
	case "socat", "ncat", "nc":
		rest := nonFlags(args[1:])
		t.Forwards = rest
	}
	t.Config = configArg(args)
	if t.Tool == "sshTermy-Anker" {
		for _, a := range r.anchors {
			t.Relay, t.RelayFP = a.base, a.fp
			if t.Config != "" && a.file == t.Config {
				break
			}
		}
		t.Target = hostOf(t.Relay)
	}
	if t.Target == "" {
		r.targetFromEst(&t)
	}
	return t, true
}

func (r *raw) targetFromEst(t *Tunnel) {
	for _, c := range r.est {
		if c.pid == t.PID && !loopback(c.remote) {
			t.Target = c.remote
			return
		}
	}
}

// sshArgs: Ziel und Weiterleitungen aus einer ssh-Befehlszeile. tunnel =
// ssh öffnet tatsächlich etwas (-L/-R/-D/-w, *Forward, -N).
func sshArgs(args []string, autossh bool) (dest string, fw []string, tunnel bool) {
	withArg := "BbcDEeFIiJLlmOoPpQRSWw"
	if autossh {
		withArg += "M"
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if dest == "" && strings.HasPrefix(a, "-") && len(a) > 1 {
			for j := 1; j < len(a); j++ {
				c := a[j]
				if c == 'N' {
					tunnel = true
				}
				if !strings.ContainsRune(withArg, rune(c)) {
					continue
				}
				val := a[j+1:]
				if val == "" && i+1 < len(args) {
					i++
					val = args[i]
				}
				switch c {
				case 'L', 'R', 'D', 'w':
					fw = append(fw, "-"+string(c)+" "+val)
					tunnel = true
				case 'o':
					k, v, _ := strings.Cut(val, "=")
					if v == "" {
						k, v, _ = strings.Cut(val, " ")
					}
					switch strings.ToLower(k) {
					case "localforward":
						fw, tunnel = append(fw, "-L "+v), true
					case "remoteforward":
						fw, tunnel = append(fw, "-R "+v), true
					case "dynamicforward":
						fw, tunnel = append(fw, "-D "+v), true
					case "tunnel":
						if strings.ToLower(v) != "no" {
							tunnel = true
						}
					}
				}
				break
			}
			continue
		}
		if dest == "" && a != "" && !strings.HasPrefix(a, "-") {
			dest = a
			if autossh || len(args) == i+1 {
				continue
			}
			// Danach steht ein Befehl: kein reiner Tunnel, aber -R/-L zählt trotzdem.
			break
		}
	}
	if i := strings.LastIndex(dest, "@"); i >= 0 {
		dest = dest[i+1:]
	}
	dest = strings.TrimPrefix(dest, "ssh://")
	return dest, fw, tunnel
}

func nonFlags(args []string) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			if !strings.Contains(a, "=") && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") && strings.Contains(a, "-") && flagTakesValue(a) {
				i++
			}
			continue
		}
		out = append(out, a)
	}
	return out
}

func flagTakesValue(f string) bool {
	switch strings.TrimLeft(f, "-") {
	case "auth", "fingerprint", "keepalive", "max-retry-count", "max-retry-interval", "proxy", "header", "hostname", "tls-ca", "tls-cert", "tls-key", "c", "config", "p", "w", "i":
		return true
	}
	return false
}

// configArg: Konfigurationsdatei aus -c/--config/--config-file/--datei.
func configArg(args []string) string {
	for i, a := range args {
		for _, f := range []string{"-c", "--config", "--config-file", "--datei", "-config"} {
			if a == f && i+1 < len(args) {
				if strings.HasPrefix(args[i+1], "/") || strings.Contains(args[i+1], `\`) {
					return args[i+1]
				}
			}
			if strings.HasPrefix(a, f+"=") {
				return strings.TrimPrefix(a, f+"=")
			}
		}
	}
	return ""
}

// hostOf: Host aus URL oder host:port.
func hostOf(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "://"); i >= 0 {
		s = s[i+3:]
	}
	if i := strings.IndexAny(s, "/?#"); i >= 0 {
		s = s[:i]
	}
	if i := strings.LastIndex(s, "@"); i >= 0 {
		s = s[i+1:]
	}
	return s
}

func cmdSigns(args string) []string {
	var out []string
	for _, s := range signsRe {
		if s.re.MatchString(args) {
			out = append(out, s.why)
		}
	}
	return out
}

func loopback(addr string) bool {
	h := addr
	if hh, _, err := net.SplitHostPort(addr); err == nil {
		h = hh
	}
	h = strings.Trim(h, "[]")
	if i := strings.IndexByte(h, '%'); i >= 0 {
		h = h[:i]
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

func addUniq(xs []string, s string) []string {
	for _, x := range xs {
		if x == s {
			return xs
		}
	}
	return append(xs, s)
}

// ---------------------------------------------------------------- Start

// cgUnit: systemd-Unit oder Container aus einer cgroup-Zeile.
func cgUnit(cg string) (how, unit, ctID string) {
	cg = strings.TrimSpace(cg)
	if i := strings.LastIndex(cg, "::"); i >= 0 {
		cg = cg[i+2:]
	} else if i := strings.Index(cg, ":/"); i >= 0 {
		cg = cg[i+1:]
	}
	parts := strings.Split(cg, "/")
	for i := len(parts) - 1; i >= 0; i-- {
		p := parts[i]
		switch {
		case strings.HasPrefix(p, "docker-") && strings.HasSuffix(p, ".scope"):
			return "docker", "", strings.TrimSuffix(strings.TrimPrefix(p, "docker-"), ".scope")
		case strings.HasPrefix(p, "libpod-") && strings.HasSuffix(p, ".scope"):
			return "docker", "", strings.TrimSuffix(strings.TrimPrefix(p, "libpod-"), ".scope")
		case i > 0 && parts[i-1] == "docker" && len(p) >= 12:
			return "docker", "", p
		case strings.HasSuffix(p, ".service"):
			if strings.HasPrefix(p, "user@") {
				continue
			}
			if strings.Contains(cg, "/user@") {
				return "user-systemd", p, ""
			}
			if p == "cron.service" || p == "crond.service" || p == "cronie.service" {
				return "cron", p, ""
			}
			if p == "ssh.service" || p == "sshd.service" {
				return "hand", "", "" // in einer SSH-Sitzung gestartet (ohne logind)
			}
			return "systemd", p, ""
		case strings.HasPrefix(p, "session-") && strings.HasSuffix(p, ".scope"):
			return "hand", "", ""
		}
	}
	return "", "", ""
}

func (r *raw) start(t *Tunnel, p *proc) {
	if r.windows {
		for _, s := range r.svcs {
			if s.pid != 0 && s.pid == p.pid {
				t.Start = Start{How: "service", Unit: s.name, Enabled: s.mode}
				return
			}
		}
		for _, k := range r.tasks {
			if strings.Contains(strings.ToLower(k.action), strings.ToLower(base(splitArgs(p.args)[0]))) {
				t.Start = Start{How: "task", Task: k.name, Enabled: k.state}
				return
			}
		}
		t.Start = Start{How: "hand"}
		return
	}
	how, unit, ct := cgUnit(r.cgroup[p.pid])
	switch how {
	case "systemd", "user-systemd":
		u := r.units[unit]
		t.Start = Start{How: how, Unit: unit, Enabled: u.enabled, Restart: u.restart, File: u.file}
		return
	case "docker":
		t.Start = Start{How: "docker", ID: shortID(ct)}
		for _, c := range r.cts {
			if strings.HasPrefix(ct, c.id) || strings.HasPrefix(c.id, shortID(ct)) {
				t.Start.Container, t.Start.Restart, t.Start.ID = c.name, c.restart, c.id
			}
		}
		return
	}
	// Cron: Zeile nennt das Programm
	args := splitArgs(p.args)
	b := base(args[0])
	for _, c := range r.crons {
		if cronMatches(c.line, b, t.Target) {
			t.Start = Start{How: "cron", File: c.file, Line: c.line}
			return
		}
	}
	if how == "cron" {
		t.Start = Start{How: "cron"}
		return
	}
	t.Start = Start{How: "hand"}
}

func cronMatches(line, prog, target string) bool {
	l := strings.ToLower(line)
	if !regexp.MustCompile(`(^|[\s/])` + regexp.QuoteMeta(prog) + `(\s|$)`).MatchString(l) {
		return false
	}
	return target == "" || prog != "ssh" && prog != "autossh" || strings.Contains(l, strings.ToLower(target))
}

func shortID(id string) string {
	if len(id) > 12 {
		return id[:12]
	}
	return id
}

// inbound: sshd-Kinder mit lauschendem Port = ssh -R von außen.
func (r *raw) inbound(now time.Time) []Tunnel {
	ports := map[string]bool{}
	for _, p := range strings.Fields(r.sshd["port"]) {
		ports[p] = true
	}
	if len(ports) == 0 {
		ports["22"] = true
	}
	// Hauptprozess: lauscht auf einem sshd-Port
	main := map[int]bool{}
	for _, c := range r.lis {
		if p := r.procs[c.pid]; p != nil && isSSHD(p.args) && ports[portOf(c.local)] {
			main[c.pid] = true
		}
	}
	by := map[int][]string{}
	var pids []int
	for _, c := range r.lis {
		p := r.procs[c.pid]
		if p == nil || !isSSHD(p.args) || main[c.pid] || ports[portOf(c.local)] {
			continue
		}
		if _, ok := by[c.pid]; !ok {
			pids = append(pids, c.pid)
		}
		by[c.pid] = addUniq(by[c.pid], c.local)
	}
	var out []Tunnel
	for _, pid := range pids {
		p := r.procs[pid]
		user := p.user
		if u := sshdUser(p.args); u != "" {
			user = u
		}
		t := Tunnel{Tool: "sshd", Kind: KindInbound, PID: pid, User: user, Cmd: p.args, Listens: by[pid], Start: Start{How: "hand"}}
		for _, l := range by[pid] {
			t.Forwards = append(t.Forwards, "-R "+l)
		}
		if p.age >= 0 {
			t.Since = now.Add(-time.Duration(p.age) * time.Second).Truncate(time.Second)
		}
		var ps []string
		for _, l := range by[pid] {
			ps = addUniq(ps, portOf(l))
		}
		t.Target = user + ":" + strings.Join(ps, ",")
		t.ID = MakeID("sshd-in", t.Target)
		out = append(out, t)
	}
	return out
}

func isSSHD(args string) bool {
	a := strings.TrimSpace(args)
	return strings.HasPrefix(a, "sshd") || strings.HasPrefix(a, "/usr/sbin/sshd") || strings.HasPrefix(a, "sshd-session")
}

// sshdUser: „sshd: alice@pts/0“, „sshd-session: alice“, „sshd: alice@notty“.
func sshdUser(args string) string {
	_, rest, ok := strings.Cut(args, ": ")
	if !ok {
		return ""
	}
	u := strings.Fields(rest)
	if len(u) == 0 {
		return ""
	}
	n := u[0]
	if i := strings.IndexByte(n, '@'); i >= 0 {
		n = n[:i]
	}
	if n == "[priv]" || n == "[listener]" || n == "[accepted]" || n == "[net]" {
		return ""
	}
	return n
}

func portOf(addr string) string {
	if i := strings.LastIndexByte(addr, ':'); i >= 0 {
		return addr[i+1:]
	}
	return addr
}

// wireguard: Schnittstellen wg*, die kein Prozess erklärt.
func (r *raw) wireguard(have []Tunnel) []Tunnel {
	var out []Tunnel
	for _, t := range have {
		if t.Tool == "WireGuard" {
			return nil
		}
	}
	seen := map[string]bool{}
	for _, f := range r.ifaces {
		if !strings.HasPrefix(f.Name, "wg") || seen[f.Name] {
			continue
		}
		seen[f.Name] = true
		t := Tunnel{Tool: "WireGuard", Kind: KindVPN, Target: f.Name, Remotes: r.wgEP[f.Name], Start: Start{How: "hand"}}
		unit := "wg-quick@" + f.Name + ".service"
		if u, ok := r.units[unit]; ok {
			t.Start = Start{How: "systemd", Unit: unit, Enabled: u.enabled, File: u.file}
		}
		t.Config = "/etc/wireguard/" + f.Name + ".conf"
		out = append(out, t)
	}
	return out
}

// winIdle: Windows-Dienste/Aufgaben für Tunnel, deren Prozess nicht läuft.
func (r *raw) winIdle(have []Tunnel) []Tunnel {
	var out []Tunnel
	for _, s := range r.svcs {
		running := false
		for _, t := range have {
			if t.Start.Unit == s.name {
				running = true
			}
		}
		if running || strings.EqualFold(s.mode, "Disabled") {
			continue
		}
		args := splitArgs(s.path)
		if len(args) == 0 {
			continue
		}
		info, ok := known[base(args[0])]
		if !ok {
			continue
		}
		out = append(out, Tunnel{Tool: info.name, Kind: info.kind, Cmd: Redact(s.path), Target: "(" + s.state + ")",
			Start: Start{How: "service", Unit: s.name, Enabled: s.mode}, ID: MakeID(info.name, "svc:"+s.name)})
	}
	return out
}

// idleContainers: Tunnel-Container ohne sichtbaren Prozess (ohne root).
func (r *raw) idleContainers(have []Tunnel) []Tunnel {
	var out []Tunnel
	for _, c := range r.cts {
		found := false
		for _, t := range have {
			if t.Start.ID != "" && strings.HasPrefix(c.id, t.Start.ID) {
				found = true
			}
		}
		if found {
			continue
		}
		tool, kind := imageTool(c.image)
		out = append(out, Tunnel{Tool: tool, Kind: kind, Target: "Container " + c.name,
			Start: Start{How: "docker", Container: c.name, ID: c.id, Restart: c.restart}, Cmd: c.image})
	}
	return out
}

func imageTool(img string) (string, Kind) {
	l := strings.ToLower(img)
	for _, k := range []string{"cloudflared", "ngrok", "frpc", "frps", "chisel", "tailscale", "wireguard", "zerotier", "openvpn", "rathole", "bore", "gost", "autossh", "inlets", "netbird", "nebula"} {
		if strings.Contains(l, k) {
			n := k
			if k == "tailscale" {
				n = "tailscaled"
			}
			if k == "zerotier" {
				n = "zerotier-one"
			}
			if info, ok := known[n]; ok {
				return info.name, info.kind
			}
			return k, KindProxy
		}
	}
	return img, KindProxy
}

// vpnIfaces: Schnittstellen, die zu einem VPN gehören.
func (r *raw) vpnIfaces(t Tunnel) []string {
	var out []string
	for _, f := range r.ifaces {
		n := strings.ToLower(f.Name)
		ok := false
		switch t.Tool {
		case "Tailscale":
			ok = strings.HasPrefix(n, "tailscale")
		case "ZeroTier":
			ok = strings.HasPrefix(n, "zt") || strings.Contains(n, "zerotier")
		case "WireGuard":
			ok = n == strings.ToLower(t.Target) || strings.Contains(n, "wireguard")
		case "OpenVPN", "OpenConnect", "vpnc":
			ok = strings.HasPrefix(n, "tun") || strings.HasPrefix(n, "tap") || strings.Contains(n, "openvpn")
		case "Nebula":
			ok = strings.HasPrefix(n, "nebula")
		case "NetBird":
			ok = strings.HasPrefix(n, "wt") || strings.Contains(n, "netbird")
		}
		if ok {
			out = addUniq(out, f.Name+" "+f.CIDR)
		}
	}
	return out
}

// ---------------------------------------------------------------- Geheimnisse

var (
	secretFlag = regexp.MustCompile(`(?i)(--?[\w-]*(token|secret|password|passwd|pass|auth|key|credential)[\w-]*)([ =])("[^"]*"|'[^']*'|\S+)`)
	longBlob   = regexp.MustCompile(`[A-Za-z0-9_\-+/=.]{40,}`)
	urlCreds   = regexp.MustCompile(`(://[^/\s:@]+:)[^@\s/]+@`)
)

// Redact schwärzt Tokens und Passwörter in einer Befehlszeile.
func Redact(s string) string {
	s = secretFlag.ReplaceAllString(s, "$1$3***")
	s = urlCreds.ReplaceAllString(s, "${1}***@")
	s = longBlob.ReplaceAllStringFunc(s, func(b string) string {
		if strings.Contains(b, "/") && !strings.ContainsAny(b, "+=") {
			return b // Pfad
		}
		return "***"
	})
	if len(s) > 400 {
		s = s[:400] + "…"
	}
	return s
}
