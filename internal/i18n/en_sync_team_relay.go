package i18n

// Sync: Team-Ordner und Vermittler im Sync. Eigene Datei, damit parallele
// Änderungen nicht kollidieren.
func init() {
	for k, v := range enSyncTeamRelay {
		en[k] = v
	}
}

var enSyncTeamRelay = map[string]string{
	" gespeichert":                                        " saved",
	" in den Sync gelegt":                                 " put into the sync",
	"-Rechnern. Leer = wie auf den anderen: ":             " computers. Empty = same as on the others: ",
	"Ab jetzt hier veröffentlichen":                       "Publish from here from now on",
	"Angefragt: Ein Rechner mit Verwaltungsrecht für „":   "Requested: a computer with admin rights for “",
	"Auf allen Rechnern vergessen: ":                      "Forget on all computers: ",
	"Dafür muss der Sync eingerichtet sein":               "This needs the sync to be set up",
	"Datei oder https-Adresse des Team-Pakets auf allen ": "File or https address of the team package on all ",
	"Koppeln (anderer Rechner holt den Code): ":           "Pair (another computer fetches the code): ",
	"Koppeln mit Kopplungszeile: ":                        "Pair with pairing line: ",
	"Ort auf ":                                            "Location on ",
	"Ort auf diesem Betriebssystem …":                     "Location on this operating system …",
	"Sync":                                                "Sync",
	"Team-Ordner „":                                       "Team folder “",
	"Vermittler vergessen?":                               "Forget relay?",
	"Veröffentlicht von ":                                 "Published by ",
	"angefragt ":                                          "requested ",
	"bisher: ":                                            "so far: ",
	"über Sync":                                           "via sync",
	"“ (über den Sync)":                                   "” (via the sync)",
	"“ holt beim nächsten Abgleich den Code, dann koppelt sich dieser Rechner selbst":                             "” fetches the code at the next sync, then this computer pairs itself",
	"“ verschwindet aus der Liste aller Rechner, die ihn nicht gekoppelt haben. Gekoppelte Rechner behalten ihn.": "” disappears from the list of all computers that haven't paired it. Paired computers keep it.",
	"“: Kopplungscode für ": "”: pairing code for ",
	"“: Ort für ":           "”: location for ",
}
