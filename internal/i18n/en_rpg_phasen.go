package i18n

// Deimelis: Phasen der Herren, Auftritt und Ende eines Kampfes.
var enRPGPhasen = map[string]string{
	"Raserei: schneller, +2 Schaden, aber Rüstung −2. Jetzt zuschlagen.":                 "Frenzy: faster, +2 damage, but armour −2. Strike now.",
	"Panzer: Rüstung +4, noch %d Runden. Abwarten und heilen, danach ist er erschöpft.":  "Bulwark: armour +4 for %d more rounds. Wait and heal, afterwards it is exhausted.",
	"Erschöpft: Rüstung −2. Jetzt zuschlagen.":                                           "Exhausted: armour −2. Strike now.",
	"Nebel: springt weg, wenn du neben ihm stehst. Halte einen Fernangriff bereit.":      "Mist: jumps away when you stand next to it. Keep a ranged attack ready.",
	"Feuerring: brennt im Abstand von zwei Feldern. Dicht dran oder weit weg bleiben.":   "Ring of fire: burns two squares around it. Stay close or far away.",
	"Eisring: im Abstand von zwei Feldern rutschst du (Rüstung −2). Dicht dran bleiben.": "Ring of ice: two squares away you slip (armour −2). Stay close.",
	"Blutdurst: seine Treffer heilen ihn. Abstand hilft.":                                "Bloodthirst: its hits heal it. Distance helps.",
	"Sog: zieht dich alle drei Runden heran.":                                            "Pull: drags you closer every three rounds.",
	"%s: „%s“ %s":                                   "%s: “%s” %s",
	"%s zieht dich heran.":                          "%s drags you closer.",
	"%s verschwindet und steht plötzlich woanders.": "%s vanishes and suddenly stands elsewhere.",
	"%s heilt sich an dir um %s.":                   "%s heals off you for %s.",
	"fällt.":                                        "falls.",
	"ist besiegt.":                                  "is defeated.",
	"„%s“":                                          "“%s”",
}

func init() {
	for k, v := range enRPGPhasen {
		en[k] = v
	}
}
