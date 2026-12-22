package ui

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestCastSealed: Aufnahmen liegen verschlüsselt im Datenordner, Abspielen,
// Sync-Archiv und Export (x) funktionieren damit.
func TestCastSealed(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	a := dangerApp(t)
	data := []byte(`{"version":2,"width":80,"height":24}` + "\n" + `[0.1,"o","geheimes-passwort-im-bild"]` + "\n")
	p, err := saveCast(a.st, "sshtermy-sw1-20261222-1200.cast", data)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(p)
	if bytes.Contains(raw, []byte("geheimes")) {
		t.Fatal("Aufnahme im Klartext gespeichert")
	}
	fs := castFiles(a.st, "*.cast")
	if len(fs) != 1 || !fs[0].sealed || fs[0].name != "sshtermy-sw1-20261222-1200.cast" {
		t.Fatalf("Liste: %+v", fs)
	}
	if got, err := loadCastFile(a.st, p); err != nil || !bytes.Equal(got, data) {
		t.Fatalf("Laden: %v", err)
	}
	if a.openPlayer(p) == nil || a.scr != scrPlayer {
		t.Fatal("Player startet nicht")
	}
	a.updatePlayer(keyMsg("x"))
	out, _ := filepath.Glob(filepath.Join(exportDir(), "*.cast"))
	if len(out) != 1 || !strings.HasSuffix(out[0], "sshtermy-sw1-20261222-1200.cast") {
		t.Fatalf("Export: %v (%s)", out, a.play.note)
	}
	if b, _ := os.ReadFile(out[0]); !bytes.Equal(b, data) {
		t.Fatal("Export-Inhalt falsch")
	}

	// Archiv: dieselbe Aufnahme (Klartext-Export + verschlüsselt) nur einmal
	items := archiveCasts(a.st)
	if len(items) != 1 {
		t.Fatalf("Archiv: %d Einträge", len(items))
	}
	if got, err := items[0].Load(); err != nil || !bytes.Equal(got, data) {
		t.Fatalf("Archiv laden: %v", err)
	}
	// Import von einem anderen Rechner: verschlüsselt, nie doppelt
	if !importCast(a.st, "sshtermy-nas-20261221-0800.cast", data, time.Now().Add(-time.Hour)) {
		t.Fatal("Import abgelehnt")
	}
	if importCast(a.st, "sshtermy-nas-20261221-0800.cast", data, time.Now()) {
		t.Fatal("doppelt importiert")
	}
	if importCast(a.st, "../böse.cast", data, time.Now()) {
		t.Fatal("Pfad angenommen")
	}
}
