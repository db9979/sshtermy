package ui

// Tasten im Fließtext als Knöpfe: „p, dann o“, „Esc bricht ab“,
// „t = neuer Tunnel“ oder „Strg+C beendet“ zeigen jede Taste so wie die
// Fußzeile (eigener Grund, Akzentfarbe, fett), damit man auf einen Blick
// sieht, was man drücken kann. Das Fenster malt den Grund als runden Chip.
//
// Erkannt werden nur Dinge, die sicher Tasten sind: F1–F12, Esc, ⏎,
// Leertaste, Pfeile, Bild↑/↓, Pos1, Entf, Rücktaste, Kombinationen mit
// Strg/Ctrl/Alt/Shift/⇧/⌘ und einzelne Kleinbuchstaben, die frei stehen
// („x bricht ab“, „(p, dann o)“, „j/n“). Nicht: „z. B.“, „5 s“, „a tab“.
// Server-Ausgabe läuft nie hier durch.

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
)

// keyCapStyle: Grund und Farbe der Tasten-Knöpfe im Text. Wird mit dem
// Theme gesetzt (theme.go), damit auch Funktionen ohne App ihn kennen.
var keyCapStyle = lipgloss.NewStyle().Bold(true).Padding(0, 1)

// ktSpan: Taste im Text, Bytebereich [from, to). eq: dahinter stand
// „ = “ (wird zu einem Leerzeichen, der Knopf trennt schon).
type ktSpan struct {
	from, to int
	eq       bool
}

var textKeyNames = []string{
	"Bild↑", "Bild↓", "PgUp", "PgDn", "Pos1", "Leertaste", "Rücktaste", "Backspace",
	"Esc", "Entf", "⏎", "↑↓", "←→", "↑", "↓", "←", "→",
	"F10", "F11", "F12", "F1", "F2", "F3", "F4", "F5", "F6", "F7", "F8", "F9",
}

var textKeyMods = []string{"Strg+", "Ctrl+", "Alt+", "Shift+", "Cmd+", "⌘+", "⌘", "⇧"}

// keyAfterMod: was hinter Strg+/Alt+ stehen darf (benannte Taste,
// Plus/Minus/Klick oder ein Zeichen).
var textKeyAfterMod = []string{"Leertaste", "Space", "Enter", "Tab", "Klick", "Click", "Plus", "Minus", "Ende", "End", "Home", "Del"}

func ktWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// ktBoundaryBefore: darf direkt vor einer Taste stehen.
func ktBoundaryBefore(s string, i int) bool {
	if i == 0 {
		return true
	}
	r, _ := utf8.DecodeLastRuneInString(s[:i])
	return !ktWordRune(r) && r != '-' && r != '%' && r != '.' && r != '\'' && r != '’' && r != '+' && r != '\\' && r != '$' && r != '@' && r != '#' && r != '~' && r != '?' && r != '–' && r != '…'
}

// ktBoundaryAfter: darf direkt nach einer Taste stehen.
func ktBoundaryAfter(s string, j int) bool {
	if j >= len(s) {
		return true
	}
	r, _ := utf8.DecodeRuneInString(s[j:])
	if ktWordRune(r) || r == '-' || r == '\'' || r == '’' || r == '_' || r == '@' || r == '(' || r == '+' || r == '–' || r == '%' {
		return false
	}
	if r == '.' || r == ':' {
		// „z. B.“, „e.g.“, „i.e.“, „F6 › s.“ am Satzende ist selten eine
		// Taste allein; benannte Tasten dürfen vor einem Punkt stehen.
		return false
	}
	return true
}

// ktPrevIsNumber: „5 s“, „10 m“ sind Einheiten, keine Tasten.
func ktPrevIsNumber(s string, i int) bool {
	t := strings.TrimRight(s[:i], " ")
	if len(t) == len(s[:i]) || t == "" {
		return false
	}
	w := t[strings.LastIndexAny(t, " (")+1:]
	if len(w) >= 2 && w[0] == 'F' && strings.Trim(w[1:], "0123456789") == "" {
		return false // „F6 s“: Taste nach Taste
	}
	r, _ := utf8.DecodeLastRuneInString(t)
	if unicode.IsDigit(r) || r == '%' {
		return true
	}
	// „%d h“, „%s s“: Platzhalter für eine Zahl.
	return strings.HasPrefix(w, "%")
}

// ktFindKeys sucht die Tasten in einem Text (ohne Escape-Folgen).
func ktFindKeys(s string) []ktSpan {
	var out []ktSpan
	for i := 0; i < len(s); {
		if !ktBoundaryBefore(s, i) {
			_, n := utf8.DecodeRuneInString(s[i:])
			i += n
			continue
		}
		if j := ktMatchKey(s, i); j > i {
			sp := ktSpan{from: i, to: j}
			if strings.HasPrefix(s[j:], " = ") {
				sp.eq = true
			}
			out = append(out, sp)
			i = j
			continue
		}
		_, n := utf8.DecodeRuneInString(s[i:])
		i += n
	}
	return out
}

// ktMatchKey: Ende der Taste, die bei i beginnt, sonst i.
func ktMatchKey(s string, i int) int {
	rest := s[i:]
	// Kombination: Strg+C, Alt+⏎, ⇧F10, Strg+Klick, ⌘+K.
	j := i
	for {
		hit := false
		for _, m := range textKeyMods {
			if strings.HasPrefix(s[j:], m) && len(s) > j+len(m) {
				j += len(m)
				hit = true
				break
			}
		}
		if !hit {
			break
		}
	}
	if j > i {
		for _, w := range append(append([]string{}, textKeyNames...), textKeyAfterMod...) {
			if strings.HasPrefix(s[j:], w) && ktBoundaryAfterNamed(s, j+len(w)) {
				return j + len(w)
			}
		}
		r, n := utf8.DecodeRuneInString(s[j:])
		if r != ' ' && r != utf8.RuneError && !unicode.IsSpace(r) && ktBoundaryAfterNamed(s, j+n) {
			return j + n
		}
		return i
	}
	for _, w := range textKeyNames {
		if strings.HasPrefix(rest, w) && ktBoundaryAfterNamed(s, i+len(w)) {
			if isLoneArrow(w) && !arrowContext(s, i, i+len(w)) {
				return i
			}
			end := i + len(w)
			// „Pos1/Ende“: Ende gehört dazu.
			if w == "Pos1" && strings.HasPrefix(s[end:], "/Ende") && ktBoundaryAfterNamed(s, end+len("/Ende")) {
				return end + len("/Ende")
			}
			return end
		}
	}
	// Enter, Space, Tab und Großbuchstaben (X, V) sind auch gewöhnliche
	// Wörter („Tab schließen“, „Enter the name“): nur in Tastenlisten.
	for _, w := range []string{"Enter", "Space", "Tab"} {
		if strings.HasPrefix(rest, w) && ktBoundaryAfterNamed(s, i+len(w)) && ktListContext(s, i, i+len(w), w != "Tab") &&
			(w != "Tab" || !strings.HasSuffix(strings.TrimRight(s[:i], " "), ",")) {
			return i + len(w)
		}
	}
	r, n := utf8.DecodeRuneInString(rest)
	if i >= 2 && s[i-1] == '(' {
		if p, _ := utf8.DecodeLastRuneInString(s[:i-1]); ktWordRune(p) {
			return i // „Host(s)“, „HTTP(S)“
		}
	}
	if r >= 'A' && r <= 'Z' && r != 'I' && !strings.HasSuffix(s[:i], "I/") && ktBoundaryAfter(s, i+n) && ktListContext(s, i, i+n, r != 'A') {
		return i + n
	}
	// Einzelner Kleinbuchstabe, frei stehend.
	if r >= 'a' && r <= 'z' && ktBoundaryAfter(s, i+n) && !ktPrevIsNumber(s, i) {
		after := s[i+n:]
		if strings.HasPrefix(s[i:], "r/w") || (r == 'w' && strings.HasSuffix(s[:i], "r/")) {
			return i // „r/w“ = lesen/schreiben
		}
		if i >= 1 && s[i-1] == '/' && (i == 1 || s[i-2] == ' ') {
			return i // „/s“ = pro Sekunde
		}
		if r == 'v' && after == "" {
			return i // „Lade v“ + Versionsnummer
		}
		if r == 'a' {
			// englisches „a“: nur mit klarem Tasten-Zusammenhang.
			if !(strings.HasPrefix(after, " = ") || strings.HasPrefix(after, ")") || strings.HasPrefix(after, ",") || strings.HasPrefix(after, "/") || after == "" || ktKeyContext(s, i)) {
				return i
			}
		}
		return i + n
	}
	return i
}

// ktListContext: steht das Wort wie in einer Tastenliste? Davor „·“, „(“,
// „,“ oder „/“ (bei start auch der Textanfang), dahinter „ = “ oder ein
// kleingeschriebenes Wort, ein Trenner oder das Ende.
func ktListContext(s string, i, j int, start bool) bool {
	t := strings.TrimRight(s[:i], " ")
	before := false
	switch {
	case t == "":
		before = start
	default:
		r, _ := utf8.DecodeLastRuneInString(t)
		before = r == '·' || r == '(' || r == ',' || r == '/' || strings.HasSuffix(t, "press") || strings.HasSuffix(t, "drücken")
	}
	if !before {
		return false
	}
	after := s[j:]
	if after == "" || strings.HasPrefix(after, " = ") || strings.HasPrefix(after, ")") || strings.HasPrefix(after, ",") || strings.HasPrefix(after, "/") || strings.HasPrefix(after, " ·") {
		return true
	}
	if !strings.HasPrefix(after, " ") {
		return false
	}
	w := strings.TrimLeft(after, " ")
	r, _ := utf8.DecodeRuneInString(w)
	if !unicode.IsLower(r) {
		return false
	}
	for _, no := range []string{"it ", "the ", "a ", "an ", "your ", "this ", "that ", "below "} {
		if strings.HasPrefix(w, no) {
			return false
		}
	}
	return true
}

func isLoneArrow(w string) bool { return w == "←" || w == "→" || w == "↑" || w == "↓" }

// arrowContext: ein einzelner Pfeil ist nur eine Taste neben einem
// anderen Pfeil („←/→“, „← →“) oder vor „ = “; sonst „A → B“ im Satz.
func arrowContext(s string, i, j int) bool {
	if strings.HasPrefix(s[j:], " = ") {
		return true
	}
	isArrow := func(r rune) bool { return r == '←' || r == '→' || r == '↑' || r == '↓' }
	b := strings.TrimRight(s[:i], " /")
	if r, _ := utf8.DecodeLastRuneInString(b); isArrow(r) {
		return true
	}
	a := strings.TrimLeft(s[j:], " /")
	if r, _ := utf8.DecodeRuneInString(a); isArrow(r) {
		return true
	}
	return false
}

// ktKeyContext: davor steht „dann“, „then“, „Taste“, „key“, „F6“, „›“
// oder ein Trenner – dann ist auch „a“/„o“ eine Taste.
func ktKeyContext(s string, i int) bool {
	t := strings.TrimRight(s[:i], " ")
	for _, w := range []string{"dann", "then", "Taste", "key", "press", "drücken", "›", "·", "(", "F1", "F2", "F3", "F4", "F5", "F6", "F7", "F8", "F9", "F10", "F11", "F12", "/"} {
		if strings.HasSuffix(t, w) {
			return true
		}
	}
	return false
}

// ktBoundaryAfterNamed: nach benannten Tasten darf auch ein Satzpunkt stehen.
func ktBoundaryAfterNamed(s string, j int) bool {
	if j >= len(s) {
		return true
	}
	r, _ := utf8.DecodeRuneInString(s[j:])
	return !ktWordRune(r) && r != '-' && r != '_' && r != '+' && r != '…' && r != '–'
}

// keyText zeigt text in style und jede Taste darin als Knopf.
// Texte mit Escape-Folgen (schon gefärbt) bleiben, wie sie sind.
func keyText(style lipgloss.Style, text string) string {
	if strings.Contains(text, "\x1b") {
		return style.Render(text)
	}
	spans := ktFindKeys(text)
	if len(spans) == 0 {
		return style.Render(text)
	}
	key := keyCapStyle
	// Der Knopf hat links und rechts ein Feld Polster; ein Leerzeichen
	// daneben geht darin auf, damit die Zeile kaum breiter wird.
	var b strings.Builder
	plain := style.UnsetPadding().UnsetMargins().UnsetWidth().UnsetMaxWidth().UnsetBorderStyle().
		UnsetBorderTop().UnsetBorderBottom().UnsetBorderLeft().UnsetBorderRight()
	pos := 0
	for _, sp := range spans {
		from := sp.from
		if from > pos && text[from-1] == ' ' {
			from--
		}
		if from > pos {
			b.WriteString(ktRenderLines(plain, text[pos:from]))
		}
		b.WriteString(key.Render(text[sp.from:sp.to]))
		pos = sp.to
		switch {
		case sp.eq:
			pos += len(" = ")
		case pos < len(text) && text[pos] == ' ':
			pos++
		}
	}
	if pos < len(text) {
		b.WriteString(ktRenderLines(plain, text[pos:]))
	}
	if ktHasLayout(style) {
		return style.Render(b.String())
	}
	return b.String()
}

// ktRenderLines färbt jede Zeile einzeln, Zeilenumbrüche bleiben.
func ktRenderLines(st lipgloss.Style, s string) string {
	if !strings.Contains(s, "\n") {
		return st.Render(s)
	}
	parts := strings.Split(s, "\n")
	for i, p := range parts {
		if p != "" {
			parts[i] = st.Render(p)
		}
	}
	return strings.Join(parts, "\n")
}

// ktHasLayout: hat der Stil Breite, Polster, Rand oder Ausrichtung, die um
// den ganzen Text gelegt werden müssen?
func ktHasLayout(st lipgloss.Style) bool {
	t, r, bo, l := st.GetPadding()
	mt, mr, mb, ml := st.GetMargin()
	return st.GetWidth() > 0 || st.GetMaxWidth() > 0 || st.GetHeight() > 0 ||
		t+r+bo+l+mt+mr+mb+ml > 0 || st.GetBorderTop() || st.GetBorderBottom() || st.GetBorderLeft() || st.GetBorderRight()
}

// keyLead: „/ suchen“, „# Tags“ – steht die Taste vorn, wird sie zum
// Knopf, auch wenn keyText sie im Fließtext nicht erkennen würde.
func keyLead(style lipgloss.Style, key, text string) string {
	if key != "" && strings.HasPrefix(text, key+" ") {
		return keyCapStyle.Render(key) + keyText(style, text[len(key)+1:])
	}
	return keyText(style, text)
}
