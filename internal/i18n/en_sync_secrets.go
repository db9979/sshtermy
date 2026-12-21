package i18n

// Englische Texte: Geheimnisse im Sync nur auf Wunsch (ui/secretsync.go),
// eigener Key je Rechner (ui/sshkey.go, ui/keyfix.go).
func init() {
	for k, v := range enSyncSecrets {
		en[k] = v
	}
}

var enSyncSecrets = map[string]string{
	"%d Schlüsseldateien gehen jetzt verschlüsselt mit dem Sync mit":                             "%d key files now travel encrypted with the sync",
	"%d Passwörter aus dem Sync %s abgelegt":                                                     "%d passwords from the sync stored %s",
	"Schlüsseldateien gehen ab dem nächsten Sync verschlüsselt mit (alle Rechner)":               "Key files travel encrypted from the next sync on (all computers)",
	"Schlüsseldateien gehen nicht mehr mit · mitgenommene Keys fallen beim nächsten Sync heraus": "Key files no longer travel · keys taken along drop out at the next sync",
	"Passwörter %s gehen ab dem nächsten Sync verschlüsselt mit (alle Rechner)":                  "Passwords %s travel encrypted from the next sync on (all computers)",
	"Schlüsselbund geht nicht mehr mit · Einträge in den Schlüsselbunden der Rechner bleiben":    "Keychain no longer travels · entries in each computer's keychain stay",
	"Schlüsseldateien": "Key files",
	"SSH-Keys verschlüsselt mitnehmen, dann braucht kein Rechner die Datei (gilt für alle Rechner, Standard aus)": "take SSH keys along encrypted, then no computer needs the file (applies to all computers, off by default)",
	"Passwörter %s verschlüsselt mitnehmen (gilt für alle Rechner, Standard aus)":                                 "take passwords %s along encrypted (applies to all computers, off by default)",
	"Sync: Schlüsseldateien mitnehmen":                 "Sync: take key files along",
	"Sync: Passwörter aus dem Schlüsselbund mitnehmen": "Sync: take keychain passwords along",
	" (geht eingebettet mit dem Sync mit)":             " (travels embedded with the sync)",
	"neuen Key für diesen Rechner":                     "new key for this computer",
	"eigener Key nur hier (andere Rechner behalten ihren) · ohne Passphrase; fehlt der Key hier, fragt sshTermy das Server-Passwort": "own key only here (other computers keep theirs) · without passphrase; if the key is missing here, sshTermy asks for the server password",
	"Ein Key nur für diesen Rechner geht nur ohne Passphrase (die Passphrase der Verbindung gilt auf allen Rechnern)":                "A key for this computer only works without a passphrase (the connection's passphrase applies on all computers)",
	"Probe-Anmeldung mit dem Key klappt: dieser Rechner nutzt ihn ab jetzt, die anderen behalten ihren":                              "Test login with the key works: this computer uses it from now on, the others keep theirs",
}
