package syncx

import (
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/domain"
)

// Team-Ordner: Einstellungen gehen mit, der Stand des Rechners bleibt.
func TestTeamLinksSyncKeepState(t *testing.T) {
	now := time.Now().UTC()
	a := domain.NewData()
	a.TeamLinks = []domain.TeamLink{{ID: "t1", Role: domain.TeamSubscribe, Name: "Team", Path: "~/OneDrive/t.sshteam",
		TeamPass: "geheim", Have: []string{"c1"}, LastSum: "aaa", UpdatedAt: now}}
	b := domain.NewData()
	b.TeamLinks = []domain.TeamLink{{ID: "t1", Role: domain.TeamSubscribe, Name: "Team alt", Path: "~/x", Have: []string{"c9"}, LastSum: "bbb", UpdatedAt: now.Add(-time.Hour)}}

	pa := FromData(a, nil)
	if pa.TeamLinks[0].LastSum != "" || pa.TeamLinks[0].Have != nil {
		t.Fatal("Stand im Sync")
	}
	m := Merge(pa, FromData(b, nil), now)
	m.ApplyTo(b)
	l := b.TeamLinks[0]
	if l.Name != "Team" || l.TeamPass != "geheim" || l.LastSum != "bbb" || l.Have[0] != "c9" {
		t.Fatalf("%+v", l)
	}
	// Grabstein entfernt überall
	del := &Payload{Deleted: map[string]time.Time{domain.TeamLinkTombstone("t1"): now.Add(time.Minute)}}
	m = Merge(FromData(b, nil), del, now.Add(time.Minute))
	m.ApplyTo(b)
	if len(b.TeamLinks) != 0 {
		t.Fatalf("%+v", b.TeamLinks)
	}
}

// Vermittler: Adresse ohne Geräteschlüssel; wer ihn gekoppelt hat, sieht
// ihn nicht doppelt als „bekannt“.
func TestRelaysSyncWithoutKey(t *testing.T) {
	now := time.Now().UTC()
	a := domain.NewData()
	a.Relays = []domain.Relay{{ID: "r1", Name: "Büro", Kind: "sshtermy", Base: "https://relay.example", Key: "GERÄTESCHLÜSSEL", Since: now}}
	p := FromData(a, nil)
	if len(p.Relays) != 1 || p.Relays[0].Base != "https://relay.example" {
		t.Fatalf("%+v", p.Relays)
	}
	b := domain.NewData()
	Merge(FromData(b, nil), p, now).ApplyTo(b)
	if len(b.RelayInfos) != 1 || b.RelayInfos[0].ID != "r1" || len(b.Relays) != 0 {
		t.Fatalf("%+v %+v", b.RelayInfos, b.Relays)
	}
	Merge(FromData(a, nil), p, now).ApplyTo(a)
	if len(a.RelayInfos) != 0 {
		t.Fatal("eigener Vermittler doppelt")
	}
	// Anfragen: neuere gewinnt, alte verfallen
	q1 := &Payload{RelayAsks: []domain.RelayAsk{{RelayID: "r1", Device: "mac", At: now.Add(-time.Minute)}}}
	q2 := &Payload{RelayAsks: []domain.RelayAsk{{RelayID: "r1", Device: "mac", At: now, Line: "https://x#termy=ABC", By: "pc"}, {RelayID: "r2", Device: "mac", At: now.Add(-48 * time.Hour)}}}
	m := Merge(q1, q2, now)
	if len(m.RelayAsks) != 1 || m.RelayAsks[0].By != "pc" {
		t.Fatalf("%+v", m.RelayAsks)
	}
}
