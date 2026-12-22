package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/domain"
)

// Anmeldung im Ordner setzen, neue Verbindung darin nimmt sie ohne eigenen
// Benutzer und ohne eigenes Passwort.
func TestFolderCredsForm(t *testing.T) {
	a, st := rawTestApp(t)
	if _, err := st.CreateFolder("Prod"); err != nil {
		t.Fatal(err)
	}
	a.openFolderForm("Prod")
	f := a.form
	f.get("user").in.SetValue("admin")
	setChoice(t, f, "auth", "password")
	if f.get("password").hidden(f) {
		t.Fatal("Passwortfeld versteckt")
	}
	f.get("password").in.SetValue("geheim")
	if err := a.saveFolderForm(); err != nil {
		t.Fatal(err)
	}
	fc, from := st.FolderCreds("Prod")
	if fc.Username != "admin" || fc.Auth != domain.AuthPassword || fc.Password != "geheim" || from != "Prod" {
		t.Fatalf("%+v %q", fc, from)
	}

	c := newConnDefaults()
	c.Group = "Prod"
	a.openConnForm(c)
	f = a.form
	if f.sel("auth") != "folder" {
		t.Fatalf("Verfahren %q, erwartet folder", f.sel("auth"))
	}
	f.get("alias").in.SetValue("web1")
	f.get("host").in.SetValue("10.0.0.5")
	if err := a.saveConn(); err != nil {
		t.Fatal(err)
	}
	var got domain.Connection
	for _, x := range st.Connections() {
		if x.Alias == "web1" {
			got = x
		}
	}
	if got.Username != "" || got.Auth != domain.AuthFolder || got.Password.IsSet() {
		t.Fatalf("gespeichert: %+v", got)
	}
	if e := st.WithFolderCreds(got); e.Username != "admin" || e.Password != "geheim" || e.Auth != domain.AuthPassword {
		t.Fatalf("wirksam: %+v", e)
	}
	// Manager-Detail sagt, woher die Anmeldung kommt
	if d := ansi.Strip(a.mgrConnDetails(got, 80, time.Now())); !strings.Contains(d, "aus Ordner Prod") {
		t.Fatalf("Detail ohne Herkunft:\n%s", d)
	}
}
