package i18n

// Deimelis: Erfolge und Tageslauf.
func init() {
	for de, e := range map[string]string{
		" · %d Punkte":                           " · %d points",
		"%d Erfolge auf einmal, der neueste: %s": "%d trophies at once, the latest: %s",
		"%s hat durchgehalten":                   "%s held out",
		"Alle spielen heute denselben Helden in derselben Welt. %d Tage Weltzeit, ein Versuch, ein Leben.": "Everyone plays the same hero in the same world today. %d days of world time, one attempt, one life.",
		"Am nächsten dran: ":                  "Closest: ",
		"An diesem Tag hat niemand gespielt.": "Nobody played on this day.",
		"Bestenliste vom ":                    "Ranking for ",
		"Bronze":                              "Bronze",
		"Dein Lauf: Stufe %d, %s":             "Your run: level %d, %s",
		"Deine eigene Welt bleibt unberührt. Funde und Bestiarium nimmst du mit.": "Your own world stays untouched. You keep your finds and bestiary.",
		"Deine letzte Woche": "Your last week",
		"Der Tageslauf steht in der Bestenliste (D). Weiter geht es in deiner eigenen Welt, dein Stand dort ist unberührt.": "The daily run is in the ranking (D). You go on in your own world, your progress there is untouched.",
		"Die Welt des Tages entsteht …":              "Creating the world of the day …",
		"Die fünf Tage sind um.":                     "The five days are over.",
		"Enter aufbrechen · ← → Tag · Esc zurück":    "Enter set out · ← → day · Esc back",
		"Enter weiterspielen · ← → Tag · Esc zurück": "Enter continue · ← → day · Esc back",
		"Erfolg: ":        "Trophy: ",
		"Erfolg: %s (E).": "Trophy: %s (E).",
		"Erfolge · E":     "Trophies · E",
		"Erfolge: Abzeichen über alle Helden hinweg, mit Fortschritt": "trophies: badges across all heroes, with progress",
		"Geschafft %d von %d":              "Earned %d of %d",
		"Gold":                             "Gold",
		"Heute hat noch niemand gespielt.": "Nobody has played today yet.",
		"Noch offen":                       "Still open",
		"Punkte: Stufe 100 · Gegner 10 · Herr 400 · Auftrag 80 · Ort 25 · Rätselpforte 60 · je 5 Salz 1. Wer bis zum Ende lebt, bekommt ein Viertel dazu.": "Points: level 100 · enemy 10 · lord 400 · quest 80 · place 25 · riddle gate 60 · 1 per 5 salt. Whoever lives to the end gets a quarter on top.",
		"Silber":                      "Silver",
		"Tageslauf":                   "Daily run",
		"Tageslauf %d/%d · %02d:%02d": "Daily run %d/%d · %02d:%02d",
		"Tageslauf vom %s":            "Daily run of %s",
		"Tageslauf vom %s: %d Punkte": "Daily run of %s: %d points",
		"Tageslauf · Deimelis":        "Daily run · Deimelis",
		"Tageslauf: jeden Tag dieselbe Welt und derselbe Held für alle, fünf Tage Zeit, Bestenliste": "daily run: the same world and hero for everyone each day, five days, ranking",
		"Welt: ":                               "World: ",
		"aufgegeben":                           "gave up",
		"überlebt":                             "survived",
		"† Tag %d":                             "† day %d",
		"← → Tag · Esc zurück":                 "← → day · Esc back",
		"✓ geschafft von %s, Tag %d, Stufe %d": "✓ earned by %s, day %d, level %d",
	} {
		en[de] = e
	}
}
