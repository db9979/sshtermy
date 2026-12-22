package relay

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/tls"
	"crypto/x509"
	"testing"
)

// Zertifikate auf P-384 (BSI, Dezember 2026), Schlüsseltausch hybrid
// quantensicher (X25519MLKEM768, Standard in Go ab 1.24).
func TestTLSPostQuantumAndP384(t *testing.T) {
	cert, err := memCert("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if k, ok := cert.PrivateKey.(*ecdsa.PrivateKey); !ok || k.Curve != elliptic.P384() {
		t.Fatalf("LAN-Zertifikat nicht P-384: %T", cert.PrivateKey)
	}
	srv, err := selfSigned(t.TempDir(), "https://relay.example:8443")
	if err != nil {
		t.Fatal(err)
	}
	if k, ok := srv.PrivateKey.(*ecdsa.PrivateKey); !ok || k.Curve != elliptic.P384() {
		t.Fatalf("Vermittler-Zertifikat nicht P-384: %T", srv.PrivateKey)
	}
	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{cert}})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		c, err := ln.Accept()
		if err == nil {
			_ = c.(*tls.Conn).Handshake()
			c.Close()
		}
	}()
	fp := CertFP(cert.Certificate[0])
	cfg := &tls.Config{MinVersion: tls.VersionTLS13, InsecureSkipVerify: true,
		VerifyPeerCertificate: func(raw [][]byte, _ [][]*x509.Certificate) error {
			if CertFP(raw[0]) != fp {
				t.Error("Pin passt nicht")
			}
			return nil
		}}
	c, err := tls.Dial("tcp", ln.Addr().String(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if st := c.ConnectionState(); st.CurveID != tls.X25519MLKEM768 {
		t.Fatalf("Schlüsseltausch %v statt X25519MLKEM768", st.CurveID)
	}
}
