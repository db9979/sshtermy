package tunnels

import (
	"net"
	"strconv"
	"strings"

	"github.com/db9979/sshtermy/internal/i18n"
)

// Level: Ampel.
type Level int

const (
	Own        Level = iota // grün: eigener Vermittler oder von sshTermy
	Confirmed               // gelb: bekannt und bestätigt
	Unknown                 // rot: unbekannt
	Suspicious              // rot+: sieht nach Reverse-Shell oder verdecktem Kanal aus
)

// RelayRef: ein eigener Vermittler aus sshTermy.
type RelayRef struct {
	Name string
	Base string
	FP   string
}

// Context: was sshTermy über die Verbindung weiß.
type Context struct {
	Relays      []RelayRef
	AutoRelay   bool              // Tunnel zum eigenen Vermittler gelten als bestätigt
	ConnUser    string            // Benutzer, mit dem sshTermy sich anmeldet
	OwnRemote   []int             // eigene Tunnel (F4) mit -R: Port am Server
	Confirmed   map[string]string // Tunnel-ID → Grund (Connection.Facts „tunnel:…“)
	ViaRelay    bool              // sshTermy erreicht die Maschine über einen Vermittler
	ConnHost    string            // Adresse in der Verbindung
	ConnHostIPs []string          // aufgelöste Adressen davon
}

// FactKey: Schlüssel in Connection.Facts für eine Bestätigung.
func FactKey(id string) string { return "tunnel:" + id }

// Rated: Tunnel mit Einordnung.
type Rated struct {
	Tunnel
	Level    Level
	Why      string // kurz: warum diese Farbe
	Note     string // Bestätigung (Grund)
	Lifeline bool   // sshTermy ist gerade darüber verbunden: Abschalten gesperrt
	Toward   string // eigener Vermittler: Name
}

// Classify ordnet alle Funde eines Hosts ein.
func Classify(h Host, c Context) []Rated {
	out := make([]Rated, 0, len(h.Tunnels))
	for _, t := range h.Tunnels {
		out = append(out, Rate(t, h, c))
	}
	return out
}

// Rate ordnet einen Fund ein.
func Rate(t Tunnel, h Host, c Context) Rated {
	r := Rated{Tunnel: t, Level: Unknown, Why: i18n.T("unbekannt")}
	if rel, ok := ownRelay(t, c.Relays); ok {
		r.Toward = rel.Name
		r.Lifeline = c.ViaRelay && t.Tool == "sshTermy-Anker"
		if c.AutoRelay {
			r.Level, r.Why = Own, i18n.T("eigener Vermittler")+" "+rel.Name
		} else {
			r.Why = i18n.T("geht zum eigenen Vermittler, noch nicht bestätigt")
		}
	} else if t.Kind == KindRelay && t.Relay != "" {
		r.Why = i18n.T("Anker zu einem fremden Vermittler")
	}
	if t.Kind == KindInbound && t.User == c.ConnUser && ownRemote(t, c.OwnRemote) {
		r.Level, r.Why = Own, i18n.T("eigener Tunnel aus sshTermy (F4)")
	}
	if len(t.Signs) > 0 && r.Level != Own {
		r.Level, r.Why = Suspicious, SignText(t.Signs)
	}
	if why, ok := c.Confirmed[t.ID]; ok && r.Level != Own {
		r.Level, r.Note = Confirmed, why
		r.Why = i18n.T("bestätigt")
	}
	if !r.Lifeline {
		r.Lifeline = lifeline(t, h, c)
	}
	return r
}

// SignText: Hinweise lesbar.
func SignText(signs []string) string {
	var out []string
	for _, s := range signs {
		switch s {
		case "socket":
			out = append(out, i18n.T("Shell hängt mit Ein- und Ausgabe an einem Netzwerk-Socket"))
		case "covert":
			out = append(out, i18n.T("versteckt Verkehr in DNS oder ICMP"))
		default:
			out = append(out, i18n.T("Befehlszeile wie bei einer Reverse-Shell")+" ("+s+")")
		}
	}
	return strings.Join(out, "; ")
}

func ownRelay(t Tunnel, rels []RelayRef) (RelayRef, bool) {
	if t.Kind != KindRelay || t.Relay == "" {
		return RelayRef{}, false
	}
	h := hostName(t.Relay)
	for _, r := range rels {
		if hostName(r.Base) != h {
			continue
		}
		if t.RelayFP != "" && r.FP != "" && !strings.EqualFold(t.RelayFP, r.FP) {
			continue // gleicher Name, anderes Zertifikat: nicht unserer
		}
		return r, true
	}
	return RelayRef{}, false
}

// hostName: Rechnername aus URL oder host:port, ohne Port, klein.
func hostName(s string) string {
	h := hostOf(s)
	if hh, _, err := net.SplitHostPort(h); err == nil {
		h = hh
	}
	return strings.ToLower(strings.Trim(h, "[]"))
}

func ownRemote(t Tunnel, ports []int) bool {
	if len(ports) == 0 || len(t.Listens) == 0 {
		return false
	}
	for _, l := range t.Listens {
		ok := false
		for _, p := range ports {
			if portOf(l) == itoa(p) {
				ok = true
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

func itoa(n int) string { return strconv.Itoa(n) }

// tailscaleNet: 100.64.0.0/10 und fd7a:115c:a1e0::/48.
var tailscaleNets = mustNets("100.64.0.0/10", "fd7a:115c:a1e0::/48")

func mustNets(cidrs ...string) []*net.IPNet {
	var out []*net.IPNet
	for _, c := range cidrs {
		_, n, err := net.ParseCIDR(c)
		if err == nil {
			out = append(out, n)
		}
	}
	return out
}

// lifeline: läuft die Verbindung von sshTermy über diesen Tunnel?
func lifeline(t Tunnel, h Host, c Context) bool {
	if t.Kind != KindVPN && t.Kind != KindRelay {
		return false
	}
	if t.Tool == "sshTermy-Anker" && c.ViaRelay {
		return true
	}
	host := strings.ToLower(strings.TrimSuffix(c.ConnHost, "."))
	if t.Tool == "Tailscale" && (strings.HasSuffix(host, ".ts.net") || strings.HasSuffix(host, ".beta.tailscale.net")) {
		return true
	}
	ips := append([]string{c.ConnHost}, c.ConnHostIPs...)
	for _, s := range ips {
		ip := net.ParseIP(strings.Trim(s, "[]"))
		if ip == nil {
			continue
		}
		if t.Tool == "Tailscale" {
			for _, n := range tailscaleNets {
				if n.Contains(ip) {
					return true
				}
			}
		}
		for _, f := range t.Ifaces {
			cidr := f
			if i := strings.LastIndexByte(f, ' '); i >= 0 {
				cidr = f[i+1:]
			}
			if _, n, err := net.ParseCIDR(cidr); err == nil && n.Contains(ip) {
				return true
			}
		}
	}
	return false
}

// Counts: grün, gelb, rot (unbekannt + verdächtig), davon verdächtig.
func Counts(rs []Rated) (own, ok, bad, sus int) {
	for _, r := range rs {
		switch r.Level {
		case Own:
			own++
		case Confirmed:
			ok++
		case Unknown:
			bad++
		case Suspicious:
			bad++
			sus++
		}
	}
	return
}

// KindText: Art lesbar.
func KindText(k Kind) string {
	switch k {
	case KindSSH:
		return i18n.T("SSH-Tunnel")
	case KindExpose:
		return i18n.T("ins Internet gestellt")
	case KindProxy:
		return i18n.T("Weiterleitung")
	case KindVPN:
		return "VPN"
	case KindRelay:
		return i18n.T("Vermittler")
	case KindInbound:
		return i18n.T("ssh -R von außen")
	case KindShell:
		return i18n.T("Shell am Socket")
	}
	return string(k)
}

// StartText: wie gestartet, lesbar.
func StartText(s Start) string {
	var t string
	switch s.How {
	case "systemd":
		t = i18n.T("Dienst") + " " + s.Unit
	case "user-systemd":
		t = i18n.T("Benutzer-Dienst") + " " + s.Unit
	case "cron":
		t = "Cron"
		if s.File != "" {
			t += " (" + s.File + ")"
		}
	case "docker":
		t = i18n.T("Container") + " " + orStr(s.Container, s.ID)
	case "service":
		t = i18n.T("Windows-Dienst") + " " + s.Unit
	case "task":
		t = i18n.T("Geplante Aufgabe") + " " + s.Task
	default:
		t = i18n.T("von Hand gestartet")
	}
	if s.Persistent() {
		t += " · " + i18n.T("kommt nach Neustart wieder")
	} else if s.How != "hand" && s.How != "" {
		t += " · " + i18n.T("nicht dauerhaft")
	}
	return t
}

func orStr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
