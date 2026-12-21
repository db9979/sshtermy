package i18n

// Sync: Rechnerprofil, Tabs vom anderen Rechner, Zielverlauf und Aufnahmen
// im Archiv. Eigene Datei, damit parallele Änderungen nicht kollidieren.
func init() {
	for k, v := range enSyncProfile {
		en[k] = v
	}
}

var enSyncProfile = map[string]string{
	" von „":       " from “",
	"%d Aufnahmen": "%d recordings",
	"%d Ziele":     "%d goals",
	"Auf keinem anderen Rechner sind gerade Tabs offen (Stand des letzten Sync)": "No tabs are open on any other computer (as of the last sync)",
	"Aufnahmen": "Recordings",
	"Aufnahmen (sshtermy-*.cast im Download-Ordner, bis 20 MB) mitnehmen": "Sync recordings (sshtermy-*.cast in the downloads folder, up to 20 MB)",
	"Die Verbindungen gibt es hier nicht (mehr)":                          "Those connections don't exist here (any more)",
	"Noch kein anderer Rechner mit Profil im Sync":                        "No other computer with a profile in sync yet",
	"Rechnerprofil":                     "Computer profile",
	"Rechnerprofil von „":               "Computer profile of “",
	"Rechnerprofil übernehmen":          "Copy computer profile",
	"Rechnerprofil übernehmen von …":    "Copy computer profile from …",
	"Rechnerprofil übernehmen …":        "Copy computer profile …",
	"Tabs":                              "Tabs",
	"Tabs von anderem Rechner öffnen":   "Open tabs from another computer",
	"Tabs von anderem Rechner öffnen …": "Open tabs from another computer …",
	"Tasten und Werte „nur dieser Rechner“, Panel-Lage, Kopfzeile, Editor und Shell/Startordner je Verbindung von „%s“ hier übernehmen? Key-Pfade, gemerkte Ordner und Syslog bleiben, wie sie sind.": "Copy keys and values “this computer only”, panel layout, header, editor and shell/start folder per connection from “%s” to here? Key paths, saved folders and syslog stay as they are.",
	"Werte „nur hier“, Panel-Lage, Key-Pfade und offene Tabs dieses Rechners ablegen: nach Neuinstallation zurück, Tabs am anderen Rechner öffnen":                                                    "Store this computer's “here only” values, panel layout, key paths and open tabs: back after a reinstall, open the tabs on another computer",
	"Zielverlauf": "Goal history",
	"frühere Ziele aus Ziel-, Agent- und Plan-Modus mitnehmen (mit Befehlen und Ergebnis)": "Sync earlier goals from goal, agent and plan mode (with commands and result)",
	"“ geöffnet": "” opened",
	"“ zurückgeholt (Tasten, Werte nur hier, Key-Pfade)": "” restored (keys, here-only values, key paths)",
}
