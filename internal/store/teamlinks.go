package store

import (
	"encoding/json"
	"os"
	"time"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/vault"
)

// Team-Ordner gehen mit dem Sync (Einstellungen, Pfad je Betriebssystem,
// Team-Passwort verschlüsselt), der Stand (was zuletzt kam, Prüfsummen,
// Fehler) bleibt je Rechner. Nur eine Änderung der Einstellungen löst einen
// Abgleich aus (save, neuer UpdatedAt), ein neuer Stand nur persist.

func (s *Store) TeamLinks() []domain.TeamLink {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.data == nil {
		return nil
	}
	return append([]domain.TeamLink(nil), s.data.TeamLinks...)
}

// UpsertTeamLink legt an (ID leer) oder ersetzt.
func (s *Store) UpsertTeamLink(l domain.TeamLink) (domain.TeamLink, error) {
	s.Fresh()
	if home, err := os.UserHomeDir(); err == nil {
		l.Path = domain.PortableKeyPath(l.Path, home) // passt dann auch auf den anderen Rechnern
	}
	s.mu.Lock()
	if s.data == nil {
		s.mu.Unlock()
		return l, vault.ErrLocked
	}
	defChanged := true
	if l.ID == "" {
		l.ID = "t" + newID()
		l.UpdatedAt = time.Now().UTC()
		s.data.TeamLinks = append(s.data.TeamLinks, l)
	} else {
		for i := range s.data.TeamLinks {
			if s.data.TeamLinks[i].ID != l.ID {
				continue
			}
			old := s.data.TeamLinks[i]
			l.UpdatedAt = old.UpdatedAt
			a, _ := json.Marshal(old.Def())
			b, _ := json.Marshal(l.Def())
			if defChanged = string(a) != string(b); defChanged {
				l.UpdatedAt = time.Now().UTC()
			}
			s.data.TeamLinks[i] = l
		}
	}
	s.mu.Unlock()
	if defChanged {
		return l, s.save()
	}
	return l, s.persist()
}

func (s *Store) DeleteTeamLink(id string) error {
	s.Fresh()
	s.mu.Lock()
	if s.data == nil {
		s.mu.Unlock()
		return vault.ErrLocked
	}
	var ls []domain.TeamLink
	for _, l := range s.data.TeamLinks {
		if l.ID != id {
			ls = append(ls, l)
		}
	}
	s.data.TeamLinks = ls
	s.tombstone(domain.TeamLinkTombstone(id)) // auch auf den anderen Rechnern entfernen
	s.mu.Unlock()
	return s.save()
}
