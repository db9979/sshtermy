package store

import (
	"github.com/db9979/sshtermy/internal/syncx"
	"sort"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/vault"
)

// Zielverlauf: nicht in der Sync-Datei (persist, kein Abgleich pro Feld).
// Mit dem Schalter „Zielverlauf“ im Sync-Assistenten wandert jeder
// Eintrag einmal ins Sync-Archiv (ui/archive.go); Löschen hinterlässt dafür
// einen Grabstein. Je Verbindung bleiben die letzten goalRunsPer Einträge.
const goalRunsPer = 30

// GoalRuns: frühere Ziele einer Verbindung, neueste zuerst.
func (s *Store) GoalRuns(connID string) []domain.GoalRun {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.data == nil {
		return nil
	}
	var out []domain.GoalRun
	for _, r := range s.data.GoalRuns {
		if r.ConnID == connID {
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	return out
}

// AddGoalRun hängt ein Ziel an (ID wird vergeben) und kürzt den Verlauf.
func (s *Store) AddGoalRun(r domain.GoalRun) error {
	s.Fresh()
	s.mu.Lock()
	if s.data == nil {
		s.mu.Unlock()
		return vault.ErrLocked
	}
	if r.ID == "" {
		r.ID = "g" + newID()
	}
	s.data.GoalRuns = append(s.data.GoalRuns, r)
	// je Verbindung nur die neuesten goalRunsPer behalten
	n, drop := 0, map[int]bool{}
	for i := len(s.data.GoalRuns) - 1; i >= 0; i-- {
		if s.data.GoalRuns[i].ConnID == r.ConnID {
			n++
			if n > goalRunsPer {
				drop[i] = true
			}
		}
	}
	if len(drop) > 0 {
		keep := make([]domain.GoalRun, 0, len(s.data.GoalRuns)-len(drop))
		for i, x := range s.data.GoalRuns {
			if !drop[i] {
				keep = append(keep, x)
			}
		}
		s.data.GoalRuns = keep
	}
	s.mu.Unlock()
	return s.persist()
}

// DeleteGoalRun entfernt einen Eintrag aus dem Zielverlauf.
func (s *Store) DeleteGoalRun(id string) error {
	s.Fresh()
	s.mu.Lock()
	if s.data == nil {
		s.mu.Unlock()
		return vault.ErrLocked
	}
	var rs []domain.GoalRun
	for _, r := range s.data.GoalRuns {
		if r.ID != id {
			rs = append(rs, r)
		}
	}
	s.data.GoalRuns = rs
	s.tombstone(syncx.ArchiveTombstone(syncx.KindGoal, id)) // auch im Sync-Archiv und auf den anderen Rechnern
	s.mu.Unlock()
	return s.persist()
}

// AllGoalRuns: der ganze Zielverlauf (für das Sync-Archiv).
func (s *Store) AllGoalRuns() []domain.GoalRun {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.data == nil {
		return nil
	}
	return append([]domain.GoalRun(nil), s.data.GoalRuns...)
}

// ImportGoalRun übernimmt ein Ziel von einem anderen Rechner (Sync-Archiv).
// false = schon da oder älter als alles, was der gekürzte Verlauf behält
// (sonst käme es bei jedem Abgleich wieder).
func (s *Store) ImportGoalRun(r domain.GoalRun) (bool, error) {
	if r.ID == "" || r.ConnID == "" {
		return false, nil
	}
	s.Fresh()
	s.mu.Lock()
	if s.data == nil {
		s.mu.Unlock()
		return false, vault.ErrLocked
	}
	n, older := 0, 0
	for _, x := range s.data.GoalRuns {
		if x.ID == r.ID {
			s.mu.Unlock()
			return false, nil
		}
		if x.ConnID == r.ConnID {
			n++
			if !x.At.After(r.At) {
				older++
			}
		}
	}
	if n >= goalRunsPer && older == 0 {
		s.mu.Unlock()
		return false, nil
	}
	s.data.GoalRuns = append(s.data.GoalRuns, r)
	if n >= goalRunsPer { // ältesten Eintrag der Verbindung (nach Zeit) streichen
		drop := -1
		for i, x := range s.data.GoalRuns {
			if x.ConnID == r.ConnID && (drop < 0 || x.At.Before(s.data.GoalRuns[drop].At)) {
				drop = i
			}
		}
		s.data.GoalRuns = append(s.data.GoalRuns[:drop:drop], s.data.GoalRuns[drop+1:]...)
	}
	s.mu.Unlock()
	return true, s.persist()
}
