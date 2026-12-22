// Package procsec härtet den laufenden sshTermy-Prozess gegen das Auslesen
// des Arbeitsspeichers, in dem bei entsperrtem Store Passwörter und
// Schlüssel liegen.
//
//   - Linux: PR_SET_DUMPABLE = 0. Andere Programme desselben Benutzers
//     können sich dann nicht per ptrace anhängen und /proc/<pid>/mem nicht
//     lesen, und es entsteht kein Speicherabzug (Core-Dump) bei einem
//     Absturz. Gilt nur für diesen Prozess: gestartete Programme (lokale
//     Shell, ssh-add) sind wieder normal.
//   - macOS: Speicherabzüge sind ab Werk aus, signierte Apps laufen mit
//     Hardened Runtime (kein Anhängen ohne Berechtigung).
//   - Windows: Prozesse desselben Kontos können sich anhängen; dagegen hilft
//     nur ein eigenes Konto. Hier nichts zu tun.
//
// Mit SSHTERMY_DEBUG=1 bleibt alles aus, damit Fehlersuche (strace, gdb,
// dlv) möglich bleibt.
package procsec

import "os"

// Harden schaltet den Schutz ein. Gibt zurück, ob etwas gesetzt wurde.
func Harden() bool {
	if os.Getenv("SSHTERMY_DEBUG") != "" {
		return false
	}
	return harden()
}
