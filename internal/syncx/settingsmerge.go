package syncx

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/domain"
)

// Einstellungen pro Feld zusammenführen: Ändert Rechner A das Farbschema und
// Rechner B gleichzeitig die Sprache, bleiben beide Änderungen. Jedes Feld
// der gemeinsamen Einstellungen (Schlüssel wie „theme“, „prefs.icons“,
// „prefs.more.simple“) hat seinen eigenen Änderungszeitpunkt
// (Payload.SettingsFieldAt, lokal domain.Data.SettingsFieldAt).
//
// Verträglichkeit: Ein Stand ohne Feldzeiten (ältere Version, oder seit dem
// Update nichts an den Einstellungen geändert) gilt für jedes Feld mit
// seinem Block-Zeitpunkt SettingsAt, also wie bisher als Ganzes. Fehlt eine
// Gruppe ganz (Prefs bzw. More nil = Stand einer älteren Version), zählt sie
// auf dieser Seite nicht; die andere Seite gibt den Wert.

const (
	grpTop   = ""
	grpPrefs = "prefs."
	grpMore  = "prefs.more."
)

func fieldGroup(k string) string {
	switch {
	case strings.HasPrefix(k, grpMore):
		return grpMore
	case strings.HasPrefix(k, grpPrefs):
		return grpPrefs
	}
	return grpTop
}

// flatSettings: die gemeinsamen Einstellungen je Feld als JSON. Felder mit
// Nullwert fehlen (omitempty), das ist gleichbedeutend mit dem Nullwert.
// groups sagt, welche Gruppen vorhanden sind.
func flatSettings(s SharedSettings) (vals map[string]json.RawMessage, groups map[string]bool) {
	vals, groups = map[string]json.RawMessage{}, map[string]bool{grpTop: true}
	raw, _ := json.Marshal(s)
	top := map[string]json.RawMessage{}
	_ = json.Unmarshal(raw, &top)
	prefs := top["prefs"]
	delete(top, "prefs")
	for k, v := range top {
		vals[k] = v
	}
	if len(prefs) == 0 || string(prefs) == "null" {
		return
	}
	groups[grpPrefs] = true
	pm := map[string]json.RawMessage{}
	_ = json.Unmarshal(prefs, &pm)
	more := pm["more"]
	delete(pm, "more")
	for k, v := range pm {
		vals[grpPrefs+k] = v
	}
	if len(more) == 0 || string(more) == "null" {
		return
	}
	groups[grpMore] = true
	mm := map[string]json.RawMessage{}
	_ = json.Unmarshal(more, &mm)
	for k, v := range mm {
		vals[grpMore+k] = v
	}
	return
}

// unflatSettings: Gegenstück zu flatSettings.
func unflatSettings(vals map[string]json.RawMessage, groups map[string]bool) SharedSettings {
	top, pm, mm := map[string]json.RawMessage{}, map[string]json.RawMessage{}, map[string]json.RawMessage{}
	for k, v := range vals {
		switch fieldGroup(k) {
		case grpMore:
			mm[strings.TrimPrefix(k, grpMore)] = v
		case grpPrefs:
			pm[strings.TrimPrefix(k, grpPrefs)] = v
		default:
			top[k] = v
		}
	}
	if groups[grpPrefs] {
		if groups[grpMore] {
			pm["more"], _ = json.Marshal(mm)
		}
		top["prefs"], _ = json.Marshal(pm)
	}
	raw, _ := json.Marshal(top)
	var out SharedSettings
	_ = json.Unmarshal(raw, &out)
	return out
}

// SettingsFields: die gemeinsamen Einstellungen je Feld (für den Store, der
// beim Speichern die geänderten Felder mit einer Zeit versieht).
func SettingsFields(s domain.Settings) map[string]json.RawMessage {
	v, _ := flatSettings(sharedSettings(s))
	return v
}

// baseKey: Zeit für alle Felder ohne eigenen Eintrag (beim ersten Stempeln
// der bisherige Block-Zeitpunkt, sonst verlören sie gegen jeden alten Stand).
const baseKey = "*"

// StampSettings: setzt die Feldzeiten nach einer lokalen Änderung von before
// nach after.
func StampSettings(fieldAt map[string]time.Time, blockAt time.Time, before, after map[string]json.RawMessage, now time.Time) map[string]time.Time {
	if fieldAt == nil {
		fieldAt = map[string]time.Time{baseKey: blockAt}
	}
	for k := range union(before, after) {
		if string(before[k]) != string(after[k]) {
			fieldAt[k] = now
		}
	}
	return fieldAt
}

func union(ms ...map[string]json.RawMessage) map[string]bool {
	out := map[string]bool{}
	for _, m := range ms {
		for k := range m {
			out[k] = true
		}
	}
	return out
}

// mergeSettings führt zwei Stände Feld für Feld zusammen (kommutativ).
func mergeSettings(a *Payload, b *Payload) (SharedSettings, time.Time, map[string]time.Time) {
	av, ag := flatSettings(a.Settings)
	bv, bg := flatSettings(b.Settings)
	base := func(p *Payload) time.Time {
		if p.SettingsFieldAt == nil {
			return p.SettingsAt // älterer Stand: Block-Zeitpunkt für jedes Feld
		}
		return p.SettingsFieldAt[baseKey]
	}
	at := func(p *Payload, k string) time.Time {
		if t, ok := p.SettingsFieldAt[k]; ok {
			return t
		}
		return base(p)
	}
	keys := union(av, bv)
	for _, p := range []*Payload{a, b} {
		for k := range p.SettingsFieldAt {
			if k != baseKey {
				keys[k] = true
			}
		}
	}
	vals, groups := map[string]json.RawMessage{}, map[string]bool{grpTop: true, grpPrefs: ag[grpPrefs] || bg[grpPrefs], grpMore: ag[grpMore] || bg[grpMore]}
	fieldAt := map[string]time.Time{}
	for k := range keys {
		g := fieldGroup(k)
		var v json.RawMessage
		var t time.Time
		switch {
		case ag[g] && !bg[g]:
			v, t = av[k], at(a, k)
		case bg[g] && !ag[g]:
			v, t = bv[k], at(b, k)
		default:
			// newer vergleicht bei gleicher Zeit den Inhalt: überall gleich
			v, t = pick(av[k], at(a, k), bv[k], at(b, k))
		}
		if len(v) > 0 {
			vals[k] = v
		}
		if !t.IsZero() {
			fieldAt[k] = t
		}
	}
	blockAt := a.SettingsAt
	if b.SettingsAt.After(blockAt) {
		blockAt = b.SettingsAt
	}
	if a.SettingsFieldAt == nil && b.SettingsFieldAt == nil {
		return unflatSettings(vals, groups), blockAt, nil // beide alt: bleibt Block
	}
	// Felder ohne Eintrag sind auf beiden Seiten Nullwert: es gilt die
	// spätere der beiden Grundzeiten.
	fieldAt[baseKey] = base(a)
	if base(b).After(fieldAt[baseKey]) {
		fieldAt[baseKey] = base(b)
	}
	return unflatSettings(vals, groups), blockAt, fieldAt
}

// StampPromoted: Felder, die früher nur lokal waren (promotedFields),
// bekommen einmal eine Feldzeit, wenn hier ein eigener Wert steht. Sonst
// gälte für sie die alte Grundzeit, und ein anderer Rechner mit leerem Wert
// gewänne, nur weil er seine Einstellungen zuletzt geändert hat. true =
// etwas geändert (Store speichern).
func StampPromoted(d *domain.Data, now time.Time) bool {
	vals := SettingsFields(d.Settings)
	changed := false
	for _, k := range promotedFields {
		if _, set := vals[k]; !set {
			continue
		}
		if _, ok := d.SettingsFieldAt[k]; ok {
			continue
		}
		if d.SettingsFieldAt == nil {
			d.SettingsFieldAt = map[string]time.Time{baseKey: d.SettingsUpdatedAt}
		}
		d.SettingsFieldAt[k] = now
		changed = true
	}
	return changed
}
