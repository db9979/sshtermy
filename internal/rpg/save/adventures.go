package save

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Eigene Abenteuer liegen als einzelne Dateien in <rpg>/abenteuer. Der Inhalt
// ist hier nur ein Block Bytes; das Paket adventure prüft ihn.

// AdventureDir und AdventureExt: Ordner und Endung.
const (
	AdventureDir = "abenteuer"
	AdventureExt = ".deimelis"
)

func (s *Store) adventurePath(id string) string {
	if s.shelfPath(id) == "" { // gleiche Regeln wie bei Welten
		return ""
	}
	return filepath.Join(s.dir, AdventureDir, id+AdventureExt)
}

// Adventures: alle Dateien, zuletzt geänderte zuerst. limit: größere werden
// übergangen.
func (s *Store) Adventures(limit int64) []ShelfItem {
	ents, _ := os.ReadDir(filepath.Join(s.dir, AdventureDir))
	var out []ShelfItem
	for _, e := range ents {
		id, ok := strings.CutSuffix(e.Name(), AdventureExt)
		if !ok || s.adventurePath(id) == "" {
			continue
		}
		fi, err := e.Info()
		if err != nil || !fi.Mode().IsRegular() || fi.Size() > limit {
			continue
		}
		data, err := os.ReadFile(s.adventurePath(id))
		if err != nil {
			continue
		}
		out = append(out, ShelfItem{ID: id, Data: data, Saved: fi.ModTime().Truncate(time.Second)})
	}
	slices.SortStableFunc(out, func(a, b ShelfItem) int { return b.Saved.Compare(a.Saved) })
	return out
}

// PutAdventure schreibt eine Datei.
func (s *Store) PutAdventure(id string, data []byte) error {
	p := s.adventurePath(id)
	if p == "" {
		return ErrNotSave
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	return writeAtomic(filepath.Dir(p), p, data)
}

// DropAdventure entfernt eine Datei.
func (s *Store) DropAdventure(id string) error {
	p := s.adventurePath(id)
	if p == "" {
		return nil
	}
	if err := retry(func() error { return os.Remove(p) }); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// LibraryFile: Merkzettel zu den Abenteuern (adventure.Library).
const LibraryFile = "bibliothek.json"

// Library liest die Merkzettel (nil ohne lesbare Datei).
func (s *Store) Library() []byte {
	data, err := readEnvelope(filepath.Join(s.dir, LibraryFile))
	if err != nil {
		return nil
	}
	return data
}

// SetLibrary schreibt sie.
func (s *Store) SetLibrary(data []byte, now time.Time) error {
	raw, err := Encode(data, now)
	if err != nil {
		return err
	}
	return writeAtomic(s.dir, filepath.Join(s.dir, LibraryFile), raw)
}
