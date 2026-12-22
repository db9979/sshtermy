// sshtermy-sign signiert checksums.txt eines Releases mit Ed25519 und, wenn
// eingerichtet, zusätzlich mit ML-DSA-65 (FIPS 204, quantensicher).
//
//	sshtermy-sign keygen            → gibt Public Key (für die Variable UPDATE_PUBKEY)
//	                                  und Private Key (für das Secret UPDATE_SIGNING_KEY) aus
//	sshtermy-sign keygen-pq         → dasselbe für ML-DSA-65:
//	                                  UPDATE_PQ_PUBKEY und UPDATE_PQ_SIGNING_KEY
//	UPDATE_SIGNING_KEY=… [UPDATE_PQ_SIGNING_KEY=…] sshtermy-sign sign dist/checksums.txt
//	                                → schreibt dist/checksums.txt.sig (hex)
//	                                  und ggf. dist/checksums.txt.mldsa (hex)
//
// Die App prüft die Signatur vor jedem Auto-Update (internal/update).
package main

import (
	"crypto/ed25519"
	"crypto/mldsa"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/db9979/sshtermy/internal/version"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "keygen":
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		check(err)
		fmt.Println("UPDATE_PUBKEY (Repository-Variable, öffentlich):")
		fmt.Println(hex.EncodeToString(pub))
		fmt.Println("\nUPDATE_SIGNING_KEY (Repository-Secret, geheim halten!):")
		fmt.Println(hex.EncodeToString(priv))
	case "keygen-pq":
		seed := make([]byte, mldsa.PrivateKeySize)
		_, err := rand.Read(seed)
		check(err)
		k, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), seed)
		check(err)
		fmt.Println("UPDATE_PQ_PUBKEY (Repository-Variable, öffentlich, eine lange Zeile):")
		fmt.Println(hex.EncodeToString(k.PublicKey().Bytes()))
		fmt.Println("\nUPDATE_PQ_SIGNING_KEY (Repository-Secret, geheim halten!):")
		fmt.Println(hex.EncodeToString(seed))
	case "sign":
		if len(os.Args) != 3 {
			usage()
		}
		k, err := parseKey(os.Getenv("UPDATE_SIGNING_KEY"))
		if err != nil {
			fail(err.Error())
		}
		if pub := strings.TrimSpace(os.Getenv("UPDATE_PUBKEY")); pub != "" {
			want := hex.EncodeToString(k.Public().(ed25519.PublicKey))
			if !strings.EqualFold(pub, want) {
				fail("UPDATE_SIGNING_KEY passt nicht zu UPDATE_PUBKEY – beide Werte aus demselben keygen-Lauf eintragen (docs/signatur.md)")
			}
		}
		data, err := os.ReadFile(os.Args[2])
		check(err)
		sig := ed25519.Sign(ed25519.PrivateKey(k), data)
		check(os.WriteFile(os.Args[2]+".sig", []byte(hex.EncodeToString(sig)+"\n"), 0o644))
		if err := signPQ(os.Args[2], data); err != nil {
			fail(err.Error())
		}
	default:
		usage()
	}
}

var hexRun = regexp.MustCompile(`[0-9a-fA-F]+`)

// parseKey liest den privaten Schlüssel auch dann, wenn beim Einfügen
// Zeilenumbrüche, Leerzeichen, Anführungszeichen oder die Überschrift aus
// der keygen-Ausgabe mitkamen. Die Fehlermeldung nennt nur Längen, nie den
// Schlüssel selbst.
func parseKey(raw string) (ed25519.PrivateKey, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, fmt.Errorf("UPDATE_SIGNING_KEY ist leer")
	}
	flat := strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\t', '\r', '\n', '"', '\'':
			return -1
		}
		return r
	}, raw)
	flat = strings.TrimPrefix(strings.TrimPrefix(flat, "0x"), "0X")
	var lens []string
	for _, run := range hexRun.FindAllString(flat, -1) {
		if len(run) == 2*ed25519.PrivateKeySize {
			k, err := hex.DecodeString(run)
			if err == nil {
				return ed25519.PrivateKey(k), nil
			}
		}
		if len(run) >= 32 {
			lens = append(lens, fmt.Sprint(len(run)))
		}
	}
	switch {
	case len(lens) == 1 && lens[0] == "64":
		return nil, fmt.Errorf("UPDATE_SIGNING_KEY enthält 64 Hex-Zeichen – das ist der öffentliche Schlüssel. Ins Secret gehört der private (128 Zeichen, zweite Zeile von keygen)")
	case len(lens) > 0:
		return nil, fmt.Errorf("UPDATE_SIGNING_KEY ungültig: Hex-Folge mit %s Zeichen gefunden, erwartet 128 (zweite Zeile von keygen)", strings.Join(lens, "/"))
	}
	return nil, fmt.Errorf("UPDATE_SIGNING_KEY ungültig: keine Hex-Folge mit 128 Zeichen gefunden (zweite Zeile von keygen)")
}

// signPQ schreibt die ML-DSA-65-Signatur, wenn UPDATE_PQ_SIGNING_KEY gesetzt
// ist. Ist nur UPDATE_PQ_PUBKEY gesetzt, ist das ein Fehler: die neue App
// würde sonst jedes spätere Update ablehnen.
func signPQ(path string, data []byte) error {
	rawKey := strings.TrimSpace(os.Getenv("UPDATE_PQ_SIGNING_KEY"))
	pub := strings.TrimSpace(os.Getenv("UPDATE_PQ_PUBKEY"))
	if rawKey == "" {
		if pub != "" {
			return fmt.Errorf("UPDATE_PQ_PUBKEY ist gesetzt, das Secret UPDATE_PQ_SIGNING_KEY fehlt (docs/signatur.md)")
		}
		return nil
	}
	k, err := parsePQKey(rawKey)
	if err != nil {
		return err
	}
	if pub != "" && !strings.EqualFold(pub, hex.EncodeToString(k.PublicKey().Bytes())) {
		return fmt.Errorf("UPDATE_PQ_SIGNING_KEY passt nicht zu UPDATE_PQ_PUBKEY – beide Werte aus demselben keygen-pq-Lauf eintragen (docs/signatur.md)")
	}
	sig, err := k.Sign(nil, data, &mldsa.Options{Context: version.UpdatePQContext})
	if err != nil {
		return err
	}
	return os.WriteFile(path+".mldsa", []byte(hex.EncodeToString(sig)+"\n"), 0o644)
}

// parsePQKey liest den 32-Byte-Seed (64 Hex-Zeichen) aus UPDATE_PQ_SIGNING_KEY.
func parsePQKey(raw string) (*mldsa.PrivateKey, error) {
	for _, run := range hexRun.FindAllString(strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\t', '\r', '\n', '"', '\'':
			return -1
		}
		return r
	}, raw), -1) {
		if len(run) == 2*mldsa.PrivateKeySize {
			seed, err := hex.DecodeString(run)
			if err == nil {
				return mldsa.NewPrivateKey(mldsa.MLDSA65(), seed)
			}
		}
	}
	return nil, fmt.Errorf("UPDATE_PQ_SIGNING_KEY ungültig: erwartet 64 Hex-Zeichen (zweite Zeile von keygen-pq)")
}

func usage() { fail("Aufruf: sshtermy-sign keygen | keygen-pq | sign <datei>") }

func check(err error) {
	if err != nil {
		fail(err.Error())
	}
}

func fail(s string) { fmt.Fprintln(os.Stderr, s); os.Exit(1) }
