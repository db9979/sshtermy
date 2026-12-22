package syncx

import (
	"testing"

	"github.com/db9979/sshtermy/internal/vault"
)

// Ein Rechner schreibt einen stärkeren Passwort-Wrap, die anderen
// übernehmen ihn aus der Datei; nie zurück zu schwächeren Werten.
func TestAdoptStrongerWrap(t *testing.T) {
	k1, err := NewKey([]byte("sync-passwort-lang-genug"))
	if err != nil {
		t.Fatal(err)
	}
	strong := *k1
	kdf := k1.KDF
	kdf.Time++
	kek := kdf.Derive([]byte("sync-passwort-lang-genug"))
	n, ct, err := vault.SealGCM(kek, k1.DEK, []byte(aadWrap))
	if err != nil {
		t.Fatal(err)
	}
	strong.KDF, strong.Wrap = kdf, wrap{n, ct}
	raw, err := Encode(&strong, &Payload{})
	if err != nil {
		t.Fatal(err)
	}
	weakRaw, _ := Encode(k1, &Payload{})

	k := *k1
	if Adopt(&k, weakRaw) {
		t.Fatal("gleich starken Wrap übernommen")
	}
	if !Adopt(&k, raw) || k.KDF.Time != kdf.Time {
		t.Fatalf("stärkeren Wrap nicht übernommen: %+v", k.KDF)
	}
	if Adopt(&k, weakRaw) || k.KDF.Time != kdf.Time {
		t.Fatal("zurück zu schwächeren Werten")
	}
	// Mit dem übernommenen Wrap öffnet das Passwort die Datei weiterhin.
	if _, err := UnlockKey(raw, []byte("sync-passwort-lang-genug")); err != nil {
		t.Fatal(err)
	}
	// Fremder Schlüssel: nichts übernehmen.
	other, _ := NewKey([]byte("anderes-sync-passwort-lang"))
	if Adopt(other, raw) {
		t.Fatal("Wrap eines fremden Schlüssels übernommen")
	}
}

func TestNewKeyPasswordRules(t *testing.T) {
	for _, pw := range []string{"kurz", "elf-zeichen-", "passwordpasswordpassword"} {
		if _, err := NewKey([]byte(pw)); err == nil {
			t.Errorf("%q angenommen", pw)
		}
	}
}
