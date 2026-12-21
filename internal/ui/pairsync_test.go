package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/store"
)

func pairTestApp(t *testing.T) *App {
	t.Helper()
	t.Setenv("SSHTERMY_HOME", t.TempDir())
	st, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Init([]byte("correct horse"), false); err != nil {
		t.Fatal(err)
	}
	a, err := New(st)
	if err != nil {
		t.Fatal(err)
	}
	a.w, a.h = 120, 40
	return a
}

// Neuer Rechner per Code: der Assistent geht mit Ort und Schlüssel des
// anderen Rechners auf, gespeichert wird erst dort.
func TestPairByCode(t *testing.T) {
	folder := t.TempDir()
	host := pairTestApp(t)
	if err := host.st.SetSyncConfig(domain.SyncConfig{Backend: domain.SyncFolder, Folder: folder, Key: "SCHLUESSEL", Auto: true}); err != nil {
		t.Fatal(err)
	}
	hostCmd := host.openPairHost()
	if hostCmd == nil {
		t.Skip("UDP-Port belegt")
	}
	code := ""
	for _, f := range strings.Fields(host.modal.body) {
		if strings.Count(f, "-") == 3 {
			code = f
		}
	}
	if code == "" {
		t.Fatalf("kein Code im Dialog: %q", host.modal.body)
	}
	done := make(chan pairHostDoneMsg, 1)
	go func() { done <- hostCmd().(pairHostDoneMsg) }()

	guest := pairTestApp(t)
	guest.openPairGuest()
	cmd := guest.modal.onText(ansi.Strip(code))
	m := cmd().(pairGuestDoneMsg)
	if m.err != nil {
		t.Fatal(m.err)
	}
	guest.pairGuestDone(m)
	if guest.wiz == nil || !guest.wiz.paired || guest.wiz.cfg.Key != "SCHLUESSEL" {
		t.Fatalf("Assistent: %+v", guest.wiz)
	}
	if guest.st.SyncConfig().Enabled() {
		t.Fatal("ohne Speichern schon eingeschaltet")
	}
	if !guest.wiz.keepKey() {
		t.Fatal("Schlüssel vom anderen Rechner wird nicht genommen")
	}
	h := <-done
	if h.err != nil {
		t.Fatal(h.err)
	}
	host.pairHostDone(h)
	if host.modal != nil {
		t.Fatal("Warte-Dialog bleibt offen")
	}
}
