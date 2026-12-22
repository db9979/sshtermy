//go:build linux

package procsec

import "testing"

func TestHarden(t *testing.T) {
	t.Setenv("SSHTERMY_DEBUG", "1")
	if Harden() {
		t.Fatal("mit SSHTERMY_DEBUG gehärtet")
	}
	t.Setenv("SSHTERMY_DEBUG", "")
	if !Harden() {
		t.Fatal("nicht gehärtet")
	}
	if d, err := dumpable(); err != nil || d != 0 {
		t.Fatalf("dumpable=%d %v", d, err)
	}
}
