package i18n

// Deimelis: mythische Gegenstände, Fundbuch.
func init() {
	for de, e := range map[string]string{
		"%s · gefunden von %s, Tag %d": "%s · found by %s, day %d",
		"Beute: Farbe, Zeichen und Wort zeigen die Seltenheit (· gewöhnlich ○ ungewöhnlich ◇ selten ◆ episch ♦ legendär ◉ einzigartig ◈ Set ◎ mythisch, in Regenbogenschrift). Ab episch ist ein Fund unbekannt, bis du ihn erkennst; Mythisches erkennt man sofort. Stärkere Gegner lassen Besseres fallen. ▲ und ▼ mit Prozent zeigen, ob sich das Anlegen lohnt.": "Loot: colour, sign and word show the rarity (· common ○ uncommon ◇ rare ◆ epic ♦ legendary ◉ unique ◈ set ◎ mythic, in rainbow letters). From epic on a find is unknown until you identify it; mythic pieces are recognised at once. Stronger enemies drop better things. ▲ and ▼ with a percentage show whether wearing it pays off.",
		"Der Spiegel wirft %s Schaden zurück.":                                       "The mirror throws back %s damage.",
		"Der Treffer springt weiter.":                                                "The hit leaps on.",
		"Der Wind trägt dich: gleich noch ein Zug.":                                  "The wind carries you: another turn right away.",
		"Die Ernte gibt dir %s Lebenspunkte.":                                        "The harvest gives you %s hit points.",
		"Die Quelle sprudelt: dieser Zauber kostet nichts.":                          "The spring bubbles: this spell costs nothing.",
		"Du fällst und stehst aus der Asche wieder auf: %s Lebenspunkte!":            "You fall and rise again from the ashes: %s hit points!",
		"Einzigartig, zu finden ab etwa Stufe %d in Truhen und bei starken Gegnern.": "Unique, found from about level %d in chests and on strong enemies.",
		"Erstschlag: der Treffer ist kritisch.":                                      "First strike: the hit is critical.",
		"Fundbuch · F":                                                               "Book of finds · F",
		"Fundbuch: Vitrine mit allen besonderen Stücken, über alle Helden hinweg":    "book of finds: a display case with every special piece, across all heroes",
		"Gefunden %d von %d":                                                         "Found %d of %d",
		"Mythisch. Hüten vor allem Herren und Wächter der Gewölbe, auch der Erzfeind. Je länger du suchst, desto wahrscheinlicher wird der nächste Fund.": "Mythic. Kept mostly by lords and guardians of the vaults, and by the nemesis. The longer you search, the likelier the next find becomes.",
		"Mythischer Fund: %s!":                         "Mythic find: %s!",
		"Neu im Fundbuch (F): %s.":                     "New in the book of finds (F): %s.",
		"Teil eines Sets, zu finden ab etwa Stufe %d.": "Part of a set, found from about level %d.",
		"Wächst mit deiner Stufe.":                     "Grows with your level.",
		"mythisch %d von %d":                           "mythic %d of %d",
		"←→ ↑↓ wählen · Esc zurück":                    "←→ ↑↓ select · Esc back",
		"c Held · t Talente · i Inventar · z Zauberbuch · q Aufträge · r Ruf · g Geschichte · w Werkbank · F Fundbuch · m Übersicht · . Rasten · p Wegmarke · + Näher · - Weiter · o Legende · F1 Hilfe": "c Hero · t Talents · i Inventory · z Spellbook · q Tasks · r Standing · g Story · w Workbench · F Finds · m Overview · . Rest · p Pin · + Closer · - Wider · o Legend · F1 Help",
		"c Held · t Talente · i Inventar · z Zauberbuch · q Aufträge · r Ruf · g Geschichte · w Werkbank · F Fundbuch · m Übersicht · . Rasten · F1 Hilfe":                                               "c Hero · t Talents · i Inventory · z Spellbook · q Tasks · r Standing · g Story · w Workbench · F Finds · m Overview · . Rest · F1 Help",
	} {
		en[de] = e
	}
}
