package game

import (
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Geschichten aus eigenen Abenteuern: Schritte der Reihe nach, dann das
// Finale. Lohn und Gegnerwerte legt das Spiel fest, nicht der Verfasser: So
// bleibt jede Geschichte im selben Gleichgewicht wie die eingebauten.

const (
	EvChapter = "chapter"  // Arg: Titel des Schritts
	EvOwnDone = "own_done" // Arg: Titel des erledigten Schritts
	EvOwnStep = "own_step" // Arg: erlegt, Arg2: verlangt
	EvGateOwn = "gate_own" // das Finale ist noch nicht dran
)

// Own: Fortschritt einer eigenen Geschichte.
type Own struct {
	Step int `json:"step"`           // offener Schritt, len(Steps) = Finale
	Have int `json:"have,omitempty"` // erlegte Gegner
	End  int `json:"end,omitempty"`  // festgelegtes Ende (1 …)
}

// OwnEnd: Titel und Ende für den Bericht.
type OwnEnd struct {
	Story string `json:"story"`
	Title string `json:"title"`
	Text  string `json:"text,omitempty"`
}

// Story: eigene Geschichte dieser Welt (nil: keine).
func (g *Game) Story() *adventure.Story {
	if g.S.Module == nil {
		return nil
	}
	return g.S.Module.Story
}

func (g *Game) own() *Own {
	st := &g.S.World.Story
	if st.Own == nil {
		st.Own = &Own{}
	}
	return st.Own
}

// OwnFinal: alle Schritte erledigt, es bleibt das Finale.
func (g *Game) OwnFinal() bool {
	s := g.Story()
	return s != nil && g.own().Step >= len(s.Steps)
}

// OwnStep: offener Schritt (nil: Finale oder keine eigene Geschichte).
func (g *Game) OwnStep() *adventure.Step {
	if s := g.Story(); s != nil && g.own().Step < len(s.Steps) {
		return &s.Steps[g.own().Step]
	}
	return nil
}

// OwnHave: erlegte Gegner im offenen Schritt.
func (g *Game) OwnHave() int { return g.own().Have }

// OwnPos: Nummer des offenen Schritts und Zahl aller samt Finale.
func (g *Game) OwnPos() (n, all int) {
	s := g.Story()
	return min(g.own().Step, len(s.Steps)) + 1, len(s.Steps) + 1
}

// OwnTitle: Titel des offenen Schritts, des Finales oder des Endes.
func (g *Game) OwnTitle() string {
	if g.BossDown(g.FinalTower()) {
		return g.OwnEnd().Title
	}
	if p := g.OwnStep(); p != nil {
		return p.Title
	}
	return g.Story().Final.Title
}

// OwnOptions: Antworten der offenen Entscheidung.
func (g *Game) OwnOptions() []adventure.Option {
	if p := g.OwnStep(); p != nil && p.Goal == adventure.GoalChoose {
		return p.Options
	}
	return nil
}

func (g *Game) ownAct() string {
	if g.BossDown(g.FinalTower()) {
		return "eigen:ende"
	}
	return "eigen:" + strconv.Itoa(g.own().Step)
}

func (g *Game) ownGoal() int {
	if g.BossDown(g.FinalTower()) {
		return -1
	}
	if g.OwnFinal() {
		return g.FinalTower()
	}
	if p := g.OwnStep(); p.Goal != adventure.GoalHunt && p.Goal != adventure.GoalChoose {
		return g.W.PlaceAt(p.At.X, p.At.Y)
	}
	return -1
}

// ownNext: Schritt geschafft, skip weitere fallen weg.
func (g *Game) ownNext(skip int) {
	o, p := g.own(), g.OwnStep()
	g.log(EvOwnDone, p.Title, "")
	o.Step, o.Have = min(o.Step+1+skip, len(g.Story().Steps)), 0
	g.xp(int64(40+20*g.S.Hero.Level), "story")
	g.thank(p.Gift)
	g.storyCheck()
}

// ownPass: erledigt sich ein Schritt durch Ankommen oder einen Sieg?
func (g *Game) ownPass() {
	for p := g.OwnStep(); p != nil; p = g.OwnStep() {
		i := g.W.PlaceAt(p.At.X, p.At.Y)
		switch {
		case p.Goal == adventure.GoalVisit && (i < 0 || g.S.Pos == p.At):
		case p.Goal == adventure.GoalLord && (i < 0 || g.CryptDepth(i) == 0 || g.BossDown(i)):
		default:
			return
		}
		g.ownNext(0)
	}
}

func (g *Game) ownKill(e content.Enemy) {
	if g.Tale() != TaleOwn {
		return
	}
	p := g.OwnStep()
	if p == nil || p.Goal != adventure.GoalHunt || p.Enemy != e.ID {
		return
	}
	if o := g.own(); o.Have+1 < p.N {
		o.Have++
		g.log(EvOwnStep, strconv.Itoa(o.Have), strconv.Itoa(p.N))
		return
	}
	g.ownNext(0)
}

// OwnCanGive: steht der Held mit genug Salz am Ziel?
func (g *Game) OwnCanGive() bool {
	p := g.OwnStep()
	return p != nil && p.Goal == adventure.GoalDeliver && g.S.Pos == p.At && g.S.Hero.Salt >= p.N
}

func (g *Game) ownKey(k, confirm string) bool {
	if k != "enter" && k != "space" {
		return confirm != ""
	}
	if g.OwnCanGive() {
		g.S.Hero.Salt -= g.OwnStep().N
		g.ownNext(0)
		return true
	}
	opts, sel := g.OwnOptions(), g.S.UI.Sel
	if sel < 0 || sel >= len(opts) {
		return false
	}
	if want := "own" + strconv.Itoa(sel); confirm != want {
		g.S.UI.Confirm = want
		return true
	}
	if opts[sel].End > 0 {
		g.own().End = opts[sel].End
	}
	g.S.UI.Sel = 0
	g.ownNext(opts[sel].Skip)
	return true
}

// OwnEnd: das Ende, auf das die Geschichte zuläuft.
func (g *Game) OwnEnd() adventure.Ending {
	es := g.Story().Endings
	return es[min(max(g.own().End-1, 0), len(es)-1)]
}

func (g *Game) ownEnding() string { return "eigen" + strconv.Itoa(max(g.own().End, 1)) }

func (g *Game) ownReport() *OwnEnd {
	if g.Tale() != TaleOwn {
		return nil
	}
	e := g.OwnEnd()
	return &OwnEnd{Story: g.S.Module.Title, Title: e.Title, Text: e.Text}
}

// sanitizeOwn: nach dem Laden.
func (g *Game) sanitizeOwn() {
	s, st := g.Story(), &g.S.World.Story
	if s == nil {
		st.Own = nil
		return
	}
	if err := s.Clean(g.S.Module.Cast); err != nil {
		g.S.Module.Story, st.Own = nil, nil
		if st.ID == TaleOwn {
			st.ID = ""
		}
		return
	}
	if o := st.Own; o != nil {
		o.Step, o.Have = min(max(o.Step, 0), len(s.Steps)), max(o.Have, 0)
		o.End = min(max(o.End, 0), len(s.Endings))
	}
}
