package adventure

import (
	"slices"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Eigene Geschichten: bis zu MaxSteps Schritte hintereinander, danach das
// Finale im Turm. Entscheidungen können Schritte überspringen und ein Ende
// festlegen, führen aber nie zurück: jede Geschichte lässt sich beenden.

// Goal: was ein Schritt verlangt.
type Goal string

const (
	GoalVisit   Goal = "reise" // einen Ort betreten
	GoalLord    Goal = "herr"  // den Herrn einer Gruft besiegen
	GoalHunt    Goal = "jagd"  // N Gegner einer Art erlegen
	GoalDeliver Goal = "salz"  // N Salz in eine Siedlung bringen
	GoalChoose  Goal = "wahl"  // sich entscheiden
)

// Goals: alle Ziele in Reihenfolge.
var Goals = []Goal{GoalVisit, GoalLord, GoalHunt, GoalDeliver, GoalChoose}

// Grenzen einer Geschichte.
const (
	MaxSteps   = 20
	MaxOptions = 3
	MaxEndings = 4
	MaxHunt    = 12
	MaxSalt    = 200
	MaxText    = 500
)

// Story: eine eigene Geschichte.
type Story struct {
	Steps   []Step   `json:"steps,omitempty"`
	Final   Final    `json:"final"`
	Endings []Ending `json:"endings"`
}

// Step: ein Schritt. Orte stehen mit ihrem Feld, ein Name darf sich ändern.
type Step struct {
	Title   string      `json:"title"`
	Text    string      `json:"text,omitempty"`
	Talk    string      `json:"talk,omitempty"` // was die Leute dazu sagen
	Pic     string      `json:"pic,omitempty"`  // Bildtafel
	Goal    Goal        `json:"goal"`
	At      world.Point `json:"at"`
	Enemy   string      `json:"enemy,omitempty"`
	N       int         `json:"n,omitempty"`
	Options []Option    `json:"options,omitempty"`
	Gift    string      `json:"gift,omitempty"` // eigener Gegenstand als Dank
}

// Option: eine Antwort bei einer Entscheidung.
type Option struct {
	Text string `json:"text"`
	Skip int    `json:"skip,omitempty"` // so viele Schritte überspringen
	End  int    `json:"end,omitempty"`  // Ende festlegen (1 …), 0 = lässt es offen
}

// Final: der letzte Kampf.
type Final struct {
	Title string      `json:"title"`
	Text  string      `json:"text,omitempty"`
	Talk  string      `json:"talk,omitempty"`
	Pic   string      `json:"pic,omitempty"`
	Boss  string      `json:"boss"`
	At    world.Point `json:"at"`
}

// Ending: ein Ende.
type Ending struct {
	Title string `json:"title"`
	Text  string `json:"text,omitempty"`
}

// Bosses: Endgegner, die zur Wahl stehen.
func Bosses() []content.Enemy {
	var out []content.Enemy
	for _, e := range content.Get().Enemies {
		if e.Final && e.Tale != "blut" { // die Wiedergänger brauchen einen gefallenen Helden
			out = append(out, e)
		}
	}
	return out
}

// Prey: Gegner, die man jagen kann: alle, die draußen leben.
func Prey() []content.Enemy {
	var out []content.Enemy
	for _, e := range content.Get().Enemies {
		if !e.Boss && !e.Final && slices.ContainsFunc(e.Biomes, func(b string) bool { return b != "gruft" }) {
			out = append(out, e)
		}
	}
	return out
}

// Pics: Bildtafeln zur Auswahl.
func Pics() []string {
	var out []string
	for id := range content.Get().Panels {
		if id != "zufall" && id != "gluecksspiel" {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

func cleanPic(id string) string {
	if slices.Contains(Pics(), id) {
		return id
	}
	return ""
}

// Clean prüft eine Geschichte, c ist alles Eigene des Abenteuers. Falsche
// Zahlen werden zurechtgerückt, Unbekanntes führt zu ErrFile.
func (s *Story) Clean(c Cast) error {
	prey, bosses := c.Prey(), c.Bosses()
	for _, b := range c.Beasts { // im Spielstand stehen sie unter ihrer Kennung
		if b.Final {
			bosses = append(bosses, b.Enemy().ID)
		} else {
			prey = append(prey, b.Enemy().ID)
		}
	}
	if len(s.Steps) > MaxSteps || len(s.Endings) == 0 || len(s.Endings) > MaxEndings || !slices.Contains(bosses, s.Final.Boss) {
		return ErrFile
	}
	s.Steps, s.Endings = slices.Clone(s.Steps), slices.Clone(s.Endings)
	for i := range s.Endings {
		e := &s.Endings[i]
		e.Title, e.Text = Line(e.Title, MaxTitle), Line(e.Text, MaxText)
	}
	f := &s.Final
	f.Title, f.Text, f.Talk, f.Pic = Line(f.Title, MaxTitle), Line(f.Text, MaxText), Line(f.Talk, MaxText), cleanPic(f.Pic)
	for i := range s.Steps {
		p := &s.Steps[i]
		p.Title, p.Text, p.Talk, p.Pic = Line(p.Title, MaxTitle), Line(p.Text, MaxText), Line(p.Talk, MaxText), cleanPic(p.Pic)
		if !slices.Contains(Goals, p.Goal) || len(p.Options) > MaxOptions {
			return ErrFile
		}
		if c.relic(p.Gift) < 0 {
			p.Gift = ""
		}
		p.Options = slices.Clone(p.Options)
		switch p.Goal {
		case GoalHunt:
			if !slices.Contains(prey, p.Enemy) {
				return ErrFile
			}
			p.N = min(max(p.N, 1), MaxHunt)
		case GoalDeliver:
			p.N = min(max(p.N, 1), MaxSalt)
		case GoalChoose:
			if len(p.Options) == 0 {
				return ErrFile
			}
		}
		for k := range p.Options {
			o := &p.Options[k]
			o.Text, o.Skip = Line(o.Text, MaxText), min(max(o.Skip, 0), MaxSteps)
			if o.End < 0 || o.End > len(s.Endings) {
				o.End = 0
			}
		}
	}
	return nil
}

// NewStory: Anfang einer Geschichte, sofort spielbar.
func NewStory(w *world.World, step, final, ending string) *Story {
	s := &Story{Final: Final{Title: final, Boss: Bosses()[0].ID, At: farTower(w)}, Endings: []Ending{{Title: ending}}}
	s.Steps = []Step{{Title: step, Goal: GoalVisit, At: nearHome(w)}}
	return s
}

// nearHome: der Ort, der dem Start am nächsten liegt, aber nicht er selbst.
func nearHome(w *world.World) world.Point {
	best, bd := w.Start, -1
	for _, p := range w.Places {
		dx, dy := p.X-w.Start.X, 2*(p.Y-w.Start.Y)
		if d := dx*dx + dy*dy; d > 0 && world.Passable(w.At(p.X, p.Y).Biome) && (bd < 0 || d < bd) {
			best, bd = world.Point{X: p.X, Y: p.Y}, d
		}
	}
	return best
}

// farTower: der fernste Turm.
func farTower(w *world.World) world.Point {
	best, bd := world.Point{}, -1
	for _, p := range w.Places {
		dx, dy := p.X-w.Start.X, 2*(p.Y-w.Start.Y)
		if d := dx*dx + dy*dy; p.Kind == world.Tower && d > bd {
			best, bd = world.Point{X: p.X, Y: p.Y}, d
		}
	}
	return best
}

// Suits: taugt ein Ort dieser Art für das Ziel?
func (g Goal) Suits(k world.PlaceKind) bool {
	switch g {
	case GoalVisit:
		return true
	case GoalLord:
		return k == world.Ruin || k == world.Tower
	case GoalDeliver:
		return k == world.Village || k == world.Town
	}
	return false
}

// checkStory: Mängel einer Geschichte. bad: Orte, die man nicht erreicht.
func checkStory(w *world.World, s *Story, bad map[int]bool) []Finding {
	var out []Finding
	for i, p := range s.Steps {
		if p.Title == "" {
			out = append(out, Finding{Kind: NoTitle, Place: -1, Step: i + 1})
		}
		if p.Goal == GoalHunt || p.Goal == GoalChoose {
			if p.Goal == GoalChoose && len(p.Options) < 2 {
				out = append(out, Finding{Kind: OneOption, Place: -1, Step: i + 1})
			}
			continue
		}
		at := w.PlaceAt(p.At.X, p.At.Y)
		switch {
		case at < 0 || !p.Goal.Suits(w.Places[at].Kind):
			out = append(out, Finding{Kind: NoGoal, Place: -1, Step: i + 1, Stops: true})
		case bad[at]:
			out = append(out, Finding{Kind: NoGoal, Place: at, Step: i + 1, Stops: true})
		case p.Goal == GoalLord && p.At == s.Final.At:
			out = append(out, Finding{Kind: SameLair, Place: at, Step: i + 1, Stops: true})
		}
	}
	at := w.PlaceAt(s.Final.At.X, s.Final.At.Y)
	if at < 0 || w.Places[at].Kind != world.Tower || bad[at] {
		out = append(out, Finding{Kind: NoLair, Place: -1, Stops: true})
	}
	return out
}
