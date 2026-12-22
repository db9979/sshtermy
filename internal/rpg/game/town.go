package game

import (
	"math/rand/v2"
	"slices"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/dice"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Lebendige Welt (Meilenstein 10a, Dominik: „begehbare Ortspläne“): Enter
// in einem Dorf oder einer Stadt öffnet den Ortsplan. Dort stehen benannte
// Leute vor ihren Häusern; wer sie anspricht, hört Gerüchte, erfährt etwas
// über den König und bekommt ihre Dienste. Der Plan entsteht aus Seed und
// Ort und wird nie gespeichert, nur der Besuch (TownVisit).

// Arten im Protokoll.
const (
	EvTownIn  = "town_in"  // Arg: Ort
	EvTownOut = "town_out" // Arg: Ort
	EvRumor   = "rumor"    // Arg: Ort, Arg2: Richtung|Felder
	EvRoom    = "room"     // Arg: Salz
	EvDice    = "dice"     // Arg: win/lose, Arg2: Salz
	EvSong    = "song"     // Arg: Name im Grab
	EvTeach   = "teach"    // Arg: Zauber, Arg2: Salz
	EvFence   = "fence"    // Arg: Zahl, Arg2: Salz
	EvTalkNo  = "talk_no"  // Arg: salt, night, week, none, shunned
)

// Kosten der Dienste in Salz.
const (
	RoomCost      = 5
	DiceStake     = 10
	SongCost      = 3
	ChronicleCost = 20
)

// TeachCost: eine Fibel bei der Zauberlehrerin.
func (g *Game) TeachCost() int { return 40 + 10*g.S.Hero.Level }

// Felder eines Ortsplans.
type TTile uint8

const (
	OGrass TTile = iota
	ORoad
	OWall
	ODoor
	OTree
	OBoard // Anschlag
	OWell
	OFloor
)

// Building: Haus im Ortsplan.
type Building struct {
	Kind       string
	X, Y, W, H int
	Door       Point
}

// NPC: eine Person.
type NPC struct {
	Name, Role string
	X, Y       int
	Night      bool // auch nachts draußen (Wache, Wirt, Barde, Hehler)
}

// TownPlan: Plan einer Siedlung.
type TownPlan struct {
	Place              int
	W, H               int
	Tiles              []TTile
	Buildings          []Building
	NPCs               []NPC
	Saint, Taboo, Dish int
	Board              Point
	Entry              Point
}

// At: Feld im Plan (außerhalb = Gras).
func (p *TownPlan) At(x, y int) TTile {
	if x < 0 || y < 0 || x >= p.W || y >= p.H {
		return OGrass
	}
	return p.Tiles[y*p.W+x]
}

func (p *TownPlan) set(x, y int, t TTile) {
	if x >= 0 && y >= 0 && x < p.W && y < p.H {
		p.Tiles[y*p.W+x] = t
	}
}

// TownVisit: Besuch im Spielstand.
type TownVisit struct {
	Place int      `json:"place"`
	X     int      `json:"x"`
	Y     int      `json:"y"`
	NPC   int      `json:"npc"`            // Gesprächspartner (−1: keiner)
	Sel   int      `json:"sel,omitempty"`  // gewählte Antwort
	Say   string   `json:"say,omitempty"`  // letzte Antwort: Art
	Var   int      `json:"var,omitempty"`  // Fassung des Textes
	Args  []string `json:"args,omitempty"` // Platzhalter
}

// Plan: Ortsplan der Siedlung i (nil, wenn keine Siedlung).
func (g *Game) Plan(i int) *TownPlan {
	if i < 0 || i >= len(g.W.Places) {
		return nil
	}
	pl := g.W.Places[i]
	if pl.Kind != world.Village && pl.Kind != world.Town {
		return nil
	}
	if g.plans == nil {
		g.plans = map[int]*TownPlan{}
	}
	if p, ok := g.plans[i]; ok {
		return p
	}
	p := buildPlan(rand.NewPCG(splitmix(g.S.Seed.Value()^uint64(i+1)<<24^0x70ad), 0x7041), i, pl.Kind == world.Town)
	g.plans[i] = p
	return p
}

func buildPlan(r *rand.PCG, place int, town bool) *TownPlan {
	c := content.Get().Towns
	w, h := 36, 13
	if town {
		w, h = 48, 15
	}
	p := &TownPlan{Place: place, W: w, H: h, Tiles: make([]TTile, w*h)}
	p.Saint, p.Taboo, p.Dish = pick(r, len(c.Saints)), pick(r, len(c.Taboos)), pick(r, len(c.Dishes))
	road := h / 2
	roads := []int{road}
	if town {
		roads = append(roads, road+1)
	}
	for _, y := range roads {
		for x := range w {
			p.set(x, y, ORoad)
		}
	}
	bottom := roads[len(roads)-1] + 1
	// Häuser oben und unten an der Straße
	need := []string{"taverne", "schmiede", "laden", "tempel"}
	if town {
		need = append(need, "turm", "gildenhaus")
	}
	type slot struct {
		x, w int
		top  bool
	}
	var slots []slot
	for _, top := range []bool{true, false} {
		x := 1 + pick(r, 3)
		for {
			bw := 5 + pick(r, 3)
			if x+bw >= w-1 {
				break
			}
			slots = append(slots, slot{x, bw, top})
			x += bw + 1 + pick(r, 3)
		}
	}
	order := make([]int, len(slots))
	for i := range order {
		order[i] = i
	}
	for i := len(order) - 1; i > 0; i-- {
		j := pick(r, i+1)
		order[i], order[j] = order[j], order[i]
	}
	kinds := make([]string, len(slots))
	for k := range kinds {
		kinds[k] = "haus"
	}
	for n, kind := range need {
		if n < len(order) {
			kinds[order[n]] = kind
		}
	}
	for k, s := range slots {
		b := Building{Kind: kinds[k], X: s.x, W: s.w, H: 3}
		if s.top {
			b.Y = road - 4
			b.Door = Point{X: s.x + s.w/2, Y: road - 2}
		} else {
			b.Y = bottom + 1
			b.Door = Point{X: s.x + s.w/2, Y: bottom + 1}
		}
		for y := b.Y; y < b.Y+b.H; y++ {
			for x := b.X; x < b.X+b.W; x++ {
				t := OFloor
				if y == b.Y || y == b.Y+b.H-1 || x == b.X || x == b.X+b.W-1 {
					t = OWall
				}
				p.set(x, y, t)
			}
		}
		p.set(b.Door.X, b.Door.Y, ODoor)
		p.Buildings = append(p.Buildings, b)
	}
	// Anschlag und Brunnen an der Straße, Bäume im Gras
	p.Board = Point{X: w/2 + pick(r, 5) - 2, Y: road - 1}
	for p.At(p.Board.X, p.Board.Y+1) == ODoor || p.At(p.Board.X, p.Board.Y) != OGrass {
		p.Board.X++
	}
	p.set(p.Board.X, p.Board.Y, OBoard)
	if town {
		p.set(w/2+6, bottom, OWell)
	}
	front := func(b Building) Point {
		if b.Door.Y < road {
			return Point{X: b.Door.X, Y: b.Door.Y + 1}
		}
		return Point{X: b.Door.X, Y: b.Door.Y - 1}
	}
	reserved := map[Point]bool{p.Board: true}
	for _, b := range p.Buildings {
		reserved[front(b)] = true
	}
	for y := range h {
		for x := range w {
			if p.At(x, y) == OGrass && !reserved[Point{X: x, Y: y}] && pick(r, 9) == 0 {
				p.set(x, y, OTree)
			}
		}
	}
	// Leute: Rollen mit Haus stehen davor, die anderen auf der Straße
	used := map[string]bool{}
	name := func(sex string) string {
		for {
			n := c.FirstFor(pick(r, len(c.First)), sex) + " " + c.Last[pick(r, len(c.Last))]
			if !used[n] {
				used[n] = true
				return n
			}
		}
	}
	taken := map[Point]bool{}
	free := func(want Point) Point {
		for d := 0; d < w; d++ {
			for _, x := range []int{want.X + d, want.X - d} {
				q := Point{X: x, Y: want.Y}
				if x > 0 && x < w-1 && !taken[q] && (p.At(x, q.Y) == OGrass || p.At(x, q.Y) == ORoad) {
					return q
				}
			}
		}
		return want
	}
	for _, ro := range c.Roles {
		if ro.Town && !town {
			continue
		}
		want := Point{X: 1 + pick(r, w-2), Y: road}
		for _, b := range p.Buildings {
			if b.Kind == ro.Building {
				want = front(b)
				if ro.ID == "barde" {
					want.X += 2
				}
				break
			}
		}
		switch ro.ID {
		case "wache":
			want = Point{X: w - 3, Y: road}
		case "gelehrter", "hehler", "bauer":
			for _, b := range p.Buildings {
				if b.Kind == "haus" && pick(r, 2) == 0 {
					want = front(b)
					break
				}
			}
		}
		at := free(want)
		taken[at] = true
		night := ro.ID == "wache" || ro.ID == "wirt" || ro.ID == "barde" || ro.ID == "hehler"
		p.NPCs = append(p.NPCs, NPC{Name: name(ro.Sex), Role: ro.ID, X: at.X, Y: at.Y, Night: night})
	}
	p.Entry = Point{X: 0, Y: road}
	return p
}

// NPCAt: Person an dieser Stelle, die gerade draußen ist (−1: niemand).
func (g *Game) NPCAt(p *TownPlan, x, y int) int {
	for i, n := range p.NPCs {
		if n.X == x && n.Y == y && g.NPCOut(n) {
			return i
		}
	}
	return -1
}

// NPCOut: nachts sind nur Wache, Wirt, Barde und Hehler draußen.
func (g *Game) NPCOut(n NPC) bool { return n.Night || !g.Night() }

// InTown: im Ortsplan?
func (g *Game) InTown() bool { return g.S.Town != nil && g.S.UI.Screen == "" && g.S.Battle == nil }

// TownPlanNow: Plan des laufenden Besuchs.
func (g *Game) TownPlanNow() *TownPlan {
	if g.S.Town == nil {
		return nil
	}
	return g.Plan(g.S.Town.Place)
}

// enterTown: Enter in einer Siedlung.
func (g *Game) enterTown() bool {
	i := g.ShopHere()
	p := g.Plan(i)
	if p == nil {
		return false
	}
	if g.silent(i) {
		return true
	}
	g.S.Town = &TownVisit{Place: i, X: p.Entry.X, Y: p.Entry.Y, NPC: -1}
	g.log(EvTownIn, g.W.Places[i].Name, "")
	return true
}

func (g *Game) leaveTown() bool {
	if t := g.S.Town; t != nil && t.Place >= 0 && t.Place < len(g.W.Places) {
		g.log(EvTownOut, g.W.Places[t.Place].Name, "")
	}
	g.S.Town = nil
	return true
}

// sanitizeTown: nach dem Laden.
func (g *Game) sanitizeTown() {
	for id, v := range g.S.World.Talked {
		if v < 0 || len(id) > 24 {
			delete(g.S.World.Talked, id)
		}
	}
	t := g.S.Town
	if t == nil {
		return
	}
	p := g.Plan(t.Place)
	if p == nil || g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y) != t.Place {
		g.S.Town = nil
		return
	}
	if t.X < 0 || t.Y < 0 || t.X >= p.W || t.Y >= p.H {
		t.X, t.Y = p.Entry.X, p.Entry.Y
	}
	if t.NPC >= len(p.NPCs) || t.NPC < -1 {
		t.NPC = -1
	}
}

// walkable im Ortsplan.
func walkable(t TTile) bool {
	return t == OGrass || t == ORoad || t == ODoor || t == OBoard || t == OFloor
}

// townKey: Tasten im Ortsplan. ok = Taste gehört dem Ort.
func (g *Game) townKey(k string) (ok, changed bool) {
	t := g.S.Town
	p := g.TownPlanNow()
	if p == nil {
		g.S.Town = nil
		return false, false
	}
	if t.NPC >= 0 {
		return true, g.talkKey(k)
	}
	if d, isDir := dirs[k]; isDir {
		nx, ny := t.X+d.X, t.Y+d.Y
		if nx < 0 || ny < 0 || nx >= p.W || ny >= p.H {
			return true, g.leaveTown()
		}
		if n := g.NPCAt(p, nx, ny); n >= 0 {
			g.talkTo(n)
			return true, true
		}
		tile := p.At(nx, ny)
		if !walkable(tile) {
			return true, false
		}
		t.X, t.Y = nx, ny
		g.pass(1)
		if tile == OBoard {
			g.S.UI.Screen, g.S.UI.Sel, g.S.UI.Side = ScrQuests, 0, 1
		}
		return true, true
	}
	switch k {
	case "esc", "<":
		return true, g.leaveTown()
	case "enter", "space", "e":
		// Enter: die nächste Person ansprechen
		best, bd := -1, 3
		for i, n := range p.NPCs {
			if d := Dist(Point{X: t.X, Y: t.Y}, Point{X: n.X, Y: n.Y}); d < bd && g.NPCOut(n) {
				best, bd = i, d
			}
		}
		if best >= 0 {
			g.talkTo(best)
			return true, true
		}
		if k == "e" {
			return false, false
		}
		return true, false
	}
	return false, false
}

// ---------------------------------------------------------------- Gespräche

func (g *Game) talkTo(n int) {
	t := g.S.Town
	g.hush()
	t.NPC, t.Sel, t.Say, t.Var, t.Args = n, 0, "greet", 0, nil
}

// TalkOptions: Antworten im Gespräch.
func (g *Game) TalkOptions() []string {
	p := g.TownPlanNow()
	t := g.S.Town
	if p == nil || t == nil || t.NPC < 0 {
		return nil
	}
	ro, _ := content.Get().Role(p.NPCs[t.NPC].Role)
	opts := []string{ro.Act}
	if ro.ID == "wirt" {
		opts = append(opts, "dish", "cook", "hire", "dice")
	}
	if ro.ID == "priester" {
		opts = append(opts, "brew")
	}
	if ro.ID == "priester" && len(g.S.Hero.Muts) > 0 {
		opts = append(opts, "cure")
	}
	if ro.ID == "barde" {
		opts = append(opts, "hear")
	}
	if ro.ID == "barde" || ro.ID == "hehler" {
		opts = append(opts, "tell")
	}
	if ro.ID == "bauer" {
		opts = append(opts, "basket")
	}
	opts = append(opts, "news", "king")
	if g.Voice.On {
		opts = append(opts, "ask")
	}
	return append(opts, "bye")
}

// Mood: Ton der Person (0 freundlich, 1 neutral, 2 kühl) nach Ruf.
func (g *Game) Mood() int {
	t := g.S.Town
	if t == nil {
		return 1
	}
	switch tier := RepTier(g.Rep(g.PlaceFaction(t.Place))); {
	case tier >= RepFriendly:
		return 0
	case tier <= RepHostile:
		return 2
	}
	return 1
}

func (g *Game) talkKey(k string) bool {
	t := g.S.Town
	opts := g.TalkOptions()
	switch k {
	case "esc", "q":
		t.NPC = -1
		return true
	case "up", "k", "8":
		t.Sel = (t.Sel + len(opts) - 1) % len(opts)
		return true
	case "down", "j", "2":
		t.Sel = (t.Sel + 1) % len(opts)
		return true
	case "enter", "space", "e":
		return g.Talk(opts[min(max(t.Sel, 0), len(opts)-1)])
	}
	return false
}

// say: Antwort der Person für die Anzeige.
func (g *Game) say(kind string, args ...string) {
	t := g.S.Town
	t.Say, t.Args = kind, args
	t.Var = pick(g.talkRng(uint64(len(kind))), 2)
}

func (g *Game) talkRng(salt uint64) *rand.PCG {
	return rand.NewPCG(splitmix(g.S.Seed.Value()^g.S.Turn<<16^uint64(g.S.Minute)<<32^salt), 0x7a1c)
}

// Talk: eine Antwort wählen.
func (g *Game) Talk(opt string) bool {
	t := g.S.Town
	p := g.TownPlanNow()
	if t == nil || p == nil || t.NPC < 0 {
		return false
	}
	h := &g.S.Hero
	if g.Shunned(t.Place) && opt != "bye" {
		g.say("shunned")
		return true
	}
	if opt == "ask" { // die Oberfläche nimmt die Frage entgegen (voice.go)
		if !g.Voice.On || g.Voice.Busy {
			return false
		}
		g.Voice.Typing, g.Voice.Input = true, ""
		return true
	}
	pay := func(cost int) bool {
		if h.Salt < cost {
			g.say("nosalt", strconv.Itoa(cost))
			return false
		}
		h.Salt -= cost
		return true
	}
	g.S.Turn++
	switch opt {
	case "bye":
		t.NPC = -1
	case "news":
		g.news(t, p)
	case "king":
		g.kingTalk()
	case "room":
		cost := g.RoomPrice()
		if !pay(cost) {
			return true
		}
		h.Restore()
		for g.Hour() != 7 {
			g.pass(10)
		}
		g.log(EvRoom, strconv.Itoa(cost), "")
		g.say("room")
	case "dice":
		if !pay(DiceStake) {
			return true
		}
		r := g.talkRng(0xd1ce)
		me, him := dice.D(r, 20)+h.talk(), dice.D(r, 20)+2
		if me > him {
			h.Salt += 2 * DiceStake
			g.log(EvDice, "win", strconv.Itoa(DiceStake))
			g.say("dicewin", strconv.Itoa(me), strconv.Itoa(him))
		} else {
			g.log(EvDice, "lose", strconv.Itoa(DiceStake))
			g.say("dicelose", strconv.Itoa(me), strconv.Itoa(him))
		}
	case "forge":
		t.NPC = -1
		g.openStation(StAnvil)
	case "cook":
		t.NPC = -1
		g.openStation(StFire)
	case "brew":
		t.NPC = -1
		g.openStation(StKettle)
	case "shop":
		t.NPC = -1
		g.openShop()
	case "salt":
		g.shareSalt()
		g.say("salt")
	case "work":
		t.NPC = -1
		g.S.UI.Screen, g.S.UI.Sel, g.S.UI.Side = ScrQuests, 0, 1
	case "watch":
		if !g.rumor(t, []world.PlaceKind{world.Ruin, world.Tower}, true) {
			g.say("none")
		}
	case "song":
		if !pay(SongCost) {
			return true
		}
		g.song()
	case "chronicle":
		if g.Tale() == TaleWinter {
			g.frostTalk(t.Place)
			return true
		}
		key := "c" + strconv.Itoa(t.Place)
		week := (g.Day() - 1) / 7
		if w, ok := g.S.World.Talked[key]; ok && w == week {
			g.say("week")
			return true
		}
		if n := g.S.World.Story; g.Tale() == TaleCrime && (n.Clues >= content.StoryPages || n.Side != "") || g.Tale() != TaleCrime && len(n.Pages) >= content.StoryPages {
			g.kingTalk()
			return true
		}
		if !pay(ChronicleCost) {
			return true
		}
		g.talked(key, week)
		g.findPage()
		if g.Tale() == TaleCrime {
			g.say("clue")
			return true
		}
		g.say("page", strconv.Itoa(len(g.S.World.Story.Pages)))
	case "teach":
		g.teach(pay)
	case "fence":
		g.fence()
	case "hear":
		g.buySecret(t, pay)
	case "tell":
		g.S.UI.Screen, g.S.UI.Sel = ScrSecrets, 0
	case "hire":
		g.S.UI.Screen, g.S.UI.Sel = ScrPal, 0
	case "dish":
		g.orderDish(p, pay)
	case "basket":
		g.buyBasket(t, pay)
	case "cure":
		g.cureMutation(pay)
	default:
		return false
	}
	return true
}

func (g *Game) talked(key string, v int) {
	if g.S.World.Talked == nil {
		g.S.World.Talked = map[string]int{}
	}
	g.S.World.Talked[key] = v
}

// news: Gerücht mit einer Probe auf Charisma (einmal je Person und Tag).
func (g *Game) news(t *TownVisit, p *TownPlan) {
	key := strconv.Itoa(t.Place) + ":" + strconv.Itoa(t.NPC)
	if d, ok := g.S.World.Talked[key]; ok && d == g.Day() {
		g.say("again")
		return
	}
	g.talked(key, g.Day())
	dc := []int{8, 11, 15}[g.Mood()]
	r := g.talkRng(0x9e95)
	if dice.D(r, 20)+g.S.Hero.talk() < dc && g.S.Hero.Effect("rumours") == 0 {
		g.say("fail")
		return
	}
	switch pick(r, 4) {
	case 2:
		if n := g.S.World.Nemesis; n != nil {
			g.say("nemesis", n.Name, n.Enemy, strconv.Itoa(n.Title), n.Last)
			return
		}
		if hi, lo := g.Strongest(); hi != "" && hi != lo {
			g.say("war", hi, lo)
			return
		}
	case 0:
		if g.rumor(t, []world.PlaceKind{world.Ruin, world.Tower}, true) {
			return
		}
	case 1:
		if g.graveRumor() {
			return
		}
	}
	if g.rumor(t, []world.PlaceKind{world.Village, world.Town, world.Ruin, world.Tower}, false) {
		return
	}
	if len(g.S.World.Bosses) > 0 {
		b := g.S.World.Bosses[pick(r, len(g.S.World.Bosses))]
		if e, ok := g.BossOf(b); ok {
			g.say("cleared", e.ID)
			return
		}
	}
	g.say("none")
}

// rumor: den nächsten unbekannten Ort dieser Arten verraten (bei Gewölben
// mit lebendem Herrn auch dessen Namen).
func (g *Game) rumor(t *TownVisit, kinds []world.PlaceKind, lord bool) bool {
	best, bd := -1, 1<<30
	for j, pl := range g.W.Places {
		if g.Deep() || g.Found(j) || j == t.Place || !slices.Contains(kinds, pl.Kind) || lord && g.BossDown(j) {
			continue
		}
		if d := Dist(g.S.Pos, Point{X: pl.X, Y: pl.Y}); d < bd {
			best, bd = j, d
		}
	}
	if best < 0 {
		return false
	}
	pl := g.W.Places[best]
	g.S.World.Found = append(g.S.World.Found, best)
	g.see(pl.X, pl.Y)
	dir := DirKey(pl.X-g.S.Pos.X, pl.Y-g.S.Pos.Y)
	g.log(EvRumor, pl.Name, dir+"|"+strconv.Itoa(bd))
	if e, ok := g.BossOf(best); ok && lord {
		g.say("crypt", pl.Name, dir, strconv.Itoa(bd), e.ID)
	} else {
		g.say("place", pl.Name, dir, strconv.Itoa(bd))
	}
	return true
}

// graveRumor: wo ein früherer Held liegt.
func (g *Game) graveRumor() bool {
	gs := g.S.World.Graves
	if len(gs) == 0 {
		return false
	}
	gr := gs[pick(g.talkRng(0x6a), len(gs))]
	near, bd := "", 1<<30
	for _, pl := range g.W.Places {
		if d := Dist(Point{X: gr.X, Y: gr.Y}, Point{X: pl.X, Y: pl.Y}); d < bd {
			near, bd = pl.Name, d
		}
	}
	g.see(gr.X, gr.Y)
	g.say("grave", near, gr.Name)
	return true
}

func (g *Game) song() {
	if g.graveRumor() {
		g.log(EvSong, g.S.Town.Args[1], "")
		return
	}
	g.say("songking")
}

// kingTalk: was man im aktuellen Akt über den König weiß.
func (g *Game) kingTalk() {
	act := g.Act()
	if g.Tale() != TaleSalt {
		g.say("king", act)
		return
	}
	switch act {
	case "spur":
		name := ""
		if i := g.StoryGoal(); i >= 0 {
			name = g.W.Places[i].Name
		}
		g.say("king", act, name)
	case "siegel":
		g.say("king", act, strconv.Itoa(g.Seals()))
	case "wahl":
		sides := content.Get().Saga.Sides
		f, _ := content.Get().Faction(sides[pick(g.talkRng(0x51d), len(sides))].Faction)
		g.say("king", act, f.ID)
	default:
		g.say("king", act)
	}
}

// teach: Fibel eines noch unbekannten Zaubers der eigenen Klasse.
func (g *Game) teach(pay func(int) bool) {
	h := &g.S.Hero
	var cand []content.Spell
	for _, sp := range content.Get().ClassSpells(h.Class) {
		if !h.Knows(sp.ID) && sp.Level <= h.Level+2 {
			cand = append(cand, sp)
		}
	}
	if len(cand) == 0 {
		g.say("teachnone")
		return
	}
	sp := cand[pick(g.talkRng(0x7e4c), len(cand))]
	it := newItem("zauberfibel", 0, sp.Level)
	it.Spell = sp.ID
	if !h.canTake(it) {
		g.say("full")
		return
	}
	cost := g.TeachCost()
	if !pay(cost) {
		return
	}
	h.addItem(it)
	g.log(EvTeach, sp.ID, strconv.Itoa(cost))
	g.say("teach", sp.ID)
}

// RoomPrice: ein Zimmer in der Herberge.
func (g *Game) RoomPrice() int {
	if g.S.Hero.Effect("guest") > 0 {
		return 0
	}
	return g.dearer(RoomCost)
}

// fence: der Hehler kauft alles Unerkannte zum vollen Wert. Die Salzgilde
// sieht das nicht gern.
func (g *Game) fence() {
	h := &g.S.Hero
	n, salt := 0, 0
	kept := h.Inv[:0:0]
	for _, it := range h.Inv {
		if it.Unknown && !h.Locked(it) {
			n++
			salt += it.Value()
			continue
		}
		kept = append(kept, it)
	}
	if n == 0 {
		g.say("fencenone")
		return
	}
	h.Inv = kept
	if h.Effect("fence") > 0 {
		salt += salt / 2 // unter Freunden, und die Gilde erfährt nichts
	} else {
		g.addRep("salzgilde", -3)
	}
	h.Salt += salt
	g.log(EvFence, strconv.Itoa(n), strconv.Itoa(salt))
	g.say("fence", strconv.Itoa(n), strconv.Itoa(salt))
}

// frostTalk: Gelehrte rechnen aus, wann der Frost hier ist.
func (g *Game) frostTalk(place int) {
	if d := g.FrostDay(place); d > 0 {
		g.say("frostday", strconv.Itoa(d-g.Day()))
		return
	}
	g.say("frostnever")
}
