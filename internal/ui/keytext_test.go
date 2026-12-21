package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func keysOf(s string) string {
	var out []string
	for _, k := range ktFindKeys(s) {
		out = append(out, s[k.from:k.to])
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
		"Pos1/Ende":         "Pos1/Ende",
		"⇧F10 holt den Tab": "⇧F10",
	} {
		if got := keysOf(in); got != want {
			t.Errorf("%q: %q, erwartet %q", in, got, want)
		}
	}
}

// Ein Leerzeichen neben dem Knopf geht im Polster auf, „ = “ entfällt.
func TestKeyTextWidth(t *testing.T) {
	plain := func(s string) string { return ansi.Strip(keyText(keyCapStyle.UnsetPadding(), s)) }
	if got := plain("t = neuer Tunnel"); got != " t neuer Tunnel" {
		t.Fatalf("%q", got)
	}
	if got := plain("Esc bricht ab"); got != " Esc bricht ab" {
		t.Fatalf("%q", got)
	}
	if got := plain("x"); got != " x " {
		t.Fatalf("%q", got)
	}
}
