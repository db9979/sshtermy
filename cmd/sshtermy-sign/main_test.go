package main

import (
	"crypto/ed25519"
	"crypto/mldsa"
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/db9979/sshtermy/internal/update"
)

func TestParseKeyTolerant(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	h := hex.EncodeToString(priv)
	for name, in := range map[string]string{
		"plain":    h,
		"newline":  h + "\n",
		"wrapped":  h[:70] + "\n" + h[70:],
		"quoted":   `"` + h + `"`,
		"heading":  "UPDATE_SIGNING_KEY (Repository-Secret, geheim halten!):\n" + h,
		"both":     "UPDATE_PUBKEY (Repository-Variable, öffentlich):\n" + hex.EncodeToString(pub) + "\n\nUPDATE_SIGNING_KEY (Repository-Secret, geheim halten!):\n" + h,
		"0xprefix": "0x" + h,
	} {
		k, err := parseKey(in)
		if err != nil || !k.Equal(priv) {
			t.Errorf("%s: %v", name, err)
		}
	}
	_, err := parseKey(hex.EncodeToString(pub))
	if err == nil || !strings.Contains(err.Error(), "öffentliche") {
		t.Errorf("Public Key im Secret: %v", err)
	}
	_, err = parseKey(h[:100])
	if err == nil || strings.Contains(err.Error(), h[:20]) || !strings.Contains(err.Error(), "100") {
		t.Errorf("zu kurz: %v", err)
	}
	if _, err := parseKey(""); err == nil {
		t.Error("leer")
	}
}

// TestSignPQRoundTrip: die ML-DSA-Signatur des Werkzeugs besteht die Prüfung
// der App, und ein verändertes checksums.txt fällt durch.
func TestSignPQRoundTrip(t *testing.T) {
	seed := make([]byte, mldsa.PrivateKeySize)
	rand.Read(seed)
	k, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), seed)
	if err != nil {
		t.Fatal(err)
	}
	pub := hex.EncodeToString(k.PublicKey().Bytes())
	t.Setenv("UPDATE_PQ_SIGNING_KEY", "UPDATE_PQ_SIGNING_KEY (Repository-Secret):\n"+hex.EncodeToString(seed)+"\n")
	t.Setenv("UPDATE_PQ_PUBKEY", pub)
	path := filepath.Join(t.TempDir(), "checksums.txt")
	data := []byte("# sshtermy v1.2.3\nabc  sshtermy_linux_amd64\n")
	if err := signPQ(path, data); err != nil {
		t.Fatal(err)
	}
	sig, err := os.ReadFile(path + ".mldsa")
	if err != nil {
		t.Fatal(err)
	}
	if err := update.VerifyPQSignature(data, sig, pub); err != nil {
		t.Fatalf("gültige Signatur abgelehnt: %v", err)
	}
	if update.VerifyPQSignature(append(data, 'x'), sig, pub) == nil {
		t.Fatal("veränderte Prüfsummen angenommen")
	}

	// Falscher Schlüssel zum eingetragenen Public Key → Abbruch.
	t.Setenv("UPDATE_PQ_SIGNING_KEY", strings.Repeat("ab", 32))
	if err := signPQ(path, data); err == nil {
		t.Fatal("Schlüssel passt nicht zum Public Key, trotzdem signiert")
	}
	// Nur Public Key ohne Secret → Fehler; beides leer → nichts zu tun.
	t.Setenv("UPDATE_PQ_SIGNING_KEY", "")
	if err := signPQ(path, data); err == nil {
		t.Fatal("UPDATE_PQ_PUBKEY ohne Secret nicht erkannt")
	}
	t.Setenv("UPDATE_PQ_PUBKEY", "")
	if err := signPQ(path, data); err != nil {
		t.Fatal(err)
	}
}
