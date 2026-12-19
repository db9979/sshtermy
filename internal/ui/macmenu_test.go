package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/appmenu"
	"github.com/db9979/sshtermy/internal/i18n"
)

func newMenuTestApp(t *testing.T) *App {
	a := newPaletteTestApp(t)
	a.pal = nil
	a.scr = scrManager
	a.intro = nil
	return a
}

// Jeder Eintrag der Mac-Menüleiste hat einen englischen Text, und die
// Kürzel stimmen mit der Tastenbelegung überein.
func TestMacMenuTitlesAndKeys(t *testing.T) {
	a := newMenuTestApp(t)
	for _, it := range flatMenu(a.MacMenu()) {
		if it.ID != "" && !i18n.Has(it.Title) {
			t.Errorf("Menüeintrag %q (%s) ohne englischen Text", it.Title, it.ID)
		}
	}
	got := map[string]string{}
	for _, it := range flatMenu(appmenu.Clean(a.MacMenu())) {
		if k, _ := it.Shortcut(); k != "" {
			got[it.ID+it.Role] = appmenu.Label(k)
		}
	}
	for id, want := range map[string]string{
		"new_tab":            "⌘N",
		"close_tab":          "⌘W",
		"settings":           "⌘,",
		appmenu.RoleQuit:     "⌘Q",
		"help":               "F1",
		"manager":            "F10",
		"detach":             "⇧F10",
		appmenu.RolePaste:    "⌘V",
		appmenu.RoleMinimize: "⌘M",
	} {
		if got[id] != want {
			t.Errorf("%s: Kürzel %q, will %q", id, got[id], want)
		}
	}
	// Alt+H (Befehl erklären) kollidiert mit ⌘H (Ausblenden): kein Kürzel
	if k := got[string(actExplain)]; k != "" {
		t.Errorf("Befehl erklären zeigt %q trotz ⌘H", k)
	}

	// eigene Belegung: das Menü folgt
	a.keys = newKeymap(map[string]string{string(actNewTab): "alt+b"})
	for _, it := range flatMenu(a.MacMenu()) {
		if it.ID == string(actNewTab) && appmenu.Label(it.Key) != "⌘B" {
			t.Errorf("Neuer Tab nach Umbelegen: %q", it.Key)
		}
	}
}

func TestMacMenuEnglish(t *testing.T) {
	i18n.Set(i18n.EN)
	defer i18n.Set(i18n.DE)
	a := newMenuTestApp(t)
	m := a.MacMenu()
	if m[1].Title != "File" || m[len(m)-1].Title != "Help" {
		t.Errorf("Menüs: %q … %q", m[1].Title, m[len(m)-1].Title)
	}
}

// Die Leiste geht nur bei Änderungen neu ans Fenster.
func TestMacMenuPublish(t *testing.T) {
	a := newMenuTestApp(t)
	n := 0
	a.SetMenuHook(func([]appmenu.Menu) { n++ })
	a.publishMenu()
	if n != 1 {
		t.Fatalf("Leiste %d-mal gesetzt", n)
	}
	i18n.Set(i18n.EN)
	defer i18n.Set(i18n.DE)
	a.Update(tea.KeyPressMsg{Code: 'x'})
	if n != 2 {
		t.Errorf("Sprachwechsel: Leiste %d-mal gesetzt", n)
	}
}

func TestMacMenuClicks(t *testing.T) {
	a := newMenuTestApp(t)
	a.menuMsg("settings")
	if a.pal == nil || a.pal.menu != "settings" {
		t.Fatal("Einstellungen … öffnet nicht die Einstellungen")
	}
	a.menuMsg(string(actAbout))
	if a.pal != nil || a.modal == nil {
		t.Fatal("Über sshTermy: kein Dialog")
	}
	// offener Dialog: Eintrag wirkt wie seine Taste, ersetzt ihn nicht
	m := a.modal
	cmd := a.menuMsg(string(actHelp))
	if a.modal != m || cmd == nil {
		t.Error("Hilfe hat den offenen Dialog ersetzt")
	}
	if k, ok := cmd().(tea.KeyPressMsg); !ok || k.String() != "f1" {
		t.Errorf("Hilfe als Taste: %v", cmd())
	}
	// gesperrt: nichts
	a.modal = nil
	a.scr = scrUnlock
	if a.menuMsg("settings"); a.pal != nil {
		t.Error("Menü öffnet etwas vor dem Entsperren")
	}
}

func flatMenu(ms []appmenu.Menu) []appmenu.Item {
	var out []appmenu.Item
	for _, m := range ms {
		out = append(out, m.Items...)
	}
	return out
}
