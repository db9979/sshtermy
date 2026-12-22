package ui

import (
	"fmt"
	"runtime"
	"strings"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
)

func keysOf(s string) string {
	var out []string
	for _, k := range ktFindKeys(s) {
		out = append(out, s[k.From:k.To])
	}
	return strings.Join(out, " ")
}

// Tasten im Fließtext werden erkannt, gewöhnliche Wörter nicht.
func TestKeyTextFinds(t *testing.T) {
	for in, want := range map[string]string{
		"8 offene Punkte zu bestätigen (p, dann o)":            "p o",
		"t = neuer Tunnel · Klick = bearbeiten/löschen":        "t",
		"danach erneut F6 s, x bricht ab":                      "F6 s x",
		"Logs laufen · Strg+C beendet":                         "Strg+C",
		"Esc und weiterarbeiten":                               "Esc",
		"↑↓ select · Enter spend point · Tab ask AI":           "↑↓ Enter Tab",
		"Host %d–%d von %d · ←/→ weitere":                      "← →",
		"Neuer Versuch in %d s (Versuch %d von %d)":            "",
		"z. B. (?i)acme switch":                                "",
		"%d jump host(s) not found":                            "",
		"a folder cannot be inside itself":                     "",
		"Diff %s · %s → %s":                                    "",
		"Tab schließen":                                        "",
		"%s: Sitzung beendet, Tab geschlossen":                 "",
		"Disk: I/O errors or retries":                          "",
		"Lade v":                                               "",
		"Platte r/w /s":                                        "",
		"No hosts selected (Space, g = whole folder, a = all)": "Space g a",
		"Pos1/Ende":                          "Pos1/Ende",
		"Timeout (s)":                        "",
		"↓ 5.1 MB/s · Bilder/s":              "",
		"[x] switch-core · [c] Farben":       "",
		"In den Einstellungen (e) eintragen": "e",
		"in /var/folders/gn/T/Test.de":       "",
		"Strg+G/F/T in vim":                  "Strg+G F T",
		"⇧F10 holt den Tab":                  "⇧F10",
	} {
		if got := keysOf(in); got != want {
			t.Errorf("%q: %q, erwartet %q", in, got, want)
		}
	}
}

// Leerzeichen neben dem Knopf bleiben, „ = “ entfällt.
func TestKeyTextWidth(t *testing.T) {
	plain := func(s string) string { return ansi.Strip(keyText(keyCapStyle.UnsetPadding(), s)) }
	if got := plain("t = neuer Tunnel"); got != " t  neuer Tunnel" {
		t.Fatalf("%q", got)
	}
	if got := plain("Stand · r aktualisieren"); got != "Stand ·  r  aktualisieren" {
		t.Fatalf("%q", got)
	}
	if got := plain("x"); got != " x " {
		t.Fatalf("%q", got)
	}
}

// Jede Taste, die eine Ansicht im Text nennt, steht als Knopf da (fett,
// Akzentfarbe oder Knopf-Grund). Geprüft werden die Golden-Ansichten ohne
// Überlagerung (abgedunkelter Hintergrund) und ohne Server-Ausgabe.
func TestKeysShownAsButtons(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("wie TestGolden: Pfade und Tastennamen je System verschieden")
	}
	skipCase := map[string]bool{"palette": true, "palette-filter": true, "help-manager": true, "tour": true,
		"terminal-split": true, "terminal-split-main": true, "terminal-split-zoom": true, "terminal-layout": true}
	allowed := []string{
		"⇧⏎ = ", // Platzhalter im Eingabefeld (kann keine Farben)
		"nginx.service", "Linux web-0", "deploy@web-0", "Loaded:", "Active:",
	}
	for _, lang := range []string{i18n.DE, i18n.EN} {
		for _, c := range goldenCases {
			if skipCase[c.name] {
				continue
			}
			t.Run(c.name+"."+lang, func(t *testing.T) {
				g := newGold(t, lang, c.w, c.h, !c.empty)
				c.setup(g)
				for _, miss := range unmarkedKeys(g.a, g.a.View().Content) {
					ok := false
					for _, a := range allowed {
						ok = ok || strings.Contains(miss, a)
					}
					if !ok {
						t.Errorf("Taste ohne Knopf: %s", miss)
					}
				}
			})
		}
	}
}

// unmarkedKeys: Zeilen (ohne die letzte, die Fußzeile) mit einer erkannten
// Taste, deren erste Zelle weder fett noch in Akzentfarbe noch auf
// Knopf-Grund steht.
func unmarkedKeys(a *App, view string) []string {
	lines := uv.NewStyledString(view).Lines(ansi.GraphemeWidth)
	acc, s2 := fmt.Sprint(a.s.T.Accent), fmt.Sprint(a.s.T.Surface2)
	var out []string
	for y, l := range lines {
		if y == len(lines)-1 {
			continue
		}
		var txt strings.Builder
		var idx []int // Byte → Zelle
		for x := 0; x < len(l); x++ {
			c := l[x]
			if c.Width == 0 {
				continue
			}
			if c.Content == "" {
				txt.WriteString(" ")
				idx = append(idx, x)
				continue
			}
			for range len(c.Content) {
				idx = append(idx, x)
			}
			txt.WriteString(c.Content)
		}
		s := txt.String()
		for _, sp := range ktFindKeys(s) {
			if sp.From >= len(idx) {
				continue
			}
			c := l[idx[sp.From]]
			if c.Style.Attrs&uv.AttrBold != 0 || fmt.Sprint(c.Style.Bg) == s2 || fmt.Sprint(c.Style.Fg) == acc {
				continue
			}
			out = append(out, fmt.Sprintf("[%s] %s", s[sp.From:sp.To], strings.TrimSpace(s)))
		}
	}
	return out
}

// Hinweiszeilen in Textfenstern (Steckbrief, Inventar, Schlüssel …) zeigen
// ihre Tasten als Knöpfe, die Datenzeilen bleiben unberührt.
func TestTextModalHintKeys(t *testing.T) {
	g := newGold(t, i18n.DE, 120, 32, true)
	m := textModal("Inventar", []string{"a b c", "", keyHint("c kopieren · e als CSV speichern · nur lesend")})
	g.a.modal = m
	for _, miss := range unmarkedKeys(g.a, m.textView(g.a.s, 120, 32)) {
		if !strings.Contains(miss, "a b c") {
			t.Errorf("Taste ohne Knopf: %s", miss)
		}
	}
	if strings.Contains(m.textView(g.a.s, 120, 32), hintMark) {
		t.Error("Markierung sichtbar")
	}
}
