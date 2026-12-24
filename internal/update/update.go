// Package update: Auto-Update aus GitHub Releases.
//
// Ablauf:
//  1. GET https://api.github.com/repos/<Repo>/releases/latest (ohne Token,
//     öffentliches Repo; 60 Anfragen/h reichen, geprüft wird höchstens 1×/Tag).
//  2. Ist tag_name (vX.Y.Z) neuer als die laufende Version, wird das passende
//     Asset sshtermy_<os>_<arch>[.exe] und checksums.txt geladen.
//  3. Sicherheit:
//     - nur HTTPS zu github.com / objects.githubusercontent.com (Redirects
//     werden geprüft),
//     - SHA-256 des Downloads muss zu checksums.txt passen,
//     - checksums.txt muss mit dem eingebauten Ed25519-Schlüssel signiert sein
//     (checksums.txt.sig), sobald UpdatePubKey gesetzt ist. So kann auch ein
//     kompromittiertes GitHub-Konto ohne den privaten Signierschlüssel kein
//     Update unterschieben.
//  4. Austausch: die laufende Datei wird zu .old umbenannt (geht auch unter
//     Windows bei laufender .exe), die neue an ihren Platz geschrieben; beim
//     nächsten Start räumt Cleanup() die .old weg.
//  5. Neustart: Restart() startet die neue Datei (Unix: exec im selben
//     Prozess; Windows: Kindprozess im selben Konsolenfenster, der alte
//     wartet nur noch und beendet sich mit dessen Exit-Code).
package update

import (
	"context"
	"crypto/ed25519"
	"crypto/mldsa"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/version"
)

// Release: was die Oberfläche anzeigt.
type Release struct {
	Version string // ohne "v"
	Notes   string
	URL     string
	assets  map[string][]string // Name → Download-URLs (API zuerst, dann github.com/…/releases/download)
}

var allowedHosts = map[string]bool{
	"api.github.com": true, "github.com": true,
	"objects.githubusercontent.com": true, "release-assets.githubusercontent.com": true,
}

var errRedirect = errors.New("redirect")

// httpClient: Tests setzen einen eigenen ein.
var httpClient = client

// Zeitgrenzen: Abfragen (JSON) dürfen insgesamt jsonTimeout dauern. Die
// Programmdatei (30–40 MB) kann auf langsamen Leitungen länger brauchen;
// dort zählt, dass Daten fließen: stallTimeout ohne ein einziges Byte = Abbruch
// und neuer Versuch, binTimeout ist die äußerste Grenze.
var (
	jsonTimeout  = 2 * time.Minute
	binTimeout   = 30 * time.Minute
	stallTimeout = 60 * time.Second
)

var errStalled = errors.New("update: download stalled")

// progressMin: nur Downloads mit größerer Grenze (Programmdatei, App) melden
// Fortschritt; Prüfsummen und Signaturen sind winzig.
const progressMin = 1 << 20

func client() *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.ResponseHeaderTimeout = 30 * time.Second
	return &http.Client{
		Transport: tr,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if req.URL.Scheme != "https" || !allowedHosts[req.URL.Hostname()] || len(via) > 5 {
				return fmt.Errorf("%w: "+i18n.T("update: Weiterleitung nach %s abgelehnt"), errRedirect, req.URL.Host)
			}
			return nil
		},
	}
}

// retryWait: Pausen zwischen den Versuchen (Tests verkürzen sie).
var retryWait = []time.Duration{2 * time.Second, 5 * time.Second, 10 * time.Second}

// get lädt u. Vorübergehende Fehler (Netz, HTTP 429/5xx wie 502/503/504 von
// GitHubs Download-Servern) werden bis zu dreimal wiederholt.
func get(ctx context.Context, u, accept string, limit int64) ([]byte, error) {
	pu, err := url.Parse(u)
	if err != nil || pu.Scheme != "https" || !allowedHosts[pu.Hostname()] {
		return nil, fmt.Errorf(i18n.T("update: URL nicht erlaubt: %s"), u)
	}
	for i := 0; ; i++ {
		b, retry, err := getOnce(ctx, u, accept, limit)
		if err == nil || !retry || i >= len(retryWait) {
			return b, err
		}
		select {
		case <-ctx.Done():
			return nil, err
		case <-time.After(retryWait[i]):
		}
	}
}

func getOnce(parent context.Context, u, accept string, limit int64) ([]byte, bool, error) {
	total := jsonTimeout
	if accept == acceptBin {
		total = binTimeout
	}
	tctx, tcancel := context.WithTimeout(parent, total)
	defer tcancel()
	ctx, cancel := context.WithCancelCause(tctx)
	defer cancel(nil)
	idle := time.AfterFunc(stallTimeout, func() { cancel(errStalled) })
	defer idle.Stop()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	req.Header.Set("User-Agent", version.Short())
	req.Header.Set("Accept", accept)
	resp, err := httpClient().Do(req)
	if err != nil {
		return nil, parent.Err() == nil && !errors.Is(err, errRedirect), err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		if resp.StatusCode == 429 || resp.StatusCode >= 500 {
			return nil, true, fmt.Errorf(i18n.T("update: GitHub antwortet gerade nicht (HTTP %d), bitte später noch einmal versuchen"), resp.StatusCode)
		}
		return nil, false, fmt.Errorf(i18n.T("update: HTTP %d"), resp.StatusCode)
	}
	var body io.Reader = stallReader{resp.Body, idle}
	if p := progressFrom(parent); p != nil && accept == acceptBin && limit > progressMin {
		p.begin(resp.ContentLength)
		body = countReader{body, p}
	}
	b, err := io.ReadAll(io.LimitReader(body, limit))
	// Auch ohne Lesefehler: wurde wegen Stillstand abgebrochen, kann das Ende
	// des Körpers abgeschnitten sein (Verbindung zu = scheinbar fertig).
	if errors.Is(context.Cause(ctx), errStalled) && parent.Err() == nil {
		return nil, true, fmt.Errorf(i18n.T("update: Download kam %s lang nicht voran"), stallTimeout)
	}
	return b, err != nil && parent.Err() == nil, err
}

// stallReader verlängert die Leerlauf-Frist bei jedem empfangenen Byte.
type stallReader struct {
	r    io.Reader
	idle *time.Timer
}

func (s stallReader) Read(p []byte) (int, error) {
	n, err := s.r.Read(p)
	if n > 0 {
		s.idle.Reset(stallTimeout)
	}
	return n, err
}

const (
	acceptJSON = "application/vnd.github+json"
	acceptBin  = "application/octet-stream" // API-Asset-URL liefert damit die Datei statt JSON
)

// download probiert die Adressen eines Assets der Reihe nach.
func download(ctx context.Context, urls []string, limit int64) ([]byte, error) {
	err := errors.New(i18n.T("update: keine Download-Adresse"))
	for _, u := range urls {
		var b []byte
		if b, err = get(ctx, u, acceptBin, limit); err == nil {
			return b, nil
		}
		if ctx.Err() != nil {
			break
		}
	}
	return nil, err
}

// AssetName: sshtermy_windows_arm64.exe, sshtermy_darwin_arm64, …
func AssetName() string {
	n := fmt.Sprintf("sshtermy_%s_%s", runtime.GOOS, runtime.GOARCH)
	if runtime.GOOS == "windows" {
		n += ".exe"
	}
	return n
}

// apiBase: GitHub-API. Variable für Tests.
var apiBase = "https://api.github.com"

type ghRelease struct {
	Tag       string    `json:"tag_name"`
	Body      string    `json:"body"`
	HTML      string    `json:"html_url"`
	Draft     bool      `json:"draft"`
	Pre       bool      `json:"prerelease"`
	Published time.Time `json:"published_at"`
	Assets    []struct {
		Name string `json:"name"`
		API  string `json:"url"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

// usable: ein fertiges Release, neuer als dieses Programm und nicht das
// zurückgenommene (guard.go).
func (r ghRelease) usable() bool {
	v := strings.TrimPrefix(r.Tag, "v")
	return !r.Draft && !r.Pre && Newer(v, version.Version) && v != skipped()
}

func (r ghRelease) release() *Release {
	rel := &Release{Version: strings.TrimPrefix(r.Tag, "v"), Notes: r.Body, URL: r.HTML, assets: map[string][]string{}}
	for _, a := range r.Assets {
		// Der API-Weg ist verlässlicher; github.com/…/releases/download
		// antwortet zeitweise mit 504.
		for _, u := range []string{a.API, a.URL} {
			if u != "" {
				rel.assets[a.Name] = append(rel.assets[a.Name], u)
			}
		}
	}
	return rel
}

// Check fragt das neueste Release ab. nil, nil = schon aktuell.
func Check(ctx context.Context) (*Release, error) {
	raw, err := get(ctx, apiBase+"/repos/"+version.Repo+"/releases/latest", acceptJSON, 1<<20)
	if err != nil {
		return nil, err
	}
	var r ghRelease
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, err
	}
	if !r.usable() {
		return nil, nil
	}
	return r.release(), nil
}

// Latest liefert das neueste veröffentlichte Release, auch wenn es nicht
// neuer ist als diese Version (Check gibt dann nil zurück). Für Downloads,
// die nichts mit dem eigenen Update zu tun haben, etwa die Linux-Datei für
// einen Vermittler auf einem anderen Server.
func Latest(ctx context.Context) (*Release, error) {
	raw, err := get(ctx, apiBase+"/repos/"+version.Repo+"/releases/latest", acceptJSON, 1<<20)
	if err != nil {
		return nil, err
	}
	var r ghRelease
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, err
	}
	if r.Draft || r.Pre || r.Tag == "" {
		return nil, errors.New(i18n.T("update: kein veröffentlichtes Release gefunden"))
	}
	return r.release(), nil
}

// CheckAged ist der Kanal „stabil“: das neueste Release, das seit
// mindestens minAge veröffentlicht ist. Jede Änderung wird sofort ein
// Release; wer wartet, bekommt nur Versionen, die andere schon eine Weile
// benutzen und die nicht gleich wieder ersetzt wurden. minAge <= 0 = Check.
func CheckAged(ctx context.Context, minAge time.Duration) (*Release, error) {
	if minAge <= 0 {
		return Check(ctx)
	}
	raw, err := get(ctx, apiBase+"/repos/"+version.Repo+"/releases?per_page=50", acceptJSON, 8<<20)
	if err != nil {
		return nil, err
	}
	var list []ghRelease
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, err
	}
	var best *ghRelease
	for i := range list {
		r := &list[i]
		if !r.usable() || r.Published.IsZero() || now().Sub(r.Published) < minAge {
			continue
		}
		if best == nil || Newer(strings.TrimPrefix(r.Tag, "v"), strings.TrimPrefix(best.Tag, "v")) {
			best = r
		}
	}
	if best == nil {
		return nil, nil
	}
	return best.release(), nil
}

// now: Variable für Tests.
var now = time.Now

// Newer: ist a > b? (semver MAJOR.MINOR.PATCH; "dev" ist immer älter)
func Newer(a, b string) bool {
	pa, okA := parse(a)
	pb, okB := parse(b)
	if !okA {
		return false
	}
	if !okB {
		return true
	}
	for i := 0; i < 3; i++ {
		if pa[i] != pb[i] {
			return pa[i] > pb[i]
		}
	}
	return false
}

func parse(v string) ([3]int, bool) {
	var out [3]int
	parts := strings.Split(strings.SplitN(v, "-", 2)[0], ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// Apply lädt, prüft und tauscht die laufende Datei aus.
func Apply(ctx context.Context, rel *Release) error {
	if cmd := Managed(); cmd != "" {
		return ManagedError{cmd}
	}
	if app := AppBundle(); app != "" {
		return applyApp(ctx, rel, app)
	}
	bin, err := FetchAsset(ctx, rel, AssetName())
	if err != nil {
		return err
	}
	return replaceSelf(bin, rel.Version)
}

// FetchAsset lädt eine Programmdatei aus dem Release und prüft Prüfsumme und
// (bei signierten Builds) die Signatur – z. B. die Linux-Datei für einen
// Server, auf dem der Vermittler-Assistent einen Vermittler einrichtet.
func FetchAsset(ctx context.Context, rel *Release, name string) ([]byte, error) {
	if rel == nil {
		return nil, errors.New(i18n.T("update: kein Release zum Herunterladen"))
	}
	binURL, ok1 := rel.assets[name]
	sumURL, ok2 := rel.assets["checksums.txt"]
	if !ok1 || !ok2 {
		return nil, fmt.Errorf(i18n.T("update: Release enthält %s oder checksums.txt nicht"), name)
	}
	sums, err := download(ctx, sumURL, 64<<10)
	if err != nil {
		return nil, err
	}
	if version.UpdatePubKey != "" {
		sigURL, ok := rel.assets["checksums.txt.sig"]
		if !ok {
			return nil, errors.New(i18n.T("update: Signatur fehlt"))
		}
		sig, err := download(ctx, sigURL, 1024)
		if err != nil {
			return nil, err
		}
		if err := VerifySignature(sums, sig, version.UpdatePubKey); err != nil {
			return nil, err
		}
		// Zweite, quantensichere Signatur (ML-DSA-65): beide müssen passen,
		// damit ein Angreifer beide Verfahren brechen müsste.
		if version.UpdatePQPubKey != "" {
			pqURL, ok := rel.assets["checksums.txt.mldsa"]
			if !ok {
				return nil, errors.New(i18n.T("update: quantensichere Signatur fehlt"))
			}
			pq, err := download(ctx, pqURL, 16<<10)
			if err != nil {
				return nil, err
			}
			if err := VerifyPQSignature(sums, pq, version.UpdatePQPubKey); err != nil {
				return nil, err
			}
		}
		// Die Signatur gilt nur zusammen mit der Versionszeile: sonst ließe
		// sich ein älteres, ebenfalls signiertes Release als neues ausgeben.
		if err := SumsVersion(sums, rel.Version); err != nil {
			return nil, err
		}
	}
	want := ""
	for _, l := range strings.Split(string(sums), "\n") {
		f := strings.Fields(l)
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == name {
			want = strings.ToLower(f[0])
		}
	}
	if want == "" {
		return nil, errors.New(i18n.T("update: keine Prüfsumme für ") + name)
	}
	bin, err := download(ctx, binURL, 200<<20)
	if err != nil {
		return nil, err
	}
	got := sha256.Sum256(bin)
	if hex.EncodeToString(got[:]) != want {
		return nil, errors.New(i18n.T("update: Prüfsumme stimmt nicht, Download verworfen"))
	}
	progressFrom(ctx).setPhase(PhaseInstall)
	return bin, nil
}

// SumsVersionLine: erste Zeile von checksums.txt, die release.yml vor dem
// Signieren schreibt. Ältere Versionen überlesen sie (drei Felder statt zwei).
func SumsVersionLine(v string) string { return "# sshtermy v" + strings.TrimPrefix(v, "v") }

// SumsVersion: nennt die signierte checksums.txt genau die Version, die
// installiert werden soll?
func SumsVersion(sums []byte, want string) error {
	line := SumsVersionLine(want)
	for _, l := range strings.Split(string(sums), "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "# sshtermy v") {
			if l == line {
				return nil
			}
			return fmt.Errorf(i18n.T("update: signierte Prüfsummen gehören zu %s, nicht zu v%s – Download verworfen"), strings.TrimPrefix(l, "# sshtermy "), strings.TrimPrefix(want, "v"))
		}
	}
	return errors.New(i18n.T("update: signierte Prüfsummen nennen keine Version – Download verworfen"))
}

// VerifySignature prüft eine Ed25519-Signatur (Rohbytes oder hex) über data.
func VerifySignature(data, sig []byte, pubHex string) error {
	pub, err := hex.DecodeString(strings.TrimSpace(pubHex))
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return errors.New(i18n.T("update: eingebauter Schlüssel ungültig"))
	}
	s := sig
	if d, err := hex.DecodeString(strings.TrimSpace(string(sig))); err == nil {
		s = d
	}
	if !ed25519.Verify(pub, data, s) {
		return errors.New(i18n.T("update: Signatur ungültig, Update abgelehnt"))
	}
	return nil
}

// VerifyPQSignature prüft eine ML-DSA-65-Signatur (hex oder Rohbytes) über data.
func VerifyPQSignature(data, sig []byte, pubHex string) error {
	raw, err := hex.DecodeString(strings.TrimSpace(pubHex))
	if err != nil {
		return errors.New(i18n.T("update: eingebauter Schlüssel ungültig"))
	}
	pub, err := mldsa.NewPublicKey(mldsa.MLDSA65(), raw)
	if err != nil {
		return errors.New(i18n.T("update: eingebauter Schlüssel ungültig"))
	}
	s := sig
	if d, err := hex.DecodeString(strings.TrimSpace(string(sig))); err == nil {
		s = d
	}
	if mldsa.Verify(pub, data, s, &mldsa.Options{Context: version.UpdatePQContext}) != nil {
		return errors.New(i18n.T("update: quantensichere Signatur ungültig, Update abgelehnt"))
	}
	return nil
}

// exePath merkt sich den Pfad der Programmdatei beim Start. Später geht das
// nicht mehr zuverlässig: unter Linux zeigt os.Executable() nach dem
// Umbenennen auf die .old-Datei.
var exePath string

// Executable: Pfad der Programmdatei, wie er beim Start war.
func Executable() (string, error) {
	if exePath != "" {
		return exePath, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	exePath = exe
	return exe, nil
}

// SetExecutable: Die Programmdatei ist umgezogen (Mac-App, internal/macapp);
// Updates und Neustart nehmen ab jetzt den neuen Pfad.
func SetExecutable(p string) { exePath = p }

func replaceSelf(bin []byte, ver string) error {
	exe, err := Executable()
	if err != nil {
		return err
	}
	tmp := newPath(exe)
	if err := os.WriteFile(tmp, bin, 0o755); err != nil {
		return fmt.Errorf(i18n.T("update: keine Schreibrechte im Programmordner: %w"), err)
	}
	// Erst prüfen, dann tauschen: startet die neue Datei nicht oder ist sie
	// nicht die angekündigte Version, bleibt alles beim Alten (guard.go).
	if err := selfTest(tmp, ver); err != nil {
		os.Remove(tmp)
		return err
	}
	return swapIn(exe, tmp, ver)
}

// Cleanup merkt sich den Programmpfad und entfernt alte Stände früherer
// Updates (was noch läuft, bleibt liegen und fällt beim nächsten Mal weg).
func Cleanup() {
	exe, err := Executable()
	if err != nil {
		return
	}
	dst, _ := target()
	if dst != exe {
		cleanupApp(dst)
	}
	if _, err := os.Stat(pendingPath(dst)); err == nil {
		return // unbestätigtes Update: der alte Stand wird für den Rückfall gebraucht
	}
	_ = os.Remove(newPath(exe)) // Rest eines abgebrochenen Updates
	dir := filepath.Dir(dst)
	prefix := filepath.Base(statePath(dst, "."))
	ents, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range ents {
		n := e.Name()
		if strings.HasPrefix(n, prefix) && strings.HasSuffix(n, ".old") && (dst != exe || !e.IsDir()) {
			_ = os.RemoveAll(filepath.Join(dir, n))
		}
	}
}

// Signed: prüft dieser Build die Signatur von Updates? Offizielle Releases
// tragen den Schlüssel (release.yml, UPDATE_PUBKEY); wer selbst baut, ohne
// ihn zu setzen, bekommt Updates nur mit Prüfsumme. Die Oberfläche warnt
// dann und fragt vor dem Austausch nach.
func Signed() bool { return version.UpdatePubKey != "" }
