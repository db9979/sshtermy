package i18n

// Probespiel des Editors.
var enRPGProbespiel = map[string]string{
	" · Tode je Abschnitt": " · deaths per part",
	"! nicht zu Ende":      "! not finished",
	"Alle zusammen":        "All together",
	"Alles gut: Die Geschichte ist im Gleichgewicht.":  "All good: the story is well balanced.",
	"Am Ende Stufe %d, %d Kämpfe, %d Tage in der Welt": "Ends at level %d, %d fights, %d days in the world",
	"Am häufigsten durch: %s.":                         "Most often by: %s.",
	"Das Probespiel ging nicht: ":                      "The test run failed: ",
	"Der Testspieler ist noch unterwegs …":             "The test player is still on the way …",
	"Der gefährlichste Gegner: ":                       "The most dangerous enemy: ",
	"Erst müssen alle Testspieler fertig sein.":        "All test players have to finish first.",
	"Jeder Testspieler spielt das ganze Abenteuer durch, so geduldig wie ein Mensch. Du kannst derweil weiterbauen und später zurückkommen.": "Each test player plays the whole adventure, as patiently as a person would. You can keep building and come back later.",
	"Probespiel":                "Test run",
	"Schritt %d":                "Step %d",
	"Schwierigkeit übernehmen":  "use this difficulty",
	"Schwierigkeit übernommen.": "Difficulty set.",
	"Sehr leicht: Kaum ein Testspieler ist gestorben.": "Very easy: hardly any test player died.",
	"Testspieler":  "Test players",
	"Was auffällt": "What stands out",
	"noch offen":   "still open",
	"schwer":       "hard",
	"spielt …":     "playing …",
	"„%s“ ist sehr hart: im Schnitt %s Tode.":                                                              "“%s” is very hard: %s deaths on average.",
	"„%s“: Der Testspieler kam hier nicht zu Ende.":                                                        "“%s”: the test player did not finish here.",
	"„%s“: Helden kommen mit Stufe %d an, der Herr hat Stufe %d. Ein Schritt davor gäbe Zeit zum Wachsen.": "“%s”: heroes arrive at level %d, the lord is level %d. A step before it would give time to grow.",
	"„%s“: Hier geht es nicht weiter (%s).":                                                                "“%s”: there is no way on from here (%s).",
	"↑↓ Testspieler wählen · d Schwierigkeit übernehmen · Esc zur Karte":                                   "↑↓ choose test player · d use this difficulty · Esc to the map",
	"✓ %d Tode": "✓ %d deaths",
	"✓ 1 Tod":   "✓ 1 death",
}

func init() {
	for de, e := range enRPGProbespiel {
		en[de] = e
	}
}
