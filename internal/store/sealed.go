package store

import (
	"bytes"
	"errors"
	"os"

	"github.com/db9979/sshtermy/internal/vault"
)

// Verschlüsselte Hilfsdateien im Datenordner (Tab-Wiederherstellung,
// zuletzt geschlossene Tabs, known_hosts): mit dem Datenschlüssel versiegelt
// (vault.SealBlob, AES-256-GCM), aad = Dateiname, damit Dateien nicht
// vertauscht werden können. Ältere Klartext-Dateien werden noch gelesen und
// beim nächsten Schreiben verschlüsselt.

// sealedMagic steht vor jeder versiegelten Datei.
var sealedMagic = []byte("STA1\x00")

// ErrSealedLocked: Datei ist verschlüsselt, der Store aber gesperrt.
var ErrSealedLocked = errors.New("store: gesperrt")

// IsSealed: beginnt b mit der Kennung einer versiegelten Datei?
func IsSealed(b []byte) bool { return bytes.HasPrefix(b, sealedMagic) }

// SealFile verschlüsselt plain für den Ablageort aad.
func (s *Store) SealFile(aad string, plain []byte) ([]byte, error) {
	blob, err := s.V.SealBlob(plain, []byte("sshtermy/datei/"+aad))
	if err != nil {
		return nil, err
	}
	return append(append([]byte(nil), sealedMagic...), blob...), nil
}

// OpenFile entschlüsselt eine mit SealFile versiegelte Datei; Klartext
// (ältere Fassung, ohne Kennung) kommt unverändert zurück.
func (s *Store) OpenFile(aad string, b []byte) ([]byte, error) {
	if !IsSealed(b) {
		return b, nil
	}
	if s.V == nil || !s.V.Unlocked() {
		return nil, ErrSealedLocked
	}
	return s.V.OpenBlob(b[len(sealedMagic):], []byte("sshtermy/datei/"+aad))
}

// WriteSealed schreibt plain verschlüsselt und atomar nach path.
func (s *Store) WriteSealed(path, aad string, plain []byte) error {
	b, err := s.SealFile(aad, plain)
	if err != nil {
		return err
	}
	return vault.WriteDurable(path, b)
}

// ReadSealed liest path (verschlüsselt oder alter Klartext).
func (s *Store) ReadSealed(path, aad string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return s.OpenFile(aad, b)
}
