package i18n

// Anmeldung pro Ordner (ui/mgrtree.go, domain/creds.go). Eigene Datei, damit
// parallele Änderungen an en.go nicht kollidieren.
func init() {
	for k, v := range enFolderCreds {
		en[k] = v
	}
}

var enFolderCreds = map[string]string{
	"Anmeldung für alle darin": "Login for everything inside",
	"Keyfile fehlt":            "Key file missing",
	"agent = ssh-agent / Windows OpenSSH-Agent (empfohlen) · kerberos = Ticket der Firmen-Domäne (Windows-Anmeldung oder kinit) · folder = Anmeldung des Ordners": "agent = ssh-agent / Windows OpenSSH agent (recommended) · kerberos = company domain ticket (Windows login or kinit) · folder = the folder's login",
	"aus Ordner %s":                         "from folder %s",
	"automatisch (Agent, ~/.ssh, Passwort)": "automatic (agent, ~/.ssh, password)",
	"gilt für Verbindungen, die „folder“ gewählt oder selbst kein Passwort, keine Schlüsseldatei und keinen Schlüsselbund haben · keine = wie der Ordner darüber": "applies to connections set to “folder” or without their own password, key file or keychain entry · none = same as the folder above",
	"gilt für jede Verbindung hier und in Unterordnern, die selbst keinen Benutzer hat":                                                                           "applies to every connection here and in subfolders that has no user of its own",
	"leer = aus dem Ordner: ": "empty = from the folder: ",
	"leer = keiner":           "empty = none",
	"leer = wie darüber: ":    "empty = same as above: ",
}
