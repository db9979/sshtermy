//go:build windows

package rdesk

import (
	"os/exec"
	"syscall"
)

// detach: ohne aufblitzendes Konsolenfenster (code.cmd) und in eigener
// Prozessgruppe, damit Strg+C in sshTermy das Programm nicht beendet.
func detach(cmd *exec.Cmd) {
	const createNoWindow = 0x08000000
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP | createNoWindow}
}
