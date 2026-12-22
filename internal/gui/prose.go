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
	adv       float64 // gemalte Breite in Pixeln (für den Satzfluss, flow.go)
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
	if numberRun(s) || pathLabel(s) {
		return true
	}
	return letters >= 2 && !looksLikeCode(s)
}

// numberRun: Messwert mit Einheit („13%“, „0 %“, „↓ 1 kB/s“, „−20 s“,
// „1.8 GB“). Steht er neben Inter-Text, soll er nicht in Festbreite
// herausfallen. Adressen, Zeiten und Versionen (mehrere Punkte, „:“)
// bleiben Code.
func numberRun(s string) bool {
	rs := []rune(s)
	if len(rs) > 14 || len(rs) == 0 || unicode.IsLetter(rs[0]) { // F12, Alt+0: Tasten bleiben Festbreite
		return false
	}
	digits, letters, dots := 0, 0, 0
	for i, r := range rs {
		switch {
		case unicode.IsDigit(r):
			digits++
		case unicode.IsLetter(r):
			letters++
		case r == '.' || r == ',':
			dots++
		case r == '/':
			// nur „/s“ (pro Sekunde) oder frei stehend („0 / 0“)
			unit := i+1 < len(rs) && rs[i+1] == 's' && (i+2 == len(rs) || rs[i+2] == ' ')
			free := (i == 0 || rs[i-1] == ' ') && (i+1 == len(rs) || rs[i+1] == ' ')
			if !unit && !free {
				return false
			}
		case strings.ContainsRune(" %↓↑−-+~·()", r):
		default:
			return false
		}
	}
	return digits > 0 && letters <= 4 && dots <= 1
}

// pathLabel: einzelner Pfad als Bezeichnung (Einhängepunkt „/boot/efi“,
// „…b/Ventoy“) – steht in einer Spalte mit „CPU“ und „RAM“.
func pathLabel(s string) bool {
	rs := []rune(s)
	if len(rs) == 0 || len(rs) > 24 || (rs[0] != '/' && rs[0] != '…') {
		return false
	}
	for _, r := range rs {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("/.-…", r) {
			return false
		}
	}
	return true
}

// looksLikeCode: Befehl, Pfad, Adresse, Option – bleibt Festbreitenschrift.
func looksLikeCode(s string) bool {
	if strings.ContainsAny(s, "\\@$_~|<>{}`;*") || tightEquals(s) || (pathSlash(s) && !sentencePath(s)) || strings.Contains(s, "--") || strings.Contains(s, "::") {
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
	// Kürzel wie F12 oder eth0: ein Wort mit Ziffer. Gerätenamen mit
	// Bindestrich (web-01, db-01) sind Namen und stehen in Listen neben
	// switch-core oder nas, die sonst Inter wären.
	if !strings.ContainsRune(s, ' ') && strings.ContainsAny(s, "0123456789") && !hostName(s) {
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
		case unicode.IsLetter(prev) && next == 's' && (i+2 == len(rs) || rs[i+2] == ' '):
			continue // Einheit: kB/s, MB/s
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

// dropMono nimmt Läufe heraus, die in einer gemeldeten Tabellenzeile liegen
// (gfx.MonoLine): Tabellen bleiben ganz in Festbreitenschrift.
func dropMono(runs []proseRun, cells []uv.Cell, cw, ch int, lines []string) []proseRun {
	if len(lines) == 0 || len(runs) == 0 {
		return runs
	}
	type span struct{ x0, x1 int }
	mono := map[int][]span{}
	rows := map[int]bool{}
	for _, r := range runs {
		rows[r.y] = true
	}
	var b strings.Builder
	var xs []int // Byte-Anfang im Zeilentext → Zelle
	for y := range rows {
		if y < 0 || y >= ch {
			continue
		}
		b.Reset()
		xs = xs[:0]
		for x := 0; x < cw; x++ {
			c := &cells[y*cw+x]
			if c.Width == 0 && c.Content == "" && x > 0 {
				continue // zweite Hälfte eines breiten Zeichens
			}
			s := c.Content
			if s == "" {
				s = " "
			}
			for range len(s) {
				xs = append(xs, x)
			}
			b.WriteString(s)
		}
		row := b.String()
		for _, l := range lines {
			for from := 0; from < len(row); {
				i := strings.Index(row[from:], l)
				if i < 0 {
					break
				}
				i += from
				mono[y] = append(mono[y], span{xs[i], xs[i+len(l)-1]})
				from = i + len(l)
			}
		}
	}
	out := runs[:0]
	for _, r := range runs {
		keep := true
		for _, s := range mono[r.y] {
			if r.x1 >= s.x0 && r.x0 <= s.x1 {
				keep = false
				break
			}
		}
		if keep {
			out = append(out, r)
		}
	}
	return out
}

// hostName: Name wie web-01 oder app-db-2 (Buchstaben vorn, Bindestrich,
// sonst nur Buchstaben und Ziffern).
func hostName(s string) bool {
	rs := []rune(s)
	if len(rs) < 4 || !unicode.IsLetter(rs[0]) || !strings.ContainsRune(s, '-') {
		return false
	}
	for _, r := range rs {
		if r != '-' && !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// tightEquals: „a=b“ ist Code, „Farbe = Health“ oder „(e = CSV)“ ist Text.
func tightEquals(s string) bool {
	rs := []rune(s)
	for i, r := range rs {
		if r == '=' && (i == 0 || rs[i-1] != ' ' || i+1 == len(rs) || rs[i+1] != ' ') {
			return true
		}
	}
	return false
}

// sentencePath: Satz der Oberfläche, der einen Pfad nennt („▲ Platte
// /opt/data 93 %“). Er beginnt mit einem großgeschriebenen Wort, die Pfade
// sind schlichte Einhängepunkte. Befehle („cat /etc/hosts“) beginnen klein.
func sentencePath(s string) bool {
	first := true
	for _, tok := range strings.Fields(s) {
		rs := []rune(tok)
		if len(rs) > 1 && rs[0] == '-' && unicode.IsLetter(rs[1]) {
			return false // Option wie -rf: Befehl
		}
		if first && unicode.IsLetter(rs[0]) {
			if !unicode.IsUpper(rs[0]) {
				return false
			}
			first = false
		}
		if strings.ContainsRune(tok, '/') && !pathLabel(strings.TrimRight(tok, ",.:)")) && !unitSlash(tok) {
			return false
		}
	}
	return !first
}

// unitSlash: „kB/s“, „Import/Export“, „0 / 0“ – kein Pfad.
func unitSlash(tok string) bool { return tok == "/" || !pathSlash(tok) }
