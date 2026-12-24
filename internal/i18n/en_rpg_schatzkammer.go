package i18n

func init() {
	for de, e := range map[string]string{
		"Schatzkammer":            "Treasure vault",
		"ansehen":                 "look",
		"überlegen":               "think it over",
		"Podest mit einem Schatz": "Pedestal with a treasure",
		"←→ ansehen · Enter diesen nehmen · Esc noch überlegen":                                                                                    "←→ look · Enter take this one · Esc think it over",
		"Vier Schätze, und über jedem hängt ein offener Käfig. Nimm einen, dann fallen die anderen zu, und der Lärm weckt alles auf dieser Ebene.": "Four treasures, with an open cage hanging above each. Take one and the others slam shut, and the noise wakes everything on this level.",
		"Die Käfige sind zu. Hier gibt es nichts mehr.":                                                                                            "The cages are shut. There is nothing left here.",
		"Eine Schatzkammer: einer von vier darf mit.":                                                                                              "A treasure vault: one of four may go with you.",
		"Enter Schätze ansehen": "Enter Look at the treasures",
		"Eine Schatzkammer! Vier Podeste, vier Schätze, und über jedem ein Käfig an einer Kette.":  "A treasure vault! Four pedestals, four treasures, and a cage on a chain above each.",
		"Du nimmst: %s. Die anderen Käfige krachen herunter, und der Lärm rollt durch alle Gänge.": "You take: %s. The other cages crash down, and the noise rolls through every corridor.",
	} {
		en[de] = e
	}
}
