// Package netconns liest die Netzwerkverbindungen eines Rechners (Server über
// SSH oder WinRM, lokaler Rechner) und wertet sie aus: wer mit wem redet,
// Raten je Verbindung, Zustände, passive Gesundheitsbefunde, Klartext-
// Protokolle, Container-Zuordnung.
//
// Idee aus rustnet (github.com/domcyrus/rustnet, Apache-2.0). rustnet schneidet
// Pakete mit (pcap/eBPF, root); hier kommt alles aus dem, was das System
// ohnehin anbietet: Linux `ss -tunapi`, /proc/net/snmp, /proc/net/netstat,
// /proc/net/dev; BSD/macOS `lsof`; Windows Get-NetTCPConnection und
// Leistungszähler. Auf dem Server wird nichts installiert und nichts
// verändert.
package netconns

import (
	"net"
	"strconv"
	"strings"
	"time"
)

// Normierte Zustände (Schreibweise wie ss).
const (
	StEstab     = "ESTAB"
	StListen    = "LISTEN"
	StSynSent   = "SYN-SENT"
	StSynRecv   = "SYN-RECV"
	StFinWait1  = "FIN-WAIT-1"
	StFinWait2  = "FIN-WAIT-2"
	StTimeWait  = "TIME-WAIT"
	StCloseWait = "CLOSE-WAIT"
	StLastAck   = "LAST-ACK"
	StClosing   = "CLOSING"
	StClose     = "CLOSE"
	StUnconn    = "UNCONN" // UDP ohne Gegenstelle
)

// Conn: ein Socket.
type Conn struct {
	Proto     string // tcp, udp
	State     string
	LocalIP   string
	LocalPort int
	PeerIP    string // "" = keine Gegenstelle (lauscht/UDP)
	PeerPort  int
	PID       int
	Proc      string
	RecvQ     int
	SendQ     int
	// Nur Linux (ss -i), sonst 0.
	BytesRecv  int64
	BytesAcked int64
	SegsOut    int64
	Retrans    int64 // insgesamt neu übertragene Segmente
	RTT        float64
	Container  string
}

// Key: gleich bleibend über die Abfragen.
func (c Conn) Key() string {
	return c.Proto + "|" + c.LocalIP + ":" + strconv.Itoa(c.LocalPort) + "|" + c.PeerIP + ":" + strconv.Itoa(c.PeerPort)
}

// Local / Peer lesbar.
func (c Conn) Local() string { return HostPort(c.LocalIP, c.LocalPort) }
func (c Conn) Peer() string {
	if c.PeerIP == "" {
		return ""
	}
	return HostPort(c.PeerIP, c.PeerPort)
}

// HostPort wie net.JoinHostPort, „*“ für alle Adressen.
func HostPort(ip string, port int) string {
	if ip == "" {
		ip = "*"
	}
	p := strconv.Itoa(port)
	if port == 0 {
		p = "*"
	}
	if strings.Contains(ip, ":") {
		return "[" + ip + "]:" + p
	}
	return ip + ":" + p
}

// Listening: lauschender TCP-Socket oder gebundener UDP-Socket ohne Gegenstelle.
func (c Conn) Listening() bool {
	return c.State == StListen || (c.Proto == "udp" && c.PeerIP == "")
}

// Loopback: beide Enden auf diesem Rechner.
func (c Conn) Loopback() bool {
	l, p := net.ParseIP(c.LocalIP), net.ParseIP(c.PeerIP)
	return l != nil && l.IsLoopback() && (p == nil || p.IsLoopback())
}

// Iface: Zähler einer Netzwerkkarte (insgesamt seit Start).
type Iface struct {
	Name                         string
	RxBytes, TxBytes             int64
	RxErr, RxDrop, TxErr, TxDrop int64
}

// Snapshot: eine Abfrage.
type Snapshot struct {
	At       time.Time
	Source   string // ss, lsof, windows, none
	Root     bool   // alle Prozesse sichtbar
	Rustnet  bool   // rustnet ist installiert
	Tcpdump  bool   // tcpdump ist installiert
	Conns    []Conn
	Counters map[string]int64 // TcpAttemptFails, TcpExtListenDrops …
	Ifaces   []Iface
	CGroups  map[int]string    // PID → cgroup-Zeile
	Names    map[string]string // Container-ID → Name
}

// normState: Zustände aus lsof und Windows auf ss-Schreibweise bringen.
func normState(s string) string {
	u := strings.ToUpper(strings.TrimSpace(s))
	u = strings.NewReplacer("_", "-", " ", "-").Replace(u)
	switch u {
	case "ESTABLISHED", "ESTAB":
		return StEstab
	case "LISTEN", "LISTENING":
		return StListen
	case "SYNSENT", "SYN-SENT":
		return StSynSent
	case "SYNRECEIVED", "SYN-RECEIVED", "SYN-RECV", "SYN-RCVD", "SYNRECV":
		return StSynRecv
	case "FINWAIT1", "FIN-WAIT-1", "FIN-WAIT1":
		return StFinWait1
	case "FINWAIT2", "FIN-WAIT-2", "FIN-WAIT2":
		return StFinWait2
	case "TIMEWAIT", "TIME-WAIT":
		return StTimeWait
	case "CLOSEWAIT", "CLOSE-WAIT":
		return StCloseWait
	case "LASTACK", "LAST-ACK":
		return StLastAck
	case "CLOSING":
		return StClosing
	case "CLOSED", "CLOSE", "DELETETCB":
		return StClose
	case "UNCONN", "BOUND", "":
		return StUnconn
	}
	return u
}

// splitAddr: „10.0.0.1:22“, „[::1]:22“, „*:53“, „127.0.0.53%lo:53“,
// „::ffff:10.0.0.1:22“ (altes ss ohne Klammern) in IP und Port.
func splitAddr(s string) (string, int) {
	s = strings.TrimSpace(s)
	i := strings.LastIndex(s, ":")
	if i < 0 {
		return s, 0
	}
	host, port := s[:i], s[i+1:]
	host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
	if j := strings.Index(host, "%"); j >= 0 {
		host = host[:j]
	}
	if host == "*" || host == "0.0.0.0" || host == "::" {
		host = ""
	}
	if strings.HasPrefix(host, "::ffff:") && strings.Count(host, ".") == 3 {
		host = strings.TrimPrefix(host, "::ffff:")
	}
	p, _ := strconv.Atoi(port)
	return host, p
}
