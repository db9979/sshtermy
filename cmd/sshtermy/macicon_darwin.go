package main

import (
	"os"
	"path/filepath"
	"syscall"

	"github.com/db9979/sshtermy/assets/icon"
	"github.com/db9979/sshtermy/internal/macapp"
	"github.com/db9979/sshtermy/internal/update"
	"github.com/db9979/sshtermy/internal/version"
)

// fixMacApp hält sshTermy.app in Ordnung (internal/macapp): Version in
// Info.plist und Icon nach einem Auto-Update, und eine App im alten Aufbau
// von install.sh (Programm unter Resources, Starter-Skript) zieht auf den
// heutigen um und startet sich dort neu. Fehler sind egal: dann läuft
// sshTermy wie bisher.
func fixMacApp() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	switch lay, contents := macapp.Detect(exe); lay {
	case macapp.Current:
		macapp.Refresh(contents, version.Version, icon.ICNS)
	case macapp.OldScript:
		nw, err := macapp.Migrate(exe, version.Version, icon.ICNS)
		if err != nil {
			installMacIcon(exe, icon.ICNS)
			return
		}
		if home, err := os.UserHomeDir(); err == nil {
			macapp.FixLink(filepath.Join(home, ".local", "bin", "sshtermy"), exe, nw)
		}
		update.SetExecutable(nw)
		_ = syscall.Exec(nw, append([]string{nw}, os.Args[1:]...), os.Environ())
	}
}
