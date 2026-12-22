package i18n

// Deimelis: Hauptgeschichte „Das verlorene Salz“.
func init() {
	for de, e := range map[string]string{
		"(%s nach %s)":                "(%s to the %s)",
		"Chronik: Wer war der König?": "Chronicle: who was the king?",
		"Das Tor des Turms bleibt zu. Es braucht %s Siegel, du hast %s.": "The tower gate stays shut. It needs %s seals, you have %s.",
		"Das verlorene Salz · g": "The Lost Salt · g",
		"Das verlorene Salz: jeder besiegte Herr gibt ein Siegel. Vier öffnen den Turm des Salzlosen Königs. Vorher entscheidest du, wem die Siegel gehören, und damit, wie die Geschichte endet. Das Hauptziel steht mit ◎ auf der Karte.": "The Lost Salt: every lord you defeat yields a seal. Four open the tower of the Saltless King. Before that you decide who the seals belong to, and with it how the story ends. The main goal is marked ◎ on the map.",
		"Die Geschichte geht weiter: %s (g).":                   "The story continues: %s (g).",
		"Die Siegel gehören jetzt %s.":                          "The seals now belong to %s.",
		"Die Siegel gehören: %s · %s":                           "The seals belong to: %s · %s",
		"Ein Salzsiegel: %s von %s.":                            "A salt seal: %s of %s.",
		"Eine Chronikseite (%d von %d). Wer war der König? (g)": "A chronicle page (%d of %d). Who was the king? (g)",
		"Esc zurück":  "Esc back",
		"Geschichte":  "story",
		"entscheiden": "decide",
		"Geschichte: Akt, Hauptziel, Siegel, Chronik des Königs":                          "Story: act, main goal, seals, chronicle of the king",
		"Noch einmal Enter: endgültig entscheiden. Andere Taste bricht ab.":               "Enter again: decide for good. Any other key cancels.",
		"Die Siegel summen, doch das Tor wartet. Entscheide zuerst, wem sie gehören (g).": "The seals hum, but the gate waits. Decide first who they belong to (g).",
		"null": "zero", "ein": "one", "zwei": "two", "drei": "three", "vier": "four", "fünf": "five", "sechs": "six", "sieben": "seven",
		"Noch keine Seite gefunden. Sie liegen in den Truhen der Grüfte, und jeder Herr trägt eine bei sich.": "No page found yet. They lie in crypt chests, and every lord carries one.",
		"Siegel %s %d von %d · %d Herren in dieser Welt":                                                      "Seals %s %d of %d · %d lords in this world",
		"Wem vertraust du die Siegel an?":                                                                     "Whom do you trust with the seals?",
		"· · · Seite %d fehlt":                                                                                "· · · page %d missing",
		"↑↓ wählen · Enter entscheiden (für immer) · Esc später":                                              "↑↓ choose · Enter decide (for good) · Esc later",
	} {
		en[de] = e
	}
}
