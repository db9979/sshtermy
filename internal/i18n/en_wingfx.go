package i18n

// Echte Grafik im eigenen Fenster (eigene Datei gegen Konflikte in en.go).
func init() {
	for de, e := range map[string]string{
		"Fenster: echte Grafik (runde Rahmen, glatte Kurven)": "Window: real graphics (round frames, smooth curves)",
		"Echte Grafik im Fenster an":                          "Real graphics in the window on",
		"Echte Grafik aus: Zeichen wie im Terminal":           "Real graphics off: characters like in the terminal",
		"Nur im eigenen Fenster: Rahmen rund mit Schatten, Kurven als glatte Fläche, Balken abgerundet. Aus: Zeichen wie im Terminal.": "Only in sshTermy's own window: round frames with shadows, curves as smooth areas, rounded bars. Off: characters like in the terminal.",
	} {
		en[de] = e
	}
}
