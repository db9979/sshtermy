package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/domain"
)

// Alertmanager meldet zwei Alarme: einer passt über die aufgelöste Adresse
// zu web01, einer zu keiner Verbindung. Danach kommt ein neuer dazu und wird
// eingeblendet; der erste Lauf blendet nichts ein.
func TestAlertsFlow(t *testing.T) {
	a := vulnTestApp(t)
	c, _ := a.st.UpsertConnection(domain.Connection{Alias: "web01", Host: "web01.example.org", Username: "root"})
	db, _ := a.st.UpsertConnection(domain.Connection{Alias: "db01", Host: "10.0.0.6", Username: "root"})
	oldLookup := alertLookup
	defer func() { alertLookup = oldLookup }()
	alertLookup = func(_ context.Context, h string) ([]string, error) {
		if h == "web01.example.org" {
			return []string{"10.0.0.5"}, nil
		}
		return nil, nil
	}
	var round atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := `[{"labels":{"alertname":"HostHighLoad","instance":"10.0.0.5:9100","severity":"warning"},"annotations":{"summary":"Last über 8"},"startsAt":"2026-12-23T10:00:00Z"},
			{"labels":{"alertname":"Fremd","instance":"irgendwo:9100","severity":"critical"},"startsAt":"2026-12-23T10:00:00Z"}`
		if round.Load() > 0 {
			body += `,{"labels":{"alertname":"DiskFull","instance":"10.0.0.6:9100","severity":"critical"},"annotations":{"summary":"/var voll"},"startsAt":"2026-12-23T11:00:00Z"}`
		}
		io.WriteString(w, body+"]")
	}))
	defer srv.Close()
	_ = a.st.UpdateSettings(func(s *domain.Settings) {
		s.Alerts.Sources = []domain.AlertSource{{Kind: "alertmanager", URL: srv.URL}}
	})
	now := time.Now()
	a.alarmTick(now)
	pumpEvents(t, a, func() bool { return a.alr.primed && !a.alr.busy })
	if got := a.alertsFor(c.ID); len(got) != 1 || got[0].Name != "HostHighLoad" {
		t.Fatalf("web01: %+v", got)
	}
	if len(a.alr.other) != 1 || tunToast(a, "Alarm auf") {
		t.Fatalf("other %+v, toasts %+v", a.alr.other, a.toasts)
	}
	if plain, _ := a.alertBadge(c); plain != "◇1" {
		t.Fatalf("Marke %q", plain)
	}
	// F6-Zeile
	var b strings.Builder
	a.viewAlertRow(&b, &session{conn: c}, 80)
	if txt := ansi.Strip(b.String()); !strings.Contains(txt, "1 offen") || !strings.Contains(txt, "HostHighLoad") || !strings.Contains(txt, "Last über 8") {
		t.Fatalf("F6:\n%s", txt)
	}
	// zu früh: keine neue Runde
	a.alarmTick(now.Add(30 * time.Second))
	if a.alr.busy {
		t.Fatal("vor der Zeit abgefragt")
	}
	round.Store(1)
	a.alarmTick(now.Add(3 * time.Minute))
	pumpEvents(t, a, func() bool { return !a.alr.busy })
	if !tunToast(a, "Alarm auf db01: DiskFull") {
		t.Fatalf("neuer Alarm nicht gemeldet: %+v", a.toasts)
	}
	// Liste und Einzelheiten
	a.showAlertList("")
	if a.pick == nil || len(a.pick.items) != 3 || !strings.HasPrefix(a.pick.items[0].label, "▲") {
		t.Fatalf("Liste: %+v", a.pick)
	}
	for _, it := range a.pick.items {
		if strings.Contains(it.label, "DiskFull") {
			a.pickerChoose(it)
		}
	}
	if a.modal == nil || !a.modal.alr || !strings.Contains(ansi.Strip(strings.Join(a.modal.lines, "\n")), "db01") {
		t.Fatalf("Einzelheiten: %+v", a.modal)
	}
	if _, ok := a.alertKey("left"); !ok || a.pick == nil {
		t.Fatal("zurück zur Liste")
	}
	a.showAlertList(db.ID)
	if len(a.pick.items) != 1 {
		t.Fatalf("Filter: %+v", a.pick.items)
	}
	// Quelle abschalten: alles weg
	_ = a.st.UpdateSettings(func(s *domain.Settings) { s.Alerts.Sources[0].Off = true })
	a.alarmTick(now.Add(10 * time.Minute))
	if a.alr.byConn != nil || len(a.alertsFor(c.ID)) != 0 {
		t.Fatal("abgeschaltete Quelle zeigt noch Alarme")
	}
	b.Reset()
	a.viewAlertRow(&b, &session{conn: c}, 80)
	if b.Len() != 0 {
		t.Fatalf("ohne Quelle keine Zeile: %q", b.String())
	}
}

func TestAlertNames(t *testing.T) {
	if n := alertNames(domain.Connection{Alias: "lokal", Host: "localhost"}); len(n) != 1 || n[0] != "lokal" {
		t.Fatalf("%v", n)
	}
	if n := alertNames(domain.Connection{Alias: "x", Protocol: domain.ProtoLocal}); n != nil {
		t.Fatalf("lokale Shell: %v", n)
	}
}
