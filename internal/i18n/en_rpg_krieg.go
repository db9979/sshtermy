package i18n

// Deimelis: „Krieg der drei Banner“.
func init() {
	for de, e := range map[string]string{
		"%d Siedlungen": "%d settlements",
		"%s hat jetzt Palisaden. Sie halten einen Angriff aus.":                                      "%s now has palisades. They withstand one attack.",
		"%s ist verloren: %s hat den Ort genommen.":                                                  "%s is lost: %s has taken the place.",
		"%s wechselt den Besitzer: %s.":                                                              "%s changes hands: %s.",
		"%s wechselt die Farbe, ohne dass ein Schwert gezogen wurde.":                                "%s changes its colours without a sword being drawn.",
		"Die Besatzung von %s gibt auf. Dein Banner weht über dem Tor.":                              "The garrison of %s surrenders. Your banner flies above the gate.",
		"Die Palisaden von %s haben gehalten, aber sie sind hin. Angreifer: %s.":                     "The palisades of %s held, but they are gone. Attackers: %s.",
		"Die Wahl gilt für immer. Bei den anderen beiden sinkt dein Ruf.":                            "The choice is final. Your reputation with the other two drops.",
		"Du trägst jetzt das Banner: %s.":                                                            "You now carry the banner: %s.",
		"Enter baut Palisaden (%d Salz)":                                                             "Enter builds palisades (%d salt)",
		"Enter befestigen · ↑↓ Siedlungen · Esc zurück":                                              "Enter fortify · ↑↓ settlements · Esc back",
		"Enter stürmen · v verhandeln · ↑↓ Siedlungen · Esc zurück":                                  "Enter storm · v negotiate · ↑↓ settlements · Esc back",
		"Enter stürmen · ↑↓ Siedlungen · Esc zurück":                                                 "Enter storm · ↑↓ settlements · Esc back",
		"Enter stürmt: %d Verteidiger, Stufe %d":                                                     "Enter storms: defenders %d, level %d",
		"Ganz unten wartet ein Herr, der seine Leute an den Kriegstreiber vermietet.":                "At the very bottom waits a lord who rents out their people to the Warmonger.",
		"Genug Banner: Die Rechnungen führen alle zum selben Turm, und sein Tor steht offen.":        "Enough banners: all the invoices lead to the same tower, and its gate stands open.",
		"Hier stehen Palisaden. Sie halten den nächsten Angriff auf.":                                "Palisades stand here. They stop the next attack.",
		"Ich singe von drei Bannern und einer Rechnung. Den Refrain singe ich je nach Fahne am Tor.": "I sing of three banners and one invoice. The chorus depends on the flag at the gate.",
		"In %s hat man dir zugehört, mehr nicht. Morgen vielleicht.":                                 "In %s they listened to you, nothing more. Tomorrow, perhaps.",
		"Krieg der drei Banner: zwölf Siedlungen, drei Fraktionen. In der Geschichte (g) wählst du ein Banner. In fremden Siedlungen stürmst du mit Enter oder verhandelst mit v, eigene befestigst du mit Enter. Alle vier Tage schlagen die anderen zurück. Mit acht Siedlungen öffnet sich der Turm. Wer viel verhandelt, bekommt ein anderes Ende als wer viel kämpft.": "War of the Three Banners: twelve settlements, three factions. In the story (g) you choose a banner. In foreign settlements you storm with Enter or negotiate with v, your own you fortify with Enter. Every four days the others strike back. With eight settlements the tower opens. Those who negotiate a lot get a different ending from those who fight a lot.",
		"Kriegstreiber: %d %% mehr Leben":                                                  "Warmonger: %d%% more health",
		"Kriegstreiber: %d %% weniger Leben":                                               "Warmonger: %d%% less health",
		"Kriegstreiber: bei voller Kraft":                                                  "Warmonger: at full strength",
		"Nächster Gegenschlag: %s":                                                         "Next counterattack: %s",
		"Palisaden kosten %d Salz, du hast %d.":                                            "Palisades cost %d salt, you have %d.",
		"Reise in eine der Siedlungen, um sie zu stürmen, zu gewinnen oder zu befestigen.": "Travel to one of the settlements to storm it, win it over or fortify it.",
		"Sturm auf %s!": "Storming %s!",
		"Söldner aller drei Seiten bewachen das Tor. Erst mit %s Siedlungen kommst du hier durch, du hast %s.": "Mercenaries of all three sides guard the gate. You need %s settlements to get through here, you have %s.",
		"Unter welchem Banner kämpfst du?":             "Under which banner do you fight?",
		"Verhandeln kostet %d Salz, du hast %d.":       "Negotiating costs %d salt, you have %d.",
		"Verhandeln: Diese Leute hassen dich zu sehr.": "Negotiate: these people hate you too much.",
		"Verhandeln: heute nicht mehr, morgen wieder.": "Negotiate: not again today, try tomorrow.",
		"dein":                      "yours",
		"g Palisaden bauen":         "g Build palisades",
		"g Stürmen oder verhandeln": "g Storm or negotiate",
		"v verhandelt: %d %% Aussicht, %d Salz bei Erfolg":                                                "v negotiates: %d%% chance, %d salt on success",
		"„Das Land gehört niemandem. Dafür kämpfen wir, notfalls gegen alle, die es besitzen wollen.“":    "“The land belongs to no one. That is what we fight for, if need be against all who want to own it.”",
		"„Ordnung kostet. Wir haben die Straßen gebaut, auf denen die anderen marschieren.“":              "“Order costs money. We built the roads the others march on.”",
		"„Wir wollen nicht herrschen. Wir wollen nur, dass jemand aufpasst, und dieser Jemand sind wir.“": "“We do not want to rule. We only want someone to keep watch, and that someone is us.”",
		"↑↓ Siedlungen · # Palisaden · Esc zurück":                                                        "↑↓ settlements · # palisades · Esc back",
	} {
		en[de] = e
	}
}
