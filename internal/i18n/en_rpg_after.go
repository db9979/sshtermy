package i18n

// Deimelis: nach dem Kampf (Beute und Statistik).
func init() {
	for de, e := range map[string]string{
		"  ↑↓ %d weitere":                 "  ↑↓ %d more",
		"%d von %d (%d %%)":               "%d of %d (%d%%)",
		"%s Stücke Beute bleiben liegen.": "%s pieces of loot stay behind.",
		"+%d Erfahrung · +%d Salz":        "+%d experience · +%d salt",
		"Angriffe entgangen":              "Attacks evaded",
		"Aufgenommen":                     "Picked up",
		"Ausdauer verbraucht":             "Stamina used",
		"Beute":                           "Loot",
		"Das passt nicht mehr ins Gepäck. Im Inventar Platz schaffen, Esc führt hierher zurück.": "That no longer fits your pack. Make room in the inventory, Esc leads back here.",
		"Die letzten Züge":                      "The last moves",
		"Diesmal lag nichts Brauchbares dabei.": "Nothing useful this time.",
		"Ein Stück Beute bleibt liegen.":        "One piece of loot stays behind.",
		"Enter weiter · i Inventar":             "Enter continue · i inventory",
		"Entkommen":                             "Escaped",
		"Entkommen: %s":                         "Escaped: %s",
		"Es liegt noch Beute da. Esc noch einmal lässt sie liegen.": "There is still loot here. Esc again leaves it behind.",
		"Geheilt": "Healed",
		"Gepäck: %d von %d Plätzen · %s von %s kg": "Pack: %d of %d slots · %s of %s kg",
		"Gewonnen gegen %s":                        "Victory over %s",
		"In den Beutel: %s":                        "Into the pouch: %s",
		"Kampfstatistik":                           "Fight statistics",
		"Kein Sieg gegen %s":                       "No victory over %s",
		"Kritische Treffer":                        "Critical hits",
		"Lebenspunkte jetzt":                       "Hit points now",
		"Letzter Kampf":                            "Last fight",
		"Mana verbraucht":                          "Mana used",
		"Neu gelernt: %s":                          "Learned: %s",
		"Runden":                                   "Rounds",
		"Schaden ausgeteilt":                       "Damage dealt",
		"Schaden eingesteckt":                      "Damage taken",
		"Stufe %d erreicht!":                       "Reached level %d!",
		"Stärkster Treffer":                        "Strongest hit",
		"letzter Kampf: Zahlen und Beute noch einmal ansehen": "last fight: see its numbers and loot again",
		"v Letzter Kampf": "v Last fight",
		"↑↓ wählen · Enter aufnehmen · a alles aufnehmen · i Inventar · Esc weiter": "↑↓ select · Enter pick up · a pick up all · i inventory · Esc continue",
	} {
		en[de] = e
	}
}
