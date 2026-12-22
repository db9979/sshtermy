package game

import (
	"context"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Durchspiel-Prüfung: Ein Testspieler spielt jede Hauptgeschichte bis zum
// Ende, mit Wegen, Aufträgen, Ausrüstung, Tränken und Rückzügen, wie es ein
// geduldiger Mensch täte. So fallen Strecken auf, die zu schwer sind oder in
// denen lange nichts geschieht.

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
	low         [6]int
}

// player: der Testspieler und sein Plan.
type player struct {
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
	quiet  int
	low    [6]int // Tode: in der Gruft, im Freien; mit wenig Mana, wenig Leben, sonst; Endgegner
	start  [2]int // Leben und Kraft zu Kampfbeginn in Prozent
}

func (p *player) key(k string) bool {
	p.res.keys++
	if !p.g.InBattle() {
		p.quiet++
	}
	return p.g.Key(k)
}

// event: es ist etwas geschehen, die Durststrecke endet.
func (p *player) event(what string) {
	if p.quiet > p.res.dry {
		p.res.dry, p.res.dryAt = p.quiet, fmt.Sprintf("vor %s (Stufe %d, %s)", what, p.g.S.Hero.Level, p.g.Act())
	}
	p.quiet = 0
}

// grow: Punkte ausgeben, bessere Stücke anlegen, den Rest verkaufen, Tränke
// kaufen (nur in Siedlungen).
func (p *player) grow() {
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
	for price := g.BuyPrice(pot); pots < 5 && h.Salt >= price; pots++ {
		h.Salt -= price
		h.addItem(pot)
	}
	if b := g.CurrentBoard(); b != nil {
		for len(b.Offers) > 0 && len(g.S.Quests) < MaxQuests {
			g.takeQuest(0)
		}
	}
}

func (p *player) potion() bool {
	for i, it := range p.g.S.Hero.Inv {
		if it.Base == "heiltrank" {
			p.g.Use(i)
			return true
		}
	}
	return false
}

// goal: Ort, zu dem es als Nächstes geht, und die Stufe, die er verlangt.
func (p *player) goal() (int, int) {
	g := p.g
	i := g.StoryGoal()
	if g.Deep() {
		return g.Camp(), 0 // üben kann man hier nur unten
	}
	if i < 0 {
		return -1, 0
	}
	lvl := 1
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
	return i, max(lvl, p.need[i])
}

// errand: Ziel zum Üben: Aufträge, sonst der nächste neue Ort.
func (p *player) errand() int {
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

// walk: Weg zum Ort i über Land planen (der Testspieler kennt die Karte).
func (p *player) walk(i int) bool {
	g := p.g
	to := Point{X: g.W.Places[i].X, Y: g.W.Places[i].Y}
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
		p.at, p.dest = g.S.Pos, i
		return true
	}
	return false
}

// follow: einen Schritt des Plans gehen.
func (p *player) follow() {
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
func (p *player) crypt() {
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
			case !p.tired && t == CChest:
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

func (p *player) cryptTo(to Point) {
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
func (p *player) arrive(i int) {
	g := p.g
	p.tries[i]++
	p.res.keys += 3 // Menü öffnen, wählen, bestätigen
	switch {
	case g.CryptDepth(i) > 0:
		p.tired = false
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
func (p *player) solve(i int) {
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
func (p *player) choose() {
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
	case TaleWinter:
		g.LightEmber()
	}
}

// accuse: Ziel im Krimi, wenn der Fall klar ist.
func (p *player) accuse() int {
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

// play: ein Lauf bis zum Ende der Geschichte oder most Tasten.
func play(t testing.TB, sd seed.Seed, tale, class string, hard, most int) playResult {
	g, err := New(context.Background(), sd, Lenient, world.Medium, t0)
	if err != nil {
		t.Fatal(err)
	}
	if !g.ChooseTale(tale, hard) {
		t.Fatal("ChooseTale", tale)
	}
	cl, _ := content.Get().Class(class)
	base := [6]int{10, 10, 12, 10, 10, 10}
	for i, a := range cl.Primary {
		base[AttrIndex(a)] = []int{15, 14}[min(i, 1)]
	}
	h, err := NewHero("Testa", "mensch", class, "koehlerkind", base, true)
	if err != nil || !g.SetHero(h, Lenient) {
		t.Fatal(class, err)
	}
	p := &player{g: g, r: rand.New(rand.NewPCG(sd.Value(), 0x91a)), dest: -1, tries: map[int]int{}, need: map[int]int{},
		res: playResult{tale: tale, class: class, killers: map[string]int{}}}
	lvl, bosses, kills, visited := 0, 0, 0, 0
	inFight := false
	for p.res.keys < most && !g.Won() && p.res.stuck == "" {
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

// TestPlaythrough: jede Geschichte ist mit jeder Art Held zu Ende zu bringen,
// ohne Todesserien, ohne dass die Kraft in Grüften ausgeht und ohne lange
// Strecken, auf denen nichts geschieht. PLAY=2 spielt jede Klasse zweimal und
// zeigt jeden Lauf, TALE=hinab nur diese Geschichte.
func TestPlaythrough(t *testing.T) {
	if testing.Short() || raceBuild {
		t.Skip("lange Simulation")
	}
	n, _ := strconv.Atoi(os.Getenv("PLAY"))
	only := os.Getenv("TALE")
	var jobs []func() playResult
	sr := rand.New(rand.NewPCG(5, 5))
	for k, tl := range []string{TaleSalt, TaleWinter, TaleCrime, TaleWar, TaleDeep, TaleBlood} {
		for i, cl := range content.Get().Classes {
			for range max(1, n) {
				sd := seed.Random(sr)
				if only != "" && only != tl || n == 0 && (i+k)%3 != 0 {
					continue
				}
				jobs = append(jobs, func() playResult { return play(t, sd, tl, cl.ID, HardNormal, 40000) })
			}
		}
	}
	out := make([]playResult, len(jobs))
	var wg sync.WaitGroup
	gate := make(chan struct{}, 4)
	for i, j := range jobs {
		wg.Go(func() { gate <- struct{}{}; out[i] = j(); <-gate })
	}
	wg.Wait()
	type total struct {
		runs, deaths, keys, level int
		low                       [6]int
	}
	sum := map[string]total{}
	for _, r := range out {
		for _, k := range []string{r.class, "= " + r.tale} {
			s := sum[k]
			s.runs, s.deaths, s.keys, s.level = s.runs+1, s.deaths+r.deaths, s.keys+r.keys, s.level+r.level
			for i, n := range r.low {
				s.low[i] += n
			}
			sum[k] = s
		}
		if !r.won {
			t.Errorf("%s mit %s nicht zu Ende: Stufe %d, Tag %d, %d Tode %v, %s", r.tale, r.class, r.level, r.day, r.deaths, r.killers, r.stuck)
		}
		if r.dry > 600 {
			t.Errorf("%s mit %s: %d Tasten ohne Ereignis %s", r.tale, r.class, r.dry, r.dryAt)
		}
		if n > 0 {
			t.Logf("%-7s %-12s Tag %3d Stufe %2d Tasten %5d Kämpfe %3d Tode %2d Aufträge %2d öde %4d %s %v | %s", r.tale, r.class, r.day, r.level, r.keys, r.fights, r.deaths, r.quests, r.dry, r.dryAt, r.killers, strings.Join(r.marks, " "))
		}
	}
	for _, k := range slices.Sorted(maps.Keys(sum)) {
		s := sum[k]
		t.Logf("%-14s je Lauf %.1f Tode, %d Tasten, Stufe %d; Tode Gruft/frei %d/%d, wenig Kraft/wenig Leben/sonst/Endgegner %v",
			k, float64(s.deaths)/float64(s.runs), s.keys/s.runs, s.level/s.runs, s.low[0], s.low[1], s.low[2:])
		if k[0] != '=' {
			continue
		}
		if s.deaths > 7*s.runs {
			t.Errorf("%s: %d Tode in %d Läufen", k, s.deaths, s.runs)
		}
		if s.low[2] > s.runs {
			t.Errorf("%s: %d Tode, weil Mana fehlte", k, s.low[2])
		}
	}
}

// TestCryptRest: Rasten im Gewölbe bringt Leben und Mana zurück, solange
// niemand zusieht, und kostet Zeit und Fackel.
func TestCryptRest(t *testing.T) {
	g := taleGame(t, s1, TaleSalt, HardNormal)
	for i := range g.W.Places {
		if g.W.Places[i].Kind == world.Ruin {
			g.goTo(i)
			break
		}
	}
	if g.Key(">"); !g.InCrypt() {
		t.Fatal("keine Gruft")
	}
	c, h := g.S.Crypt, &g.S.Hero
	mob := Mob{Enemy: "ratte", X: c.Pos.X + 2, Y: c.Pos.Y}
	c.Mobs = nil
	h.HP, h.SP, g.S.Light = 3, 1, 10
	m := g.S.Minute
	g.Key(".")
	if h.HP != 4 || h.SP != 3 || g.S.Light != 9 || g.S.Minute != m+10 {
		t.Errorf("nach dem Rasten: Leben %d, Ausdauer %d, Licht %d, %d Minuten", h.HP, h.SP, g.S.Light, g.S.Minute-m)
	}
	c.Mobs, c.Calm = []Mob{mob}, 5
	if !g.CryptVisible(mob.X, mob.Y) {
		t.Skip("kein Platz neben der Treppe")
	}
	g.Key(".")
	if h.HP != 4 {
		t.Error("Rasten vor den Augen eines Gegners")
	}
}
