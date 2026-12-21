package i18n

// Klartext für Datei-, SFTP- und Netzfehler in Meldungen (ui/humanerr.go).
func init() {
	for de, e := range map[string]string{
		"Kein Platz mehr auf dem Datenträger. Platz schaffen und noch einmal versuchen.":        "No space left on the disk. Free up space and try again.",
		"Das Dateisystem ist schreibgeschützt. Anderen Ordner wählen.":                          "The file system is read-only. Pick another folder.",
		"Der Ordner ist nicht leer. Erst den Inhalt löschen oder verschieben.":                  "The folder is not empty. Delete or move its contents first.",
		"Keine Berechtigung. Rechte prüfen oder mit sudo arbeiten.":                             "Permission denied. Check the permissions or use sudo.",
		"Datei oder Ordner gibt es nicht (mehr). Ansicht neu laden und Pfad prüfen.":            "File or folder doesn't exist (anymore). Reload the view and check the path.",
		"Das gibt es dort schon. Anderen Namen wählen.":                                         "That already exists there. Pick another name.",
		"Die Gegenstelle nimmt keine Verbindung an. Läuft der Dienst, stimmt der Port?":         "The other side refuses the connection. Is the service running, is the port right?",
		"Keine Antwort (Zeitüberschreitung). Netz, VPN oder Firewall prüfen und neu versuchen.": "No answer (timeout). Check network, VPN or firewall and try again.",
		"Name nicht gefunden. Tippfehler oder nur im VPN erreichbar?":                           "Name not found. Typo, or only reachable via VPN?",
		"Netz nicht erreichbar. VPN, WLAN oder Kabel prüfen.":                                   "Network unreachable. Check VPN, Wi-Fi or cable.",
		"Die Verbindung ist abgerissen. Neu verbinden und noch einmal versuchen.":               "The connection dropped. Reconnect and try again.",
		"Das ist ein Ordner, keine Datei.":                                                      "That is a folder, not a file.",
		"Das ist eine Datei, kein Ordner.":                                                      "That is a file, not a folder.",
		"%d markiert, %d ausgeblendet":                                                          "%d marked, %d hidden",
	} {
		en[de] = e
	}
}
