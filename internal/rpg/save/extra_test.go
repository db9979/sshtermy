package save

import (
	"testing"
	"time"
)

func TestHallsRewindBase(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if h, err := s.Halls(); err != nil || h != nil {
		t.Fatal("leere Hallen", err)
	}
	now := time.Now()
	if err := s.UpdateHalls(now, func(old []byte) ([]byte, bool) { return []byte(`[{"run":"a"}]`), true }); err != nil {
		t.Fatal(err)
	}
	if h, _ := s.Halls(); string(h) != `[{"run":"a"}]` {
		t.Fatalf("Hallen: %s", h)
	}
	for i := range RewindKeep + 5 {
		if err := s.PushRewind([]byte(`{"n":`+string(rune('0'+i%10))+`}`), now.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	rs := s.Rewinds()
	if len(rs) != RewindKeep || string(rs[0]) != `{"n":4}` {
		t.Fatalf("Ring: %d, neuester %s", len(rs), rs[0])
	}
	s.ClearRewinds()
	if len(s.Rewinds()) != 0 {
		t.Fatal("Ring nicht leer")
	}
	if err := s.SetBase(SyncBase{ID: "w", Turn: 7}); err != nil || s.Base() != (SyncBase{ID: "w", Turn: 7}) {
		t.Fatal("Basis", err)
	}
	// Install: nur echte Spielstände, nie gegen eine fremde Sperre
	if err := s.Install([]byte("kaputt")); err == nil {
		t.Fatal("Müll installiert")
	}
	raw, _ := Encode([]byte(`{"turn":3}`), now)
	if err := s.Install(raw); err != nil {
		t.Fatal(err)
	}
	other, _ := Open(s.dir[:len(s.dir)-len(SubDir)-1])
	if err := other.Lock(false, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := s.Install(raw); err != ErrLocked {
		t.Fatal("Install trotz fremder Sperre", err)
	}
}
