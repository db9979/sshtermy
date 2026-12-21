package i18n

// Englische Texte: neuen Rechner per Code koppeln (ui/pairsync.go, pairsync).
func init() {
	for k, v := range enSyncPair {
		en[k] = v
	}
}

var enSyncPair = map[string]string{
	"Neuen Rechner koppeln": "Pair a new computer",
	"Erst den Sync einrichten (y), dann kann ein neuer Rechner dazukommen":                                 "Set up the sync first (y), then a new computer can join",
	"Am neuen Rechner: Strg+Leertaste → „Diesen Rechner mit dem Sync koppeln …“ und diesen Code eingeben:": "On the new computer: Ctrl+Space → “Pair this computer with the sync …” and enter this code:",
	"Gilt 10 Minuten und für genau einen Versuch, beide Rechner im selben Netz. Esc bricht ab.":            "Valid for 10 minutes and exactly one try, both computers on the same network. Esc cancels.",
	"Koppeln: Code abgelaufen, bitte neu anfordern":                                                        "Pairing: code expired, please request a new one",
	"Koppeln: falscher Code, die Einladung ist jetzt zu (bitte neu anfordern)":                             "Pairing: wrong code, the invitation is now closed (please request a new one)",
	"Koppeln: ":        "Pairing: ",
	"Der neue Rechner": "The new computer",
	"„%s“ hat die Sync-Einstellungen bekommen und gleicht nach dem Speichern mit ab": "“%s” received the sync settings and joins the sync once saved",
	"Diesen Rechner mit dem Sync koppeln":                                            "Pair this computer with the sync",
	"Am Rechner mit Sync: Strg+Leertaste → „Neuen Rechner koppeln (Code zeigen) …“. Den Code hier eingeben, z. B. 42-taube-kompass-ofen.": "On the computer with sync: Ctrl+Space → “Pair a new computer (show code) …”. Enter the code here, e.g. 42-taube-kompass-ofen.",
	"Koppeln":                             "Pairing",
	"Suche den Rechner im lokalen Netz …": "Looking for the computer on the local network …",
	"Sync-Einstellungen von „%s“ übernommen: Ort prüfen, dann Strg+S": "Sync settings taken from “%s”: check the location, then Ctrl+S",
	"Neuen Rechner koppeln (Code zeigen) …":                           "Pair a new computer (show code) …",
	"Diesen Rechner mit dem Sync koppeln …":                           "Pair this computer with the sync …",
	"Code": "Code",
	"Code passt nicht (vertippt, abgelaufen oder schon benutzt?)":                            "Code does not match (typo, expired or already used?)",
	"Code: Zahl und drei Wörter, z. B. 42-taube-kompass-ofen":                                "Code: a number and three words, e.g. 42-taube-kompass-ofen",
	"Code: beginnt mit einer Zahl":                                                           "Code: starts with a number",
	"Code: „%s“ ist kein Codewort":                                                           "Code: “%s” is not a code word",
	"Koppeln: UDP-Port 47832 ist belegt (läuft das Koppeln schon in einem anderen Fenster?)": "Pairing: UDP port 47832 is in use (is pairing already running in another window?)",
	"Kein Rechner im lokalen Netz bietet diesen Code an (gleiches Netz? Code noch offen?)":   "No computer on the local network offers this code (same network? code still open?)",
	"Der andere Rechner hat keinen Sync eingerichtet":                                        "The other computer has no sync set up",
}
