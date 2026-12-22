package view

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Eigene Abenteuer: Liste (Forge) und Welt-Editor.

// ForgeItem: ein Abenteuer der Liste.
type ForgeItem struct {
	A     *adventure.Adventure
	Saved time.Time
}

// Forge: Bildschirm „Eigene Abenteuer“.
type Forge struct {
	List    []ForgeItem
	Sel     int
	Confirm bool // zweites d löscht
}

// ToolTab: Reiter-Kennung der Werkzeuge für die Maus.
const ToolTab = 2

// PlaneEdit: Ebene des Welt-Editors für Mausklicks.
const PlaneEdit = "editor"

// ToolName: Name eines Werkzeugs.
func ToolName(t adventure.Tool) string {
	switch {
	case t < adventure.ToolPlace:
		return BiomeName(world.Biome(t))
	case t == adventure.ToolStart:
		return i18n.T("Startpunkt")
	}
	return KindName(world.Kinds[t-adventure.ToolPlace])
}

func troubleText(e *adventure.Editor, f adventure.Finding) string {
	name := ""
	if f.Place >= 0 && f.Place < len(e.W.Places) {
		name = e.W.Places[f.Place].Name
	}
	switch f.Kind {
	case adventure.NoStart:
		return i18n.T("Der Start liegt nicht auf begehbarem Land.")
	case adventure.NoVillage:
		return i18n.T("Vom Start aus ist keine Siedlung erreichbar.")
	case adventure.NoTower:
		return i18n.T("Es fehlt ein erreichbarer Turm für den Endgegner.")
	case adventure.FewCrypts:
		return fmt.Sprintf(i18n.T("Weniger als %d Ruinen und Türme: „Das verlorene Salz“ wird kürzer."), adventure.MinCrypts)
	case adventure.Drowned:
		return fmt.Sprintf(i18n.T("%s liegt auf unbegehbarem Gelände."), name)
	case adventure.CutOff:
		return fmt.Sprintf(i18n.T("%s ist vom Start aus nicht erreichbar."), name)
	case adventure.NoGoal:
		if name != "" {
			return fmt.Sprintf(i18n.T("Schritt %d: %s ist nicht erreichbar."), f.Step, name)
		}
		return fmt.Sprintf(i18n.T("Schritt %d: Der Ort fehlt oder passt nicht zum Ziel."), f.Step)
	case adventure.SameLair:
		return fmt.Sprintf(i18n.T("Schritt %d: Im Turm %s wartet schon der Endgegner."), f.Step, name)
	case adventure.NoTitle:
		return fmt.Sprintf(i18n.T("Schritt %d hat keinen Titel."), f.Step)
	case adventure.OneOption:
		return fmt.Sprintf(i18n.T("Schritt %d: Eine Entscheidung braucht zwei Antworten."), f.Step)
	case adventure.Homeless:
		return fmt.Sprintf(i18n.T("%s hat keine Heimat und begegnet niemandem."), ownName(e, f.Own))
	case adventure.Plain:
		return fmt.Sprintf(i18n.T("%s hat keine Wirkung."), ownName(e, f.Own))
	case adventure.NoHoard:
		return fmt.Sprintf(i18n.T("%s: Die Gruft gibt es nicht mehr."), ownName(e, f.Own))
	case adventure.NoWay:
		return fmt.Sprintf(i18n.T("%s, Ebene %d: Kein Weg führt von Treppe zu Treppe."), name, f.Floor)
	case adventure.Sealed:
		return fmt.Sprintf(i18n.T("%s, Ebene %d: Etwas ist eingemauert und nicht zu erreichen."), name, f.Floor)
	case adventure.NoLair:
		return i18n.T("Das Finale braucht einen erreichbaren Turm.")
	}
	return string(f.Kind)
}

// RenderEdit: Welt-Editor, links die Karte, rechts Werkzeuge und Prüfung.
func RenderEdit(e *adventure.Editor, w, h int, p Palette, o Options) string {
	st := styles(p)
	st.o = o
	if w < 40 || h < 14 {
		return fit([]string{i18n.T("Fenster zu klein für Deimelis")}, w, h)
	}
	if e.Plot != nil {
		return renderPlot(e, w, h, st, o)
	}
	if e.Shop != nil {
		return renderShop(e, w, h, st, o)
	}
	if e.Dig != nil {
		return renderDig(e, w, h, p, st, o)
	}
	keys := i18n.T("Leertaste anwenden · Tab Werkzeug · b Pinsel · p Stift · f Fläche füllen · g alles füllen · e aufnehmen · r umbenennen · x Ort entfernen · z zurück · y wieder vor · c nächster Mangel · + näher · - weiter weg · s Geschichte · w Werkstatt · u Gruft bauen · o Probespiel · t Titel · v Verfasser · n Klappentext · d Schwierigkeit · Enter spielen · Esc fertig")
	// Der Fuß behält seine Höhe, auch wenn gerade ein Textfeld offen ist.
	full := st.keyRows(st.muted, keys, w-2)
	if e.Field != adventure.NoField {
		keys = fieldKeys(e)
	}
	foot := st.keyRows(st.muted, keys, w-2)
	for len(foot) < len(full) {
		foot = append(foot, "")
	}
	bh := h - len(foot)
	side := min(42, w/2)
	mw := w - side - 1
	title := e.A.Title
	if e.Dirty {
		title += " *"
	}
	left := tightFrame(editMap(e, mw-2, bh-2, p, o), mw-2, title, st, o)
	right := frame(steady(editSide(e, side-4, bh-2, st, o), nil, bh-2), side-4, i18n.T("Welt-Editor"), st, o)
	lines := joinH(left, right, 1)
	for _, l := range foot {
		lines = append(lines, " "+l)
	}
	return fit(lines, w, h)
}

// editMap: Karte um die Stelle, ein Zeichen fasst Zoom Felder in der Breite.
func editMap(e *adventure.Editor, iw, ih int, p Palette, o Options) []string {
	z := e.Zoom
	x0 := clampView(e.X-iw/2*z, iw*z, e.W.W)
	y0 := clampView(e.Y-ih/2*z, ih*z, e.W.H)
	base := toRGB(p.Bg)
	grid := make([][]mcell, ih)
	for r := range ih {
		grid[r] = make([]mcell, iw)
		for c := range iw {
			x, y := x0+c*z, y0+r*z
			if !e.W.In(x, y) {
				grid[r][c] = mcell{' ', base, base, false}
				continue
			}
			bg, ch, fg := cellColors(e.W.At(x, y))
			if z == 1 && e.Under(x, y) {
				bg = bg.mix(rgb{255, 255, 255}, 0.28)
			}
			grid[r][c] = mcell{ch, fg, bg, false}
		}
	}
	put := func(x, y int, m mcell) (int, int, bool) {
		c, r := (x-x0)/z, (y-y0)/z
		if x < x0 || y < y0 || c >= iw || r >= ih {
			return 0, 0, false
		}
		grid[r][c] = m
		return c, r, true
	}
	bad := map[int]bool{}
	for _, f := range e.Found {
		bad[f.Place] = true
	}
	color := func(i int) rgb {
		if bad[i] {
			return hurtFg
		}
		return placeColor(e.W.Places[i].Kind)
	}
	for i, pl := range e.W.Places { // erst alle Zeichen, dann die Schilder dazwischen
		put(pl.X, pl.Y, mcell{placeGlyph(pl.Kind), color(i), labelBg, true})
	}
	for i, pl := range e.W.Places {
		fg := color(i)
		c, r, ok := put(pl.X, pl.Y, mcell{placeGlyph(pl.Kind), fg, labelBg, true})
		if !ok || z > 2 && pl.Kind == world.Village {
			continue
		}
		label := []rune(" " + pl.Name + " ")
		if c+1+len(label) > iw {
			continue
		}
		free := true
		for k := range label {
			free = free && grid[r][c+1+k].bg != labelBg
		}
		for k, ch := range label {
			if free {
				grid[r][c+1+k] = mcell{ch, fg, labelBg, true}
			}
		}
	}
	put(e.W.Start.X, e.W.Start.Y, mcell{'@', heroFg, heroBg, true})
	mark := '+'
	if e.Pen {
		mark = '●'
	}
	put(e.X, e.Y, mcell{mark, labelBg, rgb{255, 255, 255}, true})
	gr := Grid{Plane: PlaneEdit, X0: x0, Y0: y0, CW: 1, CH: 1, Scale: float64(z)}
	rows := make([]string, 0, ih)
	for _, row := range grid {
		var cw cellWriter
		for _, m := range row {
			cw.put(m.ch, m.fg, m.bg, m.bold)
		}
		rows = append(rows, o.cell(cw.String(), gr, len(rows)))
	}
	return rows
}

// editField: das offene Textfeld.
func editField(e *adventure.Editor, w int, st sty) []string {
	out := append(wrapStyled(st.accent, fieldName(e), w), "")
	out = append(out, wrapStyled(st.gold, e.Text+"▏", w)...)
	out = append(out, "", st.muted.Render(fmt.Sprintf(i18n.T("%d von %d Zeichen"), len([]rune(e.Text)), e.Limit())), "")
	return append(out, museLines(e, w, st)...)
}

// fieldName: was in das offene Textfeld gehört.
func fieldName(e *adventure.Editor) string {
	switch e.Field {
	case adventure.FieldPlace:
		return i18n.T("Name des Ortes")
	case adventure.FieldTitle:
		return i18n.T("Titel des Abenteuers")
	case adventure.FieldAuthor:
		return i18n.T("Verfasser, so wie Freunde dich sehen")
	case adventure.FieldNote:
		return i18n.T("Klappentext: worum geht es?")
	case adventure.FieldPlot:
		return plotLabel(e, e.PlotFields()[e.Plot.Field])
	case adventure.FieldIdea:
		return i18n.T("Worum soll es gehen? Ein Satz genügt, leer geht auch.")
	case adventure.FieldShop:
		return shopLabel(e, e.ShopFields()[e.Shop.Field])
	}
	return ""
}

// clampView: Anfang des Ausschnitts, ohne unnötig über den Rand zu schauen.
func clampView(from, n, size int) int {
	if n >= size {
		return (size - n) / 2
	}
	return min(max(from, 0), size-n)
}

func editSide(e *adventure.Editor, w, h int, st sty, o Options) []string {
	if e.Field != adventure.NoField {
		return editField(e, w, st)
	}
	var out []string
	// Werkzeuge in zwei Spalten, die Farbe steht nie allein
	cw := (w - 1) / 2
	cells := make([]string, 0, adventure.ToolCount)
	for i := range adventure.ToolCount {
		t := adventure.Tool(i)
		icon := ""
		var ic cellWriter
		switch {
		case t < adventure.ToolPlace:
			l := looks[t]
			ic.put(l.glyphs[0], l.fg, l.hi, false)
			ic.put(' ', l.fg, l.hi, false)
		case t == adventure.ToolStart:
			ic.put('@', heroFg, heroBg, true)
			ic.put(' ', heroFg, heroBg, true)
		default:
			k := world.Kinds[t-adventure.ToolPlace]
			ic.put(placeGlyph(k), placeColor(k), labelBg, true)
			ic.put(' ', placeColor(k), labelBg, true)
		}
		icon = ic.String()
		mark, style := " ", st.text
		if t == e.Tool {
			mark, style = "▶", st.gold
			if o.Plain {
				mark = ">"
			}
		}
		cells = append(cells, st.pick(t == e.Tool, mark+icon+" "+style.Render(ansi.Truncate(ToolName(t), cw-4, "…")), cw, ToolTab, i))
	}
	half := (len(cells) + 1) / 2
	for i := range half {
		line := cells[i]
		if i+half < len(cells) {
			line += " " + cells[i+half]
		}
		out = append(out, line)
	}
	var info []string // bei wenig Platz fallen die letzten Zeilen weg, nie die Prüfung
	row := func(name, val string) {
		info = append(info, st.muted.Render(padCell(name, 11))+st.text.Render(ansi.Truncate(val, w-11, "…")))
	}
	out = append(out, "")
	pen := i18n.T("oben")
	if e.Pen {
		pen = i18n.T("unten, Gehen malt")
	}
	if e.Tool < adventure.ToolPlace {
		d := adventure.Brushes[e.Brush]*2 + 1
		row(i18n.T("Pinsel"), fmt.Sprintf(i18n.T("Größe %d"), d))
		row(i18n.T("Stift"), pen)
	} else {
		row(i18n.T("Pinsel"), "–")
		row(i18n.T("Stift"), "–")
	}
	here := BiomeName(e.W.At(e.X, e.Y).Biome)
	if i := e.W.PlaceAt(e.X, e.Y); i >= 0 {
		here = e.W.Places[i].Name + ", " + KindName(e.W.Places[i].Kind)
		if e.Built(i) {
			here += i18n.T(", selbst gebaut")
		}
	}
	row(i18n.T("Hier"), here)
	row(i18n.T("Feld"), fmt.Sprintf(i18n.T("%d, %d von %d × %d"), e.X, e.Y, e.W.W, e.W.H))
	row(i18n.T("Orte"), fmt.Sprintf(i18n.T("%d von höchstens %d"), len(e.W.Places), adventure.MaxPlaces))
	tale := i18n.T("frei wählbar")
	if e.A.Story != nil {
		tale = fmt.Sprintf(i18n.T("eigene, %d Schritte"), len(e.A.Story.Steps))
	}
	row(i18n.T("Geschichte"), tale)
	row(i18n.T("Werkstatt"), fmt.Sprintf(i18n.T("%d Figuren, %d Gegenstände"), len(e.A.Beasts), len(e.A.Relics)))
	row(i18n.T("Grüfte"), fmt.Sprintf(i18n.T("%d selbst gebaut"), len(e.A.Plans)))
	row(i18n.T("Schwere"), hardMarks(e.A.Hard))
	row(i18n.T("Schritte"), fmt.Sprintf(i18n.T("%d zurück, %d vor"), e.Undos(), e.Redos()))
	out = append(out, info[:min(len(info), max(0, h-len(out)-4))]...)
	if len(out)+4 <= h {
		out = append(out, "")
	}
	out = append(out, st.accent.Render(i18n.T("Prüfung")))
	if len(e.Found) == 0 {
		return append(out, wrapStyled(st.ok, i18n.T("Alles gut: Die Welt lässt sich spielen."), w)...)
	}
	room := h - len(out)
	for i, f := range e.Found {
		style := st.text
		if f.Stops {
			style = st.danger
		}
		ls := wrapStyled(style, "! "+troubleText(e, f), w)
		if len(ls) > room-1 && (i < len(e.Found)-1 || len(ls) > room) {
			out = append(out, st.muted.Render(fmt.Sprintf(i18n.T("und %d weitere"), len(e.Found)-i)))
			break
		}
		room -= len(ls)
		out = append(out, ls...)
	}
	return out
}

// RenderForge: Liste der eigenen Abenteuer, rechts eine kleine Karte.
func RenderForge(c Forge, maps func(i, iw, ih int) []string, w, h int, p Palette, o Options) string {
	st := styles(p)
	st.o = o
	if w < 20 || h < 6 {
		return fit([]string{i18n.T("Fenster zu klein für Deimelis")}, w, h)
	}
	full := h
	h = dlgH(h)
	iw := min(w-4, 104)
	lw := min(40, iw)
	wide := iw >= lw+4+28
	if !wide {
		lw = iw
	}
	keys := i18n.T("n neues Abenteuer · Esc zurück")
	if len(c.List) > 0 {
		keys = i18n.T("↑↓ wählen · Enter spielen · e bearbeiten · n neues Abenteuer · d löschen · Esc zurück")
	}
	if c.Confirm {
		keys = i18n.T("Noch einmal d: dieses Abenteuer für immer löschen. Andere Taste bricht ab.")
	}
	foot := append([]string{""}, st.keyRows(st.muted, keys, iw)...)
	room := h - 2 - len(foot)
	sel := min(max(c.Sel, 0), max(0, len(c.List)-1))
	if len(c.List) == 0 {
		body := wrapStyled(st.gold, i18n.T("Noch kein eigenes Abenteuer"), iw)
		body = append(body, "")
		body = append(body, wrapStyled(st.text, i18n.T("Hier baust du eigene Welten: Gelände malen, Dörfer, Ruinen und Türme setzen, benennen und gleich darin spielen. Deine Helden aus eigenen Abenteuern kommen nicht in die Hallen der Gefallenen."), iw)...)
		return fit(place(frame(steady(body, foot, h-2), iw, i18n.T("Eigene Abenteuer · Deimelis"), st, o), w, full), w, full)
	}
	var left []string
	for i, x := range c.List {
		mark, style := "  ", st.text
		if i == sel {
			mark, style = "▶ ", st.gold
		}
		left = append(left, st.pick(i == sel, mark+style.Render(x.A.Title), lw, NoTab, i))
	}
	if len(left) > room {
		from := min(max(sel-room/2, 0), len(left)-room)
		left = left[from : from+room]
	}
	if !wide {
		return fit(place(frame(steady(left, foot, h-2), iw, i18n.T("Eigene Abenteuer · Deimelis"), st, o), w, full), w, full)
	}
	rw := iw - lw - 4
	a := c.List[sel].A
	info := wrapStyled(st.gold, a.Title, rw)
	if a.Author != "" {
		info = append(info, wrapStyled(st.text, i18n.T("Von ")+a.Author, rw)...)
	}
	if len(a.Origins) > 0 {
		info = append(info, wrapStyled(st.muted, i18n.T("Nach einer Vorlage von ")+strings.Join(a.Origins, ", "), rw)...)
	}
	ww, wh := world.Dims(a.Land.Size)
	info = append(info, wrapStyled(st.muted, fmt.Sprintf(i18n.T("%d × %d Felder, %d Orte · geändert %s"), ww, wh, len(a.Land.Places), c.List[sel].Saved.Local().Format("02.01.2006 15:04")), rw)...)
	if a.Note != "" {
		note := wrapStyled(st.text, a.Note, rw)
		info = append(append(info, ""), note[:min(len(note), 5)]...)
	}
	if mh := room - len(info) - 1; mh >= 4 && maps != nil {
		info = append(append(maps(sel, rw, min(mh, 14)), ""), info...)
	}
	return fit(place(frame(steady(joinH(left, info, 4), foot, h-2), iw, i18n.T("Eigene Abenteuer · Deimelis"), st, o), w, full), w, full)
}

// MiniMap: ganze Welt auf iw × ih Zeichen (Halbblöcke).
func MiniMap(w *world.World, iw, ih int, p Palette) []string {
	base := toRGB(p.Bg)
	s := max(float64(w.W)/float64(iw), float64(w.H)/float64(2*ih))
	ox, oy := (iw-int(float64(w.W)/s))/2, (2*ih-int(float64(w.H)/s))/2
	px := func(c, r int) rgb {
		x, y := int(float64(c-ox)*s), int(float64(r-oy)*s)
		if c < ox || r < oy || !w.In(x, y) {
			return base
		}
		bg, _, _ := cellColors(w.At(x, y))
		return bg
	}
	rows := make([]string, ih)
	for r := range ih {
		var cw cellWriter
		for c := range iw {
			cw.put('▀', px(c, 2*r), px(c, 2*r+1), false)
		}
		rows[r] = cw.String()
	}
	return rows
}
