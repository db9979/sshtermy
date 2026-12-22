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
		for _, npc := range p.NPCs {
			roles[npc.Role] = true
			near := false
			for _, d := range []Point{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
				near = near || r[Point{X: npc.X + d.X, Y: npc.Y + d.Y}]
			}
			if !near || !walkable(p.At(npc.X, npc.Y)) {
				t.Errorf("%s: %s (%s) nicht erreichbar", pl.Name, npc.Name, npc.Role)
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
	for i, n := range p.NPCs {
		if n.Role == role {
			g.S.Town.X, g.S.Town.Y = n.X-1, n.Y
			if !walkable(p.At(n.X-1, n.Y)) || g.NPCAt(p, n.X-1, n.Y) >= 0 {
				g.S.Town.X, g.S.Town.Y = n.X+1, n.Y
				g.Key("h")
			} else {
				g.Key("l")
			}
			if g.S.Town.NPC != i {
				t.Fatalf("%s nicht angesprochen (%d)", role, g.S.Town.NPC)
			}
			return
		}
	}
	t.Fatalf("keine Rolle %s", role)
}

func TestTownWalkAndTalk(t *testing.T) {
	g, p := townGame(t, "krieger", world.Village)
	g.Key("l")
	if g.S.Town.X != p.Entry.X+1 {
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
