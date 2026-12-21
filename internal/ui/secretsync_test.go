package ui

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/crypto/ssh"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/sshx"
)

// Schlüsselbund im Sync: eigene Änderung geht hinein, fremde kommt in den
// Schlüsselbund, ohne als eigene Änderung zurückzulaufen.
func TestKeychainSecretsRoundTrip(t *testing.T) {
	a, mem := newKeyTestApp(t)
	c, err := a.st.UpsertConnection(domain.Connection{Alias: "web", Host: "h", Username: "u", Port: 22, Auth: domain.AuthPassword, Keychain: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := sshx.SetKeychainSecret(c, sshx.SecretPassword, "eins"); err != nil {
		t.Fatal(err)
	}
	a.claimSecrets()
	if len(a.st.Secrets()) != 0 {
		t.Fatal("Schalter aus, trotzdem im Sync")
	}
	a.toggleSyncKeychain()
	a.claimSecrets()
	xs := a.st.Secrets()
	if len(xs) != 1 || xs[0].Value != "eins" || xs[0].ConnID() != c.ID {
		t.Fatalf("%+v", xs)
	}
	at := xs[0].At

	// unverändert: keine neue Zeit
	a.claimSecrets()
	if a.st.Secrets()[0].At != at {
		t.Fatal("unveränderter Eintrag neu gestempelt")
	}

	// vom anderen Rechner kommt „zwei“: landet im Schlüsselbund
	_, _ = a.st.PutSecrets([]domain.SyncSecret{{Account: xs[0].Account, Value: "zwei", At: at.Add(1)}})
	a.applySecrets()
	if v, _ := mem.Get(xs[0].Account); v != "zwei" {
		t.Fatalf("Schlüsselbund: %q", v)
	}
	a.claimSecrets()
	if x := a.st.Secrets()[0]; x.Value != "zwei" || !x.At.Equal(at.Add(1)) {
		t.Fatalf("fremder Wert lief als eigener zurück: %+v", x)
	}

	a.toggleSyncKeychain()
	if len(a.st.Secrets()) != 0 {
		t.Fatal("aus: Kopie bleibt")
	}
	if v, _ := mem.Get(xs[0].Account); v != "zwei" {
		t.Fatal("aus darf den Schlüsselbund nicht leeren")
	}
}

// Schlüsseldateien mitnehmen: lesbare Datei wird eingebettet, Pfad bleibt.
func TestEmbedKeysClaim(t *testing.T) {
	a, _ := newKeyTestApp(t)
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	blk, err := ssh.MarshalPrivateKey(priv, "")
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "id_test")
	if err := os.WriteFile(p, pem.EncodeToMemory(blk), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := a.st.UpsertConnection(domain.Connection{Alias: "web", Host: "h", Username: "u", Port: 22, Auth: domain.AuthKeyFile, KeyPath: p})
	if err != nil {
		t.Fatal(err)
	}
	a.claimSecrets()
	if got, _ := a.st.Connection(c.ID); got.KeyPEM.IsSet() {
		t.Fatal("ohne Schalter eingebettet")
	}
	a.toggleEmbedKeys()
	a.claimSecrets()
	got, _ := a.st.Connection(c.ID)
	if !got.KeyPEM.IsSet() || !got.KeyAuto || got.KeyPath == "" {
		t.Fatalf("%+v", got)
	}
	// anderer Pfad: eingebetteter Key passt nicht mehr
	got.KeyPath = p + "-neu"
	got2, err := a.st.UpsertConnection(got)
	if err != nil {
		t.Fatal(err)
	}
	if got2.KeyPEM.IsSet() || got2.KeyAuto {
		t.Fatalf("alter Key bleibt nach Pfadwechsel: %+v", got2)
	}
}
