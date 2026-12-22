package adventure

import (
	"slices"
	"strings"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Geschichten-Editor: links die Schritte, das Finale und die Enden, rechts
// die Angaben zur gewählten Zeile.

// PlotID: Angabe einer Zeile.
type PlotID int

const (
	PlotTitle PlotID = iota
	PlotText
	PlotTalk
	PlotPic
	PlotGoal
	PlotPlace
	PlotEnemy
	PlotCount
	PlotBoss
	PlotOption // Text einer Antwort
	PlotSkip   // so viele Schritte überspringt sie
	PlotEnd    // dieses Ende legt sie fest
	PlotGift   // eigener Gegenstand als Dank
)

// PlotField: eine Angabe, Opt ist die Antwort (0 …).
type PlotField struct {
	ID  PlotID
	Opt int
}

// Typed: wird getippt (sonst mit ←→ gewählt).
func (f PlotField) Typed() bool {
	switch f.ID {
	case PlotTitle, PlotText, PlotTalk, PlotOption:
		return true
	}
	return false
}

// Plot: Stand des Geschichten-Editors.
type Plot struct {
	Row   int
	Field int
	Right bool // Auswahl rechts
}

// Words: Vorgaben für neue Schritte, das Finale, Enden, Antworten und alles,
// was neu in die Werkstatt kommt.
type Words struct{ Step, Final, Ending, Option, Beast, Relic string }

// Clone: unabhängige Kopie.
func (s *Story) Clone() *Story {
	if s == nil {
		return nil
	}
	c := *s
	c.Steps, c.Endings = slices.Clone(s.Steps), slices.Clone(s.Endings)
	for i := range c.Steps {
		c.Steps[i].Options = slices.Clone(c.Steps[i].Options)
	}
	return &c
}

func (e *Editor) openPlot() {
	if e.A.Story == nil {
		w := e.Words
		e.change(func() { e.A.Story = NewStory(e.W, w.Step, w.Final, w.Ending) })
	}
	e.Plot = &Plot{}
}

// PlotRows: Zeilen: Schritte, Finale, Enden.
func (e *Editor) PlotRows() int { return len(e.A.Story.Steps) + 1 + len(e.A.Story.Endings) }

// PlotRow: was in Zeile i steht (genau eins ist gesetzt).
func (e *Editor) PlotRow(i int) (*Step, *Final, *Ending) {
	s := e.A.Story
	switch n := len(s.Steps); {
	case i < n:
		return &s.Steps[i], nil, nil
	case i == n:
		return nil, &s.Final, nil
	default:
		return nil, nil, &s.Endings[min(i-n-1, len(s.Endings)-1)]
	}
}

// PlotFields: Angaben der gewählten Zeile.
func (e *Editor) PlotFields() []PlotField {
	p, f, _ := e.PlotRow(e.Plot.Row)
	switch {
	case f != nil:
		return []PlotField{{ID: PlotTitle}, {ID: PlotText}, {ID: PlotTalk}, {ID: PlotPic}, {ID: PlotPlace}, {ID: PlotBoss}}
	case p == nil:
		return []PlotField{{ID: PlotTitle}, {ID: PlotText}}
	}
	out := []PlotField{{ID: PlotTitle}, {ID: PlotText}, {ID: PlotTalk}, {ID: PlotPic}, {ID: PlotGoal}}
	switch p.Goal {
	case GoalHunt:
		out = append(out, PlotField{ID: PlotEnemy}, PlotField{ID: PlotCount})
	case GoalDeliver:
		out = append(out, PlotField{ID: PlotPlace}, PlotField{ID: PlotCount})
	case GoalChoose:
		for i := range p.Options {
			out = append(out, PlotField{PlotOption, i}, PlotField{PlotSkip, i}, PlotField{PlotEnd, i})
		}
	default:
		out = append(out, PlotField{ID: PlotPlace})
	}
	if len(e.A.Relics) > 0 {
		out = append(out, PlotField{ID: PlotGift})
	}
	return out
}

func (e *Editor) clampPlot() {
	if e.Plot == nil {
		return
	}
	if e.A.Story == nil {
		e.Plot = nil
		return
	}
	e.Plot.Row = min(max(e.Plot.Row, 0), e.PlotRows()-1)
	e.Plot.Field = min(max(e.Plot.Field, 0), len(e.PlotFields())-1)
}

// PlotPick wählt eine Zeile links bzw. eine Angabe rechts.
func (e *Editor) PlotPick(right bool, i int) {
	if right {
		e.Plot.Right, e.Plot.Field = true, i
	} else {
		e.Plot.Right, e.Plot.Row, e.Plot.Field = false, i, 0
	}
	e.clampPlot()
}

func (e *Editor) field() PlotField { return e.PlotFields()[e.Plot.Field] }

// plotString: Textstelle der gewählten Angabe.
func (e *Editor) plotString() *string {
	p, f, end := e.PlotRow(e.Plot.Row)
	fd := e.field()
	switch {
	case p != nil:
		return map[PlotID]*string{PlotTitle: &p.Title, PlotText: &p.Text, PlotTalk: &p.Talk, PlotOption: optText(p, fd.Opt)}[fd.ID]
	case f != nil:
		return map[PlotID]*string{PlotTitle: &f.Title, PlotText: &f.Text, PlotTalk: &f.Talk}[fd.ID]
	}
	return map[PlotID]*string{PlotTitle: &end.Title, PlotText: &end.Text}[fd.ID]
}

func optText(p *Step, i int) *string {
	if i < len(p.Options) {
		return &p.Options[i].Text
	}
	return nil
}

func (e *Editor) plotLimit() int {
	if e.Plot != nil && e.field().ID == PlotTitle {
		return MaxTitle
	}
	return MaxText
}

func (e *Editor) setPlot(text string) {
	if p := e.plotString(); p != nil && *p != text {
		e.change(func() { *e.plotString() = text })
	}
}

// places: Orte, die zum Ziel passen, nach Namen.
func (e *Editor) places(ok func(world.PlaceKind) bool) []world.Point {
	var ps []world.Place
	for _, p := range e.W.Places {
		if ok(p.Kind) {
			ps = append(ps, p)
		}
	}
	slices.SortStableFunc(ps, func(a, b world.Place) int { return strings.Compare(a.Name, b.Name) })
	out := make([]world.Point, len(ps))
	for i, p := range ps {
		out[i] = world.Point{X: p.X, Y: p.Y}
	}
	return out
}

func turn[T comparable](list []T, cur T, d int) T {
	if len(list) == 0 {
		return cur
	}
	i := slices.Index(list, cur)
	if i < 0 {
		return list[0]
	}
	return list[((i+d)%len(list)+len(list))%len(list)]
}

func ids(list []content.Enemy) []string {
	out := make([]string, len(list))
	for i, x := range list {
		out[i] = x.ID
	}
	return out
}

// plotTurn: ←→ ändert die gewählte Angabe.
func (e *Editor) plotTurn(d int) {
	fd := e.field()
	if fd.Typed() {
		return
	}
	e.change(func() {
		p, f, _ := e.PlotRow(e.Plot.Row)
		pics := append([]string{""}, Pics()...)
		if f != nil {
			switch fd.ID {
			case PlotPic:
				f.Pic = turn(pics, f.Pic, d)
			case PlotPlace:
				f.At = turn(e.places(func(k world.PlaceKind) bool { return k == world.Tower }), f.At, d)
			case PlotBoss:
				f.Boss = turn(e.A.Bosses(), f.Boss, d)
			}
			return
		}
		switch fd.ID {
		case PlotPic:
			p.Pic = turn(pics, p.Pic, d)
		case PlotGoal:
			e.setGoal(p, turn(Goals, p.Goal, d))
		case PlotPlace:
			p.At = turn(e.places(p.Goal.Suits), p.At, d)
		case PlotEnemy:
			p.Enemy = turn(e.A.Prey(), p.Enemy, d)
		case PlotGift:
			gifts := []string{""}
			for _, r := range e.A.Relics {
				gifts = append(gifts, r.Ref)
			}
			p.Gift = turn(gifts, p.Gift, d)
		case PlotCount:
			if p.Goal == GoalDeliver {
				p.N = min(max(p.N+5*d, 5), MaxSalt)
			} else {
				p.N = min(max(p.N+d, 1), MaxHunt)
			}
		case PlotSkip:
			left := len(e.A.Story.Steps) - e.Plot.Row - 1
			p.Options[fd.Opt].Skip = min(max(p.Options[fd.Opt].Skip+d, 0), left)
		case PlotEnd:
			n := len(e.A.Story.Endings) + 1
			p.Options[fd.Opt].End = ((p.Options[fd.Opt].End+d)%n + n) % n
		}
	})
	e.clampPlot()
}

// setGoal: neues Ziel mit passenden Vorgaben.
func (e *Editor) setGoal(p *Step, g Goal) {
	p.Goal = g
	switch g {
	case GoalHunt:
		if list := e.A.Prey(); !slices.Contains(list, p.Enemy) {
			p.Enemy = list[0]
		}
		p.N = min(max(p.N, 3), MaxHunt)
	case GoalDeliver:
		p.N = 30
	case GoalChoose:
		for len(p.Options) < 2 {
			p.Options = append(p.Options, Option{Text: e.Words.Option})
		}
	}
	if i := e.W.PlaceAt(p.At.X, p.At.Y); g != GoalHunt && g != GoalChoose && (i < 0 || !g.Suits(e.W.Places[i].Kind)) {
		if l := e.places(g.Suits); len(l) > 0 {
			p.At = l[0]
		}
	}
}

func (e *Editor) plotKey(key string) bool {
	pl, s := e.Plot, e.A.Story
	n := len(s.Steps)
	switch key {
	case "esc", "s":
		if pl.Right && key == "esc" {
			pl.Right = false
			return true
		}
		e.Plot = nil
	case "tab", "shift+tab":
		pl.Right = !pl.Right
	case "up", "k", "down", "j":
		d := 1
		if key == "up" || key == "k" {
			d = -1
		}
		if pl.Right {
			pl.Field += d
		} else {
			pl.Row, pl.Field = pl.Row+d, 0
		}
		e.clampPlot()
	case "left", "h", "right", "l":
		d := 1
		if key == "left" || key == "h" {
			d = -1
		}
		if !pl.Right {
			pl.Right = d > 0
			return true
		}
		e.plotTurn(d)
	case "enter", "space":
		switch {
		case !pl.Right:
			pl.Right = true
		case e.field().Typed():
			e.open(FieldPlot, *e.plotString())
		default:
			e.plotTurn(1)
		}
	case "n":
		if n >= MaxSteps {
			return true
		}
		at := min(pl.Row+1, n)
		e.change(func() {
			s.Steps = slices.Insert(s.Steps, at, Step{Title: e.Words.Step, Goal: GoalVisit, At: nearHome(e.W)})
		})
		pl.Row, pl.Field, pl.Right = at, 0, true
	case "i":
		e.open(FieldIdea, "")
	case "e":
		if len(s.Endings) >= MaxEndings {
			return true
		}
		e.change(func() { s.Endings = append(s.Endings, Ending{Title: e.Words.Ending}) })
		pl.Row, pl.Field, pl.Right = e.PlotRows()-1, 0, true
	case "a":
		if p, _, _ := e.PlotRow(pl.Row); p != nil && p.Goal == GoalChoose && len(p.Options) < MaxOptions {
			e.change(func() { p.Options = append(p.Options, Option{Text: e.Words.Option}) })
		}
	case "x":
		e.plotDrop()
	case "J", "shift+down", "K", "shift+up":
		to := pl.Row + 1
		if key == "K" || key == "shift+up" {
			to = pl.Row - 1
		}
		if pl.Row < n && to >= 0 && to < n {
			e.change(func() { s.Steps[pl.Row], s.Steps[to] = s.Steps[to], s.Steps[pl.Row] })
			pl.Row = to
		}
	case "z", "ctrl+z", "y", "ctrl+y":
		e.Plot = nil
		e.Key(key)
		if e.A.Story != nil {
			e.Plot = pl
			e.clampPlot()
		}
	default:
		return false
	}
	return true
}

// plotDrop entfernt die gewählte Antwort, sonst den Schritt oder das Ende.
func (e *Editor) plotDrop() {
	pl, s := e.Plot, e.A.Story
	n := len(s.Steps)
	fd := e.field()
	if p, _, _ := e.PlotRow(pl.Row); pl.Right && p != nil && (fd.ID == PlotOption || fd.ID == PlotSkip || fd.ID == PlotEnd) {
		if len(p.Options) > 1 {
			e.change(func() { p.Options = slices.Delete(p.Options, fd.Opt, fd.Opt+1) })
			e.clampPlot()
		}
		return
	}
	switch {
	case pl.Row < n:
		e.change(func() { s.Steps = slices.Delete(s.Steps, pl.Row, pl.Row+1) })
	case pl.Row > n && len(s.Endings) > 1:
		k := pl.Row - n - 1
		e.change(func() {
			s.Endings = slices.Delete(s.Endings, k, k+1)
			for i := range s.Steps { // Antworten zeigen auf Nummern
				for j := range s.Steps[i].Options {
					switch o := &s.Steps[i].Options[j]; {
					case o.End == k+1:
						o.End = 0
					case o.End > k+1:
						o.End--
					}
				}
			}
		})
	}
	pl.Right = false
	e.clampPlot()
}
