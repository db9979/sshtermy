package i18n

// Deimelis: eigene Abenteuer und Welt-Editor.
func init() {
	for de, e := range map[string]string{
		"%d von %d Zeichen":                       "%d of %d characters",
		"%d von höchstens %d":                     "%d of at most %d",
		"%d zurück, %d vor":                       "%d back, %d forward",
		"%d, %d von %d × %d":                      "%d, %d of %d × %d",
		"%s ist vom Start aus nicht erreichbar.":  "%s cannot be reached from the start.",
		"%s liegt auf unbegehbarem Gelände.":      "%s lies on impassable terrain.",
		"Abenteuer nicht gespeichert: ":           "Adventure not saved: ",
		"Alles gut: Die Welt lässt sich spielen.": "All good: the world can be played.",
		"Aus dem Seed entsteht das Land. Danach malst du darüber und setzt eigene Orte.":         "The seed creates the land. Then you paint over it and add your own places.",
		"Der Start liegt nicht auf begehbarem Land.":                                             "The start is not on walkable land.",
		"Diese Welt lässt sich noch nicht spielen. Öffne sie mit e und sieh dir die Prüfung an.": "This world cannot be played yet. Open it with e and look at the check.",
		"Dieses Abenteuer lässt sich nicht öffnen.":                                              "This adventure cannot be opened.",
		"Es fehlt ein erreichbarer Turm für den Endgegner.":                                      "A reachable tower for the final boss is missing.",
		"Größe %d":                    "size %d",
		"Klappentext: worum geht es?": "Blurb: what is it about?",
		"Leertaste anwenden · Tab Werkzeug · b Pinsel · p Stift · f Fläche füllen · g alles füllen · e aufnehmen · r umbenennen · x Ort entfernen · z zurück · y wieder vor · c nächster Mangel · + näher · - weiter weg · t Titel · v Verfasser · n Klappentext · Enter spielen · Esc fertig": "Space apply · Tab tool · b brush · p pen · f fill area · g fill everything · e pick up · r rename · x remove place · z undo · y redo · c next problem · + closer · - farther · t title · v author · n blurb · Enter play · Esc done",
		"Mein Abenteuer":             "My adventure",
		"Nach einer Vorlage von ":    "Based on work by ",
		"Name des Ortes":             "Name of the place",
		"Neues Abenteuer · Deimelis": "New adventure · Deimelis",
		"Noch einmal d: dieses Abenteuer für immer löschen. Andere Taste bricht ab.": "Press d again to delete this adventure forever. Any other key cancels.",
		"Noch kein eigenes Abenteuer": "No adventure of your own yet",
		"Pinsel":                      "Brush",
		"So lässt sich die Welt noch nicht spielen, siehe Prüfung rechts.": "The world cannot be played like this yet, see the check on the right.",
		"Startpunkt":                           "Starting point",
		"Stift":                                "Pen",
		"Titel des Abenteuers":                 "Title of the adventure",
		"Verfasser, so wie Freunde dich sehen": "Author, as friends will see you",
		"Vom Start aus ist keine Siedlung erreichbar.": "No settlement can be reached from the start.",
		"Von ":        "By ",
		"Welt-Editor": "World editor",
		"Weniger als %d Ruinen und Türme: „Das verlorene Salz“ wird kürzer.": "Fewer than %d ruins and towers: “The Lost Salt” will be shorter.",
		"neues Abenteuer":   "new adventure",
		"oben":              "up",
		"und %d weitere":    "and %d more",
		"unten, Gehen malt": "down, walking paints",
		"↑↓ wählen · Enter spielen · n neue Welt · e eigene Abenteuer · Esc zurück":             "↑↓ choose · Enter play · n new world · e your adventures · Esc back",
		"↑↓ wählen · Enter spielen · n neue Welt · e eigene Abenteuer · d löschen · Esc zurück": "↑↓ choose · Enter play · n new world · e your adventures · d delete · Esc back",
	} {
		en[de] = e
	}
}
