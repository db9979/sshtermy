package gui

// Menüschrift: Texte der Oberfläche (Menüs, Palette, Leisten, Panels) malt
// das Fenster in Inter statt in Festbreitenschrift. Jedes Wortstück beginnt
// an seiner Zelle, Spalten bleiben also bündig; passt Inter nicht in die
// Zellen (selten, Inter ist schmaler), bleibt es bei Cascadia.
//
// Nicht umgestellt wird, was nach Befehl, Pfad oder Adresse aussieht
// (looksLikeCode), Server-Ausgabe (gfx.Layout.Raw) und alles mit Symbolen
// aus dem privaten Bereich (Nerd-Font-Symbole bleiben an ihrem Platz).

import (
	"strings"
	"unicode"

	uv "github.com/charmbracelet/ultraviolet"
)

// proseRun: Text in Zeile y, Zellen x0 … x1 (gleicher Stil).
type proseRun struct {
	y, x0, x1 int
	text      string
	sx        float64 // waagrecht gestaucht, falls Inter knapp nicht passt (1 = normal)
}

const skipProse = 4 // Zelle gehört zu einem Inter-Text (Unterstrich bleibt)

// findProse sucht Texte der Oberfläche. flag kommt aus findShapes (Rahmen,
// Balken, Kurven sind schon vergeben).
func findProse(cells []uv.Cell, cw, ch int, raw func(x, y int) bool, flag []uint8) []proseRun {
	var out []proseRun
	at := func(x, y int) *uv.Cell { return &cells[y*cw+x] }
	ok := func(x, y int) bool {
		c := at(x, y)
		if flag[y*cw+x]&^(skipBg|skipInner) != 0 || c.Width > 1 || raw(x, y) {
			return false
		}
		r := cellRune(c)
		return r != 0 && textRune(r)
	}
	for y := 0; y < ch; y++ {
		for x := 0; x < cw; {
			if !ok(x, y) || cellRune(at(x, y)) == ' ' {
				x++
				continue
			}
			st := at(x, y).Style
			x1 := x
			var b strings.Builder
			for xx := x; xx < cw && ok(xx, y) && at(xx, y).Style.Equal(&st); xx++ {
				r := cellRune(at(xx, y))
				if r == ' ' && (xx+1 >= cw || cellRune(at(xx+1, y)) == ' ' || !ok(xx+1, y) || !at(xx+1, y).Style.Equal(&st)) {
					break // zwei Leerzeichen oder Stilwechsel: Spalte zu Ende
				}
				b.WriteRune(r)
				x1 = xx
			}
			txt := b.String()
			if usableProse(txt) {
				out = append(out, proseRun{y: y, x0: x, x1: x1, text: txt})
			}
			x = x1 + 1
		}
	}
	return out
}

// textRune: Zeichen, die in Inter gut aussehen (keine Rahmen, Blöcke,
// Braille, Nerd-Symbole).
func textRune(r rune) bool {
	switch {
	case r >= 0x2500 && r <= 0x259F, r >= 0x2800 && r <= 0x28FF, r >= 0xE000 && r <= 0xF8FF, r >= 0xF0000:
		return false
	}
	return unicode.IsPrint(r)
}

// usableProse: mindestens ein Wort, nichts, das nach Befehl aussieht.
func usableProse(s string) bool {
	letters := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			letters++
		}
	}
	return letters >= 2 && !looksLikeCode(s)
}

// looksLikeCode: Befehl, Pfad, Adresse, Option – bleibt Festbreitenschrift.
func looksLikeCode(s string) bool {
	if strings.ContainsAny(s, "\\@$=_~|<>{}`;*") || pathSlash(s) || strings.Contains(s, "--") || strings.Contains(s, "::") {
		return true
	}
	// Dateinamen und Hosts: Punkt zwischen Buchstaben (nginx.conf, web.lan)
	rs := []rune(s)
	for i := 1; i+1 < len(rs); i++ {
		if rs[i] == '.' && unicode.IsLetter(rs[i-1]) && (unicode.IsLetter(rs[i+1]) || unicode.IsDigit(rs[i+1])) {
			return true
		}
	}
	// Fingerprints, Schlüssel, Adressen mitten im Satz
	for _, tok := range strings.Fields(s) {
		if codeToken(tok) {
			return true
		}
	}
	// Namen wie web-01 oder F12: ein Wort mit Ziffer
	if !strings.ContainsRune(s, ' ') && strings.ContainsAny(s, "0123456789") {
		return true
	}
	// Zahlenreihen wie 10.0.0.11 oder 08:15:00
	digits := 0
	for _, r := range s {
		if unicode.IsDigit(r) {
			digits++
		}
	}
	return digits*2 > len(rs)
}

// pathSlash: „/“ wie in Pfaden (/var/log, ./x, usr/bin). Zwischen zwei
// Wörtern mit großem zweitem Anfang (Import/Export, Ein/Aus) und frei
// stehend („Produktion / Web“) ist es Text.
func pathSlash(s string) bool {
	rs := []rune(s)
	for i, r := range rs {
		if r != '/' {
			continue
		}
		prev, next := ' ', ' '
		if i > 0 {
			prev = rs[i-1]
		}
		if i+1 < len(rs) {
			next = rs[i+1]
		}
		switch {
		case prev == ' ' && next == ' ':
			continue
		case unicode.IsLetter(prev) && unicode.IsUpper(next):
			continue
		}
		return true
	}
	return false
}

// codeToken: langes Wort aus Buchstaben und Ziffern (SHA256:AbC…, Schlüssel)
// oder eine IP-Adresse (10.0.0.11, 127.0.0.1:2222).
func codeToken(t string) bool {
	digits, letters, dots := 0, 0, 0
	for _, r := range t {
		switch {
		case unicode.IsDigit(r):
			digits++
		case unicode.IsLetter(r):
			letters++
		case r == '.':
			dots++
		}
	}
	return (len(t) >= 12 && digits > 0 && letters > 0) || (dots >= 3 && digits >= 4)
}
