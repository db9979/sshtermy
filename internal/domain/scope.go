package domain

import "runtime"

// Geltungsbereich eines Werts, der mit dem Sync geht: für alle Rechner, für
// alle Rechner mit demselben Betriebssystem oder nur für diesen Rechner.
// So bekommt der Mac zsh und Cmd-Tasten, der Windows-PC pwsh, und die
// uConsole behält ihre eigene Belegung, ohne dass ein Wert den anderen
// überschreibt.
type Scope int

const (
	ScopeAll  Scope = iota // gilt überall (Sync)
	ScopeOS                // gilt auf allen Rechnern mit diesem Betriebssystem (Sync)
	ScopeHere              // gilt nur auf diesem Rechner (nie im Sync)
)

// Next: nächster Geltungsbereich (Umschalten mit einer Taste).
func (s Scope) Next() Scope { return (s + 1) % 3 }

// ThisOS: Schlüssel des eigenen Betriebssystems für die Werte je System
// ("darwin", "windows", "linux"; andere Unix-Systeme zählen wie Linux).
// In Tests austauschbar.
var ThisOS = func() string { return osKey(runtime.GOOS) }

func osKey(goos string) string {
	switch goos {
	case "darwin", "windows":
		return goos
	}
	return "linux"
}

// OSLabel: Name eines Betriebssystem-Schlüssels für die Anzeige.
func OSLabel(k string) string {
	switch k {
	case "darwin":
		return "macOS"
	case "windows":
		return "Windows"
	}
	return "Linux"
}
