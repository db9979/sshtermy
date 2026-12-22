package audit

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var key = []byte("0123456789abcdef0123456789abcdef")

func fill(t *testing.T) (*Log, string) {
	t.Helper()
	dir := t.TempDir()
	l, err := Open(dir, key)
	if err != nil {
		t.Fatal(err)
	}
	t0 := time.Date(2026, 10, 31, 23, 0, 0, 0, time.UTC)
	for i, ev := range []string{EvStart, EvConnect, EvCommand, EvCommand, EvDisconnect} {
		if err := l.add(t0.Add(time.Duration(i)*30*time.Minute), ev, "sw1 (admin@10.0.0.1)", "show run "+string(rune('a'+i))); err != nil {
			t.Fatal(err)
		}
	}
	return l, dir
}

func TestChainOK(t *testing.T) {
	l, dir := fill(t)
	r := l.Verify()
	if !r.OK() || len(r.Entries) != 5 {
		t.Fatalf("%v %d", r.Problems, len(r.Entries))
	}
	if len(l.files()) != 2 {
		t.Fatalf("Monatsdateien: %v", l.files())
	}
	// Wieder öffnen: Kette geht weiter.
	l2, _ := Open(dir, key)
	l2.Add(EvCommand, "x", "y")
	if r := l2.Verify(); !r.OK() || len(r.Entries) != 6 {
		t.Fatalf("nach erneutem Öffnen: %v", r.Problems)
	}
	if !strings.Contains(Text(r.Entries), "show run a") {
		t.Fatal(Text(r.Entries))
	}
}

func edit(t *testing.T, l *Log, i int, fn func([][]byte) [][]byte) {
	t.Helper()
	f := l.files()[i]
	b, _ := os.ReadFile(f)
	lines := bytes.Split(bytes.TrimSpace(b), []byte("\n"))
	lines = fn(lines)
	os.WriteFile(f, append(bytes.Join(lines, []byte("\n")), '\n'), 0o600)
}

func TestTamper(t *testing.T) {
	cases := map[string]func(*Log){
		"geändert": func(l *Log) {
			edit(t, l, 1, func(ls [][]byte) [][]byte {
				ls[0] = bytes.Replace(ls[0], []byte(`"ev":"command"`), []byte(`"ev":"upload"`), 1)
				return ls
			})
		},
		"gelöscht": func(l *Log) {
			edit(t, l, 1, func(ls [][]byte) [][]byte { return append(ls[:1], ls[2:]...) })
		},
		"vertauscht": func(l *Log) {
			edit(t, l, 1, func(ls [][]byte) [][]byte { ls[0], ls[1] = ls[1], ls[0]; return ls })
		},
		"Ende abgeschnitten": func(l *Log) {
			edit(t, l, 1, func(ls [][]byte) [][]byte { return ls[:len(ls)-1] })
		},
		"erste Datei weg": func(l *Log) { os.Remove(l.files()[0]) },
		"Kopf gefälscht": func(l *Log) {
			os.WriteFile(filepath.Join(l.dir, "head"), []byte(`{"n":1,"mac":"x","sig":"y"}`), 0o600)
		},
	}
	for name, fn := range cases {
		l, _ := fill(t)
		fn(l)
		if r := l.Verify(); r.OK() {
			t.Errorf("%s: nicht erkannt", name)
		}
	}
	// anderer Schlüssel: alles ungültig
	l, dir := fill(t)
	_ = l
	o, _ := Open(dir, []byte("anderer schlüssel"))
	if o.Verify().OK() {
		t.Error("fremder Schlüssel prüft als gültig")
	}
}

// TestContentEncrypted: Befehle und Ziele stehen nicht im Klartext in der
// Datei, ältere Klartextzeilen bleiben lesbar und prüfbar.
func TestContentEncrypted(t *testing.T) {
	l, _ := fill(t)
	for _, f := range l.files() {
		b, _ := os.ReadFile(f)
		if bytes.Contains(b, []byte("show run")) || bytes.Contains(b, []byte("10.0.0.1")) {
			t.Fatalf("Klartext in %s: %s", f, b)
		}
	}
	// Chiffrat einer anderen Zeile untergeschoben (MAC neu berechnet geht
	// ohne Schlüssel nicht): Verify meldet es.
	edit(t, l, 1, func(ls [][]byte) [][]byte {
		var a, b Entry
		json.Unmarshal(ls[0], &a)
		json.Unmarshal(ls[1], &b)
		a.Box = b.Box
		a.MAC = l.mac(a) // selbst mit Schlüssel: Nummer steckt in den AAD
		ls[0], _ = json.Marshal(a)
		return ls
	})
	if l.Verify().OK() {
		t.Fatal("vertauschter Inhalt nicht erkannt")
	}

	// Alte Klartextzeile (vor der Verschlüsselung) gilt weiter.
	dir := t.TempDir()
	o, _ := Open(dir, key)
	old := Entry{N: 1, Time: time.Now().UTC().Truncate(time.Millisecond), User: "u", Host: "pc", Event: EvCommand, Target: "sw", Detail: "alt"}
	old.MAC = o.mac(old)
	line, _ := json.Marshal(old)
	os.WriteFile(o.file(old.Time), append(line, '\n'), 0o600)
	o.n, o.prev = 1, old.MAC
	o.Add(EvCommand, "sw", "neu")
	r := o.Verify()
	if !strings.Contains(Text(r.Entries), "alt") || !strings.Contains(Text(r.Entries), "neu") {
		t.Fatalf("%v\n%s", r.Problems, Text(r.Entries))
	}
	if !r.OK() {
		t.Fatalf("alte Zeile + neue verschlüsselte Zeile: %v", r.Problems)
	}
}
