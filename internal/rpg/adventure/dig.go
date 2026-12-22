package adventure

import (
	"fmt"
	"math/rand/v2"
	"slices"

	"github.com/db9979/sshtermy/internal/rpg/cellar"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Gruft-Baukasten: Ruinen und Türme von Hand ausbauen, Ebene für Ebene. Was
// in Truhen liegt und was ein Schrein gibt, bestimmt weiter das Spiel.

// Grenzen des Baukastens.
const (
	MaxPlans  = 20
	MaxLevels = 4
	MaxFoes   = 8 // Gegner je Ebene
	MaxGroup  = 2 // so viele auf einmal
)

// Plan: eine gebaute Gruft.
type Plan struct {
	At     world.Point    `json:"at"`
	Lord   string         `json:"lord,omitempty"` // Herr ganz unten, leer: wie sonst
	Levels []cellar.Level `json:"levels"`
}

// Clone: unabhängige Kopie.
func (p Plan) Clone() Plan {
	p.Levels = slices.Clone(p.Levels)
	for i := range p.Levels {
		p.Levels[i] = p.Levels[i].Clone()
	}
	return p
}

// Ready: auf jeder Ebene führt ein Weg von der einen Treppe zur anderen.
func (p Plan) Ready() bool {
	return len(p.Levels) > 0 && !slices.ContainsFunc(p.Levels, func(l cellar.Level) bool { return !passable(l) })
}

func passable(l cellar.Level) bool {
	to, ok := l.Find(cellar.Down)
	r := l.Reach()
	return ok && r != nil && r[to.Y*cellar.W+to.X]
}

// digOnce: gibt es in einer Gruft nur einmal, sonst trüge jede Ebene so viel
// Lohn wie sonst eine ganze Gegend.
var digOnce = []cellar.Tile{cellar.Shrine, cellar.Riddle, cellar.Forge}

func (p *Plan) count(t cellar.Tile) (n int) {
	for _, l := range p.Levels {
		if _, ok := l.Find(t); ok {
			n++
		}
	}
	return n
}

// single nimmt Einmaliges der Ebene floor von allen anderen (keep) oder das
// schon Vorhandene von dieser.
func (p *Plan) single(floor int, keep bool) {
	for _, t := range digOnce {
		at, ok := p.Levels[floor].Find(t)
		if !ok || p.count(t) < 2 {
			continue
		}
		if !keep {
			p.Levels[floor].Set(at.X, at.Y, cellar.Floor)
			continue
		}
		for i := range p.Levels {
			if q, ok := p.Levels[i].Find(t); ok && i != floor {
				p.Levels[i].Set(q.X, q.Y, cellar.Floor)
			}
		}
	}
}

func (p *Plan) clean(foes, lords []string) bool {
	if len(p.Levels) == 0 || len(p.Levels) > MaxLevels {
		return false
	}
	for _, t := range digOnce {
		if n := p.count(t); n > 1 {
			return false
		}
	}
	if !slices.Contains(lords, p.Lord) {
		p.Lord = ""
	}
	for i := range p.Levels {
		l := &p.Levels[i]
		if !l.Valid() || len(l.Foes) > MaxFoes {
			return false
		}
		seen := map[world.Point]bool{}
		l.Foes = slices.DeleteFunc(l.Foes, func(f cellar.Foe) bool {
			at := world.Point{X: f.X, Y: f.Y}
			t := l.At(f.X, f.Y)
			drop := seen[at] || t != cellar.Floor && t != cellar.Bones
			seen[at] = true
			return drop
		})
		for k := range l.Foes {
			f := &l.Foes[k]
			if !slices.Contains(foes, f.Kind) {
				f.Kind = ""
			}
			if f.N = min(max(f.N, 0), MaxGroup); f.Kind == "" || f.N == 1 {
				f.N = 0
			}
		}
	}
	return true
}

// Dwellers: wer in einer gebauten Gruft stehen kann, leer: das Spiel wählt.
func (c Cast) Dwellers() []string {
	out := []string{""}
	for _, b := range c.Beasts {
		if !b.Final {
			out = append(out, b.Ref)
		}
	}
	for _, id := range Likes() {
		if e, _ := content.Get().Enemy(id); !e.Boss {
			out = append(out, id)
		}
	}
	return out
}

// Lords: wer eine Gruft hüten kann, leer: wie sonst.
func (c Cast) Lords() []string {
	out := []string{""}
	for _, b := range c.Beasts {
		if !b.Final {
			out = append(out, b.Ref)
		}
	}
	for _, id := range Likes() {
		if e, _ := content.Get().Enemy(id); e.Boss && !e.Final {
			out = append(out, id)
		}
	}
	return out
}

// housed: hat die Figur ihren Platz in einer gebauten Gruft?
func (c Cast) housed(ref string) bool {
	return slices.ContainsFunc(c.Plans, func(p Plan) bool {
		return p.Lord == ref || slices.ContainsFunc(p.Levels, func(l cellar.Level) bool {
			return slices.ContainsFunc(l.Foes, func(f cellar.Foe) bool { return f.Kind == ref })
		})
	})
}

// names: Kennungen, unter denen eigene Figuren im Spielstand stehen.
func (c Cast) names(list []string) []string {
	for _, b := range c.Beasts {
		if !b.Final {
			list = append(list, b.Enemy().ID)
		}
	}
	return list
}

func (c *Cast) cleanPlans() error {
	if len(c.Plans) > MaxPlans {
		return ErrFile
	}
	foes, lords, seen := c.names(c.Dwellers()), c.names(c.Lords()), map[world.Point]bool{}
	for i := range c.Plans {
		p := &c.Plans[i]
		if seen[p.At] || !p.clean(foes, lords) {
			return ErrFile
		}
		seen[p.At] = true
	}
	return nil
}

// Settle setzt in die gebauten Grüfte die Kennungen eigener Figuren ein.
func (c Cast) Settle() Cast {
	c = c.Clone()
	name := func(ref *string) {
		if i := c.beast(*ref); i >= 0 {
			*ref = c.Beasts[i].Enemy().ID
		}
	}
	for i := range c.Plans {
		name(&c.Plans[i].Lord)
		for _, l := range c.Plans[i].Levels {
			for k := range l.Foes {
				name(&l.Foes[k].Kind)
			}
		}
	}
	return c
}

func (c Cast) plan(at world.Point) int {
	return slices.IndexFunc(c.Plans, func(p Plan) bool { return p.At == at })
}

// ---------------------------------------------------------------- Editor

// DigTool: Werkzeug des Baukastens.
type DigTool int

const (
	DigFloor DigTool = iota
	DigWall
	DigUp
	DigDown
	DigChest
	DigShrine
	DigRiddle
	DigForge
	DigBones
	DigFoe
	DigTools
)

var digTiles = [DigTools]cellar.Tile{cellar.Floor, cellar.Wall, cellar.Up, cellar.Down, cellar.Chest, cellar.Shrine, cellar.Riddle, cellar.Forge, cellar.Bones}

// digBrushes: Halbmesser des Pinsels für Boden und Wand.
var digBrushes = []int{0, 1, 2}

// Dig: Stand des Baukastens.
type Dig struct {
	At    world.Point // Ruine oder Turm
	Floor int
	X, Y  int
	Tool  DigTool
	Brush int
	Pen   bool
	Foe   string // Wesen für das Werkzeug „Gegner“
	Two   bool   // gleich zwei davon
	Zoom  int    // −1: alles zu sehen, 0: groß, 1: ganz nah
}

// DigPlan: der Plan, an dem gebaut wird.
func (e *Editor) DigPlan() *Plan {
	if i := e.A.plan(e.Dig.At); i >= 0 {
		return &e.A.Plans[i]
	}
	return nil
}

// DigLevel: die Ebene, an der gebaut wird.
func (e *Editor) DigLevel() *cellar.Level {
	p := e.DigPlan()
	if p == nil {
		return &cellar.Level{}
	}
	return &p.Levels[min(e.Dig.Floor, len(p.Levels)-1)]
}

// Built: ist der Ort i von Hand gebaut?
func (e *Editor) Built(i int) bool {
	p := e.W.Places[i]
	return e.A.plan(world.Point{X: p.X, Y: p.Y}) >= 0
}

// DigFinal: wartet hier der Endgegner der eigenen Geschichte?
func (e *Editor) DigFinal() bool { return e.A.Story != nil && e.A.Story.Final.At == e.Dig.At }

// dug: gibt es den Ort zum Plan noch?
func (e *Editor) dug(p Plan) bool {
	i := e.W.PlaceAt(p.At.X, p.At.Y)
	return i >= 0 && GoalLord.Suits(e.W.Places[i].Kind)
}

func (e *Editor) livePlans() (n int) {
	for _, p := range e.A.Plans {
		if e.dug(p) {
			n++
		}
	}
	return n
}

func roll(floor int) cellar.Level {
	return cellar.Roll(rand.NewPCG(rand.Uint64(), rand.Uint64()), floor)
}

// openDig öffnet die Gruft an der Stelle, sonst die nächstgelegene.
func (e *Editor) openDig() {
	best, bd := -1, 0
	for i, p := range e.W.Places {
		dx, dy := p.X-e.X, 2*(p.Y-e.Y)
		if d := dx*dx + dy*dy; GoalLord.Suits(p.Kind) && (best < 0 || d < bd) {
			best, bd = i, d
		}
	}
	if best < 0 {
		return
	}
	p := e.W.Places[best]
	at := world.Point{X: p.X, Y: p.Y}
	if e.A.plan(at) < 0 {
		if e.livePlans() >= MaxPlans {
			return
		}
		n := 2
		if p.Kind == world.Tower {
			n = 3
		}
		e.change(func() {
			e.A.Plans = slices.DeleteFunc(e.A.Plans, func(p Plan) bool { return !e.dug(p) }) // Orte, die es nicht mehr gibt
			pl := Plan{At: at}
			for f := range n {
				pl.Levels = append(pl.Levels, roll(f))
				pl.single(f, false)
			}
			e.A.Plans = append(e.A.Plans, pl)
		})
	}
	e.Goto(p.X, p.Y)
	e.Dig = &Dig{At: at, X: cellar.W / 2, Y: cellar.H / 2, Brush: 1}
	e.digHome()
}

// digHome setzt die Stelle auf die Treppe der Ebene.
func (e *Editor) digHome() {
	if p, ok := e.DigLevel().Find(cellar.Up); ok {
		e.Dig.X, e.Dig.Y = p.X, p.Y
	}
}

func (e *Editor) clampDig() {
	if e.Dig == nil {
		return
	}
	p := e.DigPlan()
	if p == nil {
		e.Dig = nil
		return
	}
	e.Dig.Floor = min(max(e.Dig.Floor, 0), len(p.Levels)-1)
	if !slices.Contains(e.A.Dwellers(), e.Dig.Foe) {
		e.Dig.Foe = ""
	}
}

// DigGoto setzt die Stelle.
func (e *Editor) DigGoto(x, y int) {
	e.Dig.X, e.Dig.Y = min(max(x, 1), cellar.W-2), min(max(y, 1), cellar.H-2)
}

// DigUnder: liegt das Feld unter dem Pinsel?
func (e *Editor) DigUnder(x, y int) bool {
	r := 0
	if e.Dig.Tool <= DigWall {
		r = digBrushes[e.Dig.Brush]
	}
	dx, dy := x-e.Dig.X, y-e.Dig.Y
	return dx >= -r && dx <= r && dy >= -r && dy <= r
}

// DigSize: Kantenlänge des Pinsels.
func (d *Dig) DigSize() int { return 2*digBrushes[d.Brush] + 1 }

// DigApply benutzt das Werkzeug an der Stelle.
func (e *Editor) DigApply() {
	d, l := e.Dig, e.DigLevel()
	if d.Tool == DigFoe {
		i := l.FoeAt(d.X, d.Y)
		f := cellar.Foe{X: d.X, Y: d.Y, Kind: d.Foe}
		if d.Two && d.Foe != "" {
			f.N = 2
		}
		t := l.At(d.X, d.Y)
		switch {
		case i >= 0 && l.Foes[i] == f: // noch einmal nimmt ihn wieder weg
			e.change(func() { l := e.DigLevel(); l.Foes = slices.Delete(l.Foes, i, i+1) })
		case i >= 0:
			e.change(func() { e.DigLevel().Foes[i] = f })
		case (t == cellar.Floor || t == cellar.Bones) && len(l.Foes) < MaxFoes:
			e.change(func() { l := e.DigLevel(); l.Foes = append(l.Foes, f) })
		}
		return
	}
	t, diff := digTiles[d.Tool], false
	each := func(fn func(x, y int)) {
		for y := max(1, d.Y-2); y <= min(cellar.H-2, d.Y+2); y++ {
			for x := max(1, d.X-2); x <= min(cellar.W-2, d.X+2); x++ {
				// Boden und Wand mit breitem Pinsel lassen Treppen und Truhen stehen
				if e.DigUnder(x, y) && (x == d.X && y == d.Y || !l.At(x, y).Single()) {
					fn(x, y)
				}
			}
		}
	}
	each(func(x, y int) { diff = diff || l.At(x, y) != t })
	if diff {
		e.change(func() { each(func(x, y int) { e.DigLevel().Set(x, y, t) }); e.DigPlan().single(d.Floor, true) })
	}
}

func (e *Editor) digKey(key string) bool {
	d := e.Dig
	move := func(dx, dy int) bool {
		x, y := d.X, d.Y
		e.DigGoto(d.X+dx, d.Y+dy)
		if d.Pen && d.Tool <= DigWall && (x != d.X || y != d.Y) {
			e.DigApply()
		}
		return true
	}
	p := e.DigPlan()
	switch key {
	case "left", "h":
		return move(-1, 0)
	case "right", "l":
		return move(1, 0)
	case "up", "k":
		return move(0, -1)
	case "down", "j":
		return move(0, 1)
	case "shift+left", "H":
		return move(-6, 0)
	case "shift+right", "L":
		return move(6, 0)
	case "shift+up", "K":
		return move(0, -4)
	case "shift+down", "J":
		return move(0, 4)
	case "space", " ", "enter":
		e.DigApply()
	case "tab":
		d.Tool = (d.Tool + 1) % DigTools
	case "shift+tab":
		d.Tool = (d.Tool + DigTools - 1) % DigTools
	case "p":
		if d.Pen = !d.Pen; d.Pen && d.Tool <= DigWall {
			e.DigApply()
		}
	case "b":
		d.Brush = (d.Brush + 1) % len(digBrushes)
	case "+":
		d.Zoom = min(d.Zoom+1, 1)
	case "-":
		d.Zoom = max(d.Zoom-1, -1)
	case "v", "n":
		step := 1
		if key == "v" {
			step = -1
		}
		d.Foe, d.Tool = turn(e.A.Dwellers(), d.Foe, step), DigFoe
	case "c":
		d.Two, d.Tool = !d.Two, DigFoe
	case "m":
		if !e.DigFinal() {
			e.change(func() { p := e.DigPlan(); p.Lord = turn(e.A.Lords(), p.Lord, 1) })
		}
	case "e":
		d.Floor = (d.Floor + 1) % len(p.Levels)
		e.digHome()
	case "a":
		if len(p.Levels) < MaxLevels {
			e.change(func() {
				p := e.DigPlan()
				p.Levels = append(p.Levels, roll(len(p.Levels)))
				p.single(len(p.Levels)-1, false)
			})
			d.Floor = len(e.DigPlan().Levels) - 1
			e.digHome()
		}
	case "x":
		if len(p.Levels) > 1 {
			e.change(func() { p := e.DigPlan(); p.Levels = slices.Delete(p.Levels, d.Floor, d.Floor+1) })
			e.clampDig()
			e.digHome()
		}
	case "r":
		e.change(func() { *e.DigLevel() = roll(d.Floor); e.DigPlan().single(d.Floor, false) })
		e.digHome()
	case "o": // wieder so, wie das Spiel sie baut
		i := e.A.plan(d.At)
		e.change(func() { e.A.Plans = slices.Delete(e.A.Plans, i, i+1) })
		e.Dig = nil
	case "z", "ctrl+z", "y", "ctrl+y":
		e.Dig = nil
		e.Key(key)
		e.Dig = d
		e.clampDig()
	case "esc", "u":
		e.Dig = nil
	default:
		return false
	}
	return true
}

// DigPick: Mausklick auf eine Ebene oder ein Werkzeug.
func (e *Editor) DigPick(floor bool, i int) {
	switch {
	case floor && i >= 0 && i < len(e.DigPlan().Levels):
		e.Dig.Floor = i
		e.digHome()
	case !floor && i >= 0 && i < int(DigTools):
		e.Dig.Tool = DigTool(i)
	}
}

// checkPlans: Mängel in gebauten Grüften.
func checkPlans(w *world.World, c Cast) []Finding {
	var out []Finding
	for _, p := range c.Plans {
		at := w.PlaceAt(p.At.X, p.At.Y)
		if at < 0 || !GoalLord.Suits(w.Places[at].Kind) {
			continue // der Ort ist weg, der Plan stört niemanden
		}
		for f, l := range p.Levels {
			if !passable(l) {
				out = append(out, Finding{Kind: NoWay, Place: at, Floor: f + 1, Stops: true})
				continue
			}
			r := l.Reach()
			cut := slices.ContainsFunc(l.Foes, func(f cellar.Foe) bool { return !r[f.Y*cellar.W+f.X] })
			for _, t := range []cellar.Tile{cellar.Chest, cellar.Shrine, cellar.Riddle, cellar.Forge} {
				if q, ok := l.Find(t); ok && !r[q.Y*cellar.W+q.X] {
					cut = true
				}
			}
			if cut {
				out = append(out, Finding{Kind: Sealed, Place: at, Floor: f + 1})
			}
		}
	}
	return out
}

// DigView: was die Bühne von der offenen Ebene zeigt.
type DigView struct {
	Key   string
	Level cellar.Level
	Last  bool   // unterste Ebene: hier wartet der Herr
	Lord  string // sein Bild, leer: das Spiel wählt
	Figs  []string
	Mark  []world.Point // Felder unter dem Pinsel
}

// DigView stellt die offene Ebene zusammen.
func (e *Editor) DigView() DigView {
	d, p := e.Dig, e.DigPlan()
	l := e.DigLevel()
	v := DigView{Key: fmt.Sprint(e.A.ID, ":", d.At, ":", d.Floor), Level: *l, Last: d.Floor == len(p.Levels)-1, Lord: e.A.Figure(e.DigLord())}
	for _, f := range l.Foes {
		v.Figs = append(v.Figs, e.A.Figure(f.Kind))
	}
	for y := d.Y - 2; y <= d.Y+2; y++ {
		for x := d.X - 2; x <= d.X+2; x++ {
			if e.DigUnder(x, y) {
				v.Mark = append(v.Mark, world.Point{X: x, Y: y})
			}
		}
	}
	return v
}

// DigLord: wer ganz unten wartet, leer: das Spiel wählt.
func (e *Editor) DigLord() string {
	if e.DigFinal() {
		return e.A.Story.Final.Boss
	}
	if p := e.DigPlan(); p != nil {
		return p.Lord
	}
	return ""
}

// Figure: Bild zu einem Wesen des Spiels oder einer eigenen Figur.
func (c Cast) Figure(ref string) string {
	if i := c.beast(ref); i >= 0 {
		return content.Tinted(c.Beasts[i].Like, c.Beasts[i].Tint)
	}
	return ref
}
