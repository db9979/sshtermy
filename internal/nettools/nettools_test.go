package nettools

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestSubnet(t *testing.T) {
	for in, want := range map[string][5]string{
		"10.0.20.17/23":             {"10.0.20.0/23", "255.255.254.0", "10.0.21.255", "10.0.20.1", "510"},
		"192.168.1.5 255.255.255.0": {"192.168.1.0/24", "255.255.255.0", "192.168.1.255", "192.168.1.1", "254"},
		"10.1.1.1/31":               {"10.1.1.0/31", "255.255.255.254", "", "10.1.1.0", "2"},
		"10.1.1.1":                  {"10.1.1.1/32", "255.255.255.255", "10.1.1.1", "10.1.1.1", "1"},
	} {
		r, err := ParseSubnet(in)
		if err != nil {
			t.Fatal(in, err)
		}
		got := [5]string{r.Prefix.String(), r.Mask, r.Broadcast, r.First, r.Hosts}
		if got != want {
			t.Errorf("%s: %v, erwartet %v", in, got, want)
		}
	}
	r, err := ParseSubnet("2001:db8::1/64")
	if err != nil || r.Prefix.String() != "2001:db8::/64" || r.Last != "2001:db8::ffff:ffff:ffff:ffff" || r.Hosts != "18446744073709551616" {
		t.Fatalf("%+v %v", r, err)
	}
	for _, bad := range []string{"", "10.0.0.1/33", "x/24", "10.0.0.1 255.0.255.0"} {
		if _, err := ParseSubnet(bad); err == nil {
			t.Errorf("%q: Fehler erwartet", bad)
		}
	}
}

func TestCron(t *testing.T) {
	loc := time.UTC
	from := time.Date(2026, 12, 19, 10, 7, 30, 0, loc) // Samstag
	c, err := ParseCron("*/15 2-4 * * mon-fri /usr/local/bin/backup.sh")
	if err != nil {
		t.Fatal(err)
	}
	n := c.Next(from, 3)
	if len(n) != 3 || !n[0].Equal(time.Date(2026, 12, 21, 2, 0, 0, 0, loc)) || !n[1].Equal(time.Date(2026, 12, 21, 2, 15, 0, 0, loc)) {
		t.Fatalf("%v", n)
	}
	if c.Command != "/usr/local/bin/backup.sh" {
		t.Fatal(c.Command)
	}
	// Tag im Monat ODER Wochentag
	c, _ = ParseCron("0 0 1 * 0")
	n = c.Next(from, 2)
	if !n[0].Equal(time.Date(2026, 12, 20, 0, 0, 0, 0, loc)) || !n[1].Equal(time.Date(2026, 12, 27, 0, 0, 0, 0, loc)) {
		t.Fatalf("OR: %v", n)
	}
	c, _ = ParseCron("@monthly")
	if n = c.Next(from, 1); !n[0].Equal(time.Date(2027, 1, 1, 0, 0, 0, 0, loc)) {
		t.Fatalf("@monthly %v", n)
	}
	c, _ = ParseCron("0 12 29 feb *")
	if n = c.Next(from, 1); len(n) != 1 || n[0].Year() != 2028 {
		t.Fatalf("29. Februar: %v", n)
	}
	if c, _ := ParseCron("@reboot /x"); !c.Reboot {
		t.Fatal("@reboot")
	}
	for _, bad := range []string{"* * *", "61 * * * *", "* * * * 8", "*/0 * * * *", "@sometimes"} {
		if _, err := ParseCron(bad); err == nil {
			t.Errorf("%q: Fehler erwartet", bad)
		}
	}
}

func TestPorts(t *testing.T) {
	p, err := ParsePorts("22, 80,8000-8002")
	if err != nil || len(p) != 5 || p[4] != 8002 {
		t.Fatal(p, err)
	}
	if _, err := ParsePorts("1-2000"); err == nil {
		t.Fatal("zu viele")
	}
	if p, _ := ParsePorts(""); len(p) != len(CommonPorts) {
		t.Fatal("Vorgabe")
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	open := l.Addr().(*net.TCPAddr).Port
	l2, _ := net.Listen("tcp", "127.0.0.1:0")
	closed := l2.Addr().(*net.TCPAddr).Port
	l2.Close()
	defer l.Close()
	r := CheckPorts(context.Background(), "127.0.0.1", []int{closed, open}, 2*time.Second)
	byPort := map[int]PortState{r[0].Port: r[0].State, r[1].Port: r[1].State}
	if byPort[open] != PortOpen || byPort[closed] != PortClosed {
		t.Fatalf("%+v", r)
	}
}
