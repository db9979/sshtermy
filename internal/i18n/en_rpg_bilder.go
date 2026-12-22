package i18n

// Deimelis: Ereignisbilder von der Bild-KI.
func init() {
	for de, e := range map[string]string{
		"Bilder deiner Taten": "Pictures of your deeds",
		"Große Siege, mythische Funde und das Ende deines Helden malt eine Bild-KI, während du weiterspielst. Die Bilder hängen im Lebenslauf und in den Hallen.": "An image AI paints great victories, mythic finds and your hero's end while you play on. The pictures hang in the life story and in the halls.",
		"Enter übernehmen · Esc abbrechen":                                          "Enter apply · Esc cancel",
		"↑↓ wählen · Enter an oder aus · m anderes Modell · a Adresse · Esc zurück": "↑↓ choose · Enter on or off · m other model · a address · Esc back",
		"Adresse der Bild-KI (leer: wie die eingestellte KI):":                      "Address of the image AI (empty: same as the configured AI):",
		"noch keins, m wählt eins":                                                  "none yet, m picks one",
		"Die eingestellte KI kann keine Bilder malen. Mit a trägst du die Adresse einer Bild-KI ein, etwa http://mein-rechner:4000/v1.": "The configured AI cannot paint pictures. Press a to enter the address of an image AI, such as http://my-machine:4000/v1.",
		"Malt auf deiner eigenen KI: %s · Modell: %s":                           "Paints on your own AI: %s · model: %s",
		"Malt bei: %s · Modell: %s. Das kann etwas kosten.":                     "Paints at: %s · model: %s. This may cost something.",
		"Gerade entsteht ein Bild.":                                             "A picture is being painted.",
		"Die Bild-KI hat kein Bild geschickt":                                   "The image AI did not send a picture",
		"Dort gibt es kein Modell.":                                             "There is no model there.",
		"Ein neues Bild vom Ende deines Helden hängt in den Hallen (H, dann S)": "A new picture of your hero's end hangs in the halls (H, then S)",
		"Ein neues Bild hängt in deinem Lebenslauf (L)":                         "A new picture hangs in your life story (L)",
	} {
		en[de] = e
	}
}
