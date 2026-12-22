package i18n

// Verschlüsselung härten (Dezember 2026): Passwortregeln (internal/pwcheck),
// Argon2id nachziehen, automatische Sperre, Kopplung, Teilen v3.
func init() {
	for k, v := range enCrypto {
		en[k] = v
	}
}

var enCrypto = map[string]string{
	"zu kurz: mindestens %d Zeichen (jetzt %d) · Tipp: drei, vier Wörter mit Leerzeichen": "too short: at least %d characters (now %d) · tip: three or four words with spaces",
	"steht in Listen geleakter Passwörter · bitte ein anderes wählen":                     "appears in lists of leaked passwords · please choose another one",
	"zu einfach (Wiederholung oder Folge wie „aaaa…“ oder „1234…“)":                       "too simple (repetition or sequence like “aaaa…” or “1234…”)",
	"Master-Passwort %w": "Master password %w",
	"Sync-Passwort %w":   "Sync password %w",
	"Sync-Passwort ":     "Sync password ",
	"Team-Passwort ":     "Team password ",
	"Dein Master-Passwort ist kürzer als %d Zeichen oder zu leicht zu erraten. Bitte ändern: Palette › „%s“.":   "Your master password is shorter than %d characters or too easy to guess. Please change it: palette › “%s”.",
	"Mindestens %d Zeichen, am besten mehrere Wörter, z. B. „Möwe Laterne Ostsee 17“.":                          "At least %d characters, ideally several words, e.g. “gull lantern baltic 17”.",
	"mindestens %d Zeichen, gern mehrere Wörter · leer lassen = Passwort bleibt":                                "at least %d characters, several words welcome · leave empty = keep the password",
	"neu, mind. %d Zeichen, gern mehrere Wörter · verschlüsselt alles Ende-zu-Ende · gleich auf allen Rechnern": "new, at least %d characters, several words welcome · encrypts everything end-to-end · the same on all computers",
	"Der andere Rechner hat eine ältere sshTermy-Version: bitte dort zuerst aktualisieren (F12)":                "The other computer runs an older sshTermy version: please update it first (F12)",
	"Gastgeber und Zuschauer haben verschiedene sshTermy-Versionen: bitte beide aktualisieren (F12)":            "Host and viewer run different sshTermy versions: please update both (F12)",
	"Rahmen nicht vom Gastgeber signiert":                        "Frame not signed by the host",
	"Rahmen wiederholt oder vertauscht":                          "Frame replayed or out of order",
	"Steuernachricht verändert oder vertauscht":                  "Control message altered or out of order",
	"update: quantensichere Signatur fehlt":                      "update: quantum-safe signature missing",
	"update: quantensichere Signatur ungültig, Update abgelehnt": "update: quantum-safe signature invalid, update rejected",
	"Vertraute Host-Keys nicht lesbar: ":                         "Trusted host keys not readable: ",
	"Als .cast exportiert (unverschlüsselt): ":                   "Exported as .cast (unencrypted): ",
	"Aufnahme verschlüsselt gespeichert (%s): %s · abspielen: Palette › Aufnahme abspielen, dort x = als .cast exportieren":                                                                                   "Recording saved encrypted (%s): %s · play: palette › Play recording, x there = export as .cast",
	"Verschlüsselte Aufnahmen und .cast-Dateien aus %s (Palette › Aufnahme starten nimmt einen Tab auf; im Player x = als .cast exportieren).":                                                                "Encrypted recordings and .cast files from %s (palette › Start recording records a tab; x in the player = export as .cast).",
	"Sync angehalten: die Sync-Datei ist älter als der hier zuletzt gesehene Stand (%d statt %d), vielleicht zurückgespielt. Wenn du sie selbst zurückgespielt hast: Sync-Assistent (y) öffnen und speichern": "Sync stopped: the sync file is older than the state last seen here (%d instead of %d), maybe rolled back. If you restored it yourself: open the sync assistant (y) and save",
}
