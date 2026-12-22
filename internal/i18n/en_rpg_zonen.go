package i18n

func init() {
	for de, e := range map[string]string{
		"hat sich gemeldet":                    "sent a notice",
		"Geleitland":                           "Safe-conduct",
		"Unland":                               "Badlands",
		"Totenland":                            "Deadlands",
		"Wildnis":                              "Wilds",
		"bewacht, wenig Begegnungen":           "guarded, few encounters",
		"gewöhnliche Gegner":                   "ordinary enemies",
		"stärkere Gegner, Beute +%d %%":        "stronger enemies, loot +%d %%",
		"weit überlegene Gegner, Beute +%d %%": "far superior enemies, loot +%d %%",
		"Reh":                                  "Deer",
		"Hase":                                 "Hare",
		"zieht umher":                          "roaming",
		"jagt dich":                            "hunting you",
		"flieht":                               "fleeing",
		"%s · %s · Wild":                       "%s · %s · game",
		"Du betrittst Totenland. Hier ist dir jeder Gegner weit überlegen, aber was sie tragen, lohnt sich.": "You enter the deadlands. Every enemy here far outmatches you, but what they carry is worth it.",
		"Du betrittst Unland. Die Gegner sind hier etwas stärker als du, die Beute ist besser.":              "You enter badlands. Enemies here are a bit stronger than you, the loot is better.",
		"Du lässt das üble Land hinter dir.":                                                                 "You leave the foul land behind.",
		"%s hat dich gewittert und kommt näher.":                                                             "%s has caught your scent and is closing in.",
		"%s gibt die Jagd auf.":                                "%s gives up the hunt.",
		"%s erlegt: %s× Wildfleisch.":                          "%s brought down: %s× game meat.",
		"%s hat dich nicht kommen sehen: du bist zuerst dran.": "%s did not see you coming: you go first.",
		"Wesen: rot hinterlegt jagt es dich":                   "creature: on red it is hunting you",
		"Reh, Hase: Wildfleisch":                               "deer, hare: game meat",
		"Totenland, rötlich: Unland":                           "deadlands, reddish: badlands",
	} {
		en[de] = e
	}
}
