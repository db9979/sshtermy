package syncx

import (
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/domain"
)

// Früher lokale Einstellung (Handy-Meldungen): Rechner A hat sie, B nicht,
// B hat seine Einstellungen aber später geändert. Nach dem Update bleibt
// A's Wert und kommt bei B an.
func TestPromotedLocalValueSurvives(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	a := domain.NewData()
	a.Settings.Push = domain.PushConfig{Kind: "ntfy", URL: "https://ntfy.sh/x", From: "pc"}
	a.SettingsUpdatedAt = t0
	a.SettingsFieldAt = map[string]time.Time{baseKey: t0}
	b := domain.NewData()
	b.SettingsUpdatedAt = t0.Add(24 * time.Hour)
	b.SettingsFieldAt = map[string]time.Time{baseKey: t0.Add(24 * time.Hour)}

	now := t0.Add(48 * time.Hour)
	if !StampPromoted(a, now) || StampPromoted(b, now) {
		t.Fatal("Stempel falsch gesetzt")
	}
	if StampPromoted(a, now.Add(time.Hour)) {
		t.Fatal("zweites Mal gestempelt")
	}
	m := Merge(FromData(a, nil), FromData(b, nil), now)
	got := domain.NewData()
	m.ApplyTo(got)
	if got.Settings.Push.URL != "https://ntfy.sh/x" || got.Settings.Push.From != "pc" {
		t.Fatalf("%+v", got.Settings.Push)
	}
}

// Tasten je System, Editor je System und Schrift gehen mit dem Sync.
func TestOSValuesSynced(t *testing.T) {
	a := domain.NewData()
	a.Settings.KeysOS = map[string]map[string]string{"darwin": {"goal": "ctrl+g"}}
	a.Settings.EditorOS = map[string]string{"windows": "notepad++"}
	a.Settings.FontOS = map[string]float64{"darwin": 16}
	a.Settings.AuditAll = true
	a.Settings.KeysHere = map[string]string{"goal": "f2"}
	a.SettingsUpdatedAt = time.Now()
	got := domain.NewData()
	FromData(a, nil).ApplyTo(got)
	s := got.Settings
	if s.KeysOS["darwin"]["goal"] != "ctrl+g" || s.EditorOS["windows"] != "notepad++" || s.FontOS["darwin"] != 16 || !s.AuditAll {
		t.Fatalf("%+v", s)
	}
	if s.KeysHere != nil {
		t.Fatal("Tasten nur hier im Sync")
	}
}
