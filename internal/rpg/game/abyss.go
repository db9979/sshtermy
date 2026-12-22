package game

import (
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Nach dem Sieg: Der Held zieht weiter, und unter dem Ort des Endgegners
// steht ein Abgrund ohne Boden offen. Die Gegner richten sich nach der Tiefe,
// jede fünfte Ebene versperrt ein Herr. Ist er besiegt, führt von der Ebene
// dahinter ein Seil hinaus und wieder zurück.

const (
	EvAbyssOpen  = "abyss_open"  // Arg: Ort
	EvAbyssIn    = "abyss_in"    // Arg: Ebene
	EvAbyssFloor = "abyss_floor" // Arg: Ebene, Arg2: Laune
	EvAbyssLord  = "abyss_lord"  // Arg: Gegner, Arg2: Ebene des neuen Seils
	EvAbyssBest  = "abyss_best"  // Arg: Ebene, neue Bestmarke

	DeedAbyss = "abyss"

	// AbyssBase: ab dieser Zahl zählt Crypt.Floor die Ebenen des Abgrunds.
	AbyssBase = 100
	// AbyssRope: Abstand der Seile und der Herren.
	AbyssRope  = 5
	abyssStart = 9 // Stufe der Gegner auf der ersten Ebene
	abyssMax   = 100_000
)

// Launen einer Ebene.
const (
	MoodDark = "dark" // die Fackel reicht nicht weit
	MoodSalt = "salt" // Salzader: volle Truhe, mehr Gegner
	MoodLead = "lead" // Anführer sammeln sich
	MoodHush = "hush" // wenige Gegner
)

// Abyss: Stand im Abgrund, nur nach einem Sieg.
type Abyss struct {
	Place int    `json:"place"`          // Ort, unter dem er offen steht
	Rope  int    `json:"rope,omitempty"` // Ebene (ab 0), auf der das unterste Seil hängt
	Best  int    `json:"best,omitempty"` // tiefste betretene Ebene (ab 1)
	Roll  uint64 `json:"roll,omitempty"` // Reihenfolge der Herren
}

// Won: hat dieser Held die Geschichte schon zu Ende gebracht?
func (g *Game) Won() bool { return g.S.World.Abyss != nil }

// AbyssHere: steht am Ort i der Abgrund offen?
func (g *Game) AbyssHere(i int) bool { return g.Won() && i >= 0 && g.S.World.Abyss.Place == i }

// InAbyss: Held ist im Abgrund.
func (g *Game) InAbyss() bool { return g.S.Crypt != nil && g.S.Crypt.Floor >= AbyssBase }

// AbyssFloor: Ebene des Abgrunds, auf der der Held steht (ab 0).
func (g *Game) AbyssFloor() int { return g.S.Crypt.Floor - AbyssBase }

// AbyssLevel: Stufe der Gegner auf Ebene n (ab 0). Ab Ebene 21 steigt sie
// doppelt so schnell, damit jeder Abstieg einmal endet.
func AbyssLevel(n int) int { return abyssStart + n + max(0, n-20) }

// AbyssMood: Laune der Ebene n (leer: keine). Ebenen mit Herrn und die ersten
// beiden haben keine.
func (g *Game) AbyssMood(n int) string {
	if n < 2 || abyssLordFloor(n) {
		return ""
	}
	moods := []string{"", MoodDark, MoodSalt, MoodLead, MoodHush, ""}
	return moods[splitmix(g.S.Seed.Value()^uint64(n)<<17^0xab15)%uint64(len(moods))]
}

func (g *Game) moodIs(m string) bool { return g.InAbyss() && g.AbyssMood(g.AbyssFloor()) == m }

func abyssLordFloor(n int) bool { return (n+1)%AbyssRope == 0 }

// AbyssLord: Herr auf Ebene n. Alle kommen reihum an die Reihe.
func (g *Game) AbyssLord(n int) (content.Enemy, bool) {
	if !g.Won() || !abyssLordFloor(n) {
		return content.Enemy{}, false
	}
	var pool []content.Enemy
	for _, e := range content.Get().Enemies {
		if e.Boss && !e.Final {
			pool = append(pool, e)
		}
	}
	if len(pool) == 0 {
		return content.Enemy{}, false
	}
	k := (g.S.World.Abyss.Roll%uint64(len(pool)) + uint64(n/AbyssRope)) % uint64(len(pool))
	return deepened(pool[k], AbyssLevel(n)+1), true
}

// AbyssLordDown: Herr auf Ebene n besiegt?
func (g *Game) AbyssLordDown(n int) bool { return g.Won() && g.S.World.Abyss.Rope > n }

// MobLevel: Stufe eines Gegners in der Gruft.
func (g *Game) MobLevel(m Mob) int {
	if g.InAbyss() {
		l := AbyssLevel(g.AbyssFloor())
		if m.Boss || m.Lead != "" {
			l++
		}
		return l
	}
	e, _ := content.Get().Enemy(m.Enemy)
	return e.Level
}

// deepened: Werte eines Gegners, den die Tiefe auf Stufe l gehoben hat.
func deepened(e content.Enemy, l int) content.Enemy {
	d := l - e.Level
	if l <= 0 || d <= 0 {
		return e
	}
	base := e.Level
	e.HP = e.HP * (3 + 4*l) / (3 + 4*base)
	e.Hit += d / 2
	e.AC += d / 4
	e.Dmg.Bonus += d / 2
	if e.Boss {
		e.XP = e.XP * int64(3+4*l) / int64(3+4*base)
		e.Salt = e.Salt * (3 + 4*l) / (3 + 4*base)
	} else {
		e.XP = int64(20 + 8*l*l)
		e.Salt = 4 + 2*l
	}
	e.Level = l
	return e
}

// openAbyss: der Endgegner ist gefallen, unter ihm bricht der Boden weg.
func (g *Game) openAbyss(place int) {
	g.S.World.Abyss = &Abyss{Place: place, Roll: splitmix(g.S.Seed.Value() ^ hashText(g.S.Hero.Run) ^ 0xab)}
	g.log(EvAbyssOpen, g.W.Places[place].Name, "")
}

// enterAbyss: hinab, am untersten Seil entlang.
func (g *Game) enterAbyss() {
	a := g.S.World.Abyss
	g.S.Crypt = &Crypt{Place: a.Place, Fight: -1}
	g.S.Crypt.Floor = AbyssBase
	g.newFloor(AbyssBase+a.Rope, false)
	g.log(EvAbyssIn, strconv.Itoa(a.Rope+1), "")
	g.abyssDeeper()
}

// abyssStairs: im Abgrund die Treppe nehmen.
func (g *Game) abyssStairs(t CTile) {
	n := g.AbyssFloor()
	switch {
	case t == CDown:
		if abyssLordFloor(n) && !g.AbyssLordDown(n) {
			return // der Herr steht auf der Treppe
		}
		g.newFloor(AbyssBase+n+1, false)
	case n%AbyssRope == 0:
		g.leaveCrypt()
		return
	default:
		g.newFloor(AbyssBase+n-1, true)
	}
	n = g.AbyssFloor()
	g.log(EvAbyssFloor, strconv.Itoa(n+1), g.AbyssMood(n))
	g.abyssDeeper()
}

// abyssDeeper: Tiefe merken; die Bestmarke gehört der Welt.
func (g *Game) abyssDeeper() {
	n := g.AbyssFloor() + 1
	a := g.S.World.Abyss
	a.Best = max(a.Best, n)
	if n > g.S.World.AbyssBest {
		if g.S.World.AbyssBest > 0 && n%AbyssRope == 1 {
			g.log(EvAbyssBest, strconv.Itoa(n), "")
		}
		g.S.World.AbyssBest = n
	}
}

// abyssMobs: Zahl der Gegnergruppen auf Ebene n (vor dem Würfel).
func (g *Game) abyssMobs(n int) int {
	k := 3 + min(n/6, 2)
	switch g.AbyssMood(n) {
	case MoodSalt:
		k++
	case MoodHush:
		k = 1
	}
	return k
}

// abyssLordFalls: der Weg ist frei, auf der nächsten Ebene hängt ein Seil.
func (g *Game) abyssLordFalls(e content.Enemy) {
	n := g.AbyssFloor()
	g.S.World.Abyss.Rope = max(g.S.World.Abyss.Rope, n+1)
	g.S.Hero.Stats.Bosses++
	g.log(EvAbyssLord, e.ID, strconv.Itoa(n+2))
	g.chronicle(EvAbyssLord, e.ID, strconv.Itoa(n+2))
	g.lordLoot(e)
}

// sanitizeAbyss: nach dem Laden, vor sanitizeCrypt.
func (g *Game) sanitizeAbyss() {
	w := &g.S.World
	w.AbyssBest = min(max(w.AbyssBest, 0), abyssMax)
	a := w.Abyss
	if a == nil {
		return
	}
	if g.NeedsHero() || a.Place < 0 || a.Place >= len(g.W.Places) {
		w.Abyss = nil
		return
	}
	a.Rope = min(max(a.Rope, 0), abyssMax)
	a.Rope -= a.Rope % AbyssRope
	a.Best = min(max(a.Best, 0), abyssMax)
}

// Salzgrade: nach einem Sieg lässt sich „Schwer“ in zehn Stufen steigern.
// Jeder Grad bringt eine Regel dazu und behält alle darunter.

// Grades: höchster Salzgrad.
const Grades = 10

// HardMax: höchster Wert von State.Hard.
const HardMax = HardHard + Grades

// GradeOf: Salzgrad einer Schwierigkeit (0: keiner).
func GradeOf(hard int) int { return max(0, hard-HardHard) }

// Grade: Salzgrad dieses Laufs.
func (g *Game) Grade() int { return GradeOf(g.S.Hard) }

// OpenGrade: höchster wählbarer Salzgrad nach den Siegen in den Hallen.
func OpenGrade(halls []Report) int {
	n := 0
	for _, r := range halls {
		if r.End == EndVictory {
			n = max(n, GradeOf(r.Hard)+1)
		}
	}
	return min(n, Grades)
}

// graded: Werte eines Gegners im Salzgrad n.
func graded(e content.Enemy, n int) content.Enemy {
	pct := 0
	if n >= 1 {
		pct += 10
	}
	if n >= 5 && e.Boss {
		pct += 10
		e.Hit++
	}
	if n >= 7 && !e.Boss {
		e.Dmg.Bonus++
	}
	if n >= 9 {
		e.Hit++
	}
	if n >= 10 && e.Final {
		pct += 20
	}
	e.HP = e.HP * (100 + pct) / 100
	e.Salt = e.Salt * (100 + 5*n) / 100
	return e
}

// dearer: Preis im Salzgrad dieses Laufs.
func (g *Game) dearer(p int) int {
	if g.Grade() >= 2 {
		return p * 115 / 100
	}
	return p
}

// leadChance: Prozent für einen Anführer.
func (g *Game) leadChance(p int) int {
	if g.Grade() >= 3 {
		p = p * 3 / 2
	}
	if g.moodIs(MoodLead) {
		p *= 4
	}
	return p
}
