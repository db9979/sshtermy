// Package save: Spielstand von Deimelis im Datenordner (<Datenordner>/rpg).
//
// Geschrieben wird immer atomar: temporäre Datei, fsync, umbenennen. Eine
// .bak-Kopie gibt es nicht; ein Rückblick auf ältere Stände (nur in den Modi
// ohne Permadeath) kommt als eigener Ring dazu, nie als Nebenprodukt des
// Speicherns.
//
// Die Datei ist JSON und lesbar. Eine Prüfsumme (HMAC) über den Inhalt zeigt,
// ob sie von außen verändert wurde. Das ist kein Kopierschutz: der Schlüssel
// steht im quelloffenen Programm. Eine veränderte Datei wird trotzdem geladen
// (tampered = true), damit niemand seinen Helden verliert.
package save

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// SubDir: Unterordner im Datenordner von sshTermy.
	SubDir = "rpg"
	// File: der laufende Spielstand.
	File     = "deimelis.json"
	lockFile = "deimelis.lock"
	// Schema: Fassung der Hülle. Ältere werden beim Laden übernommen,
	// neuere abgelehnt (nie überschrieben).
	Schema = 1
	format = "sshtermy-deimelis"
	// MaxSize: größere Dateien werden nicht gelesen.
	MaxSize = 64 << 20
	// LockStale: so lange gilt eine fremde Sperre ohne Lebenszeichen.
	LockStale = 2 * time.Minute
)

var (
	// ErrNoSave: noch kein Spielstand.
	ErrNoSave = errors.New("kein Spielstand")
	// ErrNotSave: Datei ist kein Deimelis-Spielstand.
	ErrNotSave = errors.New("die Datei ist kein Deimelis-Spielstand")
	// ErrTooNew: Spielstand einer neueren sshTermy-Version.
	ErrTooNew = errors.New("der Spielstand stammt von einer neueren sshTermy-Version")
	// ErrLocked: ein anderes sshTermy-Fenster spielt gerade.
	ErrLocked = errors.New("Deimelis ist in einem anderen sshTermy-Fenster offen")
)

// sumKey: fester Schlüssel der Prüfsumme (siehe Paketbeschreibung).
var sumKey = []byte("sshtermy/deimelis/pruefsumme/v1")

type envelope struct {
	Format string          `json:"format"`
	Schema int             `json:"schema_version"`
	Saved  time.Time       `json:"saved"`
	Sum    string          `json:"sum"`
	Data   json.RawMessage `json:"data"`
}

func sum(data []byte) string {
	m := hmac.New(sha256.New, sumKey)
	m.Write(data)
	return hex.EncodeToString(m.Sum(nil))
}

// Encode verpackt den Spielzustand (JSON) mit Prüfsumme.
func Encode(data []byte, now time.Time) ([]byte, error) {
	var c bytes.Buffer
	if err := json.Compact(&c, data); err != nil {
		return nil, fmt.Errorf("Spielzustand ist kein JSON: %w", err)
	}
	out, err := json.MarshalIndent(envelope{Format: format, Schema: Schema, Saved: now.UTC(), Sum: sum(c.Bytes()), Data: c.Bytes()}, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

// Decode packt aus. tampered: Inhalt passt nicht zur Prüfsumme.
func Decode(raw []byte) (data []byte, tampered bool, err error) {
	if len(raw) > MaxSize {
		return nil, false, ErrNotSave
	}
	var e envelope
	if err := json.Unmarshal(raw, &e); err != nil || e.Format != format || len(e.Data) == 0 {
		return nil, false, ErrNotSave
	}
	if e.Schema > Schema {
		return nil, false, ErrTooNew
	}
	var c bytes.Buffer
	if err := json.Compact(&c, e.Data); err != nil {
		return nil, false, ErrNotSave
	}
	return c.Bytes(), !hmac.Equal([]byte(sum(c.Bytes())), []byte(strings.ToLower(e.Sum))), nil
}

// Store: Spielstand-Ordner eines Rechners.
type Store struct {
	dir   string
	token string // Kennung dieser Sperre
}

// Open legt <dataDir>/rpg an (nur für den Nutzer lesbar).
func Open(dataDir string) (*Store, error) {
	dir := filepath.Join(dataDir, SubDir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return &Store{dir: dir, token: hex.EncodeToString(b)}, nil
}

// Dir: Ordner der Spielstände.
func (s *Store) Dir() string { return s.dir }

func (s *Store) path() string { return filepath.Join(s.dir, File) }

// Load liest den laufenden Spielstand.
func (s *Store) Load() (data []byte, tampered bool, err error) {
	f, err := os.Open(s.path())
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, ErrNoSave
	}
	if err != nil {
		return nil, false, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, MaxSize+1))
	if err != nil {
		return nil, false, err
	}
	return Decode(raw)
}

// Write speichert atomar: temporäre Datei, fsync, umbenennen, Ordner fsync.
// Bricht der Rechner mittendrin ab, bleibt der vorige Stand ganz erhalten.
// Hat ein anderes Fenster den Spielstand übernommen, gibt es ErrLocked und
// nichts wird geschrieben: der übernommene Stand bleibt unangetastet.
func (s *Store) Write(data []byte, now time.Time) error {
	if owner, ok := s.lockOwner(); ok && owner != s.token {
		return ErrLocked
	}
	raw, err := Encode(data, now)
	if err != nil {
		return err
	}
	if err := writeAtomic(s.dir, s.path(), raw); err != nil {
		return err
	}
	s.Touch(now)
	return nil
}

func writeAtomic(dir, path string, raw []byte) error {
	f, err := os.CreateTemp(dir, "."+File+".*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(tmp)
		}
	}()
	if _, err := f.Write(raw); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := retry(func() error { return os.Rename(tmp, path) }); err != nil {
		return err
	}
	ok = true
	syncDir(dir)
	return nil
}

// syncDir: Umbenennen dauerhaft machen (unter Windows nicht nötig/möglich).
func syncDir(dir string) {
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
}

// ---------------------------------------------------------------- Sperre

func (s *Store) lockPath() string { return filepath.Join(s.dir, lockFile) }

// Lock: Spielstand für dieses Fenster belegen. Eine fremde Sperre mit
// Lebenszeichen jünger als LockStale gibt ErrLocked, außer force.
func (s *Store) Lock(force bool, now time.Time) error {
	if b, err := os.ReadFile(s.lockPath()); err == nil {
		owner, _, _ := strings.Cut(string(b), "\n")
		if owner != s.token && !force {
			if st, err := os.Stat(s.lockPath()); err == nil && now.Sub(st.ModTime()) < LockStale {
				return ErrLocked
			}
		}
	}
	if err := writeAtomic(s.dir, s.lockPath(), []byte(s.token+"\n"+now.UTC().Format(time.RFC3339)+"\n")); err != nil {
		return err
	}
	s.Touch(now)
	return nil
}

// Touch: Lebenszeichen der eigenen Sperre.
func (s *Store) Touch(now time.Time) {
	if s.ownsLock() {
		_ = os.Chtimes(s.lockPath(), now, now)
	}
}

func (s *Store) ownsLock() bool {
	owner, ok := s.lockOwner()
	return ok && owner == s.token
}

// retry: Unter Windows schlagen Umbenennen und Lesen kurz fehl, solange ein
// anderes Fenster dieselbe Datei gerade offen hat. Ein paar Versuche
// genügen; „gibt es nicht“ ist kein Grund zu warten.
func retry(f func() error) error {
	var err error
	for i := range 20 {
		if err = f(); err == nil || errors.Is(err, fs.ErrNotExist) {
			return err
		}
		time.Sleep(time.Duration(i+1) * 2 * time.Millisecond)
	}
	return err
}

// lockOwner: Kennung in der Sperrdatei (ok = false: keine Sperre). Lässt
// sich die Datei gar nicht lesen, gilt sie als fremd: lieber einmal zu oft
// parken als zwei Fenster in denselben Stand schreiben lassen.
func (s *Store) lockOwner() (string, bool) {
	var b []byte
	err := retry(func() (err error) { b, err = os.ReadFile(s.lockPath()); return err })
	if errors.Is(err, fs.ErrNotExist) {
		return "", false
	}
	if err != nil {
		return "?", true
	}
	owner, _, _ := strings.Cut(string(b), "\n")
	return owner, true
}

// Unlock gibt die eigene Sperre frei (fremde bleiben unberührt).
func (s *Store) Unlock() {
	if s.ownsLock() {
		_ = retry(func() error { return os.Remove(s.lockPath()) })
	}
}
