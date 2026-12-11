package i18n

// Tab bei exit schließen (eigene Datei gegen Konflikte in en.go).
func init() {
	for de, e := range map[string]string{
		"Tab bei exit schließen":                       "Close the tab on exit",
		"exit schließt den Tab jetzt gleich":           "exit now closes the tab right away",
		"Nach exit bleibt der Tab stehen (x schließt)": "After exit the tab stays open (x closes it)",
		"%s: Sitzung beendet, Tab geschlossen":         "%s: session ended, tab closed",
		"Sitzung beenden, Tab geht zu":                 "end the session, the tab closes",
		"Endet die Sitzung mit exit oder logout, geht der Tab gleich zu. Bricht die Leitung ab, bleibt er offen.": "When the session ends with exit or logout, the tab closes right away. If the connection drops, it stays open.",
	} {
		en[de] = e
	}
}
