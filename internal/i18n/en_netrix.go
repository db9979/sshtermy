package i18n

// Ideen aus netrix-desktop: Algorithmus-Fehler, Host-Keys, Verlaufsleiste,
// klickbare Karte, TLS-Prüfer, Farbschema je Verbindung, Netz-Helfer.
func init() {
	for k, v := range enNetrix {
		en[k] = v
	}
}

var enNetrix = map[string]string{
	"Schlüsseltausch (KEX)": "key exchange (KEX)",
	"Host-Key-Verfahren":    "host key algorithm",
	"Verschlüsselung":       "encryption",
	"Prüfsumme (MAC)":       "integrity (MAC)",
	"Kompression":           "compression",
	"(+%d weitere)":         "(+%d more)",
	"Der Server bietet: %s": "The server offers: %s",
	"Das sind alles veraltete, unsichere Verfahren.":                                                                  "These are all outdated, insecure methods.",
	"Bei einem Switch oder Router: Gerätetyp im Formular auf „Netzwerkgerät“ stellen, dann versucht sshTermy auch alte Verfahren.": "For a switch or router: set the device type to “network device” in the form, then sshTermy also tries old methods.",
	"Auch die alten Verfahren passen nicht. Firmware aktualisieren, SSH am Gerät neu einrichten (z. B. „crypto key generate rsa modulus 2048“) oder über Telnet bzw. Konsolenkabel verbinden.": "The old methods don't match either. Update the firmware, set up SSH on the device again (e.g. “crypto key generate rsa modulus 2048”) or connect via Telnet or console cable.",
	"Kein gemeinsames Verfahren bei: %s": "No common method for: %s",
	"Details kopieren":                   "Copy details",
	"Details kopiert":                    "Details copied",
}
