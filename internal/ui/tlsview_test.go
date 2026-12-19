package ui

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/domain"
)

// Netrix-Idee 6: TLS-Prüfer einzeln, Eingabe host:port.
func TestTLSCheckOne(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	a := dangerApp(t)
	a.openTLSCheck()
	if a.modal == nil || a.modal.onText == nil {
		t.Fatal("keine Eingabe")
	}
	cmd := a.modal.onText("https://" + u.Host + "/login")
	if cmd == nil {
		t.Fatal("kein Befehl")
	}
	a.tlsMsgs(cmd())
	if a.modal == nil {
		t.Fatal("kein Ergebnis")
	}
	txt := ansi.Strip(strings.Join(a.modal.lines, "\n"))
	for _, want := range []string{u.Host, "nicht vertrauenswürdig", "noch ", "TLS 1.3"} {
		if !strings.Contains(txt, want) {
			t.Errorf("%q fehlt:\n%s", want, txt)
		}
	}
	h, p, ok := splitHostPort("pve:8006")
	if !ok || h != "pve" || p != 8006 {
		t.Fatal(h, p)
	}
	if h, p, _ := splitHostPort("[::1]"); h != "::1" || p != 443 {
		t.Fatal(h, strconv.Itoa(p))
	}
}

func TestTLSFolder(t *testing.T) {
	a := dangerApp(t)
	if _, err := a.st.UpsertConnection(domain.Connection{ID: "c1", Alias: "lab", Host: "127.0.0.1", Port: 22, Username: "admin", Auth: domain.AuthAgent}); err != nil {
		t.Fatal(err)
	}
	a.runTLSFolder("")
	if !a.tlsc.busy || a.modal == nil || !a.modal.tls {
		t.Fatal("läuft nicht")
	}
	deadline := time.After(20 * time.Second)
	for a.tlsc.busy {
		select {
		case m := <-a.events:
			a.tlsMsgs(m)
		case <-deadline:
			t.Fatal("kein Ergebnis")
		}
	}
	if a.tlsc.busy {
		t.Fatal("noch busy")
	}
	txt := ansi.Strip(strings.Join(a.modal.lines, "\n"))
	if !strings.Contains(txt, "lab") {
		t.Fatalf("lab fehlt:\n%s", txt)
	}
}
