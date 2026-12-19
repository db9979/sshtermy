//go:build !windows

package update

import (
	"strings"
	"testing"
)

func TestRelaunchCmd(t *testing.T) {
	cmd := relaunchCmd("/Applications/sshTermy.app", 4242, []string{"-psn_0_123", "-no-intro"})
	got := strings.Join(cmd.Args, "|")
	if !strings.HasPrefix(got, "/bin/sh|-c|") || !strings.Contains(got, "open -n") {
		t.Fatalf("Befehl: %s", got)
	}
	if !strings.HasSuffix(got, "|sh|4242|/Applications/sshTermy.app|--args|-no-intro") {
		t.Fatalf("Argumente: %s", got)
	}
	if cmd.SysProcAttr == nil || !cmd.SysProcAttr.Setsid {
		t.Fatal("Neustarter hängt am alten Prozess")
	}
	if a := strings.Join(relaunchCmd("/A.app", 1, nil).Args, "|"); strings.Contains(a, "--args") {
		t.Fatalf("leere Argumente: %s", a)
	}
}
