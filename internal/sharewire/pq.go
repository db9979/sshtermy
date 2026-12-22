package sharewire

// Quantensicherer Zusatz zum PAKE (Koppeln per Code, Zusehen per Code)
//
// CPace schützt den kurzen Code heute gut: wer mitliest, kann ihn nicht
// durchprobieren, wer rät, hat einen Versuch. Gegen einen künftigen
// Quantenrechner hilft das nicht: Wer den Verkehr heute mitschneidet, könnte
// später den diskreten Logarithmus lösen und dann die wenigen möglichen
// Codes offline testen, also auch den damals übertragenen Sync-Schlüssel
// lesen („jetzt speichern, später entschlüsseln“).
//
// Deshalb tauschen beide Seiten zusätzlich einen ML-KEM-768-Schlüssel aus
// (FIPS 203, crypto/mlkem). Der Sitzungsschlüssel entsteht aus beiden
// Geheimnissen und dem ganzen Verlauf (HKDF-SHA256). Ein Mitschnitt allein
// verrät damit weder Schlüssel noch Code, auch nicht mit Quantenrechner.
// Gegen einen aktiven Angreifer heute schützt weiter CPace: ohne Code passt
// die Bestätigung nicht, egal welchen ML-KEM-Schlüssel er einschleust.

import (
	"crypto/hkdf"
	"crypto/mlkem"
	"crypto/sha256"
	"encoding/binary"
	"errors"
)

// KEM-Größen (ML-KEM-768).
const (
	KEMKeySize = mlkem.EncapsulationKeySize768
	KEMCTSize  = mlkem.CiphertextSize768
)

// KEMStart: Schlüsselpaar des Beginnenden; ek geht mit der ersten Nachricht mit.
func KEMStart() (dk *mlkem.DecapsulationKey768, ek []byte, err error) {
	dk, err = mlkem.GenerateKey768()
	if err != nil {
		return nil, nil, err
	}
	return dk, dk.EncapsulationKey().Bytes(), nil
}

// KEMAnswer: Antwortender kapselt ein Geheimnis für ek.
func KEMAnswer(ek []byte) (ss, ct []byte, err error) {
	k, err := mlkem.NewEncapsulationKey768(ek)
	if err != nil {
		return nil, nil, errors.New("sharewire: ML-KEM-Schlüssel ungültig")
	}
	ss, ct = k.Encapsulate()
	return ss, ct, nil
}

// HybridSecret verbindet das CPace-Geheimnis und das ML-KEM-Geheimnis mit
// dem Verlauf (alle ausgetauschten Nachrichten in fester Reihenfolge) zu
// einem 32-Byte-Geheimnis. label trennt die Anwendungen.
func HybridSecret(label string, pake, kem []byte, transcript ...[]byte) ([]byte, error) {
	ikm := append(append([]byte(nil), pake...), kem...)
	h := sha256.New()
	for _, t := range transcript {
		var l [4]byte
		binary.BigEndian.PutUint32(l[:], uint32(len(t)))
		h.Write(l[:])
		h.Write(t)
	}
	return hkdf.Key(sha256.New, ikm, h.Sum(nil), label+" hybrid cpace+mlkem768", 32)
}
