// Package tlscheck prüft das TLS-Zertifikat einer Weboberfläche von außen
// (Switch-GUI, iLO/iDRAC, Proxmox, eigene Webserver): Aussteller, Namen,
// Laufzeit und ob die Kette gültig ist. Die Prüfung schlägt nie hart fehl,
// nur weil das Zertifikat ungültig ist: gerade selbst signierte Geräte
// sollen ihr Ablaufdatum zeigen. Idee aus Netrix (TLS inspector).
package tlscheck

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"strconv"
	"strings"
	"time"
)

// Ports, die eine Ordnerprüfung je Host versucht (Weboberflächen).
var Ports = []int{443, 8443, 8006, 9443}

// DialFunc baut die TCP-Verbindung (direkt oder über SSH).
type DialFunc func(ctx context.Context, network, addr string) (net.Conn, error)

type Result struct {
	Host       string
	Port       int
	Version    string
	Cipher     string
	Subject    string
	Issuer     string
	NotBefore  time.Time
	NotAfter   time.Time
	Names      []string // DNS- und IP-Namen (SAN)
	Chain      int      // Zertifikate, die der Server schickt
	SelfSigned bool
	VerifyErr  string // "" = Kette gültig und Name passt
}

// Level: 0 gut, 1 Warnung (läuft bald ab oder nicht vertrauenswürdig), 2 schlecht (abgelaufen).
func (r Result) Level(now time.Time) int {
	switch d := r.DaysLeft(now); {
	case d < 0:
		return 2
	case d < 30 || r.VerifyErr != "":
		return 1
	}
	return 0
}

// DaysLeft: ganze Tage bis zum Ablauf (negativ = abgelaufen).
func (r Result) DaysLeft(now time.Time) int {
	d := r.NotAfter.Sub(now)
	if d < 0 {
		return -int((-d).Hours()/24) - 1
	}
	return int(d.Hours() / 24)
}

// Check verbindet sich mit host:port und liest das Zertifikat.
func Check(ctx context.Context, dial DialFunc, host string, port int, timeout time.Duration) (Result, error) {
	if dial == nil {
		var d net.Dialer
		dial = d.DialContext
	}
	if port == 0 {
		port = 443
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	raw, err := dial(ctx, "tcp", addr)
	if err != nil {
		return Result{}, err
	}
	defer raw.Close()
	if dl, ok := ctx.Deadline(); ok {
		_ = raw.SetDeadline(dl)
	}
	cfg := &tls.Config{InsecureSkipVerify: true} //nolint:gosec // Prüfung selbst unten, Ergebnis wird nur angezeigt
	if net.ParseIP(host) == nil {
		cfg.ServerName = host
	}
	c := tls.Client(raw, cfg)
	if err := c.HandshakeContext(ctx); err != nil {
		return Result{}, err
	}
	st := c.ConnectionState()
	if len(st.PeerCertificates) == 0 {
		return Result{}, errors.New("no certificate")
	}
	leaf := st.PeerCertificates[0]
	r := Result{Host: host, Port: port, Version: tls.VersionName(st.Version), Cipher: tls.CipherSuiteName(st.CipherSuite),
		Subject: name(leaf.Subject.CommonName, leaf.Subject.Organization), Issuer: name(leaf.Issuer.CommonName, leaf.Issuer.Organization),
		NotBefore: leaf.NotBefore, NotAfter: leaf.NotAfter, Chain: len(st.PeerCertificates),
		SelfSigned: leaf.Subject.String() == leaf.Issuer.String() && leaf.CheckSignatureFrom(leaf) == nil}
	r.Names = append(r.Names, leaf.DNSNames...)
	for _, ip := range leaf.IPAddresses {
		r.Names = append(r.Names, ip.String())
	}
	r.VerifyErr = verify(st.PeerCertificates, host)
	return r, nil
}

func name(cn string, org []string) string {
	if cn != "" {
		return cn
	}
	return strings.Join(org, ", ")
}

func verify(chain []*x509.Certificate, host string) string {
	inter := x509.NewCertPool()
	for _, c := range chain[1:] {
		inter.AddCert(c)
	}
	_, err := chain[0].Verify(x509.VerifyOptions{DNSName: host, Intermediates: inter})
	if err == nil {
		return ""
	}
	var ua x509.UnknownAuthorityError
	var hn x509.HostnameError
	var ci x509.CertificateInvalidError
	switch {
	case errors.As(err, &hn):
		return "name"
	case errors.As(err, &ci) && ci.Reason == x509.Expired:
		return "expired"
	case errors.As(err, &ua):
		return "untrusted"
	}
	return err.Error()
}
