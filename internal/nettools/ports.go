package nettools

import (
	"context"
	"errors"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// CommonPorts: was der Port-Check ohne Angabe prüft (Verwaltung von
// Servern und Netzgeräten).
var CommonPorts = []int{22, 23, 80, 443, 3389, 5985, 5986, 8006, 8080, 8443, 9443}

// PortNames: bekannte Dienste für die Anzeige.
var PortNames = map[int]string{22: "SSH", 23: "Telnet", 25: "SMTP", 53: "DNS", 80: "HTTP", 110: "POP3", 143: "IMAP",
	161: "SNMP", 389: "LDAP", 443: "HTTPS", 445: "SMB", 636: "LDAPS", 993: "IMAPS", 1433: "MSSQL", 3306: "MySQL",
	3389: "RDP", 5432: "PostgreSQL", 5900: "VNC", 5985: "WinRM", 5986: "WinRM HTTPS", 6443: "Kubernetes",
	8006: "Proxmox", 8080: "HTTP alt", 8443: "HTTPS alt", 9100: "Drucker", 9443: "HTTPS alt"}

type PortState int

const (
	PortOpen     PortState = iota
	PortClosed             // aktiv abgelehnt
	PortFiltered           // keine Antwort (Firewall)
)

type PortResult struct {
	Port  int
	State PortState
	RTT   time.Duration
}

// ParsePorts: „22,80,443“, „8000-8010“ oder leer (= CommonPorts). Höchstens 1024.
func ParsePorts(s string) ([]int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return CommonPorts, nil
	}
	seen := map[int]bool{}
	var out []int
	for _, part := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == ';' }) {
		a, b, rng := strings.Cut(part, "-")
		x, err := strconv.Atoi(a)
		if err != nil {
			return nil, err
		}
		y := x
		if rng {
			if y, err = strconv.Atoi(b); err != nil {
				return nil, err
			}
		}
		if x < 1 || y > 65535 || x > y {
			return nil, errors.New("port out of range: " + part)
		}
		for p := x; p <= y; p++ {
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
			if len(out) > 1024 {
				return nil, errors.New("too many ports (max. 1024)")
			}
		}
	}
	return out, nil
}

// CheckPorts verbindet sich per TCP mit jedem Port (parallel, je timeout).
func CheckPorts(ctx context.Context, host string, ports []int, timeout time.Duration) []PortResult {
	out := make([]PortResult, len(ports))
	sem := make(chan struct{}, 32)
	var wg sync.WaitGroup
	for i, p := range ports {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			out[i] = checkPort(ctx, host, p, timeout)
		}()
	}
	wg.Wait()
	sort.Slice(out, func(i, j int) bool { return out[i].Port < out[j].Port })
	return out
}

func checkPort(ctx context.Context, host string, port int, timeout time.Duration) PortResult {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	t0 := time.Now()
	var d net.Dialer
	c, err := d.DialContext(ctx, "tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	r := PortResult{Port: port, RTT: time.Since(t0)}
	switch {
	case err == nil:
		c.Close()
		r.State = PortOpen
	case errors.Is(err, syscall.ECONNREFUSED) || strings.Contains(strings.ToLower(err.Error()), "refused"):
		r.State = PortClosed
	case errors.Is(err, os.ErrDeadlineExceeded) || errors.Is(err, context.DeadlineExceeded):
		r.State = PortFiltered
	default:
		r.State = PortFiltered
	}
	return r
}
