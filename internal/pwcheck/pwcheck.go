// Package pwcheck prüft Passwörter, bevor sshTermy damit etwas
// verschlüsselt (Master-Passwort, Sync-Passwort, Team-Passwort).
//
// Regeln (NIST SP 800-63B-4, Dezember 2026):
//
//   - Länge zählt am meisten. Das Master-Passwort schützt den Tresor auf
//     diesem Rechner (MinMaster). Sync- und Team-Passwort schützen Dateien,
//     die in fremden Speichern liegen und dort ohne Versuchsgrenze offline
//     durchprobiert werden können (MinShared, wie NIST für ein Passwort als
//     einzigen Faktor).
//   - Keine Regeln für Sonderzeichen oder Großbuchstaben, stattdessen eine
//     Sperrliste: häufige Passwörter aus Leaks (common.txt.gz, siehe
//     common.go) und einfache Muster (Wiederholungen, Folgen).
//   - Leerzeichen sind erlaubt, Passphrasen aus mehreren Wörtern ausdrücklich
//     erwünscht.
package pwcheck

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"unicode/utf8"

	"github.com/db9979/sshtermy/internal/i18n"
)

const (
	// MinMaster: Mindestlänge des Master-Passworts (Zeichen).
	MinMaster = 12
	// MinShared: Mindestlänge für Passwörter von Dateien außerhalb des
	// Rechners (Sync, Team).
	MinShared = 15
)

// Check prüft pw gegen Mindestlänge min und die Sperrliste. Der Fehler sagt
// in Klartext, was fehlt.
func Check(pw []byte, min int) error {
	if n := utf8.RuneCount(pw); n < min {
		return fmt.Errorf(i18n.T("zu kurz: mindestens %d Zeichen (jetzt %d) · Tipp: drei, vier Wörter mit Leerzeichen"), min, n)
	}
	norm := normalize(string(pw))
	if isCommon(norm) {
		return i18n.NewError("steht in Listen geleakter Passwörter · bitte ein anderes wählen")
	}
	if simple(norm) {
		return i18n.NewError("zu einfach (Wiederholung oder Folge wie „aaaa…“ oder „1234…“)")
	}
	return nil
}

// Weak: erfüllt pw die Regeln für min nicht? Für Hinweise bei vorhandenen
// Passwörtern, die vor den strengeren Regeln angelegt wurden.
func Weak(pw []byte, min int) bool { return Check(pw, min) != nil }

func normalize(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// simple: wenige verschiedene Zeichen, ein kurzes Stück wiederholt oder
// eine fortlaufende Folge (abcdef…, 123456…, 987654…).
func simple(s string) bool {
	r := []rune(s)
	distinct := map[rune]bool{}
	for _, c := range r {
		distinct[c] = true
	}
	if len(distinct) < 5 {
		return true
	}
	for n := 1; n <= len(r)/2; n++ { // „abcabcabcabc“, „passwortpasswort“
		if len(r)%n == 0 && strings.Repeat(string(r[:n]), len(r)/n) == s {
			return true
		}
	}
	up, down := 0, 0
	for i := 1; i < len(r); i++ {
		switch r[i] - r[i-1] {
		case 1:
			up++
		case -1:
			down++
		}
	}
	return up >= len(r)-2 || down >= len(r)-2
}

// Generate erzeugt ein gut diktierbares Passwort wie „k7mq-x2pf-9tzc-hw4r“
// (ohne verwechselbare Zeichen, rund 80 Bit, 19 Zeichen).
func Generate() string {
	const abc = "abcdefghjkmnpqrstuvwxyz23456789"
	var b strings.Builder
	for i := 0; i < 16; i++ {
		if i > 0 && i%4 == 0 {
			b.WriteByte('-')
		}
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(abc))))
		b.WriteByte(abc[n.Int64()])
	}
	return b.String()
}
