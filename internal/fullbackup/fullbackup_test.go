package fullbackup

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestRoundTripAndSwap(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "alt", "sshtermy")
	write(t, filepath.Join(src, "store.vault"), "VAULT")
	write(t, filepath.Join(src, "logs", "a.log.enc"), strings.Repeat("x", 3<<20)) // mehrere Blöcke
	write(t, filepath.Join(src, "known_hosts"), "h ssh-ed25519 AAAA")
	write(t, filepath.Join(src, "crash", "c.txt"), "nicht mitnehmen")
	write(t, filepath.Join(src, "debug.log"), "nicht mitnehmen")
	write(t, filepath.Join(src, "rpg", "deimelis.json"), "SPIEL-ALT") // Deimelis: nie zurückholen

	var buf bytes.Buffer
	m, err := Create(src, []byte("pw"), "1.0.1", &buf)
	if err != nil || m.Files != 3 {
		t.Fatalf("Create: %+v %v", m, err)
	}
	if bytes.Contains(buf.Bytes(), []byte("VAULT")) || bytes.Contains(buf.Bytes(), []byte("ssh-ed25519")) {
		t.Fatal("Inhalt unverschlüsselt")
	}
	file := filepath.Join(root, "s"+Ext)
	write(t, file, buf.String())

	dst := filepath.Join(root, "neu", "sshtermy")
	write(t, filepath.Join(dst, "store.vault"), "ALT")
	write(t, filepath.Join(dst, "rpg", "deimelis.json"), "SPIEL-JETZT")
	if _, _, err := Prepare(dst, file, []byte("falsch"), nil); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("falsches Passwort: %v", err)
	}
	checked := ""
	stage, m2, err := Prepare(dst, file, []byte("pw"), func(vp string) error { checked = vp; return nil })
	if err != nil || m2.Version != "1.0.1" || checked == "" {
		t.Fatalf("Prepare: %v %+v", err, m2)
	}
	if err := MarkPending(dst, stage); err != nil {
		t.Fatal(err)
	}
	old, err := ApplyPending(dst)
	if err != nil || old == "" {
		t.Fatalf("Apply: %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(dst, "store.vault")); string(b) != "VAULT" {
		t.Fatalf("Store nicht getauscht: %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(old, "store.vault")); string(b) != "ALT" {
		t.Fatal("alter Stand weg")
	}
	if _, err := os.Stat(filepath.Join(dst, "crash")); !os.IsNotExist(err) {
		t.Fatal("crash mitgenommen")
	}
	if st, err := os.Stat(filepath.Join(dst, "logs", "a.log.enc")); err != nil || st.Size() != 3<<20 {
		t.Fatal("Protokoll fehlt", err)
	}
	if b, _ := os.ReadFile(filepath.Join(dst, "rpg", "deimelis.json")); string(b) != "SPIEL-JETZT" {
		t.Fatalf("Spielstand zurückgeholt oder verloren: %q", b)
	}
	if o, err := ApplyPending(dst); o != "" || err != nil {
		t.Fatal("zweites Apply")
	}
}

func TestTamperAndTruncate(t *testing.T) {
	src := t.TempDir()
	rnd := make([]byte, 2<<20) // zufällig: lässt sich nicht packen, also mehrere Blöcke
	_, _ = rand.Read(rnd)
	write(t, filepath.Join(src, "store.vault"), string(rnd))
	var buf bytes.Buffer
	if _, err := Create(src, []byte("pw"), "x", &buf); err != nil {
		t.Fatal(err)
	}
	b := buf.Bytes()
	for name, bad := range map[string][]byte{
		"gekürzt":   b[:len(b)-(1<<20)],
		"verändert": append(append([]byte{}, b[:len(b)-5]...), 0, 0, 0, 0, 0),
		"fremd":     []byte("PK\x03\x04 kein Format"),
	} {
		p := filepath.Join(t.TempDir(), "x"+Ext)
		write(t, p, string(bad))
		if _, _, err := Prepare(t.TempDir(), p, []byte("pw"), nil); err == nil {
			t.Errorf("%s: kein Fehler", name)
		}
	}
}

func TestApplyPendingRejectsForeignDir(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "sshtermy")
	write(t, filepath.Join(dir, "store.vault"), "A")
	write(t, filepath.Join(root, "woanders", "store.vault"), "B")
	if err := MarkPending(dir, filepath.Join(root, "woanders")); err != nil {
		t.Fatal(err)
	}
	if _, err := ApplyPending(dir); err == nil {
		t.Fatal("fremder Ordner angenommen")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "store.vault")); string(b) != "A" {
		t.Fatal("Store verändert")
	}
}

// sealV1: Format 1 wie bis Dezember 2026 (feste Argon2id-Werte).
func sealV1(t *testing.T, pass, plain []byte) []byte {
	t.Helper()
	salt, base := make([]byte, 16), make([]byte, 7)
	_, _ = rand.Read(salt)
	_, _ = rand.Read(base)
	aead, err := newAEAD(deriveV1(pass, salt))
	if err != nil {
		t.Fatal(err)
	}
	out := append(append([]byte(magic), salt...), base...)
	ct := aead.Seal(nil, nonce(base, 0, true), plain, []byte(magic))
	out = binary.BigEndian.AppendUint32(out, uint32(len(ct)))
	return append(out, ct...)
}

// Alte Sicherungen (Format 1) lassen sich weiter einspielen; neue sind Format 2.
func TestFormatV1StillOpens(t *testing.T) {
	got, err := open(bytes.NewReader(sealV1(t, []byte("pw"), []byte("inhalt"))), []byte("pw"))
	if err != nil || string(got) != "inhalt" {
		t.Fatalf("%q %v", got, err)
	}
	var buf bytes.Buffer
	if err := seal(&buf, []byte("pw"), []byte("neu")); err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(buf.Bytes(), []byte(magic2)) {
		t.Fatal("neue Sicherung nicht im Format 2")
	}
	if got, err := open(bytes.NewReader(buf.Bytes()), []byte("pw")); err != nil || string(got) != "neu" {
		t.Fatalf("%q %v", got, err)
	}
	// Kopf ändern (Argon2id-Werte): Block passt nicht mehr bzw. Werte abgelehnt.
	for _, off := range []int{len(magic2) + 3, len(magic2) + 6, len(magic2) + 8} {
		b := append([]byte{}, buf.Bytes()...)
		b[off] ^= 0x01
		if _, err := open(bytes.NewReader(b), []byte("pw")); err == nil {
			t.Errorf("Kopf an Stelle %d verändert und angenommen", off)
		}
	}
}
