package ui

import (
	"strings"
	"testing"
)

// Die Hilfe (F1) im Terminal bleibt innerhalb des Tab-Rahmens: ihr unterer
// Rand liegt über der Rahmenzeile „┗━━“, nicht auf oder unter ihr.
func TestHelpInsideTerminalFrame(t *testing.T) {
	for _, sz := range [][2]int{{120, 36}, {100, 30}, {80, 24}} {
		g := newGold(t, "de", sz[0], sz[1], true)
		g.session("web-01", termOut)
		g.keys("f1")
		lines := strings.Split(strings.TrimRight(g.screen(), "\n"), "\n")
		frame, box := -1, -1
		for i, l := range lines {
			if strings.HasPrefix(l, "┗") {
				frame = i
			}
			if strings.Contains(l, "└─") {
				box = i
			}
		}
		if frame < 0 || box < 0 || box >= frame {
			t.Errorf("%dx%d: Hilfe-Rand Zeile %d, Tab-Rahmen Zeile %d", sz[0], sz[1], box, frame)
		}
	}
}

func footerHas(keys [][2]string, k string) bool {
	for _, x := range keys {
		if x[0] == k {
			return true
		}
	}
	return false
}

// Schmale Fenster: Speichern, Esc, Manager und Hilfe bleiben, Unwichtiges
// fällt zuerst weg.
func TestFooterPriority(t *testing.T) {
	a := &App{keys: newKeymap(nil), s: NewStyles(Nacht)}
	form := [][2]string{{"Tab", "weiter"}, {"←/→", "wählen"}, {"Strg+T", "testen"}, {"Strg+S", "speichern"}, {"Esc", "abbrechen"}}
	a.w = 60
	got := a.fitFooter(form)
	if !footerHas(got, "Strg+S") || !footerHas(got, "Esc") || footerHas(got, "←/→") {
		t.Errorf("Formular 60 Spalten: %v", got)
	}
	term := [][2]string{{"Strg+Space", "Befehle"}, {"F2", "Ziel"}, {"F3", "KI"}, {"F4", "Tunnel"}, {"F5", "Dateien"},
		{"F6", "Host"}, {"F9", "Schnell"}, {"F10", "Manager"}, {"F1", "Hilfe"}, {"Shift+F9", "erklären"},
		{"Strg+F", "Suche"}, {"Strg+T", "Teilen"}, {"Shift+F10", "Fenster"}, {"Strg+Q", "beenden"}}
	a.w = 80
	got = a.fitFooterAs(term, true)
	for _, k := range []string{"F1", "F9", "F10"} {
		if !footerHas(got, k) {
			t.Errorf("Terminal 80 Spalten: %s fehlt (%v)", k, got)
		}
	}
	if footerHas(got, "⇧F9") || footerHas(got, "Strg+Q") {
		t.Errorf("Terminal 80 Spalten: Unwichtiges vor F9/F10 behalten (%v)", got)
	}
	// lange Beschreibungen werden vor dem Weglassen gekürzt
	if d := shortDesc("Vorschlag übernehmen"); d != "Vorschlag" {
		t.Errorf("shortDesc = %q", d)
	}
	if d := shortDesc("Tab schließen"); d != "Tab schließen" {
		t.Errorf("shortDesc = %q", d)
	}
}

// Tastenkürzel-Bildschirm: die Tasten stehen in einer Spalte, auch hinter
// der längsten Bezeichnung.
func TestKeysColumnAligned(t *testing.T) {
	g := newGold(t, "de", 120, 40, true)
	g.a.openKeys()
	col := func(label, key string) int {
		for _, l := range strings.Split(g.screen(), "\n") {
			if strings.Contains(l, label) {
				return len([]rune(l[:strings.Index(l, key)]))
			}
		}
		t.Fatalf("%q nicht im Bild", label)
		return 0
	}
	if a, b := col(" Hilfe ", "F1"), col("Vorgang über mehrere Fenster", "Alt+V"); a != b {
		t.Errorf("Tastenspalte uneinheitlich: %d / %d", a, b)
	}
}

// Manager unter mgrDetailMinW Spalten: keine Detailspalte, die Liste nutzt
// die ganze Breite.
func TestManagerNarrowHidesDetail(t *testing.T) {
	g := newGold(t, "de", mgrDetailMinW-1, 24, true)
	if out := g.screen(); strings.Contains(out, "│ Pfad") || strings.Contains(strings.ToLower(out), "in diesem ordner") {
		t.Errorf("Detailspalte trotz schmalem Fenster:\n%s", out)
	}
	g = newGold(t, "de", 100, 24, true)
	if out := g.screen(); !strings.Contains(strings.ToLower(out), "in diesem ordner") {
		t.Errorf("Detailspalte fehlt bei 100 Spalten:\n%s", out)
	}
}
