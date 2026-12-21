package store

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Nicht lesbare Datei (kaputt oder fremder Schlüssel) darf encSet nicht mit
// einem einzigen Eintrag überschreiben – sonst ist der ganze Verlauf weg.
func TestEncSetKeepsUnreadableFile(t *testing.T) {
	t.Setenv("SSHTERMY_HOME", t.TempDir())
	st, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Init([]byte("correct horse"), false); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(st.Dir, metricsFile)
	junk := []byte("kein gültiger Umschlag")
	if err := os.WriteFile(p, junk, 0o600); err != nil {
		t.Fatal(err)
	}
	if st.SetMetrics("a", json.RawMessage(`{"x":1}`)) == nil {
		t.Fatal("Fehler erwartet")
	}
	if b, _ := os.ReadFile(p); !bytes.Equal(b, junk) {
		t.Fatal("Datei überschrieben")
	}
	// Fehlende Datei zählt als leer: Speichern klappt.
	if err := st.SetBrief("a", json.RawMessage(`{"y":2}`)); err != nil {
		t.Fatal(err)
	}
	if string(st.Brief("a")) != `{"y":2}` {
		t.Fatalf("%s", st.Brief("a"))
	}
}
