package store

import (
	"sort"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/vault"
)

// Laufverlauf der Zeitpläne: rein lokal (nicht in der Sync-Datei). Je
// Zeitplan bleiben die letzten schedRunsPer Läufe, der Text jedes Laufs ist
// auf schedRunText Zeichen gekürzt.
const (
	schedRunsPer = 30
	schedRunText = 8000
)

// SchedRuns: Läufe eines Zeitplans ("" = alle), neueste zuerst.
func (s *Store) SchedRuns(schedID string) []domain.SchedRun {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.data == nil {
		return nil
	}
	var out []domain.SchedRun
	for _, r := range s.data.SchedRuns {
		if schedID == "" || r.SchedID == schedID {
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	return out
}

// AddSchedRun hängt einen Lauf an (ID wird vergeben) und kürzt den Verlauf.
func (s *Store) AddSchedRun(r domain.SchedRun) (domain.SchedRun, error) {
	s.Fresh()
	s.mu.Lock()
	if s.data == nil {
		s.mu.Unlock()
		return r, vault.ErrLocked
	}
	if r.ID == "" {
		r.ID = "z" + newID()
	}
	if rs := []rune(r.Text); len(rs) > schedRunText {
		r.Text = string(rs[:schedRunText]) + " …"
	}
	s.data.SchedRuns = append(s.data.SchedRuns, r)
	n, keep := 0, make([]domain.SchedRun, 0, len(s.data.SchedRuns))
	for i := len(s.data.SchedRuns) - 1; i >= 0; i-- {
		x := s.data.SchedRuns[i]
		if x.SchedID == r.SchedID {
			n++
			if n > schedRunsPer {
				continue
			}
		}
		keep = append(keep, x)
	}
	for i, j := 0, len(keep)-1; i < j; i, j = i+1, j-1 {
		keep[i], keep[j] = keep[j], keep[i]
	}
	s.data.SchedRuns = keep
	s.mu.Unlock()
	return r, s.persist()
}

// DeleteSchedRuns: Verlauf eines Zeitplans löschen (beim Löschen des Zeitplans).
func (s *Store) DeleteSchedRuns(schedID string) error {
	s.Fresh()
	s.mu.Lock()
	if s.data == nil {
		s.mu.Unlock()
		return vault.ErrLocked
	}
	var keep []domain.SchedRun
	for _, r := range s.data.SchedRuns {
		if r.SchedID != schedID {
			keep = append(keep, r)
		}
	}
	s.data.SchedRuns = keep
	s.mu.Unlock()
	return s.persist()
}
