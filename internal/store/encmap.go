package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/db9979/sshtermy/internal/vault"
)

// encMap: kleine, verschlüsselte Zuordnung Verbindungs-ID → JSON in einer
// eigenen Datei (nur dieser Rechner, nicht im Sync). Für Messverläufe und
// Inventar-Stände, die zu groß für vulnbase.enc wären.
type encMap struct {
	mu     sync.Mutex
	loaded bool
	m      map[string]json.RawMessage
	seen   fileStamp // Stand der Datei beim letzten Lesen/Schreiben
}

// fileStamp: woran wir sehen, dass ein anderes sshTermy die Datei ersetzt hat.
type fileStamp struct {
	mod  int64
	size int64
}

func stampFile(p string) fileStamp {
	fi, err := os.Stat(p)
	if err != nil {
		return fileStamp{}
	}
	return fileStamp{fi.ModTime().UnixNano(), fi.Size()}
}

// stale: Datei wurde seit unserem Laden von einem anderen sshTermy geändert.
func (e *encMap) stale(p string) bool {
	return e.loaded && stampFile(p) != e.seen
}

// encLoad lädt die Datei einmal. Nur „gibt es nicht“ zählt als leer; ein
// Lese- oder Entschlüsselungsfehler lässt sie ungeladen, damit encSet sie
// nicht mit einem einzigen Eintrag überschreibt.
func (s *Store) encLoad(e *encMap, file, aad string) error {
	p := filepath.Join(s.Dir, file)
	if e.loaded && !e.stale(p) {
		return nil
	}
	if s.V == nil || !s.V.Unlocked() {
		return vault.ErrLocked
	}
	m := map[string]json.RawMessage{}
	st := stampFile(p)
	blob, err := os.ReadFile(p)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return err
	default:
		plain, err := s.V.OpenBlob(blob, []byte(aad))
		if err != nil {
			return err
		}
		if err := json.Unmarshal(plain, &m); err != nil {
			return err
		}
		if m == nil {
			m = map[string]json.RawMessage{}
		}
	}
	e.m, e.loaded, e.seen = m, true, st
	return nil
}

func (s *Store) encGet(e *encMap, file, aad, key string) json.RawMessage {
	e.mu.Lock()
	defer e.mu.Unlock()
	if s.encLoad(e, file, aad) != nil {
		return nil
	}
	return e.m[key]
}

func (s *Store) encSet(e *encMap, file, aad, key string, v json.RawMessage) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	// Sperre + neu laden, falls ein anderes sshTermy geschrieben hat: sonst
	// löscht unser Schreiben dessen Einträge.
	p := filepath.Join(s.Dir, file)
	unlock := vault.FileLock(p + ".lock")
	defer unlock()
	if err := s.encLoad(e, file, aad); err != nil {
		return err
	}
	if v == nil {
		delete(e.m, key)
	} else {
		e.m[key] = v
	}
	plain, err := json.Marshal(e.m)
	if err != nil {
		return err
	}
	blob, err := s.V.SealBlob(plain, []byte(aad))
	if err != nil {
		return err
	}
	if err := vault.WriteDurable(p, blob); err != nil {
		return err
	}
	e.seen = stampFile(p)
	return nil
}

const (
	metricsFile = "metrics.enc"
	metricsAAD  = "sshtermy-metrics/v1"
	invFile     = "inventory.enc"
	invAAD      = "sshtermy-inventory/v1"
	briefFile   = "brief.enc"
	briefAAD    = "sshtermy-brief/v1"
)

// Brief: letzter Steckbrief einer Verbindung (internal/brief), nil = keiner.
func (s *Store) Brief(connID string) json.RawMessage {
	return s.encGet(&s.brief, briefFile, briefAAD, connID)
}

// SetBrief speichert den Steckbrief (nil löscht).
func (s *Store) SetBrief(connID string, v json.RawMessage) error {
	return s.encSet(&s.brief, briefFile, briefAAD, connID, v)
}

// Metrics: Messverlauf einer Verbindung (CPU, RAM, Platten), nil = keiner.
func (s *Store) Metrics(connID string) json.RawMessage {
	return s.encGet(&s.metrics, metricsFile, metricsAAD, connID)
}

// SetMetrics speichert den Messverlauf (nil löscht).
func (s *Store) SetMetrics(connID string, v json.RawMessage) error {
	return s.encSet(&s.metrics, metricsFile, metricsAAD, connID, v)
}

// Inventory: letzter Inventar-Stand und Änderungen einer Verbindung.
func (s *Store) Inventory(connID string) json.RawMessage {
	return s.encGet(&s.inv, invFile, invAAD, connID)
}

// SetInventory speichert Inventar-Stand und Änderungen (nil löscht).
func (s *Store) SetInventory(connID string, v json.RawMessage) error {
	return s.encSet(&s.inv, invFile, invAAD, connID, v)
}
