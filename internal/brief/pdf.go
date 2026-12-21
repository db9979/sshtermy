package brief

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/db9979/sshtermy/internal/i18n"
)

// Kleiner PDF-Schreiber für den Steckbrief: A4, Helvetica (eingebaute
// Schrift, WinAnsi), weißer Hintergrund, Tabellen mit Umbruch, Seitenzahlen.

// Breiten der Zeichen 32–255 in WinAnsi (Adobe-Metriken, 1/1000 em).
var helvW = [224]int{278, 278, 355, 556, 556, 889, 667, 191, 333, 333, 389, 584, 278, 333, 278, 278, 556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 278, 278, 584, 584, 584, 556, 1015, 667, 667, 722, 722, 667, 611, 778, 722, 278, 500, 667, 556, 833, 722, 778, 667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 278, 278, 278, 469, 556, 333, 556, 556, 500, 556, 556, 278, 556, 556, 222, 222, 500, 222, 833, 556, 556, 556, 556, 333, 500, 278, 556, 500, 722, 500, 500, 500, 334, 260, 334, 584, 761, 556, 0, 222, 556, 333, 1000, 556, 556, 333, 1000, 667, 333, 1000, 0, 611, 0, 0, 222, 222, 333, 333, 350, 556, 1000, 333, 1000, 500, 333, 944, 0, 500, 667, 278, 333, 556, 556, 556, 556, 260, 556, 333, 737, 370, 556, 584, 333, 737, 333, 400, 584, 333, 333, 333, 556, 537, 278, 333, 333, 365, 556, 834, 834, 834, 611, 667, 667, 667, 667, 667, 667, 1000, 722, 667, 667, 667, 667, 278, 278, 278, 278, 722, 722, 778, 778, 778, 778, 778, 584, 778, 722, 722, 722, 722, 667, 667, 611, 556, 556, 556, 556, 556, 556, 889, 500, 556, 556, 556, 556, 278, 278, 278, 278, 556, 556, 556, 556, 556, 556, 556, 584, 611, 556, 556, 556, 556, 500, 556, 500}

var helvBW = [224]int{278, 333, 474, 556, 556, 889, 722, 238, 333, 333, 389, 584, 278, 333, 278, 278, 556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 333, 333, 584, 584, 584, 611, 975, 722, 722, 722, 722, 667, 611, 778, 722, 278, 556, 722, 611, 833, 722, 778, 667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 333, 278, 333, 584, 556, 333, 556, 611, 556, 611, 556, 333, 611, 611, 278, 278, 556, 278, 889, 611, 611, 611, 611, 389, 556, 333, 611, 556, 778, 556, 556, 500, 389, 280, 389, 584, 761, 556, 0, 278, 556, 500, 1000, 556, 556, 333, 1000, 667, 333, 1000, 0, 611, 0, 0, 278, 278, 500, 500, 350, 556, 1000, 333, 1000, 556, 333, 944, 0, 500, 667, 278, 333, 556, 556, 556, 556, 280, 556, 333, 737, 370, 556, 584, 333, 737, 333, 400, 584, 333, 333, 333, 611, 556, 278, 333, 333, 365, 556, 834, 834, 834, 611, 722, 722, 722, 722, 722, 722, 1000, 722, 667, 667, 667, 667, 278, 278, 278, 278, 722, 722, 778, 778, 778, 778, 778, 584, 778, 722, 722, 722, 722, 667, 667, 611, 556, 556, 556, 556, 556, 556, 889, 556, 556, 556, 556, 556, 278, 278, 278, 278, 611, 611, 611, 611, 611, 611, 611, 584, 611, 611, 611, 611, 611, 556, 611, 556}

// cp1252 für die Zeichen 0x80–0x9F.
var cp1252 = map[rune]byte{'€': 0x80, '‚': 0x82, 'ƒ': 0x83, '„': 0x84, '…': 0x85, '†': 0x86, '‡': 0x87, 'ˆ': 0x88, '‰': 0x89,
	'Š': 0x8A, '‹': 0x8B, 'Œ': 0x8C, 'Ž': 0x8E, '‘': 0x91, '’': 0x92, '“': 0x93, '”': 0x94, '•': 0x95, '–': 0x96, '—': 0x97,
	'˜': 0x98, '™': 0x99, 'š': 0x9A, '›': 0x9B, 'œ': 0x9C, 'ž': 0x9E, 'Ÿ': 0x9F}

var pdfFallback = map[rune]string{'→': "->", '←': "<-", '✓': "OK", '✗': "x", '⚠': "!", '‼': "!!", '≈': "~", '≤': "<=", '≥': ">=",
	'·': "\xb7", '\u00a0': " ", '│': "|", '▸': ">", '›': "\x9b", '‹': "\x8b"}

// winAnsi: UTF-8 → WinAnsi-Bytes.
func winAnsi(s string) []byte {
	var out []byte
	for _, r := range s {
		switch {
		case r == '\t':
			out = append(out, ' ')
		case r >= 32 && r < 127, r >= 0xA0 && r <= 0xFF:
			out = append(out, byte(r))
		default:
			if b, ok := cp1252[r]; ok {
				out = append(out, b)
			} else if f, ok := pdfFallback[r]; ok {
				out = append(out, f...)
			} else if r >= 32 {
				out = append(out, '?')
			}
		}
	}
	return out
}

func textW(s []byte, bold bool, size float64) float64 {
	tab := &helvW
	if bold {
		tab = &helvBW
	}
	n := 0
	for _, c := range s {
		if c >= 32 {
			n += tab[c-32]
		}
	}
	return float64(n) * size / 1000
}

// wrapPDF: Text auf Breite umbrechen (an Leerzeichen, lange Wörter hart).
func wrapPDF(s string, bold bool, size, width float64) [][]byte {
	var lines [][]byte
	for _, para := range strings.Split(s, "\n") {
		words := strings.Fields(para)
		var cur []byte
		for _, w := range words {
			wb := winAnsi(w)
			try := wb
			if len(cur) > 0 {
				try = append(append(append([]byte(nil), cur...), ' '), wb...)
			}
			if textW(try, bold, size) <= width {
				cur = try
				continue
			}
			if len(cur) > 0 {
				lines = append(lines, cur)
				cur = nil
			}
			for textW(wb, bold, size) > width && len(wb) > 1 { // hart trennen
				n := len(wb)
				for n > 1 && textW(wb[:n], bold, size) > width {
					n--
				}
				lines = append(lines, wb[:n])
				wb = wb[n:]
			}
			cur = wb
		}
		lines = append(lines, cur)
	}
	return lines
}

type pdfPage struct{ buf bytes.Buffer }

type pdfWriter struct {
	pages []*pdfPage
	y     float64
	title string
}

const (
	pdfW, pdfH   = 595.28, 841.89
	pdfMargin    = 50.0
	pdfBottom    = 60.0
	pdfTextWidth = pdfW - 2*pdfMargin
)

func (p *pdfWriter) page() *pdfPage { return p.pages[len(p.pages)-1] }

func (p *pdfWriter) newPage() {
	p.pages = append(p.pages, &pdfPage{})
	p.y = pdfH - pdfMargin
}

func (p *pdfWriter) need(h float64) {
	if p.y-h < pdfBottom {
		p.newPage()
	}
}

func pdfEsc(b []byte) string {
	var w strings.Builder
	for _, c := range b {
		switch c {
		case '(', ')', '\\':
			w.WriteByte('\\')
			w.WriteByte(c)
		default:
			w.WriteByte(c)
		}
	}
	return w.String()
}

func (p *pdfWriter) text(x, y float64, s []byte, bold bool, size float64, gray float64) {
	f := "F1"
	if bold {
		f = "F2"
	}
	fmt.Fprintf(&p.page().buf, "BT /%s %.1f Tf %.3f g %.2f %.2f Td (%s) Tj ET\n", f, size, gray, x, y, pdfEsc(s))
}

func (p *pdfWriter) rect(x, y, w, h, gray float64) {
	fmt.Fprintf(&p.page().buf, "%.3f g %.2f %.2f %.2f %.2f re f\n", gray, x, y, w, h)
}

func (p *pdfWriter) hline(x1, x2, y, gray float64) {
	fmt.Fprintf(&p.page().buf, "%.3f G 0.5 w %.2f %.2f m %.2f %.2f l S\n", gray, x1, y, x2, y)
}

// para: Absatz mit Umbruch.
func (p *pdfWriter) para(s string, bold bool, size, gray, indent, after float64) {
	lh := size * 1.35
	for _, l := range wrapPDF(s, bold, size, pdfTextWidth-indent) {
		p.need(lh)
		p.y -= lh
		p.text(pdfMargin+indent, p.y+size*0.25, l, bold, size, gray)
	}
	p.y -= after
}

func (p *pdfWriter) table(rows [][]string) {
	if len(rows) == 0 {
		return
	}
	kv := rows[0] == nil
	cols := 0
	for _, r := range rows {
		cols = max(cols, len(r))
	}
	if cols == 0 {
		return
	}
	const size, pad = 9.0, 4.0
	// Spaltenbreiten nach Inhalt, Schlüsselspalte schmal
	want := make([]float64, cols)
	for _, r := range rows {
		for i, c := range r {
			for _, l := range strings.Split(c, "\n") {
				want[i] = max(want[i], textW(winAnsi(l), i == 0 && kv, size)+2*pad)
			}
		}
	}
	widths := make([]float64, cols)
	if kv {
		widths[0] = min(want[0], 110)
		rest := pdfTextWidth - widths[0]
		for i := 1; i < cols; i++ {
			widths[i] = rest / float64(cols-1)
		}
	} else {
		total := 0.0
		for i := range want {
			want[i] = max(want[i], 60)
			total += want[i]
		}
		for i := range want {
			widths[i] = want[i]
			if total > pdfTextWidth {
				widths[i] = want[i] / total * pdfTextWidth
			}
		}
		// zu schmale Spalten anheben
		for i := range widths {
			if widths[i] < 70 && want[i] > widths[i] {
				widths[i] = min(want[i], 70)
			}
		}
		sum := 0.0
		for _, w := range widths {
			sum += w
		}
		for i := range widths {
			widths[i] *= pdfTextWidth / sum
		}
	}
	lh := size * 1.3
	for ri, r := range rows {
		if ri == 0 && kv {
			continue
		}
		head := ri == 0
		cells := make([][][]byte, cols)
		n := 1
		for i := 0; i < cols; i++ {
			c := ""
			if i < len(r) {
				c = r[i]
			}
			cells[i] = wrapPDF(c, head || (kv && i == 0), size, widths[i]-2*pad)
			n = max(n, len(cells[i]))
		}
		h := float64(n)*lh + 2*pad
		p.need(h)
		if head {
			p.rect(pdfMargin, p.y-h, pdfTextWidth, h, 0.93)
		}
		x := pdfMargin
		for i := 0; i < cols; i++ {
			for li, l := range cells[i] {
				p.text(x+pad, p.y-pad-float64(li+1)*lh+size*0.3, l, head || (kv && i == 0), size, 0.1)
			}
			x += widths[i]
		}
		p.y -= h
		p.hline(pdfMargin, pdfMargin+pdfTextWidth, p.y, 0.82)
	}
	p.y -= 8
}

// PDF: Dokumente als PDF (jedes beginnt auf einer neuen Seite).
func PDF(title string, docs ...Doc) []byte {
	p := &pdfWriter{title: title}
	for di, d := range docs {
		_ = di
		p.newPage()
		for _, b := range d.Blocks {
			switch b.Kind {
			case BTitle:
				p.para(b.Text, true, 20, 0, 0, 2)
			case BSub:
				p.para(b.Text, false, 9.5, 0.4, 0, 8)
			case BLead:
				p.para(b.Text, true, 11.5, 0.1, 0, 6)
			case BHead:
				p.need(40)
				p.y -= 8
				p.para(b.Text, true, 13, 0, 0, 2)
				p.hline(pdfMargin, pdfMargin+pdfTextWidth, p.y, 0.75)
				p.y -= 5
			case BPara:
				p.para(b.Text, false, 9.5, 0.1, 0, 4)
			case BBreak:
				p.newPage()
			case BTable:
				p.table(b.Rows)
			case BList:
				for i, it := range b.Items {
					gray := 0.1
					bullet := "\x95"
					bold := false
					if i < len(b.Marks) && b.Marks[i] >= LvHigh {
						bold = true
						bullet = "!"
					}
					lines := wrapPDF(it, bold, 9.5, pdfTextWidth-14)
					for li, l := range lines {
						p.need(9.5 * 1.35)
						p.y -= 9.5 * 1.35
						if li == 0 {
							p.text(pdfMargin+2, p.y+2.4, []byte(bullet), bold, 9.5, gray)
						}
						p.text(pdfMargin+14, p.y+2.4, l, bold, 9.5, gray)
					}
					p.y -= 1.5
				}
				p.y -= 4
			}
		}
	}
	return p.bytes()
}

func (p *pdfWriter) bytes() []byte {
	var out bytes.Buffer
	var offs []int
	obj := func(body string) int {
		offs = append(offs, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", len(offs), body)
		return len(offs)
	}
	out.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	// 1 Katalog, 2 Seiten, 3/4 Schriften, dann je Seite Inhalt + Seite
	obj("<< /Type /Catalog /Pages 2 0 R >>")
	offs = append(offs, 0) // 2: Seitenbaum, wird unten geschrieben
	pagesIdx := len(offs) - 1
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>")
	var kids []string
	for i, pg := range p.pages {
		foot := fmt.Sprintf("sshTermy \xb7 %s \xb7 %s %d/%d", string(winAnsi(p.title)), string(winAnsi(i18n.T("Seite"))), i+1, len(p.pages))
		fmt.Fprintf(&pg.buf, "BT /F1 8 Tf 0.55 g %.2f %.2f Td (%s) Tj ET\n", pdfMargin, 30.0, pdfEsc([]byte(foot)))
		c := obj(fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", pg.buf.Len(), pg.buf.String()))
		pid := obj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.2f %.2f] /Resources << /Font << /F1 3 0 R /F2 4 0 R >> >> /Contents %d 0 R >>", pdfW, pdfH, c))
		kids = append(kids, fmt.Sprintf("%d 0 R", pid))
	}
	offs[pagesIdx] = out.Len()
	fmt.Fprintf(&out, "2 0 obj\n<< /Type /Pages /Kids [%s] /Count %d >>\nendobj\n", strings.Join(kids, " "), len(kids))
	info := len(offs) + 1
	offs = append(offs, out.Len())
	fmt.Fprintf(&out, "%d 0 obj\n<< /Producer (sshTermy) /Title (%s) >>\nendobj\n", info, pdfEsc(winAnsi(p.title)))
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(offs)+1)
	for _, o := range offs {
		fmt.Fprintf(&out, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R /Info %d 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offs)+1, info, xref)
	return out.Bytes()
}
