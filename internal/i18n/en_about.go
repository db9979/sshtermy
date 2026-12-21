package i18n

// Dialog „Über sshTermy“ (eigene Datei gegen Konflikte in en.go).
func init() {
	for de, e := range map[string]string{
		"MIT-Lizenz": "MIT license",
		"Build":      "Build",
		"Host-Key-Prüfung beim ersten Verbinden (TOFU)":          "host key check on first connect (TOFU)",
		"ohne Werkzeuge: jeder Befehl braucht deine Bestätigung": "no tools: every command needs your confirmation",
		"Gefällt dir sshTermy? ":                                 "Enjoying sshTermy? ",
		"Updates suchen":                                         "check updates",
		"Neues":                                                  "what's new",
		"♥ Kaffee":                                               "♥ coffee",
	} {
		en[de] = e
	}
}
