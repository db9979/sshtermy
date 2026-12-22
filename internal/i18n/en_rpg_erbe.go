package i18n

// Deimelis: Erbtruhe.
func init() {
	for de, e := range map[string]string{
		"%s ist ein Erbstück und erst ab Stufe %s zu gebrauchen.":               "%s is an heirloom and can only be used from level %s.",
		"Aus der Erbtruhe genommen: %s.":                                        "Taken from the heirloom chest: %s.",
		"Dein Gepäck":                                                           "Your pack",
		"Die Truhe ist voll: erst ein altes Stück wegwerfen oder zurücknehmen.": "The chest is full: throw away or take back an old piece first.",
		"Erbstück von %s: %s.":                                                  "Heirloom from %s: %s.",
		"Erbstück: tragbar ab Stufe %d":                                         "Heirloom: wearable from level %d",
		"Erbstücke (%d von %d)":                                                 "Heirlooms (%d of %d)",
		"Erbtruhe · T":                                                          "Heirloom chest · T",
		"Erbtruhe: Startstück wählen, in Siedlungen Stücke für den nächsten Helden hinterlegen": "heirloom chest: pick a starting piece, in settlements leave pieces for your next hero",
		"Hinterlassen": "Leaving things behind",
		"In die Erbtruhe gelegt: %s. Wer nach dir kommt, wird es brauchen.":                                  "Put into the heirloom chest: %s. Whoever comes after you will need it.",
		"In jeder Siedlung kannst du hier bis zu drei Stücke für deinen nächsten Helden hineinlegen.":        "In every settlement you can put up to three pieces in here for your next hero.",
		"Lege bis zu drei Stücke hinein: fällt dein Held, nimmt sich der nächste in dieser Welt eins davon.": "Put in up to three pieces: when your hero falls, the next one in this world takes one of them.",
		"Startstück (nimm eins)": "Starting piece (take one)",
		"Tab Seite · ↑↓ wählen · Enter nehmen bzw. hineinlegen · x wegwerfen · Esc zurück": "Tab side · ↑↓ select · Enter take or put in · x throw away · Esc back",
		"Verbrauchsgüter gehören nicht in die Truhe.":                                      "Consumables do not belong in the chest.",
		"Von %s. Du hast dein Erbstück schon genommen.":                                    "From %s. You have already taken your heirloom.",
		"Von %s. Jeder Held nimmt sich ein Erbstück.":                                      "From %s. Every hero takes one heirloom.",
		"Von dir hineingelegt, du kannst es zurücknehmen.":                                 "Put in by you, you can take it back.",
		"Vor deinem Aufbruch öffnest du die alte Truhe. Ein Heiltrank liegt schon in deinem Gepäck. Nimm dir eins der Startstücke, die anderen zerfallen zu Salz.": "Before you set out you open the old chest. A healing potion is already in your pack. Take one of the starting pieces, the others crumble to salt.",
		"Was Helden vor dir hinterlassen haben, wartet hier auf den nächsten.":                                                                                     "What heroes before you left behind waits here for the next one.",
		"Wirklich wegwerfen? x noch einmal.":                  "Really throw it away? x once more.",
		"↑↓ wählen · Enter nehmen · Esc zurück":               "↑↓ select · Enter take · Esc back",
		"↑↓ wählen · Enter nehmen · x wegwerfen · Esc zurück": "↑↓ select · Enter take · x throw away · Esc back",
		"c Held · t Talente · i Inventar · z Zauberbuch · q Aufträge · r Ruf · g Geschichte · w Werkbank · F Fundbuch · T Erbtruhe · H Hallen · W Welten · m Übersicht · . Rasten · p Wegmarke · + Näher · - Weiter · o Legende · F1 Hilfe": "c Hero · t Talents · i Inventory · z Spellbook · q Tasks · r Standing · g Story · w Workbench · F Finds · T Heirlooms · H Halls · W Worlds · m Overview · . Rest · p Pin · + Closer · - Wider · o Legend · F1 Help",
		"c Held · t Talente · i Inventar · z Zauberbuch · q Aufträge · r Ruf · g Geschichte · w Werkbank · F Fundbuch · T Erbtruhe · H Hallen · W Welten · m Übersicht · . Rasten · F1 Hilfe":                                               "c Hero · t Talents · i Inventory · z Spellbook · q Tasks · r Standing · g Story · w Workbench · F Finds · T Heirlooms · H Halls · W Worlds · m Overview · . Rest · F1 Help",
	} {
		en[de] = e
	}
}
