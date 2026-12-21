package i18n

// Bedienung: Strg+G/F/T im Vollbild, Esc in Formularen fragt nach,
// ⏎ in Rückfragen, Schnellbefehle im Manager auf F9 (2026-12-21).
func init() {
	for k, v := range enBedienung1221 {
		en[k] = v
	}
}

var enBedienung1221 = map[string]string{
	"Änderungen verwerfen?": "Discard changes?",
	"Im Formular wurde etwas geändert. Ohne Speichern schließen?": "Something in the form was changed. Close without saving?",
	"j = ja, n = nein":               "y = yes, n = no",
	"getippter Satz wird zum Befehl": "typed sentence becomes a command",
	"Strg+G/F/T in vim, nano, less":  "Ctrl+G/F/T in vim, nano, less",
	"gehen ans Programm (Vollbild)":  "go to the program (full screen)",
	"Hinweis: %s nutzt auch die Shell (readline); in vim, nano, less geht die Taste ans Programm": "Note: the shell (readline) also uses %s; in vim, nano, less the key goes to the program",
}
