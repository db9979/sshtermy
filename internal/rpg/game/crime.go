package game

import (
	"math/rand/v2"
	"slices"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/dice"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// „Der Mörder von Eisbrück“: sechs Verdächtige mit je fünf Merkmalen, der
// Täter ist je Lauf erwürfelt. Spuren (in Truhen und bei Herren der Grüfte)
// verraten je ein Merkmal des Täters, Verhöre die der Verdächtigen. Alle
// zwölf Tage gibt es einen weiteren Toten, und eine falsche Anklage hängt
// jemand Unschuldigen.

const (
	EvClue     = "clue"      // Arg: Merkmal (Index), Arg2: Wert
	EvAsked    = "asked"     // Arg: Name
	EvAskedNo  = "asked_no"  // Arg: Name, schweigt heute
	EvMurder   = "murder"    // Arg: Name des Toten
	EvHanged   = "hanged"    // Arg: Name, unschuldig
	EvUnmasked = "unmasked"  // Arg: Name, Arg2: Ort des Verstecks
	EvAccuseNo = "accuse_no" // zu wenig Spuren

	// Suspects: Zahl der Verdächtigen.
	Suspects = 6
	// CluesToAccuse: vorher hört niemand auf eine Anklage.
	CluesToAccuse = 2
	murderEvery   = 12 // Tage
	crimeTown     = "Eisbrück"
	sideHunt      = "jagd" // StoryState.Side: der Täter ist enttarnt
)

// Suspect: eine verdächtige Person.
type Suspect struct {
	Name   string
	Role   string // wie die Leute im Ort (Bild p/…)
	Home   int    // Siedlung
	Traits [content.StoryPages]int
	Alibi  int
}

// Case: der ganze Fall, fest aus Seed und Lauf.
type Case struct {
	People  [Suspects]Suspect
	Culprit int
	Order   []int // Reihenfolge, in der Spuren auftauchen (Merkmale)
	Victim  int
}

var suspectRoles = []string{"wirt", "schmied", "kraemer", "priester", "bauer", "barde", "gelehrter", "lehrerin", "hehler"}

// Crime: der Fall dieses Laufs.
func (g *Game) Crime() Case {
	r := rand.NewPCG(g.S.World.Story.Roll, 0xe15b)
	var c Case
	traits := content.Get().Tales.Crime.Traits
	homes := g.crimeHomes()
	roles, he, she, last := slices.Clone(suspectRoles), slices.Clone(namesHe), slices.Clone(namesShe), slices.Clone(namePartsB)
	take := func(s *[]string) string {
		k := pick(r, len(*s))
		v := (*s)[k]
		*s = slices.Delete(*s, k, k+1)
		return v
	}
	for i := range c.People {
		p := &c.People[i]
		p.Role = take(&roles)
		first := &he
		if p.Role == "lehrerin" || p.Role != "wirt" && p.Role != "priester" && i%2 == 1 {
			first = &she
		}
		p.Name = take(first) + " " + take(&last)
		p.Home = homes[i%len(homes)]
		p.Alibi = i % len(content.Get().Tales.Crime.Alibis)
	}
	c.Victim = pick(r, len(content.Get().Tales.Crime.Victims))
	c.Culprit = pick(r, Suspects)
	c.Order = make([]int, len(traits))
	for i := range c.Order {
		c.Order[i] = i
	}
	for i := len(c.Order) - 1; i > 0; i-- {
		j := pick(r, i+1)
		c.Order[i], c.Order[j] = c.Order[j], c.Order[i]
	}
	// So lange würfeln, bis der Fall lösbar ist (alle Spuren lassen nur den
	// Täter übrig), aber nicht schon mit den ersten beiden Spuren.
	for {
		for i := range c.People {
			for t := range c.People[i].Traits {
				c.People[i].Traits[t] = pick(r, len(traits[t].Values))
			}
		}
		if len(c.fit(len(c.Order))) == 1 && len(c.fit(2)) >= 2 {
			return c
		}
	}
}

// fit: wer zu den ersten n Spuren passt.
func (c *Case) fit(n int) []int {
	var out []int
	for i, p := range c.People {
		ok := true
		for _, t := range c.Order[:n] {
			ok = ok && p.Traits[t] == c.People[c.Culprit].Traits[t]
		}
		if ok {
			out = append(out, i)
		}
	}
	return out
}

// crimeHomes: Eisbrück und die drei nächsten Siedlungen.
func (g *Game) crimeHomes() []int {
	ss := g.settlements()
	slices.SortStableFunc(ss, func(a, b int) int { return g.startDist(a) - g.startDist(b) })
	if len(ss) == 0 {
		return []int{0}
	}
	return ss[:min(4, len(ss))]
}

// beginCrime: der Tatort heißt Eisbrück, die erste Spur liegt neben dem Toten.
func (g *Game) beginCrime() {
	if i := g.crimeHomes()[0]; !slices.ContainsFunc(g.W.Places, func(p world.Place) bool { return p.Name == crimeTown }) {
		g.W.Places[i].Name = crimeTown
		g.S.World.Places[i].Name = crimeTown
	}
	g.findClue()
}

// ClueValue: Wert des Täters für Merkmal t (−1: noch keine Spur).
func (g *Game) ClueValue(c *Case, t int) int {
	for _, k := range c.Order[:min(g.S.World.Story.Clues, len(c.Order))] {
		if k == t {
			return c.People[c.Culprit].Traits[t]
		}
	}
	return -1
}

// findClue: nächste Spur (true: es gab noch eine).
func (g *Game) findClue() bool {
	st := &g.S.World.Story
	if st.Clues >= content.StoryPages || st.Side != "" {
		return false
	}
	c := g.Crime()
	t := c.Order[st.Clues]
	st.Clues++
	g.log(EvClue, strconv.Itoa(t), strconv.Itoa(c.People[c.Culprit].Traits[t]))
	return true
}

// Suspected: noch auf freiem Fuß und am Leben?
func (g *Game) Suspected(i int) bool {
	st := g.S.World.Story
	return !slices.Contains(st.Dead, i) && !slices.Contains(st.Wrong, i)
}

func (g *Game) crimeAct() string {
	st := g.S.World.Story
	switch {
	case st.Side == sideHunt && g.BossDown(g.DenPlace()):
		return "k_ende"
	case st.Side == sideHunt:
		return "k_jagd"
	case st.Clues >= 2 || len(st.Asked) >= 2:
		return "k_spuren"
	}
	return "k_tat"
}

// NextSuspect: nächste noch nicht verhörte Person, die nähere zuerst (−1: keine).
func (g *Game) NextSuspect(c *Case) int {
	best, bd := -1, 0
	for i, p := range c.People {
		if !g.Suspected(i) || slices.Contains(g.S.World.Story.Asked, i) {
			continue
		}
		pl := g.W.Places[p.Home]
		if d := Dist(g.S.Pos, Point{X: pl.X, Y: pl.Y}); best < 0 || d < bd {
			best, bd = i, d
		}
	}
	return best
}

func (g *Game) crimeGoal() int {
	switch g.crimeAct() {
	case "k_ende":
		return -1
	case "k_jagd":
		return g.DenPlace()
	case "k_spuren":
		if g.S.World.Story.Clues < content.StoryPages {
			if i := g.weakestLord(); i >= 0 {
				return i
			}
		}
	}
	c := g.Crime()
	if i := g.NextSuspect(&c); i >= 0 {
		return c.People[i].Home
	}
	return -1
}

// DenPlace: Versteck des enttarnten Täters (−1: noch keins).
func (g *Game) DenPlace() int {
	if g.S.World.Story.Side != sideHunt {
		return -1
	}
	return g.S.World.Story.Den
}

// QuestionState: kann man Person i jetzt verhören? Leer, wenn ja, sonst der
// Grund: "done" (redet schon), "away" (woanders), "today" (schweigt bis morgen).
func (g *Game) QuestionState(c *Case, i int) string {
	switch {
	case slices.Contains(g.S.World.Story.Asked, i):
		return "done"
	case g.settlementHere() != c.People[i].Home:
		return "away"
	}
	if d, ok := g.S.World.Talked["v"+strconv.Itoa(i)]; ok && d == g.Day() {
		return "today"
	}
	return ""
}

// Hunting: der Täter ist enttarnt und auf der Flucht.
func (g *Game) Hunting() bool { return g.S.World.Story.Side == sideHunt }

// Question: Person i verhören (nur in ihrer Siedlung, einmal am Tag). Gelingt
// die Probe auf Charisma nicht, schweigt sie bis morgen.
func (g *Game) Question(i int) bool {
	c := g.Crime()
	st := &g.S.World.Story
	if i < 0 || i >= Suspects || st.Side != "" || !g.Suspected(i) || slices.Contains(st.Asked, i) || g.settlementHere() != c.People[i].Home {
		return false
	}
	key := "v" + strconv.Itoa(i)
	if d, ok := g.S.World.Talked[key]; ok && d == g.Day() {
		return false
	}
	g.talked(key, g.Day())
	g.S.Turn++
	r := g.talkRng(0x7e2 + uint64(i))
	if g.S.Hero.Effect("rumours") == 0 && dice.D(r, 20)+g.S.Hero.talk() < 9 {
		g.log(EvAskedNo, c.People[i].Name, "")
		g.pass(30)
		return true
	}
	st.Asked = append(st.Asked, i)
	g.log(EvAsked, c.People[i].Name, "")
	g.xp(int64(20+5*g.S.Hero.Level), "asked")
	g.pass(30)
	g.storyCheck()
	return true
}

// Accuse: Person i anklagen, in ihrer Siedlung und für immer.
func (g *Game) Accuse(i int) bool {
	c := g.Crime()
	st := &g.S.World.Story
	if i < 0 || i >= Suspects || st.Side != "" || !g.Suspected(i) || g.settlementHere() != c.People[i].Home {
		return false
	}
	if st.Clues < CluesToAccuse {
		g.log(EvAccuseNo, "", "")
		return true
	}
	p := c.People[i]
	if i != c.Culprit {
		st.Wrong = append(st.Wrong, i)
		g.addRep(g.PlaceFaction(p.Home), -15)
		g.log(EvHanged, p.Name, "")
		g.chronicle(EvHanged, p.Name, g.S.Hero.Name)
		return true
	}
	st.Side, st.Den = sideHunt, g.pickDen(p.Home)
	g.lords = nil // im Versteck sitzt jetzt jemand anderes
	g.log(EvUnmasked, p.Name, g.W.Places[st.Den].Name)
	g.chronicle(EvUnmasked, p.Name, g.S.Hero.Name)
	g.xp(int64(100+30*g.S.Hero.Level), "unmasked")
	g.storyCheck()
	return true
}

// pickDen: nächste Gruft, deren Herr noch lebt, sonst der fernste Turm.
func (g *Game) pickDen(from int) int {
	best, bd := g.FinalTower(), 1<<30
	for i, pl := range g.W.Places {
		if g.CryptDepth(i) == 0 || g.BossDown(i) || i == g.FinalTower() {
			continue
		}
		if d := Dist(Point{X: pl.X, Y: pl.Y}, Point{X: g.W.Places[from].X, Y: g.W.Places[from].Y}); d < bd {
			best, bd = i, d
		}
	}
	return best
}

// crimePass: alle zwölf Tage stirbt jemand, der es nicht war.
func (g *Game) crimePass() {
	st := &g.S.World.Story
	if st.Side != "" || len(st.Dead) >= (g.Day()-st.Day)/murderEvery {
		return
	}
	c := g.Crime()
	var left []int
	for i := range c.People {
		if i != c.Culprit && g.Suspected(i) {
			left = append(left, i)
		}
	}
	if len(left) == 0 {
		return
	}
	i := left[splitmix(st.Roll^uint64(len(st.Dead)+1))%uint64(len(left))]
	st.Dead = append(st.Dead, i)
	g.log(EvMurder, c.People[i].Name, "")
}

// MurderDay: Tag des nächsten Mordes (0: keiner mehr).
func (g *Game) MurderDay() int {
	st := g.S.World.Story
	if st.Side != "" {
		return 0
	}
	return st.Day + (len(st.Dead)+1)*murderEvery
}

func (g *Game) crimeEnding() string {
	st := g.S.World.Story
	switch {
	case len(st.Wrong) > 0:
		return "k_blut"
	case len(st.Dead) > 1:
		return "k_spaet"
	}
	return "k_recht"
}

// crimeKey: ↑↓ wählen, Enter verhören, a (zweimal) anklagen.
func (g *Game) crimeKey(k, confirm string) bool {
	ui := &g.S.UI
	switch k {
	case "enter", "space":
		return g.Question(ui.Sel) || confirm != ""
	case "a":
		c := g.Crime()
		if ui.Sel < 0 || ui.Sel >= Suspects || !g.Suspected(ui.Sel) || g.S.World.Story.Side != "" || g.settlementHere() != c.People[ui.Sel].Home {
			return confirm != ""
		}
		if want := "accuse" + strconv.Itoa(ui.Sel); g.S.World.Story.Clues >= CluesToAccuse && confirm != want {
			ui.Confirm = want
			return true
		}
		return g.Accuse(ui.Sel)
	}
	return confirm != ""
}
