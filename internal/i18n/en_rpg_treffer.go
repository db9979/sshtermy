package i18n

// Deimelis: Trefferschau und Aufstiegsfenster.
func init() {
	for de, e := range map[string]string{
		"%s ist jetzt Stufe %d!": "%s is now level %d!",
		"Als Nächstes: Attributpunkt auf Stufe %d, Talentpunkt auf Stufe %d.": "Coming up: attribute point at level %d, talent point at level %d.",
		"Deine Attribute":                               "Your attributes",
		"Ein Attributpunkt ist frei. Wohin damit?":      "One attribute point is free. Where should it go?",
		"Ein Talentpunkt wartet: t öffnet die Talente.": "A talent point is waiting: t opens the talents.",
		"Enter weiter · Esc weiter":                     "Enter continue · Esc continue",
		"Gegen %s: %d %% · %s Schaden":                  "Against %s: %d %% · %s damage",
		"Gegen dich: %d %% · %s":                        "Against you: %d %% · %s",
		"Nahkampf: %d %% · %s":                          "Melee: %d %% · %s",
		"Stufenaufstieg":                                "Level up",
		"Trefferbonus":                                  "Hit bonus",
		"f %s: trifft sicher · %s · Umkreis %d":         "f %s: always hits · %s · radius %d",
		"kann dich töten! (%d %%)":                      "can kill you! (%d %%)",
		"noch etwa %d Angriffe":                         "about %d more attacks",
		"t Talente":                                     "t Talents",
		"f %s: sicher · %s":                             "f %s: certain · %s",
		"tötet sicher":                                  "kills for certain",
		"tötet zu %d %%":                                "kills at %d %%",
		"wirkt erst mit dem nächsten Punkt":             "only pays off with the next point",
		"↑↓ wählen · Enter Punkt ausgeben · Esc später": "↑↓ select · Enter spend point · Esc later",
	} {
		en[de] = e
	}
}
