package relay

import (
	"fmt"
	"testing"
	"time"
)

// Viele Quelladressen füllen die Tabelle: die globale Kopplungsbremse darf
// dabei nicht zurückgesetzt werden.
func TestLimiterGlobalSurvivesFlood(t *testing.T) {
	l := newLimiter()
	l.max = 50
	for i := 0; i < 3; i++ {
		if !l.allowGlobal("pair", 3, time.Minute) {
			t.Fatal("frühe Versuche müssen durchgehen")
		}
	}
	for i := 0; i < 500; i++ {
		l.allow(fmt.Sprintf("pair:10.0.%d.%d", i/250, i%250), 10, time.Minute)
	}
	if l.allowGlobal("pair", 3, time.Minute) {
		t.Fatal("globale Bremse nach Flut zurückgesetzt")
	}
	if len(l.m) > 50 {
		t.Fatalf("Tabelle wächst ungebremst: %d", len(l.m))
	}
}

// Beim Aufräumen fliegen abgelaufene Einträge, laufende Bremsen bleiben.
func TestLimiterEvictsExpiredOnly(t *testing.T) {
	l := newLimiter()
	l.max = 4
	if !l.allow("auth:busy", 1, time.Hour) {
		t.Fatal("erster Versuch")
	}
	old := time.Now().Add(-2 * time.Minute)
	for i := 0; i < 3; i++ {
		l.m[fmt.Sprintf("auth:old%d", i)] = &rateEntry{ts: []time.Time{old}, per: time.Minute}
	}
	l.allow("auth:new", 1, time.Hour)
	if _, ok := l.m["auth:old0"]; ok {
		t.Fatal("abgelaufener Eintrag nicht entfernt")
	}
	if l.allow("auth:busy", 1, time.Hour) {
		t.Fatal("laufende Bremse beim Aufräumen verloren")
	}
}

func TestRateKeyIPv6Prefix(t *testing.T) {
	a, b := rateKey("2001:db8:1:2::1"), rateKey("2001:db8:1:2:ffff::9")
	if a != b || a != "2001:db8:1:2::/64" {
		t.Fatalf("gleiches /64 muss gleich zählen: %q %q", a, b)
	}
	if rateKey("2001:db8:1:3::1") == a {
		t.Fatal("anderes /64 muss getrennt zählen")
	}
	if rateKey("192.0.2.7") != "192.0.2.7" || rateKey("kaputt") != "kaputt" {
		t.Fatal("IPv4/Unbekanntes bleibt unverändert")
	}
}
