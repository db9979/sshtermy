package save

import (
	"errors"
	"testing"
	"time"
)

func TestShelf(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Shelf("")) != 0 {
		t.Fatal("Regal nicht leer")
	}
	raw, _ := Encode([]byte(`{"a":1}`), time.Now())
	for _, id := range []string{"", "../x", "A/B", "x.json"} {
		if s.Shelve(id, raw) == nil {
			t.Errorf("Kennung %q angenommen", id)
		}
		if _, err := s.Shelved(id); err == nil {
			t.Errorf("Kennung %q gelesen", id)
		}
	}
	if s.Shelve("ab12", []byte("kaputt")) == nil {
		t.Error("kaputte Hülle angenommen")
	}
	for _, id := range []string{"ab12", "cd34"} {
		if err := s.Shelve(id, raw); err != nil {
			t.Fatal(err)
		}
	}
	if l := s.Shelf("ab12"); len(l) != 1 || l[0].ID != "cd34" || string(l[0].Data) != `{"a":1}` || l[0].Saved.IsZero() {
		t.Fatalf("Regal: %+v", l)
	}
	if _, err := s.Shelved("cd34"); err != nil {
		t.Fatal(err)
	}
	if err := s.Unshelve("cd34"); err != nil {
		t.Fatal(err)
	}
	if err := s.Unshelve("cd34"); err != nil {
		t.Fatal("zweimal", err)
	}
	if _, err := s.Shelved("cd34"); !errors.Is(err, ErrNoSave) {
		t.Fatal(err)
	}
}
