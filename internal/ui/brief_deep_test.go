package ui

import (
	"context"
	"strings"
	"testing"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/sshx"
)

type fakeSudo struct {
	pw   string // richtiges Passwort, "" = sudo -n geht
	cmds []string
	ins  []string
}

func (f *fakeSudo) ExecInput(_ context.Context, cmd string, in []byte) (sshx.RunResult, error) {
	f.cmds, f.ins = append(f.cmds, cmd), append(f.ins, string(in))
	switch {
	case cmd == "LC_ALL=C sudo -n true":
		if f.pw == "" {
			return sshx.RunResult{}, nil
		}
		return sshx.RunResult{Exit: 1}, nil
	case cmd == "LC_ALL=C sudo -S -p '' true":
		if string(in) == f.pw+"\n" {
			return sshx.RunResult{}, nil
		}
		return sshx.RunResult{Exit: 1}, nil
	}
	return sshx.RunResult{Output: []byte("whoami=x\n")}, nil
}

func TestBriefLinuxSudo(t *testing.T) {
	c := domain.Connection{ID: "c1", Username: "dominik"}
	// ohne Passwort
	f := &fakeSudo{}
	if _, err := briefLinux(context.Background(), f, c); err != nil || !strings.HasPrefix(f.cmds[len(f.cmds)-1], "LC_ALL=C sudo -n sh -c ") {
		t.Fatalf("sudo -n: %v %q", err, f.cmds)
	}
	// eingegebenes Passwort, nur über stdin
	f = &fakeSudo{pw: "geheim"}
	briefSudoPW.set("c1", "geheim")
	defer briefSudoPW.set("c1", "")
	if _, err := briefLinux(context.Background(), f, c); err != nil {
		t.Fatal(err)
	}
	last := f.cmds[len(f.cmds)-1]
	if !strings.HasPrefix(last, "LC_ALL=C sudo -S -p '' sh -c ") || f.ins[len(f.ins)-1] != "geheim\n" {
		t.Fatalf("sudo -S: %q", last)
	}
	for _, cmd := range f.cmds {
		if strings.Contains(cmd, "geheim") {
			t.Fatal("Passwort in der Befehlszeile")
		}
	}
	// falsches Passwort: ohne root, Hinweis, Passwort vergessen
	f = &fakeSudo{pw: "anders"}
	briefSudoPW.set("c1", "falsch")
	out, err := briefLinux(context.Background(), f, c)
	if out == "" || err == nil || briefSudoPW.get("c1") != "" || !strings.HasPrefix(f.cmds[len(f.cmds)-1], "sh -c ") {
		t.Fatalf("falsch: %q %v %d", out, err, len(f.cmds))
	}
	// root: direkt
	f = &fakeSudo{pw: "x"}
	c.Username = "root"
	if _, err := briefLinux(context.Background(), f, c); err != nil || len(f.cmds) != 1 {
		t.Fatalf("root: %q", f.cmds)
	}
}
