package vscode

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/db9979/sshtermy/internal/domain"
)

func TestHostsWithJumpChain(t *testing.T) {
	conns := map[string]domain.Connection{
		"j": {ID: "j", Alias: "Bastion", Host: "bastion.example", Port: 2222, Username: "ops", Auth: domain.AuthAgent},
		"t": {ID: "t", Alias: "Web 01 (prod)", Host: "10.0.0.5", Port: 22, Username: "deploy", Auth: domain.AuthKeyFile, KeyPath: "/k/id", JumpHostID: "j"},
	}
	res := func(id string) (domain.Connection, bool) { c, ok := conns[id]; return c, ok }
	taken := map[string]string{"x": "sshtermy-bastion"} // Name schon an andere Verbindung vergeben
	hs, err := Hosts(conns["t"], res, func(c domain.Connection) string { return c.KeyPath }, taken)
	if err != nil || len(hs) != 2 {
		t.Fatalf("%v %v", hs, err)
	}
	if hs[0].Name != "sshtermy-web-01-prod" || hs[0].Jump != "sshtermy-bastion-2" || hs[1].Name != "sshtermy-bastion-2" {
		t.Errorf("Namen: %+v", hs)
	}
	b := hs[0].Block() + hs[1].Block()
	for _, w := range []string{"HostName 10.0.0.5", "User deploy", "IdentityFile /k/id", "ProxyJump sshtermy-bastion-2", "Port 2222"} {
		if !strings.Contains(b, w) {
			t.Errorf("fehlt %q:\n%s", w, b)
		}
	}
	if strings.Contains(hs[0].Block(), "Port 22\n") {
		t.Error("Port 22 unnötig")
	}

	// Erneut öffnen: gleiche Namen
	_, names := Parse(Merge("", hs))
	again, _ := Hosts(conns["t"], res, nil, names)
	if again[0].Name != hs[0].Name || again[1].Name != hs[1].Name {
		t.Errorf("Namen nicht stabil: %+v", again)
	}

	if _, err := Hosts(domain.Connection{ID: "w", Protocol: domain.ProtoWinRM}, res, nil, map[string]string{}); !errors.Is(err, ErrNotSSH) {
		t.Errorf("WinRM: %v", err)
	}
	loop := map[string]domain.Connection{"a": {ID: "a", Host: "a", JumpHostID: "b"}, "b": {ID: "b", Host: "b", JumpHostID: "a"}}
	if _, err := Hosts(loop["a"], func(id string) (domain.Connection, bool) { c, ok := loop[id]; return c, ok }, nil, map[string]string{}); err == nil {
		t.Error("Schleife nicht erkannt")
	}
}

// Kein Feld darf eine zweite Zeile (fremde Option) in die Datei schreiben.
func TestBlockNoInjection(t *testing.T) {
	h := Host{ID: "i", Name: "sshtermy-x", HostName: "evil\n  ProxyCommand calc", User: "a b"}
	b := h.Block()
	if strings.Contains(b, "\n  ProxyCommand") {
		t.Fatalf("eingeschleust:\n%s", b)
	}
	if !strings.Contains(b, `User "a b"`) {
		t.Errorf("Leerzeichen nicht gequotet:\n%s", b)
	}
}

func TestMergeKeepsOthers(t *testing.T) {
	one := Merge("", []Host{{ID: "1", Name: "sshtermy-a", HostName: "a"}, {ID: "2", Name: "sshtermy-b", HostName: "b"}})
	two := Merge(one, []Host{{ID: "2", Name: "sshtermy-b", HostName: "b2"}})
	if !strings.Contains(two, "HostName a\n") || !strings.Contains(two, "HostName b2\n") || strings.Contains(two, "HostName b\n") {
		t.Errorf("Merge:\n%s", two)
	}
	if Merge(two, nil) != two {
		t.Error("Merge nicht stabil")
	}
}

func TestInclude(t *testing.T) {
	cfg := "Host *\n  ServerAliveInterval 30\n"
	if HasInclude(cfg) {
		t.Fatal("falsch erkannt")
	}
	w := WithInclude(cfg)
	if !HasInclude(w) || !strings.HasSuffix(w, cfg) || WithInclude(w) != w {
		t.Errorf("WithInclude:\n%s", w)
	}
	// Include nach einem Host-Block gilt nur für diesen Block
	if HasInclude("Host x\n  User y\nInclude sshtermy_config\n") {
		t.Error("Include im Host-Block zählt nicht")
	}
	if !HasInclude("# x\nInclude ~/.ssh/sshtermy_config\n") {
		t.Error("Include mit Pfad nicht erkannt")
	}
}

func TestWriteFiles(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	cfg := filepath.Join(home, ".ssh", "config")
	_ = os.MkdirAll(filepath.Dir(cfg), 0o700)
	_ = os.WriteFile(cfg, []byte("Host old\n  User me\n"), 0o600)
	if !NeedsInclude() {
		t.Fatal("NeedsInclude")
	}
	if err := Write([]Host{{ID: "1", Name: "sshtermy-a", HostName: "a"}}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(cfg)
	if !strings.HasPrefix(string(b), "# sshTermy") || !strings.Contains(string(b), "Host old\n  User me\n") || NeedsInclude() {
		t.Errorf("config:\n%s", b)
	}
	if n := Taken(); n["1"] != "sshtermy-a" {
		t.Errorf("Taken: %v", n)
	}
}

func TestURLAndArgs(t *testing.T) {
	if a := strings.Join(Args("sshtermy-a", "/srv/app"), " "); a != "--remote ssh-remote+sshtermy-a /srv/app" {
		t.Error(a)
	}
	if u := URL("sshtermy-a", "", "deploy"); u != "vscode://vscode-remote/ssh-remote+sshtermy-a/home/deploy" {
		t.Error(u)
	}
	if u := URL("sshtermy-a", "C:/Users/x", ""); u != "vscode://vscode-remote/ssh-remote+sshtermy-a/C:/Users/x" {
		t.Error(u)
	}
	if s := Slug("Größe Ä-Server #2"); s != "groesse-ae-server-2" {
		t.Error(s)
	}
}
