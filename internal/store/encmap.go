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
	// reported: Lesefehler schon über OnSideFileError gemeldet (einmal,
	// bis die Datei wieder lesbar ist).
	reported bool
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

// encCheck lädt und meldet einen Lesefehler einmal über OnSideFileError.
// Aufrufer hält e.mu.
func (s *Store) encCheck(e *encMap, file, aad string) error {
	err := s.encLoad(e, file, aad)
	switch {
	case err == nil:
		e.reported = false
	case errors.Is(err, vault.ErrLocked):
	case !e.reported:
		e.reported = true
		if s.OnSideFileError != nil {
			s.OnSideFileError(filepath.Join(s.Dir, file), err)
		}
	}
	return err
}

func (s *Store) encGet(e *encMap, file, aad, key string) json.RawMessage {
	e.mu.Lock()
	defer e.mu.Unlock()
	if s.encCheck(e, file, aad) != nil {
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
	if err := s.encCheck(e, file, aad); err != nil {
		return err
	}
	if v == nil {
		if _, ok := e.m[key]; !ok {
			return nil // nichts zu löschen: Datei nicht neu schreiben
		}
		delete(e.m, key)
	} else {
		e.m[key] = v
	}
	return s.encWrite(e, p, aad)
}

// encDrop entfernt alle Einträge, für die keep false liefert, mit einem
// einzigen Schreiben (nur wenn sich etwas ändert). keep wird erst gebaut,
// wenn die Dateisperre gehalten wird: ein anderes sshTermy speichert eine
// neue Verbindung im Tresor, bevor es deren Nebendaten schreibt, also sieht
// ein dann erst gelesener Stand sie sicher.
func (s *Store) encDrop(e *encMap, file, aad string, mkKeep func() func(string) bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	p := filepath.Join(s.Dir, file)
	if _, err := os.Stat(p); errors.Is(err, os.ErrNotExist) && !e.loaded {
		return nil // keine Datei: nichts aufzuräumen, nichts anlegen
	}
	unlock := vault.FileLock(p + ".lock")
	defer unlock()
	if err := s.encCheck(e, file, aad); err != nil {
		return err
	}
	if len(e.m) == 0 {
		return nil
	}
	keep := mkKeep()
	n := len(e.m)
	for k := range e.m {
		if !keep(k) {
			delete(e.m, k)
		}
	}
	if len(e.m) == n {
		return nil
	}
	return s.encWrite(e, p, aad)
}

// encWrite schreibt e.m verschlüsselt nach p. Aufrufer hält e.mu und die
// Dateisperre.
func (s *Store) encWrite(e *encMap, p, aad string) error {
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
	liveFile    = "sources.enc"
	liveAAD     = "sshtermy-sources/v1"
)

// LiveSources: eingerichtete Inventar-Quellen (internal/liveinv) mit
// Zugangsdaten, je ID. Nur dieser Rechner, nicht im Sync.
func (s *Store) LiveSources() map[string]json.RawMessage {
	e := &s.live
	e.mu.Lock()
	defer e.mu.Unlock()
	if s.encCheck(e, liveFile, liveAAD) != nil {
		return nil
	}
	out := make(map[string]json.RawMessage, len(e.m))
	for k, v := range e.m {
		out[k] = v
	}
	return out
}

// SetLiveSource speichert eine Inventar-Quelle (nil löscht).
func (s *Store) SetLiveSource(id string, v json.RawMessage) error {
	return s.encSet(&s.live, liveFile, liveAAD, id, v)
}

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

// sideMaps: alle Nebendateien mit Daten je Verbindung.
func (s *Store) sideMaps() []struct {
	e         *encMap
	file, aad string
} {
	return []struct {
		e         *encMap
		file, aad string
	}{{&s.brief, briefFile, briefAAD}, {&s.metrics, metricsFile, metricsAAD}, {&s.inv, invFile, invAAD}}
}

// SideFiles: Dateinamen der Nebendateien (für die Selbstprüfung).
func SideFiles() []string { return []string{briefFile, metricsFile, invFile, liveFile} }

// SideFileErrors: Nebendateien, die sich nicht lesen oder entschlüsseln
// lassen (Pfad → Fehler). Leer bei gesperrtem Tresor.
func (s *Store) SideFileErrors() map[string]error {
	out := map[string]error{}
	for _, m := range s.sideMaps() {
		m.e.mu.Lock()
		err := s.encLoad(m.e, m.file, m.aad)
		m.e.mu.Unlock()
		if err != nil && !errors.Is(err, vault.ErrLocked) {
			out[filepath.Join(s.Dir, m.file)] = err
		}
	}
	return out
}

// purgeSide entfernt Steckbrief, Messverlauf und Inventar endgültig
// gelöschter Verbindungen.
func (s *Store) purgeSide(ids ...string) {
	gone := map[string]bool{}
	for _, id := range ids {
		gone[id] = true
	}
	keep := func() func(string) bool { return func(k string) bool { return !gone[k] } }
	for _, m := range s.sideMaps() {
		_ = s.encDrop(m.e, m.file, m.aad, keep)
	}
}

// SweepSide räumt Einträge zu Verbindungen weg, die es weder in den Daten
// noch im Papierkorb (Rückgängig) gibt, z. B. per Sync anderswo gelöscht.
// Billig: liest die drei Dateien und schreibt nur, wenn etwas wegfällt.
func (s *Store) SweepSide() {
	keep := func() func(string) bool {
		s.Fresh()
		s.mu.RLock()
		if s.data == nil {
			s.mu.RUnlock()
			return func(string) bool { return true }
		}
		live := map[string]bool{}
		for _, c := range s.data.Connections {
			live[c.ID] = true
		}
		s.mu.RUnlock()
		s.tmu.Lock()
		for id := range s.trashed {
			live[id] = true
		}
		s.tmu.Unlock()
		return func(k string) bool { return live[k] }
	}
	for _, m := range s.sideMaps() {
		_ = s.encDrop(m.e, m.file, m.aad, keep)
	}
}

// Inventory: letzter Inventar-Stand und Änderungen einer Verbindung.
func (s *Store) Inventory(connID string) json.RawMessage {
	return s.encGet(&s.inv, invFile, invAAD, connID)
}

// SetInventory speichert Inventar-Stand und Änderungen (nil löscht).
func (s *Store) SetInventory(connID string, v json.RawMessage) error {
	return s.encSet(&s.inv, invFile, invAAD, connID, v)
}
