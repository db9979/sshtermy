//go:build !windows

package update

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

// Restart startet die (neue) Programmdatei mit denselben Argumenten.
//
// Im Terminal ersetzt exec den laufenden Prozess; kehrt dann nur bei einem
// Fehler zurück. Die Mac-App im eigenen Fenster startet dagegen das System
// neu (open), sobald dieser Prozess beendet ist: exec in einem laufenden
// Fenster-Prozess ließ macOS die App nicht sauber neu anmelden (Fenster kam
// nicht wieder, Zugriff aufs lokale Netz blieb gesperrt). Dann kehrt
// Restart mit nil zurück und der Aufrufer beendet sich.
func Restart() error {
	if windowed {
		if app := AppBundle(); app != "" {
			return relaunchApp(app, os.Getpid(), os.Args[1:])
		}
	}
	exe, err := Executable()
	if err != nil {
		return err
	}
	return syscall.Exec(exe, append([]string{exe}, os.Args[1:]...), os.Environ())
}

// relaunchCmd: kleine Shell wartet, bis pid weg ist, und öffnet dann die App.
func relaunchCmd(app string, pid int, args []string) *exec.Cmd {
	script := `while kill -0 "$1" 2>/dev/null; do sleep 0.2; done; shift; exec /usr/bin/open -n "$@"`
	a := []string{"-c", script, "sh", strconv.Itoa(pid), app}
	var extra []string
	for _, s := range args {
		if !strings.HasPrefix(s, "-psn_") { // alte Finder-Kennung
			extra = append(extra, s)
		}
	}
	if len(extra) > 0 {
		a = append(append(a, "--args"), extra...)
	}
	cmd := exec.Command("/bin/sh", a...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return cmd
}

func relaunchApp(app string, pid int, args []string) error {
	cmd := relaunchCmd(app, pid, args)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
