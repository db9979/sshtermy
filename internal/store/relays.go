package store

import (
	"time"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/vault"
)

// Vermittler: der Geräteschlüssel bleibt auf dem Rechner, Adresse, Name und
// Zertifikat gehen als RelayInfo mit dem Sync (syncx.FromData), damit die
// anderen Rechner sich mit derselben ID selbst koppeln können.

func (s *Store) Relays() []domain.Relay {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.data == nil {
		return nil
	}
	return append([]domain.Relay(nil), s.data.Relays...)
}

func (s *Store) Relay(id string) (domain.Relay, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.data == nil {
		return domain.Relay{}, false
	}
	for _, r := range s.data.Relays {
		if r.ID == id {
			return r, true
		}
	}
	return domain.Relay{}, false
}

// UpsertRelay legt an (ID leer) oder ersetzt.
func (s *Store) UpsertRelay(r domain.Relay) (domain.Relay, error) {
	s.Fresh()
	s.mu.Lock()
	if s.data == nil {
		s.mu.Unlock()
		return r, vault.ErrLocked
	}
	if r.ID == "" {
		r.ID = "r" + newID()
		if r.Since.IsZero() {
			r.Since = time.Now().UTC()
		}
		s.data.Relays = append(s.data.Relays, r)
	} else {
		found := false
		for i := range s.data.Relays {
			if s.data.Relays[i].ID == r.ID {
				s.data.Relays[i], found = r, true
			}
		}
		if !found { // gekoppelt mit der ID aus dem Sync (RelayInfo)
			if r.Since.IsZero() {
				r.Since = time.Now().UTC()
			}
			s.data.Relays = append(s.data.Relays, r)
			var infos []domain.RelayInfo
			for _, x := range s.data.RelayInfos {
				if x.ID != r.ID {
					infos = append(infos, x)
				}
			}
			s.data.RelayInfos = infos
		}
	}
	s.mu.Unlock()
	return r, s.save() // Adresse geht mit dem Sync
}

// RelayInfos: Vermittler anderer Rechner im Sync, hier nicht gekoppelt.
func (s *Store) RelayInfos() []domain.RelayInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.data == nil {
		return nil
	}
	return append([]domain.RelayInfo(nil), s.data.RelayInfos...)
}

// ForgetRelayInfo: Vermittler auf allen Rechnern vergessen (Grabstein).
func (s *Store) ForgetRelayInfo(id string) error {
	s.Fresh()
	s.mu.Lock()
	if s.data == nil {
		s.mu.Unlock()
		return vault.ErrLocked
	}
	var infos []domain.RelayInfo
	for _, x := range s.data.RelayInfos {
		if x.ID != id {
			infos = append(infos, x)
		}
	}
	s.data.RelayInfos = infos
	s.tombstone(domain.RelayTombstone(id))
	s.mu.Unlock()
	return s.save()
}

// RelayAsks: Kopplungs-Anfragen über den Sync.
func (s *Store) RelayAsks() []domain.RelayAsk {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.data == nil {
		return nil
	}
	return append([]domain.RelayAsk(nil), s.data.RelayAsks...)
}

// PutRelayAsk legt eine Anfrage an oder ersetzt sie (gleicher Key) und
// löst einen Abgleich aus.
func (s *Store) PutRelayAsk(r domain.RelayAsk) error {
	s.Fresh()
	s.mu.Lock()
	if s.data == nil {
		s.mu.Unlock()
		return vault.ErrLocked
	}
	var out []domain.RelayAsk
	for _, x := range s.data.RelayAsks {
		if x.Key() != r.Key() {
			out = append(out, x)
		}
	}
	s.data.RelayAsks = append(out, r)
	s.mu.Unlock()
	return s.save()
}

func (s *Store) DeleteRelay(id string) error {
	s.Fresh()
	s.mu.Lock()
	if s.data == nil {
		s.mu.Unlock()
		return vault.ErrLocked
	}
	var rs []domain.Relay
	for _, r := range s.data.Relays {
		if r.ID != id {
			rs = append(rs, r)
		} else {
			s.data.RelayInfos = append(s.data.RelayInfos, r.Info()) // bleibt bekannt, andere Rechner nutzen ihn evtl. weiter
		}
	}
	s.data.Relays = rs
	s.mu.Unlock()
	return s.persist()
}
