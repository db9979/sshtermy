package game

import (
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/world"
)

// cliff: Feld neben dem Gebirge (Held steht dort, Taste zeigt hinauf).
func cliff(t *testing.T, g *Game) (Point, string) {
	t.Helper()
	for y := 1; y < g.W.H-1; y++ {
		for x := 1; x < g.W.W-1; x++ {
			b := g.W.At(x, y).Biome
			if !world.Passable(b) || b == world.Mount || g.W.PlaceAt(x, y) >= 0 {
				continue
			}
			for _, k := range []string{"h", "j", "k", "l"} {
				d := dirs[k]
				if g.W.At(x+d.X, y+d.Y).Biome == world.Mount {
					return Point{X: x, Y: y}, k
				}
			}
		}
	}
	t.Fatal("kein Gebirge in der Welt")
	return Point{}, ""
}

// fallToDeath klettert mit 1 LP, bis ein Sturz tödlich ist.
func fallToDeath(t *testing.T, g *Game) {
	t.Helper()
	p, k := cliff(t, g)
	for range 200 {
		g.S.Pos, g.S.Hero.HP = p, 1
		g.S.UI.Confirm = ""
		g.Key(k)
		if g.S.UI.Confirm != k {
			t.Fatal("tödlicher Aufstieg ohne Rückfrage")
		}
		g.Key(k)
		if g.S.Death != nil {
			return
		}
	}
	t.Fatal("200 Aufstiege ohne Sturz")
}

func TestClimbWarnsFirst(t *testing.T) {
	g := newGame(t, s1, world.Small)
	p, k := cliff(t, g)
	g.S.Pos, g.S.Hero.HP = p, 2
	turn := g.S.Turn
	g.Key(k)
	if g.S.Turn != turn || g.S.Pos != p || g.S.Log[len(g.S.Log)-1].Kind != EvClimbWarn {
		t.Fatal("erste Taste sollte nur warnen")
	}
	g.Key(".") // etwas anderes: Warnung verfällt
	if g.S.UI.Confirm != "" {
		t.Fatal("Bestätigung bleibt stehen")
	}
	g.S.Hero.HP = g.S.Hero.MaxHP()
	g.Key(k) // gesund: keine Rückfrage
	if g.S.Log[len(g.S.Log)-1].Kind == EvClimbWarn {
		t.Fatal("Rückfrage trotz voller Lebenspunkte")
	}
}

func TestDeathNormal(t *testing.T) {
	g := newGame(t, s1, world.Small)
	g.S.Hero.Salt = 40
	fallToDeath(t, g)
	r := g.S.Death
	if r.End != EndDeath || r.Cause != CauseFall || r.Roll == 0 || r.DC != ClimbDC || len(r.Last) == 0 || len(r.Deeds) == 0 {
		t.Fatalf("Bericht: %+v", r)
	}
	if g.NeedsHero() || g.S.Hero.Salt != 0 || g.S.Hero.Scars != 1 || g.S.Hero.HP != g.S.Hero.MaxHP() || g.S.Pos != g.S.Home {
		t.Fatalf("Held danach: %+v pos %v", g.S.Hero, g.S.Pos)
	}
	if len(g.S.World.Graves) != 1 || g.S.World.Graves[0].Salt != 40 {
		t.Fatalf("Grab: %+v", g.S.World.Graves)
	}
	if len(g.TakeHalls()) != 0 {
		t.Fatal("normaler Tod gehört nicht in die Hallen")
	}
	g.Key("enter")
	if g.S.Death != nil || g.S.UI.Screen != "" {
		t.Fatal("Bericht bleibt offen")
	}
	// Salz am Grab zurückholen
	gr := g.S.World.Graves[0]
	g.S.Pos = Point{X: gr.X, Y: gr.Y}
	g.takeGrave()
	if g.S.Hero.Salt != 40 || g.S.World.Graves[0].Salt != 0 || g.S.Hero.Stats.Graves != 1 {
		t.Fatal("Salz nicht zurück")
	}
}

func TestDeathLenient(t *testing.T) {
	g := newGame(t, s1, world.Small)
	g.S.Mode = Lenient
	g.S.Hero.Salt = 50
	fallToDeath(t, g)
	if r := g.S.Death; g.S.Hero.Salt != 40 || r.LostXP != (g.S.Hero.XP+r.LostXP)/5 || len(g.S.World.Graves) != 0 || g.S.Death.LostSalt != 10 {
		t.Fatalf("nachsichtig: %+v", g.S.Hero)
	}
}

func TestDeathIronEndsRun(t *testing.T) {
	g := newGame(t, s1, world.Small)
	g.S.Mode = Iron
	run := g.S.Hero.Run
	fallToDeath(t, g)
	if !g.NeedsHero() || g.S.Death == nil || g.S.Pos != g.W.Start || len(g.S.World.Found) != 0 {
		t.Fatal("Eisen: Lauf nicht beendet")
	}
	halls := g.TakeHalls()
	if len(halls) != 1 || halls[0].Run != run || halls[0].Mode != Iron {
		t.Fatalf("Hallen: %+v", halls)
	}
	if g.SnapWanted() {
		t.Fatal("Rückblick in Eisen")
	}
	// Speichern und Laden: Bericht bleibt, bis er gelesen ist
	data, _ := g.Marshal()
	g2, err := Load(data, false)
	if err != nil || g2.S.Death == nil || g2.S.UI.Screen != ScrDeath {
		t.Fatal("Bericht nach dem Laden weg", err)
	}
	g2.Key("enter")
	h, _ := NewHero("Odo", "mensch", "magier", "koehlerkind", [6]int{8, 14, 13, 15, 12, 10}, false)
	if !g2.SetHero(h, Normal) || g2.S.Hero.Run == run || len(g2.S.World.Graves) != 1 {
		t.Fatal("neuer Held in derselben Welt")
	}
}

func TestRetire(t *testing.T) {
	g := newGame(t, s1, world.Small) // Start ist ein Dorf
	g.Key("c")
	g.Key("R")
	if g.S.UI.Confirm != confirmRetire {
		t.Fatal("erste R-Taste sollte fragen")
	}
	g.Key("j") // andere Taste: Rückfrage verfällt
	g.Key("R")
	if g.NeedsHero() {
		t.Fatal("Ruhestand ohne zweite Bestätigung")
	}
	g.Key("R")
	if !g.NeedsHero() || g.S.Death == nil || g.S.Death.End != EndRetire {
		t.Fatal("kein Ruhestand")
	}
	if h := g.TakeHalls(); len(h) != 1 || h[0].End != EndRetire {
		t.Fatal("Ruhestand fehlt in den Hallen")
	}
	// unterwegs gibt es keinen Ruhestand
	g = newGame(t, s1, world.Small)
	p, _ := cliff(t, g)
	g.S.Pos = p
	g.Key("c")
	g.Key("R")
	g.Key("R")
	if g.NeedsHero() || g.S.Log[len(g.S.Log)-1].Kind != EvRetireNo {
		t.Fatal("Ruhestand unterwegs")
	}
}

func TestRewind(t *testing.T) {
	g := newGame(t, s1, world.Small)
	if !g.SnapWanted() {
		t.Fatal("neuer Held: Rückblick-Stand fällig")
	}
	snap, _ := g.Marshal()
	walk(g, 30)
	fallToDeath(t, g)
	ng, err := Rewind(g, snap)
	if err != nil {
		t.Fatal(err)
	}
	if ng.S.Turn <= g.S.Turn || ng.S.Hero.Scars != 0 || ng.S.Death != nil {
		t.Fatalf("Rückblick: Zug %d (vorher %d)", ng.S.Turn, g.S.Turn)
	}
	g.S.Mode = Iron
	if _, err := Rewind(g, snap); err == nil {
		t.Fatal("Eisen darf nicht zurückspulen")
	}
}

func TestPeekAndMergeHalls(t *testing.T) {
	g := newGame(t, s1, world.Small)
	data, _ := g.Marshal()
	m, err := Peek(data)
	if err != nil || m.ID != g.S.ID || m.Turn != g.S.Turn || m.Run != g.S.Hero.Run || m.Name == "" {
		t.Fatalf("Peek: %+v %v", m, err)
	}
	a := []Report{{Run: "x", End: EndDeath}}
	b := []Report{{Run: "x", End: EndDeath}, {Run: "y", End: EndRetire}}
	out, changed := MergeHalls(a, b)
	if len(out) != 2 || !changed {
		t.Fatal("Hallen nicht vereinigt")
	}
	if _, changed := MergeHalls(out, a); changed {
		t.Fatal("nichts Neues, trotzdem geändert")
	}
	// Eisen-Tod auf einem anderen Rechner gilt auch hier
	if !g.EndFromHall(Report{Run: g.S.Hero.Run, End: EndDeath, Mode: Iron, Name: g.S.Hero.Name}) || !g.NeedsHero() {
		t.Fatal("Eisen-Tod von anderswo nicht übernommen")
	}
}

// TestFreshStart: nach dem Ende eines Laufs beginnt der nächste Held die
// Geschichte von vorn, und nichts vom alten Helden bleibt hängen, egal ob der
// Lauf hier oder auf einem anderen Rechner endete.
func TestFreshStart(t *testing.T) {
	for _, away := range []bool{false, true} {
		g := newGame(t, s1, world.Small)
		h := g.S.Hero
		for i, p := range g.W.Places {
			if p.Kind == world.Ruin || p.Kind == world.Tower {
				g.S.World.Bosses = append(g.S.World.Bosses, i)
			}
		}
		g.S.World.Story.Side, g.S.World.Story.Pages = "salzgilde", []int{1}
		g.S.World.Chests, g.S.World.Pins = []string{"1:0"}, []Pin{{X: 3, Y: 3}}
		g.S.Quests = make([]Quest, 2)
		arenaWith(t, g, "wolf", 8, 4)
		r := g.report(EndDeath, "", "", 0, 0)
		if away {
			r.Mode = Iron
			if !g.EndFromHall(r) {
				t.Fatal("Lauf nicht beendet")
			}
		} else {
			g.endRun(r)
		}
		if g.S.Battle != nil || len(g.S.Quests) != 0 || len(g.S.World.Pins) != 0 {
			t.Errorf("fern %v: Kampf, Aufträge oder Wegmarken des alten Helden bleiben", away)
		}
		if !g.SetHero(h, Normal) {
			t.Fatal("neuer Held")
		}
		if g.Act() != "auftakt" || g.StoryGoal() < 0 || len(g.S.World.Chests) != 0 {
			t.Errorf("fern %v: Akt %q, Ziel %d", away, g.Act(), g.StoryGoal())
		}
		if len(g.S.World.Story.Pages) != 1 {
			t.Error("Chronikseiten der Welt verloren")
		}
	}
}
