// Package vault verschlüsselt den gesamten Datenbestand von sshtermy.
//
// # Sicherheitsmodell (bitte vor Änderungen lesen)
//
// Schlüsselhierarchie (Envelope Encryption):
//
//		Master-Passwort ──Argon2id──▶ KEK_pw ──AES-256-GCM──┐
//		                                                     ├──▶ DEK (32 Byte, zufällig)
//		Windows-Anmeldung ──DPAPI (CryptProtectData)─────────┘        │
//		                                                               ▼
//		                                   AES-256-GCM(DEK) über den gesamten Store
//		                                   (Verbindungen, Passwörter, Keys, API-Keys)
//
//	  - DEK (Data Encryption Key): 256 Bit aus crypto/rand. Er verschlüsselt den
//	    kompletten JSON-Store in einem Stück. Dadurch sind nicht nur Passwörter,
//	    sondern auch Hostnamen, Benutzer und Tunnel-Ziele geschützt (Metadaten).
//	  - AES-256-GCM: authentifizierte Verschlüsselung. Jede Änderung am Chiffrat
//	    oder am Header (KDF-Parameter, Wraps) lässt das Entschlüsseln scheitern,
//	    weil der Header als "Additional Authenticated Data" (AAD) mitgeprüft wird.
//	    Für jedes Speichern wird eine neue 96-Bit-Nonce aus crypto/rand gezogen;
//	    bei zufälligen Nonces ist das bis ~2^32 Speichervorgänge pro DEK sicher.
//	  - Master-Passwort: wird nie gespeichert. Argon2id (RFC 9106, speicherhart,
//	    Standard seit Dezember 2026: t=3, m=256 MiB, p=4; Dateien mit
//	    schwächeren Werten werden beim nächsten Entsperren per Passwort
//	    nachgezogen, UpgradeKDF) leitet daraus den KEK ab, der den DEK
//	    "einwickelt" (wrap). Falsches Passwort ⇒ GCM-Tag passt nicht ⇒ Fehler,
//	    ohne dass ein Orakel über Teilergebnisse entsteht.
//	  - DPAPI (nur Windows): CryptProtectData bindet den DEK an das Windows-Konto
//	    des Nutzers (Schlüssel aus dem Anmeldegeheimnis, verwaltet von LSASS).
//	    Damit entsperrt sich der Store nach der Windows-Anmeldung ohne Eingabe,
//	    ist aber für andere Konten und auf anderen Rechnern unlesbar. Ein
//	    zusätzlicher Entropy-Wert bindet den Blob an sshtermy, sodass andere
//	    Programme desselben Nutzers ihn nicht "zufällig" per CryptUnprotectData
//	    ohne diesen Wert öffnen können (Defense in Depth, kein Ersatz für ein
//	    Passwort bei Malware im selben Konto).
//	  - Das Master-Passwort bleibt bei aktivem DPAPI als Wiederherstellungs-Weg
//	    bestehen (z. B. Umzug auf einen neuen Rechner oder macOS).
//
// Was der Vault bewusst NICHT verhindert: Schadsoftware, die im selben
// Benutzerkonto läuft, während der Store entsperrt ist, kann den Arbeitsspeicher
// lesen. Deshalb: automatische Sperre nach Leerlauf (Settings.LockAfterMin) und
// Nullen des DEK beim Sperren (best effort, Go hat keinen garantierten
// Speicher-Wipe).
package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/argon2"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/pwcheck"
)

const (
	formatName = "sshtermy-vault"
	formatVer  = 1
	keyLen     = 32 // AES-256
	saltLen    = 16
	// AAD-Kontexte: verhindern, dass ein Chiffrat aus einem Zusammenhang in einem
	// anderen akzeptiert wird (z. B. ein Wrap-Blob als Store-Payload).
	aadWrapPassword = "sshtermy/v1/wrap/password"
	aadPayload      = "sshtermy/v1/payload"
	dpapiEntropy    = "sshtermy/v1/dpapi"
)

var (
	ErrLocked        = i18n.NewError("vault: gesperrt")
	ErrWrongPassword = i18n.NewError("vault: Master-Passwort falsch oder Datei verändert")
	ErrNoUnlockPath  = i18n.NewError("vault: kein Entsperr-Weg verfügbar (Passwort nötig)")
	ErrDPAPI         = i18n.NewError("vault: DPAPI auf diesem System nicht verfügbar")
)

// KDFParams für Argon2id. Werte werden im Header gespeichert, damit sie später
// erhöht werden können, ohne alte Dateien unlesbar zu machen.
type KDFParams struct {
	Alg       string `json:"alg"`
	Salt      []byte `json:"salt"`
	Time      uint32 `json:"time"`
	MemoryKiB uint32 `json:"memory_kib"`
	Threads   uint8  `json:"threads"`
}

// DefaultKDF: frische Parameter für neue Wraps. 256 MiB, t=3, p=4 dauern auf
// aktuellen Laptops etwa eine Sekunde und liegen weit über dem
// OWASP-Minimum (19 MiB, t=2) und der zweiten Empfehlung aus RFC 9106
// (64 MiB, t=3, p=4). 32-Bit-Systeme (uConsole armhf, Windows 386) nehmen
// 128 MiB, damit der Adressraum reicht. In Tests (go test) gelten leichte
// Werte, sonst würden Hunderte Tests je eine Sekunde rechnen.
func DefaultKDF() (KDFParams, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return KDFParams{}, err
	}
	p := targetKDF(testing.Testing())
	p.Salt = salt
	return p, nil
}

// lightKDF: Werte in Tests (ein Test hebt Time an, um UpgradeKDF zu prüfen).
var lightKDF = KDFParams{Alg: "argon2id", Time: 1, MemoryKiB: 19 * 1024, Threads: 1}

// targetKDF: Zielwerte ohne Salz; light = Testlauf.
func targetKDF(light bool) KDFParams {
	switch {
	case light:
		return lightKDF
	case strconv.IntSize == 32:
		return KDFParams{Alg: "argon2id", Time: 3, MemoryKiB: 128 * 1024, Threads: 4}
	}
	return KDFParams{Alg: "argon2id", Time: 3, MemoryKiB: 256 * 1024, Threads: 4}
}

// Outdated: schwächer als die heutigen Zielwerte? Dann lohnt es sich, den
// Schlüssel mit dem Passwort neu einzuwickeln (UpgradeKDF).
func (p KDFParams) Outdated() bool { return p.weakerThan(targetKDF(testing.Testing())) }

func (p KDFParams) weakerThan(t KDFParams) bool {
	return p.Alg != t.Alg || p.MemoryKiB < t.MemoryKiB || p.Time < t.Time
}

// Stronger: ist p mindestens so stark wie o und in einem Wert stärker?
// (Sync: einen stärkeren Wrap aus der Datei übernehmen.)
func (p KDFParams) Stronger(o KDFParams) bool {
	return p.Alg == "argon2id" && p.MemoryKiB >= o.MemoryKiB && p.Time >= o.Time &&
		(p.MemoryKiB > o.MemoryKiB || p.Time > o.Time)
}

func (p KDFParams) derive(password []byte) []byte {
	return argon2.IDKey(password, p.Salt, p.Time, p.MemoryKiB, p.Threads, keyLen)
}

// Wrap ist eine eingewickelte Kopie des DEK.
type Wrap struct {
	Kind  string `json:"kind"` // "password" | "dpapi"
	Nonce []byte `json:"nonce,omitempty"`
	Blob  []byte `json:"blob"`
}

// header wird als AAD authentifiziert (alles außer Nonce und Chiffrat).
type header struct {
	Format  string     `json:"format"`
	Version int        `json:"version"`
	KDF     *KDFParams `json:"kdf,omitempty"`
	Wraps   []Wrap     `json:"wraps"`
}

type file struct {
	header
	Nonce      []byte `json:"nonce"`
	Ciphertext []byte `json:"ciphertext"`
}

// Vault hält den entschlüsselten DEK im Speicher, solange er entsperrt ist.
type Vault struct {
	mu   sync.Mutex
	path string
	hdr  header
	dek  []byte // nil = gesperrt
	seen stamp  // Stand der Datei, wie wir sie zuletzt gelesen/geschrieben haben
}

// stamp: woran wir erkennen, dass ein anderes sshTermy die Datei ersetzt hat.
type stamp struct {
	mod  time.Time
	size int64
}

func stampOf(path string) stamp {
	fi, err := os.Stat(path)
	if err != nil {
		return stamp{}
	}
	return stamp{fi.ModTime(), fi.Size()}
}

// ChangedOnDisk: Hat ein anderes sshTermy (zweites Fenster, zweiter Start)
// die Datei seit unserem letzten Lesen oder Schreiben ersetzt?
func (v *Vault) ChangedOnDisk() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.dek == nil || v.seen == (stamp{}) {
		return false
	}
	now := stampOf(v.path)
	return now != (stamp{}) && now != v.seen
}

// Open liest nur den Header; entschlüsselt wird erst mit Unlock*.
func Open(path string) (*Vault, error) {
	v := &Vault{path: path}
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return v, nil // neuer Store, Create aufrufen
	}
	if err != nil {
		return nil, err
	}
	var f file
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, fmt.Errorf(i18n.T("vault: Datei unlesbar: %w"), err)
	}
	if f.Format != formatName || f.Version != formatVer {
		return nil, fmt.Errorf(i18n.T("vault: unbekanntes Format %q v%d"), f.Format, f.Version)
	}
	v.hdr = f.header
	return v, nil
}

// Exists: gibt es schon einen Store?
func (v *Vault) Exists() bool { return len(v.hdr.Wraps) > 0 }

// HasDPAPI: wurde der DEK zusätzlich per DPAPI gesichert?
func (v *Vault) HasDPAPI() bool { return v.findWrap("dpapi") != nil }

// Unlocked meldet, ob der DEK im Speicher liegt.
func (v *Vault) Unlocked() bool { v.mu.Lock(); defer v.mu.Unlock(); return v.dek != nil }

func (v *Vault) findWrap(kind string) *Wrap {
	for i := range v.hdr.Wraps {
		if v.hdr.Wraps[i].Kind == kind {
			return &v.hdr.Wraps[i]
		}
	}
	return nil
}

// Create legt einen neuen Store an: neuer DEK, Passwort-Wrap und (wenn
// gewünscht und verfügbar) DPAPI-Wrap.
func (v *Vault) Create(password []byte, useDPAPI bool) error {
	if err := pwcheck.Check(password, pwcheck.MinMaster); err != nil {
		return fmt.Errorf(i18n.T("Master-Passwort %w"), err)
	}
	dek := make([]byte, keyLen)
	if _, err := rand.Read(dek); err != nil {
		return err
	}
	kdf, err := DefaultKDF()
	if err != nil {
		return err
	}
	pwWrap, err := wrapWithPassword(dek, password, kdf)
	if err != nil {
		return err
	}
	hdr := header{Format: formatName, Version: formatVer, KDF: &kdf, Wraps: []Wrap{pwWrap}}
	if useDPAPI && DPAPIAvailable() {
		blob, err := dpapiProtect(dek, []byte(dpapiEntropy))
		if err != nil {
			return fmt.Errorf(i18n.T("vault: DPAPI: %w"), err)
		}
		hdr.Wraps = append(hdr.Wraps, Wrap{Kind: "dpapi", Blob: blob})
	}
	v.mu.Lock()
	v.hdr, v.dek = hdr, dek
	v.mu.Unlock()
	return nil
}

// UnlockDPAPI versucht, ohne Eingabe über das Windows-Konto zu entsperren.
func (v *Vault) UnlockDPAPI() error {
	w := v.findWrap("dpapi")
	if w == nil || !DPAPIAvailable() {
		return ErrNoUnlockPath
	}
	dek, err := dpapiUnprotect(w.Blob, []byte(dpapiEntropy))
	if err != nil || len(dek) != keyLen {
		return fmt.Errorf(i18n.T("vault: DPAPI-Entsperren fehlgeschlagen: %v"), err)
	}
	v.mu.Lock()
	v.dek = dek
	v.mu.Unlock()
	return nil
}

// UnlockPassword entsperrt mit dem Master-Passwort.
func (v *Vault) UnlockPassword(password []byte) error {
	w := v.findWrap("password")
	if w == nil || v.hdr.KDF == nil {
		return ErrNoUnlockPath
	}
	if err := v.hdr.KDF.Check(); err != nil { // manipulierte Datei: kein Speicher-DoS, kein Downgrade
		return err
	}
	kek := v.hdr.KDF.derive(password)
	defer wipe(kek)
	dek, err := gcmOpen(kek, w.Nonce, w.Blob, []byte(aadWrapPassword))
	if err != nil || len(dek) != keyLen {
		return ErrWrongPassword
	}
	v.mu.Lock()
	v.dek = dek
	v.mu.Unlock()
	return nil
}

// CheckPassword prüft das Master-Passwort, ohne den Zustand zu ändern
// (Bildschirmsperre bei geöffnetem Store).
func (v *Vault) CheckPassword(password []byte) error {
	w := v.findWrap("password")
	if w == nil || v.hdr.KDF == nil {
		return ErrNoUnlockPath
	}
	if err := v.hdr.KDF.Check(); err != nil { // manipulierte Datei: kein Speicher-DoS, kein Downgrade
		return err
	}
	kek := v.hdr.KDF.derive(password)
	defer wipe(kek)
	dek, err := gcmOpen(kek, w.Nonce, w.Blob, []byte(aadWrapPassword))
	if err != nil || len(dek) != keyLen {
		return ErrWrongPassword
	}
	wipe(dek)
	return nil
}

// ChangePassword wickelt denselben DEK mit einem neuen Passwort (neues Salz).
func (v *Vault) ChangePassword(oldPw, newPw []byte) error {
	if err := pwcheck.Check(newPw, pwcheck.MinMaster); err != nil {
		return fmt.Errorf(i18n.T("Master-Passwort %w"), err)
	}
	if err := v.UnlockPassword(oldPw); err != nil {
		return err
	}
	kdf, err := DefaultKDF()
	if err != nil {
		return err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	w, err := wrapWithPassword(v.dek, newPw, kdf)
	if err != nil {
		return err
	}
	v.hdr.KDF = &kdf
	for i := range v.hdr.Wraps {
		if v.hdr.Wraps[i].Kind == "password" {
			v.hdr.Wraps[i] = w
		}
	}
	return nil // wirksam mit dem nächsten Save
}

// KDFOutdated: wurde der Passwort-Wrap mit schwächeren Argon2id-Werten als
// heute angelegt?
func (v *Vault) KDFOutdated() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.hdr.KDF != nil && v.findWrap("password") != nil && v.hdr.KDF.Outdated()
}

// UpgradeKDF wickelt den DEK mit demselben Passwort und den heutigen
// Argon2id-Werten neu ein (neues Salz). Nur nach UnlockPassword mit genau
// diesem Passwort aufrufen; wirksam mit dem nächsten Save. false = war schon
// aktuell.
func (v *Vault) UpgradeKDF(password []byte) (bool, error) {
	if !v.KDFOutdated() {
		return false, nil
	}
	if err := v.CheckPassword(password); err != nil {
		return false, err
	}
	kdf, err := DefaultKDF()
	if err != nil {
		return false, err
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.dek == nil {
		return false, ErrLocked
	}
	w, err := wrapWithPassword(v.dek, password, kdf)
	if err != nil {
		return false, err
	}
	v.hdr.KDF = &kdf
	for i := range v.hdr.Wraps {
		if v.hdr.Wraps[i].Kind == "password" {
			v.hdr.Wraps[i] = w
		}
	}
	return true, nil
}

// SetDPAPI legt den DPAPI-Wrap an (on) oder entfernt ihn. Der Store muss
// entsperrt sein; wirksam mit dem nächsten Save. Der Passwort-Wrap bleibt
// immer, damit es einen Weg auf anderen Rechnern gibt.
func (v *Vault) SetDPAPI(on bool) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.dek == nil {
		return ErrLocked
	}
	var keep []Wrap
	for _, w := range v.hdr.Wraps {
		if w.Kind != "dpapi" {
			keep = append(keep, w)
		}
	}
	if on {
		if !DPAPIAvailable() {
			return ErrDPAPI
		}
		blob, err := dpapiProtect(v.dek, []byte(dpapiEntropy))
		if err != nil {
			return fmt.Errorf(i18n.T("vault: DPAPI: %w"), err)
		}
		keep = append(keep, Wrap{Kind: "dpapi", Blob: blob})
	}
	v.hdr.Wraps = keep
	return nil
}

// Lock nullt den DEK im Speicher.
func (v *Vault) Lock() {
	v.mu.Lock()
	defer v.mu.Unlock()
	wipe(v.dek)
	v.dek = nil
}

// Load entschlüsselt die Nutzdaten in out.
func (v *Vault) Load(out any) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.dek == nil {
		return ErrLocked
	}
	st := stampOf(v.path) // vor dem Lesen: ändert sich die Datei dabei, fällt es beim nächsten Mal auf
	raw, err := os.ReadFile(v.path)
	if err != nil {
		return err
	}
	var f file
	if err := json.Unmarshal(raw, &f); err != nil {
		return err
	}
	aad, err := payloadAAD(f.header)
	if err != nil {
		return err
	}
	plain, err := gcmOpen(v.dek, f.Nonce, f.Ciphertext, aad)
	if err != nil {
		return ErrWrongPassword
	}
	defer wipe(plain)
	if err := json.Unmarshal(plain, out); err != nil {
		return err
	}
	// Kopf übernehmen: hat ein anderes sshTermy das Master-Passwort oder
	// DPAPI geändert, darf unser nächstes Speichern das nicht zurückdrehen.
	v.hdr, v.seen = f.header, st
	return nil
}

// Save verschlüsselt in und schreibt atomar (temporäre Datei + Rename), damit
// ein Absturz beim Schreiben nie einen halben Store hinterlässt. Rechte 0600.
func (v *Vault) Save(in any) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.dek == nil {
		return ErrLocked
	}
	plain, err := json.Marshal(in)
	if err != nil {
		return err
	}
	defer wipe(plain)
	aad, err := payloadAAD(v.hdr)
	if err != nil {
		return err
	}
	nonce, ct, err := gcmSeal(v.dek, plain, aad)
	if err != nil {
		return err
	}
	raw, err := json.MarshalIndent(file{header: v.hdr, Nonce: nonce, Ciphertext: ct}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(v.path), 0o700); err != nil {
		return err
	}
	if err := writeDurable(v.path, raw); err != nil {
		return err
	}
	v.seen = stampOf(v.path)
	return nil
}

// writeDurable schreibt atomar und erst, wenn die Daten wirklich auf der
// Platte sind: eigene temporäre Datei (zwei sshTermy kommen sich nicht in die
// Quere), fsync, Rename, fsync des Ordners. Ohne fsync kann nach einem
// Stromausfall eine leere Datei unter dem endgültigen Namen stehen.
func writeDurable(path string, raw []byte) error {
	return WriteDurable(path, raw)
}

// WriteDurable: wie writeDurable, für andere Pakete (known_hosts,
// Befehlssätze). Datei bekommt 0600.
func WriteDurable(path string, raw []byte) error { return WriteDurableMode(path, raw, 0o600) }

// WriteDurableMode: wie WriteDurable mit eigenen Rechten (z. B. 0644 für
// ein Team-Paket, das Kollegen lesen).
func WriteDurableMode(path string, raw []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	fail := func(err error) error {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Chmod(mode); err != nil && runtime.GOOS != "windows" {
		return fail(err)
	}
	if _, err := f.Write(raw); err != nil {
		return fail(err)
	}
	if err := f.Sync(); err != nil {
		return fail(err)
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	if d, err := os.Open(dir); err == nil { // Ordnereintrag sichern (unter Windows nicht möglich, Fehler egal)
		_ = d.Sync()
		d.Close()
	}
	return nil
}

func payloadAAD(h header) ([]byte, error) {
	b, err := json.Marshal(h)
	if err != nil {
		return nil, err
	}
	return append([]byte(aadPayload+"\x00"), b...), nil
}

func wrapWithPassword(dek, password []byte, kdf KDFParams) (Wrap, error) {
	kek := kdf.derive(password)
	defer wipe(kek)
	nonce, ct, err := gcmSeal(kek, dek, []byte(aadWrapPassword))
	if err != nil {
		return Wrap{}, err
	}
	return Wrap{Kind: "password", Nonce: nonce, Blob: ct}, nil
}

// gcmSeal: AES-256-GCM mit frischer Zufalls-Nonce (12 Byte).
func gcmSeal(key, plain, aad []byte) (nonce, ct []byte, err error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, err
	}
	nonce = make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, nil, err
	}
	return nonce, aead.Seal(nil, nonce, plain, aad), nil
}

func gcmOpen(key, nonce, ct, aad []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(nonce) != aead.NonceSize() {
		return nil, errors.New("nonce")
	}
	return aead.Open(nil, nonce, ct, aad)
}

// wipe überschreibt einen Puffer (best effort; verhindert keine Kopien, die
// die Laufzeit z. B. beim Wachsen eines Slices angelegt hat).
func wipe(b []byte) {
	for i := range b {
		b[i] = 0
	}
	subtle.ConstantTimeCompare(b, b) // verhindert, dass der Compiler die Schleife wegoptimiert
}

// ---------------------------------------------------------------- Bausteine
//
// Exportierte Grundfunktionen für andere verschlüsselte Formate (z. B. die
// Sync-Datei in internal/syncx). Sie verwenden dieselben Primitive wie der
// lokale Store, damit es im Projekt genau eine Krypto-Implementierung gibt.

// Derive leitet mit Argon2id einen 256-Bit-Schlüssel ab.
func (p KDFParams) Derive(password []byte) []byte { return p.derive(password) }

// Check lehnt KDF-Parameter ab, die zu schwach (Downgrade) oder absurd groß
// (Speicher-DoS durch eine manipulierte Datei) sind.
func (p KDFParams) Check() error {
	if p.Alg != "argon2id" || len(p.Salt) < saltLen || p.Time < 1 || p.Time > 20 ||
		p.MemoryKiB < 19*1024 || p.MemoryKiB > 1024*1024 || p.Threads < 1 {
		return errors.New(i18n.T("vault: ungültige KDF-Parameter"))
	}
	return nil
}

// SealGCM verschlüsselt mit AES-256-GCM und frischer Zufalls-Nonce.
func SealGCM(key, plain, aad []byte) (nonce, ct []byte, err error) { return gcmSeal(key, plain, aad) }

// OpenGCM entschlüsselt und prüft Tag und AAD.
func OpenGCM(key, nonce, ct, aad []byte) ([]byte, error) { return gcmOpen(key, nonce, ct, aad) }

// Wipe überschreibt einen Puffer (best effort).
func Wipe(b []byte) { wipe(b) }

// DeriveKey leitet aus dem DEK einen eigenen Schlüssel für einen Zweck ab
// (HMAC-SHA256, Domänentrennung über purpose), z. B. für die Sitzungsprotokolle.
// So braucht es keinen weiteren gespeicherten Schlüssel, und ein Wechsel des
// Master-Passworts lässt alte Protokolle lesbar (der DEK bleibt gleich). Der
// Aufrufer sollte den Schlüssel nach Gebrauch mit Wipe nullen.
func (v *Vault) DeriveKey(purpose string) ([]byte, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.dek == nil {
		return nil, ErrLocked
	}
	m := hmac.New(sha256.New, v.dek)
	m.Write([]byte("sshtermy/v1/derive/" + purpose))
	return m.Sum(nil), nil
}

// SealBlob verschlüsselt einzelne Daten außerhalb des Stores (z. B. gesicherte
// Switch-Konfigurationen) mit demselben Datenschlüssel. aad bindet das
// Chiffrat an seinen Ablageort, damit Dateien nicht vertauscht werden können.
// Ergebnis: Nonce || Chiffrat.
func (v *Vault) SealBlob(plain, aad []byte) ([]byte, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.dek == nil {
		return nil, ErrLocked
	}
	nonce, ct, err := gcmSeal(v.dek, plain, aad)
	if err != nil {
		return nil, err
	}
	return append(nonce, ct...), nil
}

// OpenBlob entschlüsselt ein Ergebnis von SealBlob.
func (v *Vault) OpenBlob(blob, aad []byte) ([]byte, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.dek == nil {
		return nil, ErrLocked
	}
	const ns = 12 // GCM-Standard-Nonce
	if len(blob) < ns {
		return nil, errors.New(i18n.T("Datei beschädigt"))
	}
	return gcmOpen(v.dek, blob[:ns], blob[ns:], aad)
}
