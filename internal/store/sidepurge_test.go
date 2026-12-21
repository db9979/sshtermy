package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func setSide(t *testing.T, s *Store, id string) {
	t.Helper()
	v := json.RawMessage(`{"x":1}`)
	if s.SetBrief(id, v) != nil || s.SetMetrics(id, v) != nil || s.SetInventory(id, v) != nil {
		t.Fatal("Nebendaten speichern")
	}
}

func hasSide(s *Store, id string) bool {
	return s.Brief(id) != nil || s.Metrics(id) != nil || s.Inventory(id) != nil
}

// Im Papierkorb bleiben die Nebendaten (Rückgängig holt alles zurück), erst
// Purge räumt sie weg; Löschen ohne Papierkorb räumt sofort.
func TestSideDataPurgedOnlyWhenFinal(t *testing.T) {
	s := openTest(t)
	a, b, c := add(t, s, "a", ""), add(t, s, "b", ""), add(t, s, "c", "")
	for _, x := range []string{a.ID, b.ID, c.ID} {
		setSide(t, s, x)
	}
	tr, err := s.DeleteConnectionTrash(a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !hasSide(s, a.ID) {
		t.Fatal("Nebendaten schon im Papierkorb weg")
	}
	if err := s.Restore(tr); err != nil {
		t.Fatal(err)
	}
	s.Purge(tr) // wiederhergestellt: Purge darf nichts tun
	if !hasSide(s, a.ID) {
		t.Fatal("Purge nach Wiederherstellen hat gelöscht")
	}
	tr, _ = s.DeleteConnectionTrash(a.ID)
	s.Purge(tr)
	if s.Brief(a.ID) != nil || s.Metrics(a.ID) != nil || s.Inventory(a.ID) != nil {
		t.Fatal("Nebendaten nach Purge noch da")
	}
	if err := s.DeleteConnection(b.ID); err != nil {
		t.Fatal(err)
	}
	if hasSide(s, b.ID) {
		t.Fatal("Löschen ohne Papierkorb lässt Nebendaten liegen")
	}
	if !hasSide(s, c.ID) {
		t.Fatal("fremde Nebendaten gelöscht")
	}
}

// Beim Entsperren fliegen Einträge zu Verbindungen weg, die es nicht mehr
// gibt (z. B. per Sync gelöscht); Papierkorb-Einträge bleiben.
func TestSideSweepAtUnlock(t *testing.T) {
	s := openTest(t)
	a, b := add(t, s, "a", ""), add(t, s, "b", "")
	setSide(t, s, a.ID)
	setSide(t, s, b.ID)
	setSide(t, s, "verwaist")
	if _, err := s.DeleteConnectionTrash(b.ID); err != nil {
		t.Fatal(err)
	}
	s.SweepSide()
	if hasSide(s, "verwaist") {
		t.Fatal("verwaiste Einträge bleiben")
	}
	if !hasSide(s, a.ID) || !hasSide(s, b.ID) {
		t.Fatal("lebende oder Papierkorb-Einträge entfernt")
	}
	// Zweites Programm sieht den Stand auf der Platte
	s2 := &Store{V: s.V, Dir: s.Dir}
	if err := s2.AfterUnlock(); err != nil {
		t.Fatal(err)
	}
	if s2.Brief(b.ID) != nil {
		t.Fatal("Sweep beim Entsperren hat gelöschte Verbindung nicht entfernt")
	}
	if s2.Brief(a.ID) == nil {
		t.Fatal("lebender Eintrag weg")
	}
}

// Ohne Nebendateien legt der Sweep keine an.
func TestSideSweepCreatesNothing(t *testing.T) {
	s := openTest(t)
	add(t, s, "a", "")
	s.SweepSide()
	for _, f := range SideFiles() {
		if _, err := os.Stat(filepath.Join(s.Dir, f)); err == nil {
			t.Fatalf("%s angelegt", f)
		}
	}
}

// Eine unlesbare Nebendatei wird einmal gemeldet (nicht bei jedem Zugriff).
func TestSideFileErrorReportedOnce(t *testing.T) {
	s := openTest(t)
	var got []string
	s.OnSideFileError = func(p string, err error) { got = append(got, p) }
	p := filepath.Join(s.Dir, briefFile)
	if err := os.WriteFile(p, []byte("kaputt"), 0o600); err != nil {
		t.Fatal(err)
	}
	_ = s.SetBrief("x", json.RawMessage(`1`))
	_ = s.Brief("x")
	_ = s.SetBrief("y", json.RawMessage(`1`))
	if len(got) != 1 || got[0] != p {
		t.Fatalf("Meldungen: %v", got)
	}
	if errs := s.SideFileErrors(); errs[p] == nil || len(errs) != 1 {
		t.Fatalf("SideFileErrors: %v", errs)
	}
	_ = os.Remove(p)
	if err := s.SetBrief("x", json.RawMessage(`1`)); err != nil {
		t.Fatal(err)
	}
	if len(s.SideFileErrors()) != 0 {
		t.Fatal("nach Löschen der Datei weiter Fehler")
	}
}
