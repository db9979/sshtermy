package ui

import (
	"strings"
	"testing"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/push"
)

// Handy-Meldungen aus dem Sync: nur der eingetragene Rechner schickt.
func TestPushOnlyFromItsComputer(t *testing.T) {
	a := dangerApp(t)
	dn := deviceName
	defer func() { deviceName = dn }()
	deviceName = func() string { return "mac" }
	_ = a.st.UpdateSettings(func(x *domain.Settings) {
		x.Push = domain.PushConfig{Kind: push.Ntfy, URL: "https://ntfy.example/t", From: "pc"}
	})
	if a.pushOn() {
		t.Fatal("anderer Rechner meldet doppelt")
	}
	_ = a.st.UpdateSettings(func(x *domain.Settings) { x.Push.From = "" })
	if !a.pushOn() {
		t.Fatal("„alle Rechner“ meldet nicht")
	}
	_ = a.st.UpdateSettings(func(x *domain.Settings) { x.Push.From = "MAC" })
	if !a.pushOn() {
		t.Fatal("eigener Rechner meldet nicht")
	}
}

// MCP auf einem anderen Rechner: hier nur ein Angebot, einmal.
func TestMCPOfferedOnce(t *testing.T) {
	a := dangerApp(t)
	dn := deviceName
	defer func() { deviceName = dn }()
	deviceName = func() string { return "mac" }
	_ = a.st.UpdateSettings(func(x *domain.Settings) { x.MCPOffer = "pc" })
	a.afterSyncSettings()
	if a.st.Settings().MCP != mcpOff {
		t.Fatal("MCP von selbst eingeschaltet")
	}
	n := len(a.toasts)
	if n == 0 || !strings.Contains(a.toasts[n-1].text, "pc") {
		t.Fatalf("kein Angebot: %+v", a.toasts)
	}
	a.toasts = nil
	a.afterSyncSettings()
	if len(a.toasts) != 0 {
		t.Fatal("Angebot zweimal")
	}
	// Einschalten hier trägt diesen Rechner als Anbieter ein
	a.setMCP(mcpRead)
	defer a.stopMCP()
	if s := a.st.Settings(); s.MCPOffer != "mac" || s.MCP != mcpRead {
		t.Fatalf("%+v", s)
	}
}

// Audit für alle: kommt per Sync an und schreibt hier, lokal nicht abschaltbar.
func TestAuditAllFromSync(t *testing.T) {
	a := dangerApp(t)
	_ = a.st.UpdateSettings(func(x *domain.Settings) { x.AuditAll = true })
	a.afterSyncSettings()
	if !a.auditOn() {
		t.Fatal("Audit nicht gestartet")
	}
	a.toggleAudit()
	if !a.auditOn() {
		t.Fatal("lokal still abgeschaltet")
	}
	a.toggleAuditAll()
	if a.auditOn() {
		t.Fatal("bleibt an, obwohl hier nie eingeschaltet")
	}
}

// Tasten-Editor: l schaltet alle → System → nur hier.
func TestKeyEditorScopes(t *testing.T) {
	a := dangerApp(t)
	osk := domain.ThisOS
	defer func() { domain.ThisOS = osk }()
	domain.ThisOS = func() string { return "darwin" }
	a.keyEd.scope = domain.ScopeOS
	if err := a.setKey(actGoal, "f19"); err != nil {
		t.Fatal(err)
	}
	s := a.st.Settings()
	if s.KeysOS["darwin"][string(actGoal)] != "f19" || s.Keys[string(actGoal)] != "" {
		t.Fatalf("%+v %+v", s.KeysOS, s.Keys)
	}
	if a.keys.label(actGoal) != keyLabel("f19") {
		t.Fatal(a.keys.label(actGoal))
	}
	domain.ThisOS = func() string { return "windows" }
	a.lookSig = ""
	a.applyLook()
	if a.keys.label(actGoal) == keyLabel("f19") {
		t.Fatal("macOS-Taste gilt auf Windows")
	}
}
