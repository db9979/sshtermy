package i18n

// Deimelis, das Rollenspiel (internal/rpg, internal/ui/rpg.go).
func init() {
	for de, e := range map[string]string{
		" setzt fort":                                           " resumes",
		"Deimelis geparkt · ":                                   "Deimelis parked · ",
		"Deimelis geschlossen":                                  "Deimelis closed",
		"Deimelis ist da · ":                                    "Deimelis is back · ",
		" öffnet":                                               " opens",
		"Deimelis ausgeblendet":                                 "Deimelis hidden",
		"Deimelis fortsetzen":                                   "Resume Deimelis",
		"Deimelis: Rollenspiel öffnen":                          "Deimelis: open the role-playing game",
		"Deimelis (Rollenspiel) anzeigen":                       "Show Deimelis (role-playing game)",
		"Deimelis (Rollenspiel) öffnen / fortsetzen":            "Open / resume Deimelis (role-playing game)",
		"Deimelis ist schon offen":                              "Deimelis is already open",
		"Deimelis nicht gespeichert: ":                          "Deimelis not saved: ",
		"Deimelis öffnen oder fortsetzen":                       "open or resume Deimelis",
		"Deimelis: ":                                            "Deimelis: ",
		"Deimelis ist in einem anderen sshTermy-Fenster offen.": "Deimelis is open in another sshTermy window.",
		"Deimelis läuft in einem anderen sshTermy-Fenster. Hier übernehmen? Das andere Fenster parkt das Spiel dann beim nächsten Zug.": "Deimelis is running in another sshTermy window. Take it over here? The other window then parks the game on its next move.",
		"Deimelis wurde in einem anderen Fenster übernommen und hier geparkt.":                                                          "Deimelis was taken over in another window and parked here.",
		"Der Spielstand ist beschädigt und lässt sich nicht laden.":                                                                     "The save is damaged and cannot be loaded.",
		"Der Spielstand stammt von einer neueren sshTermy-Version. Bitte zuerst aktualisieren.":                                         "The save comes from a newer sshTermy version. Please update first.",
		"das Rollenspiel Deimelis nach dem Entsperren gleich öffnen":                                                                    "open the role-playing game Deimelis right after unlocking",
		"Fenster zu klein für Deimelis":                                                                                                 "window too small for Deimelis",
		"Die Welt erwacht. Irgendwo hier beginnt eine Geschichte.":                                                                      "The world wakes. Somewhere here a story begins.",
		"Gespeichert wird nach jedem Zug. Die Prüfsumme bemerkt Bearbeiten der Datei, ist aber kein Kopierschutz.":                      "The game saves after every move. The checksum notices edits to the file but is no copy protection.",
		"Hilfe · Deimelis":                    "Help · Deimelis",
		"eine Ebene zurück, nie ins Terminal": "one level back, never to the terminal",
		"gehen":                               "walk",
		"gehen (auch Pfeile, Ziffernblock)":   "walk (arrows and numpad too)",
		"im Protokoll blättern":               "scroll the log",
		"parken":                              "park",
		"parken: sofort zurück ins Terminal, alles gespeichert":   "park: straight back to the terminal, everything saved",
		"zweimal schnell: Spiel schließen und Speicher freigeben": "twice quickly: close the game and free its memory",
		"◉ Normal":      "◉ Normal",
		"◎ Nachsichtig": "◎ Lenient",
		"■ EISEN":       "■ IRON",
		"× entweiht":    "× desecrated",
	} {
		en[de] = e
	}
}
