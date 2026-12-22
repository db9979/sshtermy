package game

import (
	"math/rand/v2"
	"slices"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// „Das eigene Blut“: ein früherer Held des Spielers ist wieder aufgestanden
// und zieht von Siedlung zu Siedlung. Man stellt ihn dreimal zum Zweikampf,
// jedes Mal ist er stärker, danach erwartet er einen im fernsten Turm. Wo er
// zu lange bleibt, sucht er die Leute heim, und das macht ihn stärker.
// Erinnerungen (aus Zweikämpfen, Truhen, von Herren und Chronisten)
// schwächen ihn und entscheiden das Ende.

const (
	EvHaunt     = "haunt"      // Arg: Name, Arg2: heimgesuchte Siedlung
	EvDuel      = "duel"       // Arg: Name, Arg2: der wievielte
	EvDuelWon   = "duel_won"   // Arg: Name, Arg2: der wievielte
	EvMemory    = "memory"     // Arg: Seite (0 …)
	EvGateBlood = "gate_blood" // Arg: Name, noch nicht dreimal gestellt

	// Duels: so oft weicht er aus, bevor er sich im Turm stellt.
	Duels     = 3
	echoStays = 6 // Tage in einer Siedlung
	maxHaunts = 6
)

// Blood: der Wiedergänger, einst ein Held des Spielers.
type Blood struct {
	Name  string `json:"name"`
	Race  string `json:"race"`
	Class string `json:"class"`
	Level int    `json:"level"`
	Place string `json:"place,omitempty"` // wo er fiel oder ging
	Won   int    `json:"won,omitempty"`   // Zweikämpfe, die er verlor
	At    int    `json:"at,omitempty"`    // Siedlung, in der er gerade ist
	Until int    `json:"until,omitempty"` // Tag, an dem er weiterzieht
	Taken int    `json:"taken,omitempty"` // heimgesuchte Siedlungen
}

// BloodOf: Wiedergänger aus einem abgeschlossenen Lauf.
func BloodOf(r Report) *Blood {
	return &Blood{Name: r.Name, Race: r.Race, Class: r.Class, Level: r.Level, Place: r.Place}
}

func (b *Blood) valid() bool {
	_, race := content.Get().Race(b.Race)
	_, class := content.Get().Class(b.Class)
	return race && class && b.Name != ""
}

// SetBlood: wer als Wiedergänger umgeht (nach ChooseTale, vor SetHero).
func (g *Game) SetBlood(b *Blood) {
	if g.NeedsHero() && g.Tale() == TaleBlood && b != nil && b.valid() {
		c := *b
		c.Won, c.At, c.Until, c.Taken = 0, 0, 0, 0
		g.S.World.Story.Blood = &c
	}
}

// beginBlood: ohne bekannten Helden steht jemand Vergessenes auf.
func (g *Game) beginBlood(b *Blood) {
	st := &g.S.World.Story
	if b == nil {
		r := rand.NewPCG(st.Roll, 0xb100d)
		cs := content.Get()
		b = &Blood{Name: SuggestName(r.Uint64(), r.Uint64()), Race: cs.Races[pick(r, len(cs.Races))].ID, Class: cs.Classes[pick(r, len(cs.Classes))].ID, Level: 1}
	}
	st.Blood = b
	b.At = -1
	g.echoMoves()
}

// Echo: der Wiedergänger dieses Laufs (nil: andere Geschichte).
func (g *Game) Echo() *Blood {
	if g.Tale() != TaleBlood {
		return nil
	}
	return g.S.World.Story.Blood
}

// echoMoves: er zieht weiter, in eine der nächsten Siedlungen.
func (g *Game) echoMoves() {
	b := g.Echo()
	from := g.W.Start
	if b.At >= 0 && b.At < len(g.W.Places) {
		from = Point{X: g.W.Places[b.At].X, Y: g.W.Places[b.At].Y}
	}
	home := g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y)
	near := slices.DeleteFunc(g.settlements(), func(i int) bool { return i == b.At || i == home })
	if len(near) == 0 {
		near = g.settlements()
	}
	dist := func(i int) int { return Dist(from, Point{X: g.W.Places[i].X, Y: g.W.Places[i].Y}) }
	slices.SortStableFunc(near, func(x, y int) int { return dist(x) - dist(y) })
	near = near[:min(3, len(near))]
	b.At = near[splitmix(g.S.World.Story.Roll^uint64(b.Won)<<8^uint64(b.Taken)<<16)%uint64(len(near))]
	b.Until = g.Day() + echoStays
	if !g.Found(b.At) { // man spricht überall von ihm
		pl := g.W.Places[b.At]
		g.S.World.Found = append(g.S.World.Found, b.At)
		g.see(pl.X, pl.Y)
	}
}

// bloodPass: bleibt er zu lange, sucht er die Siedlung heim und zieht weiter.
func (g *Game) bloodPass() {
	b := g.Echo()
	if b == nil || b.Won >= Duels || g.Day() < b.Until || g.S.Battle != nil {
		return
	}
	g.log(EvHaunt, b.Name, g.W.Places[b.At].Name)
	b.Taken = min(maxHaunts, b.Taken+1)
	g.echoMoves()
}

// EchoPct: Lebenspunkte des Wiedergängers im Turm in Prozent mehr oder weniger.
func (g *Game) EchoPct() int {
	b := g.Echo()
	if b == nil {
		return 0
	}
	return 5*b.Taken - 6*max(0, len(g.S.World.Story.Pages)-Duels)
}

// CanDuel: steht der Held in der Siedlung, in der er wartet?
func (g *Game) CanDuel() bool {
	b := g.Echo()
	return b != nil && b.Won < Duels && g.settlementHere() == b.At && !g.InBattle()
}

// DuelLevel: Stufe, für die Zweikampf k (1 …) gedacht ist.
func DuelLevel(k int) int { return 3 * k }

// Duel: Zweikampf auf dem Platz der Siedlung.
func (g *Game) Duel() bool {
	if !g.CanDuel() {
		return false
	}
	b := g.Echo()
	e, ok := g.echoEnemy()
	if !ok {
		return false
	}
	g.S.Town, g.S.UI.Screen = nil, ""
	g.log(EvDuel, b.Name, strconv.Itoa(b.Won+1))
	g.echoNext = b.Won + 1
	return g.battleWith("wiese", e, 1)
}

// echoKind: kämpft wie die Klasse, die er einmal war.
func echoKind(class string) string {
	c, _ := content.Get().Class(class)
	switch c.Attack.Ranged.Kind {
	case "spell":
		return "blut_zauber"
	case "bow":
		return "blut_bogen"
	}
	return "blut_klinge"
}

func (g *Game) echoEnemy() (content.Enemy, bool) {
	b := g.Echo()
	if b == nil {
		return content.Enemy{}, false
	}
	return content.Get().Enemy(echoKind(b.Class))
}

// echoed: Werte im Zweikampf k (0: im Turm, volle Kraft).
func echoed(e content.Enemy, k int) content.Enemy {
	if k <= 0 || k > Duels {
		return e
	}
	i := k - 1
	e.HP = e.HP * []int{19, 46, 82}[i] / 100
	e.Hit -= []int{4, 2, 0}[i]
	e.AC -= []int{3, 2, 1}[i]
	e.Dmg.N = []int{1, 1, 2}[i]
	e.Dmg.Bonus = []int{2, 5, 2}[i]
	e.XP = e.XP * int64([]int{5, 14, 26}[i]) / 100
	e.Salt = e.Salt * k / 5
	e.Level, e.Boss, e.Final = DuelLevel(k), false, false
	if k == 1 {
		e.Telegraph = nil
	} else if e.Telegraph != nil {
		t := *e.Telegraph
		t.N = max(1, t.N-1)
		e.Telegraph = &t
	}
	return e
}

// duelWon: er zerfällt zu Salz, lässt eine Erinnerung zurück und kehrt wieder.
func (g *Game) duelWon() {
	b := g.Echo()
	if b == nil || b.Won >= Duels {
		return
	}
	b.Won++
	g.log(EvDuelWon, b.Name, strconv.Itoa(b.Won))
	g.chronicle(EvDuelWon, b.Name, g.S.Hero.Name)
	g.findPage()
	g.gain(rollItem(g.rng, g.S.Hero.Level+1, content.RarRare, content.RarEpic))
	if b.Won < Duels {
		g.echoMoves()
	}
	g.storyCheck()
}

func (g *Game) bloodAct() string {
	b := g.Echo()
	switch {
	case b == nil || b.Won == 0:
		return "b_ruf"
	case g.BossDown(g.FinalTower()):
		return "b_ende"
	case b.Won >= Duels:
		return "b_grab"
	}
	return "b_jagd"
}

func (g *Game) bloodGoal() int {
	switch g.bloodAct() {
	case "b_ende":
		return -1
	case "b_grab":
		return g.FinalTower()
	}
	if b := g.Echo(); b != nil {
		return b.At
	}
	return -1
}

func (g *Game) bloodEnding() string {
	switch b, n := g.Echo(), len(g.S.World.Story.Pages); {
	case n >= content.StoryPages && b.Taken < 3:
		return "b_frieden"
	case n > Duels:
		return "b_abschied"
	}
	return "b_kreis"
}

// sanitizeBlood: nach dem Laden.
func (g *Game) sanitizeBlood() {
	st := &g.S.World.Story
	if g.Tale() != TaleBlood {
		st.Blood = nil
		return
	}
	if g.NeedsHero() {
		return
	}
	b := st.Blood
	if b == nil || !b.valid() {
		g.beginBlood(nil)
		return
	}
	b.Won, b.Taken = min(max(b.Won, 0), Duels), min(max(b.Taken, 0), maxHaunts)
	if !slices.Contains(g.settlements(), b.At) {
		b.At = -1
		g.echoMoves()
	}
}
