package i18n

// Sync: möglichst alles abgleichen (Werte je Betriebssystem, Audit für
// alle, MCP-Angebot, Handy-Meldungen je Rechner). Eigene Datei, damit
// parallele Änderungen nicht kollidieren.
func init() {
	for k, v := range enSyncAll {
		en[k] = v
	}
}

var enSyncAll = map[string]string{
	"   ⏎/Doppelklick belegt neu · gilt auf allen Rechnern · l = ":     "   ⏎/double-click rebinds · applies on all computers · l = ",
	"   ◇ neue Tasten gelten für ":                                     "   ◇ new keys apply to ",
	" (dieser)":                                                        " (this one)",
	" an · klicken: hier auch einschalten":                             " · click: turn it on here too",
	" entfernen? Dann gilt die Belegung für alle Rechner.":             "? The bindings for all computers apply again.",
	" im Sync. Leer = Standard: ":                                      " in sync. Empty = default: ",
	" · l = nur dieser Rechner":                                        " · l = this computer only",
	"-Rechner":                                                         " computers",
	"Audit-Protokoll auf allen Rechnern an (nach deren nächstem Sync)": "Audit log on for all computers (after their next sync)",
	"Audit-Protokoll auf allen Rechnern im Sync":                       "Audit log on all computers in sync",
	"Audit-Protokoll für alle Rechner aus · Rechner, auf denen es selbst eingeschaltet ist, schreiben weiter": "Audit log off for all computers · computers that turned it on themselves keep writing",
	"Audit-Protokoll gilt für alle Rechner · erst „Audit-Protokoll auf allen Rechnern im Sync“ ausschalten":   "The audit log applies to all computers · turn off “Audit log on all computers in sync” first",
	"Befehl, dem sshTermy den Dateinamen anhängt, z. B. code --new-window, notepad++, subl, gedit. Gilt für ": "Command sshTermy appends the file name to, e.g. code --new-window, notepad++, subl, gedit. Applies to ",
	"Eigene Tasten für ":                           "Remove the own keys for ",
	"Fenster: Schriftgröße nur für diesen Rechner": "Window: font size for this computer only",
	"Gilt für":                  "Applies to",
	"Handy-Meldungen schickt: ": "Phone notifications sent by: ",
	"KI-Clients auf diesem Rechner dürfen sshTermy dann lesend nutzen (Verbindungen, Ausgaben). Andere Befehle bleiben gesperrt; „mit Rückfrage“ lässt sich danach in den Einstellungen wählen.": "AI clients on this computer may then use sshTermy read-only (connections, output). Other commands stay blocked; “with confirmation” can be chosen in the settings afterwards.",
	"MCP-Zugriff":          "MCP access",
	"MCP-Zugriff ist auf ": "MCP access is on at ",
	"Meldet: ":             "Sent by: ",
	"Schriftgröße im Fenster: nur dieser Rechner": "Window font size: this computer only",
	"Schriftgröße im Fenster: wie ":               "Window font size: same as ",
	"Shell, Startordner bzw. Schnittstelle: für alle Rechner im Sync, alle mit diesem Betriebssystem (pwsh am PC, zsh am Mac) oder nur hier (COM3 ↔ /dev/ttyUSB0)":                                                                                                                                    "Shell, start folder or port: for all computers in sync, all with this operating system (pwsh on the PC, zsh on the Mac) or here only (COM3 ↔ /dev/ttyUSB0)",
	"Sync-Ort, Geräteschlüssel der Vermittler (jeder Rechner koppelt sich selbst), MCP (wird den anderen angeboten). Schlüsseldateien und Passwörter im Schlüsselbund nur mit den Schaltern oben. Werte „nur dieser Rechner“, Key-Pfade und offene Tabs liegen im Rechnerprofil und wirken nur hier.": "Sync location, relay device keys (each computer pairs itself), MCP (offered to the others). Key files and keychain passwords only with the switches above. Values “this computer only”, key paths and open tabs go into the computer profile and only apply here.",
	"Verbindungen, Ordner, Tunnel, Runbooks, Arbeitsplätze, Zeitpläne (laufen nur auf ihrem Rechner), KI samt Hausregeln, alle Einstellungen und Tasten, Shell/Tasten/Editor/Schriftgröße je Betriebssystem, Audit für alle, Handy-Meldungen, Sicherheitscheck, Team-Ordner, Vermittler-Adressen.":    "Connections, folders, tunnels, runbooks, workspaces, schedules (run only on their computer), AI including house rules, all settings and keys, shell/keys/editor/font size per operating system, audit for all, phone notifications, security check, team folders, relay addresses.",
	"alle ": "all ",
	"welcher Rechner im Sync die Meldungen schickt · ⏎ wechselt zwischen diesem Rechner und allen": "which computer in sync sends the notifications · ⏎ switches between this computer and all",
}
