package i18n

// Mac-App: Menüleiste (ui/macmenu.go). Die Standardbegriffe der Mac-Menüs
// (Ablage, Bearbeiten, Fenster …) stehen dort direkt.
func init() {
	for k, v := range enMacApp {
		en[k] = v
	}
}

var enMacApp = map[string]string{
	"Über sshTermy und Update":       "About sshTermy and Update",
	"Tastenkürzel anpassen …":        "Customize Shortcuts …",
	"Verbindungen (Manager)":         "Connections (Manager)",
	"Zwischenablage-Verlauf …":       "Clipboard History …",
	"Markieren per Tastatur":         "Select with Keyboard",
	"Befehle dieses Tabs":            "Commands in This Tab",
	"Bildschirm leeren":              "Clear Screen",
	"Ansicht teilen …":               "Split View …",
	"Eingabe an alle Bereiche":       "Input to All Panes",
	"Befehl erklären":                "Explain Command",
	"Alle Tabs …":                    "All Tabs …",
	"Zum Tab, der sich gemeldet hat": "Go to Tab That Needs Attention",
	"sshTermy-Hilfe":                 "sshTermy Help",
	"Kurzreferenz (PDF)":             "Quick Reference (PDF)",
	"Webseite":                       "Website",
	"Einstellungen …":                "Settings …",
	"Problem melden …":               "Report a Problem …",
}
