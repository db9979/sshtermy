package appmenu

import "testing"

func TestLabel(t *testing.T) {
	for k, want := range map[string]string{
		"alt+n":       "⌘N",
		"alt+shift+t": "⇧⌘T",
		"f10":         "F10",
		"shift+f10":   "⇧F10",
		"ctrl+q":      "⌃Q",
		"cmd+,":       "⌘,",
		"ctrl+cmd+f":  "⌃⌘F",
		"opt+cmd+h":   "⌥⌘H",
		"g":           "",
		"ctrl+space":  "",
		"alt+enter":   "",
		"":            "",
	} {
		if got := Label(k); got != want {
			t.Errorf("Label(%q) = %q, will %q", k, got, want)
		}
	}
}

func TestCleanDropsConflicts(t *testing.T) {
	menus := []Menu{
		{Title: "App", Role: MenuApp, Items: []Item{
			{Title: "Quit", Role: RoleQuit},
			{Title: "Hide", Role: RoleHide},
		}},
		{Title: "Ablage", Items: []Item{
			Separator(),
			{ID: "new_tab", Title: "Neuer Tab", Key: "alt+n"},
			{ID: "x", Title: "Kollidiert mit ⌘Q", Key: "alt+q"},
			{ID: "y", Title: "Kollidiert mit ⌘H", Key: "alt+h"},
			Separator(),
			Separator(),
			{ID: "z", Title: "Doppelt", Key: "alt+n"},
			{ID: "g", Title: "Nur Buchstabe", Key: "g"},
			Separator(),
		}},
	}
	got := Clean(menus)[1].Items
	if len(got) != 6 {
		t.Fatalf("Einträge = %d: %+v", len(got), got)
	}
	if got[0].Key != "alt+n" {
		t.Errorf("⌘N fehlt: %+v", got[0])
	}
	for _, i := range []int{1, 2, 4, 5} {
		if got[i].Key != "" {
			t.Errorf("Eintrag %d (%s) behält Taste %q", i, got[i].Title, got[i].Key)
		}
	}
	if !got[3].IsSeparator() {
		t.Errorf("doppelter Trennstrich nicht zusammengefasst: %+v", got)
	}
}
