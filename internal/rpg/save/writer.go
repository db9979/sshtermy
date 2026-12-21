package save

import (
	"context"
	"sync"
	"time"
)

// Writer speichert im Hintergrund, ohne das Bild aufzuhalten. Submit merkt
// sich nur den neuesten Stand; der Schreiber nimmt ihn, sobald er frei ist.
// Flush schreibt sofort und wartet (Parken, Beenden). Close beendet den
// Schreiber; danach läuft keine Goroutine mehr.
type Writer struct {
	st  *Store
	now func() time.Time

	mu      sync.Mutex
	pending []byte
	seq     uint64 // Nummer des neuesten Stands
	err     error  // letzter Schreibfehler

	writeMu sync.Mutex
	written uint64 // zuletzt geschriebene Nummer (unter writeMu)

	kick   chan struct{}
	cancel context.CancelFunc
	done   chan struct{}
}

// NewWriter startet den Schreiber.
func NewWriter(st *Store, now func() time.Time) *Writer {
	ctx, cancel := context.WithCancel(context.Background())
	w := &Writer{st: st, now: now, kick: make(chan struct{}, 1), cancel: cancel, done: make(chan struct{})}
	go w.loop(ctx)
	return w
}

func (w *Writer) loop(ctx context.Context) {
	defer close(w.done)
	for {
		select {
		case <-ctx.Done():
			return
		case <-w.kick:
			w.writeLatest()
		}
	}
}

// Submit: neuer Stand (wird kopiert). Blockiert nie.
func (w *Writer) Submit(data []byte) {
	w.mu.Lock()
	w.pending = append(w.pending[:0:0], data...)
	w.seq++
	w.mu.Unlock()
	select {
	case w.kick <- struct{}{}:
	default:
	}
}

func (w *Writer) writeLatest() error {
	w.mu.Lock()
	data, seq := w.pending, w.seq
	w.mu.Unlock()
	w.writeMu.Lock()
	defer w.writeMu.Unlock()
	if data == nil || seq <= w.written {
		return nil // schon geschrieben (oder ein neuerer Stand)
	}
	err := w.st.Write(data, w.now())
	w.mu.Lock()
	w.err = err
	w.mu.Unlock()
	if err == nil {
		w.written = seq
	}
	return err
}

// Flush schreibt den neuesten Stand jetzt und wartet darauf.
func (w *Writer) Flush() error {
	if err := w.writeLatest(); err != nil {
		return err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.err
}

// Err: letzter Fehler beim Schreiben im Hintergrund.
func (w *Writer) Err() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.err
}

// Close schreibt den letzten Stand und beendet den Schreiber.
func (w *Writer) Close() error {
	err := w.Flush()
	w.cancel()
	<-w.done
	return err
}
