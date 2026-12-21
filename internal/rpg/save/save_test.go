package save

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/fuzzguard"
)

var t0 = time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)

func TestRoundTrip(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.Load(); !errors.Is(err, ErrNoSave) {
		t.Fatalf("leerer Ordner: %v", err)
	}
	in := []byte(`{"turn": 7, "hero": {"name": "Ilsa"}}`)
	if err := st.Write(in, t0); err != nil {
		t.Fatal(err)
	}
	out, tampered, err := st.Load()
	if err != nil || tampered {
		t.Fatalf("Load: %v tampered=%v", err, tampered)
	}
	if string(out) != `{"turn":7,"hero":{"name":"Ilsa"}}` {
		t.Fatalf("out = %s", out)
	}
	// keine Reste: nur die Spielstand-Datei (keine .tmp, keine .bak)
	ents, _ := os.ReadDir(st.Dir())
	for _, e := range ents {
		if e.Name() != File {
			t.Errorf("unerwartete Datei %s", e.Name())
		}
	}
}

func TestTamperedStillLoads(t *testing.T) {
	st, _ := Open(t.TempDir())
	_ = st.Write([]byte(`{"gold":10}`), t0)
	p := filepath.Join(st.Dir(), File)
	raw, _ := os.ReadFile(p)
	raw = []byte(strings.NewReplacer(`"gold": 10`, `"gold": 99999`, `"gold":10`, `"gold":99999`).Replace(string(raw)))
	if err := os.WriteFile(p, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	out, tampered, err := st.Load()
	if err != nil || !tampered || !strings.Contains(string(out), "99999") {
		t.Fatalf("out=%s tampered=%v err=%v", out, tampered, err)
	}
}

// Umformatieren (anders eingerückt) ist keine Veränderung.
func TestReformatIsNotTampering(t *testing.T) {
	raw, _ := Encode([]byte(`{"a":[1,2,3],"b":"x"}`), t0)
	flat := strings.Join(strings.Fields(string(raw)), " ")
	if _, tampered, err := Decode([]byte(flat)); err != nil || tampered {
		t.Fatalf("tampered=%v err=%v", tampered, err)
	}
}

func TestTooNewIsRejectedNotOverwritten(t *testing.T) {
	raw := []byte(`{"format":"sshtermy-deimelis","schema_version":99,"sum":"","data":{}}`)
	if _, _, err := Decode(raw); !errors.Is(err, ErrTooNew) {
		t.Fatalf("err = %v", err)
	}
	for _, bad := range []string{"", "{}", "[]", `{"format":"x","data":{}}`, `{"format":"sshtermy-deimelis"}`} {
		if _, _, err := Decode([]byte(bad)); !errors.Is(err, ErrNotSave) {
			t.Errorf("%q: err = %v", bad, err)
		}
	}
}

func TestLock(t *testing.T) {
	dir := t.TempDir()
	a, _ := Open(dir)
	b, _ := Open(dir)
	if err := a.Lock(false, t0); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	_ = os.Chtimes(filepath.Join(a.Dir(), lockFile), now, now)
	if err := b.Lock(false, now); !errors.Is(err, ErrLocked) {
		t.Fatalf("zweites Fenster: %v", err)
	}
	// alte Sperre ohne Lebenszeichen darf übernommen werden
	if err := b.Lock(false, now.Add(LockStale+time.Second)); err != nil {
		t.Fatalf("veraltete Sperre: %v", err)
	}
	a.Unlock() // fremde Sperre bleibt
	if _, err := os.Stat(filepath.Join(dir, SubDir, lockFile)); err != nil {
		t.Fatal("a hat bs Sperre entfernt")
	}
	b.Unlock()
	if _, err := os.Stat(filepath.Join(dir, SubDir, lockFile)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("Sperre nicht entfernt")
	}
	// erzwingen geht immer
	_ = a.Lock(false, now)
	if err := b.Lock(true, now); err != nil {
		t.Fatal(err)
	}
	// übernommen: a schreibt nichts mehr über bs Stand
	if err := b.Write([]byte(`{"turn":2}`), now); err != nil {
		t.Fatal(err)
	}
	if err := a.Write([]byte(`{"turn":1}`), now); !errors.Is(err, ErrLocked) {
		t.Fatalf("übernommener Stand überschrieben: %v", err)
	}
	if data, _, _ := b.Load(); string(data) != `{"turn":2}` {
		t.Fatalf("Stand: %s", data)
	}
}

func TestWriterKeepsNewest(t *testing.T) {
	st, _ := Open(t.TempDir())
	before := runtime.NumGoroutine()
	w := NewWriter(st, func() time.Time { return t0 })
	for i := range 200 {
		w.Submit([]byte(`{"turn":` + itoa(i) + `}`))
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	out, _, err := st.Load()
	if err != nil || string(out) != `{"turn":199}` {
		t.Fatalf("out=%s err=%v", out, err)
	}
	time.Sleep(10 * time.Millisecond)
	if n := runtime.NumGoroutine(); n > before {
		t.Fatalf("Goroutinen %d → %d (Schreiber läuft weiter)", before, n)
	}
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b []byte
	for ; i > 0; i /= 10 {
		b = append([]byte{byte('0' + i%10)}, b...)
	}
	return string(b)
}

func FuzzDecode(f *testing.F) {
	raw, _ := Encode([]byte(`{"turn":1,"log":["a","b"]}`), t0)
	f.Add(raw)
	f.Add([]byte(`{"format":"sshtermy-deimelis","schema_version":1,"sum":"00","data":[1,{"x":null}]}`))
	f.Add([]byte(`{`))
	f.Fuzz(func(t *testing.T, b []byte) {
		fuzzguard.Run(t, func() {
			data, _, err := Decode(b)
			if err == nil && len(data) == 0 {
				t.Fatal("ohne Fehler, aber leer")
			}
		})
	})
}
