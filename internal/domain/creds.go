package domain

// Anmeldung pro Ordner
//
// Ein Ordner kann Benutzer und Anmeldung für alle Verbindungen darin (auch in
// Unterordnern) vorgeben. Eine Verbindung nimmt sie, soweit sie selbst nichts
// festlegt: ein leerer Benutzer nimmt den des Ordners, und die Anmeldung des
// Ordners gilt, wenn die Verbindung „folder“ gewählt hat oder bei Passwort,
// Schlüsseldatei bzw. automatisch nichts Eigenes gespeichert ist (kein
// Passwort, keine Schlüsseldatei, kein Schlüsselbund, kein Passwortmanager).
// Agent und Kerberos sind eine eigene Festlegung und bleiben.
//
// Gespeichert bleibt die Verbindung, wie sie ist: Die Ordner-Werte kommen erst
// beim Verbinden dazu (Store.WithFolderCreds), so wirkt eine Änderung am
// Ordner sofort auf alle.

// Creds: Anmeldedaten eines Ordners. Auth leer = keine Anmeldung vorgegeben
// (nur der Benutzer, falls gesetzt).
type Creds struct {
	Username      string     `json:"username,omitempty"`
	Auth          AuthMethod `json:"auth,omitempty"` // password, keyfile oder agent
	Password      Secret     `json:"password,omitempty"`
	KeyPath       string     `json:"key_path,omitempty"`
	KeyPassphrase Secret     `json:"key_passphrase,omitempty"`
	PassSource    string     `json:"pass_source,omitempty"` // wie Connection.PassSource
}

// IsZero: nichts vorgegeben.
func (c Creds) IsZero() bool { return c.Username == "" && c.Auth == "" }

// Merge: c ergänzt um das, was c selbst nicht hat (parent = Ordner darüber).
// Benutzer und Anmeldung erben getrennt.
func (c Creds) Merge(parent Creds) Creds {
	if c.Username == "" {
		c.Username = parent.Username
	}
	if c.Auth == "" {
		u := c.Username
		c = parent
		c.Username = u
	}
	return c
}

// OwnAuth: Die Verbindung legt ihre Anmeldung selbst fest.
func (c Connection) OwnAuth() bool {
	if c.Keychain || c.PassSource != "" || c.Password.IsSet() {
		return true
	}
	if c.Protocol.Raw() {
		return false
	}
	switch c.Auth {
	case AuthAgent, AuthKerberos:
		return true
	case AuthKeyFile:
		return c.KeyPath != "" || c.KeyPEM.IsSet()
	}
	return false
}

// WithCreds: die Verbindung, wie sie mit der Anmeldung ihres Ordners
// verbindet (fc = Store.FolderCreds). Lokale Shells bleiben unberührt.
func (c Connection) WithCreds(fc Creds) Connection {
	if c.Protocol == ProtoLocal || c.Protocol == ProtoWatch {
		return c
	}
	if c.Username == "" {
		c.Username = fc.Username
	}
	if !c.OwnAuth() && fc.Auth != "" {
		if c.Protocol.Raw() {
			// Telnet, Konsole, WinRM: nur Benutzer und Passwort
			if fc.Auth == AuthPassword {
				c.Password, c.PassSource = fc.Password, fc.PassSource
			}
		} else {
			c.Auth = fc.Auth
			c.Password, c.PassSource = fc.Password, fc.PassSource
			c.KeyPath, c.KeyPassphrase, c.KeyPEM = fc.KeyPath, fc.KeyPassphrase, ""
			if fc.Auth != AuthKeyFile {
				c.KeyPath, c.KeyPassphrase = "", ""
			}
			if fc.Auth != AuthPassword {
				c.Password, c.PassSource = "", ""
			}
		}
	}
	if c.Auth == AuthFolder {
		c.Auth = AuthAuto // kein Ordner gibt eine Anmeldung vor
	}
	return c
}
