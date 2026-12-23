package netconns

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Parser liest den Strom der Skripte (UnixScript, WindowsScript) Zeile für
// Zeile. Zwischen „@begin“ und „@tick“ liegt eine Abfrage; bei „@tick“
// liefert Feed den fertigen Snapshot.
type Parser struct {
	cur     Snapshot
	section string
	root    bool
	rustnet bool
	tcpdump bool
	names   map[string]string
	lsof    lsofState
	open    bool

	snmpHead []string
}

type lsofState struct {
	pid  int
	proc string
	c    *Conn
}

// NewParser: leerer Parser.
func NewParser() *Parser {
	p := &Parser{names: map[string]string{}}
	p.reset(time.Now())
	return p
}

func (p *Parser) reset(at time.Time) {
	p.cur = Snapshot{At: at, Counters: map[string]int64{}, CGroups: map[int]string{}}
	p.section = ""
	p.lsof = lsofState{}
}

// Feed: eine Zeile. ok = Abfrage vollständig.
func (p *Parser) Feed(line string) (Snapshot, bool) {
	t := strings.TrimRight(line, "\r")
	if strings.HasPrefix(t, "@") {
		cmd, arg, _ := strings.Cut(t, " ")
		switch cmd {
		case "@root":
			p.root = strings.TrimSpace(arg) == "1"
			return Snapshot{}, false
		case "@rustnet":
			p.rustnet = true
			return Snapshot{}, false
		case "@tcpdump":
			p.tcpdump = true
			return Snapshot{}, false
		case "@ctr":
			if id, name, ok := strings.Cut(strings.TrimSpace(arg), "|"); ok && id != "" {
				p.names[strings.ToLower(id)] = strings.TrimPrefix(name, "/")
			}
			return Snapshot{}, false
		case "@begin":
			at := time.Now()
			if n, err := strconv.ParseInt(strings.TrimSpace(arg), 10, 64); err == nil && n > 0 {
				at = time.Unix(n, 0)
			}
			p.reset(at)
			p.open = true
			return Snapshot{}, false
		case "@tick":
			p.flushLsof()
			s := p.cur
			s.Root, s.Rustnet, s.Tcpdump = p.root, p.rustnet, p.tcpdump
			s.Names = make(map[string]string, len(p.names))
			for k, v := range p.names {
				s.Names[k] = v
			}
			if s.Source == "" {
				s.Source = "none"
			}
			for i := range s.Conns {
				if cg, ok := s.CGroups[s.Conns[i].PID]; ok {
					s.Conns[i].Container = ContainerName(cg, s.Names)
				}
			}
			open := p.open
			p.reset(time.Now())
			p.open = false
			return s, open
		case "@ss", "@lsof", "@win":
			p.section = cmd[1:]
			p.cur.Source = map[string]string{"ss": "ss", "lsof": "lsof", "win": "windows"}[p.section]
			return Snapshot{}, false
		case "@none":
			p.section = ""
			p.cur.Source = "none"
			return Snapshot{}, false
		case "@snmp", "@dev", "@cg":
			p.flushLsof()
			p.section = cmd[1:]
			return Snapshot{}, false
		case "@wstat":
			p.parseWinStat(arg)
			return Snapshot{}, false
		case "@wif":
			p.parseWinIf(arg)
			return Snapshot{}, false
		}
		return Snapshot{}, false
	}
	switch p.section {
	case "ss":
		p.parseSS(t)
	case "lsof":
		p.parseLsof(t)
	case "win":
		p.parseWin(t)
	case "snmp":
		p.parseSnmp(t)
	case "dev":
		p.parseDev(t)
	case "cg":
		if pid, rest, ok := strings.Cut(strings.TrimSpace(t), " "); ok {
			if n, err := strconv.Atoi(pid); err == nil {
				p.cur.CGroups[n] = rest
			}
		}
	}
	return Snapshot{}, false
}

var ssUser = regexp.MustCompile(`\("([^"]*)",pid=(\d+)`)

// parseSS: Socketzeile („tcp ESTAB 0 0 a:b c:d users:((…))“) oder die
// eingerückte Infozeile von -i dahinter.
func (p *Parser) parseSS(t string) {
	if t == "" {
		return
	}
	if t[0] == ' ' || t[0] == '\t' {
		if n := len(p.cur.Conns); n > 0 {
			ssInfo(&p.cur.Conns[n-1], t)
		}
		return
	}
	f := strings.Fields(t)
	if len(f) < 6 || f[0] == "Netid" {
		return
	}
	proto := strings.ToLower(f[0])
	switch proto {
	case "tcp", "udp":
	default:
		return
	}
	c := Conn{Proto: proto, State: normState(f[1])}
	c.RecvQ, _ = strconv.Atoi(f[2])
	c.SendQ, _ = strconv.Atoi(f[3])
	c.LocalIP, c.LocalPort = splitAddr(f[4])
	c.PeerIP, c.PeerPort = splitAddr(f[5])
	if c.PeerPort == 0 && c.PeerIP == "" {
		c.PeerIP = ""
	}
	if proto == "udp" && c.State == StUnconn {
		c.PeerIP, c.PeerPort = "", 0
	}
	if c.State == StListen {
		c.PeerIP, c.PeerPort = "", 0
	}
	if len(f) > 6 {
		if m := ssUser.FindStringSubmatch(strings.Join(f[6:], " ")); m != nil {
			c.Proc = m[1]
			c.PID, _ = strconv.Atoi(m[2])
		}
	}
	p.cur.Conns = append(p.cur.Conns, c)
}

func ssInfo(c *Conn, t string) {
	for _, tok := range strings.Fields(t) {
		k, v, ok := strings.Cut(tok, ":")
		if !ok {
			continue
		}
		switch k {
		case "bytes_received":
			c.BytesRecv, _ = strconv.ParseInt(v, 10, 64)
		case "bytes_acked":
			c.BytesAcked, _ = strconv.ParseInt(v, 10, 64)
		case "segs_out":
			c.SegsOut, _ = strconv.ParseInt(v, 10, 64)
		case "retrans":
			// „aktuell/insgesamt“
			if _, tot, ok := strings.Cut(v, "/"); ok {
				c.Retrans, _ = strconv.ParseInt(tot, 10, 64)
			}
		case "rtt":
			r, _, _ := strings.Cut(v, "/")
			c.RTT, _ = strconv.ParseFloat(r, 64)
		}
	}
}

// parseLsof: Feldausgabe von „lsof -nP -iTCP -iUDP -FpcPnT“.
func (p *Parser) parseLsof(t string) {
	if t == "" {
		return
	}
	v := t[1:]
	switch t[0] {
	case 'p':
		p.flushLsof()
		p.lsof.pid, _ = strconv.Atoi(v)
		p.lsof.proc = ""
	case 'c':
		p.lsof.proc = v
	case 'f':
		p.flushLsof()
		p.lsof.c = &Conn{PID: p.lsof.pid, Proc: p.lsof.proc, State: StUnconn}
	case 'P':
		if p.lsof.c != nil {
			p.lsof.c.Proto = strings.ToLower(v)
		}
	case 'n':
		if p.lsof.c != nil {
			l, r, _ := strings.Cut(v, "->")
			p.lsof.c.LocalIP, p.lsof.c.LocalPort = splitAddr(l)
			if r != "" {
				p.lsof.c.PeerIP, p.lsof.c.PeerPort = splitAddr(r)
				if p.lsof.c.Proto == "udp" {
					p.lsof.c.State = StEstab
				}
			}
		}
	case 'T':
		if p.lsof.c != nil {
			if st, ok := strings.CutPrefix(v, "ST="); ok {
				p.lsof.c.State = normState(st)
			}
		}
	}
}

func (p *Parser) flushLsof() {
	c := p.lsof.c
	p.lsof.c = nil
	if c == nil || (c.Proto != "tcp" && c.Proto != "udp") {
		return
	}
	if c.State == StListen {
		c.PeerIP, c.PeerPort = "", 0
	}
	// lsof zeigt einen Socket je Prozess und Deskriptor; doppelte zusammenlegen.
	for _, o := range p.cur.Conns {
		if o.Key() == c.Key() && o.PID == c.PID {
			return
		}
	}
	p.cur.Conns = append(p.cur.Conns, *c)
}

// parseWin: „T|State|LAddr|LPort|RAddr|RPort|PID|Name“ (U für UDP).
func (p *Parser) parseWin(t string) {
	f := strings.Split(t, "|")
	if len(f) < 8 {
		return
	}
	c := Conn{State: normState(f[1])}
	switch f[0] {
	case "T":
		c.Proto = "tcp"
	case "U":
		c.Proto = "udp"
		c.State = StUnconn
	default:
		return
	}
	c.LocalIP, c.LocalPort = winAddr(f[2]), atoi(f[3])
	c.PeerIP, c.PeerPort = winAddr(f[4]), atoi(f[5])
	if c.State == StListen || c.Proto == "udp" {
		c.PeerIP, c.PeerPort = "", 0
	}
	c.PID, c.Proc = atoi(f[6]), strings.TrimSpace(f[7])
	p.cur.Conns = append(p.cur.Conns, c)
}

func winAddr(s string) string {
	s = strings.TrimSpace(s)
	switch s {
	case "0.0.0.0", "::", "*":
		return ""
	}
	if i := strings.Index(s, "%"); i >= 0 {
		s = s[:i]
	}
	return strings.TrimPrefix(s, "::ffff:")
}

func atoi(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

func atoi64(s string) int64 {
	n, _ := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	return n
}

// parseWinStat: „|ConnectionFailures|ConnectionsReset|Retrans|SegsSent“.
func (p *Parser) parseWinStat(arg string) {
	f := strings.Split(strings.TrimPrefix(strings.TrimSpace(arg), "|"), "|")
	if len(f) < 4 {
		return
	}
	p.cur.Counters["TcpAttemptFails"] += atoi64(f[0])
	p.cur.Counters["TcpEstabResets"] += atoi64(f[1])
	p.cur.Counters["TcpRetransSegs"] += atoi64(f[2])
	p.cur.Counters["TcpOutSegs"] += atoi64(f[3])
}

// parseWinIf: „|Name|RxErr|RxDrop|TxErr|TxDrop|RxBytes|TxBytes“.
func (p *Parser) parseWinIf(arg string) {
	f := strings.Split(strings.TrimPrefix(strings.TrimSpace(arg), "|"), "|")
	if len(f) < 7 {
		return
	}
	p.cur.Ifaces = append(p.cur.Ifaces, Iface{Name: strings.TrimSpace(f[0]), RxErr: atoi64(f[1]), RxDrop: atoi64(f[2]),
		TxErr: atoi64(f[3]), TxDrop: atoi64(f[4]), RxBytes: atoi64(f[5]), TxBytes: atoi64(f[6])})
}

// parseSnmp: /proc/net/snmp und /proc/net/netstat. Je Gruppe eine Zeile mit
// Namen, dann eine mit Werten („Tcp: RtoAlgorithm …“ / „Tcp: 1 …“).
func (p *Parser) parseSnmp(t string) {
	pre, rest, ok := strings.Cut(t, ":")
	if !ok {
		return
	}
	f := strings.Fields(rest)
	if len(f) == 0 {
		return
	}
	if _, err := strconv.ParseInt(f[0], 10, 64); err != nil && f[0] != "-1" {
		p.snmpHead = append(p.snmpHead[:0], pre)
		p.snmpHead = append(p.snmpHead, f...)
		return
	}
	if len(p.snmpHead) == 0 || p.snmpHead[0] != pre {
		return
	}
	group := pre // Namen wie nstat: TcpExtListenDrops
	for i, v := range f {
		if i+1 >= len(p.snmpHead) {
			break
		}
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			continue
		}
		p.cur.Counters[group+p.snmpHead[i+1]] = n
	}
	p.snmpHead = p.snmpHead[:0]
}

// parseDev: Zeile aus /proc/net/dev ohne Kopf.
func (p *Parser) parseDev(t string) {
	name, rest, ok := strings.Cut(t, ":")
	if !ok {
		return
	}
	f := strings.Fields(rest)
	if len(f) < 12 {
		return
	}
	p.cur.Ifaces = append(p.cur.Ifaces, Iface{Name: strings.TrimSpace(name),
		RxBytes: atoi64(f[0]), RxErr: atoi64(f[2]), RxDrop: atoi64(f[3]),
		TxBytes: atoi64(f[8]), TxErr: atoi64(f[10]), TxDrop: atoi64(f[11])})
}

var hex64 = regexp.MustCompile(`[0-9a-f]{64}`)
var lxcName = regexp.MustCompile(`lxc(?:\.payload)?[./]([A-Za-z0-9_.-]+)`)

// ContainerName: aus einer cgroup-Zeile den Container (Name aus docker/podman
// ps, sonst kurze ID). Leer, wenn der Prozess in keinem Container läuft.
func ContainerName(cg string, names map[string]string) string {
	low := strings.ToLower(cg)
	if id := hex64.FindString(low); id != "" {
		if n := names[id]; n != "" {
			return n
		}
		for full, n := range names {
			if len(full) >= 12 && strings.HasPrefix(id, full) {
				return n
			}
		}
		if strings.Contains(low, "kubepods") {
			return "k8s:" + id[:12]
		}
		return id[:12]
	}
	if m := lxcName.FindStringSubmatch(cg); m != nil {
		return "lxc:" + strings.TrimSuffix(m[1], ".scope")
	}
	return ""
}
