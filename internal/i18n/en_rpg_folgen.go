package i18n

// Deimelis: Aufträge mit Folgen.
func init() {
	for de, e := range map[string]string{
		"%s: %+d Ruf":                   "%s: %+d standing",
		"%+d Salz":                      "%+d salt",
		"Deine Entscheidung":            "Your decision",
		"Die Folge deiner Entscheidung": "What came of your decision",
		"Die Folge steht noch aus.":     "What comes of it is still open.",
		"Die Sache ist noch nicht zu Ende. In ein paar Tagen hörst du davon.": "This is not over yet. You will hear of it in a few days.",
		"Enter kämpfen":          "Enter fight",
		"Enter weiter":           "Enter continue",
		"Entschieden: %s. %s":    "Decided: %s. %s",
		"Folgen %d":              "Consequences %d",
		"So hast du entschieden": "What you decided",
		"Sofort: ":               "At once: ",
		"Tag %d: %s":             "Day %d: %s",
		"Was daraus wurde":       "What came of it",
		"Was später daraus wird, weiß noch niemand. Eine Entscheidung gilt für immer.": "Nobody knows yet what will come of it. A decision is final.",
		"Kampf gegen: %s":                                    "Fight against: %s",
		"ein neuer Ort auf der Karte":                        "a new place on the map",
		"neuer Auftrag „%s“ (%s)":                            "new quest “%s” (%s)",
		"q Entscheidung offen":                               "q decision pending",
		"↑↓ wählen · Enter entscheiden · Esc später":         "↑↓ select · Enter decide · Esc later",
		"↑↓ wählen · Tab Folgen · d d aufgeben · Esc zurück": "↑↓ select · Tab consequences · d d abandon · Esc back",
		"↑↓ wählen · Tab angenommene · Esc zurück":           "↑↓ select · Tab accepted · Esc back",
	} {
		en[de] = e
	}
}
