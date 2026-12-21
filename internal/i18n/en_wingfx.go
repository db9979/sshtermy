package i18n

// Echte Grafik im eigenen Fenster (eigene Datei gegen Konflikte in en.go).
func init() {
	for de, e := range map[string]string{
		"Fenster: echte Grafik (runde Rahmen, glatte Kurven)": "Window: real graphics (round frames, smooth curves)",
		"Fenster: Menüschrift Inter (proportional)":           "Window: menu font Inter (proportional)",
		"Fenster: Bildsymbole, Terminal: [+]":                 "window: icons, terminal: [+]",
		"Menüs in Inter":                                      "Menus in Inter",
		"Menüs in Festbreitenschrift":                         "Menus in a monospaced font",
		"Nur im eigenen Fenster: Menüs, Leisten und Panels in Inter. Befehle, Pfade, Adressen und die Ausgabe vom Server bleiben in Festbreitenschrift.": "Only in sshTermy's own window: menus, bars and panels in Inter. Commands, paths, addresses and server output stay monospaced.",
		"Echte Grafik im Fenster an":                "Real graphics in the window on",
		"Echte Grafik aus: Zeichen wie im Terminal": "Real graphics off: characters like in the terminal",
		"Nur im eigenen Fenster: Rahmen rund mit Schatten, Kurven als glatte Fläche, Balken abgerundet. Aus: Zeichen wie im Terminal.": "Only in sshTermy's own window: round frames with shadows, curves as smooth areas, rounded bars. Off: characters like in the terminal.",
	} {
		en[de] = e
	}
}
