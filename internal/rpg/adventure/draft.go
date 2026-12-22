package adventure

import (
	"context"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Entwurf einer Geschichte: Den Ablauf baut immer das Spiel, passend zur Welt
// und mit wachsender Gefahr. Die Worte kommen aus festen Texten oder vom
// Mitautor (KI), der nur Text liefert.

// MaxIdea: so lang darf der Einfall sein, aus dem ein Entwurf entsteht.
const MaxIdea = 200

// Muse: was die Oberfläche über den Mitautor weiß.
type Muse struct {
	On     bool // eingeschaltet und bereit
	Busy   bool // denkt über das offene Textfeld nach
	Failed bool // hat zuletzt nichts gesagt
	Done   int  // geschriebene Zeilen eines Entwurfs
	All    int  // Zeilen insgesamt, 0: kein Entwurf unterwegs
}

// Lines: die Worte zu einer Zeile der Geschichte.
type Lines struct {
	Title, Text, Talk string
	Options           []string
}

// NewDraft baut den Ablauf einer Geschichte: ankommen, jagen, der erste Herr,
// eine Entscheidung, ein Dienst, noch ein Herr, das Finale. Was die Welt nicht
// hergibt, fällt weg. Alle Texte sind leer. lord: Stufe des Herrn an einem Ort,
// der erste Herr ist schwächer als der zweite.
func NewDraft(w *world.World, c Cast, r *rand.Rand, lord func(world.Point) int) (*Story, error) {
	reach, err := w.Reach(context.Background(), w.Start)
	if err != nil {
		return nil, err
	}
	// erreichbare Orte, die nächsten zuerst
	var ps []world.Place
	for _, p := range w.Places {
		if reach[p.Y*w.W+p.X] && (p.X != w.Start.X || p.Y != w.Start.Y) {
			ps = append(ps, p)
		}
	}
	dist := func(p world.Place) int {
		dx, dy := p.X-w.Start.X, 2*(p.Y-w.Start.Y)
		return dx*dx + dy*dy
	}
	slices.SortStableFunc(ps, func(a, b world.Place) int { return dist(a) - dist(b) })
	at := func(p world.Place) world.Point { return world.Point{X: p.X, Y: p.Y} }
	var towns, crypts []world.Point
	final := farTower(w)
	for i := len(ps) - 1; i >= 0; i-- {
		if ps[i].Kind == world.Tower {
			final = at(ps[i])
			break
		}
	}
	for _, p := range ps {
		switch {
		case GoalDeliver.Suits(p.Kind):
			towns = append(towns, at(p))
		case GoalLord.Suits(p.Kind) && at(p) != final:
			crypts = append(crypts, at(p))
		}
	}
	first, second := pickLords(crypts, lord)
	bosses := c.Bosses()
	slices.SortStableFunc(bosses, func(a, b string) int {
		x, _ := c.Foe(a)
		y, _ := c.Foe(b)
		return y.Level - x.Level
	})
	bosses = bosses[:(len(bosses)+1)/2] // zum Schluss einer der starken
	s := &Story{Final: Final{Boss: bosses[r.IntN(len(bosses))], At: final}, Endings: []Ending{{}, {}}}
	for _, b := range c.Beasts { // ein eigener Endgegner geht vor
		if b.Final {
			s.Final.Boss = b.Ref
			break
		}
	}
	add := func(p Step) { s.Steps = append(s.Steps, p) }
	if len(towns) > 0 {
		add(Step{Goal: GoalVisit, At: towns[0]})
	}
	hunt := func(low, high, n int) {
		var list []string
		for _, id := range c.Prey() {
			if e, _ := c.Foe(id); e.Level >= low && e.Level <= high && (c.beast(id) >= 0 || lives(w, reach, e)) {
				list = append(list, id)
			}
		}
		if len(list) > 0 {
			add(Step{Goal: GoalHunt, Enemy: list[r.IntN(len(list))], N: n})
		}
	}
	hunt(1, 3, 3)
	if first >= 0 {
		add(Step{Goal: GoalLord, At: crypts[first]})
	}
	add(Step{Goal: GoalChoose, Options: []Option{{End: 1}, {End: 2}}})
	if len(towns) > 1 {
		add(Step{Goal: GoalDeliver, At: towns[min(len(towns)-1, 1+r.IntN(3))], N: 40})
	}
	hunt(4, 7, 4)
	if second >= 0 {
		add(Step{Goal: GoalLord, At: crypts[second]})
	}
	return s, nil
}

// pickLords: der schwächste Herr unter den nächsten Grüften und der nächste
// deutlich stärkere, sonst der stärkste. -1: keiner.
func pickLords(at []world.Point, lord func(world.Point) int) (first, second int) {
	first, second = -1, -1
	for i, p := range at[:min(len(at), 4)] {
		if first < 0 || lord(p) < lord(at[first]) {
			first = i
		}
	}
	for i, p := range at {
		if i == first || lord(p) < lord(at[first]) {
			continue
		}
		if lord(p) >= lord(at[first])+3 && lord(p) <= 11 { // darüber wartet das Finale
			return first, i
		}
		if second < 0 || lord(p) > lord(at[second]) && lord(p) <= 11 {
			second = i
		}
	}
	return first, second
}

// huntReach: so weit vom Anfang der Welt soll die Beute höchstens leben.
const huntReach = 45

// lives: lebt dieses Wesen, bei Tag und in erreichbarer Nähe des Anfangs, in
// genug Gelände, um es bald zu finden?
func lives(w *world.World, reach []bool, e content.Enemy) bool {
	n := 0
	for y := max(0, w.Start.Y-huntReach); y < min(w.H, w.Start.Y+huntReach); y++ {
		for x := max(0, w.Start.X-huntReach); x < min(w.W, w.Start.X+huntReach); x++ {
			if reach[y*w.W+x] && slices.Contains(e.Biomes, w.At(x, y).Biome.Key()) {
				n++
			}
		}
	}
	return !e.Night && n >= 400
}

// Rows: Zahl der Zeilen: Schritte, Finale, Enden.
func (s *Story) Rows() int { return len(s.Steps) + 1 + len(s.Endings) }

// SetLines schreibt die Worte in Zeile i. Leeres lässt stehen, was da ist.
func (s *Story) SetLines(i int, l Lines) {
	set := func(to *string, v string, n int) {
		if v = Line(v, n); v != "" {
			*to = v
		}
	}
	n := len(s.Steps)
	switch {
	case i < n:
		p := &s.Steps[i]
		set(&p.Title, l.Title, MaxTitle)
		set(&p.Text, l.Text, MaxText)
		set(&p.Talk, l.Talk, MaxText)
		for k := range p.Options {
			if k < len(l.Options) {
				set(&p.Options[k].Text, l.Options[k], MaxText)
			}
		}
	case i == n:
		set(&s.Final.Title, l.Title, MaxTitle)
		set(&s.Final.Text, l.Text, MaxText)
		set(&s.Final.Talk, l.Talk, MaxText)
	case i-n-1 < len(s.Endings):
		e := &s.Endings[i-n-1]
		set(&e.Title, l.Title, MaxTitle)
		set(&e.Text, l.Text, MaxText)
	}
}

func sameStep(a, b Step) bool {
	return slices.Equal(a.Options, b.Options) && a.Title == b.Title && a.Text == b.Text && a.Talk == b.Talk &&
		a.Pic == b.Pic && a.Goal == b.Goal && a.At == b.At && a.Enemy == b.Enemy && a.N == b.N && a.Gift == b.Gift
}

// FindRow sucht Zeile i der Geschichte was im jetzigen Stand, auch wenn sie
// verschoben wurde. -1: Sie wurde geändert oder entfernt.
func (e *Editor) FindRow(was *Story, i int) int {
	s := e.A.Story
	if s == nil {
		return -1
	}
	n, m := len(was.Steps), len(s.Steps)
	switch {
	case i < n:
		return slices.IndexFunc(s.Steps, func(p Step) bool { return sameStep(p, was.Steps[i]) })
	case i == n:
		if s.Final == was.Final {
			return m
		}
	default:
		if k := slices.Index(s.Endings, was.Endings[i-n-1]); k >= 0 {
			return m + 1 + k
		}
	}
	return -1
}

// Reword schreibt neue Worte in Zeile i. Ein eigener Schritt zurück entsteht
// nicht: Der Entwurf samt seinen Worten geht mit einem z zurück.
func (e *Editor) Reword(i int, l Lines) {
	e.A.Story.SetLines(i, l)
	e.Dirty = true
	e.check()
}

// SetStory ersetzt die Geschichte, mit z geht es zurück.
func (e *Editor) SetStory(s *Story) {
	e.change(func() { e.A.Story = s })
	if e.Plot != nil {
		e.Plot.Row, e.Plot.Field, e.Plot.Right = 0, 0, false
	}
	e.clampPlot()
}

// Suggest setzt einen Vorschlag in das offene Textfeld.
func (e *Editor) Suggest(s string) {
	if e.Field == NoField {
		return
	}
	s = Line(strings.TrimSpace(s), 4*e.Limit())
	if e.short() {
		s = strings.TrimRight(s, ".")
	}
	if r := []rune(s); len(r) > e.Limit() { // am letzten ganzen Wort kürzen
		s = string(r[:e.Limit()])
		if i := strings.LastIndexByte(s, ' '); i > 0 {
			s = s[:i]
		}
	}
	e.Text = strings.TrimSpace(s)
}

// short: das offene Feld fasst einen Namen oder Titel, keinen Satz.
func (e *Editor) short() bool { return e.Limit() <= MaxTitle }

// FieldKey kennzeichnet das offene Textfeld: Ein Vorschlag gilt nur dort, wo
// nach ihm gefragt wurde.
func (e *Editor) FieldKey() [5]int {
	k := [5]int{int(e.Field), e.X, e.Y}
	switch {
	case e.Field == FieldPlot:
		k[1], k[2], k[3], k[4] = e.Plot.Row, e.Plot.Field, 1, 0
	case e.Field == FieldShop:
		k[1], k[2], k[3], k[4] = e.Shop.Row, e.Shop.Field, 2, 0
	}
	return k
}
