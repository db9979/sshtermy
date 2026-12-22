package domain

import "testing"

func TestWithCreds(t *testing.T) {
	pw := Creds{Username: "admin", Auth: AuthPassword, Password: "geheim"}
	key := Creds{Username: "ops", Auth: AuthKeyFile, KeyPath: "~/.ssh/ordner", KeyPassphrase: "pp"}

	// nichts Eigenes: alles aus dem Ordner
	c := Connection{Host: "h", Auth: AuthFolder}.WithCreds(pw)
	if c.Username != "admin" || c.Auth != AuthPassword || c.Password != "geheim" {
		t.Fatalf("folder: %+v", c)
	}
	// Passwort-Verfahren ohne gespeichertes Passwort zählt als „nicht definiert“
	c = Connection{Host: "h", Username: "root", Auth: AuthPassword}.WithCreds(key)
	if c.Username != "root" || c.Auth != AuthKeyFile || c.KeyPath != "~/.ssh/ordner" || c.KeyPassphrase != "pp" {
		t.Fatalf("leer: %+v", c)
	}
	// eigenes Passwort, Agent, Schlüsselbund und eigene Datei bleiben
	for _, own := range []Connection{
		{Auth: AuthPassword, Password: "x"},
		{Auth: AuthAgent},
		{Auth: AuthKerberos},
		{Auth: AuthPassword, Keychain: true},
		{Auth: AuthPassword, PassSource: "bw:x"},
		{Auth: AuthKeyFile, KeyPath: "~/.ssh/eigen"},
		{Auth: AuthKeyFile, KeyPEM: "pem"},
	} {
		got := own.WithCreds(pw)
		if got.Auth != own.Auth || got.Password != own.Password || got.Username != "admin" {
			t.Errorf("eigene Anmeldung überschrieben: %+v → %+v", own, got)
		}
	}
	// ohne Ordner-Anmeldung wird „folder“ zu automatisch
	if c := (Connection{Auth: AuthFolder}).WithCreds(Creds{}); c.Auth != AuthAuto {
		t.Fatalf("ohne Ordner: %s", c.Auth)
	}
	// Telnet/WinRM: nur Benutzer und Passwort
	c = Connection{Protocol: ProtoTelnet, Auth: AuthPassword}.WithCreds(pw)
	if c.Username != "admin" || c.Password != "geheim" {
		t.Fatalf("telnet: %+v", c)
	}
	c = Connection{Protocol: ProtoWinRM, Auth: AuthPassword}.WithCreds(key)
	if c.Username != "ops" || c.Password.IsSet() || c.KeyPath != "" {
		t.Fatalf("winrm mit Key-Ordner: %+v", c)
	}
	// lokale Shell nie
	if c := (Connection{Protocol: ProtoLocal}).WithCreds(pw); c.Username != "" {
		t.Fatalf("lokal: %+v", c)
	}
}

func TestCredsMerge(t *testing.T) {
	inner := Creds{Username: "web"}
	outer := Creds{Username: "admin", Auth: AuthPassword, Password: "p"}
	m := inner.Merge(outer)
	if m.Username != "web" || m.Auth != AuthPassword || m.Password != "p" {
		t.Fatalf("%+v", m)
	}
	m = Creds{Auth: AuthAgent}.Merge(outer)
	if m.Username != "admin" || m.Auth != AuthAgent || m.Password.IsSet() {
		t.Fatalf("%+v", m)
	}
}
