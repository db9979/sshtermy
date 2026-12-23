package netconns

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/i18n"
)

// Level: Ampel eines Befunds.
type Level int

const (
	Info Level = iota
	Warn
	Bad
)

// Finding: ein Befund der Gesundheitsansicht.
type Finding struct {
	Level  Level
	Title  string
	Detail string
	Check  string // lesender Befehl zum Einfügen (leer = keiner)
}

// Health: passive Befunde aus der letzten Abfrage und den Zählern der letzten
// Minute. windows: andere Prüfbefehle.
func Health(t *Tracker, now time.Time) []Finding {
	var out []Finding
	win := t.Last.Source == "windows"
	add := func(l Level, title, detail, check string) {
		out = append(out, Finding{Level: l, Title: title, Detail: detail, Check: check})
	}
	listen := t.ListenPorts()
	var syn, synRecv, timeWait int
	synPeers := map[string][]string{}
	closeWait := map[string]int{}
	type rt struct {
		c     Conn
		ratio float64
	}
	var retr []rt
	var clear []string
	clearSeen := map[string]bool{}
	for _, r := range t.Rows() {
		if !r.Alive() {
			continue
		}
		c := r.Conn
		switch c.State {
		case StSynSent:
			if now.Sub(r.First) >= 3*time.Second {
				syn++
				k := c.Peer()
				synPeers[k] = append(synPeers[k], procName(c))
			}
		case StSynRecv:
			synRecv++
		case StTimeWait:
			timeWait++
		case StCloseWait:
			closeWait[procName(c)]++
		case StListen:
			if c.SendQ > 0 && c.RecvQ >= c.SendQ {
				add(Bad, fmt.Sprintf(i18n.T("Warteschlange voll: %s auf Port %d"), procName(c), c.LocalPort),
					fmt.Sprintf(i18n.T("%d von %d Verbindungen warten darauf, angenommen zu werden. Das Programm kommt nicht hinterher (hängt, zu wenige Worker oder zu kleines Backlog)."), c.RecvQ, c.SendQ),
					pick(win, "Get-NetTCPConnection -State Listen -LocalPort "+itoa(c.LocalPort), "ss -ltnp 'sport = :"+itoa(c.LocalPort)+"'"))
			} else if c.SendQ > 0 && c.RecvQ*2 >= c.SendQ && c.RecvQ > 0 {
				add(Warn, fmt.Sprintf(i18n.T("Warteschlange halb voll: %s auf Port %d"), procName(c), c.LocalPort),
					fmt.Sprintf(i18n.T("%d von %d Plätzen belegt."), c.RecvQ, c.SendQ), "ss -ltnp 'sport = :"+itoa(c.LocalPort)+"'")
			}
		}
		if c.SegsOut > 200 && c.Retrans > 0 {
			if q := float64(c.Retrans) / float64(c.SegsOut); q >= 0.05 {
				retr = append(retr, rt{c, q})
			}
		}
		if b, ok := Cleartext(c, listen); ok {
			port, _ := ServicePort(c, listen)
			k := c.Proto + "/" + itoa(port)
			if !clearSeen[k] {
				clearSeen[k] = true
				clear = append(clear, fmt.Sprintf("%s (%s %d) → %s", orStr(Service(port), k), c.Proto, port, i18n.T(b)))
			}
		}
	}
	if syn > 0 {
		var peers []string
		for p, procs := range synPeers {
			peers = append(peers, fmt.Sprintf("%s (%s)", p, strings.Join(uniq(procs), ", ")))
		}
		sort.Strings(peers)
		l := Warn
		if len(synPeers) >= 3 || syn >= 10 {
			l = Bad
		}
		add(l, fmt.Sprintf(i18n.T("Verbindungsaufbau hängt: %d Versuche ohne Antwort"), syn),
			i18n.T("Die Gegenstelle antwortet nicht: Host aus, Firewall verwirft oder falsche Adresse. Ziele: ")+limitJoin(peers, 5),
			pick(win, "Get-NetTCPConnection -State SynSent", "ss -tnp state syn-sent"))
	}
	if synRecv >= 50 {
		add(Bad, fmt.Sprintf(i18n.T("%d halboffene eingehende Verbindungen"), synRecv),
			i18n.T("Viele Gegenstellen beginnen den Aufbau und antworten nicht mehr: SYN-Flut oder Rückweg kaputt (asymmetrisches Routing)."),
			pick(win, "Get-NetTCPConnection -State SynReceived", "ss -tn state syn-recv | head -n 30"))
	}
	var cwProcs []string
	for p := range closeWait {
		cwProcs = append(cwProcs, p)
	}
	sort.Slice(cwProcs, func(i, j int) bool { return closeWait[cwProcs[i]] > closeWait[cwProcs[j]] })
	for _, p := range cwProcs {
		n := closeWait[p]
		if n < 10 {
			continue
		}
		l := Warn
		if n >= 100 {
			l = Bad
		}
		add(l, fmt.Sprintf(i18n.T("%s schließt Verbindungen nicht (%d in CLOSE-WAIT)"), p, n),
			i18n.T("Die Gegenstelle hat aufgelegt, das Programm hat den Socket aber nicht geschlossen. Meist ein Fehler im Programm (Leck); irgendwann gehen ihm die Dateideskriptoren aus."),
			pick(win, "Get-NetTCPConnection -State CloseWait", "ss -tnp state close-wait"))
	}
	if timeWait >= 5000 {
		add(Warn, fmt.Sprintf(i18n.T("%d Verbindungen in TIME-WAIT"), timeWait),
			i18n.T("Viele kurze Verbindungen hintereinander (ohne Keep-Alive oder Verbindungspool). Kann lokale Ports aufbrauchen."),
			pick(win, "netstat -s -p tcp", "ss -s"))
	}
	sort.Slice(retr, func(i, j int) bool { return retr[i].ratio > retr[j].ratio })
	for i, x := range retr {
		if i >= 3 {
			break
		}
		add(Warn, fmt.Sprintf(i18n.T("Neuübertragungen zu %s: %.0f %%"), x.c.Peer(), x.ratio*100),
			fmt.Sprintf(i18n.T("%s hat %d von %d Segmenten neu senden müssen: Leitung verliert Pakete oder ist überlastet."), procName(x.c), x.c.Retrans, x.c.SegsOut),
			"ss -tin dst "+x.c.PeerIP)
	}
	if len(clear) > 0 {
		sort.Strings(clear)
		var names []string
		for _, c := range clear {
			n, _, _ := strings.Cut(c, " (")
			names = append(names, n)
		}
		add(Warn, i18n.T("Unverschlüsselt im Netz: ")+limitJoin(uniq(names), 4),
			i18n.T("Passwörter und Daten gehen lesbar über die Leitung: ")+limitJoin(clear, 6), "")
	}

	span := t.Span()
	if span >= 10*time.Second {
		per := i18n.T("in der letzten Minute")
		if span < 50*time.Second {
			per = fmt.Sprintf(i18n.T("in den letzten %d s"), int(span.Seconds()))
		}
		if d, ok := t.Delta("TcpExtListenOverflows"); ok && d > 0 {
			add(Bad, fmt.Sprintf(i18n.T("%d Verbindungen verworfen: Warteschlange voll (%s)"), d, per),
				i18n.T("Ein Dienst nimmt Verbindungen nicht schnell genug an. Welcher, zeigt die Spalte Recv-Q bei LISTEN."), "nstat -az TcpExtListenOverflows TcpExtListenDrops; ss -ltn")
		} else if d, ok := t.Delta("TcpExtListenDrops"); ok && d > 0 {
			add(Warn, fmt.Sprintf(i18n.T("%d eingehende Verbindungen verworfen (%s)"), d, per), "", "nstat -az TcpExtListenDrops")
		}
		if d, ok := t.Delta("TcpAttemptFails"); ok && d >= 5 {
			add(Warn, fmt.Sprintf(i18n.T("%d fehlgeschlagene Verbindungsaufbauten (%s)"), d, per),
				i18n.T("Verbindungen wurden abgelehnt (Port zu, RST) oder liefen ins Leere."), pick(win, "netstat -s -p tcp", "nstat -az TcpAttemptFails"))
		}
		if d, ok := t.Delta("TcpEstabResets"); ok && d >= 10 {
			add(Warn, fmt.Sprintf(i18n.T("%d Verbindungen durch Reset abgebrochen (%s)"), d, per),
				i18n.T("Eine Seite hat offene Verbindungen hart beendet: Neustart eines Dienstes, Timeout einer Firewall oder eines Load-Balancers."), pick(win, "netstat -s -p tcp", "nstat -az TcpEstabResets TcpOutRsts"))
		}
		rs, ok1 := t.Delta("TcpRetransSegs")
		sent, ok2 := t.Delta("TcpOutSegs")
		if ok1 && ok2 && sent >= 1000 {
			if q := float64(rs) / float64(sent); q >= 0.02 {
				l := Warn
				if q >= 0.1 {
					l = Bad
				}
				add(l, fmt.Sprintf(i18n.T("%.1f %% Neuübertragungen (%s)"), q*100, per),
					i18n.T("Viele Pakete gehen verloren: überlastete Leitung, WLAN, Duplex-Fehler oder MTU-Probleme."), pick(win, "netstat -s -p tcp", "nstat -az TcpRetransSegs TcpOutSegs"))
			}
		}
		if d, ok := t.Delta("UdpRcvbufErrors"); ok && d > 0 {
			add(Warn, fmt.Sprintf(i18n.T("%d UDP-Pakete verworfen: Empfangspuffer voll (%s)"), d, per),
				i18n.T("Ein Programm liest UDP (DNS, Syslog, Metriken) nicht schnell genug."), "nstat -az UdpRcvbufErrors UdpInErrors")
		}
		for _, f := range t.IfaceDelta() {
			if f.Name == "lo" || strings.HasPrefix(strings.ToLower(f.Name), "loopback") {
				continue
			}
			errs, drops := f.RxErr+f.TxErr, f.RxDrop+f.TxDrop
			if errs > 0 {
				add(Bad, fmt.Sprintf(i18n.T("%s: %d Übertragungsfehler (%s)"), f.Name, errs, per),
					i18n.T("Fehler auf der Leitung: Kabel, Stecker, Switch-Port oder Duplex prüfen."), pick(win, "Get-NetAdapterStatistics -Name '"+f.Name+"'", "ip -s link show "+f.Name))
			}
			if drops >= 10 {
				add(Warn, fmt.Sprintf(i18n.T("%s: %d verworfene Pakete (%s)"), f.Name, drops, per),
					i18n.T("Die Karte oder der Kernel kommt nicht hinterher, oder es kommen Pakete an, die niemand will (falsches VLAN, unbekanntes Protokoll)."), pick(win, "Get-NetAdapterStatistics -Name '"+f.Name+"'", "ip -s link show "+f.Name))
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Level > out[j].Level })
	return out
}

func pick(win bool, w, u string) string {
	if win {
		return w
	}
	return u
}

func procName(c Conn) string {
	if c.Proc != "" {
		return c.Proc
	}
	if c.PID > 0 {
		return "PID " + itoa(c.PID)
	}
	return i18n.T("unbekannter Prozess")
}

func orStr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func uniq(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func limitJoin(in []string, n int) string {
	if len(in) <= n {
		return strings.Join(in, " · ")
	}
	return strings.Join(in[:n], " · ") + fmt.Sprintf(i18n.T(" · +%d weitere"), len(in)-n)
}
