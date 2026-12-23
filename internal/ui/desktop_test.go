package ui

import (
	"strings"
	"testing"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/rdesk"
	"github.com/db9979/sshtermy/internal/vscode"
)

func TestDeskRoute(t *testing.T) {
	a := newPaletteTestApp(t)
	jump, _ := a.st.UpsertConnection(domain.Connection{Alias: "bastion", Host: "bastion.example", Username: "ops"})
	cases := []struct {
		c           domain.Connection
		kind        rdesk.Kind
		port        int
		via, host   string
		unavailable bool
	}{
		{c: domain.Connection{Alias: "linux", Username: "u", Host: "10.0.0.5"}, kind: rdesk.VNC, port: 5900, via: "linux", host: "localhost"},
		{c: domain.Connection{Alias: "win-ssh", Username: "u", Host: "10.0.0.6", Tags: []string{"Windows"}}, kind: rdesk.RDP, port: 3389, via: "win-ssh", host: "localhost"},
		{c: domain.Connection{Alias: "win-ps", Username: "u", Host: "10.0.0.7", Protocol: domain.ProtoWinRM, JumpHostID: jump.ID}, kind: rdesk.RDP, port: 3389, via: "bastion", host: "10.0.0.7"},
		{c: domain.Connection{Alias: "win-direkt", Username: "u", Host: "10.0.0.8", Protocol: domain.ProtoWinRM}, kind: rdesk.RDP, port: 3389, host: "10.0.0.8"},
		{c: domain.Connection{Alias: "pi", Username: "u", Host: "pi.local", Desktop: "vnc:5901 direkt"}, kind: rdesk.VNC, port: 5901, host: "pi.local"},
		{c: domain.Connection{Alias: "aus", Username: "u", Host: "x", Desktop: "aus"}, unavailable: true},
		{c: domain.Connection{Alias: "kabel", Username: "u", Protocol: domain.ProtoSerial}, unavailable: true},
		{c: domain.Connection{Alias: "switch", Username: "u", Host: "sw1", Device: domain.DeviceNetwork}, unavailable: true},
	}
	for _, tc := range cases {
		c, err := a.st.UpsertConnection(tc.c)
		if err != nil {
			t.Fatal(err)
		}
		if deskAvailable(c) == tc.unavailable {
			t.Errorf("%s: verfügbar = %v", c.Alias, !tc.unavailable)
		}
		r, err := a.deskRouteFor(c)
		if tc.unavailable {
			if err == nil {
				t.Errorf("%s: Weg ohne Fehler", c.Alias)
			}
			continue
		}
		if err != nil || r.kind != tc.kind || r.port != tc.port || r.via.Alias != tc.via || r.host != tc.host {
			t.Errorf("%s: %+v %v", c.Alias, r, err)
		}
	}
}

// Direkt: Programm startet ohne Tunnel mit Benutzer der Verbindung.
func TestOpenDesktopDirect(t *testing.T) {
	a := newPaletteTestApp(t)
	c, _ := a.st.UpsertConnection(domain.Connection{Alias: "win", Host: "10.0.0.9", Username: `FIRMA\admin`, Protocol: domain.ProtoWinRM})
	var got rdesk.Target
	old := deskLaunch
	defer func() { deskLaunch = old }()
	deskLaunch = func(t rdesk.Target) error { got = t; return nil }
	cmd := a.openDesktop(c)
	if cmd == nil {
		t.Fatal("kein Befehl")
	}
	a.onDeskDone(cmd().(deskDoneMsg))
	if got.Kind != rdesk.RDP || got.Host != "10.0.0.9" || got.Port != 3389 || got.User != `FIRMA\admin` || got.Tunneled {
		t.Errorf("Ziel: %+v", got)
	}
	if len(a.toasts) == 0 || !strings.Contains(a.toasts[len(a.toasts)-1].text, "RDP") {
		t.Errorf("Meldung: %+v", a.toasts)
	}
}

func TestOpenVSCode(t *testing.T) {
	a := newPaletteTestApp(t)
	jump, _ := a.st.UpsertConnection(domain.Connection{Alias: "bastion", Host: "bastion.example", Username: "ops", Auth: domain.AuthAgent})
	c, _ := a.st.UpsertConnection(domain.Connection{Alias: "app", Host: "10.1.0.2", Username: "dev", Auth: domain.AuthAgent, JumpHostID: jump.ID})
	var wrote []vscode.Host
	var started []string
	var opened string
	ow, os_, ou, ot, on := vsWrite, vsStart, vsOpenURL, vsTaken, vsNeedInc
	defer func() { vsWrite, vsStart, vsOpenURL, vsTaken, vsNeedInc = ow, os_, ou, ot, on }()
	vsWrite = func(h []vscode.Host) error { wrote = h; return nil }
	vsStart = func(argv []string, _ bool) error { started = argv; return nil }
	vsOpenURL = func(u string) error { opened = u; return nil }
	vsTaken = func() map[string]string { return map[string]string{} }
	need := true
	vsNeedInc = func() bool { return need }

	// Erstes Mal: Rückfrage wegen ~/.ssh/config
	if cmd := a.openVSCode(c, "/srv/app"); cmd != nil || a.modal == nil || a.modal.kind != mConfirm {
		t.Fatalf("keine Rückfrage: %+v", a.modal)
	}
	a.modal = nil
	need = false
	cmd := a.openVSCode(c, "/srv/app")
	if cmd == nil {
		t.Fatal("kein Befehl")
	}
	a.onVSCodeDone(cmd().(vscodeDoneMsg))
	if len(wrote) != 2 || wrote[0].Name != "sshtermy-app" || wrote[0].Jump != "sshtermy-bastion" {
		t.Fatalf("Einträge: %+v", wrote)
	}
	if started == nil && opened == "" {
		t.Fatal("VS Code nicht gestartet")
	}
	if started != nil && !strings.Contains(strings.Join(started, " "), "ssh-remote+sshtermy-app /srv/app") {
		t.Errorf("Argumente: %v", started)
	}
	if opened != "" && opened != "vscode://vscode-remote/ssh-remote+sshtermy-app/srv/app" {
		t.Errorf("URL: %s", opened)
	}

	w, _ := a.st.UpsertConnection(domain.Connection{Alias: "ps", Host: "w", Protocol: domain.ProtoWinRM})
	if a.openVSCode(w, "") != nil || vsAvailable(w) {
		t.Error("WinRM in VS Code")
	}
}
