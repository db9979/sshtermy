package i18n

// Deimelis: Gefährten.
func init() {
	for de, e := range map[string]string{
		"%s (%s) zieht mit dir.":                               "%s (%s) travels with you.",
		"%s geht zu Boden und braucht einen Tag Ruhe.":         "%s goes down and needs a day of rest.",
		"%s ist gefallen, erschlagen von %s.":                  "%s has fallen, slain by %s.",
		"%s trifft %s: %s Schaden.":                            "%s hits %s: %s damage.",
		"%s verbindet dich: %s Lebenspunkte.":                  "%s bandages you: %s hit points.",
		"%s verfehlt %s.":                                      "%s misses %s.",
		"%s vertraut dir mehr (%s von %d).":                    "%s trusts you more (%s of %d).",
		"Befehl im Kampf":                                      "Order in battle",
		"Befehl: ":                                             "Order: ",
		"Bleibt bei dir und schlägt, wer dir am nächsten ist.": "Stays with you and strikes whoever is closest to you.",
		"C %s ist verletzt":                                    "C %s is wounded",
		"Diese Woche suchen Arbeit":                            "Looking for work this week",
		"Du bist allein unterwegs.":                            "You travel alone.",
		"Du rufst %s zu: %s!":                                  "You call to %s: %s!",
		"Du verabschiedest dich von %s.":                       "You say goodbye to %s.",
		"Geht mit dir auf dein Ziel los.":                      "Goes for your target with you.",
		"Gefährte":                                             "Companion",
		"Gefährte: Werte, Befehl, entlassen; anwerben beim Wirt. Im Kampf: Befehl wechseln": "Companion: stats, order, dismiss; hire at the innkeeper. In battle: change order",
		"Handgeld %d Salz, du hast %d.": "Hiring fee %d salt, you have %d.",
		"In jeder Taverne suchen Leute Arbeit, jede Woche andere. Sprich mit dem Wirt.":                             "In every tavern people look for work, different ones each week. Talk to the innkeeper.",
		"Kein Salz für den Lohn: %s geht eigene Wege.":                                                              "No salt for the wage: %s goes their own way.",
		"Kämpft nicht mit. Alle Erfahrung gehört dir, Herren bleiben wie sie sind.":                                 "Does not fight. All experience is yours, lords stay as they are.",
		"Lohn %d Salz am Tag, dazu %d %% deiner Erfahrung. Herren haben %d %% mehr Leben, wenn ihr zu zweit kommt.": "Wage %d salt a day, plus %d %% of your experience. Lords have %d %% more health when the two of you come.",
		"Stufe %d · Leben %d · Rüstung %d":                                                                          "Level %d · Health %d · Armour %d",
		"Treffer %s · Schaden %d–%d · %s · Tempo %d":                                                                "Hit %s · Damage %d–%d · %s · Speed %d",
		"Verletzt, noch %d Stunden":                                                                                 "Wounded, %d more hours",
		"Vertrauen %s · gemeinsame Siege %d":                                                                        "Trust %s · victories together %d",
		"angreifen":                                                                                                 "attack",
		"beschützen":                                                                                                "protect",
		"bis zu %d Felder weit":                                                                                     "up to %d fields far",
		"draußen warten":                                                                                            "wait outside",
		"gilt":                                                                                                      "active",
		"x noch einmal: wirklich entlassen · Esc zurück":                                                            "x again: really dismiss · Esc back",
		"↑↓ wählen · Enter anwerben · Esc zurück":                                                                   "↑↓ choose · Enter hire · Esc back",
		"↑↓ wählen · Enter befehlen · x entlassen · Esc zurück":                                                     "↑↓ choose · Enter order · x dismiss · Esc back",
	} {
		en[de] = e
	}
}
