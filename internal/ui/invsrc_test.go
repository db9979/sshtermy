package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/liveinv"
)

// Hetzner-Quelle von Hand angelegt (Adresse auf einen Testserver gebogen),
// Abgleich übernimmt zwei Server, ein zweiter Abruf zieht eine geänderte
// Adresse nach und meldet einen verschwundenen Server.
func TestInvSourceFlow(t *testing.T) {
	a, st := rawTestApp(t)
	var mu sync.Mutex
	servers := []map[string]any{
		{"id": 1, "name": "web-1", "status": "running", "public_net": map[string]any{"ipv4": map[string]any{"ip": "203.0.113.1"}}, "datacenter": map[string]any{"location": map[string]any{"name": "fsn1"}}},
		{"id": 2, "name": "db-1", "status": "running", "public_net": map[string]any{"ipv4": map[string]any{"ip": "203.0.113.2"}}},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{"servers": servers, "meta": map[string]any{"pagination": map[string]any{"next_page": nil}}})
	}))
	defer srv.Close()

	src := liveinv.Source{ID: "s1", Kind: liveinv.Hetzner, Name: "Cloud", URL: srv.URL, Secret: "tok"}
	if err := a.isrcSave(src); err != nil {
		t.Fatal(err)
	}
	a.scr = scrImport
	a.openIsrc()
	if v := ansi.Strip(a.viewIsrc()); !strings.Contains(v, "Hetzner Cloud") || !strings.Contains(v, "noch nie abgerufen") {
		t.Fatalf("Liste:\n%s", v)
	}
	run := func(cmd tea.Cmd) {
		t.Helper()
		if cmd == nil {
			t.Fatal("kein Abruf")
		}
		m, ok := cmd().(isrcMsg)
		if !ok {
			t.Fatal("keine isrcMsg")
		}
		a.onIsrc(m)
	}
	run(a.updateIsrc(tea.KeyPressMsg{Code: tea.KeyEnter}))
	if a.isrc.mode != isrcReviewMode || len(a.isrc.items) != 2 {
		t.Fatalf("Abgleich: mode %d, %d Einträge, err %q", a.isrc.mode, len(a.isrc.items), a.isrc.err)
	}
	v := ansi.Strip(a.viewIsrcReview())
	if !strings.Contains(v, "2 neu") || !strings.Contains(v, "root@203.0.113.1") || !strings.Contains(v, "Cloud / fsn1") {
		t.Fatalf("Ansicht:\n%s", v)
	}
	// db-1 abwählen, web-1 übernehmen
	a.isrc.rsel = 0
	for i, it := range a.isrc.items {
		if it.ch.Item.Name == "db-1" {
			a.isrc.rsel = i
		}
	}
	a.updateIsrc(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	a.updateIsrc(tea.KeyPressMsg{Code: tea.KeyEnter})
	if len(st.Connections()) != 1 || st.Connections()[0].Alias != "web-1" || st.Connections()[0].Group != "Cloud / fsn1" {
		t.Fatalf("Verbindungen: %+v", st.Connections())
	}

	// zweiter Abruf: neue Adresse, db-1 bleibt abgewählt, web-1 weg? nein: geändert
	mu.Lock()
	servers[0]["public_net"] = map[string]any{"ipv4": map[string]any{"ip": "203.0.113.9"}}
	mu.Unlock()
	run(a.updateIsrc(tea.KeyPressMsg{Code: tea.KeyEnter}))
	var upd, ign bool
	for _, it := range a.isrc.items {
		switch {
		case it.ch.Op == liveinv.OpUpdate && it.on:
			upd = true
		case it.ch.Op == liveinv.OpAdd && it.ch.Ignored && !it.on:
			ign = true
		}
	}
	if !upd || !ign {
		t.Fatalf("zweiter Abgleich: %+v", a.isrc.items)
	}
	a.updateIsrc(tea.KeyPressMsg{Code: tea.KeyEnter})
	if h := st.Connections()[0].Host; h != "203.0.113.9" {
		t.Fatalf("Adresse nicht nachgezogen: %s", h)
	}

	// dritter Abruf: web-1 verschwunden → zum Löschen vorgeschlagen, abgewählt
	mu.Lock()
	servers = servers[1:]
	mu.Unlock()
	run(a.updateIsrc(tea.KeyPressMsg{Code: tea.KeyEnter}))
	var gone bool
	for _, it := range a.isrc.items {
		if it.ch.Op == liveinv.OpGone && !it.on && it.ch.Item.Name == "web-1" {
			gone = true
		}
	}
	if !gone {
		t.Fatalf("weg nicht gemeldet: %+v", a.isrc.items)
	}
	a.updateIsrc(tea.KeyPressMsg{Code: tea.KeyEscape})
	if len(st.Connections()) != 1 {
		t.Fatal("ohne Auswahl gelöscht")
	}
}

// Automatik „übernehmen“: neue Server ohne Rückfrage, Meldung statt Fenster.
func TestInvSourceAutoApply(t *testing.T) {
	a, st := rawTestApp(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"servers": []map[string]any{
			{"id": 5, "name": "auto-1", "status": "running", "public_net": map[string]any{"ipv4": map[string]any{"ip": "198.51.100.5"}}},
		}, "meta": map[string]any{"pagination": map[string]any{"next_page": nil}}})
	}))
	defer srv.Close()
	src := liveinv.Source{ID: "s2", Kind: liveinv.Hetzner, URL: srv.URL, Secret: "tok", Auto: liveinv.AutoApply}
	if err := a.isrcSave(src); err != nil {
		t.Fatal(err)
	}
	s, _ := a.isrcGet("s2")
	m := a.isrcFetch(s, true)().(isrcMsg)
	a.onIsrc(m)
	if len(st.Connections()) != 1 || st.Connections()[0].Alias != "auto-1" {
		t.Fatalf("nicht angelegt: %+v", st.Connections())
	}
	if a.scr == scrIsrc {
		t.Fatal("Automatik darf kein Fenster öffnen")
	}
	// noch einmal: nichts doppelt
	a.onIsrc(a.isrcFetch(s, true)().(isrcMsg))
	if len(st.Connections()) != 1 {
		t.Fatalf("doppelt angelegt: %d", len(st.Connections()))
	}
}

// Formular: Pflichtangaben je Art, gespeicherte Quelle ohne Klartext im Speicherordner.
func TestInvSourceForm(t *testing.T) {
	a, _ := rawTestApp(t)
	a.openIsrc()
	a.openIsrcForm(nil)
	f := a.form
	setChoice(t, f, "kind", "NetBox")
	if !f.get("pvetoken").hidden(f) || f.get("url").hidden(f) {
		t.Fatal("Felder für NetBox falsch ein-/ausgeblendet")
	}
	f.get("secret").in.SetValue("nbt_x.y")
	a.updateIsrcForm(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	if a.form == nil || !strings.Contains(a.form.err, "Adresse") {
		t.Fatalf("fehlende Adresse nicht gemeldet: %+v", a.form)
	}
	f.get("url").in.SetValue("netbox.invalid")
	cmd := a.updateIsrcForm(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	if a.form != nil || cmd == nil {
		t.Fatalf("nicht gespeichert: %v", a.form.err)
	}
	l := a.isrcList()
	if len(l) != 1 || l[0].Kind != liveinv.NetBox || l[0].URL != "netbox.invalid" || l[0].Name != "NetBox" || l[0].Auto != liveinv.AutoCheck {
		t.Fatalf("%+v", l)
	}
}
