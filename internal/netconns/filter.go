package netconns

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// View: was eine Zeile für Filter und Anzeige zusätzlich weiß.
type View struct {
	Row
	PeerName string // Name aus dem Manager oder Reverse-DNS
	Service  string
	Dir      string // in, out, ""
	Clear    string // unverschlüsselt: was stattdessen
}

// Filter: Suchausdruck wie in rustnet. Wörter müssen alle passen; „schlüssel:wert“
// sucht in einem Feld, „/regex/“ überall, „-“ davor kehrt um.
type Filter struct {
	terms []term
	Err   string
}

type term struct {
	key string
	val string
	re  *regexp.Regexp
	neg bool
}

// Feldnamen deutsch und englisch (wie rustnet).
var filterKeys = map[string]string{
	"prozess": "proc", "proc": "proc", "process": "proc", "programm": "proc",
	"pid":  "pid",
	"port": "port", "sport": "sport", "srcport": "sport", "lport": "sport", "dport": "dport", "dstport": "dport", "rport": "dport",
	"ziel": "dst", "dst": "dst", "dest": "dst", "gegenstelle": "dst", "peer": "dst", "remote": "dst", "host": "dst", "sni": "dst",
	"quelle": "src", "src": "src", "source": "src", "lokal": "src", "local": "src",
	"zustand": "state", "state": "state", "status": "state",
	"container": "ctr", "ctr": "ctr",
	"dienst": "svc", "service": "svc", "svc": "svc", "app": "svc",
	"proto": "proto", "protokoll": "proto",
	"richtung": "dir", "dir": "dir",
}

// FilterKeys: alle Feldnamen (für die Hilfe).
func FilterKeys() []string {
	var out []string
	for k := range filterKeys {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ParseFilter: Ausdruck lesen. Fehlerhafte reguläre Ausdrücke landen in Err und
// werden als Text gesucht.
func ParseFilter(q string) Filter {
	var f Filter
	for _, w := range strings.Fields(q) {
		t := term{}
		if strings.HasPrefix(w, "-") && len(w) > 1 {
			t.neg, w = true, w[1:]
		} else if strings.HasPrefix(w, "!") && len(w) > 1 {
			t.neg, w = true, w[1:]
		}
		if k, v, ok := strings.Cut(w, ":"); ok && filterKeys[strings.ToLower(k)] != "" && v != "" {
			t.key, w = filterKeys[strings.ToLower(k)], v
		}
		if len(w) >= 2 && strings.HasPrefix(w, "/") && strings.HasSuffix(w, "/") {
			re, err := regexp.Compile("(?i)" + w[1:len(w)-1])
			if err != nil {
				f.Err = err.Error()
			} else {
				t.re = re
			}
		}
		t.val = strings.ToLower(w)
		f.terms = append(f.terms, t)
	}
	return f
}

// Empty: kein Filter.
func (f Filter) Empty() bool { return len(f.terms) == 0 }

// Match: passt die Zeile?
func (f Filter) Match(v View) bool {
	for _, t := range f.terms {
		if t.match(v) == t.neg {
			return false
		}
	}
	return true
}

func (t term) text(s string) bool {
	if t.re != nil {
		return t.re.MatchString(s)
	}
	return strings.Contains(strings.ToLower(s), t.val)
}

func (t term) port(p int) bool {
	if t.re != nil {
		return t.re.MatchString(strconv.Itoa(p))
	}
	return strconv.Itoa(p) == t.val
}

func (t term) match(v View) bool {
	c := v.Conn
	switch t.key {
	case "proc":
		if t.val == "unknown" || t.val == "unbekannt" || t.val == "?" {
			return c.Proc == ""
		}
		return t.text(c.Proc)
	case "pid":
		return t.port(c.PID)
	case "port":
		return t.port(c.LocalPort) || t.port(c.PeerPort)
	case "sport":
		return t.port(c.LocalPort)
	case "dport":
		return t.port(c.PeerPort)
	case "dst":
		return t.text(c.Peer()) || t.text(v.PeerName)
	case "src":
		return t.text(c.Local())
	case "state":
		return t.text(c.State) || t.text(stateWord(c.State))
	case "ctr":
		return t.text(c.Container)
	case "svc":
		return t.text(v.Service)
	case "proto":
		return t.text(c.Proto)
	case "dir":
		return t.text(v.Dir) || (t.val == "ein" && v.Dir == "in") || (t.val == "aus" && v.Dir == "out")
	}
	all := strings.Join([]string{c.Proto, c.State, c.Local(), c.Peer(), c.Proc, strconv.Itoa(c.PID), c.Container, v.PeerName, v.Service}, " ")
	return t.text(all)
}

// stateWord: Kurzform für die Suche („estab“ passt auch auf „established“).
func stateWord(s string) string {
	switch s {
	case StEstab:
		return "established verbunden"
	case StListen:
		return "listen lauscht"
	case StSynSent:
		return "syn-sent synsent aufbau"
	case StUnconn:
		return "unconn bound"
	}
	return strings.ToLower(s)
}

// Sortierungen.
const (
	SortRate = iota
	SortProc
	SortPeer
	SortState
	SortPort
	SortAge
	SortCount
)

// Sort: Zeilen sortieren; verschwundene immer ans Ende.
func Sort(vs []View, by int, desc bool) {
	sort.SliceStable(vs, func(i, j int) bool {
		a, b := vs[i], vs[j]
		if a.Alive() != b.Alive() {
			return a.Alive()
		}
		less := func() bool {
			switch by {
			case SortProc:
				if a.Proc != b.Proc {
					return strings.ToLower(a.Proc) < strings.ToLower(b.Proc)
				}
			case SortPeer:
				if x, y := orStr(a.PeerName, a.PeerIP), orStr(b.PeerName, b.PeerIP); x != y {
					return x < y
				}
			case SortState:
				if a.State != b.State {
					return a.State < b.State
				}
			case SortPort:
				pa, pb := a.LocalPort, b.LocalPort
				if a.Dir == "out" {
					pa = a.PeerPort
				}
				if b.Dir == "out" {
					pb = b.PeerPort
				}
				if pa != pb {
					return pa < pb
				}
			case SortAge:
				if !a.First.Equal(b.First) {
					return a.First.Before(b.First)
				}
			default:
				if x, y := a.In+a.Out, b.In+b.Out; x != y {
					return x > y
				}
				// ohne Raten: Verbundene zuerst, Lauschende, dann TIME-WAIT
				if x, y := stateRank(a.Conn), stateRank(b.Conn); x != y {
					return x < y
				}
				if x, y := orStr(a.PeerName, a.PeerIP), orStr(b.PeerName, b.PeerIP); x != y {
					return x < y
				}
			}
			return a.Key() < b.Key()
		}()
		if desc {
			return !less
		}
		return less
	})
}

// Group: Zeilen eines Programms.
type Group struct {
	Proc     string
	Rows     []View
	TCP, UDP int
	Listen   int
	In, Out  float64
}

// Groups: nach Prozessname zusammenfassen, größte Rate zuerst, dann Name.
func Groups(vs []View) []Group {
	idx := map[string]int{}
	var out []Group
	for _, v := range vs {
		name := v.Proc
		i, ok := idx[name]
		if !ok {
			i = len(out)
			idx[name] = i
			out = append(out, Group{Proc: name})
		}
		g := &out[i]
		g.Rows = append(g.Rows, v)
		if !v.Alive() {
			continue
		}
		if v.Proto == "tcp" {
			g.TCP++
		} else {
			g.UDP++
		}
		if v.Listening() {
			g.Listen++
		}
		g.In += v.In
		g.Out += v.Out
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if x, y := a.In+a.Out, b.In+b.Out; x != y {
			return x > y
		}
		if a.Proc == "" || b.Proc == "" {
			return b.Proc == ""
		}
		return strings.ToLower(a.Proc) < strings.ToLower(b.Proc)
	})
	return out
}

func stateRank(c Conn) int {
	switch {
	case c.State == StEstab && !c.Loopback():
		return 0
	case c.State == StEstab:
		return 1
	case c.State == StTimeWait:
		return 4
	case c.Listening():
		return 3
	}
	return 2
}
