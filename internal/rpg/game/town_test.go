package game

import (
	"slices"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// reach: Felder, die vom Eingang aus erreichbar sind.
func reach(p *TownPlan) map[Point]bool {
	seen := map[Point]bool{p.Entry: true}
	q := []Point{p.Entry}
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		for _, d := range []Point{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
			n := Point{X: c.X + d.X, Y: c.Y + d.Y}
			if n.X < 0 || n.Y < 0 || n.X >= p.W || n.Y >= p.H || seen[n] || !walkable(p.At(n.X, n.Y)) {
				continue
			}
			seen[n] = true
			q = append(q, n)
		}
	}
	return seen
}

// TestTownPlans: jede Siedlung hat ihre Häuser und Leute, alles ist vom
// Eingang erreichbar, und der Plan ist fest je Seed und Ort.
func TestTownPlans(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	n := 0
	var prev *TownPlan
	for i, pl := range g.W.Places {
		p := g.Plan(i)
		if pl.Kind != world.Village && pl.Kind != world.Town {
			if p != nil {
				t.Fatalf("%s hat einen Plan", pl.Name)
			}
			continue
		}
		n++
		town := pl.Kind == world.Town
		var kinds []string
		for _, b := range p.Buildings {
			kinds = append(kinds, b.Kind)
		}
		need := []string{"taverne", "schmiede", "laden", "tempel"}
		if town {
			need = append(need, "turm", "gildenhaus")
		}
		for _, k := range need {
			if !slices.Contains(kinds, k) {
				t.Errorf("%s: %s fehlt (%v)", pl.Name, k, kinds)
			}
		}
		r := reach(p)
		roles := map[string]bool{}
		inside := map[int]map[Point]bool{0: r}
		for k, b := range p.Buildings {
			inside[k+1] = reach(b.In)
			if !r[b.Door] || p.At(b.Door.X, b.Door.Y+1) != ORoad && !r[Point{X: b.Door.X, Y: b.Door.Y + 1}] {
				t.Errorf("%s: kein Weg zur Tür von %s", pl.Name, b.Kind)
			}
			if b.In.At(b.In.Entry.X, b.In.Entry.Y+1) != ODoor {
				t.Errorf("%s: aus %s führt keine Tür", pl.Name, b.Kind)
			}
		}
		for _, npc := range p.NPCs {
			roles[npc.Role] = true
			for _, s := range []TownSpot{npc.day, npc.eve} {
				at, near := p, false
				if s.House > 0 {
					at = p.Buildings[s.House-1].In
				}
				for _, d := range []Point{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
					near = near || inside[s.House][Point{X: s.X + d.X, Y: s.Y + d.Y}]
				}
				if !near || !walkable(at.At(s.X, s.Y)) {
					t.Errorf("%s: %s (%s) nicht erreichbar", pl.Name, npc.Name, npc.Role)
				}
			}
		}
		for _, f := range p.Folk {
			for _, q := range f.Path {
				if !walkable(p.At(q.X, q.Y)) || !f.Beast && !r[q] { // Tiere dürfen im Gehege sein
					t.Errorf("%s: %s geht durch die Wand", pl.Name, f.Look)
				}
			}
		}
		for _, ro := range content.Get().Towns.Roles {
			if roles[ro.ID] != (!ro.Town || town) {
				t.Errorf("%s: Rolle %s", pl.Name, ro.ID)
			}
		}
		if !r[p.Board] {
			t.Errorf("%s: Anschlag nicht erreichbar", pl.Name)
		}
		g.plans = nil
		if again := g.Plan(i); again.NPCs[0] != p.NPCs[0] || len(again.Buildings) != len(p.Buildings) {
			t.Errorf("%s: Plan nicht fest", pl.Name)
		}
		if prev != nil && prev.NPCs[0].Name == p.NPCs[0].Name && prev.Board == p.Board {
			t.Errorf("%s: gleicht dem vorigen Ort", pl.Name)
		}
		prev = p
	}
	if n < 3 {
		t.Fatalf("nur %d Siedlungen", n)
	}
}

// townGame: Held im Ortsplan der ersten Siedlung der Art.
func townGame(t *testing.T, class string, kind world.PlaceKind) (*Game, *TownPlan) {
	t.Helper()
	g := classGame(t, class, 6)
	atPlace(t, g, kind, false)
	g.S.Minute = 10 * 60
	if !g.Key("enter") || g.S.Town == nil {
		t.Fatal("Enter öffnet den Ort nicht")
	}
	return g, g.TownPlanNow()
}

// talkRole: zur Person mit der Rolle gehen und sie ansprechen.
func talkRole(t *testing.T, g *Game, p *TownPlan, role string) {
	t.Helper()
	g.S.Town.NPC = -1
	if g.Night() { // wer schläft, ist nicht zu sprechen
		g.S.Minute += 9 * 60
	}
	for i, n := range p.NPCs {
		if n.Role != role {
			continue
		}
		for range RouteMax { // zu Fuß, auch durch Türen
			keys := g.VisitKeys(i)
			if len(keys) == 0 {
				break
			}
			if g.Key(keys[0]); g.S.Town.NPC >= 0 {
				break
			}
		}
		if g.S.Town.NPC != i {
			q := g.TownPlanNow().NPCs[i]
			t.Fatalf("%s nicht angesprochen (%+v) %v h%d %+v out %v battle %v scr %q", role, g.S.Town, g.VisitKeys(i), g.Hour(), q, g.NPCOut(q), g.S.Battle != nil, g.S.UI.Screen)
		}
		return
	}
	t.Fatalf("keine Rolle %s", role)
}

func TestTownWalkAndTalk(t *testing.T) {
	g, p := townGame(t, "krieger", world.Village)
	step := false
	for _, k := range []string{"l", "j", "k"} { // was am Eingang frei ist, hängt vom Plan ab
		if g.Key(k); g.S.Town == nil {
			t.Fatal("beim Gehen aus dem Ort gefallen")
		}
		step = step || g.S.Town.X != p.Entry.X || g.S.Town.Y != p.Entry.Y
		if step {
			break
		}
	}
	if !step {
		t.Fatal("kein Schritt im Ort")
	}
	talkRole(t, g, p, "wirt")
	if opts := g.TalkOptions(); opts[0] != "room" || opts[1] != "dish" || opts[2] != "cook" || opts[3] != "hire" || opts[4] != "dice" || opts[len(opts)-1] != "bye" {
		t.Fatalf("Antworten %v", opts)
	}
	found := len(g.S.World.Found)
	g.Talk("news")
	if g.S.Town.Say == "" || g.S.Town.Say == "greet" {
		t.Fatal("keine Antwort")
	}
	if g.S.Town.Say != "fail" && g.S.Town.Say != "none" && g.S.Town.Say != "cleared" && g.S.Town.Say != "grave" && len(g.S.World.Found) != found+1 {
		t.Fatalf("Gerücht %s ohne Ort", g.S.Town.Say)
	}
	if g.Talk("news"); g.S.Town.Say != "again" {
		t.Fatal("zweites Gerücht am selben Tag")
	}
	g.Talk("king")
	if g.S.Town.Say != "king" || g.S.Town.Args[0] != g.Act() {
		t.Fatalf("König: %v", g.S.Town.Args)
	}
	g.Key("esc")
	if g.S.Town.NPC != -1 {
		t.Fatal("Esc beendet das Gespräch nicht")
	}
	if g.S.Town.House == 0 {
		t.Fatal("der Wirt steht nicht in der Taverne")
	}
	if g.Key("esc"); g.S.Town == nil || g.S.Town.House != 0 {
		t.Fatal("Esc führt nicht auf die Straße")
	}
	// Nachts sind nur Wache, Wirt, Barde, Hehler draußen
	g.S.Minute = 23 * 60
	for _, n := range p.NPCs {
		if g.NPCOut(n) != (n.Role == "wache" || n.Role == "wirt" || n.Role == "barde" || n.Role == "hehler") {
			t.Errorf("nachts %s", n.Role)
		}
	}
	// Anschlag öffnet die Aufträge, Esc führt zurück in den Ort
	g.S.Town.X, g.S.Town.Y = p.Board.X-1, p.Board.Y
	if walkable(p.At(p.Board.X-1, p.Board.Y)) && g.NPCAt(p, p.Board.X-1, p.Board.Y) < 0 {
		g.Key("l")
		if g.S.UI.Screen != ScrQuests || g.S.UI.Side != 1 {
			t.Fatal("Anschlag")
		}
		g.Key("esc")
		if !g.InTown() {
			t.Fatal("nicht zurück im Ort")
		}
	}
	data, _ := g.Marshal()
	g2, err := Load(data, false)
	if err != nil || g2.S.Town == nil || g2.S.Town.X != g.S.Town.X {
		t.Fatalf("Besuch nicht gespeichert: %v", err)
	}
	g.S.Town.X, g.S.Town.Y, g.S.Town.NPC = p.Entry.X, p.Entry.Y, -1
	if g.Key("h"); g.S.Town != nil {
		t.Fatal("Rand verlässt den Ort nicht")
	}
	if g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y) < 0 {
		t.Fatal("Ort verlassen, aber nicht mehr dort")
	}
}

func TestTownServices(t *testing.T) {
	g, p := townGame(t, "magier", world.Town)
	h := &g.S.Hero
	h.Salt = 1000
	h.HP = 1
	talkRole(t, g, p, "wirt")
	g.Talk("room")
	if h.HP != h.MaxHP() || h.Salt != 1000-RoomCost || g.Hour() != 7 {
		t.Fatalf("Zimmer: HP %d Salz %d Stunde %d", h.HP, h.Salt, g.Hour())
	}
	wins := 0
	for range 40 {
		before := h.Salt
		g.S.Turn++
		g.Talk("dice")
		if h.Salt > before {
			wins++
		}
	}
	if wins < 8 || wins > 32 {
		t.Fatalf("Würfeln: %d von 40", wins)
	}
	talkRole(t, g, p, "wache")
	found := len(g.S.World.Found)
	g.Talk("watch")
	if len(g.S.World.Found) != found+1 || g.S.Town.Say != "crypt" {
		t.Fatalf("Wache verrät kein Gewölbe: %s", g.S.Town.Say)
	}
	talkRole(t, g, p, "lehrerin")
	known := len(h.Inv)
	g.Talk("teach")
	if len(h.Inv) != known+1 || h.Inv[len(h.Inv)-1].Base != "zauberfibel" || !content.Get().CanLearn("magier", h.Inv[len(h.Inv)-1].Spell) {
		t.Fatalf("Unterricht: %s", g.S.Town.Say)
	}
	talkRole(t, g, p, "gelehrter")
	pages := len(g.S.World.Story.Pages)
	g.Talk("chronicle")
	if g.Talk("chronicle"); len(g.S.World.Story.Pages) != pages+1 {
		t.Fatalf("Chronik: %d → %d", pages, len(g.S.World.Story.Pages))
	}
	talkRole(t, g, p, "hehler")
	h.Inv = append(h.Inv, newItem("ring", content.RarEpic, 6))
	h.Inv[len(h.Inv)-1].Unknown = true
	salt, rep := h.Salt, g.Rep("salzgilde")
	g.Talk("fence")
	if h.Salt <= salt || g.Rep("salzgilde") >= rep || h.Inv[len(h.Inv)-1].Unknown {
		t.Fatal("Hehler")
	}
	talkRole(t, g, p, "schmied")
	g.Talk("forge")
	if g.S.UI.Screen != ScrCraft || g.S.UI.Side != 1 || !g.AtForge() {
		t.Fatal("Schmied öffnet keinen Amboss")
	}
	g.Key("esc")
	talkRole(t, g, p, "kraemer")
	if g.Talk("shop"); g.S.UI.Screen != ScrShop {
		t.Fatal("Krämerin handelt nicht")
	}
	h.Salt = 0
	g.S.UI.Screen = ""
	talkRole(t, g, p, "barde")
	if g.Talk("song"); g.S.Town.Say != "nosalt" {
		t.Fatal("Lied ohne Salz")
	}
}

// TestHouses: jede Tür führt hinein und wieder hinaus, nachts sind nur
// Taverne und Tempel offen, und eine fremde Kiste öffnet sich nur einmal.
func TestHouses(t *testing.T) {
	g, p := townGame(t, "krieger", world.Town)
	visit := g.S.Town
	for i, b := range p.Buildings {
		for _, night := range []bool{false, true} {
			g.S.Minute = 10 * 60
			if night {
				g.S.Minute = 23 * 60
			}
			*visit = TownVisit{Place: p.Place, X: b.Door.X, Y: b.Door.Y + 1, NPC: -1}
			g.Key("k")
			if shut := g.HouseShut(b.Kind); shut != (visit.House == 0) || shut && visit.Note != noteLocked {
				t.Fatalf("%s nachts=%v: %+v", b.Kind, night, visit)
			}
			if visit.House == 0 {
				continue
			}
			if visit.House != i+1 || g.TownPlanNow().Kind != b.Kind {
				t.Fatalf("%s: falsches Haus", b.Kind)
			}
			g.Key("j")
			if visit.House != 0 || visit.X != b.Door.X || visit.Y != b.Door.Y+1 {
				t.Fatalf("%s: nicht wieder vor der Tür: %+v", b.Kind, visit)
			}
		}
	}
	// Kiste: ansehen, zugreifen, leer
	g.S.Minute = 10 * 60
	for i, b := range p.Buildings {
		for y := range b.In.H {
			for x := range b.In.W {
				if b.In.At(x, y) != IChest || !walkable(b.In.At(x, y+1)) {
					continue
				}
				*visit = TownVisit{Place: p.Place, House: i + 1, X: x, Y: y + 1, NPC: -1}
				salt, rep := g.S.Hero.Salt, g.Rep(g.PlaceFaction(p.Place))
				if g.Key("k"); visit.Note != noteChest || g.S.Hero.Salt != salt {
					t.Fatalf("Kiste ohne Warnung: %+v", visit)
				}
				if g.Key("k"); g.S.Hero.Salt <= salt || g.Rep(g.PlaceFaction(p.Place)) != rep+pilferRep {
					t.Fatalf("Kiste: Salz %d → %d, Ansehen %d → %d", salt, g.S.Hero.Salt, rep, g.Rep(g.PlaceFaction(p.Place)))
				}
				salt = g.S.Hero.Salt
				g.Key("k")
				if g.Key("k"); g.S.Hero.Salt != salt || visit.Note != noteTaken {
					t.Fatal("Kiste zweimal geleert")
				}
				return
			}
		}
	}
	t.Fatal("keine Kiste im Ort")
}

// TestTownFolk: Leute gehen umher, sagen etwas und schlafen nachts, und jeder
// Satz hat einen Text.
func TestTownFolk(t *testing.T) {
	g, p := townGame(t, "krieger", world.Village)
	at := func() (out []Point) {
		for i := range p.Folk {
			q, _ := g.FolkSpot(p, i)
			out = append(out, q)
		}
		return
	}
	was := at()
	if !slices.Equal(was, at()) {
		t.Fatal("jemand geht ohne Zug")
	}
	g.pass(9)
	if slices.Equal(was, at()) {
		t.Fatal("niemand geht umher")
	}
	c := &content.Get().Towns
	if len(c.Folk) != FolkLines {
		t.Fatalf("%d Sätze, erwartet %d", len(c.Folk), FolkLines)
	}
	notes := []string{noteLocked, noteChest, noteTaken}
	for _, n := range lookNotes {
		notes = append(notes, n)
	}
	for i, f := range p.Folk {
		g.S.Town.Folk, g.S.Town.Note = 0, ""
		g.folkSay(p, i)
		notes = append(notes, g.S.Town.Note)
		if f.Beast && g.S.Town.Note != noteBeast+":"+f.Look {
			t.Errorf("%s sagt %q", f.Look, g.S.Town.Note)
		}
	}
	for _, n := range notes {
		if c.Note(n) == "" {
			t.Errorf("%q ohne Text", n)
		}
	}
	g.S.Minute = 23 * 60
	for i, f := range p.Folk {
		if _, ok := g.FolkSpot(p, i); ok && !f.Beast {
			t.Errorf("%s ist nachts unterwegs", f.Look)
		}
	}
}
