package save

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Neben dem laufenden Spielstand liegen im Ordner:
//
//	hallen.json        beendete Läufe (wird mit anderen Rechnern vereinigt)
//	rueckblick/*.json  bis zu RewindKeep frühere Stände (nie in Eisen)
//	sync.json          Stand beim letzten Abgleich (Konflikterkennung)

const (
	HallsFile  = "hallen.json"
	RewindDir  = "rueckblick"
	RewindKeep = 20
	syncFile   = "sync.json"
)

// hallsMu: Spiel und Sync schreiben die Hallen aus verschiedenen Goroutinen.
var hallsMu sync.Mutex

func readEnvelope(path string) ([]byte, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNoSave
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, MaxSize+1))
	if err != nil {
		return nil, err
	}
	data, _, err := Decode(raw)
	return data, err
}

// Halls liest die Hallen (nil ohne Datei).
func (s *Store) Halls() ([]byte, error) {
	hallsMu.Lock()
	defer hallsMu.Unlock()
	data, err := readEnvelope(filepath.Join(s.dir, HallsFile))
	if errors.Is(err, ErrNoSave) {
		return nil, nil
	}
	return data, err
}

// UpdateHalls ändert die Hallen unter Sperre: fn bekommt den alten Inhalt
// (nil ohne Datei) und gibt den neuen zurück (write = false: nichts tun).
func (s *Store) UpdateHalls(now time.Time, fn func(old []byte) (data []byte, write bool)) error {
	hallsMu.Lock()
	defer hallsMu.Unlock()
	p := filepath.Join(s.dir, HallsFile)
	old, err := readEnvelope(p)
	if err != nil && !errors.Is(err, ErrNoSave) {
		return err
	}
	data, write := fn(old)
	if !write {
		return nil
	}
	raw, err := Encode(data, now)
	if err != nil {
		return err
	}
	return writeAtomic(s.dir, p, raw)
}

// PushRewind legt einen früheren Stand in den Ring (älteste fallen heraus).
func (s *Store) PushRewind(data []byte, now time.Time) error {
	dir := filepath.Join(s.dir, RewindDir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	raw, err := Encode(data, now)
	if err != nil {
		return err
	}
	if err := writeAtomic(dir, filepath.Join(dir, strconv.FormatInt(now.UnixNano(), 10)+".json"), raw); err != nil {
		return err
	}
	names := s.rewindNames()
	for len(names) > RewindKeep {
		_ = os.Remove(filepath.Join(dir, names[len(names)-1]))
		names = names[:len(names)-1]
	}
	return nil
}

// rewindNames: Dateien im Ring, neueste zuerst.
func (s *Store) rewindNames() []string {
	ents, _ := os.ReadDir(filepath.Join(s.dir, RewindDir))
	var out []string
	for _, e := range ents {
		n := e.Name()
		if _, err := strconv.ParseInt(strings.TrimSuffix(n, ".json"), 10, 64); err == nil && strings.HasSuffix(n, ".json") && !e.IsDir() {
			out = append(out, n)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, _ := strconv.ParseInt(strings.TrimSuffix(out[i], ".json"), 10, 64)
		b, _ := strconv.ParseInt(strings.TrimSuffix(out[j], ".json"), 10, 64)
		return a > b
	})
	return out
}

// Rewinds: Stände im Ring, neueste zuerst (unlesbare werden übergangen).
func (s *Store) Rewinds() [][]byte {
	var out [][]byte
	for _, n := range s.rewindNames() {
		if data, err := readEnvelope(filepath.Join(s.dir, RewindDir, n)); err == nil {
			out = append(out, data)
		}
	}
	return out
}

// ClearRewinds leert den Ring (neue Welt, Eisen).
func (s *Store) ClearRewinds() {
	for _, n := range s.rewindNames() {
		_ = os.Remove(filepath.Join(s.dir, RewindDir, n))
	}
}

// Raw: der Spielstand so, wie er auf der Platte liegt (für den Sync).
func (s *Store) Raw() ([]byte, error) {
	f, err := os.Open(s.path())
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNoSave
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, MaxSize+1))
}

// Install übernimmt einen Spielstand von einem anderen Rechner (fertige
// Hülle). Er wird vorher geprüft; eine fremde Sperre gibt ErrLocked.
func (s *Store) Install(raw []byte) error {
	if _, _, err := Decode(raw); err != nil {
		return err
	}
	if owner, ok := s.lockOwner(); ok && owner != s.token {
		if st, err := os.Stat(s.lockPath()); err == nil && time.Since(st.ModTime()) < LockStale {
			return ErrLocked
		}
	}
	return writeAtomic(s.dir, s.path(), raw)
}

// SyncBase: Stand beim letzten Abgleich (Welt und Zug).
type SyncBase struct {
	ID   string `json:"id"`
	Turn uint64 `json:"turn"`
}

// Base liest den Stand des letzten Abgleichs.
func (s *Store) Base() SyncBase {
	var b SyncBase
	if raw, err := os.ReadFile(filepath.Join(s.dir, syncFile)); err == nil {
		_ = json.Unmarshal(raw, &b)
	}
	return b
}

// SetBase merkt sich den Stand des letzten Abgleichs.
func (s *Store) SetBase(b SyncBase) error {
	raw, err := json.Marshal(b)
	if err != nil {
		return err
	}
	return writeAtomic(s.dir, filepath.Join(s.dir, syncFile), raw)
}

// RoundFile: Mitspieler-Runde dieses Rechners, vom Aufrufer verschlüsselt.
const RoundFile = "runde.bin"

// Round: verschlüsselte Runde (nil: keine).
func (s *Store) Round() []byte {
	raw, err := os.ReadFile(filepath.Join(s.dir, RoundFile))
	if err != nil {
		return nil
	}
	return raw
}

// SetRound: Runde ablegen, nil verlässt sie.
func (s *Store) SetRound(raw []byte) error {
	p := filepath.Join(s.dir, RoundFile)
	if raw == nil {
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	return writeAtomic(s.dir, p, raw)
}
