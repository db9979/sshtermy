package syncx

import (
	"reflect"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/domain"
)

// stamp: lokale Änderung wie im Store (UpdateSettings).
func stamp(d *domain.Data, at time.Time, f func(*domain.Settings)) {
	before := SettingsFields(d.Settings)
	f(&d.Settings)
	d.SettingsFieldAt = StampSettings(d.SettingsFieldAt, d.SettingsUpdatedAt, before, SettingsFields(d.Settings), at)
	d.SettingsUpdatedAt = at
}

// Farbschema auf A, Sprache auf B gleichzeitig: beide bleiben, egal in
// welcher Reihenfolge abgeglichen wird.
func TestSettingsMergePerField(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	base := domain.NewData()
	base.Settings.Theme, base.Settings.Language, base.Settings.Icons = "dunkel", "de", "uni"
	base.SettingsUpdatedAt = t0
	a, b := domain.NewData(), domain.NewData()
	FromData(base, nil).ApplyTo(a)
	FromData(base, nil).ApplyTo(b)

	stamp(a, t0.Add(time.Minute), func(s *domain.Settings) { s.Theme = "matrix" })
	stamp(b, t0.Add(2*time.Minute), func(s *domain.Settings) { s.Language, s.Simple = "en", true })

	now := t0.Add(time.Hour)
	ab := Merge(FromData(a, nil), FromData(b, nil), now)
	ba := Merge(FromData(b, nil), FromData(a, nil), now)
	if !reflect.DeepEqual(ab.Settings, ba.Settings) || !reflect.DeepEqual(ab.SettingsFieldAt, ba.SettingsFieldAt) {
		t.Fatal("Merge nicht kommutativ")
	}
	out := domain.NewData()
	ab.ApplyTo(out)
	s := out.Settings
	if s.Theme != "matrix" || s.Language != "en" || !s.Simple || s.Icons != "uni" {
		t.Fatalf("Änderung verloren: theme=%q lang=%q simple=%v icons=%q", s.Theme, s.Language, s.Simple, s.Icons)
	}
	// Idempotent
	again := Merge(ab, FromData(a, nil), now)
	if !reflect.DeepEqual(again.Settings, ab.Settings) {
		t.Fatal("zweiter Abgleich ändert etwas")
	}
	// Zurücksetzen auf Nullwert gewinnt ebenfalls (Feld fehlt dann im JSON)
	stamp(out, t0.Add(3*time.Minute), func(s *domain.Settings) { s.Simple = false })
	m := Merge(FromData(out, nil), FromData(b, nil), now)
	if m.Settings.Prefs.More.Simple {
		t.Fatal("ausgeschalteter Schalter kommt zurück")
	}
}

// Stand ohne Feldzeiten (ältere Version): gilt als Ganzes mit SettingsAt.
func TestSettingsMergeOldPayloadBlock(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	a := domain.NewData()
	a.Settings.Theme, a.Settings.Language = "dunkel", "de"
	a.SettingsUpdatedAt = t0
	stamp(a, t0.Add(time.Minute), func(s *domain.Settings) { s.Theme = "matrix" })

	old := domain.NewData()
	old.Settings.Theme, old.Settings.Language = "hell", "en"
	old.SettingsUpdatedAt = t0.Add(2 * time.Minute)
	po := FromData(old, nil)
	if po.SettingsFieldAt != nil {
		t.Fatal("alter Stand hat Feldzeiten")
	}
	m := Merge(FromData(a, nil), po, t0.Add(time.Hour))
	if m.Settings.Theme != "hell" || m.Settings.Language != "en" {
		t.Fatalf("neuerer alter Block muss ganz gewinnen: %+v", m.Settings)
	}
	// älter als alles auf A (auch als dessen Stand vor den Feldzeiten)
	old.SettingsUpdatedAt = t0.Add(-30 * time.Second)
	m = Merge(FromData(a, nil), FromData(old, nil), t0.Add(time.Hour))
	if m.Settings.Theme != "matrix" || m.Settings.Language != "de" {
		t.Fatalf("älterer alter Block darf nichts ändern: %+v", m.Settings)
	}
}
