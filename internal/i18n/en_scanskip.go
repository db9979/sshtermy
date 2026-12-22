package i18n

// Netzwerk-Scan überspringt vorhandene Verbindungen (eigene Datei gegen Konflikte in en.go).
func init() {
	for de, e := range map[string]string{
		", %d schon gespeichert":  ", %d already saved",
		" · %d schon gespeichert": " · %d already saved",
		" · angelegt: ":           " · created: ",
		"Gesucht wird nur nach offenem SSH-Port und der SSH-Kennung (ohne Anmeldung).\nSchon gespeicherte Verbindungen werden übersprungen.\n": "Only the open SSH port and the SSH banner are checked (no login).\nConnections you already saved are skipped.\n",
	} {
		en[de] = e
	}
}
