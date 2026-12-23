package view

import (
	"fmt"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/paint"
)

// Malstube (Strg+B): alle gemalten Bilder ansehen und einzelne von der
// eigenen Bild-KI neu malen lassen. Hinaus geht nur, was StudioPrompt aus
// der Bildbeschreibung und dem Wunsch schreibt.

// StudioTakes: so viele Fassungen entstehen je Wunsch.
const StudioTakes = 2

// StudioTextMax: Länge des freien Wunschs.
const StudioTextMax = 160

// Klickbereiche der Malstube.
const (
	StudioTakeTab  = 50  // Fassung i ansehen
	StudioGroupTab = 100 // Gruppe (Reiter)
)

// Wish: Wunsch zu einem Bild und die Fassungen, die es dazu gibt.
type Wish struct {
	Reasons []string `json:"reasons,omitempty"`
	Text    string   `json:"text,omitempty"`
	Want    int      `json:"want,omitempty"`  // so viele Fassungen fehlen noch
	Takes   []int    `json:"takes,omitempty"` // Nummern der Fassungen
	Last    int      `json:"last,omitempty"`  // höchste vergebene Nummer
	Used    int      `json:"used,omitempty"`  // im Spiel: Nummer, 0 = Original
	Err     string   `json:"err,omitempty"`
}

// StudioTake: Name, unter dem die Fassung n angemeldet ist.
func StudioTake(name string, n int) string { return fmt.Sprintf("neu/%s_%d", name, n) }

// Studio: Bildschirm „Malstube“.
type Studio struct {
	Here   []string // Bilder, die eben zu sehen waren
	Group  int
	Sel    int
	Open   string // dieses Bild ist offen, leer = Übersicht
	Row    int
	Take   int // angesehene Fassung: 0 Original, dann Wish.Takes
	Typing bool
	Wishes map[string]*Wish

	Ready bool // eine Bild-KI ist eingerichtet
	Where string
	Own   bool
	Busy  string // dieses Bild entsteht gerade
	Note  string
	Cols  int // Spalten der Übersicht, für ↑↓
}

type studioReason struct {
	id, de, en string
	dirs       string // Ordner, leer = alle
}

// studioReasons: was stören kann und was die Bild-KI dafür liest. Bild-KIs
// verstehen Wünsche besser als Verbote.
func studioReasons() []studioReason {
	return []studioReason{
		{"frau", i18n.T("Soll eine Frau sein"), "clearly a woman with female face and body", "held leute"},
		{"mann", i18n.T("Soll ein Mann sein"), "clearly a man with male face and body", "held leute"},
		{"bart", i18n.T("Ohne Bart"), "smooth clean-shaven face", "held leute"},
		{"volk", i18n.T("Volk nicht zu erkennen"), "the features of the people are unmistakable: ears, skin, build and face", "held"},
		{"gesicht", i18n.T("Gesicht oder Hände misslungen"), "natural well-formed face, hands with exactly five fingers", "held leute gegner szene"},
		{"tier", i18n.T("Körperbau stimmt nicht"), "one single creature, correct natural anatomy, one head", "gegner"},
		{"eins", i18n.T("Nur ein einziges Ding zeigen"), "exactly one single object, nothing else beside it", "klein ding einzig stoff kueche rune wappen land"},
		{"ganz", i18n.T("Abgeschnitten, ganz zeigen"), "the whole subject is visible with generous free space on every side", ""},
		{"hell", i18n.T("Zu dunkel"), "bright clear lighting, every detail easy to read", ""},
		{"bunt", i18n.T("Farben zu grell"), "muted earthy natural colours", ""},
		{"stil", i18n.T("Passt nicht zum Malstil"), "hand painted oil illustration with visible brush strokes, not a photograph, not a 3D render", ""},
	}
}

func studioDir(name string) string {
	name = strings.TrimPrefix(name, "frei/")
	d, _, _ := strings.Cut(name, "/")
	return d
}

func (r studioReason) fits(name string) bool {
	return r.dirs == "" || slices.Contains(strings.Fields(r.dirs), studioDir(name))
}

// StudioReasons: Kennungen der Gründe, die zu diesem Bild passen.
func StudioReasons(name string) []string {
	var out []string
	for _, r := range studioReasons() {
		if r.fits(name) {
			out = append(out, r.id)
		}
	}
	return out
}

func studioReasonText(id string) string {
	for _, r := range studioReasons() {
		if r.id == id {
			return r.de
		}
	}
	return id
}

// Toggle kreuzt einen Grund an oder ab; Frau und Mann schließen sich aus.
func (w *Wish) Toggle(id string) {
	if i := slices.Index(w.Reasons, id); i >= 0 {
		w.Reasons = slices.Delete(w.Reasons, i, i+1)
		return
	}
	if other := map[string]string{"frau": "mann", "mann": "frau"}[id]; other != "" {
		w.Reasons = slices.DeleteFunc(w.Reasons, func(x string) bool { return x == other })
	}
	w.Reasons = append(w.Reasons, id)
}

// StudioPrompt: Beschreibung für die Bild-KI samt Größe. text ist der freie
// Wunsch, am besten auf Englisch.
func StudioPrompt(name string, w Wish, text string) (string, int, int) {
	m, ok := paint.MotifOf(name)
	if !ok {
		return "", 0, 0
	}
	s := m.Text
	if slices.Contains(w.Reasons, "frau") {
		s = strings.NewReplacer(" a man,", " a woman,", " with braided beard", " with braided hair").Replace(s)
	}
	if slices.Contains(w.Reasons, "mann") {
		s = strings.Replace(s, " a woman,", " a man,", 1)
	}
	if slices.Contains(w.Reasons, "bart") {
		s = strings.Replace(s, " with braided beard", "", 1)
	}
	var more []string
	if text = strings.Trim(strings.Join(strings.Fields(text), " "), " ."); text != "" {
		more = append(more, text)
	}
	for _, r := range studioReasons() { // feste Reihenfolge
		if slices.Contains(w.Reasons, r.id) && r.fits(name) {
			more = append(more, r.en)
		}
	}
	if len(more) > 0 {
		s += ". Important: " + strings.Join(more, "; ")
	}
	s += m.Style
	if strings.HasPrefix(name, "frei/") {
		s += " The subject stands alone on a completely plain, flat, evenly lit light grey background without any shadow, gradient or scenery."
	}
	return s, m.W, m.H
}

// StudioTranslate: Auftrag an die Text-KI, den Wunsch ins Englische zu bringen.
func StudioTranslate(text string) Prompt {
	return Prompt{
		System: "You translate short wishes about a fantasy painting into English for an image generator. Answer only with the English wish, phrased as what the picture shows. No explanation.",
		User:   text, Tokens: 120, Limit: 300,
	}
}

type studioGroup struct {
	name string
	dirs []string
}

func studioGroups() []studioGroup {
	return []studioGroup{
		{i18n.T("Eben gesehen"), nil},
		{i18n.T("Helden"), []string{"held"}},
		{i18n.T("Gegner"), []string{"gegner"}},
		{i18n.T("Leute"), []string{"leute"}},
		{i18n.T("Szenen"), []string{"szene", "grund"}},
		{i18n.T("Dinge"), []string{"klein", "ding", "einzig", "stoff", "kueche", "rune", "wappen"}},
		{i18n.T("Zauber"), []string{"zauber", "talent"}},
		{i18n.T("Landschaft"), []string{"land", "boden"}},
		{i18n.T("Neu gemalt"), nil},
	}
}

// StudioGroups: Zahl der Reiter.
func StudioGroups() int { return len(studioGroups()) }

// List: Bilder der gewählten Gruppe.
func (c *Studio) List() []string {
	switch c.Group {
	case 0:
		return c.Here
	case len(studioGroups()) - 1:
		var out []string
		for _, n := range paint.Names() {
			if w := c.Wishes[n]; w != nil && (w.Want > 0 || w.Err != "" || len(w.Takes) > 0) {
				out = append(out, n)
			}
		}
		return out
	}
	dirs := studioGroups()[c.Group].dirs
	var out, maps []string
	for _, n := range paint.Names() {
		switch {
		case !slices.Contains(dirs, studioDir(n)):
		case strings.HasPrefix(n, "frei/"):
			maps = append(maps, n) // Figuren der Karte hinter die Gemälde
		default:
			out = append(out, n)
		}
	}
	return append(out, maps...)
}

// Rows: Zeilen im offenen Bild: die Gründe, dann der freie Wunsch.
func (c *Studio) Rows() int { return len(StudioReasons(c.Open)) + 1 }

// Wish: Wunsch zum offenen Bild, nie nil.
func (c *Studio) Wish() *Wish {
	w := c.Wishes[c.Open]
	if w == nil {
		w = &Wish{}
		c.Wishes[c.Open] = w
	}
	return w
}

// studioUmlauts: Dateinamen lesbar machen; „euer“ und „auer“ bleiben.
var studioUmlauts = strings.NewReplacer("euer", "euer", "auer", "auer", "ae", "ä", "oe", "ö", "ue", "ü")

// StudioLabel: wie das Bild in der Malstube heißt.
func StudioLabel(name string) string {
	_, id, _ := strings.Cut(strings.TrimPrefix(name, "frei/"), "/")
	out := ""
	switch studioDir(name) {
	case "held":
		race, class, _ := strings.Cut(id, "_")
		ra, ok1 := content.Get().Race(race)
		cl, ok2 := content.Get().Class(class)
		if ok1 && ok2 {
			out = ra.Name.S() + " · " + cl.Name.S()
		}
	case "gegner":
		if e, ok := content.Get().Enemy(id); ok {
			out = e.Name.S()
		}
	case "zauber":
		if s, ok := content.Get().Spell(id); ok {
			out = s.Name.S()
		}
	}
	if out == "" {
		parts := strings.Split(id, "_")
		for len(parts) > 1 && (len(parts[0]) == 1 || parts[0] == "kd" || parts[0] == "kf") {
			parts = parts[1:]
		}
		for i, p := range parts {
			if i == 0 && p != "" {
				r := []rune(p)
				parts[i] = strings.ToUpper(string(r[0])) + string(r[1:])
			}
		}
		out = studioUmlauts.Replace(strings.Join(parts, " "))
	}
	return out
}

func (w *Wish) mark(st sty, busy bool) string {
	switch {
	case w == nil:
		return ""
	case busy:
		return st.accent.Render(i18n.T("wird gemalt"))
	case w.Want > 0:
		return st.accent.Render(i18n.T("wartet"))
	case w.Err != "":
		return st.danger.Render(i18n.T("Fehler"))
	case w.Used > 0:
		return st.ok.Render(i18n.T("✓ ersetzt"))
	case len(w.Takes) > 0:
		return st.gold.Render(i18n.T("neu da"))
	}
	return ""
}

// Höhe einer Karte der Übersicht: Bild, Name, Stand.
const (
	studioLow  = 8
	studioHigh = 11
)

// RenderStudio zeigt die Übersicht oder das offene Bild.
func RenderStudio(c *Studio, w, h int, p Palette, o Options) string {
	st := styles(p)
	st.o = o
	if w < 40 || h < 16 {
		return fit([]string{i18n.T("Fenster zu klein für Deimelis")}, w, h)
	}
	full := h
	h = dlgH(h)
	iw := roomW(w, 124)
	if c.Open != "" {
		return fit(place(c.detail(iw, h, st, o), w, full), w, full)
	}
	var tabs []string
	line := ""
	for i, g := range studioGroups() {
		s := " " + g.name + " "
		if i == c.Group {
			s = st.gold.Reverse(true).Render(s)
		} else {
			s = st.muted.Render(s)
		}
		if line != "" && lipgloss.Width(line)+1+lipgloss.Width(s) > iw {
			tabs, line = append(tabs, line), ""
		}
		if line != "" {
			line += " "
		}
		line += o.tab(s, StudioGroupTab+i)
	}
	head := append(append(tabs, line), "")
	foot := append([]string{"", c.where(st, iw)}, st.keyRows(st.muted, i18n.T("←→ ↑↓ wählen · Tab Gruppe · Enter öffnen · x Auswahl ausgeben · Esc zurück"), iw)...)
	room := h - 2 - len(head) - len(foot)
	list := c.List()
	shown := max(1, room/studioLow)
	cellH := min(max(room/shown, studioLow), studioHigh)
	cell := 2*(cellH-2) + 3
	cols := max(1, iw/cell)
	c.Cols = cols
	c.Sel = min(max(c.Sel, 0), max(0, len(list)-1))
	body := []string{}
	if len(list) == 0 {
		note := i18n.T("Hier ist noch nichts. In den anderen Gruppen findest du alle Bilder.")
		for _, l := range wrap(note, iw) {
			body = append(body, st.muted.Render(l))
		}
	}
	total := (len(list) + cols - 1) / cols
	first := max(0, min(c.Sel/cols-shown/2, total-shown))
	for y := first; y < min(total, first+shown); y++ {
		rows := make([]string, cellH)
		for x := range cols {
			i := y*cols + x
			if i >= len(list) {
				break
			}
			for k, l := range c.card(list[i], i == c.Sel, cell, cellH, st) {
				rows[k] += o.pick(l, NoTab, i)
			}
		}
		body = append(body, rows...)
	}
	title := i18n.T("Malstube · Deimelis")
	if total > shown {
		title += fmt.Sprintf(" · %d/%d", c.Sel+1, len(list))
	}
	lines := append(head, steady(body, nil, room)...)
	return fit(place(frame(steady(lines, foot, h-2), iw, title, st, o), w, full), w, full)
}

func (c *Studio) card(name string, on bool, cell, cellH int, st sty) []string {
	pic := Art{ID: "bild/" + name, Cols: cell - 3, Rows: cellH - 2}.lines(st.base)
	l, r, ns := " ", " ", st.text
	if on {
		l, r, ns = st.accent.Render("▐"), st.accent.Render("▌"), st.gold
	}
	var out []string
	for i := range cellH - 2 {
		s := strings.Repeat(" ", cell-3)
		if i < len(pic) {
			s = pic[i]
		}
		out = append(out, l+s+r+" ")
	}
	mark := c.Wishes[name].mark(st, c.Busy == name)
	if mark == "" && strings.HasPrefix(name, "frei/") && studioDir(name) != "land" {
		mark = st.muted.Render(i18n.T("auf der Karte"))
	}
	return append(out,
		" "+ns.Render(padCell(ansi.Truncate(StudioLabel(name), cell-2, "…"), cell-1)),
		" "+mark+strings.Repeat(" ", max(0, cell-1-lipgloss.Width(mark))))
}

func (c *Studio) where(st sty, iw int) string {
	s := st.danger.Render(i18n.T("Noch keine Bild-KI eingerichtet: I öffnet KI-Texte, dort „Bilder deiner Taten“, a Adresse, m Modell."))
	switch {
	case c.Note != "":
		s = st.ok.Render(c.Note)
	case c.Ready && c.Own:
		s = st.ok.Render(fmt.Sprintf(i18n.T("Malt auf deiner eigenen KI: %s"), c.Where))
	case c.Ready:
		s = st.gold.Render(fmt.Sprintf(i18n.T("Malt bei: %s. Das kann etwas kosten."), c.Where))
	}
	return ansi.Truncate(s, iw, "…")
}

// detail: Original und neue Fassungen nebeneinander, darunter der Wunsch.
func (c *Studio) detail(iw, h int, st sty, o Options) []string {
	w := c.Wish()
	keys := i18n.T("↑↓ Zeile · Enter ankreuzen · ←→ Fassung · m neu malen · n nehmen · o Original · Esc zurück")
	if c.Typing {
		keys = i18n.T("Enter fertig · Esc fertig")
	}
	foot := append([]string{"", c.where(st, iw)}, st.keyRows(st.muted, keys, iw)...)

	ids := StudioReasons(c.Open)
	half := (iw - 3) / 2
	var form []string
	rows := (len(ids) + 1) / 2
	for y := range rows {
		cell := func(i int) string {
			if i >= len(ids) {
				return strings.Repeat(" ", half)
			}
			box, s := "[ ] ", st.text
			if slices.Contains(w.Reasons, ids[i]) {
				box, s = "[x] ", st.ok
			}
			mark := "  "
			if c.Row == i {
				mark = st.accent.Render("▶ ")
			}
			return st.pick(c.Row == i, mark+s.Render(box+studioReasonText(ids[i])), half, NoTab, i)
		}
		form = append(form, cell(y)+"   "+cell(y+rows))
	}
	mark, text := "  ", st.text.Render(w.Text)
	if w.Text == "" && !c.Typing {
		text = st.muted.Render(i18n.T("eigener Wunsch, etwa „Klinge viel schmaler“"))
	}
	if c.Typing {
		text = st.gold.Render(ansi.TruncateLeft(w.Text, max(0, lipgloss.Width(w.Text)-iw+14), "…") + "▏")
	}
	if c.Row == len(ids) {
		mark = st.accent.Render("▶ ")
	}
	form = append(form, st.pick(c.Row == len(ids), mark+st.accent.Render(i18n.T("Wunsch"))+"  "+text, iw, NoTab, len(ids)))
	state := st.muted.Render(i18n.T("Kreuze an, was stört, oder schreib deinen Wunsch. m malt zwei neue Fassungen, während du weiterspielst."))
	switch {
	case w.Err != "":
		state = st.danger.Render(w.Err)
	case w.Want > 0 && c.Busy == c.Open:
		state = st.accent.Render(fmt.Sprintf(i18n.T("Wird gerade gemalt, noch %d. Du kannst weiterspielen."), w.Want))
	case w.Want > 0:
		state = st.accent.Render(i18n.T("Wartet, bis die Bild-KI frei ist. Du kannst weiterspielen."))
	}
	form = append(form, "", ansi.Truncate(state, iw, "…"))

	room := h - 2 - len(foot) - len(form) - 3
	takes := append([]int{0}, w.Takes...)
	if len(takes) > StudioTakes+1 {
		takes = append(takes[:1:1], takes[len(takes)-StudioTakes:]...)
	}
	c.Take = min(max(c.Take, 0), len(takes)-1)
	cw := (iw - 3*StudioTakes) / (StudioTakes + 1)
	pw, ph := paint.Size(paint.Fixed(c.Open))
	var pics []string
	for i, n := range takes {
		id := paint.Fixed(c.Open)
		label := i18n.T("Original")
		if n > 0 {
			id, label = StudioTake(c.Open, n), fmt.Sprintf(i18n.T("Fassung %d"), i)
			if a, b := paint.Size(id); a > 0 {
				pw, ph = a, b
			}
		}
		if n == w.Used {
			label += i18n.T(" · im Spiel")
		}
		cols, rows := cw, max(1, room)
		if pw > 0 && ph > 0 {
			if r := cols * ph / pw / 2; r < rows {
				rows = max(r, 1)
			} else {
				cols = min(cols, max(1, rows*2*pw/ph))
			}
		}
		var col []string
		if pic := (Art{ID: "bild/" + id, Cols: cols, Rows: rows, Pale: i != c.Take}).lines(st.base); pic != nil {
			pad := strings.Repeat(" ", (cw-cols)/2)
			for _, l := range pic {
				col = append(col, o.pick(pad+l+strings.Repeat(" ", cw-cols-len(pad)), StudioTakeTab, i))
			}
		}
		for len(col) < room {
			col = append(col, strings.Repeat(" ", cw))
		}
		ls := st.muted
		if i == c.Take {
			ls, label = st.gold, "▶ "+label
		}
		col = append(col, o.pick(ls.Render(padCell(strings.Repeat(" ", max(0, (cw-lipgloss.Width(label))/2))+label, cw)), StudioTakeTab, i))
		if pics == nil {
			pics = col
		} else {
			pics = joinH(pics, col, 3)
		}
	}
	if len(takes) == 1 { // rechts ist noch Platz: was die Bild-KI bisher gelesen hat
		m, _ := paint.MotifOf(c.Open)
		var side []string
		side = append(side, st.accent.Render(i18n.T("So wurde es beschrieben:")))
		for _, l := range wrap(m.Text+".", max(20, iw-cw-3)) {
			side = append(side, st.muted.Render(l))
		}
		pics = joinH(pics, side[:min(len(side), len(pics))], 3)
	}
	lines := append(append(pics, ""), form...)
	return frame(steady(lines, foot, h-2), iw, StudioLabel(c.Open)+" · "+i18n.T("Malstube"), st, o)
}
