package ui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/push"
)

// pausedAgent: Agent hat den Plan freigegeben bekommen und hält bei einem
// ändernden Befehl an (Stufe Vorsichtig).
func pausedAgent(t *testing.T, c domain.Connection, cmd string) (*App, *session, *syncBuf) {
	t.Helper()
	a, s, out := agentSession(t, c, lvlCareful)
	g := &s.goal
	g.planOK = true
	a.sessionMsg(stepMsg(s, cmdStep(cmd, "unix")))
	if !g.paused || g.cur == nil {
		t.Fatalf("Agent muss anhalten: paused=%v cur=%v", g.paused, g.cur != nil)
	}
	return a, s, out
}

func TestAllowAlwaysGate(t *testing.T) {
	c := domain.Connection{GuardOff: true, Alias: "lab", AllowCmds: []string{"systemctl restart *"}}
	a, s, out := agentSession(t, c, lvlCareful)
	g := &s.goal
	g.planOK = true
	a.sessionMsg(stepMsg(s, cmdStep("systemctl restart nginx", "unix")))
	if g.paused || !out.has("systemctl restart nginx\r") {
		t.Fatalf("Muster muss den Befehl freigeben: paused=%v why=%q", g.paused, g.pauseWhy)
	}
	for _, cmd := range []string{"systemctl restart nginx; reboot", "systemctl restart $(cat /x)", "systemctl stop nginx"} {
		g.waiting, g.paused = false, false
		a.sessionMsg(stepMsg(s, cmdStep(cmd, "unix")))
		if !g.paused {
			t.Errorf("%q darf das Muster nicht freigeben", cmd)
		}
		g.cur = nil
	}
	// Gefahr geht immer vor
	c.AllowCmds = []string{"rm *"}
	st := cmdStep("rm -rf /", "unix")
	if ok, _ := a.agentGate(&session{conn: c, goal: goalState{level: lvlFull}}, &st); ok {
		t.Error("Gefahrenbefehl darf nie über ein Muster laufen")
	}
}

func TestAllowAlwaysKey(t *testing.T) {
	a, s, out := pausedAgent(t, domain.Connection{GuardOff: true, Alias: "lab"}, "systemctl restart nginx")
	_ = out
	s.conn.ID = "c1"
	if !a.canAllowAlways(s) {
		t.Fatal("a muss angeboten werden")
	}
	a.panelMsg(s, runeKey('a'))
	if a.modal == nil || !strings.Contains(a.modal.in.Value(), "systemctl restart *") {
		t.Fatal("Vorschlag fehlt")
	}
}

func TestPhoneApprove(t *testing.T) {
	a, s, out := pausedAgent(t, domain.Connection{GuardOff: true, Alias: "lab"}, "mkdir -p /tmp/rot")
	_ = a.st.UpdateSettings(func(x *domain.Settings) {
		x.Push = domain.PushConfig{Kind: push.Ntfy, URL: "https://ntfy.example/sshtermy-0123456789abcdef", Approve: true}
	})
	a.blurred = true
	sent := make(chan push.Message, 2)
	oldSend, oldPoll := pushSendFn, phonePollFn
	defer func() { pushSendFn, phonePollFn = oldSend, oldPoll }()
	pushSendFn = func(_ context.Context, _ push.Config, m push.Message) error { sent <- m; return nil }
	a.goalNotifyTick(s)
	var m push.Message
	select {
	case m = <-sent:
	case <-time.After(2 * time.Second):
		t.Fatal("keine Handy-Meldung")
	}
	if len(m.Actions) != 2 || !strings.Contains(m.Body, "mkdir -p /tmp/rot") {
		t.Fatalf("Meldung ohne Knöpfe oder Befehl: %+v", m)
	}
	mark := strings.Fields(m.Actions[0].Body)[0]
	phonePollFn = func(context.Context, push.Config, string) ([]push.Reply, string, error) {
		return []push.Reply{{ID: "x1", Text: "falsch ok"}, {ID: "x2", Text: mark + " ok"}}, "x2", nil
	}
	cmd := a.phoneTick(time.Now())
	if cmd == nil {
		t.Fatal("keine Abfrage trotz offener Freigabe")
	}
	a.pushMsg(cmd())
	if !out.has("mkdir -p /tmp/rot\r") {
		t.Fatalf("Freigabe vom Handy hat nichts ausgeführt: %q", out.String())
	}
	if len(a.phoneAsks) != 0 {
		t.Error("Freigabe bleibt offen")
	}
}

func TestPhoneNeverDanger(t *testing.T) {
	a, s, _ := pausedAgent(t, domain.Connection{GuardOff: true, Alias: "lab"}, "rm -rf /var/lib/app")
	_ = a.st.UpdateSettings(func(x *domain.Settings) {
		x.Push = domain.PushConfig{Kind: push.Ntfy, URL: "https://ntfy.example/sshtermy-0123456789abcdef", Approve: true}
	})
	if len(s.goal.cur.Danger) == 0 {
		t.Skip("Befehl gilt hier nicht als Gefahr")
	}
	if a.phoneApprovable(s) {
		t.Fatal("Gefahrenbefehle nie vom Handy")
	}
}

func TestOverviewWaiting(t *testing.T) {
	a, s, _ := pausedAgent(t, domain.Connection{GuardOff: true, Alias: "lab"}, "mkdir -p /tmp/rot")
	_ = s
	items := a.overviewItems()
	var sec string
	found := false
	for _, it := range items {
		if it.disabled != "" && it.indent == 0 {
			sec = it.label
			continue
		}
		if strings.Contains(it.label, "lab") && strings.HasPrefix(sec, "WARTET") {
			found = true
		}
	}
	if !found {
		t.Fatalf("wartender Agent fehlt unter WARTET: %d Einträge", len(items))
	}
}

func TestParseListening(t *testing.T) {
	ss := `LISTEN 0      4096   127.0.0.53%lo:53        0.0.0.0:*    users:(("systemd-resolve",pid=600,fd=14))
LISTEN 0      128          0.0.0.0:22        0.0.0.0:*
LISTEN 0      511        127.0.0.1:3000      0.0.0.0:*    users:(("node",pid=1234,fd=20))
LISTEN 0      128             [::]:22           [::]:*`
	ps := parseListening(ss)
	if len(ps) != 3 || ps[0].port != 22 || len(ps[0].addrs) != 2 || ps[2].port != 3000 || ps[2].proc != "node" || ps[1].addrs[0] != "127.0.0.53" {
		t.Fatalf("%+v", ps)
	}
	ns := `tcp        0      0 0.0.0.0:8080            0.0.0.0:*               LISTEN      99/python3`
	if ps := parseListening(ns); len(ps) != 1 || ps[0].port != 8080 || ps[0].proc != "python3" {
		t.Fatalf("%+v", ps)
	}
}

func TestQuickTunnelURL(t *testing.T) {
	for raw, port := range map[string]int{"http://localhost:3000/x": 3000, "http://127.0.0.1:8080": 8080, "https://localhost/": 443, "http://0.0.0.0:5173": 5173, "http://[::1]:9000": 9000} {
		if _, p, ok := quickTunnelURL(raw); !ok || p != port {
			t.Errorf("%s: %d %v", raw, p, ok)
		}
	}
	for _, raw := range []string{"https://example.com:3000", "http://10.0.0.5:80", "ftp://localhost:21"} {
		if _, _, ok := quickTunnelURL(raw); ok {
			t.Errorf("%s ist kein localhost", raw)
		}
	}
}

func TestSchedFinishHistory(t *testing.T) {
	a := dangerApp(t)
	_ = a.st.UpdateSchedules(func([]domain.Schedule) []domain.Schedule {
		return []domain.Schedule{{ID: "s1", Name: "Nacht", At: "03:00", LastRun: time.Now().Add(-90 * time.Second)}}
	})
	a.schedFinish("s1", 3, 1, "✓ a\n× b")
	runs := a.st.SchedRuns("s1")
	if len(runs) != 1 || runs[0].OK != 3 || runs[0].Fail != 1 || runs[0].Took < 80 || runs[0].Name != "Nacht" {
		t.Fatalf("%+v", runs)
	}
	if sc, _ := a.scheduleByID("s1"); sc.LastOK != 3 || sc.LastText == "" {
		t.Fatalf("letztes Ergebnis fehlt: %+v", sc)
	}
	a.openSchedRuns("")
	if a.pick == nil || len(a.pick.items) != 1 {
		t.Fatal("Läufe der letzten 24 h fehlen")
	}
}
