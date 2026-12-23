package netconns

import (
	"strings"
	"testing"
	"time"
)

const ssSample = `@root 1
@tcpdump
@ctr 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef|/web
@begin 1766500000
@ss
Netid State  Recv-Q Send-Q Local Address:Port Peer Address:Port Process
tcp   LISTEN 3      4      0.0.0.0:8080       0.0.0.0:*     users:(("nginx",pid=10,fd=6),("nginx",pid=11,fd=6))
	 cubic cwnd:10
tcp   ESTAB  0      0      10.0.0.5:22        10.0.0.9:51000 users:(("sshd",pid=20,fd=4))
	 cubic rtt:1.5/0.5 bytes_sent:1000 bytes_acked:1000 bytes_received:500 segs_out:1000 retrans:0/100
tcp   SYN-SENT 0    1      10.0.0.5:40000     10.0.0.77:5432 users:(("app",pid=30,fd=9))
tcp   ESTAB  0      0      [::ffff:10.0.0.5]:41000 [::ffff:10.0.0.8]:23 users:(("telnet",pid=31,fd=3))
udp   UNCONN 0      0      127.0.0.53%lo:53   0.0.0.0:*     users:(("systemd-resolve",pid=40,fd=13))
tcp   CLOSE-WAIT 1  0      10.0.0.5:8080      10.0.0.9:52000 users:(("nginx",pid=10,fd=7))
@snmp
Tcp: RtoAlgorithm ActiveOpens AttemptFails EstabResets OutSegs RetransSegs
Tcp: 1 10 2 3 1000 5
TcpExt: ListenOverflows ListenDrops
TcpExt: 0 0
@dev
  eth0: 1000 10 0 0 0 0 0 0 2000 20 0 0 0 0 0 0
    lo: 1 1 0 0 0 0 0 0 1 1 0 0 0 0 0 0
@cg
10 0::/system.slice/docker-0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef.scope
@tick
`

func feedAll(t *testing.T, p *Parser, text string) []Snapshot {
	t.Helper()
	var out []Snapshot
	for _, l := range strings.Split(text, "\n") {
		if s, ok := p.Feed(l); ok {
			out = append(out, s)
		}
	}
	return out
}

func TestParseSS(t *testing.T) {
	snaps := feedAll(t, NewParser(), ssSample)
	if len(snaps) != 1 {
		t.Fatalf("snaps = %d", len(snaps))
	}
	s := snaps[0]
	if s.Source != "ss" || !s.Root || !s.Tcpdump || s.Rustnet {
		t.Fatalf("flags: %+v", s)
	}
	if len(s.Conns) != 6 {
		t.Fatalf("conns = %d: %+v", len(s.Conns), s.Conns)
	}
	l := s.Conns[0]
	if l.State != StListen || l.LocalIP != "" || l.LocalPort != 8080 || l.Proc != "nginx" || l.PID != 10 || l.RecvQ != 3 || l.SendQ != 4 || l.Container != "web" {
		t.Errorf("listen: %+v", l)
	}
	e := s.Conns[1]
	if e.PeerIP != "10.0.0.9" || e.PeerPort != 51000 || e.BytesRecv != 500 || e.BytesAcked != 1000 || e.Retrans != 100 || e.RTT != 1.5 {
		t.Errorf("estab: %+v", e)
	}
	if tn := s.Conns[3]; tn.LocalIP != "10.0.0.5" || tn.PeerIP != "10.0.0.8" || tn.PeerPort != 23 {
		t.Errorf("v4-mapped: %+v", tn)
	}
	if u := s.Conns[4]; u.LocalIP != "127.0.0.53" || u.PeerIP != "" || u.State != StUnconn {
		t.Errorf("udp: %+v", u)
	}
	if s.Counters["TcpAttemptFails"] != 2 || s.Counters["TcpOutSegs"] != 1000 || s.Counters["TcpExtListenDrops"] != 0 {
		t.Errorf("counters: %v", s.Counters)
	}
	if len(s.Ifaces) != 2 || s.Ifaces[0].Name != "eth0" || s.Ifaces[0].TxBytes != 2000 {
		t.Errorf("ifaces: %+v", s.Ifaces)
	}
}

func TestParseLsofAndWindows(t *testing.T) {
	lsof := "@begin 5\n@lsof\np100\ncnginx\nf6\nPTCP\nn*:80\nTST=LISTEN\nf7\nPTCP\nn10.0.0.1:80->10.0.0.2:5000\nTST=ESTABLISHED\np200\ncdnsmasq\nf4\nPUDP\nn*:53\n@tick\n"
	s := feedAll(t, NewParser(), lsof)[0]
	if s.Source != "lsof" || len(s.Conns) != 3 {
		t.Fatalf("lsof: %+v", s)
	}
	if s.Conns[0].State != StListen || s.Conns[1].State != StEstab || s.Conns[1].PeerPort != 5000 || s.Conns[2].Proc != "dnsmasq" || s.Conns[2].Proto != "udp" {
		t.Errorf("lsof conns: %+v", s.Conns)
	}
	win := "@root 0\n@begin 5\n@win\nT|Established|10.0.0.1|3389|10.0.0.2|50000|900|svchost\nT|Listen|0.0.0.0|445|0.0.0.0|0|4|System\nU|Bound|::|5353|||1200|chrome\n@wstat |3|4|5|6\n@wif |Intel NIC|1|2|0|0|100|200\n@tick\n"
	s = feedAll(t, NewParser(), win)[0]
	if s.Source != "windows" || len(s.Conns) != 3 || s.Conns[0].State != StEstab || s.Conns[1].State != StListen || s.Conns[2].Proto != "udp" {
		t.Fatalf("win: %+v", s.Conns)
	}
	if s.Counters["TcpEstabResets"] != 4 || len(s.Ifaces) != 1 || s.Ifaces[0].RxErr != 1 {
		t.Errorf("win counters: %v %+v", s.Counters, s.Ifaces)
	}
}

func TestTrackerRatesFadeHistory(t *testing.T) {
	base := time.Unix(1000, 0)
	c := Conn{Proto: "tcp", State: StEstab, LocalIP: "10.0.0.1", LocalPort: 22, PeerIP: "10.0.0.2", PeerPort: 5000, BytesRecv: 0, BytesAcked: 0}
	tr := NewTracker()
	tr.Update(Snapshot{At: base, Conns: []Conn{c}})
	c.BytesRecv, c.BytesAcked = 2000, 4000
	tr.Update(Snapshot{At: base.Add(2 * time.Second), Conns: []Conn{c}})
	rows := tr.Rows()
	if len(rows) != 1 || rows[0].In != 1000 || rows[0].Out != 2000 || !rows[0].First.Equal(base) {
		t.Fatalf("rows: %+v", rows)
	}
	tr.Update(Snapshot{At: base.Add(4 * time.Second)})
	rows = tr.Rows()
	if len(rows) != 1 || rows[0].Alive() || rows[0].Left(base.Add(14*time.Second)) != 20*time.Second {
		t.Fatalf("faded: %+v", rows)
	}
	if h := tr.History(); len(h) != 1 {
		t.Fatalf("history: %+v", h)
	}
	tr.Update(Snapshot{At: base.Add(40 * time.Second)})
	if len(tr.Rows()) != 0 {
		t.Fatal("faded row should be gone")
	}
}

func TestHealth(t *testing.T) {
	p := NewParser()
	tr := NewTracker()
	for i, s := range feedAll(t, p, ssSample+strings.Replace(strings.Replace(ssSample, "@begin 1766500000", "@begin 1766500020", 1),
		"Tcp: 1 10 2 3 1000 5", "Tcp: 1 10 30 3 3000 405", 1)) {
		_ = i
		tr.Update(s)
	}
	var titles []string
	for _, f := range Health(tr, time.Unix(1766500020, 0)) {
		titles = append(titles, f.Title)
	}
	all := strings.Join(titles, "\n")
	for _, want := range []string{"Warteschlange halb voll: nginx", "Verbindungsaufbau hängt", "Unverschlüsselt im Netz: Telnet", "fehlgeschlagene", "Neuübertragungen (", "Neuübertragungen zu 10.0.0.9:51000"} {
		if !strings.Contains(all, want) {
			t.Errorf("missing %q in\n%s", want, all)
		}
	}
}

func TestFilter(t *testing.T) {
	v := View{Row: Row{Conn: Conn{Proto: "tcp", State: StEstab, LocalIP: "10.0.0.1", LocalPort: 40000, PeerIP: "1.2.3.4", PeerPort: 443, Proc: "curl", PID: 77, Container: "web"}}, PeerName: "example.org", Service: "HTTPS", Dir: "out"}
	for q, want := range map[string]bool{
		"": true, "curl": true, "prozess:curl": true, "proc:nginx": false, "port:443": true, "port:44": false, "port:/44/": true,
		"dport:443": true, "sport:443": false, "ziel:example": true, "dst:1.2.3": true, "zustand:estab": true, "state:listen": false,
		"container:web": true, "dienst:https": true, "-curl": false, "!proc:nginx": true, "/^tcp/": true, "pid:77": true,
		"richtung:aus": true, "curl port:443 ziel:example": true, "curl port:80": false,
	} {
		if got := ParseFilter(q).Match(v); got != want {
			t.Errorf("%q = %v, want %v", q, got, want)
		}
	}
	if f := ParseFilter("/[/"); f.Err == "" {
		t.Error("bad regex should report")
	}
}

func TestContainerNameAndCleartext(t *testing.T) {
	id := strings.Repeat("ab", 32)
	if n := ContainerName("0::/kubepods/pod1/cri-containerd-"+id+".scope", nil); n != "k8s:"+id[:12] {
		t.Errorf("k8s: %q", n)
	}
	if n := ContainerName("0::/system.slice/docker-"+id+".scope", map[string]string{id[:12]: "db"}); n != "db" {
		t.Errorf("short id: %q", n)
	}
	if n := ContainerName("0::/lxc.payload.web1", nil); n != "lxc:web1" {
		t.Errorf("lxc: %q", n)
	}
	if ContainerName("0::/user.slice", nil) != "" {
		t.Error("no container")
	}
	listen := map[string]bool{"tcp/80": true}
	in := Conn{Proto: "tcp", State: StEstab, LocalIP: "10.0.0.1", LocalPort: 80, PeerIP: "10.0.0.2", PeerPort: 50000}
	if _, ok := Cleartext(in, listen); !ok {
		t.Error("incoming http should be cleartext")
	}
	lo := in
	lo.LocalIP, lo.PeerIP = "127.0.0.1", "127.0.0.1"
	if _, ok := Cleartext(lo, listen); ok {
		t.Error("loopback is fine")
	}
	out := Conn{Proto: "tcp", State: StEstab, LocalIP: "10.0.0.1", LocalPort: 50000, PeerIP: "10.0.0.2", PeerPort: 443}
	if _, ok := Cleartext(out, nil); ok {
		t.Error("https is fine")
	}
	if Direction(in, listen) != "in" || Direction(out, nil) != "out" {
		t.Error("direction")
	}
}

func TestCapture(t *testing.T) {
	c := Conn{Proto: "tcp", State: StEstab, LocalIP: "10.0.0.1", LocalPort: 50000, PeerIP: "10.0.0.2", PeerPort: 5432}
	if f := CaptureFilter(c, nil, 22); f != "(host 10.0.0.2 and tcp port 5432) and not tcp port 22" {
		t.Errorf("filter %q", f)
	}
	ssh := Conn{Proto: "tcp", State: StEstab, LocalIP: "10.0.0.1", LocalPort: 22, PeerIP: "10.0.0.2", PeerPort: 50000}
	if f := CaptureFilter(ssh, map[string]bool{"tcp/22": true}, 22); f != "host 10.0.0.2 and tcp port 22" {
		t.Errorf("ssh filter %q", f)
	}
	evil := Conn{Proto: "tcp", PeerIP: "1.2.3.4'; rm -rf /", PeerPort: 80, LocalPort: 50000}
	if f := CaptureFilter(evil, nil, 22); strings.Contains(f, "'") || strings.Contains(f, "rm") {
		t.Errorf("unsafe filter %q", f)
	}
	if !strings.Contains(CaptureScript("tcp port 80", 10), "sleep 10") || !PcapMagic([]byte{0xd4, 0xc3, 0xb2, 0xa1, 0}) || PcapMagic([]byte("@nocap")) {
		t.Error("script/magic")
	}
}

func TestSortAndGroups(t *testing.T) {
	vs := []View{
		{Row: Row{Conn: Conn{Proto: "tcp", Proc: "b", LocalPort: 1}, In: 10}},
		{Row: Row{Conn: Conn{Proto: "tcp", Proc: "a", LocalPort: 2}, In: 100}},
		{Row: Row{Conn: Conn{Proto: "udp", Proc: "a", LocalPort: 3}, Gone: time.Unix(1, 0)}},
	}
	Sort(vs, SortRate, false)
	if vs[0].Proc != "a" || vs[2].Alive() {
		t.Errorf("sort: %+v", vs)
	}
	gs := Groups(vs)
	if len(gs) != 2 || gs[0].Proc != "a" || gs[0].TCP != 1 || gs[0].UDP != 0 || len(gs[0].Rows) != 2 {
		t.Errorf("groups: %+v", gs)
	}
}
