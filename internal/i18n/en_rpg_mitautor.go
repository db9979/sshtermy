package i18n

// Mitautor im Editor.
var enRPGMitautor = map[string]string{
	"Der Mitautor schreibt %d von %d …":                                         "The co-author is writing %d of %d …",
	"Alle Spuren enden in %s. Dort wartet %s.":                                  "Every trail ends at %s. There waits %s.",
	"Alle sollen wissen, wer es war.":                                           "Everyone shall know who did it.",
	"Größere Spuren":                                                            "Bigger tracks",
	"Die neuen Spuren sind tiefer als alle davor. Such dies und erlege es: %s.": "The new tracks are deeper than any before. Find this and slay it: %s.",
	"So etwas war früher nicht hier.":                                           "There was nothing like that here before.",
	"Am Scheideweg":                                                             "At the crossroads",
	"Aus %s hört man nachts Schritte.":                                          "At night you hear footsteps from %s.",
	"Baust du ein eigenes Abenteuer, schlägt die KI Namen und Texte vor und schreibt auf Wunsch einen ganzen Entwurf. Ablauf, Orte, Gegner und Lohn bestimmen weiter du und das Spiel.": "When you build your own adventure, the AI suggests names and texts and writes a whole draft if you like. The plot, places, enemies and rewards remain up to you and the game.",
	"Das Spiel baut den Ablauf, passend zu deiner Welt, mit einfachen Texten zum Weiterschreiben. Die alte Geschichte holt z zurück.":                                                   "The game builds the plot to fit your world, with simple texts for you to develop. Press z to get the old story back.",
	"Das Spiel baut den Ablauf, passend zu deiner Welt. Der Mitautor schreibt die Texte dazu, du kannst derweil weiterbauen. Die alte Geschichte holt z zurück.":                        "The game builds the plot to fit your world. The co-author writes the texts while you keep building. Press z to get the old story back.",
	"Das letzte Tor": "The last gate",
	"Dem Mitautor fällt gerade nichts ein. Versuch es später noch einmal.": "The co-author is out of ideas right now. Try again later.",
	"Der Entwurf steht. Schreib ihn weiter, wie du magst.":                 "The draft is ready. Develop it however you like.",
	"Der Mitautor denkt nach …":                                            "The co-author is thinking …",
	"Der Mitautor ist fertig. Lies alles einmal durch.":                    "The co-author is done. Give everything a read.",
	"Der Mitautor ist noch aus. Tab führt zum Schalter.":                   "The co-author is still off. Tab takes you to the switch.",
	"Der Mitautor ist verstummt. Die einfachen Texte bleiben stehen.":      "The co-author has gone silent. The simple texts stay in place.",
	"Der Weg nach %s": "The road to %s",
	"Die Jagd":        "The hunt",
	"Die Wege sind nicht mehr sicher. Such dies und erlege es: %s.":             "The roads are no longer safe. Find this and slay it: %s.",
	"Du weißt jetzt, was hier gespielt wird. Entscheide, wie es ausgehen soll.": "Now you know what is going on here. Decide how it shall end.",
	"Ein lautes Ende":                 "A loud ending",
	"Ein stilles Ende":                "A quiet ending",
	"Enter entwerfen · Esc abbrechen": "Enter draft · Esc cancel",
	"Enter übernehmen · Tab Vorschlag vom Mitautor · Esc abbrechen":                                 "Enter apply · Tab suggestion from the co-author · Esc cancel",
	"Es ist vorbei. Du gehst, bevor jemand fragt, was es gekostet hat.":                             "It is over. You leave before anyone asks what it cost.",
	"Es ist vorbei. Noch vor dem Morgen kennt jede Schänke deinen Namen.":                           "It is over. Before morning, every tavern knows your name.",
	"Etwas herrscht in der Tiefe von %s, und es lässt niemanden vorbei. Steig hinab und beende es.": "Something rules the depths of %s and lets no one pass. Climb down and end it.",
	"Gefällt dir ein Vorschlag nicht, bringt Tab den nächsten.":                                     "If you don't like a suggestion, Tab brings the next one.",
	"Ich halte mich heraus.":         "I stay out of it.",
	"Ich will nur, dass es aufhört.": "I just want it to stop.",
	"In %s sind die Vorräte verdorben. Ohne Salz übersteht dort niemand den Winter.": "The stores in %s have spoiled. Without salt no one there will survive the winter.",
	"In %s stimmt etwas nicht.":                                     "Something is wrong in %s.",
	"In %s weiß jemand mehr, als er sagt. Geh hin und hör dich um.": "Someone in %s knows more than they let on. Go there and ask around.",
	"Man kann nicht allen recht geben.":                             "You can't agree with everyone.",
	"Mitautor im Editor":                                            "Co-author in the editor",
	"Nach %s geht niemand zweimal.":                                 "No one goes to %s twice.",
	"Salz für %s":                                                   "Salt for %s",
	"Salz macht aus Fremden Nachbarn.":                              "Salt turns strangers into neighbours.",
	"Unter %s":                                                      "Beneath %s",
	"Wer abends draußen bleibt, bleibt für immer draußen.":          "Whoever stays out at dusk stays out for good.",
	"Worum soll es gehen? Ein Satz genügt, leer geht auch.":         "What should it be about? One sentence is enough, empty is fine too.",
}

func init() {
	for de, e := range enRPGMitautor {
		en[de] = e
	}
}
