package game

import (
	"slices"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/cellar"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// digGame: castGame mit einer gebauten Gruft, prep baut im Editor weiter.
func digGame(t *testing.T, prep func(e *adventure.Editor)) (*Game, int) {
	t.Helper()
	g, w := castGame(t)
	m := g.S.Module
	a := &adventure.Adventure{ID: "test-gruft", Title: "Gruft", Land: adventure.FromWorld(s1, w), Story: adventure.NewStory(w, "Anfang", "Finale", "Ende"),
		Cast: adventure.Cast{Beasts: m.Beasts[:2]}}
	e, err := adventure.NewEditor(a)
	if err != nil {
		t.Fatal(err)
	}
	at := pointOf(w, a.Story.Final.At, world.Ruin)
	e.Goto(at.X, at.Y)
	e.Key("u")
	if e.Dig == nil || e.Dig.At != at {
		t.Fatalf("Baukasten: %+v", e.Dig)
	}
	prep(e)
	raw, err := e.Result().Encode()
	if err != nil {
		t.Fatal(err)
	}
	if a, err = adventure.Decode(raw); err != nil {
		t.Fatal(err)
	}
	n, err := NewModule(a, Normal, t0)
	if err != nil {
		t.Fatal(err)
	}
	n.ChooseTale(TaleOwn, HardNormal)
	if !n.SetHero(g.S.Hero, Normal) {
		t.Fatal("SetHero")
	}
	n.S.Calm = 1 << 30
	return n, w.PlaceAt(at.X, at.Y)
}

// TestDigGame: eine gebaute Gruft steht im Spiel so da, wie sie gezeichnet
// ist, mit ihren Bewohnern und ihrem Herrn, auch nach dem Laden.
func TestDigGame(t *testing.T) {
	var foe, chest Point
	g, i := digGame(t, func(e *adventure.Editor) {
		for range 9 { // höchstens vier Ebenen
			e.Key("a")
		}
		e.Dig.Floor = 0
		l := e.DigLevel()
		l.Foes = nil
		chest, _ = l.Find(cellar.Chest)
		up, _ := l.Find(cellar.Up)
		foe = Point{X: up.X + 1, Y: up.Y}
		e.DigGoto(foe.X, foe.Y)
		e.Dig.Tool = adventure.DigFoe
		for e.Dig.Foe != "w2" {
			e.Key("n")
		}
		e.Key("c")
		e.DigApply()
		for e.DigPlan().Lord != "w1" {
			e.Key("m")
		}
	})
	own := g.S.Module.foes
	if d := g.CryptDepth(i); d != adventure.MaxLevels {
		t.Fatalf("%d Ebenen", d)
	}
	if b, ok := g.BossOf(i); !ok || b.Name.S() != own[0].Name.S() || b.HP <= own[0].HP || g.SealPlace(i) {
		t.Errorf("Herr %+v, gewöhnlich %d Leben", b, own[0].HP)
	}
	p := g.W.Places[i]
	g.S.Pos = Point{X: p.X, Y: p.Y}
	g.enterCrypt()
	c := g.S.Crypt
	if c == nil || len(c.Mobs) != 1 || c.Mobs[0].Enemy != own[1].ID || c.Mobs[0].X != foe.X || c.Mobs[0].Y != foe.Y {
		t.Fatalf("Bewohner: %+v", c)
	}
	if g.CryptAt(chest.X, chest.Y) != CChest || g.CryptAt(c.Pos.X, c.Pos.Y) != CUp {
		t.Error("Ebene steht anders da als gezeichnet")
	}
	g.S.World.Chests = append(g.S.World.Chests, chestKey(i, 0))
	g.newFloor(0, true)
	if g.CryptAt(chest.X, chest.Y) != CFloor || g.CryptAt(c.Pos.X, c.Pos.Y) != CDown {
		t.Error("geleerte Truhe oder Ankunft von unten falsch")
	}
	g.newFloor(adventure.MaxLevels-1, false)
	m := g.S.Crypt.Mobs[len(g.S.Crypt.Mobs)-1]
	if !m.Boss || m.Enemy != own[0].ID || g.CryptAt(m.X, m.Y) != CAltar {
		t.Errorf("Herr unten: %+v", m)
	}
	raw, err := g.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	l, err := Load(raw, false)
	if err != nil || l.S.Crypt == nil || l.CryptDepth(i) != adventure.MaxLevels || !slices.Equal(l.cryptCells(), g.cryptCells()) {
		t.Fatalf("nach dem Laden anders: %v", err)
	}
}

// TestDigLords: jeden Herrn des Spiels gibt es weiter nur einmal, und zwar
// dort, wo ihn der Verfasser haben will. In den Geschichten des Spiels gilt
// die Wahl nicht.
func TestDigLords(t *testing.T) {
	want := ""
	g, i := digGame(t, func(e *adventure.Editor) {
		lords := e.A.Lords()
		want = lords[len(lords)-1]
		e.Key("v")
		for e.DigPlan().Lord != want {
			e.Key("m")
		}
	})
	n := 0
	for k := range g.W.Places {
		if b, ok := g.BossOf(k); ok && b.ID == want && b.Boss {
			if n++; k != i {
				t.Errorf("Herr sitzt in %s", g.W.Places[k].Name)
			}
		}
	}
	if n != 1 {
		t.Errorf("Herr %d×", n)
	}
	g.S.World.Story.ID, g.lords = TaleSalt, nil
	if _, ok := g.builtLord(i); ok {
		t.Error("Wahl des Verfassers in fremder Geschichte")
	}
}

// TestDigBad: Unbrauchbares aus einer Datei wird abgewiesen oder geglättet,
// ein Plan ohne Weg gilt nicht.
func TestDigBad(t *testing.T) {
	g, i := digGame(t, func(*adventure.Editor) {})
	m := g.S.Module
	for name, bad := range map[string]func(c *adventure.Cast){
		"Zeichen":   func(c *adventure.Cast) { c.Plans[0].Levels[0].Rows[3] = "x" + c.Plans[0].Levels[0].Rows[3][1:] },
		"Zeilen":    func(c *adventure.Cast) { c.Plans[0].Levels[0].Rows = c.Plans[0].Levels[0].Rows[1:] },
		"leer":      func(c *adventure.Cast) { c.Plans[0].Levels = nil },
		"doppelt":   func(c *adventure.Cast) { c.Plans = append(c.Plans, c.Plans[0]) },
		"überfüllt": func(c *adventure.Cast) { c.Plans[0].Levels[0].Foes = make([]cellar.Foe, adventure.MaxFoes+1) },
	} {
		c := m.Clone()
		bad(&c)
		if c.Clean() == nil {
			t.Errorf("%s: angenommen", name)
		}
	}
	c := m.Clone()
	at, _ := c.Plans[0].Levels[0].Find(cellar.Up)
	c.Plans[0].Lord = "salzkoenig"
	c.Plans[0].Levels[0].Foes = []cellar.Foe{{X: at.X, Y: at.Y}, {X: at.X + 1, Y: at.Y, Kind: "gibtsnicht", N: 99}}
	if err := c.Clean(); err != nil || c.Plans[0].Lord != "" || len(c.Plans[0].Levels[0].Foes) != 1 || c.Plans[0].Levels[0].Foes[0].N != 0 {
		t.Errorf("nicht geglättet: %v %+v", err, c.Plans[0].Levels[0].Foes)
	}
	m.Plans[0].Levels[0].Set(at.X, at.Y, cellar.Floor)
	m.learn()
	if g.planOf(i) != nil {
		t.Error("Plan ohne Weg gilt")
	}
}
