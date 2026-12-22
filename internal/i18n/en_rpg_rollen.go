package i18n

// Deimelis: Rollen der Gegner, Preis der Flucht.
func init() {
	for de, e := range map[string]string{
		"%d Hiebe":                      "%d blows",
		"%d Hiebe, %d Salz":             "%d blows, %d salt",
		"%s heilt %s: %s Lebenspunkte.": "%s heals %s: %s hit points.",
		"%s ist entkommen. Halbe Erfahrung, keine Beute.": "%s got away. Half the experience, no loot.",
		"%s stößt dich ein Feld zurück.":                  "%s shoves you back one field.",
		"%s verliert den Mut und läuft.":                  "%s loses heart and runs.",
		"1 Hieb":                                          "1 blow",
		"1 Hieb, %d Salz":                                 "1 blow, %d salt",
		"Beim Rennen verlierst du %s Salz.":               "Running, you lose %s salt.",
		"Brecher":                                         "Brute",
		"Dabei ist auch: %s.":                             "Also there: %s.",
		"Feigling":                                        "Coward",
		"Heiler":                                          "Healer",
		"Rudeltier":                                       "Pack animal",
		"Schildträger":                                    "Shield bearer",
		"Schleicher":                                      "Sneak",
		"Schütze":                                         "Archer",
		"deckt, wer neben ihm steht (Rüstung +2). Zuerst fällen.": "covers whoever stands beside it (armour +2). Take it down first.",
		"gedeckt: Rüstung +2":                                                  "covered: armour +2",
		"heilt Verletzte alle drei Runden. Zuerst fällen.":                     "heals the wounded every three rounds. Take it down first.",
		"läuft davon, wenn er verliert, und nimmt die Beute mit.":              "runs when losing and takes the loot along.",
		"sein erster Schlag sitzt fast immer und trifft härter.":               "its first strike almost always lands and hits harder.",
		"stößt dich zurück. Kein Feuer im Rücken haben.":                       "shoves you back. Keep no fire behind you.",
		"trifft besser, wenn ein anderer dich bedrängt. Einzeln stellen.":      "hits better when another crowds you. Face them one by one.",
		"weicht aus, wenn du nah kommst. Deckung suchen, an den Rand drängen.": "backs off when you come close. Use cover, corner it at the edge.",
	} {
		en[de] = e
	}
}
