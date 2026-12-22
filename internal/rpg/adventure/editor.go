package adventure

import (
	"context"
	"slices"

	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Tool: Werkzeug im Welt-Editor. Zuerst alle Geländearten, dann die Orte.
type Tool int

const (
	ToolPlace Tool = Tool(world.NumBiomes) // erste Art von Ort
	ToolStart Tool = ToolPlace + 5         // Start des Helden
	ToolCount      = int(ToolStart) + 1    // Zahl der Werkzeuge
	maxUndo        = 60                    // Schritte zurück
	maxZoom        = 4                     // Felder je Zeichen
	bigStep        = 10                    // Schritt mit Umschalt
)

// Field: Textfeld, das gerade offen ist.
type Field int

const (
	NoField Field = iota
	FieldPlace
	FieldTitle
	FieldAuthor
	FieldNote
	FieldPlot // Feld der Geschichte (plot.go)
	FieldShop // Feld der Werkstatt (cast.go)
	FieldIdea // Einfall für einen Entwurf (draft.go)
)

// Brushes: Radien des Pinsels in Feldern.
var Brushes = []int{0, 1, 2, 4, 8}

type snap struct {
	patch  []byte
	places []world.Place
	start  world.Point
	story  *Story
	cast   Cast
}

// Editor: Welt-Editor ohne Oberfläche. X, Y ist die Stelle auf der Karte.
type Editor struct {
	A     Adventure
	W     *world.World
	X, Y  int
	Zoom  int // Felder je Zeichen
	Tool  Tool
	Brush int  // Index in Brushes
	Pen   bool // Stift unten: Gehen malt
	Field Field
	Text  string // Inhalt des offenen Textfelds
	Found []Finding
	Dirty bool
	Plot  *Plot // Geschichte offen
	Shop  *Shop // Werkstatt offen
	Dig   *Dig  // Gruft-Baukasten offen
	Words Words // Vorgaben für neue Zeilen der Geschichte
	Muse  Muse  // Mitautor, setzt die Oberfläche

	undo, redo []snap
	jump       int
}

// NewEditor: Editor für ein Abenteuer.
func NewEditor(a *Adventure) (*Editor, error) {
	w, err := a.Land.World()
	if err != nil {
		return nil, err
	}
	e := &Editor{A: *a, Words: Words{"Neuer Schritt", "Finale", "Ende", "Neue Antwort", "Neue Figur", "Neuer Gegenstand"}, W: w, X: w.Start.X, Y: w.Start.Y, Zoom: 1, Tool: Tool(world.Plain), Brush: 1}
	e.A.Story, e.A.Cast = a.Story.Clone(), a.Cast.Clone()
	e.check()
	return e, nil
}

// Result: Abenteuer im jetzigen Stand.
func (e *Editor) Result() *Adventure {
	a := e.A
	a.Story, a.Cast = a.Story.Clone(), a.Cast.Clone()
	a.Land = FromWorld(a.Land.Seed, e.W)
	return &a
}

// Playable: nichts hindert am Spielen.
func (e *Editor) Playable() bool {
	return !slices.ContainsFunc(e.Found, func(f Finding) bool { return f.Stops })
}

func (e *Editor) check() {
	e.Found, _ = CheckWorld(context.Background(), e.W, e.A.Story, e.A.Cast)
	e.jump = 0
}

func (e *Editor) snap() snap {
	return snap{e.W.Patch(), slices.Clone(e.W.Places), e.W.Start, e.A.Story.Clone(), e.A.Cast.Clone()}
}

func (e *Editor) load(s snap) {
	_ = e.W.SetPatch(s.patch) // eigene Daten
	e.W.Places, e.W.Start = slices.Clone(s.places), s.start
	e.A.Story, e.A.Cast = s.story.Clone(), s.cast.Clone()
	e.clampPlot()
	e.clampShop()
	e.clampDig()
	e.Dirty = true
	e.check()
}

// change führt eine Änderung aus und merkt den Stand davor.
func (e *Editor) change(fn func()) {
	e.undo = append(e.undo, e.snap())
	if len(e.undo) > maxUndo {
		e.undo = e.undo[1:]
	}
	e.redo = nil
	fn()
	e.Dirty = true
	e.check()
}

// Undos und Redos: Zahl der Schritte.
func (e *Editor) Undos() int { return len(e.undo) }

// Redos: Zahl der Schritte vor.
func (e *Editor) Redos() int { return len(e.redo) }

// Goto setzt die Stelle auf der Karte.
func (e *Editor) Goto(x, y int) {
	e.X, e.Y = min(max(x, 0), e.W.W-1), min(max(y, 0), e.W.H-1)
}

// Apply benutzt das Werkzeug an der Stelle.
func (e *Editor) Apply() {
	switch {
	case e.Tool < ToolPlace:
		b := world.Biome(e.Tool)
		if !e.brushChanges(b) {
			return
		}
		e.change(func() { e.dab(func(x, y int) { e.W.Draw(x, y, b) }) })
	case e.Tool == ToolStart:
		if e.W.Start == (world.Point{X: e.X, Y: e.Y}) {
			return
		}
		e.change(func() { e.W.Start = world.Point{X: e.X, Y: e.Y} })
	default:
		kind := world.Kinds[e.Tool-ToolPlace]
		i := e.W.PlaceAt(e.X, e.Y)
		switch {
		case i >= 0 && e.W.Places[i].Kind == kind:
			e.open(FieldPlace, e.W.Places[i].Name)
		case i >= 0:
			e.change(func() { e.W.Places[i].Kind = kind })
		case len(e.W.Places) < MaxPlaces:
			e.change(func() {
				e.W.Places = append(e.W.Places, world.Place{Name: e.W.FreeName(kind), Kind: kind, X: e.X, Y: e.Y})
			})
		}
	}
}

// dab: alle Felder unter dem Pinsel. Felder sind doppelt so hoch wie breit.
func (e *Editor) dab(fn func(x, y int)) {
	r := Brushes[e.Brush]
	for dy := -r; dy <= r; dy++ {
		for dx := -2 * r; dx <= 2*r; dx++ {
			if dx*dx+4*dy*dy <= 4*r*r+r && e.W.In(e.X+dx, e.Y+dy) {
				fn(e.X+dx, e.Y+dy)
			}
		}
	}
}

func (e *Editor) brushChanges(b world.Biome) bool {
	diff := false
	e.dab(func(x, y int) { diff = diff || e.W.At(x, y).Biome != b })
	return diff
}

// Under: liegt das Feld unter dem Pinsel?
func (e *Editor) Under(x, y int) bool {
	if e.Tool >= ToolPlace {
		return x == e.X && y == e.Y
	}
	r, dx, dy := Brushes[e.Brush], x-e.X, y-e.Y
	return dy >= -r && dy <= r && dx*dx+4*dy*dy <= 4*r*r+r
}

// fill füllt die zusammenhängende Fläche gleichen Geländes, all die ganze Welt.
func (e *Editor) fill(all bool) {
	if e.Tool >= ToolPlace {
		return
	}
	to, from := world.Biome(e.Tool), e.W.At(e.X, e.Y).Biome
	if !all && to == from {
		return
	}
	e.change(func() {
		if all {
			for y := range e.W.H {
				for x := range e.W.W {
					e.W.Draw(x, y, to)
				}
			}
			return
		}
		queue := []world.Point{{X: e.X, Y: e.Y}}
		e.W.Draw(e.X, e.Y, to)
		for len(queue) > 0 {
			p := queue[len(queue)-1]
			queue = queue[:len(queue)-1]
			for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				x, y := p.X+d[0], p.Y+d[1]
				if e.W.In(x, y) && e.W.At(x, y).Biome == from {
					e.W.Draw(x, y, to)
					queue = append(queue, world.Point{X: x, Y: y})
				}
			}
		}
	})
}

func (e *Editor) open(f Field, text string) { e.Field, e.Text = f, text }

// Limit: so viele Zeichen fasst das offene Textfeld.
func (e *Editor) Limit() int {
	switch e.Field {
	case FieldTitle:
		return MaxTitle
	case FieldNote:
		return MaxNote
	case FieldPlot:
		return e.plotLimit()
	case FieldShop:
		return e.shopLimit()
	case FieldIdea:
		return MaxIdea
	}
	return MaxName
}

// Type hängt Text an das offene Feld.
func (e *Editor) Type(s string) {
	if e.Field == NoField {
		return
	}
	tail := ""
	if len(s) > 0 && s[len(s)-1] == ' ' { // Line kürzt Leerzeichen am Ende, beim Tippen zählen sie
		tail = " "
	}
	if t := Line(e.Text+s, e.Limit()) + tail; len([]rune(t)) <= e.Limit() {
		e.Text = t
	}
}

func (e *Editor) fieldKey(key string) {
	switch key {
	case "esc":
		e.open(NoField, "")
	case "backspace":
		if r := []rune(e.Text); len(r) > 0 {
			e.Text = string(r[:len(r)-1])
		}
	case "ctrl+u":
		e.Text = ""
	case "enter":
		text := Line(e.Text, e.Limit())
		switch e.Field {
		case FieldPlace:
			if i := e.W.PlaceAt(e.X, e.Y); i >= 0 && text != "" && text != e.W.Places[i].Name {
				e.change(func() { e.W.Places[i].Name = text })
			}
		case FieldTitle:
			if text != "" {
				e.A.Title, e.Dirty = text, true
			}
		case FieldAuthor:
			e.A.Author, e.Dirty = text, true
		case FieldNote:
			e.A.Note, e.Dirty = text, true
		case FieldPlot:
			e.setPlot(text)
		case FieldShop:
			e.setShop(text)
		}
		e.open(NoField, "")
	}
}

// Key: Taste im Editor. Unbekannte Tasten geben false zurück.
func (e *Editor) Key(key string) bool {
	if e.Field != NoField {
		e.fieldKey(key)
		return true
	}
	if e.Plot != nil {
		return e.plotKey(key)
	}
	if e.Shop != nil {
		return e.shopKey(key)
	}
	if e.Dig != nil {
		return e.digKey(key)
	}
	move := func(dx, dy int) bool {
		x, y := e.X, e.Y
		e.Goto(e.X+dx, e.Y+dy)
		if e.Pen && e.Tool < ToolPlace && (x != e.X || y != e.Y) {
			e.Apply()
		}
		return true
	}
	z := e.Zoom
	switch key {
	case "left", "h":
		return move(-z, 0)
	case "right", "l":
		return move(z, 0)
	case "up", "k":
		return move(0, -z)
	case "down", "j":
		return move(0, z)
	case "shift+left", "H":
		return move(-2*bigStep*z, 0)
	case "shift+right", "L":
		return move(2*bigStep*z, 0)
	case "shift+up", "K":
		return move(0, -bigStep*z)
	case "shift+down", "J":
		return move(0, bigStep*z)
	case "space", " ":
		e.Apply()
	case "tab":
		e.Tool = Tool((int(e.Tool) + 1) % ToolCount)
	case "shift+tab":
		e.Tool = Tool((int(e.Tool) + ToolCount - 1) % ToolCount)
	case "p":
		e.Pen = !e.Pen
		if e.Pen && e.Tool < ToolPlace {
			e.Apply()
		}
	case "b":
		e.Brush = (e.Brush + 1) % len(Brushes)
	case "f":
		e.fill(false)
	case "g":
		e.fill(true)
	case "e":
		if i := e.W.PlaceAt(e.X, e.Y); i >= 0 {
			e.Tool = ToolPlace + Tool(slices.Index(world.Kinds, e.W.Places[i].Kind))
		} else {
			e.Tool = Tool(e.W.At(e.X, e.Y).Biome)
		}
	case "r":
		if i := e.W.PlaceAt(e.X, e.Y); i >= 0 {
			e.open(FieldPlace, e.W.Places[i].Name)
		}
	case "x":
		if i := e.W.PlaceAt(e.X, e.Y); i >= 0 {
			e.change(func() { e.W.Places = slices.Delete(e.W.Places, i, i+1) })
		}
	case "z", "ctrl+z":
		if n := len(e.undo); n > 0 {
			e.redo = append(e.redo, e.snap())
			s := e.undo[n-1]
			e.undo = e.undo[:n-1]
			e.load(s)
		}
	case "y", "ctrl+y":
		if n := len(e.redo); n > 0 {
			e.undo = append(e.undo, e.snap())
			s := e.redo[n-1]
			e.redo = e.redo[:n-1]
			e.load(s)
		}
	case "+":
		e.Zoom = max(1, e.Zoom/2)
	case "-":
		e.Zoom = min(maxZoom, e.Zoom*2)
	case "c": // zum nächsten Ort mit Mangel
		for range e.Found {
			f := e.Found[e.jump%len(e.Found)]
			e.jump++
			if f.Kind == NoStart {
				e.Goto(e.W.Start.X, e.W.Start.Y)
				return true
			}
			if f.Place >= 0 {
				e.Goto(e.W.Places[f.Place].X, e.W.Places[f.Place].Y)
				return true
			}
		}
	case "s":
		e.openPlot()
	case "w":
		e.Shop = &Shop{}
	case "u":
		e.openDig()
	case "d": // Schwierigkeit: keine Angabe, dann 1 bis 3
		e.A.Hard, e.Dirty = (e.A.Hard+1)%4, true
	case "t":
		e.open(FieldTitle, e.A.Title)
	case "v":
		e.open(FieldAuthor, e.A.Author)
	case "n":
		e.open(FieldNote, e.A.Note)
	default:
		return false
	}
	return true
}
