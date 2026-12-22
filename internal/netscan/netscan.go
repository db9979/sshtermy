// Package netscan sucht in einem Subnetz nach SSH-Geräten: TCP-Verbindung auf
// den Port, SSH-Kennung (Banner) lesen, wieder schließen. Es gibt keine
// Anmeldung und keinen Schlüsselaustausch. Am Banner wird erkannt, ob es ein
// Server oder ein Netzwerkgerät (Switch, Router, Firewall) ist.
//
// Mit Options.Windows werden zusätzlich WinRM (5985 HTTP, 5986 HTTPS) und
// Remotedesktop (3389) geprüft, damit auch Windows-Server ohne SSH gefunden
// werden. Auch dort gibt es keine Anmeldung: WinRM bekommt eine leere
// Anfrage an /wsman und antwortet mit „401“ und dem Microsoft-HTTPAPI-Kopf,
// RDP bekommt die erste Paketanfrage (X.224) und antwortet mit TPKT.
package netscan

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/safe"
	"github.com/db9979/sshtermy/internal/sshx"
)

// MaxHosts: mehr Adressen auf einmal werden nicht gescannt (/20).
const MaxHosts = 4096

// Standard-Ports der Windows-Dienste.
const (
	PortWinRM      = 5985
	PortWinRMHTTPS = 5986
	PortRDP        = 3389
)

// Host ist ein Fund.
type Host struct {
	IP      string
	Port    int    // Port der Verbindung: SSH, sonst WinRM, sonst RDP
	Name    string // Reverse-DNS, ohne Punkt am Ende (leer, wenn unbekannt)
	Banner  string // z. B. "SSH-2.0-OpenSSH_9.6p1 Ubuntu-3ubuntu13" (leer ohne SSH)
	Network bool   // Banner sieht nach Switch/Router aus
	WinRM   int    // 5985 oder 5986, wenn WinRM antwortet (sonst 0)
	TLS     bool   // WinRM über HTTPS
	RDP     bool   // Remotedesktop antwortet
}

// SSH: Der Fund hat einen SSH-Dienst.
func (h Host) SSH() bool { return h.Banner != "" }

// Windows: WinRM, Remotedesktop oder ein SSH-Banner von Windows.
func (h Host) Windows() bool {
	return h.WinRM > 0 || h.RDP || strings.Contains(strings.ToLower(h.Banner), "windows")
}

// Connectable: sshTermy kann sich verbinden (SSH oder PowerShell über
// WinRM). Rechner mit nur Remotedesktop werden nur angezeigt.
func (h Host) Connectable() bool { return h.SSH() || h.WinRM > 0 }

// Ports: alle Ports, unter denen der Fund schon als Verbindung gespeichert
// sein könnte (SSH und WinRM).
func (h Host) Ports() []int {
	p := []int{h.Port}
	if h.WinRM > 0 && h.WinRM != h.Port {
		p = append(p, h.WinRM)
	}
	return p
}

// Label: kurzer Name des Geräts aus dem Banner, z. B. "OpenSSH 9.6p1 (Ubuntu)",
// dazu die gefundenen Windows-Dienste.
func (h Host) Label() string {
	var parts []string
	if h.SSH() {
		parts = append(parts, Describe(h.Banner))
	}
	switch {
	case h.WinRM > 0 && h.TLS:
		parts = append(parts, "WinRM HTTPS")
	case h.WinRM > 0:
		parts = append(parts, "WinRM")
	}
	if h.RDP {
		parts = append(parts, "RDP")
	}
	return strings.Join(parts, " · ")
}

// Kind: "Netzwerkgerät", "Windows" oder "Server".
func (h Host) Kind() string {
	switch {
	case h.Network:
		return i18n.T("Netzwerkgerät")
	case h.Windows():
		return "Windows"
	}
	return "Server"
}

// ParseTargets versteht CIDR ("192.168.1.0/24"), einzelne Adressen,
// Bereiche ("10.0.0.10-50" oder "10.0.0.10-10.0.0.50") und Listen mit Komma
// oder Leerzeichen. Bei IPv4-Netzen größer /31 fallen Netz- und
// Broadcast-Adresse weg.
func ParseTargets(spec string) ([]netip.Addr, error) {
	var out []netip.Addr
	seen := map[netip.Addr]bool{}
	add := func(a netip.Addr) error {
		if seen[a] {
			return nil
		}
		if len(out) >= MaxHosts {
			return fmt.Errorf(i18n.T("zu viele Adressen (höchstens %d, z. B. ein /20)"), MaxHosts)
		}
		seen[a] = true
		out = append(out, a)
		return nil
	}
	parts := strings.FieldsFunc(spec, func(r rune) bool { return r == ',' || r == ' ' || r == ';' || r == '\t' })
	if len(parts) == 0 {
		return nil, errors.New(i18n.T("Subnetz fehlt, z. B. 192.168.1.0/24"))
	}
	for _, p := range parts {
		switch {
		case strings.Contains(p, "/"):
			pf, err := netip.ParsePrefix(p)
			if err != nil {
				return nil, fmt.Errorf(i18n.T("„%s“ ist kein Subnetz"), p)
			}
			pf = pf.Masked()
			bits := pf.Addr().BitLen() - pf.Bits()
			if bits > 12 {
				return nil, fmt.Errorf(i18n.T("„%s“ ist zu groß (höchstens %d Adressen)"), p, MaxHosts)
			}
			n := 1 << bits
			a := pf.Addr()
			for i := 0; i < n; i++ {
				skip := pf.Addr().Is4() && bits >= 2 && (i == 0 || i == n-1)
				if !skip {
					if err := add(a); err != nil {
						return nil, err
					}
				}
				a = a.Next()
			}
		case strings.Contains(p, "-"):
			from, to, _ := strings.Cut(p, "-")
			a, err := netip.ParseAddr(from)
			if err != nil {
				return nil, fmt.Errorf(i18n.T("„%s“: Anfang ist keine Adresse"), p)
			}
			var b netip.Addr
			if n, err := strconv.Atoi(to); err == nil && a.Is4() {
				if n < 0 || n > 255 {
					return nil, fmt.Errorf(i18n.T("„%s“: Ende muss 0–255 sein"), p)
				}
				x := a.As4()
				x[3] = byte(n)
				b = netip.AddrFrom4(x)
			} else if b, err = netip.ParseAddr(to); err != nil {
				return nil, fmt.Errorf(i18n.T("„%s“: Ende ist keine Adresse"), p)
			}
			if b.Less(a) {
				return nil, fmt.Errorf(i18n.T("„%s“: Ende liegt vor dem Anfang"), p)
			}
			for x := a; ; x = x.Next() {
				if err := add(x); err != nil {
					return nil, err
				}
				if x == b {
					break
				}
			}
		default:
			a, err := netip.ParseAddr(p)
			if err != nil {
				return nil, fmt.Errorf(i18n.T("„%s“ ist keine IP-Adresse"), p)
			}
			if err := add(a); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// LocalSubnets: IPv4-Netze der eigenen Netzwerkkarten (ohne Loopback und
// Link-Local), größere Netze auf das eigene /24 verkleinert. Variable, damit
// die Bildschirm-Tests feste Netze einsetzen können.
var LocalSubnets = localSubnets

func localSubnets() []string {
	ifs, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, ifc := range ifs {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			ipn, ok := a.(*net.IPNet)
			if !ok || ipn.IP.To4() == nil || ipn.IP.IsLinkLocalUnicast() || ipn.IP.IsLoopback() {
				continue
			}
			ones, _ := ipn.Mask.Size()
			if ones < 24 {
				ones = 24
			}
			ip, _ := netip.AddrFromSlice(ipn.IP.To4())
			pf, err := ip.Prefix(ones)
			if err != nil {
				continue
			}
			s := pf.String()
			if !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	return out
}

// Options für Scan.
type Options struct {
	Port     int           // Standard 22
	Timeout  time.Duration // Verbindungsaufbau pro Adresse, Standard 800 ms
	Banner   time.Duration // Warten auf die SSH-Kennung, Standard 2 s
	Parallel int           // gleichzeitige Versuche, Standard 128
	NoDNS    bool          // keine Namensauflösung
	Windows  bool          // auch WinRM (5985/5986) und Remotedesktop (3389) prüfen

	// Ports der Windows-Dienste, nur für Tests (0 = Standard).
	WinRMPort, WinRMHTTPSPort, RDPPort int
}

// Scan probiert alle Adressen. progress meldet (fertig, gesamt), found jeden
// Fund (beides aus verschiedenen Goroutinen). Ergebnis: Funde nach Adresse.
func Scan(ctx context.Context, addrs []netip.Addr, o Options, progress func(done, total int), found func(Host)) []Host {
	if o.Port <= 0 {
		o.Port = 22
	}
	if o.Timeout <= 0 {
		o.Timeout = 800 * time.Millisecond
	}
	if o.Banner <= 0 {
		o.Banner = 2 * time.Second
	}
	if o.Parallel <= 0 {
		o.Parallel = 128
	}
	if o.WinRMPort <= 0 {
		o.WinRMPort = PortWinRM
	}
	if o.WinRMHTTPSPort <= 0 {
		o.WinRMHTTPSPort = PortWinRMHTTPS
	}
	if o.RDPPort <= 0 {
		o.RDPPort = PortRDP
	}
	var (
		mu    sync.Mutex
		hosts []Host
		done  int
		wg    sync.WaitGroup
	)
	sem := make(chan struct{}, o.Parallel)
	for _, a := range addrs {
		select {
		case <-ctx.Done():
		case sem <- struct{}{}:
			wg.Add(1)
			go func(a netip.Addr) {
				defer safe.Recover("netscan/netscan.go")
				defer wg.Done()
				defer func() { <-sem }()
				h, ok := probe(ctx, a, o)
				mu.Lock()
				done++
				d := done
				if ok {
					hosts = append(hosts, h)
				}
				mu.Unlock()
				if ok && found != nil {
					found(h)
				}
				if progress != nil {
					progress(d, len(addrs))
				}
			}(a)
			continue
		}
		break
	}
	wg.Wait()
	sort.Slice(hosts, func(i, j int) bool {
		a, _ := netip.ParseAddr(hosts[i].IP)
		b, _ := netip.ParseAddr(hosts[j].IP)
		return a.Less(b)
	})
	return hosts
}

func probe(ctx context.Context, a netip.Addr, o Options) (Host, bool) {
	h := Host{IP: a.String()}
	if !o.Windows {
		h.Banner = probeSSH(ctx, a, o)
	} else {
		// Alle Dienste gleichzeitig, damit der Scan kaum länger dauert.
		var wg sync.WaitGroup
		var http, https bool
		wg.Add(4)
		go func() { defer wg.Done(); h.Banner = probeSSH(ctx, a, o) }()
		go func() { defer wg.Done(); http = probeWinRM(ctx, a, o.WinRMPort, false, o) }()
		go func() { defer wg.Done(); https = probeWinRM(ctx, a, o.WinRMHTTPSPort, true, o) }()
		go func() { defer wg.Done(); h.RDP = probeRDP(ctx, a, o.RDPPort, o) }()
		wg.Wait()
		// HTTP zuerst: geht ohne Zertifikat, NTLM verschlüsselt die Nachrichten.
		switch {
		case http:
			h.WinRM = o.WinRMPort
		case https:
			h.WinRM, h.TLS = o.WinRMHTTPSPort, true
		}
	}
	switch {
	case h.SSH():
		h.Port = o.Port
		h.Network = sshx.IsNetworkBanner(h.Banner)
	case h.WinRM > 0:
		h.Port = h.WinRM
	case h.RDP:
		h.Port = o.RDPPort
	default:
		return Host{}, false
	}
	if !o.NoDNS {
		rctx, cancel := context.WithTimeout(ctx, time.Second)
		names, _ := net.DefaultResolver.LookupAddr(rctx, a.String())
		cancel()
		if len(names) > 0 {
			h.Name = strings.TrimSuffix(names[0], ".")
		}
	}
	return h, true
}

func dial(ctx context.Context, a netip.Addr, port int, o Options) (net.Conn, error) {
	d := net.Dialer{Timeout: o.Timeout}
	c, err := d.DialContext(ctx, "tcp", netip.AddrPortFrom(a, uint16(port)).String())
	if err != nil {
		return nil, err
	}
	_ = c.SetDeadline(time.Now().Add(o.Banner))
	return c, nil
}

// probeSSH: SSH-Kennung oder "" (zu, oder offen, aber kein SSH).
func probeSSH(ctx context.Context, a netip.Addr, o Options) string {
	c, err := dial(ctx, a, o.Port, o)
	if err != nil {
		return ""
	}
	defer c.Close()
	return readBanner(c)
}

// probeWinRM schickt eine leere Anfrage an /wsman (ohne Anmeldung). WinRM
// antwortet über http.sys: Kopf „Server: Microsoft-HTTPAPI/2.0“ und meist
// 401 mit Negotiate/Kerberos. Ein beliebiger Webserver auf dem Port zählt
// nicht. Das Zertifikat wird bei HTTPS nicht geprüft: Es geht hier nur ums
// Erkennen, es werden keine Zugangsdaten gesendet.
func probeWinRM(ctx context.Context, a netip.Addr, port int, useTLS bool, o Options) bool {
	c, err := dial(ctx, a, port, o)
	if err != nil {
		return false
	}
	defer c.Close()
	if useTLS {
		tc := tls.Client(c, &tls.Config{InsecureSkipVerify: true, ServerName: a.String()}) //nolint:gosec // nur Erkennung, es gehen keine Zugangsdaten raus
		if err := tc.HandshakeContext(ctx); err != nil {
			return false
		}
		c = tc
	}
	req := "POST /wsman HTTP/1.1\r\nHost: " + netip.AddrPortFrom(a, uint16(port)).String() +
		"\r\nContent-Type: application/soap+xml;charset=UTF-8\r\nContent-Length: 0\r\nConnection: close\r\n\r\n"
	if _, err := c.Write([]byte(req)); err != nil {
		return false
	}
	return isWinRMResponse(bufio.NewReaderSize(c, 2048))
}

// isWinRMResponse liest Statuszeile und Kopfzeilen einer HTTP-Antwort.
func isWinRMResponse(r *bufio.Reader) bool {
	status, err := r.ReadString('\n')
	if err != nil || !strings.HasPrefix(status, "HTTP/1.") {
		return false
	}
	code := ""
	if f := strings.Fields(status); len(f) > 1 {
		code = f[1]
	}
	httpapi, auth := false, false
	for i := 0; i < 40; i++ {
		line, err := r.ReadString('\n')
		line = strings.TrimRight(line, "\r\n")
		if line == "" || err != nil {
			break
		}
		k, v, _ := strings.Cut(line, ":")
		v = strings.ToLower(strings.TrimSpace(v))
		switch strings.ToLower(k) {
		case "server":
			httpapi = strings.Contains(v, "microsoft-httpapi")
		case "www-authenticate":
			auth = auth || strings.HasPrefix(v, "negotiate") || strings.HasPrefix(v, "kerberos") || strings.HasPrefix(v, "ntlm")
		}
	}
	return httpapi && (code == "401" || code == "405" || code == "411" || code == "415" || auth)
}

// rdpRequest: X.224 Connection Request mit RDP-Verhandlung (TLS + CredSSP
// erlaubt), wie ihn jeder Remotedesktop-Client als Erstes schickt.
var rdpRequest = []byte{0x03, 0x00, 0x00, 0x13, 0x0e, 0xe0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x01, 0x00, 0x08, 0x00, 0x03, 0x00, 0x00, 0x00}

// probeRDP: Antwortet der Port mit einem TPKT-Paket (03 00) und einer
// X.224-Bestätigung (0xD0), ist es Remotedesktop.
func probeRDP(ctx context.Context, a netip.Addr, port int, o Options) bool {
	c, err := dial(ctx, a, port, o)
	if err != nil {
		return false
	}
	defer c.Close()
	if _, err := c.Write(rdpRequest); err != nil {
		return false
	}
	buf := make([]byte, 11)
	n, _ := io.ReadAtLeast(c, buf, 6)
	return n >= 6 && bytes.HasPrefix(buf, []byte{0x03, 0x00}) && buf[5]&0xf0 == 0xd0
}

// readBanner liest die SSH-Kennung. Server dürfen davor andere Zeilen
// schicken (RFC 4253, 4.2); gesucht wird die erste Zeile mit "SSH-".
func readBanner(c net.Conn) string {
	r := bufio.NewReaderSize(c, 512)
	for i := 0; i < 10; i++ {
		line, err := r.ReadString('\n')
		line = strings.TrimRight(line, "\r\n")
		if strings.HasPrefix(line, "SSH-") {
			if len(line) > 255 {
				line = line[:255]
			}
			return line
		}
		if err != nil {
			return ""
		}
	}
	return ""
}

// Describe macht aus der SSH-Kennung etwas Lesbares:
// "SSH-2.0-OpenSSH_9.6p1 Ubuntu-3ubuntu13" → "OpenSSH 9.6p1 (Ubuntu)".
func Describe(banner string) string {
	v := banner
	if i := strings.Index(v, "-"); i >= 0 { // "SSH-"
		v = v[i+1:]
		if j := strings.Index(v, "-"); j >= 0 { // "2.0-"
			v = v[j+1:]
		}
	}
	soft, comment, _ := strings.Cut(v, " ")
	soft = strings.Replace(soft, "_", " ", 1)
	if soft == "" {
		soft = "SSH"
	}
	if comment != "" {
		os := comment
		if i := strings.IndexAny(os, "-_ "); i > 0 {
			os = os[:i]
		}
		return soft + " (" + os + ")"
	}
	return soft
}
