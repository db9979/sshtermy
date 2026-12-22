// Package version: Programmname, Version und Credits an genau einer Stelle.
//
// Version, Commit und Date setzt der Build per -ldflags (siehe Makefile und
// .github/workflows/release.yml). Die Version zählt bei jedem Push auf main
// automatisch hoch: MAJOR.MINOR aus der Datei VERSION, PATCH = Anzahl der
// Commits (git rev-list --count HEAD). Lokale Builds ohne ldflags heißen "dev".
package version

import (
	"fmt"
	"runtime"

	"github.com/db9979/sshtermy/internal/i18n"
)

const (
	Name   = "sshTermy"
	Idea   = "Idee: Dominik Bornhäußer"
	Repo   = "db9979/sshtermy"
	Slogan = "SSH-Terminal mit KI-Copilot"
	// Coffee: Buy-Me-a-Coffee-Seite von Dominik (dieselbe wie bei speech-on-dgx-spark).
	Coffee = "https://buymeacoffee.com/zquu1xu570"
)

var (
	Version = "dev"     // z. B. "1.0.42"
	Commit  = "none"    // kurzer Git-Hash
	Date    = "unknown" // Build-Zeit (UTC, RFC 3339)
	// UpdatePubKey: Ed25519-Public-Key (hex) zum Prüfen der Release-Signatur.
	// Wird im Release-Build gesetzt; leer = Updates nur mit SHA-256-Prüfung.
	UpdatePubKey = ""
	// UpdatePQPubKey: ML-DSA-65-Public-Key (hex, FIPS 204) für die zweite,
	// quantensichere Signatur (checksums.txt.mldsa). Gesetzt = beide
	// Signaturen sind Pflicht; leer = nur Ed25519 wie bisher.
	UpdatePQPubKey = ""
)

// UpdatePQContext: ML-DSA-Kontext der Update-Signatur (Signieren und Prüfen).
const UpdatePQContext = "sshtermy-update-v1"

// Short: "sshTermy v1.0.42"
func Short() string { return fmt.Sprintf("%s v%s", Name, Version) }

// Long: für "sshtermy --version" und den Über-Dialog.
func Long() string {
	return fmt.Sprintf("%s v%s (%s, %s) %s/%s\n%s\n%s · MIT · https://github.com/%s",
		Name, Version, Commit, Date, runtime.GOOS, runtime.GOARCH, i18n.T(Slogan), i18n.T(Idea), Repo)
}
