package i18n

// Deimelis: mehrere Welten nebeneinander.
func init() {
	for de, e := range map[string]string{
		"Auf beiden Rechnern wurde weitergespielt. Welcher Stand soll gelten? Der andere wird dabei ersetzt.":                         "Both computers kept playing. Which state should count? The other one is replaced.",
		"Auf dem anderen Rechner läuft eine andere Welt. Welche soll hier weiterlaufen? Die andere bleibt unter Welten (W) erhalten.": "The other computer runs a different world. Which one should continue here? The other stays available under Worlds (W).",
		"Läuft gerade": "Currently running",
		"Noch einmal d: diese Welt für immer löschen. Andere Taste bricht ab.": "d once more: delete this world forever. Any other key cancels.",
		"Noch keine Welt":                    "No world yet",
		"Schwierigkeit: %s · Todesmodus: %s": "Difficulty: %s · Death mode: %s",
		"Tag %d, nahe %s":                    "Day %d, near %s",
		"Welten · Deimelis":                  "Worlds · Deimelis",
		"Welten: zwischen deinen Welten wechseln, jede bleibt gespeichert": "Worlds: switch between your worlds, each one stays saved",
		"Zuletzt gespielt: ":                              "Last played: ",
		"neue Welt (die jetzige bleibt unter W erhalten)": "new world (the current one stays available under W)",
		"noch ohne Held":                                  "no hero yet",
		"spielen":                                         "play",
		"↑↓ wählen · Enter spielen · n neue Welt · Esc zurück":             "↑↓ choose · Enter play · n new world · Esc back",
		"↑↓ wählen · Enter spielen · n neue Welt · d löschen · Esc zurück": "↑↓ choose · Enter play · n new world · d delete · Esc back",
	} {
		en[de] = e
	}
}
