package i18n

// Stabilität (2026-12-21): Nebendateien, Download fortsetzen, Sync-Konflikte.
func init() {
	for k, v := range enStabil1221 {
		en[k] = v
	}
}

var enStabil1221 = map[string]string{
	"%s: Download kam %s lang nicht voran, erneut versuchen setzt fort":                                                                                                "%s: download made no progress for %s, trying again resumes it",
	"%s lässt sich nicht lesen (%s). Steckbriefe, Messwerte bzw. Inventar werden so lange nicht gespeichert. Datei umbenennen oder löschen, sshTermy legt sie neu an.": "%s cannot be read (%s). Machine profiles, metrics or inventory are not saved until then. Rename or delete the file, sshTermy creates a new one.",
	"Nebendateien": "Side files",
	"das Team-Paket wurde inzwischen von jemand anderem veröffentlicht; „Jetzt veröffentlichen“ überschreibt es": "the team package has since been published by someone else; “Publish now” overwrites it",
	"lesbar": "readable",
	" – umbenennen oder löschen, sshTermy legt sie neu an": " – rename or delete, sshTermy creates a new one",
}
