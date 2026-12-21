package syncx

import (
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/domain"
)

func secretData(now time.Time, keychainOn, embedOn bool) *domain.Data {
	d := domain.NewData()
	d.Settings.SyncKeychain, d.Settings.EmbedKeys = keychainOn, embedOn
	d.SettingsUpdatedAt = now
	d.Connections = []domain.Connection{{ID: "c1", Alias: "web", Host: "h", Username: "u", Auth: domain.AuthKeyFile,
		KeyPath: "~/.ssh/id", KeyPEM: "PEM", KeyAuto: true, Keychain: true, UpdatedAt: now}}
	return d
}

// Schlüsselbund im Sync: nur mit Schalter, je Konto das neuere, nur für
// Verbindungen, die es noch gibt.
func TestSecretsOnlyWithSwitch(t *testing.T) {
	now := time.Now().UTC()
	a := secretData(now, true, true)
	a.Secrets = []domain.SyncSecret{{Account: "c1/password", Value: "neu", At: now}, {Account: "weg/password", Value: "x", At: now}}
	b := secretData(now.Add(-time.Hour), true, true)
	b.Secrets = []domain.SyncSecret{{Account: "c1/password", Value: "alt", At: now.Add(-time.Hour)}}
	m := Merge(FromData(a, nil), FromData(b, nil), now)
	if len(m.Secrets) != 1 || m.Secrets[0].Value != "neu" {
		t.Fatalf("%+v", m.Secrets)
	}
	m.ApplyTo(b)
	if len(b.Secrets) != 1 || b.Secrets[0].Value != "neu" {
		t.Fatalf("%+v", b.Secrets)
	}
	if b.Connections[0].KeyPEM != "PEM" {
		t.Fatal("eingebetteter Key fehlt trotz Schalter")
	}

	// Ein Rechner schaltet beides ab (neuer): überall weg, Pfad bleibt.
	off := secretData(now.Add(time.Minute), false, false)
	off.Connections[0].UpdatedAt = now
	if p := FromData(off, nil); p.Secrets != nil || p.Connections[0].KeyPEM != "" {
		t.Fatal("ausgeschaltet geht trotzdem mit")
	}
	m = Merge(FromData(b, nil), FromData(off, nil), now.Add(time.Minute))
	if m.Secrets != nil {
		t.Fatalf("%+v", m.Secrets)
	}
	c := m.Connections[0]
	if c.KeyPEM != "" || c.KeyAuto || c.KeyPath != "~/.ssh/id" {
		t.Fatalf("%+v", c)
	}
	m.ApplyTo(b)
	if b.Secrets != nil {
		t.Fatal("lokale Kopie bleibt")
	}
}

// Ein von Hand eingebetteter Key (ohne KeyAuto) bleibt auch ohne Schalter.
func TestManualKeyStays(t *testing.T) {
	now := time.Now().UTC()
	d := secretData(now, false, false)
	d.Connections[0].KeyAuto, d.Connections[0].KeyPath = false, ""
	m := Merge(FromData(d, nil), FromData(domain.NewData(), nil), now)
	if m.Connections[0].KeyPEM != "PEM" {
		t.Fatal("eigener Key verloren")
	}
}
