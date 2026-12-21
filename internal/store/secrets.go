package store

import (
	"time"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/vault"
)

// Geheimnisse im Sync, nur auf Wunsch (Vorschläge 5a und 6):
//
//   - EmbedKeys: Schlüsseldateien, die hier lesbar sind, werden vor dem
//     Abgleich eingebettet (Connection.KeyAuto); syncx nimmt sie wieder
//     heraus, sobald der Schalter aus ist.
//   - SyncKeychain: Schlüsselbund-Einträge laufen über Data.Secrets.

// EmbedKeyFiles bettet für alle Verbindungen mit Schlüsseldatei ohne
// eingebetteten Key die hier lesbare Datei ein. read bekommt die Verbindung,
// wie dieser Rechner sie sieht (eigener Pfad), und liefert den Key oder ok
// = false. Gibt die Zahl der eingebetteten Keys zurück.
func (s *Store) EmbedKeyFiles(read func(c domain.Connection) ([]byte, bool)) (int, error) {
	s.Fresh()
	s.mu.Lock()
	if s.data == nil {
		s.mu.Unlock()
		return 0, vault.ErrLocked
	}
	n := 0
	now := time.Now().UTC()
	for i, c := range s.data.Connections {
		if c.Auth != domain.AuthKeyFile || c.KeyPEM.IsSet() || c.KeyPath == "" && s.data.LocalKeys[c.ID] == "" {
			continue
		}
		b, ok := read(s.withLocalKey(c))
		if !ok || len(b) == 0 {
			continue
		}
		c.KeyPEM, c.KeyAuto, c.UpdatedAt = domain.Secret(b), true, now
		s.data.Connections[i] = c
		n++
	}
	s.mu.Unlock()
	if n == 0 {
		return 0, nil
	}
	return n, s.save()
}

// Secrets: Schlüsselbund-Einträge im Sync (Kopie).
func (s *Store) Secrets() []domain.SyncSecret {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.data == nil {
		return nil
	}
	return append([]domain.SyncSecret(nil), s.data.Secrets...)
}

// PutSecrets setzt geänderte Einträge (neuer Wert = neue Zeit). Gibt an, ob
// sich etwas geändert hat; dann wird gespeichert (und abgeglichen).
func (s *Store) PutSecrets(xs []domain.SyncSecret) (bool, error) {
	if len(xs) == 0 {
		return false, nil
	}
	s.Fresh()
	s.mu.Lock()
	if s.data == nil {
		s.mu.Unlock()
		return false, vault.ErrLocked
	}
	idx := map[string]int{}
	for i, x := range s.data.Secrets {
		idx[x.Account] = i
	}
	changed := false
	for _, x := range xs {
		if i, ok := idx[x.Account]; ok {
			if s.data.Secrets[i].Value == x.Value {
				continue
			}
			s.data.Secrets[i] = x
		} else {
			idx[x.Account] = len(s.data.Secrets)
			s.data.Secrets = append(s.data.Secrets, x)
		}
		changed = true
	}
	s.mu.Unlock()
	if !changed {
		return false, nil
	}
	return true, s.save()
}

// ClearSecrets leert die Sync-Kopie (Schalter aus); der Schlüsselbund des
// Systems bleibt, wie er ist.
func (s *Store) ClearSecrets() error {
	s.mu.Lock()
	if s.data == nil || len(s.data.Secrets) == 0 {
		s.mu.Unlock()
		return nil
	}
	s.data.Secrets = nil
	s.mu.Unlock()
	return s.persist()
}
