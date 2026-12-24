// Package liveinv holt Server direkt aus einem Inventar: Proxmox VE,
// NetBox, Hetzner Cloud und AWS EC2. Anders als der Datei-Import
// (internal/importer) bleibt eine Quelle eingerichtet: Jeder Abruf
// vergleicht den Stand der Quelle mit den Verbindungen, die schon aus ihr
// stammen (Source.Links), und schlägt neue, geänderte und verschwundene
// Server vor (Plan).
//
// Zugangsdaten bleiben auf diesem Rechner (verschlüsselt, nicht im Sync);
// statt des Tokens kann ein Passwortmanager-Verweis stehen (pwsource).
// Gelesen wird nur: Kein Abruf ändert etwas in der Quelle.
package liveinv

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/i18n"
)

// Kind: Art der Quelle.
type Kind string

const (
	Proxmox Kind = "proxmox"
	NetBox  Kind = "netbox"
	Hetzner Kind = "hetzner"
	AWS     Kind = "aws"
)

// Kinds: alle Arten in der Reihenfolge des Formulars.
var Kinds = []Kind{Proxmox, NetBox, Hetzner, AWS}

// Label: Anzeigename.
func (k Kind) Label() string {
	switch k {
	case Proxmox:
		return "Proxmox VE"
	case NetBox:
		return "NetBox"
	case Hetzner:
		return "Hetzner Cloud"
	case AWS:
		return "AWS EC2"
	}
	return string(k)
}

// KindOf: Art zum Anzeigenamen (Formular).
func KindOf(label string) Kind {
	for _, k := range Kinds {
		if k.Label() == label || string(k) == label {
			return k
		}
	}
	return ""
}

// Link: eine Verbindung, die aus der Quelle stammt, mit Name und Adresse
// beim letzten Abgleich. Hat jemand die Verbindung seitdem selbst
// geändert, überschreibt ein neuer Abgleich das nicht.
type Link struct {
	ConnID string `json:"conn"`
	Name   string `json:"name,omitempty"`
	Host   string `json:"host,omitempty"`
}

// Auto: was beim Start (und dann alle AutoEvery) geschieht.
type Auto string

const (
	AutoOff   Auto = ""      // nur auf Knopfdruck
	AutoCheck Auto = "check" // prüfen und melden
	AutoApply Auto = "apply" // neue anlegen, geänderte Adressen nachziehen; Löschen nur melden
)

// AutoEvery: Abstand der automatischen Abgleiche, solange sshTermy läuft.
const AutoEvery = 6 * time.Hour

// Source: eine eingerichtete Inventar-Quelle.
type Source struct {
	ID   string `json:"id"`
	Kind Kind   `json:"kind"`
	Name string `json:"name"`
	// URL: Proxmox „https://pve:8006“, NetBox „https://netbox.firma.de“.
	// Bei Hetzner und AWS leer (= offizielle Adresse); gesetzt nur für
	// eigene Endpunkte.
	URL string `json:"url,omitempty"`
	// TokenID: Proxmox „benutzer@pve!name“, AWS Access Key ID (leer =
	// Umgebung bzw. ~/.aws/credentials).
	TokenID string `json:"token_id,omitempty"`
	// Secret: Token bzw. Secret Access Key oder ein Passwortmanager-Verweis
	// (op://…, bw:…, pass:…, cmd:…). Nur in sources.enc auf diesem Rechner.
	Secret  string `json:"secret,omitempty"`
	Regions string `json:"regions,omitempty"` // AWS: „eu-central-1, us-east-1“
	Profile string `json:"profile,omitempty"` // AWS: Profil in ~/.aws/credentials
	Folder  string `json:"folder,omitempty"`  // Zielordner (leer = Name)
	User    string `json:"user,omitempty"`    // Benutzer für neue Verbindungen
	// Filter: Wörter, die in Name, Ordner, Rolle oder Tags vorkommen müssen;
	// bei NetBox wird „schlüssel=wert“ als API-Filter mitgeschickt.
	Filter  string `json:"filter,omitempty"`
	Private bool   `json:"private,omitempty"` // private Adresse vorziehen (Hetzner, AWS)
	Stopped bool   `json:"stopped,omitempty"` // auch ausgeschaltete Server
	// Pin: SHA-256 des Serverzertifikats, dem vertraut wurde (selbst
	// signiert, z. B. Proxmox im Auslieferungszustand).
	Pin  string `json:"pin,omitempty"`
	Auto Auto   `json:"auto,omitempty"`

	Links map[string]Link `json:"links,omitempty"`

	Last      time.Time `json:"last,omitempty"`
	LastErr   string    `json:"last_err,omitempty"`
	LastCount int       `json:"last_count,omitempty"`
}

// FolderName: Zielordner neuer Verbindungen.
func (s *Source) FolderName() string {
	if f := strings.TrimSpace(s.Folder); f != "" {
		return f
	}
	if n := strings.TrimSpace(s.Name); n != "" {
		return n
	}
	return s.Kind.Label()
}

// Check: Pflichtangaben je Art (für das Formular).
func (s *Source) Check() error {
	switch s.Kind {
	case Proxmox:
		if s.URL == "" {
			return errors.New(i18n.T("Adresse fehlt, z. B. https://pve.firma.de:8006"))
		}
		if s.Secret == "" {
			return errors.New(i18n.T("API-Token fehlt (Rechenzentrum › Berechtigungen › API-Token)"))
		}
		if !strings.Contains(s.TokenID, "!") && !strings.Contains(s.Secret, "!") {
			return errors.New(i18n.T("Token-ID wie benutzer@pve!name angeben"))
		}
	case NetBox:
		if s.URL == "" {
			return errors.New(i18n.T("Adresse fehlt, z. B. https://netbox.firma.de"))
		}
		if s.Secret == "" {
			return errors.New(i18n.T("API-Token fehlt (Profil › API-Tokens)"))
		}
	case Hetzner:
		if s.Secret == "" {
			return errors.New(i18n.T("API-Token fehlt (Cloud Console › Projekt › Sicherheit › API-Tokens, Lesen reicht)"))
		}
	case AWS:
		if len(s.RegionList()) == 0 {
			return errors.New(i18n.T("mindestens eine Region angeben, z. B. eu-central-1"))
		}
		if (s.TokenID == "") != (s.Secret == "") {
			return errors.New(i18n.T("Access Key ID und Secret nur zusammen angeben (oder beide leer = ~/.aws/credentials)"))
		}
	default:
		return errors.New(i18n.T("unbekannte Art"))
	}
	if s.URL != "" {
		u, err := url.Parse(baseURL(s.URL, 0))
		if err != nil || u.Host == "" {
			return errors.New(i18n.T("Adresse nicht lesbar"))
		}
	}
	return nil
}

// RegionList: AWS-Regionen, getrennt durch Komma oder Leerzeichen.
func (s *Source) RegionList() []string {
	var out []string
	for _, r := range strings.FieldsFunc(s.Regions, func(r rune) bool { return r == ',' || r == ';' || r == ' ' }) {
		if r = strings.TrimSpace(r); r != "" {
			out = append(out, r)
		}
	}
	return out
}

// Item: ein Server in der Quelle.
type Item struct {
	Key     string   `json:"key"`  // stabile Kennung: „qemu/101“, „dev/12“, „srv/4711“, „i-0abc…“
	Name    string   `json:"name"` // Anzeigename
	Host    string   `json:"host"` // Adresse, leer = keine gefunden
	Sub     string   `json:"sub,omitempty"`
	Tags    []string `json:"tags,omitempty"`
	Role    string   `json:"role,omitempty"` // Rolle, Plattform, Typ
	OS      string   `json:"os,omitempty"`
	State   string   `json:"state,omitempty"`
	Windows bool     `json:"windows,omitempty"`
	Network bool     `json:"network,omitempty"` // Switch, Router, Firewall
	Node    bool     `json:"node,omitempty"`    // Proxmox-Knoten selbst
}

// Result: Stand der Quelle bei einem Abruf.
type Result struct {
	Items  []Item // mit Adresse
	NoAddr []Item // ohne Adresse (Proxmox ohne Gast-Agent, NetBox ohne primäre IP)
	Warn   []string
}

// CertError: das Serverzertifikat ist nicht vertrauenswürdig (meist selbst
// signiert). Fingerprint kann der Nutzer bestätigen (Source.Pin).
type CertError struct {
	Fingerprint string
	Subject     string
	Err         error
}

func (e *CertError) Error() string {
	return fmt.Sprintf(i18n.T("Zertifikat nicht vertrauenswürdig (%s, SHA-256 %s)"), e.Subject, ShortPin(e.Fingerprint))
}

func (e *CertError) Unwrap() error { return e.Err }

// ShortPin: Fingerabdruck in Vierergruppen gekürzt zum Vergleichen.
func ShortPin(p string) string {
	if len(p) < 16 {
		return p
	}
	return strings.ToUpper(p[:8] + "…" + p[len(p)-8:])
}

// Fetch holt den Stand einer Quelle. secret ist der aufgelöste Token
// (Passwortmanager schon abgefragt).
func Fetch(ctx context.Context, s Source, secret string) (Result, error) {
	c := &client{src: s, secret: secret, http: httpClient(s.Pin)}
	var r Result
	var err error
	switch s.Kind {
	case Proxmox:
		r, err = c.proxmox(ctx)
	case NetBox:
		r, err = c.netbox(ctx)
	case Hetzner:
		r, err = c.hetzner(ctx)
	case AWS:
		r, err = c.aws(ctx)
	default:
		return r, errors.New(i18n.T("unbekannte Art"))
	}
	if err != nil {
		return r, certErr(err)
	}
	r.Items = filter(r.Items, s.Filter)
	r.NoAddr = filter(r.NoAddr, s.Filter)
	return r, nil
}

type client struct {
	src    Source
	secret string
	http   *http.Client
}

// Timeout je Anfrage.
var Timeout = 20 * time.Second

func httpClient(pin string) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	if pin != "" {
		want := strings.ToLower(pin)
		tr.TLSClientConfig.InsecureSkipVerify = true // ersetzt durch den Vergleich mit dem Fingerabdruck
		tr.TLSClientConfig.VerifyConnection = func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 || Fingerprint(cs.PeerCertificates[0]) != want {
				return errors.New(i18n.T("Zertifikat hat sich geändert (Fingerabdruck passt nicht mehr)"))
			}
			return nil
		}
	}
	return &http.Client{Transport: tr, Timeout: Timeout,
		// Weiterleitungen nur auf denselben Server: der Token geht sonst mit
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > 0 && req.URL.Host != via[0].URL.Host {
				return errors.New(i18n.T("Weiterleitung auf einen anderen Server abgelehnt"))
			}
			if len(via) >= 5 {
				return errors.New(i18n.T("zu viele Weiterleitungen"))
			}
			return nil
		}}
}

// Fingerprint: SHA-256 über das Zertifikat (wie im Browser), klein, ohne Doppelpunkte.
func Fingerprint(c *x509.Certificate) string {
	h := sha256.Sum256(c.Raw)
	return hex.EncodeToString(h[:])
}

func certErr(err error) error {
	var ve *tls.CertificateVerificationError
	if errors.As(err, &ve) && len(ve.UnverifiedCertificates) > 0 {
		c := ve.UnverifiedCertificates[0]
		subj := c.Subject.CommonName
		if subj == "" && len(c.DNSNames) > 0 {
			subj = c.DNSNames[0]
		}
		return &CertError{Fingerprint: Fingerprint(c), Subject: subj, Err: err}
	}
	return err
}

// baseURL ergänzt https:// und (Proxmox) den Standardport.
func baseURL(raw string, defPort int) string {
	raw = strings.TrimRight(strings.TrimSpace(raw), "/")
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	if defPort > 0 && u.Port() == "" {
		u.Host = net.JoinHostPort(u.Hostname(), fmt.Sprint(defPort))
	}
	return strings.TrimRight(u.String(), "/")
}

// HTTPError: Antwort mit Fehlerstatus, Text verständlich gemacht.
type HTTPError struct {
	Status int
	Body   string
}

func (e *HTTPError) Error() string {
	switch e.Status {
	case 401:
		return i18n.T("Anmeldung abgelehnt (401): Token falsch oder abgelaufen")
	case 403:
		return i18n.T("keine Berechtigung (403): dem Token fehlen Leserechte")
	case 404:
		return i18n.T("Adresse nicht gefunden (404): stimmt die URL?")
	}
	b := strings.TrimSpace(e.Body)
	if len(b) > 160 {
		b = b[:160] + "…"
	}
	return fmt.Sprintf("HTTP %d %s", e.Status, b)
}

// getJSON: GET mit Kopfzeilen, Antwort als JSON nach v.
func (c *client) getJSON(ctx context.Context, u string, hdr map[string]string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "sshTermy")
	for k, val := range hdr {
		req.Header.Set(k, val)
	}
	return c.do(req, func(body []byte) error { return json.Unmarshal(body, v) })
}

// maxBody: mehr liest kein Abruf (große NetBox-Seiten haben ~2 MB).
const maxBody = 32 << 20

func (c *client) do(req *http.Request, parse func([]byte) error) error {
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return &HTTPError{Status: resp.StatusCode, Body: string(body)}
	}
	if err := parse(body); err != nil {
		return fmt.Errorf(i18n.T("Antwort nicht lesbar: %v"), err)
	}
	return nil
}

// filter: alle Wörter (ohne „=“) müssen in Name, Unterordner, Rolle, OS
// oder einem Tag vorkommen; „-wort“ schließt aus.
func filter(items []Item, f string) []Item {
	var words []string
	for _, w := range strings.Fields(strings.ToLower(f)) {
		if !strings.Contains(w, "=") {
			words = append(words, w)
		}
	}
	if len(words) == 0 {
		return items
	}
	var out []Item
	for _, it := range items {
		hay := strings.ToLower(strings.Join(append([]string{it.Name, it.Sub, it.Role, it.OS, it.Host}, it.Tags...), " "))
		ok := true
		for _, w := range words {
			if neg, found := strings.CutPrefix(w, "-"); found && neg != "" {
				if strings.Contains(hay, neg) {
					ok = false
				}
			} else if !strings.Contains(hay, w) {
				ok = false
			}
		}
		if ok {
			out = append(out, it)
		}
	}
	return out
}

// netWords: Hinweise in Rolle/Plattform auf ein Netzwerkgerät (wie der CSV-Import).
var netWords = []string{"switch", "router", "firewall", "aruba", "procurve", "cisco", "nxos", "junos", "juniper", "mikrotik", "routeros", "comware", "fortigate", "fortinet", "unifi", "ubiquiti", "access point", "accesspoint", "access-point"}

func isNetwork(role string) bool {
	role = strings.ToLower(role)
	if role == "" {
		return false
	}
	for _, w := range netWords {
		if strings.Contains(role, w) {
			return true
		}
	}
	return false
}

func isWindows(os string) bool {
	os = strings.ToLower(os)
	return strings.Contains(os, "windows") || strings.HasPrefix(os, "win") || strings.HasPrefix(os, "w2k")
}

// stripCIDR: „10.0.0.5/24“ → „10.0.0.5“.
func stripCIDR(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '/'); i > 0 {
		return s[:i]
	}
	return s
}

// usableIP: keine Loopback-, Link-Local- oder leeren Adressen.
func usableIP(s string) bool {
	ip := net.ParseIP(stripCIDR(s))
	if ip == nil {
		return false
	}
	return !ip.IsLoopback() && !ip.IsLinkLocalUnicast() && !ip.IsUnspecified() && !ip.IsMulticast()
}

func isV4(s string) bool {
	ip := net.ParseIP(stripCIDR(s))
	return ip != nil && ip.To4() != nil
}
