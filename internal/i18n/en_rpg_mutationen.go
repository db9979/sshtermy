package i18n

// Deimelis: Umgebung im Kampf und Mutationen.
func init() {
	for de, e := range map[string]string{
		"%s Figuren":                                   "%s figures",
		"eine Figur":                                   "one figure",
		"%s steht in Pilzsporen.":                      "%s is standing in fungal spores.",
		"Das Fass bricht, Öl läuft aus.":               "The barrel breaks and oil spills out.",
		"Das Fass rammt %s: %s Schaden.":               "The barrel slams into %s: %s damage.",
		"Das Fass rollt los.":                          "The barrel starts rolling.",
		"Das Ölfass fliegt in die Luft und trifft %s.": "The oil barrel blows up and hits %s.",
		"Das Ölfass fliegt in die Luft.":               "The oil barrel blows up.",
		"Du atmest Pilzsporen ein: vergiftet.":         "You breathe in fungal spores: poisoned.",
		"Giftpilze":                                    "Poison fungi",
		"Öl (rutschig, brennt)":                        "Oil (slippery, burns)",
		"Ölfass: anstoßen, zünden":                     "Oil barrel: push, ignite",
		"Ablehnen und %d Salz ausatmen":                "Refuse and breathe out %d salt",
		"Ausgetrieben: %s (%s Salz).":                  "Cast out: %s (%s salt).",
		"Das Salz des Herrn brennt in deinen Lungen. Es will etwas aus dir machen.": "The lord’s salt burns in your lungs. It wants to make something of you.",
		"Das Salz des Herrn dringt in dich ein. Du kannst dich verändern (M).":      "The lord’s salt seeps into you. You can change (M).",
		"Du atmest das Salz wieder aus: +%s Salz.":                                  "You breathe the salt out again: +%s salt.",
		"Du hast dich verändert: %s.":                                               "You have changed: %s.",
		"Halt still. So. %s ist fort, und du bist wieder ein Stück mehr du.":        "Hold still. There. %s is gone, and you are a little more yourself again.",
		"M Mutation":      "M mutation",
		"Mutation wartet": "Mutation waiting",
		"Mutation · M":    "Mutation · M",
		"Noch einmal Enter: für immer. Andere Taste bricht ab.": "Enter again: forever. Any other key cancels.",
		"↑↓ wählen · Enter entscheiden · Esc später (M)":        "↑↓ choose · Enter decide · Esc later (M)",
		"Giftschutz":                 "Poison resistance",
		"Moorgänger":                 "Bog walker",
		" (Sumpf kostet keine Zeit)": " (swamps cost no time)",
		"Dornen":                     "Thorns",
		"Blocken %":                  "Block %",
		"Ausweichen %":               "Dodge %",
		"Rettung":                    "Saving throw",
		"Heilzauber":                 "Healing spells",
		"Kritische Zauber":           "Critical spells",
	} {
		en[de] = e
	}
}
