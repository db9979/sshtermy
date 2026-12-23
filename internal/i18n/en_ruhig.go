package i18n

// Oberfläche ruhiger (GUI 1–8, 2026-12-23): F6-Karten, Manager-Überblick.
func init() {
	for k, v := range enRuhig {
		en[k] = v
	}
}

var enRuhig = map[string]string{
	" erreichbar":                   " reachable",
	" · nicht erreichbar":           " · unreachable",
	"+%d weitere Ordner":            "+%d more folders",
	"Anteil an der ganzen Maschine": "share of the whole machine",
	"Keine offenen Warnungen.":      "No open warnings.",
	"Ohne Ordner":                   "No folder",
	"bis %d %%":                     "up to %d %%",
	"läuft ":                        "up ",
	"Überblick":                     "Overview",
	"○ nicht geprüft":               "○ not checked",
	"● %d ok":                       "● %d ok",
	"● %d weg":                      "● %d down",
}
