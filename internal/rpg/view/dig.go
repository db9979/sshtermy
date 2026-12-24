package view

import (
	"fmt"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/cellar"
)

// Gruft-Baukasten des Editors: links die Ebene, rechts Werkzeuge, Bewohner
// und Prüfung.

// PlaneDig: Ebene des Baukastens für Szene und Mausklicks.
const PlaneDig = "bau"

// Reiter-Kennungen des Baukastens für die Maus.
const (
	DigToolTab  = 7
	DigFloorTab = 8
)

func digToolName(t adventure.DigTool, last bool) string {
	switch t {
	case adventure.DigFloor:
		return i18n.T("Boden")
	case adventure.DigWall:
		return i18n.T("Mauer")
	case adventure.DigUp:
		return i18n.T("Treppe herein")
	case adventure.DigDown:
		if last {
			return i18n.T("Herr der Gruft")
		}
		return i18n.T("Treppe weiter")
	case adventure.DigChest:
		return i18n.T("Truhe")
	case adventure.DigShrine:
		return i18n.T("Schrein")
	case adventure.DigRiddle:
		return i18n.T("Rätselpforte")
	case adventure.DigForge:
		return i18n.T("Schmiede")
	case adventure.DigBones:
		return i18n.T("Knochen")
	}
	return i18n.T("Gegner")
}

var digIcons = map[adventure.DigTool]cellar.Tile{adventure.DigFloor: cellar.Floor, adventure.DigWall: cellar.Wall, adventure.DigUp: cellar.Up,
	adventure.DigDown: cellar.Down, adventure.DigChest: cellar.Chest, adventure.DigShrine: cellar.Shrine, adventure.DigRiddle: cellar.Riddle,
	adventure.DigForge: cellar.Forge, adventure.DigBones: cellar.Bones}

// dwellerName: Name eines Wesens oder einer eigenen Figur.
func dwellerName(e *adventure.Editor, ref string) string {
	if ref == "" {
		return i18n.T("wählt das Spiel")
	}
	return foeName(e, ref)
}

func renderDig(e *adventure.Editor, w, h int, p Palette, st sty, o Options) string {
	keys := i18n.T("Leertaste bauen · Tab Werkzeug · b Pinsel · p Stift · v voriger Gegner · n nächster Gegner · c zu zweit · m Herr der Gruft · e nächste Ebene · a Ebene dazu · x Ebene weg · r neu würfeln · o wie vom Spiel · + näher · - ganze Ebene · z zurück · y wieder vor · Esc zur Karte")
	foot := st.keyRows(st.muted, keys, w-2)
	bh := h - len(foot)
	side := min(42, w/2)
	mw := w - side - 1
	i := e.W.PlaceAt(e.Dig.At.X, e.Dig.At.Y)
	title := e.W.Places[i].Name + ", " + KindName(e.W.Places[i].Kind)
	if e.Dirty {
		title += " *"
	}
	left := tightFrame(digMap(e, mw-2, bh-2, p, o), mw-2, title, st, o)
	right := frame(steady(digSide(e, side-4, bh-2, st, o), nil, bh-2), side-4, i18n.T("Gruft-Baukasten"), st, o)
	lines := joinH(left, right, 1)
	for _, l := range foot {
		lines = append(lines, " "+l)
	}
	return fit(lines, w, h)
}

// digGrid: Ausschnitt der Ebene, möglichst groß. Passt sie ganz hinein, steht
// sie mittig, sonst folgt der Blick der Stelle.
func digGrid(e *adventure.Editor, iw, ih int, o Options) Grid {
	cw, ch := fitZoom(cellar.W, cellar.H, iw, ih)
	if o.Scene != nil {
		ch = max(1, min(iw/(2*cellar.W), ih/cellar.H))
		if e.Dig.Zoom >= 0 && 4*ih > 5*ch*cellar.H { // sonst bliebe viel leer
			ch++
		}
		cw = 2 * ch
	}
	if e.Dig.Zoom > 0 {
		ch++
		cw = 2 * ch
	}
	gr := Grid{Plane: PlaneDig, CW: cw, CH: ch}
	gr.X0 = clampView(e.Dig.X-iw/cw/2, iw/cw, cellar.W)
	gr.Y0 = clampView(e.Dig.Y-ih/ch/2, ih/ch, cellar.H)
	return gr
}

func digMap(e *adventure.Editor, iw, ih int, p Palette, o Options) []string {
	gr := digGrid(e, iw, ih, o)
	if o.Scene != nil {
		return o.cells(o.Scene(gr, iw, ih), gr)
	}
	d, l := e.Dig, e.DigLevel()
	last := d.Floor == len(e.DigPlan().Levels)-1
	base := toRGB(p.Bg)
	wg := make([][]mcell, max(1, ih/gr.CH))
	for r := range wg {
		wg[r] = make([]mcell, max(1, iw/gr.CW))
		for c := range wg[r] {
			x, y := gr.X0+c, gr.Y0+r
			if x < 0 || y < 0 || x >= cellar.W || y >= cellar.H {
				wg[r][c] = mcell{' ', base, base, false}
				continue
			}
			t := l.At(x, y)
			if t == cellar.Down && last {
				t = cellar.Altar
			}
			gl, fg, bg, bold := cryptCell(t)
			if i := l.FoeAt(x, y); i >= 0 {
				gl, fg, bold = '?', hurtFg, true
				if k := l.Foes[i].Kind; k != "" {
					x, _ := e.A.Foe(k)
					gl = []rune(x.Glyph)[0]
				}
			}
			if e.DigUnder(x, y) {
				bg = bg.mix(rgb{255, 255, 255}, 0.28)
			}
			if x == d.X && y == d.Y {
				fg, bg, bold = labelBg, rgb{255, 255, 255}, true
				if gl == '·' || gl == '▓' {
					gl = '+'
				}
			}
			wg[r][c] = mcell{gl, fg, bg, bold}
		}
	}
	out := make([]string, 0, ih)
	for _, row := range zoomed(wg, gr.CW, gr.CH, iw, ih, base) {
		var w cellWriter
		for _, m := range row {
			w.field(m.ch, m.fg, m.bg, m.bold)
		}
		out = append(out, w.String())
	}
	return o.cells(out, gr)
}

func digSide(e *adventure.Editor, w, h int, st sty, o Options) []string {
	d, p, l := e.Dig, e.DigPlan(), e.DigLevel()
	last := d.Floor == len(p.Levels)-1
	arrow := func(on bool) string {
		switch {
		case !on:
			return " "
		case o.Plain:
			return ">"
		}
		return "▶"
	}
	var out []string
	// Ebenen als Reiter
	line, fw := "", w/adventure.MaxLevels
	for i := range p.Levels {
		style := st.muted
		if i == d.Floor {
			style = st.gold
		}
		line += st.pick(i == d.Floor, arrow(i == d.Floor)+style.Render(padCell(fmt.Sprintf(i18n.T("Ebene %d"), i+1), fw-1)), fw, DigFloorTab, i)
	}
	out = append(out, line, "")
	cw := (w - 1) / 2
	cells := make([]string, 0, adventure.DigTools)
	for i := range int(adventure.DigTools) {
		t := adventure.DigTool(i)
		gl, fg, bg, bold := '?', hurtFg, cFloorBg, true
		if c, ok := digIcons[t]; ok {
			if t == adventure.DigDown && last {
				c = cellar.Altar
			}
			gl, fg, bg, bold = cryptCell(c)
		}
		var ic cellWriter
		ic.put(gl, fg, bg, bold)
		ic.put(' ', fg, bg, bold)
		style := st.text
		if t == d.Tool {
			style = st.gold
		}
		cells = append(cells, st.pick(t == d.Tool, arrow(t == d.Tool)+ic.String()+" "+style.Render(ansi.Truncate(digToolName(t, last), cw-4, "…")), cw, DigToolTab, i))
	}
	half := (len(cells) + 1) / 2
	for i := range half {
		out = append(out, cells[i]+" "+cells[i+half])
	}
	out = append(out, "")
	row := func(name, val string) {
		out = append(out, st.muted.Render(padCell(name, 10))+st.text.Render(ansi.Truncate(val, w-10, "…")))
	}
	pen := i18n.T("Stift oben")
	if d.Pen {
		pen = i18n.T("Stift unten, Gehen baut")
	}
	if d.Tool > adventure.DigWall {
		row(i18n.T("Pinsel"), i18n.T("ein Feld"))
	} else {
		row(i18n.T("Pinsel"), fmt.Sprintf(i18n.T("Größe %d"), d.DigSize())+" · "+pen)
	}
	who := dwellerName(e, d.Foe)
	if d.Two && d.Foe != "" {
		who = "2× " + who
	}
	row(i18n.T("Gegner"), who)
	row(i18n.T("Herr"), dwellerName(e, e.DigLord()))
	row(i18n.T("Bewohner"), fmt.Sprintf(i18n.T("%d von höchstens %d"), len(l.Foes), adventure.MaxFoes))
	here := digHere(e, last)
	row(i18n.T("Hier"), here)
	check := digCheck(e, w, max(2, h/4), st)
	room := h - len(out) - len(check) - 1
	out = append(out, digPortrait(e, w, room-1, last, st)...)
	for len(out) < h-len(check) {
		out = append(out, "")
	}
	return append(out[:max(0, h-len(check))], check...)
}

// digHere: was an der Stelle ist.
func digHere(e *adventure.Editor, last bool) string {
	d, l := e.Dig, e.DigLevel()
	if i := l.FoeAt(d.X, d.Y); i >= 0 {
		if f := l.Foes[i]; f.N > 1 {
			return fmt.Sprintf("%d× %s", f.N, dwellerName(e, f.Kind))
		} else if f.Kind != "" {
			return dwellerName(e, f.Kind)
		}
		return i18n.T("Gegner nach Wahl des Spiels")
	}
	t := l.At(d.X, d.Y)
	for k, x := range digIcons {
		if x == t {
			return digToolName(k, last)
		}
	}
	return ""
}

// digPortrait: Bild und Werte dessen, worum es gerade geht: der Bewohner an
// der Stelle, der Herr auf seinem Platz, sonst der gewählte Gegner.
func digPortrait(e *adventure.Editor, w, room int, last bool, st sty) []string {
	d, l := e.Dig, e.DigLevel()
	ref, lord := d.Foe, false
	if i := l.FoeAt(d.X, d.Y); i >= 0 {
		ref = l.Foes[i].Kind
	} else if last && (l.At(d.X, d.Y) == cellar.Down || d.Tool == adventure.DigDown) {
		ref, lord = e.DigLord(), true
	}
	if ref == "" {
		s := i18n.T("Das Spiel stellt hier einen Gegner auf, der zur Stufe des Helden passt.")
		if lord {
			s = i18n.T("Hier wartet der Herr, den das Spiel für diesen Ort bestimmt.")
		}
		return clip(append([]string{""}, wrapStyled(st.muted, s, w)...), room)
	}
	x, _ := e.A.Foe(ref)
	text := []string{st.gold.Render(ansi.Truncate(dwellerName(e, ref), w, "…"))}
	text = append(text, wrapStyled(st.text, fmt.Sprintf(i18n.T("Stufe %d · Leben %d · Rüstung %d · Schaden %s"), x.Level, x.HP, x.AC, diceText(x.Dmg)), w)...)
	if lord && !x.Boss {
		text = append(text, wrapStyled(st.muted, i18n.T("Als Herr der Gruft ist er stärker als sonst."), w)...)
	}
	if lord && !e.DigFinal() && e.A.Story == nil {
		text = append(text, wrapStyled(st.danger, i18n.T("Wirkt nur mit einer eigenen Geschichte. Die Geschichten des Spiels brauchen ihre Herren."), w)...)
	}
	pic := e.A.Figure(ref)
	art := Art{ID: pic}.large(w, room-len(text)-1, st.base, func() []string {
		if w < SpriteCols || room-len(text)-1 < SpriteRows {
			return nil
		}
		return spriteLines(pic, st.base)
	})
	return clip(append(append([]string{""}, art...), text...), room)
}

func clip(l []string, n int) []string { return l[:min(len(l), max(0, n))] }

// digCheck: Mängel dieser Gruft, die der offenen Ebene zuerst.
func digCheck(e *adventure.Editor, w, room int, st sty) []string {
	at := e.W.PlaceAt(e.Dig.At.X, e.Dig.At.Y)
	out := []string{st.accent.Render(i18n.T("Prüfung"))}
	var rest []string
	for _, f := range e.Found {
		if f.Floor == 0 || f.Place != at {
			continue
		}
		style := st.text
		if f.Stops {
			style = st.danger
		}
		s := i18n.T("! Etwas ist eingemauert und nicht zu erreichen.")
		if f.Kind == adventure.NoWay {
			s = i18n.T("! Kein Weg führt von Treppe zu Treppe.")
		}
		if f.Floor == e.Dig.Floor+1 {
			out = append(out, wrapStyled(style, s, w)...)
		} else {
			rest = append(rest, style.Render(ansi.Truncate(fmt.Sprintf(i18n.T("! Ebene %d hat einen Mangel."), f.Floor), w, "…")))
		}
	}
	out = append(out, rest...)
	if len(out) == 1 {
		out = append(out, wrapStyled(st.ok, i18n.T("Alles gut: Jede Ebene ist zu schaffen."), w)...)
	}
	return clip(out, room+1)
}
