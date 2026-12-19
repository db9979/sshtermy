package i18n

// Mac-App: Menüleiste (ui/macmenu.go). Die Standardbegriffe der Mac-Menüs
// (Ablage, Bearbeiten, Fenster …) stehen dort direkt.
func init() {
	for k, v := range enMacApp {
		en[k] = v
	}
}

var enMacApp = map[string]string{
	// Lokales Netzwerk + Update der ganzen App (connerr.go, update/app.go)
	"macOS lässt sshTermy nicht ins lokale Netz": "macOS does not let sshTermy into the local network",
	"Systemeinstellungen › Datenschutz & Sicherheit › Lokales Netzwerk: sshTermy einschalten. Ist es schon an, einmal aus- und wieder einschalten. Ist das Gerät wirklich aus oder das Netz weg, kommt dieselbe Meldung.": "System Settings › Privacy & Security › Local Network: turn sshTermy on. If it is already on, turn it off and on once. A device that is really off or a network that is gone shows the same message.",
	"Einstellung öffnen":                              "Open setting",
	"Systemeinstellungen › Lokales Netzwerk geöffnet": "Opened System Settings › Local Network",
	"Update abgebrochen":                              "Update canceled",
	"update: im Download steckt keine Mac-App":        "update: the download contains no Mac app",
	"Über sshTermy und Update":                        "About sshTermy and Update",
	"Tastenkürzel anpassen …":                         "Customize Shortcuts …",
	"Verbindungen (Manager)":                          "Connections (Manager)",
	"Zwischenablage-Verlauf …":                        "Clipboard History …",
	"Markieren per Tastatur":                          "Select with Keyboard",
	"Befehle dieses Tabs":                             "Commands in This Tab",
	"Bildschirm leeren":                               "Clear Screen",
	"Ansicht teilen …":                                "Split View …",
	"Eingabe an alle Bereiche":                        "Input to All Panes",
	"Befehl erklären":                                 "Explain Command",
	"Alle Tabs …":                                     "All Tabs …",
	"Zum Tab, der sich gemeldet hat":                  "Go to Tab That Needs Attention",
	"sshTermy-Hilfe":                                  "sshTermy Help",
	"Kurzreferenz (PDF)":                              "Quick Reference (PDF)",
	"Webseite":                                        "Website",
	"Einstellungen …":                                 "Settings …",
	"Problem melden …":                                "Report a Problem …",
}
