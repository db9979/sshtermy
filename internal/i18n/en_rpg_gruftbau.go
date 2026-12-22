package i18n

// Gruft-Baukasten des Editors.
var enRPGGruftbau = map[string]string{
	"! Ebene %d hat einen Mangel.":                                "! Level %d has a flaw.",
	"! Etwas ist eingemauert und nicht zu erreichen.":             "! Something is walled in and cannot be reached.",
	"! Kein Weg führt von Treppe zu Treppe.":                      "! No path leads from stair to stair.",
	"%d selbst gebaut":                                            "%d hand-built",
	"%s, Ebene %d: Etwas ist eingemauert und nicht zu erreichen.": "%s, level %d: something is walled in and cannot be reached.",
	"%s, Ebene %d: Kein Weg führt von Treppe zu Treppe.":          "%s, level %d: no path leads from stair to stair.",
	", selbst gebaut":                                             ", hand-built",
	"Alles gut: Jede Ebene ist zu schaffen.":                      "All good: every level can be completed.",
	"Als Herr der Gruft ist er stärker als sonst.":                "As lord of the crypt it is stronger than usual.",
	"Bewohner": "Dwellers",
	"Das Spiel stellt hier einen Gegner auf, der zur Stufe des Helden passt.": "The game places an enemy here that suits the hero's level.",
	"Ebene %d":                    "Level %d",
	"Gegner nach Wahl des Spiels": "Enemy chosen by the game",
	"Gegner wählen":               "choose enemy",
	"Gruft-Baukasten":             "Crypt builder",
	"Grüfte":                      "Crypts",
	"Hier wartet der Herr, den das Spiel für diesen Ort bestimmt.": "Here waits the lord the game picks for this place.",
	"Knochen": "Bones",
	"Leertaste anwenden · Tab Werkzeug · b Pinsel · p Stift · f Fläche füllen · g alles füllen · e aufnehmen · r umbenennen · x Ort entfernen · z zurück · y wieder vor · c nächster Mangel · + näher · - weiter weg · s Geschichte · w Werkstatt · u Gruft bauen · o Probespiel · t Titel · v Verfasser · n Klappentext · d Schwierigkeit · Enter spielen · Esc fertig": "Space apply · Tab tool · b brush · p pen · f fill area · g fill all · e pick up · r rename · x remove place · z undo · y redo · c next flaw · + closer · - farther · s story · w workshop · u build crypt · o test run · t title · v author · n blurb · d difficulty · Enter play · Esc done",
	"Leertaste bauen · Tab Werkzeug · b Pinsel · p Stift · v voriger Gegner · n nächster Gegner · c zu zweit · m Herr der Gruft · e nächste Ebene · a Ebene dazu · x Ebene weg · r neu würfeln · o wie vom Spiel · + näher · - ganze Ebene · z zurück · y wieder vor · Esc zur Karte":                                                                                    "Space build · Tab tool · b brush · p pen · v previous enemy · n next enemy · c in pairs · m lord of the crypt · e next level · a add level · x remove level · r reroll · o as the game builds it · + closer · - whole level · z undo · y redo · Esc to the map",
	"Mauer":                   "Wall",
	"Herr der Gruft":          "Crypt lord",
	"Rätselpforte":            "Riddle gate",
	"Stift oben":              "pen up",
	"Stift unten, Gehen baut": "pen down, walking builds",
	"Stufe %d · Leben %d · Rüstung %d · Schaden %s": "Level %d · Health %d · Armour %d · Damage %s",
	"Treppe herein": "Stairs in",
	"Treppe weiter": "Stairs on",
	"Truhe":         "Chest",
	"Wirkt nur mit einer eigenen Geschichte. Die Geschichten des Spiels brauchen ihre Herren.": "Only works with a story of your own. The game's stories need their lords.",
	"andere Ebene":    "other level",
	"ein Feld":        "one tile",
	"wählt das Spiel": "the game picks",
	"zur Karte":       "to the map",
}

func init() {
	for de, e := range enRPGGruftbau {
		en[de] = e
	}
}
