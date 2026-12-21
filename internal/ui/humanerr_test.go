package ui

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"syscall"
	"testing"

	"github.com/db9979/sshtermy/internal/i18n"
)

// humanErr: bekannte Datei-/SFTP-/Netzfehler in Klartext mit Hinweis, das
// Original bleibt in Klammern; Unbekanntes bleibt, wie es ist.
func TestHumanErr(t *testing.T) {
	prev := i18n.Lang()
	t.Cleanup(func() { i18n.Set(prev) })
	cases := []struct {
		err    error
		de, en string
	}{
		{&fs.PathError{Op: "open", Path: "/etc/shadow", Err: fs.ErrPermission}, "Keine Berechtigung", "Permission denied"},
		{errors.New("sftp: \"permission denied\" (SSH_FX_PERMISSION_DENIED)"), "Keine Berechtigung", "Permission denied"},
		{&fs.PathError{Op: "stat", Path: "/x", Err: syscall.ENOENT}, "gibt es nicht", "doesn't exist"},
		{errors.New("file does not exist"), "gibt es nicht", "doesn't exist"},
		{&os.LinkError{Op: "mkdir", Old: "a", New: "b", Err: syscall.EEXIST}, "gibt es dort schon", "already exists"},
		{fmt.Errorf("write: %w", syscall.ENOSPC), "Kein Platz", "No space left"},
		{errors.New("remove /a: directory not empty"), "nicht leer", "not empty"},
		{errors.New("dial tcp 10.0.0.1:22: connect: connection refused"), "keine Verbindung an", "refuses the connection"},
		{errors.New("read tcp 1.2.3.4:5: i/o timeout"), "Zeitüberschreitung", "timeout"},
		{errors.New("read-only file system"), "schreibgeschützt", "read-only"},
		{errors.New("write: broken pipe"), "abgerissen", "dropped"},
	}
	for _, c := range cases {
		raw := c.err.Error()
		for _, l := range []struct{ lang, want string }{{"de", c.de}, {"en", c.en}} {
			i18n.Set(l.lang)
			got := humanErr(c.err)
			if !strings.Contains(got, l.want) {
				t.Errorf("%s %q → %q, erwartet %q", l.lang, raw, got, l.want)
			}
			if !strings.HasSuffix(got, "("+raw+")") {
				t.Errorf("%s %q: Original fehlt in Klammern: %q", l.lang, raw, got)
			}
		}
	}
	i18n.Set("de")
	if got := humanErr(errors.New("Name schon vergeben")); got != "Name schon vergeben" {
		t.Errorf("unbekannter Fehler verändert: %q", got)
	}
	if humanErr(nil) != "" {
		t.Error("nil muss leer bleiben")
	}
}

// Tastenhinweise in der Palette folgen Sprache und Umbelegung.
func TestPaletteKeyHintsFollowKeymap(t *testing.T) {
	g := newGold(t, "en", 120, 36, true)
	a := g.a
	a.scr = scrTerminal
	hints := func() map[string]string {
		out := map[string]string{}
		a.palActsFind(func(_ string, its ...palItem) {
			for _, it := range its {
				out[it.label] = it.hint
			}
		}, &session{}, true, false)
		return out
	}
	h := hints()
	if got := h[i18n.T("Im Verlauf suchen")]; got != "Ctrl+F" {
		t.Fatalf("englischer Hinweis: %q", got)
	}
	if got := a.palHint(palItem{hint: "Strg+Klick"}, false); !strings.Contains(got, "Ctrl+") {
		t.Fatalf("palHint übersetzt Strg nicht: %q", got)
	}
	a.keys.keys[actSearch] = []string{"alt+f"}
	if got := hints()[i18n.T("Im Verlauf suchen")]; got != "Alt+F" {
		t.Fatalf("umbelegte Taste: %q", got)
	}
}
