package save

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Regal: Welten, die gerade nicht gespielt werden, liegen als eigene Dateien
// in <rpg>/welten/<Kennung>.json. Der laufende Spielstand bleibt immer
// File; beim Wechsel tauschen beide den Platz. Bricht der Rechner dabei ab,
// gibt es höchstens eine Welt doppelt (Shelf lässt den Aufrufer die laufende
// Kennung ausschließen), nie eine zu wenig.

// ShelfDir: Unterordner der ruhenden Welten.
const ShelfDir = "welten"

// ShelfItem: eine ruhende Welt.
type ShelfItem struct {
	ID    string
	Data  []byte
	Saved time.Time
}

// shelfPath: Datei einer Welt ("" bei unmöglicher Kennung).
func (s *Store) shelfPath(id string) string {
	if id == "" || len(id) > 64 || strings.Trim(id, "0123456789abcdefghijklmnopqrstuvwxyz-") != "" {
		return ""
	}
	return filepath.Join(s.dir, ShelfDir, id+".json")
}

// Shelf: ruhende Welten außer active, zuletzt gespielte zuerst (unlesbare
// werden übergangen).
func (s *Store) Shelf(active string) []ShelfItem {
	ents, _ := os.ReadDir(filepath.Join(s.dir, ShelfDir))
	var out []ShelfItem
	for _, e := range ents {
		id, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || e.IsDir() || id == active || s.shelfPath(id) == "" {
			continue
		}
		it := ShelfItem{ID: id}
		if fi, err := e.Info(); err == nil {
			it.Saved = fi.ModTime()
		}
		data, err := readEnvelope(s.shelfPath(id))
		if err != nil {
			continue
		}
		it.Data = data
		out = append(out, it)
	}
	slices.SortStableFunc(out, func(a, b ShelfItem) int { return b.Saved.Compare(a.Saved) })
	return out
}

// Shelve legt eine fertige Hülle unter ihrer Kennung ins Regal.
func (s *Store) Shelve(id string, raw []byte) error {
	p := s.shelfPath(id)
	if p == "" {
		return ErrNotSave
	}
	if _, _, err := Decode(raw); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	return writeAtomic(filepath.Dir(p), p, raw)
}

// Shelved: Hülle einer ruhenden Welt.
func (s *Store) Shelved(id string) ([]byte, error) {
	p := s.shelfPath(id)
	if p == "" {
		return nil, ErrNoSave
	}
	raw, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNoSave
	}
	if err != nil {
		return nil, err
	}
	if _, _, err := Decode(raw); err != nil {
		return nil, err
	}
	return raw, nil
}

// Unshelve entfernt eine Welt aus dem Regal.
func (s *Store) Unshelve(id string) error {
	p := s.shelfPath(id)
	if p == "" {
		return nil
	}
	if err := retry(func() error { return os.Remove(p) }); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
