package gui

import (
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
)

func TestLooksLikeCode(t *testing.T) {
	for _, s := range []string{"deploy@127.0.0.1", "nginx.conf", "10.0.0.11", "/var/log", "--force", "a=b", "08:15:00", "usr/local/bin", "./run", "F12", "Fingerprint: SHA256:AtcpX7hxCzm0ib1XY/YMCq", "Der Server 127.0.0.1:2222 ist noch nicht bekannt."} {
		if !looksLikeCode(s) {
			t.Errorf("%q sollte Code sein", s)
		}
	}
	for _, s := range []string{"Im Verlauf suchen", "Neue Verbindung", "Fertig. Weiter mit Enter", "CPU 12 %", "neu, SSH-Key, Import/Export", "Produktion / Web", "Inventar & Änderungen (e = CSV)", "switch-core", "web-01", "db-01", "Update auf v1.0.456 verfügbar (F12)", "Stand 08:46:06 · r aktualisieren"} {
		if looksLikeCode(s) {
			t.Errorf("%q sollte Text sein", s)
		}
	}
}

func TestFindProseSplitsColumns(t *testing.T) {
	cells, cw, ch := grid(
		"Im Verlauf suchen    Strg+R ",
		"cd /var/log && ls -la       ",
		"x                           ",
	)
	flag := make([]uint8, cw*ch)
	runs := findProse(cells, cw, ch, func(int, int) bool { return false }, flag)
	// Zeile 2 ist ein Befehl, Zeile 3 hat kein Wort; die Taste ist eigene Spalte
	if len(runs) != 2 {
		t.Fatalf("runs = %+v", runs)
	}
	if r := runs[0]; r.text != "Im Verlauf suchen" || r.y != 0 || r.x0 != 0 || r.x1 != 16 {
		t.Fatalf("run = %+v", r)
	}
	if r := runs[1]; r.text != "Strg+R" || r.x0 != 21 {
		t.Fatalf("run = %+v", r)
	}
}

func TestFindProseKeepsRawAndShapes(t *testing.T) {
	cells, cw, ch := grid(
		"Server sagt hallo    ",
		"Menü Eintrag hier    ",
	)
	flag := make([]uint8, cw*ch)
	flag[1*cw+0] = skipGlyph // erste Zelle von Zeile 2 gehört einer Form
	runs := findProse(cells, cw, ch, func(_, y int) bool { return y == 0 }, flag)
	if len(runs) != 1 || runs[0].text != "enü Eintrag hier" {
		t.Fatalf("runs = %+v", runs)
	}
}

// Gemeldete Tabellenzeilen bleiben ganz Festbreitenschrift.
func TestDropMonoTableRows(t *testing.T) {
	cells, w, h := grid(
		"  Name    Zustand   ",
		"  api     Up 5 hours",
		"  Andere Zeile hier ",
	)
	flag := make([]uint8, w*h)
	runs := findProse(cells, w, h, func(int, int) bool { return false }, flag)
	if len(runs) < 4 {
		t.Fatalf("Läufe %+v", runs)
	}
	runs = dropMono(runs, cells, w, h, []string{"Name    Zustand", "api     Up 5 hours"})
	if len(runs) != 1 || runs[0].y != 2 {
		t.Fatalf("übrig %+v", runs)
	}
}

// Messwerte mit Einheit und Einhängepunkte stehen in Inter wie ihre Nachbarn.
func TestUsableProseNumbersAndMounts(t *testing.T) {
	for _, s := range []string{"13%", "0 %", "↓ 1 kB/s", "80 kB/s", "−20 s", "1.8 GB", "0 / 0", "/boot/efi", "…b/Ventoy", "/", "Netz ↓ 1 kB/s", "▲ Platte /opt/claude-code 93 % (Grenze 90 %)", "· 4", "90 %)"} {
		if !usableProse(s) {
			t.Errorf("%q sollte Inter sein", s)
		}
	}
	for _, s := range []string{"10.0.0.11", "08:15:00", "v1.0.468", "rm -rf /tmp/x", "cat /etc/hosts", "Sudo rm -rf /x", "a=b", "F12", "Alt+0", "/etc/x;y"} {
		if usableProse(s) {
			t.Errorf("%q sollte Festbreite bleiben", s)
		}
	}
}

// Eingabezeilen: Die Schreibmarke steht hinter dem Text (nicht in ihm);
// trotzdem bleibt die ganze Zeile Zelle für Zelle.
func TestProseKeepsCursorRow(t *testing.T) {
	r := proseRun{y: 3, x0: 2, x1: 30}
	if !onCursorRow(r, 3, true) {
		t.Fatal("Zeile mit Schreibmarke hinter dem Text wurde Inter")
	}
	if onCursorRow(r, 4, true) || onCursorRow(r, 3, false) {
		t.Fatal("andere Zeilen dürfen Inter sein")
	}
}

func TestProseKeepsVirtualCursorRow(t *testing.T) {
	row := make([]uv.Cell, 8)
	if hasVirtualCursor(row) {
		t.Fatal("leere Zeile")
	}
	row[5].Style.Attrs |= uv.AttrReverse // Marke von bubbles textinput
	if !hasVirtualCursor(row) {
		t.Fatal("gezeichnete Schreibmarke nicht erkannt")
	}
}
