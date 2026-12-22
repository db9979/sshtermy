package i18n

// Deimelis: Runenworte, Kräfte und Glücksspiel.
func init() {
	for de, e := range map[string]string{
		"beten": "pray", "setzen": "bet", "weitergehen": "walk on",
		"%d Salz": "%d salt",
		"%s zerfällt. Die Kraft schimmert im Fläschchen.":        "%s crumbles. The power shimmers in the vial.",
		"Das Fläschchen ist leer. Erst eine Kraft herausziehen.": "The vial is empty. Draw out a power first.",
		"Das Fläschchen ist noch voll. Erst einprägen.":          "The vial is still full. Imprint it first.",
		"Der Händler deckt auf: %s (%s Salz).":                   "The trader reveals: %s (%s salt).",
		"Die Kraft wohnt jetzt in: %s.":                          "The power now lives in: %s.",
		"Die Steine sprechen ein Wort: %s!":                      "The stones speak a word: %s!",
		"Eine Steintafel nennt ein Runenwort: %s (w).":           "A stone tablet names a rune word: %s (w).",
		"Es zählt der schwächste Stein.":                         "The weakest stone counts.",
		"Glücksspiel":                                            "Gambling",
		"Güte %d: %s":                                            "Grade %d: %s",
		"Im Fläschchen: ":                                        "In the vial: ",
		"Noch einmal K: Das Stück zerfällt, die Kraft bleibt. Andere Taste bricht ab.": "K again: the item crumbles, the power stays. Any other key cancels.",
		"Noch einmal P: Kraft einprägen, je Stück nur einmal. Andere Taste bricht ab.": "P again: imprint the power, once per item. Any other key cancels.",
		"Passt in Rüstung oder Schild mit %d Sockeln.":                                 "Fits armour or shields with %d sockets.",
		"Passt in Waffen mit %d Sockeln.":                                              "Fits weapons with %d sockets.",
		"Runenwort: %s":                                                                "Rune word: %s",
		"Runenworte":                                                                   "Rune words",
		"Steintafeln in den Truhen der Grüfte verraten Worte. Du kannst sie auch selbst finden: Setze Steine in der richtigen Reihenfolge ein, bis alle Sockel voll sind.": "Stone tablets in crypt chests reveal words. You can also find them yourself: insert stones in the right order until every socket is filled.",
		"Tab Seite · ↑↓ wählen · Enter kaufen bzw. verkaufen · G Glücksspiel":                                                                                              "Tab side · ↑↓ choose · Enter buy or sell · G gamble",
		"Unbekanntes Runenwort": "Unknown rune word",
		"Was unter dem Tuch liegt, siehst du erst nach dem Zahlen. Meist gewinnt der Tisch. Selten gewinnst du etwas, das kein Händler verkauft.": "You only see what lies under the cloth after paying. Usually the house wins. Rarely you win something no trader sells.",
		"Ziehbare Kraft: ":     "Power to draw: ",
		"unbekannt, %d Steine": "unknown, %d stones",
		"←→ Stein · Enter einsetzen · b bohren · x lösen · u umschmieden · a aufwerten · K Kraft ziehen · P prägen · Esc": "←→ stone · Enter insert · b drill · x remove · u reforge · a upgrade · K draw power · P imprint · Esc",
		"↑↓ wählen · Enter setzen · Esc zurück zum Händler":                                                               "↑↓ choose · Enter bet · Esc back to the trader",
		"↑↓ wählen · Tab Seite · Esc zurück":                                                                              "↑↓ choose · Tab page · Esc back",
	} {
		en[de] = e
	}
}
