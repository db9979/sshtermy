package game

import (
	"context"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Probespiel eigener Abenteuer: Der Testspieler (pilot.go) spielt die
// Geschichte mit mehreren Klassen durch. Der Verfasser sieht, wo Helden
// sterben, wo sie erst lange üben müssen und wo es gar nicht weitergeht.

// TrialClasses: Klassen des Probespiels, von jeder Spielweise eine.
var TrialClasses = []string{"krieger", "schurke", "waldlaeufer", "magier", "priester", "barde"}

// trialMost: so viele Tasten bekommt ein Lauf, etwa das Zehnfache dessen, was
// eine eingebaute Geschichte braucht.
const trialMost = 40000

// TrialPart: ein Abschnitt der Geschichte.
type TrialPart struct {
	Act    string // Kennung wie Game.Act
	Level  int    // Stufe des Helden am Anfang
	Need   int    // Stufe des Herrn, der hier wartet (0: keiner)
	Deaths int
	Keys   int    // Tasten in diesem Abschnitt
	Killer string // daran starb der Held hier am häufigsten

	keys    int
	killers map[string]int
}

// Trial: ein durchgespielter Lauf.
type Trial struct {
	Class  string
	Won    bool
	Stuck  string // Ort, an dem es nicht weitergeht
	Deaths int
	Fights int
	Level  int
	Days   int
	Parts  []TrialPart
}

// TrialTale: die Geschichte, die im Probespiel gespielt wird.
func TrialTale(a *adventure.Adventure) string {
	if a.Story != nil {
		return TaleOwn
	}
	return TaleSalt
}

// Try spielt das Abenteuer einmal mit dieser Klasse durch.
func Try(ctx context.Context, a *adventure.Adventure, class string) (Trial, error) {
	g, err := NewModule(a, Lenient, time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)) // fester Tag: gleiches Abenteuer, gleiches Ergebnis
	if err != nil {
		return Trial{}, err
	}
	g.ChooseTale(TrialTale(a), HardNormal)
	p, err := newPilot(g, class, hashText(class))
	if err != nil {
		return Trial{}, err
	}
	r := p.run(ctx, trialMost)
	if err := ctx.Err(); err != nil {
		return Trial{}, err
	}
	out := Trial{Class: class, Won: r.won, Stuck: r.stuck, Deaths: r.deaths, Fights: r.fights, Level: r.level, Days: r.day, Parts: r.parts}
	for i := range out.Parts {
		x := &out.Parts[i]
		end := r.keys
		if i+1 < len(out.Parts) {
			end = out.Parts[i+1].keys
		}
		x.Keys = end - x.keys
		most := 0
		for _, e := range content.Get().Enemies {
			if n := x.killers[e.ID]; n > most {
				x.Killer, most = e.ID, n
			}
		}
		for _, e := range g.S.Module.foes {
			if n := x.killers[e.ID]; n > most {
				x.Killer, most = e.ID, n
			}
		}
	}
	return out, nil
}

// Arten von Hinweisen nach einem Probespiel.
const (
	TrialStuck  = "stuck"  // Name: hier geht es nicht weiter
	TrialLong   = "long"   // nicht zu Ende gekommen
	TrialDeadly = "deadly" // viele Tode in einem Abschnitt
	TrialGap    = "gap"    // der Herr ist viel stärker als der Held bei der Ankunft
	TrialEasy   = "easy"   // niemand stirbt
)

// TrialNote: was dem Verfasser auffallen sollte.
type TrialNote struct {
	Kind  string
	Act   string
	Name  string  // Ort oder Gegner
	Dead  float64 // Tode je Lauf
	Level int     // Stufe des Helden bei der Ankunft
	Need  int     // Stufe des Herrn
}

// Schwellen: Die eingebauten Geschichten kosten den Testspieler 2 bis 4 Tode
// je Lauf, verteilt über alle Abschnitte.
const (
	trialDeadly = 1.5
	trialGap    = 4
	trialEasy   = 1.5 // darunter leicht
	trialHard   = 4.5 // darüber schwer
)

// TrialSum: ein Abschnitt über alle Läufe.
type TrialSum struct {
	Act         string
	Runs        int
	Dead        float64 // Tode je Lauf
	Level, Need int     // im Mittel
	Killer      string
}

// TrialSums fasst die Abschnitte mehrerer Läufe zusammen, in der Reihenfolge
// der Geschichte.
func TrialSums(runs []Trial) []TrialSum {
	var out []TrialSum
	kills := map[string]map[string]int{}
	for _, r := range runs {
		at := 0
		for _, p := range r.Parts {
			i := at
			for i < len(out) && out[i].Act != p.Act {
				i++
			}
			if i == len(out) { // neu: gleich hinter dem letzten gemeinsamen Abschnitt
				i = at
				out = append(out[:i:i], append([]TrialSum{{Act: p.Act}}, out[i:]...)...)
				kills[p.Act] = map[string]int{}
			}
			s := &out[i]
			s.Runs++
			s.Dead += float64(p.Deaths)
			s.Level += p.Level
			s.Need += p.Need
			if p.Killer != "" {
				k := kills[p.Act]
				if k[p.Killer] += p.Deaths; s.Killer == "" || k[p.Killer] > k[s.Killer] {
					s.Killer = p.Killer
				}
			}
			at = i + 1
		}
	}
	for i := range out {
		s := &out[i]
		s.Dead /= float64(s.Runs)
		s.Level, s.Need = (s.Level+s.Runs/2)/s.Runs, (s.Need+s.Runs/2)/s.Runs
	}
	return out
}

// TrialNotes: Auffälliges, das Wichtigste zuerst.
func TrialNotes(runs []Trial) []TrialNote {
	var out []TrialNote
	seen := map[string]bool{}
	for _, r := range runs {
		act := ""
		if n := len(r.Parts); n > 0 {
			act = r.Parts[n-1].Act
		}
		kind := TrialLong
		if r.Stuck != "" {
			kind = TrialStuck
		}
		if !r.Won && !seen[kind+act] {
			seen[kind+act] = true
			out = append(out, TrialNote{Kind: kind, Act: act, Name: r.Stuck})
		}
	}
	sums := TrialSums(runs)
	for _, s := range sums {
		if s.Dead >= trialDeadly {
			out = append(out, TrialNote{Kind: TrialDeadly, Act: s.Act, Name: s.Killer, Dead: s.Dead})
		}
	}
	for _, s := range sums {
		if s.Need-s.Level >= trialGap {
			out = append(out, TrialNote{Kind: TrialGap, Act: s.Act, Level: s.Level, Need: s.Need})
		}
	}
	if len(runs) > 0 && len(out) == 0 && trialDeaths(runs) < 0.5 {
		out = append(out, TrialNote{Kind: TrialEasy})
	}
	return out
}

func trialDeaths(runs []Trial) float64 {
	n := 0
	for _, r := range runs {
		n += r.Deaths
	}
	return float64(n) / float64(max(1, len(runs)))
}

// TrialHard: Schwierigkeit 1 … 3, wie der Testspieler sie erlebt hat.
func TrialHard(runs []Trial) int {
	switch d := trialDeaths(runs); {
	case d < trialEasy:
		return 1
	case d <= trialHard:
		return 2
	}
	return 3
}
