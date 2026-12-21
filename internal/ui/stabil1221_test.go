package ui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/brief"
	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/hostinfo"
)

// pushRecent wächst nicht endlos: Abgelaufenes fliegt beim Eintragen raus.
func TestPushRecentPruned(t *testing.T) {
	pushRecent.Lock()
	pushRecent.at = map[string]time.Time{}
	pushRecent.Unlock()
	t0 := time.Now()
	for i := 0; i < 50; i++ {
		pushFirst(string(rune('a'+i)), t0)
	}
	if pushFirst("a", t0.Add(time.Second)) {
		t.Fatal("gleiche Meldung innerhalb pushSame erneut gesendet")
	}
	if !pushFirst("neu", t0.Add(pushSame+time.Second)) {
		t.Fatal("neue Meldung nicht gesendet")
	}
	pushRecent.Lock()
	n := len(pushRecent.at)
	pushRecent.Unlock()
	if n != 1 {
		t.Fatalf("%d Einträge, erwartet 1", n)
	}
}

// Exportname: nur sichere Zeichen, höchstens 80 Zeichen.
func TestExportTitleShort(t *testing.T) {
	n := exportTitle(strings.Repeat("Sehr langer Ordner / mit Ümlauten ", 10))
	if len(n) > 80 || n == "" || strings.ContainsAny(n, " /Ü") {
		t.Fatalf("%q (%d)", n, len(n))
	}
	if exportTitle("///") != "x" {
		t.Fatal("leerer Titel")
	}
}

// Manager p: der gespeicherte Steckbrief steht sofort da, nicht nur der Spinner.
func TestBriefSinglePrefilledFromStore(t *testing.T) {
	a := vulnTestApp(t)
	c, err := a.st.UpsertConnection(domain.Connection{Alias: "web", Host: "web", Username: "root"})
	if err != nil {
		t.Fatal(err)
	}
	a.saveBrief(c.ID, brief.ParseLinux(briefOut, time.Now().Add(-time.Hour)), nil)
	release := make(chan struct{})
	defer close(release)
	old := briefRunHost
	defer func() { briefRunHost = old }()
	briefRunHost = func(*App) func(context.Context, domain.Connection) (*brief.Brief, error) {
		return func(ctx context.Context, c domain.Connection) (*brief.Brief, error) {
			select {
			case <-release:
			case <-ctx.Done():
			}
			return nil, ctx.Err()
		}
	}
	a.w, a.h = 160, 50
	a.runBriefConns(c.Alias, true, []domain.Connection{c})
	if !a.brf.busy || a.brf.hosts[0].b == nil || a.brf.hosts[0].b.OS == "" {
		t.Fatal("gespeicherter Steckbrief nicht vorab gezeigt")
	}
	a.brf.cancel()
}

// Switch-Daten aus offenen Tabs werden auf dem UI-Goroutine kopiert; der
// nebenläufige Steckbrief liest keine Sitzung.
func TestSwitchLiveSnapshot(t *testing.T) {
	a := vulnTestApp(t)
	c := domain.Connection{ID: "sw1", Alias: "sw1", Device: domain.DeviceNetwork}
	s := &session{conn: c}
	s.host.sw = &hostinfo.Switch{Model: "2930F", Firmware: "16.10", PortsUp: 3, VLANs: []hostinfo.VLAN{{ID: 10, Name: "Server"}}}
	a.sessions = append(a.sessions, s)
	live := a.switchLiveAll()
	s.host.sw.Model, s.host.sw.VLANs[0].Name = "geändert", "x" // UI ändert weiter
	b, err := a.briefSwitch(c, live[c.ID])
	if err != nil {
		t.Fatal(err)
	}
	if b.Model != "2930F" || len(b.VLANs) != 1 || b.VLANs[0] != "10 Server" {
		t.Fatalf("Schnappschuss: %+v %v", b.Model, b.VLANs)
	}
}
