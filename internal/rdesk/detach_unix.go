//go:build !windows

package rdesk

import (
	"os/exec"
	"syscall"
)

// detach: eigene Sitzung ohne steuerndes Terminal. Sonst würde z. B.
// xfreerdp das Passwort über /dev/tty mitten in sshTermy abfragen, und
// Strg+C im Terminal träfe auch das Desktop-Programm.
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}
