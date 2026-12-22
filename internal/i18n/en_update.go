package i18n

// Update-Fenster mit Fortschritt (ui/updprogress.go). Eigene Datei, damit
// parallele Änderungen an en.go nicht kollidieren.
func init() {
	for k, v := range enUpdate {
		en[k] = v
	}
}

var enUpdate = map[string]string{
	"v%s ist geladen, Signatur und Prüfsumme stimmen.":    "v%s downloaded, signature and checksum match.",
	"Installiere und starte die neue Version zur Probe …": "Installing and test-starting the new version …",
	"Lade v%s: prüfe Signatur und Prüfsummen …":           "Downloading v%s: checking signature and checksums …",
	"Lade v%s: %s von %s (%d %%)":                         "Downloading v%s: %s of %s (%d %%)",
	"Lade v%s: %s":                                        "Downloading v%s: %s",
	"Versuch %d":                                          "attempt %d",
	"noch etwa %d s":                                      "about %d s left",
	"noch etwa %d min":                                    "about %d min left",
}
