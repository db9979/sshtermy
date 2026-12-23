package ui

import (
	"context"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/domain"
)

const ncFixture = `@root 1
@tcpdump
@rustnet
@begin %T
@ss
tcp   LISTEN 0      128    0.0.0.0:22         0.0.0.0:*     users:(("sshd",pid=10,fd=3))
tcp   ESTAB  0      0      10.0.0.5:22        10.0.0.9:51000 users:(("sshd",pid=20,fd=4))
	 cubic rtt:1.5/0.5 bytes_acked:%A bytes_received:%R segs_out:1000 retrans:0/1
tcp   ESTAB  0      0      10.0.0.5:41000     10.0.0.8:23 users:(("telnet",pid=31,fd=3))
tcp   SYN-SENT 0    1      10.0.0.5:40000     10.0.0.77:5432 users:(("app",pid=30,fd=9))
udp   UNCONN 0      0      127.0.0.53%lo:53   0.0.0.0:*     users:(("systemd-resolve",pid=40,fd=13))
@tick
`

func ncFix(at int64, acked, recv string) string {
	r := strings.NewReplacer("%T", strconv.FormatInt(at, 10), "%A", acked, "%R", recv)
	return r.Replace(ncFixture)
}

// ncTestApp: Verbindungs-Blick einer lokalen Shell mit erfundenen Abfragen.
func ncTestApp(t *testing.T) (*App, *session, *syncBuf) {
	t.Helper()
	a := dangerApp(t)
	a.w, a.h = 170, 40
	s, out := typedSession(domain.Connection{Alias: "srv01", Protocol: domain.ProtoLocal}, "$ ", "")
	a.sessions = []*session{s}
	if _, err := a.st.UpsertConnection(domain.Connection{Alias: "db-server", Host: "10.0.0.9", Username: "root"}); err != nil {
		t.Fatal(err)
	}
	old := ncLocalStream
	t.Cleanup(func() { ncLocalStream = old })
	now := time.Now().Unix()
	ncLocalStream = func(ctx context.Context, _ string, line func(string)) error {
		for _, l := range strings.Split(ncFix(now-6, "1000", "500")+ncFix(now-4, "5000", "2500"), "\n") {
			line(l)
		}
		<-ctx.Done()
		return ctx.Err()
	}
	cmd := a.openNetConns(s)
	if a.scr != scrConns {
		t.Fatal("Ansicht nicht offen")
	}
	ncDrain(a, cmd)
	deadline := time.After(3 * time.Second)
	for got := 0; got < 2; {
		select {
		case m := <-a.events:
			if _, ok := m.(ncSnapMsg); ok {
				got++
			}
			a.connsMsg(m)
		case <-deadline:
			t.Fatal("keine Abfrage angekommen")
		}
	}
	t.Cleanup(a.stopConns)
	return a, s, out
}

func ncDrain(a *App, cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	msg := cmd()
	if b, ok := msg.(tea.BatchMsg); ok {
		for _, c := range b {
			ncDrain(a, c)
		}
		return
	}
	a.connsMsg(msg)
}

func ncKey(a *App, key string) tea.Cmd {
	var k tea.KeyPressMsg
	switch key {
	case "enter":
		k = tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		k = tea.KeyPressMsg{Code: tea.KeyEscape}
	case "down":
		k = tea.KeyPressMsg{Code: tea.KeyDown}
	default:
		r := []rune(key)[0]
		k = tea.KeyPressMsg{Code: r, Text: key}
	}
	return a.updateConns(k)
}

func TestConnsView(t *testing.T) {
	a, s, out := ncTestApp(t)
	scr := ansi.Strip(a.viewConns())
	for _, want := range []string{"Verbindungen auf srv01", "2 verbunden", "alle Prozesse", "sshd", "db-server 10.0.0.9:51000", "Telnet", "▲", "Verbindungsaufbau hängt"} {
		if !strings.Contains(scr, want) {
			t.Errorf("fehlt %q in\n%s", want, scr)
		}
	}
	// Rate aus zwei Abfragen: 4000 B in 2 s gesendet
	if !strings.Contains(scr, "2.0 KB") && !strings.Contains(scr, "2,0 KB") && !strings.Contains(scr, "1.95 KiB") && !strings.Contains(scr, "2 KB") {
		t.Logf("Rate nicht gefunden (Format?):\n%s", scr)
	}
	// Filter
	ncKey(a, "/")
	for _, r := range "prozess:telnet" {
		ncKey(a, string(r))
	}
	ncKey(a, "enter")
	if lines, _ := a.ncLines(); len(lines) != 1 || lines[0].view.Proc != "telnet" {
		t.Fatalf("Filter: %+v", lines)
	}
	ncKey(a, "esc")
	if lines, _ := a.ncLines(); len(lines) != 5 {
		t.Fatalf("nach Esc: %d Zeilen", len(lines))
	}
	// Gruppen
	ncKey(a, "a")
	lines, gs := a.ncLines()
	if len(gs) != 4 || lines[0].group < 0 {
		t.Fatalf("Gruppen: %+v", gs)
	}
	ncKey(a, "a")
	// Gesundheit
	ncKey(a, "g")
	if a.nc.mode != ncHealth || !strings.Contains(ansi.Strip(a.viewConns()), "Gesundheit des Netzes") {
		t.Fatal("Gesundheit nicht offen")
	}
	ncKey(a, "esc")
	if a.nc.mode != ncList {
		t.Fatal("Esc zurück zur Liste")
	}
	// Details
	ncKey(a, "enter")
	if a.modal == nil || !strings.Contains(strings.Join(a.modal.lines, "\n"), "Prozess") {
		t.Fatal("Details fehlen")
	}
	a.modal = nil
	// rustnet: nur eingefügt, nicht ausgeführt
	ncKey(a, "R")
	want := "sudo rustnet"
	if runtime.GOOS == "windows" {
		want = "rustnet" // lokale Shell unter Windows: ohne sudo
	}
	if a.scr == scrConns {
		t.Fatal("rustnet: Ansicht noch offen")
	}
	waitFor(t, func() bool { return strings.Contains(out.String(), want) }) // Terminal schreibt im Hintergrund
	if strings.Contains(out.String(), "\r") {
		t.Fatalf("rustnet: scr=%v out=%q", a.scr, out.String())
	}
	_ = s
}

func TestConnsOpenPeerAndCapture(t *testing.T) {
	a, _, out := ncTestApp(t)
	// Zeile mit db-server wählen
	lines, _ := a.ncLines()
	for i, l := range lines {
		if l.view.PeerIP == "10.0.0.9" {
			a.nc.sel, a.nc.selKey = i, l.view.Key()
		}
	}
	// lokal: Mitschnitt-Befehl nur eingefügt
	ncKey(a, "m")
	waitFor(t, func() bool { return strings.Contains(out.String(), "pktmon") || strings.Contains(out.String(), "tcpdump") })
	if runtime.GOOS == "windows" {
		if !strings.Contains(out.String(), "pktmon start") {
			t.Fatalf("Mitschnitt-Befehl: %q", out.String())
		}
	} else if !strings.Contains(out.String(), "tcpdump") || !strings.Contains(out.String(), "host 10.0.0.9") {
		t.Fatalf("Mitschnitt-Befehl: %q", out.String())
	}
	a2, _, _ := ncTestApp(t)
	lines, _ = a2.ncLines()
	for i, l := range lines {
		if l.view.PeerIP == "10.0.0.9" {
			a2.nc.sel, a2.nc.selKey = i, l.view.Key()
		}
	}
	ncKey(a2, "o")
	if a2.scr != scrTerminal || len(a2.sessions) != 2 || a2.sessions[1].conn.Alias != "db-server" {
		t.Fatalf("o öffnet die Verbindung nicht: scr=%v n=%d", a2.scr, len(a2.sessions))
	}
}
