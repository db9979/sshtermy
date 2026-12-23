package ui

import (
	"sync"
	"testing"
)

// testLogf gibt eine Logf-Funktion für Hintergrund-Goroutinen (Vermittler-
// Handler) zurück: nach Testende wird nichts mehr an t gemeldet, sonst
// meldet -race einen Zugriff auf das schon beendete t.
func testLogf(t *testing.T) func(string, ...any) {
	var mu sync.Mutex
	done := false
	t.Cleanup(func() { mu.Lock(); done = true; mu.Unlock() })
	return func(f string, a ...any) {
		mu.Lock()
		defer mu.Unlock()
		if !done {
			t.Logf(f, a...)
		}
	}
}
