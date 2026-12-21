package i18n

// Deimelis: begehbare Siedlungen, Leute, Gespräche.
func init() {
	for de, e := range map[string]string{
		" (schläft)": " (asleep)",
		"%s Sachen, %s Salz. Und du warst nie hier.":                        "%s things, %s salt. And you were never here.",
		"%s gegen %s. Das Salz gehört mir.":                                 "%s against %s. The salt is mine.",
		"%s gegen %s. Du gewinnst, verflixt.":                               "%s against %s. You win, blast it.",
		"%s · %s · Schutzheilige(r): %s":                                    "%s · %s · patron: %s",
		"Beim Hehler %s Unerkanntes für %s Salz verkauft.":                  "Sold %s unidentified items to the fence for %s salt.",
		"Das kostet %s Salz, und so viel hast du nicht.":                    "That costs %s salt, and you don't have that much.",
		"Diese Woche habe ich dir schon alles gezeigt.":                     "I've already shown you everything this week.",
		"Du gehst durch %s.":                                                "You walk through %s.",
		"Du hast nichts, was ich will.":                                     "You have nothing I want.",
		"Du trägst schon zu viel.":                                          "You are carrying too much already.",
		"Du verlässt %s.":                                                   "You leave %s.",
		"Ein Lied über %s.":                                                 "A song about %s.",
		"Eine Nacht in der Taverne (%s Salz): ausgeruht.":                   "A night at the tavern (%s salt): rested.",
		"Fibel gekauft: %s (%s Salz).":                                      "Primer bought: %s (%s salt).",
		"Gerücht: %s, %s Felder nach %s.":                                   "Rumour: %s, %s tiles to the %s.",
		"Gespräch beenden":                                                  "end talk",
		"Gewürfelt und gewonnen: +%s Salz.":                                 "Diced and won: +%s salt.",
		"Gewürfelt und verloren: −%s Salz.":                                 "Diced and lost: −%s salt.",
		"Gut geschlafen? Das Frühstück ist im Preis.":                       "Slept well? Breakfast is included.",
		"Hier, ein Fetzen der Chronik. Das ist Seite %s. Lies sie mit g.":   "Here, a scrap of the chronicle. That is page %s. Read it with g.",
		"Ich kann dir gerade nichts beibringen, was du nicht schon kannst.": "I can't teach you anything right now that you don't already know.",
		"Ich singe vom Salzlosen König, der in seinem Turm wartet. Noch hat ihn niemand bezwungen.": "I sing of the Saltless King who waits in his tower. No one has defeated him yet.",
		"Leibgericht: ": "Favourite dish: ",
		"Leute":         "People",
		"Mehr weiß ich heute nicht. Komm morgen wieder.":             "That's all I know today. Come back tomorrow.",
		"Mit dir rede ich nicht. Nicht nach dem, was du getan hast.": "I'm not talking to you. Not after what you did.",
		"Nimm diese Fibel: %s. Lies sie, dann sitzt der Zauber.":     "Take this primer: %s. Read it and the spell is yours.",
		"Siedlungen: Enter führt hinein. Wer Leute anspricht, hört Gerüchte über unbekannte Orte und Gewölbe (Probe auf Charisma, einmal am Tag je Person), erfährt etwas über den König und bekommt ihre Dienste: Zimmer und Würfeln beim Wirt, Amboss beim Schmied, Fibeln bei der Zauberlehrerin, Chronikseiten beim Gelehrten. Nachts sind nur Wache, Wirt, Barde und Hehler draußen.": "Settlements: Enter takes you inside. Talking to people brings rumours about unknown places and vaults (charisma check, once a day per person), news about the king and their services: a room and dice at the innkeeper, the anvil at the smith, primers from the spell teacher, chronicle pages from the scholar. At night only the guard, innkeeper, bard and fence are out.",
		"Tabu: ":     "Taboo: ",
		"Werkbank":   "workbench",
		"ansprechen": "talk",
		"hinaus":     "leave",
		"hjkl gehen · auf eine Person zugehen oder Enter: ansprechen · ≡ Anschlag · Esc oder Rand: hinaus": "hjkl walk · walk into a person or Enter: talk · ≡ notice board · Esc or edge: leave",
		"in Dorf oder Stadt: hineingehen, Leute ansprechen (Gerüchte, Dienste, der König)":                 "in a village or town: go inside, talk to people (rumours, services, the king)",
		"sagen": "say",
		"↑↓ wählen · Enter sagen · Esc Gespräch beenden":      "↑↓ choose · Enter say · Esc end talk",
		"Mit letzter Kraft bleibst du stehen: 1 Lebenspunkt.": "With your last strength you stay on your feet: 1 hit point.",
	} {
		en[de] = e
	}
}

func init() {
	for de, e := range map[string]string{
		"%s (%s) hat sich deinen Namen gemerkt und wird stärker.": "%s (%s) has remembered your name and grows stronger.",
		"%s (%s, Rang %d)":                  "%s (%s, rank %d)",
		"%s: Fernkampf −%d":                 "%s: ranged −%d",
		"Dein Erzfeind %s stellt sich dir!": "Your nemesis %s confronts you!",
		"Lebendige Welt: wer einen Helden erschlägt, bekommt einen Namen, wird stärker und taucht wieder auf; besiegt lässt er reiche Beute. Das Wetter wechselt alle sechs Stunden: Nebel kürzt die Sicht, Sturm und Nebel stören Fernangriffe, im Regen brennt kein Gras. Jede Woche ringen verfeindete Fraktionen miteinander; die Stärkeren haben bessere Preise. Nachts, im Nebel und in Wald und Moor gibt es öfter Hinterhalte: dann stehen die Gegner schon nah.": "Living world: whatever slays a hero gets a name, grows stronger and returns; defeated, it leaves rich loot. The weather changes every six hours: fog shortens sight, storm and fog hamper ranged attacks, grass won't burn in the rain. Every week hostile factions clash; the stronger ones have better prices. At night, in fog and in forest and bog, ambushes are more common: the enemies then start close.",
		"Nachricht: %s drängt %s zurück.": "News: %s pushes %s back.",
		"Nebel":                           "fog",
		"Rache: %s ist gefallen.":         "Revenge: %s has fallen.",
		"Regen":                           "rain",
		"Regen: Gras brennt nicht":        "Rain: grass won't burn",
		"Sturm":                           "storm",
		"klar":                            "clear",
		"Hinterhalt! Sie stehen schon dicht vor dir.": "Ambush! They are already close.",
	} {
		en[de] = e
	}
}
