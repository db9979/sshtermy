package view

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Bibliothek der eigenen und geholten Abenteuer: Titelbild, Wertung,
// Bestenliste, Teilen und Holen in einem Fenster gleicher Größe.

// ForgeItem: ein Abenteuer der Liste.
type ForgeItem struct {
	A     *adventure.Adventure
	Saved time.Time
	Book  adventure.Book
	Table []adventure.Run // meine Läufe und die besten der Mitspieler
	Stars int             // Sterne der Mitspieler, Summe
	Votes int
}

// Offer: ein Abenteuer, das ein Mitspieler in die Runde gelegt hat.
type Offer struct {
	A    *adventure.Adventure
	By   string
	Data []byte
	Have bool // genau diese Fassung liegt schon hier
}

// ForgeMode: was die linke Seite zeigt.
type ForgeMode int

// Ansichten der Bibliothek.
const (
	ForgeList  ForgeMode = iota
	ForgeShare           // teilen
	ForgeFetch           // holen
)

// ForgeAct: Zeile beim Teilen.
type ForgeAct int

// Wege, ein Abenteuer weiterzugeben.
const (
	ActFile ForgeAct = iota
	ActCode
	ActRound
	ActRecall
)

// Forge: Bildschirm „Bibliothek“.
type Forge struct {
	List    []ForgeItem
	Sel     int
	Confirm bool // zweites d löscht
	Mode    ForgeMode
	Row     int    // Zeile beim Teilen und Holen
	Input   string // Code oder Pfad
	Offers  []Offer
	Busy    bool
	Round   bool // Teil einer Runde mit Ordner
	Msg     string
	Err     string
}

// Item: gewähltes Abenteuer (nil: keines).
func (f *Forge) Item() *ForgeItem {
	if f.Sel < 0 || f.Sel >= len(f.List) {
		return nil
	}
	return &f.List[f.Sel]
}

// Acts: Zeilen beim Teilen.
func (f *Forge) Acts() []ForgeAct {
	out := []ForgeAct{ActFile, ActCode, ActRound}
	if it := f.Item(); it != nil && it.Book.Shared {
		out = append(out, ActRecall)
	}
	return out
}

// Rows: Zahl der Zeilen links.
func (f *Forge) Rows() int {
	switch f.Mode {
	case ForgeShare:
		return len(f.Acts())
	case ForgeFetch:
		return 1 + len(f.Offers)
	}
	return len(f.List)
}

// starMarks: Wertung n von fünf.
func starMarks(n int) string {
	n = min(max(n, 0), adventure.MaxStars)
	return strings.Repeat("●", n) + strings.Repeat("○", adventure.MaxStars-n)
}

func (f *Forge) actName(a ForgeAct) (name, tip string) {
	shared := f.Item() != nil && f.Item().Book.Shared
	switch a {
	case ActFile:
		return i18n.T("Als Datei speichern"), i18n.T("Schreibt eine Datei in deinen Ordner Downloads. Verschick sie, wie du magst. Wer sie bekommt, zieht sie bei „Holen“ ins Fenster.")
	case ActCode:
		return i18n.T("Als Code kopieren"), i18n.T("Legt das ganze Abenteuer als Text in die Zwischenablage, zum Einfügen in einen Chat.")
	case ActRecall:
		return i18n.T("Aus der Runde nehmen"), i18n.T("Wer es schon geholt hat, behält es.")
	}
	tip = i18n.T("Verschlüsselt im Ordner eurer Runde. Nur deine Mitspieler sehen es.")
	if !f.Round {
		tip = i18n.T("Dafür brauchst du eine Runde mit gemeinsamem Ordner. Du gründest sie im Spiel mit N.")
	}
	if shared {
		return i18n.T("Neue Fassung in die Runde legen"), tip
	}
	return i18n.T("In die Runde legen"), tip
}

func (f *Forge) keys() string {
	switch f.Mode {
	case ForgeShare:
		return i18n.T("↑↓ wählen · Enter teilen · Esc zurück")
	case ForgeFetch:
		return i18n.T("↑↓ wählen · Enter holen · Esc zurück")
	}
	it := f.Item()
	switch {
	case it == nil:
		return i18n.T("n neues Abenteuer · h holen · Esc zurück")
	case f.Confirm:
		return i18n.T("Noch einmal d: dieses Abenteuer für immer löschen. Andere Taste bricht ab.")
	case it.Book.Got:
		return i18n.T("↑↓ wählen · Enter spielen · ←→ bewerten · w weiterbauen · t teilen · h holen · n neues Abenteuer · d löschen · Esc zurück")
	}
	return i18n.T("↑↓ wählen · Enter spielen · ←→ Titelbild · e bearbeiten · t teilen · h holen · n neues Abenteuer · d löschen · Esc zurück")
}

// left: linke Seite, bw breit, höchstens h Zeilen.
func (f *Forge) left(st sty, w, h int) []string {
	var rows, foot []string
	row := func(i int, sel bool, text, tail string, style func(...string) string) {
		mark := "  "
		if sel {
			mark, style = "▶ ", st.gold.Render
			if st.o.Plain {
				mark = "> "
			}
		}
		room := w - 2 - ansi.StringWidth(tail)
		if tail != "" {
			room--
		}
		line := mark + style(padCell(text, room))
		if tail != "" {
			line += " " + st.gold.Render(tail)
		}
		rows = append(rows, st.pick(sel, line, w, NoTab, i))
	}
	at := f.Sel
	switch f.Mode {
	case ForgeShare:
		at = f.Row
		for i, a := range f.Acts() {
			name, tip := f.actName(a)
			row(i, i == f.Row, name, "", st.text.Render)
			if i == f.Row {
				foot = wrapStyled(st.muted, tip, w)
			}
		}
	case ForgeFetch:
		at = f.Row
		in := f.Input
		if r := []rune(in); len(r) > w-4 { // vom langen Code reicht das Ende
			in = "…" + string(r[len(r)-(w-5):])
		}
		if f.Row == 0 {
			in += "▏"
		} else if in == "" {
			in = i18n.T("Code oder Datei")
		}
		row(0, f.Row == 0, in, "", st.text.Render)
		for i, o := range f.Offers {
			tail := ""
			if o.Have {
				tail = "✓"
			}
			row(i+1, f.Row == i+1, o.A.Title, tail, st.text.Render)
		}
		switch {
		case f.Row == 0:
			foot = wrapStyled(st.muted, i18n.T("Füge einen Code aus einem Chat ein oder zieh eine Datei .deimelis ins Fenster. Darunter steht, was in eurer Runde liegt."), w)
		case f.Offers[f.Row-1].Have:
			foot = wrapStyled(st.muted, i18n.T("Diese Fassung hast du schon."), w)
		}
	default:
		for i, x := range f.List {
			tail := ""
			if x.Book.Stars > 0 {
				tail = starMarks(x.Book.Stars)
			} else if x.Votes > 0 {
				tail = starMarks((x.Stars + x.Votes/2) / x.Votes)
			}
			style := st.text.Render
			if x.Book.Got {
				style = st.accent.Render
			}
			row(i, i == f.Sel, x.A.Title, tail, style)
		}
	}
	switch {
	case f.Busy:
		foot = append(append(foot, ""), wrapStyled(st.accent, i18n.T("Einen Moment …"), w)...)
	case f.Err != "":
		foot = append(append(foot, ""), wrapStyled(st.danger, f.Err, w)...)
	case f.Msg != "":
		foot = append(append(foot, ""), wrapStyled(st.ok, f.Msg, w)...)
	}
	rows = window(rows, at, max(1, h-len(foot)-1))
	for len(rows)+len(foot) < h {
		rows = append(rows, "")
	}
	return append(rows, foot...)
}

// author: von wem ein Abenteuer stammt.
func author(st sty, a *adventure.Adventure, by string, w int) []string {
	var out []string
	name := a.Author
	if name == "" && by != "" {
		name = by
	}
	if name != "" {
		out = append(out, wrapStyled(st.text, i18n.T("Von ")+name, w)...)
	}
	if len(a.Origins) > 0 {
		out = append(out, wrapStyled(st.muted, i18n.T("Nach einer Vorlage von ")+strings.Join(a.Origins, ", "), w)...)
	}
	return out
}

// about: rechte Seite zu einem Abenteuer.
func about(st sty, a *adventure.Adventure, by string, it *ForgeItem, mini func(iw, ih int) []string, w, h int) []string {
	info := wrapStyled(st.gold, a.Title, w)
	info = append(info, author(st, a, by, w)...)
	ww, wh := world.Dims(a.Land.Size)
	steps := i18n.T("eine der sechs Geschichten")
	if a.Story != nil {
		steps = fmt.Sprintf(i18n.T("eigene Geschichte, %d Schritte"), len(a.Story.Steps))
	}
	hard := ""
	if a.Hard > 0 {
		hard = i18n.T("Schwere") + " " + hardMarks(a.Hard) + " · "
	}
	info = append(info, wrapStyled(st.muted, hard+fmt.Sprintf(i18n.T("%d × %d Felder, %d Orte"), ww, wh, len(a.Land.Places))+" · "+steps, w)...)
	if a.Note != "" {
		note := wrapStyled(st.text, a.Note, w)
		if len(note) > 4 {
			note = append(note[:3:3], st.text.Render("…"))
		}
		info = append(append(info, ""), note...)
	}
	var list []string
	if it != nil {
		var line []string
		if it.Book.Stars > 0 {
			line = append(line, i18n.T("Deine Wertung ")+starMarks(it.Book.Stars))
		} else if it.Book.Got {
			line = append(line, i18n.T("Noch ohne deine Wertung"))
		}
		if it.Votes > 0 {
			line = append(line, fmt.Sprintf(i18n.T("Runde %s (%d)"), starMarks((it.Stars+it.Votes/2)/it.Votes), it.Votes))
		}
		if len(line) > 0 {
			list = append(list, wrapStyled(st.gold, strings.Join(line, " · "), w)...)
		}
		list = append(list, st.accent.Render(i18n.T("Bestenliste")))
		if len(it.Table) == 0 {
			list = append(list, wrapStyled(st.muted, i18n.T("Noch hat hier niemand einen Lauf beendet."), w)...)
		}
		for i, r := range it.Table[:min(len(it.Table), 5)] {
			list = append(list, runLine(st, i+1, r, w))
		}
	}
	art := panelLines(a.CoverPic(), st.base)
	if art != nil && mini != nil && w >= content.PanelW+2+14 {
		// Karte in ihrem Seitenverhältnis, mittig neben dem Bild
		mw := w - content.PanelW - 2
		mh := min(max(mw*wh/ww/2, 1), len(art))
		small := append(make([]string, (len(art)-mh)/2), mini(mw, mh)...)
		art = joinH(art, small, 2)
	}
	switch rest := h - len(info) - len(list) - 1; {
	case w < content.PanelW || len(art)+1 > rest:
		art = nil
	default:
		art = append(art, "")
	}
	out := append(art, info...)
	if len(list) > 0 {
		out = append(append(out, ""), list...)
	}
	return out[:min(len(out), h)]
}

func runLine(st sty, n int, r adventure.Run, w int) string {
	style, what := st.text, fmt.Sprintf(i18n.T("Stufe %d, Ende an Tag %d"), r.Level, r.Day)
	if r.Won {
		style, what = st.ok, fmt.Sprintf(i18n.T("Stufe %d, Sieg an Tag %d"), r.Level, r.Day)
	}
	who := r.Hero
	if r.Player != "" {
		who += " (" + r.Player + ")"
	}
	nw := max(8, w-3-ansi.StringWidth(what)-1)
	return ansi.Truncate(fmt.Sprintf("%d. ", n)+st.text.Render(padCell(who, nw))+" "+style.Render(what), w, "…")
}

// RenderForge: Bibliothek, links die Liste oder das Teilen, rechts Titelbild
// und Angaben. mini zeichnet die Karte zur Zeile i.
func RenderForge(f Forge, mini func(i, iw, ih int) []string, w, h int, p Palette, o Options) string {
	st := styles(p)
	st.o = o
	if w < 20 || h < 6 {
		return fit([]string{i18n.T("Fenster zu klein für Deimelis")}, w, h)
	}
	full := h
	h = dlgH(h)
	iw := roomW(w, 112)
	lw := min(44, iw)
	wide := iw >= lw+4+28
	if !wide {
		lw = iw
	}
	title := i18n.T("Bibliothek · Deimelis")
	switch f.Mode {
	case ForgeShare:
		title = i18n.T("Teilen · Deimelis")
	case ForgeFetch:
		title = i18n.T("Holen · Deimelis")
	}
	// so viele Fußzeilen wie die längste Fassung: das Fenster bleibt ruhig
	foot := append([]string{""}, st.keyRows(st.muted, f.keys(), iw)...)
	most := 0
	for _, g := range []Forge{f, {List: []ForgeItem{{Book: adventure.Book{Got: true}}}}, {List: []ForgeItem{{}}}} {
		most = max(most, 1+len(st.keyRows(st.muted, g.keys(), iw)))
	}
	for len(foot) < most {
		foot = append(foot, "")
	}
	room := h - 2 - len(foot)
	draw := func(body []string) string {
		return fit(place(frame(steady(body, foot, h-2), iw, title, st, o), w, full), w, full)
	}
	if len(f.List) == 0 && f.Mode == ForgeList {
		body := wrapStyled(st.gold, i18n.T("Noch kein eigenes Abenteuer"), iw)
		body = append(append(body, ""), wrapStyled(st.text, i18n.T("Hier baust du eigene Welten: Gelände malen, Dörfer, Ruinen und Türme setzen, benennen und gleich darin spielen. Oder du holst dir ein Abenteuer, das jemand anderes gebaut hat. Helden daraus kommen nicht in die Hallen der Gefallenen, jedes Abenteuer hat seine eigene Bestenliste."), iw)...)
		if art := panelLines("zufall", st.base); iw >= content.PanelW && len(body)+len(art)+1 <= room {
			body = append(append(art, ""), body...)
		}
		return draw(body)
	}
	left := f.left(st, lw, room)
	if !wide {
		return draw(left)
	}
	rw := iw - lw - 4
	var right []string
	switch {
	case f.Mode == ForgeFetch && f.Row > 0:
		x := f.Offers[f.Row-1]
		right = about(st, x.A, x.By, nil, nil, rw, room)
	case f.Mode == ForgeFetch:
		right = append(panelLines("n_ruf", st.base), "")
		right = append(right, wrapStyled(st.text, i18n.T("Ein Abenteuer besteht nur aus Karte, Texten und Zahlen. Es kann nichts ausführen, und Lohn und Gegnerwerte legt immer das Spiel fest."), rw)...)
	default:
		var small func(iw, ih int) []string
		if mini != nil {
			small = func(iw, ih int) []string { return mini(f.Sel, iw, ih) }
		}
		if it := f.Item(); it != nil {
			right = about(st, it.A, it.Book.From, it, small, rw, room)
		}
	}
	return draw(joinH(left, right[:min(len(right), room)], 4))
}
