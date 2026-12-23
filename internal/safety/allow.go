package safety

import "strings"

// „Immer erlauben“ (Agent-Modus): gemerkte Befehlsmuster je Verbindung,
// z. B. `systemctl status *`. Ein Muster gibt nur einfache Befehle frei:
// Ketten, Umleitungen und eingebettete Befehle (; && || | > < ` $( ) passen
// nie, auch nicht zu `*`. Gefahren- und Geheimnis-Regeln prüft der Aufrufer
// vorher; sie gehen immer vor.

// shellMeta: Zeichen, mit denen aus einem Befehl mehrere werden.
const shellMeta = ";&|<>`$()\n\r\\"

// AllowSimple: kann ein Muster diesen Befehl überhaupt freigeben?
func AllowSimple(cmd string) bool {
	cmd = strings.TrimSpace(cmd)
	return cmd != "" && !strings.ContainsAny(cmd, shellMeta)
}

// AllowPatternOK: ist das Muster brauchbar? Es muss mit einem festen Wort
// beginnen und darf keine Shell-Zeichen enthalten.
func AllowPatternOK(p string) bool {
	p = normSpace(p)
	if p == "" || strings.ContainsAny(p, shellMeta) {
		return false
	}
	first := strings.Fields(p)[0]
	return !strings.Contains(first, "*") && !strings.Contains(first, "?")
}

// AllowMatch: passt der Befehl zum Muster? `*` steht für beliebig viel
// (auch nichts), sonst zählt jedes Zeichen; Leerraum ist egal.
func AllowMatch(pattern, cmd string) bool {
	if !AllowPatternOK(pattern) || !AllowSimple(cmd) {
		return false
	}
	return globMatch(normSpace(pattern), normSpace(cmd))
}

// AllowAny: passt der Befehl zu einem der Muster? Gibt das Muster zurück.
func AllowAny(patterns []string, cmd string) (string, bool) {
	for _, p := range patterns {
		if AllowMatch(p, cmd) {
			return p, true
		}
	}
	return "", false
}

// AllowSuggest: Vorschlag für ein Muster aus einem Befehl. Die ersten zwei
// Wörter bleiben, der Rest wird `*` (`systemctl status nginx` →
// `systemctl status *`); mit sudo davor drei.
func AllowSuggest(cmd string) string {
	f := strings.Fields(cmd)
	keep := 2
	if len(f) > 0 && f[0] == "sudo" {
		keep = 3
	}
	if len(f) <= keep {
		return strings.Join(f, " ")
	}
	for i := 1; i < keep; i++ {
		if strings.HasPrefix(f[i], "-") { // `ls -la /x` → `ls *`
			keep = i
			break
		}
	}
	return strings.Join(f[:keep], " ") + " *"
}

func normSpace(s string) string { return strings.Join(strings.Fields(s), " ") }

// globMatch: nur `*`, ohne Rückverfolgung über alle Möglichkeiten (gierig mit
// Merken der letzten Stelle, reicht für ein Zeichen als Joker).
func globMatch(p, s string) bool {
	pi, si, star, mark := 0, 0, -1, 0
	for si < len(s) {
		switch {
		case pi < len(p) && p[pi] == '*':
			star, mark = pi, si
			pi++
		case pi < len(p) && p[pi] == s[si]:
			pi++
			si++
		case star >= 0:
			pi, mark = star+1, mark+1
			si = mark
		default:
			return false
		}
	}
	for pi < len(p) && p[pi] == '*' {
		pi++
	}
	return pi == len(p)
}
