package game

import (
	"context"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Testspieler: spielt eine Welt von allein, mit Wegen, Aufträgen, Ausrüstung,
// Tränken und Rückzügen, wie es ein geduldiger Mensch täte. Er prüft die
// eingebauten Geschichten (TestPlaythrough) und eigene Abenteuer (trial.go).

// playResult: ein durchgespielter Lauf.
type playResult struct {
	tale, class string
	won         bool
	keys        int // Tastendrücke insgesamt
	fights      int
	deaths      int
	day, level  int
	quests      int
	dry         int // längste Strecke in Tasten ohne nennenswertes Ereignis (ohne Kampf)
	dryAt       string
	marks       []string // Akt@Stufe/Tag/Tasten
	killers     map[string]int
	stuck       string
	parts       []TrialPart
	low         [6]int
}

// pilot: der Testspieler und sein Plan.
type pilot struct {
	g      *Game
	r      *rand.Rand
	res    playResult
	plan   []string // Tasten bis zum Ziel
	at     Point    // wo der Plan weitergeht
	dest   int
	act    string
	tries  map[int]int // Anläufe je Ort
	need   map[int]int // Stufe, die ein Ort nach Niederlagen verlangt
	under  bool        // der letzte Kampf war in einer Gruft
	scared bool        // Rasten ging gerade nicht
	tired  bool        // auf dem Weg hinaus, um zu rasten
	full   bool        // für den Schatz ist kein Platz mehr
	quiet  int
	low    [6]int // Tode: in der Gruft, im Freien; mit wenig Mana, wenig Leben, sonst; Endgegner
	start  [2]int // Leben und Kraft zu Kampfbeginn in Prozent
}

func (p *pilot) key(k string) bool {
	p.res.keys++
	if !p.g.InBattle() {
		p.quiet++
	}
	return p.g.Key(k)
}

// event: es ist etwas geschehen, die Durststrecke endet.
func (p *pilot) event(what string) {
	if p.quiet > p.res.dry {
		p.res.dry, p.res.dryAt = p.quiet, fmt.Sprintf("vor %s (Stufe %d, %s)", what, p.g.S.Hero.Level, p.g.Act())
	}
	p.quiet = 0
}

// grow: Punkte ausgeben, bessere Stücke anlegen, den Rest verkaufen, Tränke
// kaufen (nur in Siedlungen).
func (p *pilot) grow() {
	g, h := p.g, &p.g.S.Hero
	for h.AttrPts > 0 && h.SpendAttr(AttrIndex(h.class().Primary[0])) {
	}
	c := content.Get()
	for _, tr := range h.class().Trees {
		for _, t := range c.TreeTalents(tr) {
			h.Learn(t.ID)
		}
	}
	for i := 0; i < len(h.Inv); i++ {
		if v, ok := g.Judge(h.Inv[i]); ok && v.Total > 0 && !h.Locked(h.Inv[i]) {
			n := len(h.Inv)
			if g.Equip(i); len(h.Inv) < n {
				i = -1
			}
		}
	}
	if g.settlementHere() < 0 {
		return
	}
	pots := 0
	for i := 0; i < len(h.Inv); i++ {
		it := h.Inv[i]
		if it.Base == "heiltrank" {
			pots += it.Count()
		} else if !it.BaseOf().IsUse() {
			h.Salt += g.SellPrice(it)
			h.Inv = slices.Delete(h.Inv, i, i+1)
			i--
		}
	}
	pot := newItem("heiltrank", 0, 1)
	save := 0 // was die Geschichte verlangt, bleibt im Beutel
	if s := g.OwnStep(); s != nil && s.Goal == adventure.GoalDeliver {
		save = s.N
	}
	for price := g.BuyPrice(pot); pots < 5 && h.Salt >= price+save; pots++ {
		h.Salt -= price
		h.addItem(pot)
	}
	if b := g.CurrentBoard(); b != nil {
		for len(b.Offers) > 0 && len(g.S.Quests) < MaxQuests {
			g.takeQuest(0)
		}
	}
}

func (p *pilot) potion() bool {
	for i, it := range p.g.S.Hero.Inv {
		if it.Base == "heiltrank" {
			p.g.Use(i)
			return true
		}
	}
	return false
}

// goal: Ort, zu dem es als Nächstes geht, und die Stufe, die er verlangt.
// Nach Niederlagen wächst sie.
func (p *pilot) goal() (int, int) {
	i, lvl := p.next()
	if i < 0 || p.g.Deep() {
		return i, 0 // in der Tiefe kann man nur unten üben
	}
	return i, max(lvl, p.need[i])
}

// next: der nächste Ort und die Stufe dessen, der dort wartet (0: niemand).
func (p *pilot) next() (int, int) {
	g := p.g
	i := g.StoryGoal()
	if s := g.OwnStep(); s != nil && g.Tale() == TaleOwn {
		switch {
		case s.Goal == adventure.GoalHunt:
			return p.lair(s.Enemy), 0
		case s.Goal == adventure.GoalDeliver && g.S.Hero.Salt < s.N:
			return -1, 0 // erst das Salz verdienen
		}
	}
	if g.Deep() {
		return g.Camp(), 0
	}
	if i < 0 {
		return -1, 0
	}
	lvl := 0
	switch {
	case g.Tale() == TaleWar && i != g.FinalTower():
		lvl = g.GarrisonLevel(g.WarIndex(i))
	case g.Tale() == TaleBlood && i != g.FinalTower():
		lvl = DuelLevel(g.Echo().Won + 1)
	case g.CryptDepth(i) > 0:
		if e, ok := g.BossOf(i); ok {
			lvl = e.Level
		}
	}
	return i, lvl
}

// errand: Ziel zum Üben: Aufträge, sonst der nächste neue Ort.
func (p *pilot) errand() int {
	g := p.g
	best, bd := -1, 1<<30
	try := func(i, bonus int) {
		if i < 0 || i == g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y) || p.tries[1000+i] > 2 {
			return
		}
		if d := Dist(g.S.Pos, Point{X: g.W.Places[i].X, Y: g.W.Places[i].Y}) - bonus; d < bd {
			best, bd = i, d
		}
	}
	for _, q := range g.S.Quests {
		if q.Stage == 1 {
			try(q.Giver, 40)
		} else {
			try(q.Place, 40)
		}
	}
	for i := range g.W.Places {
		if !slices.Contains(g.S.World.Visited, i) {
			try(i, 0)
		}
	}
	if best < 0 {
		ss := g.settlements()
		best = ss[p.r.IntN(len(ss))]
	}
	return best
}

// lair: Gruft, in der Gegner der Art id hausen (−1: er lebt im Freien).
func (p *pilot) lair(id string) int {
	g := p.g
	if e, _ := content.Get().Enemy(id); !slices.Contains(e.Biomes, "gruft") {
		return -1
	}
	best, bd := -1, 1<<30
	for i := range g.W.Places {
		if g.CryptDepth(i) == 0 || i == g.FinalTower() {
			continue
		}
		if d := Dist(g.S.Pos, Point{X: g.W.Places[i].X, Y: g.W.Places[i].Y}) + 60*p.tries[i]; d < bd {
			best, bd = i, d
		}
	}
	return best
}

// stalk: ein Feld in der Heimat des Gesuchten, nicht zu weit weg.
func (p *pilot) stalk() (Point, bool) {
	g := p.g
	s := g.OwnStep()
	if s == nil || g.Tale() != TaleOwn || s.Goal != adventure.GoalHunt {
		return Point{}, false
	}
	e, _ := content.Get().Enemy(s.Enemy)
	for try := range 400 {
		r := 6 + try/8
		q := Point{X: g.S.Pos.X + p.r.IntN(2*r+1) - r, Y: g.S.Pos.Y + p.r.IntN(2*r+1) - r}
		if q != g.S.Pos && g.W.In(q.X, q.Y) && g.canStep(q) && g.W.PlaceAt(q.X, q.Y) < 0 && slices.Contains(e.Biomes, biomeKey(g.W.At(q.X, q.Y).Biome)) {
			return q, true
		}
	}
	return Point{}, false
}

// walk: Weg zum Ort i über Land planen (der Testspieler kennt die Karte).
func (p *pilot) walk(i int) bool {
	p.dest = i
	return p.walkTo(Point{X: p.g.W.Places[i].X, Y: p.g.W.Places[i].Y})
}

func (p *pilot) walkTo(to Point) bool {
	g := p.g
	for _, climb := range []bool{false, true} {
		prev := map[Point]Point{g.S.Pos: g.S.Pos}
		queue := []Point{g.S.Pos}
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			if cur == to {
				break
			}
			for _, d := range stepOrder {
				n := Point{X: cur.X + d.X, Y: cur.Y + d.Y}
				if _, ok := prev[n]; ok || !g.W.In(n.X, n.Y) || !g.canStep(n) || !climb && n != to && g.W.At(n.X, n.Y).Biome == world.Mount {
					continue
				}
				prev[n] = cur
				queue = append(queue, n)
			}
		}
		if _, ok := prev[to]; !ok {
			continue
		}
		p.plan = p.plan[:0]
		for q := to; q != g.S.Pos; q = prev[q] {
			w := prev[q]
			p.plan = append(p.plan, stepKeys[Point{X: q.X - w.X, Y: q.Y - w.Y}])
		}
		slices.Reverse(p.plan)
		p.at = g.S.Pos
		return true
	}
	return false
}

// follow: einen Schritt des Plans gehen.
func (p *pilot) follow() {
	g := p.g
	k := p.plan[0]
	from := g.S.Pos
	p.key(k)
	if g.S.UI.Confirm != "" {
		p.key(k)
	}
	d := dirs[k]
	if g.S.Pos == (Point{X: from.X + d.X, Y: from.Y + d.Y}) {
		p.plan = p.plan[1:]
	} else if g.S.Pos != from {
		p.plan = nil
	} else if p.r.IntN(20) == 0 {
		p.plan = nil // Hindernis: neu planen
	}
}

// crypt: in der Gruft: zur Treppe, zum Herrn, oder hinaus zum Rasten.
func (p *pilot) crypt() {
	g, h, c := p.g, &p.g.S.Hero, p.g.S.Crypt
	if !p.scared && (h.HP*10 < h.MaxHP()*8 || h.MaxMP() > 0 && h.MP*10 < h.MaxMP()*7) {
		n := h.HP + h.MP
		p.key(".")
		p.scared = !g.InBattle() && h.HP+h.MP <= n // jemand sieht zu: weiter
		return
	}
	p.scared = false
	if h.HP*2 < h.MaxHP() && !p.tired && !p.potion() {
		p.tired = true
	}
	var to Point
	ok := false
	for y := range CryptH {
		for x := range CryptW {
			switch t := g.CryptAt(x, y); {
			case p.tired && t == CUp, !p.tired && (t == CDown || t == CAltar):
				to, ok = Point{X: x, Y: y}, true
			case !p.tired && (t == CChest || t == CPlinth && !g.HoardDone() && !p.full):
				if q := (Point{X: x, Y: y}); g.CryptSeen(x, y) {
					p.cryptTo(q)
					return
				}
			}
		}
	}
	if !ok {
		p.key(".")
		return
	}
	if !p.tired && g.CryptAt(to.X, to.Y) == CAltar {
		boss := false
		for _, m := range c.Mobs {
			boss = boss || m.Boss
		}
		if !boss {
			p.tired = true // hier ist nichts mehr zu tun
			return
		}
	}
	p.cryptTo(to)
}

// hoard: der Schatz, der am meisten bringt, sonst das Zauberbuch.
func (p *pilot) hoard() {
	g := p.g
	best, bestV := 0, -1000
	for i, it := range g.Hoard().Items {
		v, ok := g.Judge(it)
		if !ok {
			v.Total = 5
		}
		if v.Total > bestV {
			best, bestV = i, v.Total
		}
	}
	g.S.UI.Sel = best
	p.key("enter")
	p.full = !g.HoardDone()
}

func (p *pilot) cryptTo(to Point) {
	g, c := p.g, p.g.S.Crypt
	if c.Pos == to {
		if t := g.CryptAt(to.X, to.Y); t == CUp {
			p.key("<")
		} else {
			p.key(">")
		}
		return
	}
	prev := map[Point]Point{to: to}
	queue := []Point{to}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, d := range stepOrder {
			n := Point{X: cur.X + d.X, Y: cur.Y + d.Y}
			if _, ok := prev[n]; ok || g.CryptAt(n.X, n.Y) == CWall {
				continue
			}
			if t := g.CryptAt(n.X, n.Y); n != c.Pos && (t == CUp || t == CDown) {
				continue
			}
			prev[n] = cur
			queue = append(queue, n)
		}
	}
	q, ok := prev[c.Pos]
	if !ok {
		p.key(".")
		return
	}
	p.key(stepKeys[Point{X: q.X - c.Pos.X, Y: q.Y - c.Pos.Y}])
}

// act: am Ziel handeln.
func (p *pilot) arrive(i int) {
	g := p.g
	p.tries[i]++
	p.res.keys += 3 // Menü öffnen, wählen, bestätigen
	switch {
	case g.OwnCanGive():
		g.ownKey("enter", "")
	case g.CryptDepth(i) > 0:
		p.tired, p.full = false, false
		p.key(">")
		if !g.InCrypt() {
			p.res.stuck = "Tor zu: " + g.W.Places[i].Name
		}
	case g.Tale() == TaleWar:
		g.Storm()
	case g.Tale() == TaleBlood:
		g.Duel()
	case g.Tale() == TaleCrime:
		p.solve(i)
	}
}

// solve: verhören und anklagen, sobald nur eine Person übrig ist.
func (p *pilot) solve(i int) {
	g := p.g
	c := g.Crime()
	for k := range c.People {
		if c.People[k].Home == i && g.QuestionState(&c, k) == "today" {
			for range 24 * 6 { // morgen noch einmal fragen
				if !g.InBattle() && g.S.Death == nil {
					p.key(".")
				}
			}
		}
		g.Question(k)
	}
}

// choose: Entscheidungen der Geschichte, wo immer man steht.
func (p *pilot) choose() {
	g := p.g
	switch g.Tale() {
	case TaleSalt:
		if g.Act() == "wahl" {
			ss := content.Get().Saga.Sides
			g.ChooseSide(ss[p.r.IntN(len(ss))].Faction)
		}
	case TaleWar:
		if g.Banner() == "" {
			g.ChooseBanner(Banners[p.r.IntN(len(Banners))])
		}
	case TaleOwn:
		if n := len(g.OwnOptions()); n > 0 {
			g.S.UI.Sel = p.r.IntN(n)
			g.ownKey("enter", "own"+strconv.Itoa(g.S.UI.Sel))
		}
	case TaleWinter:
		g.LightEmber()
	}
}

// accuse: Ziel im Krimi, wenn der Fall klar ist.
func (p *pilot) accuse() int {
	g := p.g
	if g.Tale() != TaleCrime || g.Hunting() || g.S.World.Story.Clues < CluesToAccuse {
		return -1
	}
	c := g.Crime()
	var left []int
	for _, k := range c.fit(g.S.World.Story.Clues) {
		if g.Suspected(k) {
			left = append(left, k)
		}
	}
	if len(left) != 1 {
		return -1
	}
	home := c.People[left[0]].Home
	if g.settlementHere() == home {
		g.Accuse(left[0])
	}
	return home
}

// newPilot setzt einen Helden der Klasse in die Welt, wie ihn ein Neuling
// anlegen würde.
func newPilot(g *Game, class string, seed uint64) (*pilot, error) {
	cl, _ := content.Get().Class(class)
	base := [6]int{10, 10, 12, 10, 10, 10}
	for i, a := range cl.Primary {
		base[AttrIndex(a)] = []int{15, 14}[min(i, 1)]
	}
	h, err := NewHero("Testa", "mensch", class, "koehlerkind", base, true)
	if err != nil {
		return nil, err
	}
	if !g.SetHero(h, Lenient) {
		return nil, fmt.Errorf("held %s passt nicht", class)
	}
	return &pilot{g: g, r: rand.New(rand.NewPCG(seed, 0x91a)), dest: -1, tries: map[int]int{}, need: map[int]int{},
		res: playResult{tale: g.Tale(), class: class, killers: map[string]int{}}}, nil
}

// run: ein Lauf bis zum Ende der Geschichte oder most Tasten.
func (p *pilot) run(ctx context.Context, most int) playResult {
	g := p.g
	lvl, bosses, kills, visited := 0, 0, 0, 0
	inFight := false
	for p.res.keys < most && !g.Won() && p.res.stuck == "" && ctx.Err() == nil {
		hero := &g.S.Hero
		if g.S.Death != nil {
			p.res.deaths++
			if p.under {
				p.low[0]++
			} else {
				p.low[1]++
			}
			switch e, _ := content.Get().Enemy(g.S.Death.CauseArg); {
			case e.Final:
				p.low[5]++
			case p.start[1] < 35:
				p.low[2]++
			case p.start[0] < 60:
				p.low[3]++
			default:
				p.low[4]++
			}
			p.res.killers[g.S.Death.CauseArg]++
			if n := len(p.res.parts); n > 0 {
				p.res.parts[n-1].Deaths++
				p.res.parts[n-1].killers[g.S.Death.CauseArg]++
			}
			if i, _ := p.goal(); i >= 0 && Dist(g.S.Pos, g.W.Start) >= 0 {
				p.need[i] = min(max(p.need[i], hero.Level)+1, 14)
			}
			p.plan, p.tired = nil, false
			g.S.Death, g.S.UI.Screen = nil, ""
			p.event("Tod")
			continue
		}
		if a := g.Act(); a != p.act {
			p.act = a
			p.event(a)
			_, need := p.next()
			p.res.parts = append(p.res.parts, TrialPart{Act: a, Level: hero.Level, Need: need, keys: p.res.keys, killers: map[string]int{}})
			p.res.marks = append(p.res.marks, fmt.Sprintf("%s@S%d/T%d/%d", a, hero.Level, g.Day(), p.res.keys))
		}
		if hero.Level != lvl {
			lvl = hero.Level
			p.event("Stufe " + strconv.Itoa(lvl))
			p.grow()
		}
		if hero.Stats.Bosses != bosses || hero.Stats.Visited != visited {
			bosses, visited = hero.Stats.Bosses, hero.Stats.Visited
			p.event("Ort")
		}
		if hero.Stats.Kills != kills {
			kills = hero.Stats.Kills
			p.event("Kampf")
		}
		if g.InBattle() {
			if !inFight {
				p.res.fights++
				p.start = [2]int{hero.HP * 100 / hero.MaxHP(), 100}
				if m := hero.MaxMP(); m > 0 {
					p.start[1] = hero.MP * 100 / m
				}
				p.under = g.InCrypt()
				inFight = true
			}
			n := g.S.Turn
			bossBot(g)
			p.res.keys++
			if g.S.Turn == n && g.InBattle() {
				p.quiet++
				if p.quiet > 3000 {
					p.res.stuck = "Kampf hängt"
				}
			}
			continue
		}
		inFight = false
		if g.S.UI.Help || g.S.UI.Screen != "" {
			was := g.S.UI.Screen
			if d, ok := g.WayNow(); ok && was == ScrWay && g.S.UI.Side == 0 {
				g.S.UI.Sel = pick(g.leadRng(0x3a74), len(d.Opts)) // irgendwas, wie ein Neugieriger
				if p.key("enter"); g.S.UI.Side == 1 {
					continue
				}
			}
			if was == ScrHoard {
				p.hoard()
			}
			if p.key("esc"); g.S.UI.Screen == was && was != "" {
				g.S.UI.Screen = ""
			}
			continue
		}
		if g.InCrypt() {
			p.crypt()
			continue
		}
		if g.S.Town != nil {
			g.S.Town = nil
			p.grow()
			continue
		}
		p.choose()
		if hero.HP*10 < hero.MaxHP()*8 || hero.MaxMP() > 0 && hero.MP*2 < hero.MaxMP() {
			p.key(".")
			continue
		}
		here := g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y)
		if len(p.plan) > 0 && p.at != g.S.Pos {
			p.plan = nil
		}
		if len(p.plan) == 0 {
			p.grow()
			to, need := p.goal()
			if a := p.accuse(); a >= 0 {
				to, need = a, 1
			}
			if q, ok := p.stalk(); ok && to < 0 && p.walkTo(q) {
				p.follow()
				p.at = g.S.Pos
				continue
			}
			if hero.Level < need || to < 0 {
				p.tries[1000+max(here, 0)]++
				to = p.errand()
			} else if to == here {
				p.arrive(to)
				continue
			}
			if !p.walk(to) {
				p.tries[1000+to] = 9
				if i, _ := p.goal(); i == to {
					p.res.stuck = "kein Weg nach " + g.W.Places[to].Name
				}
				continue
			}
		}
		p.follow()
		p.at = g.S.Pos
	}
	p.event("Ende")
	p.res.low = p.low
	p.res.won, p.res.day, p.res.level, p.res.quests = g.Won(), g.Day(), g.S.Hero.Level, g.S.Hero.Stats.Quests
	return p.res
}

// ---------------------------------------------------------------- Kampf

// bossBot spielt wie ein aufmerksamer Mensch: angesagten Angriffen ausweichen,
// bei wenig Leben einen Heiltrank trinken, sonst kämpfen wie simBot.
func bossBot(g *Game) {
	b := g.S.Battle
	h := &g.S.Hero
	hero := b.Units[0].pos()
	danger := map[Point]bool{}
	for _, u := range b.Units[1:] {
		if u.Alive() && u.Wind {
			for _, p := range u.Area {
				danger[p] = true
			}
		}
	}
	if danger[hero] {
		for _, k := range slices.Sorted(maps.Keys(dirs)) { // feste Reihenfolge, sonst würfelt der Test
			d := dirs[k]
			p := Point{X: hero.X + d.X, Y: hero.Y + d.Y}
			if len(k) == 1 && p.X >= 0 && p.Y >= 0 && p.X < ArenaW && p.Y < ArenaH && !danger[p] && Passable(b.At(p.X, p.Y)) && b.At(p.X, p.Y) != TFire && b.UnitAt(p.X, p.Y) < 0 {
				g.Key(k)
				return
			}
		}
	}
	if h.HP*5 < h.MaxHP()*2 {
		for i, it := range h.Inv {
			if it.Base == "heiltrank" {
				g.Use(i)
				return
			}
		}
	}
	simBot(g)
}

// simBot: Spieler mit Zaubern: heilen bei wenig Leben, Schild im Nahkampf,
// Fläche bei Gruppen, sonst der stärkste Schaden in Reichweite.
func simBot(g *Game) {
	b := g.S.Battle
	h := &g.S.Hero
	g.retarget()
	tg := b.Units[b.Target]
	hero := b.Units[0].pos()
	d := Dist(hero, tg.pos())
	near := 0
	for _, u := range b.Units[1:] {
		if u.Alive() && Dist(u.pos(), tg.pos()) <= 1 {
			near++
		}
	}
	can := func(sp content.Spell) bool {
		if !h.CanPay(sp) || b.Cool[sp.ID] > 0 || !sp.InBattle() || sp.Rest && g.RestLeft(sp.ID) > 0 {
			return false
		}
		if sp.Targeted() {
			return d <= h.SpellRange(sp) && (sp.Trick() && b.Sight(hero, tg.pos()) || !sp.Trick() && b.SpellSight(hero, tg.pos()))
		}
		return true
	}
	var best content.Spell
	bestV := 0.0
	for _, sp := range h.KnownSpells() {
		if !can(sp) {
			continue
		}
		v, always := 0.0, false
		switch sp.Kind {
		case "heal", "cleanse":
			if h.HP*10 < h.MaxHP()*4 {
				v = 1000
			}
		case "buff":
			if v = simBuff(g, sp, d); v > 0 {
				always = true
			}
		case "ally":
			v, always = 9, !b.has(0, CondAlly)
			if !always {
				v = 0
			}
		case "nova":
			n := 0
			for _, u := range b.Units[1:] {
				if u.Alive() && Dist(u.pos(), hero) <= sp.Radius {
					n++
				}
			}
			if v = h.SpellAvg(sp) * float64(n); n > 0 && sp.Cond != "" {
				v += 4
			}
		case "counter":
			if tg.Wind {
				v, always = 50, true
			}
		case "curse":
			if tg.Cond[sp.Cond] == 0 && tg.HP > 12 {
				v = 6
			}
		case "flurry":
			n := sp.Amount
			if sp.Radius > 0 {
				n = 1 + near
			}
			v = h.AvgMelee() * float64(n)
		case "blink", "rain":
		case "shield":
			if d <= 1 && b.ShieldT == 0 {
				v = 6
			}
		case "hold":
			if tg.Frozen == 0 && tg.HP > 10 {
				v = 5
			}
		case "weaken":
		case "area":
			v = h.SpellAvg(sp) * float64(near)
		case "chain":
			v = h.SpellAvg(sp) * float64(min(near, 1+sp.Jumps))
		default:
			v = h.SpellAvg(sp)
		}
		if d <= 1 && v < h.AvgMelee()*float64(g.strikes()) && !always && sp.Kind != "heal" && sp.Kind != "shield" {
			continue // daneben lieber zuschlagen
		}
		if v > bestV {
			best, bestV = sp, v
		}
	}
	if g.InForm() && bestV < 1000 {
		bestV = 0 // in Tiergestalt wird gebissen
	}
	if bestV > 0 {
		g.Cast(best.ID)
		return
	}
	if !h.IsCaster() && !g.InForm() && d > 1 && d <= g.RangedReach() && g.HeroSight(hero, tg.pos()) {
		g.heroRanged()
		return
	}
	botStep(g, tg.pos())
}

// simBuff: was dem Testspieler ein Zustand jetzt wert ist.
func simBuff(g *Game, sp content.Spell, d int) float64 {
	b, h := g.S.Battle, &g.S.Hero
	if b.has(0, sp.Cond) || g.InForm() {
		return 0
	}
	switch sp.Cond {
	case CondHidden, CondDark:
		if d <= 2 && h.HP*10 < h.MaxHP()*8 {
			return 60
		}
		return 0
	case CondFrenzy, CondFury, CondTime:
		if d <= 1 || h.IsCaster() && d <= 5 {
			return 70
		}
		return 0
	case CondWolf, CondBear, CondPrimal:
		if d <= 2 {
			return map[string]float64{CondPrimal: 40, CondBear: 30, CondWolf: 20}[sp.Cond]
		}
		return 0
	}
	if d <= 4 {
		return 7
	}
	return 0
}

// botStep: ein Schritt auf to zu.
func botStep(g *Game, to Point) {
	b := g.S.Battle
	hero := b.Units[0].pos()
	next, ok := b.stepToward(b.Units[0], to, false)
	if Dist(hero, to) <= 1 {
		next, ok = to, true
	}
	if !ok {
		g.Key(".")
		return
	}
	for k, d := range dirs {
		if len(k) == 1 && d == (Point{X: next.X - hero.X, Y: next.Y - hero.Y}) {
			g.Key(k)
			return
		}
	}
	g.Key(".")
}
