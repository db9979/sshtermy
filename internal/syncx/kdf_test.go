package syncx

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/domain"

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

// TestRollbackDetected: ein zurückgelegter älterer Stand der Sync-Datei
// wird erkannt, ein neu angelegter (fehlender) nicht.
func TestRollbackDetected(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	b := Folder{dir}
	file := filepath.Join(dir, FileName)
	k, err := NewKey([]byte("sync-passwort-lang-genug"))
	if err != nil {
		t.Fatal(err)
	}
	local := &Payload{Connections: []domain.Connection{{ID: "c1", Alias: "a", UpdatedAt: time.Now()}}}
	_, st1, err := RunSince(ctx, b, k, local, "pc1", 0)
	if err != nil || st1.Gen != 1 {
		t.Fatalf("erster Abgleich: gen %d, %v", st1.Gen, err)
	}
	old, _ := os.ReadFile(file)
	local.Connections[0].UpdatedAt = time.Now().Add(time.Second)
	local.Connections[0].Alias = "b"
	_, st2, err := RunSince(ctx, b, k, local, "pc1", st1.Gen)
	if err != nil || st2.Gen != 2 {
		t.Fatalf("zweiter Abgleich: gen %d, %v", st2.Gen, err)
	}
	os.WriteFile(file, old, 0o600) // Angreifer legt den alten Stand zurück
	_, _, err = RunSince(ctx, b, k, local, "pc1", st2.Gen)
	var rb *RollbackError
	if !errors.Is(err, ErrRollback) || !errors.As(err, &rb) || rb.Have != 1 || rb.Seen != 2 {
		t.Fatalf("Rollback nicht erkannt: %v", err)
	}
	// Datei weg (neu angelegt): kein Rollback, Zähler läuft weiter
	os.Remove(file)
	_, st3, err := RunSince(ctx, b, k, local, "pc1", st2.Gen)
	if err != nil || st3.Gen != 3 {
		t.Fatalf("neu angelegt: gen %d, %v", st3.Gen, err)
	}
	// unveränderter Abgleich ohne Schreiben meldet den Stand der Datei
	_, st4, err := RunSince(ctx, b, k, local, "pc1", st3.Gen)
	if err != nil || st4.Uploaded || st4.Gen != 3 {
		t.Fatalf("ohne Änderung: %+v, %v", st4, err)
	}
}
