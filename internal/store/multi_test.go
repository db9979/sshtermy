package store

import (
	"encoding/json"
	"fmt"
	"sync"
	"testing"

	"github.com/db9979/sshtermy/internal/domain"
)

// Zwei sshTermy speichern gleichzeitig: keine Änderung darf verloren gehen.
func TestTwoInstancesConcurrentSaves(t *testing.T) {
	dir := t.TempDir()
	a := openAt(t, dir, true)
	b := openAt(t, dir, false)
	var wg sync.WaitGroup
	for k, s := range []*Store{a, b} {
		wg.Add(1)
		go func(s *Store, k int) {
			defer wg.Done()
			for i := 0; i < 30; i++ {
				if _, err := s.UpsertConnection(domain.Connection{Alias: fmt.Sprintf("%d-%d", k, i), Host: "h", Username: "u"}); err != nil {
					t.Error(err)
				}
			}
		}(s, k)
	}
	wg.Wait()
	c := openAt(t, dir, false)
	if n := len(c.Connections()); n != 60 {
		t.Fatalf("%d von 60 Verbindungen gespeichert", n)
	}
}

// Sperren schreibt Vorgemerktes, ohne die Änderung des anderen zu verlieren.
func TestLockFlushKeepsOtherInstance(t *testing.T) {
	dir := t.TempDir()
	a := openAt(t, dir, true)
	c0, err := a.UpsertConnection(domain.Connection{Alias: "x", Host: "h", Username: "u"})
	if err != nil {
		t.Fatal(err)
	}
	b := openAt(t, dir, false)
	a.Touch(c0.ID)
	if _, err := b.UpsertConnection(domain.Connection{Alias: "von-b", Host: "h", Username: "u"}); err != nil {
		t.Fatal(err)
	}
	later(t, dir, 0)
	a.Lock()
	c := openAt(t, dir, false)
	if n := len(c.Connections()); n != 2 {
		t.Fatalf("%d Verbindungen, erwartet 2", n)
	}
}

// Messwerte zweier sshTermy für verschiedene Verbindungen bleiben beide.
func TestEncMapTwoInstances(t *testing.T) {
	dir := t.TempDir()
	a := openAt(t, dir, true)
	b := openAt(t, dir, false)
	// echte Verbindungen: verwaiste Einträge räumt das Entsperren weg
	c1, _ := a.UpsertConnection(domain.Connection{Alias: "c1", Host: "h", Username: "u"})
	c2, _ := b.UpsertConnection(domain.Connection{Alias: "c2", Host: "h", Username: "u"})
	if a.Metrics("x") != nil || b.Metrics("x") != nil { // beide laden
		t.Fatal("leer erwartet")
	}
	if err := a.SetMetrics(c1.ID, json.RawMessage(`1`)); err != nil {
		t.Fatal(err)
	}
	if err := b.SetMetrics(c2.ID, json.RawMessage(`2`)); err != nil {
		t.Fatal(err)
	}
	c := openAt(t, dir, false)
	if c.Metrics(c1.ID) == nil || c.Metrics(c2.ID) == nil {
		t.Fatalf("c1=%s c2=%s", c.Metrics(c1.ID), c.Metrics(c2.ID))
	}
}
