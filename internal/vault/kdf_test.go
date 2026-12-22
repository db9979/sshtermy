package vault

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// Produktionswerte: 256 MiB (32 Bit: 128 MiB), t=3, p=4.
func TestTargetKDF(t *testing.T) {
	p := targetKDF(false)
	want := uint32(256 * 1024)
	if strconv.IntSize == 32 {
		want = 128 * 1024
	}
	if p.MemoryKiB != want || p.Time != 3 || p.Threads != 4 || p.Alg != "argon2id" {
		t.Fatalf("%+v", p)
	}
	old := KDFParams{Alg: "argon2id", Time: 3, MemoryKiB: 64 * 1024, Threads: 4}
	if !old.weakerThan(p) || p.weakerThan(p) {
		t.Fatal("Vergleich falsch")
	}
	if !p.Stronger(old) || old.Stronger(p) || p.Stronger(p) {
		t.Fatal("Stronger falsch")
	}
	p.Salt = make([]byte, saltLen)
	if err := p.Check(); err != nil {
		t.Fatalf("Zielwerte bestehen Check nicht: %v", err)
	}
}

// Nach dem Entsperren mit Passwort wird ein alter Wrap nachgezogen; die
// Daten bleiben lesbar, das Passwort bleibt gleich.
func TestUpgradeKDF(t *testing.T) {
	v, p := freshVault(t, "correct horse battery")
	if err := v.Save(payload{"geheim"}); err != nil {
		t.Fatal(err)
	}
	if up, err := v.UpgradeKDF([]byte("correct horse battery")); up || err != nil {
		t.Fatalf("aktueller Wrap nachgezogen: %v %v", up, err)
	}
	keep := lightKDF
	defer func() { lightKDF = keep }()
	lightKDF.Time = 2 // ab jetzt gilt t=1 als veraltet

	v2, _ := Open(p)
	if err := v2.UnlockPassword([]byte("correct horse battery")); err != nil {
		t.Fatal(err)
	}
	var out payload
	if err := v2.Load(&out); err != nil {
		t.Fatal(err)
	}
	if !v2.KDFOutdated() {
		t.Fatal("alter Wrap nicht erkannt")
	}
	if _, err := v2.UpgradeKDF([]byte("falsch falsch falsch")); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("falsches Passwort: %v", err)
	}
	if up, err := v2.UpgradeKDF([]byte("correct horse battery")); !up || err != nil {
		t.Fatalf("%v %v", up, err)
	}
	if err := v2.Save(out); err != nil {
		t.Fatal(err)
	}
	v3, _ := Open(p)
	if v3.hdr.KDF.Time != 2 || v3.KDFOutdated() {
		t.Fatalf("nicht gespeichert: %+v", v3.hdr.KDF)
	}
	if err := v3.UnlockPassword([]byte("correct horse battery")); err != nil {
		t.Fatal(err)
	}
	if err := v3.Load(&out); err != nil || out.Secret != "geheim" {
		t.Fatalf("%v %+v", err, out)
	}
}

// Eine manipulierte Datei mit absurden KDF-Werten wird abgelehnt, bevor
// Argon2 Speicher anfordert.
func TestUnlockRejectsBadKDF(t *testing.T) {
	v, p := freshVault(t, "correct horse battery")
	_ = v.Save(payload{"x"})
	raw, _ := os.ReadFile(p)
	f := file{}
	if err := jsonUnmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	f.KDF.MemoryKiB = 64 * 1024 * 1024 // 64 GiB
	out, _ := jsonMarshal(f)
	bad := filepath.Join(t.TempDir(), "bad.vault")
	_ = os.WriteFile(bad, out, 0o600)
	v2, err := Open(bad)
	if err != nil {
		t.Fatal(err)
	}
	if err := v2.UnlockPassword([]byte("correct horse battery")); err == nil {
		t.Fatal("riesige KDF-Werte angenommen")
	}
	if err := v2.CheckPassword([]byte("correct horse battery")); err == nil {
		t.Fatal("CheckPassword: riesige KDF-Werte angenommen")
	}
}

func jsonUnmarshal(b []byte, v any) error { return json.Unmarshal(b, v) }
func jsonMarshal(v any) ([]byte, error)   { return json.Marshal(v) }
