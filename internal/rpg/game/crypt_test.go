package game

import (
	"slices"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// atPlace: Held auf den ersten Ort der Art.
func atPlace(t *testing.T, g *Game, kind world.PlaceKind, final bool) int {
	t.Helper()
	for i, pl := range g.W.Places {
		if pl.Kind == kind && (i == g.FinalTower()) == final {
			g.S.Pos = Point{X: pl.X, Y: pl.Y}
			return i
		}
	}
	t.Fatalf("kein Ort der Art %v", kind)
	return -1
}

// pathTo: Weg durch die Ebene (ohne Wände) zum ersten Feld der Art want.
func pathTo(g *Game, want CTile) []Point {
	c := g.S.Crypt
	prev := map[Point]Point{c.Pos: c.Pos}
	q := []Point{c.Pos}
	for len(q) > 0 {
		p := q[0]
		q = q[1:]
		if g.CryptAt(p.X, p.Y) == want && p != c.Pos {
			var path []Point
			for p != c.Pos {
				path = append([]Point{p}, path...)
				p = prev[p]
			}
			return path
		}
		for _, d := range dirs8 {
			n := Point{X: p.X + d.X, Y: p.Y + d.Y}
			if _, seen := prev[n]; seen || g.CryptAt(n.X, n.Y) == CWall || g.CryptAt(n.X, n.Y) == CRiddle && want != CRiddle {
				continue
			}
			prev[n] = p
			q = append(q, n)
		}
	}
	return nil
}

func cryptWalk(t *testing.T, g *Game, path []Point) {
	t.Helper()
	for _, p := range path {
		c := g.S.Crypt
		if c == nil {
			return
		}
		c.Mobs = nil // Weg-Test ohne Kämpfe
		for k, d := range dirs {
			if len(k) == 1 && d == (Point{X: p.X - c.Pos.X, Y: p.Y - c.Pos.Y}) {
				g.Key(k)
				break
			}
		}
	}
}

// TestCryptLayouts: jede Ebene jeder Gruft ist zusammenhängend, fest aus dem
// Seed und hat Ein- und Ausgang.
func TestCryptLayouts(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	n := 0
	for i := range g.W.Places {
		depth := g.CryptDepth(i)
		for f := range depth {
			g.S.Crypt = &Crypt{Place: i, Floor: f, Fight: -1}
			a := slices.Clone(g.cryptCells())
			g.S.Crypt.cells = nil
			if !slices.Equal(a, g.cryptCells()) {
				t.Fatal("Ebene nicht fest")
			}
			for k, c := range a {
				if c == CUp {
					g.S.Crypt.Pos = Point{X: k % CryptW, Y: k / CryptW}
				}
			}
			goal := CDown
			if f+1 == depth {
				goal = CAltar
			}
			if pathTo(g, goal) == nil {
				t.Fatalf("Ort %d Ebene %d: kein Weg zum Ziel", i, f)
			}
			n++
		}
	}
	g.S.Crypt = nil
	if n < 6 {
		t.Fatalf("nur %d Ebenen", n)
	}
}

// TestBosses: jede Ruine und jeder Turm hat einen Herrn, der fernste Turm den
// Endgegner, fernere Orte keine schwächeren Herren.
func TestBosses(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	ft := g.FinalTower()
	if ft < 0 {
		t.Fatal("kein Turm")
	}
	if b, _ := g.BossOf(ft); !b.Final || g.CryptDepth(ft) != 4 {
		t.Fatalf("Endgegner falsch: %s", b.ID)
	}
	for i, pl := range g.W.Places {
		b, ok := g.BossOf(i)
		if (pl.Kind == world.Ruin || pl.Kind == world.Tower) != ok {
			t.Fatalf("Ort %d (%v): Herr %v", i, pl.Kind, ok)
		}
		if ok && b.Boss != (i == ft || g.SealPlace(i)) {
			t.Fatalf("Ort %d: Herr %v, Siegel %v", i, b.Boss, g.SealPlace(i))
		}
		if ok && b.Boss && (b.Lore.De == "" || b.Lore.En == "") {
			t.Fatalf("Herr %s unvollständig", b.ID)
		}
	}
	bosses, finals := 0, 0 // sieben Herren und der König, dazu ein Endgegner je weiterer Geschichte
	for _, e := range content.Get().Enemies {
		if e.Boss {
			if e.Tale == "" {
				bosses++
			} else {
				finals++
			}
			if _, ok := content.Get().Enemy(e.Summon); !ok && e.Summon != "" {
				t.Errorf("%s ruft Unbekannte", e.ID)
			}
		}
	}
	if bosses != 8 || finals != 7 {
		t.Fatalf("%d Bosse, %d weitere Endgegner", bosses, finals)
	}
}

// TestCryptWalk: hinab, Truhe, weiter, wieder hinauf und hinaus.
func TestCryptWalk(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	i := atPlace(t, g, world.Ruin, false)
	g.Key(">")
	if !g.InCrypt() || g.S.Crypt.Place != i || g.S.Crypt.Floor != 0 {
		t.Fatal("nicht in der Gruft")
	}
	if p := pathTo(g, CChest); p != nil {
		salt, inv := g.S.Hero.Salt, len(g.S.Hero.Inv)
		cryptWalk(t, g, p)
		if g.S.Hero.Salt <= salt || len(g.S.Hero.Inv) <= inv || !slices.Contains(g.S.World.Chests, chestKey(i, 0)) {
			t.Fatal("Truhe leer")
		}
	}
	cryptWalk(t, g, pathTo(g, CDown))
	if g.S.Crypt.Floor != 1 || g.CryptAt(g.S.Crypt.Pos.X, g.S.Crypt.Pos.Y) != CUp {
		t.Fatalf("Ebene %d", g.S.Crypt.Floor)
	}
	// Speichern und Laden mitten in der Gruft
	data, _ := g.Marshal()
	g2, err := Load(data, false)
	if err != nil || g2.S.Crypt == nil || g2.S.Crypt.Floor != 1 || g2.S.Crypt.Pos != g.S.Crypt.Pos {
		t.Fatal("Gruft nach dem Laden weg", err)
	}
	// zurück: die Truhe der ersten Ebene bleibt offen
	g.Key("<")
	if g.S.Crypt.Floor != 0 || g.CryptAt(g.S.Crypt.Pos.X, g.S.Crypt.Pos.Y) != CDown {
		t.Fatal("nicht zurück auf Ebene 1")
	}
	if pathTo(g, CChest) != nil && slices.Contains(g.S.World.Chests, chestKey(i, 0)) {
		t.Fatal("Truhe wieder da")
	}
	cryptWalk(t, g, pathTo(g, CUp))
	if g.InCrypt() {
		t.Fatal("nicht hinaus")
	}
}

// TestBossFight: der Herr ruft Hilfe, fällt und lässt Beute; danach bleibt er tot.
func TestBossFight(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	i := g.StoryGoal() // ein Herr mit Siegel in einer Ruine
	g.S.Pos = Point{X: g.W.Places[i].X, Y: g.W.Places[i].Y}
	g.S.Mode = Lenient
	h := &g.S.Hero
	for h.Level < 12 {
		h.GainXP(XPToNext(h.Level))
	}
	h.Restore()
	g.Key(">")
	cryptWalk(t, g, pathTo(g, CDown))
	c := g.S.Crypt
	if c.Floor+1 != g.CryptDepth(i) {
		t.Fatal("nicht unten")
	}
	k := slices.IndexFunc(c.Mobs, func(m Mob) bool { return m.Boss })
	if k < 0 {
		t.Fatal("kein Herr")
	}
	boss := c.Mobs[k]
	inv := len(h.Inv)
	if !g.cryptFight(k) || g.S.Battle == nil {
		t.Fatal("kein Kampf")
	}
	e, _ := content.Get().Enemy(boss.Enemy)
	called := false
	for turns := 0; g.S.Battle != nil && turns < 500; turns++ {
		if len(g.S.Battle.Units) > 2 {
			called = true
		}
		h.HP = h.MaxHP() // der Test prüft den Boss, nicht das Glück
		botTurn(g)
	}
	if g.S.Battle != nil || !g.BossDown(i) || h.Stats.Bosses != 1 {
		t.Fatal("Herr nicht besiegt")
	}
	if e.Summon != "" && !called {
		t.Fatal("Herr rief keine Hilfe")
	}
	if g.S.UI.Screen != ScrAfter || len(g.S.After.Loot) < 2 {
		t.Fatal("Herr ohne Beute zum Aufnehmen")
	}
	g.Key("a")
	g.Key("enter")
	if len(h.Inv) <= inv {
		t.Fatal("keine Beute")
	}
	g.Key("<")
	cryptWalk(t, g, pathTo(g, CDown))
	if slices.ContainsFunc(g.S.Crypt.Mobs, func(m Mob) bool { return m.Boss }) {
		t.Fatal("Herr wieder auferstanden")
	}
}

// TestVictory: der Salzlose König fällt, der Lauf endet als Sieg in den Hallen.
func TestVictory(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	i := atPlace(t, g, world.Tower, true)
	g.Key(">")
	if g.S.Crypt != nil || g.S.Log[len(g.S.Log)-1].Kind != EvGateShut {
		t.Fatal("Tor des Königs ohne Siegel offen")
	}
	for j := range g.W.Places {
		if g.SealPlace(j) && g.Seals() < SealsNeeded {
			g.S.World.Bosses = append(g.S.World.Bosses, j)
		}
	}
	// Siegel allein reichen nicht: das Ende hängt an der Wahl
	g.Key(">")
	if g.S.Crypt != nil || g.S.Log[len(g.S.Log)-1].Kind != EvGateSide {
		t.Fatal("Tor des Königs ohne Wahl offen")
	}
	g.ChooseSide("grauer_orden")
	g.Key(">")
	for g.S.Crypt.Floor+1 < g.CryptDepth(i) {
		cryptWalk(t, g, pathTo(g, CDown))
	}
	c := g.S.Crypt
	k := slices.IndexFunc(c.Mobs, func(m Mob) bool { return m.Boss })
	if k < 0 || c.Mobs[k].Enemy != "salzloser_koenig" {
		t.Fatal("kein König")
	}
	g.cryptFight(k)
	b := g.S.Battle
	for j := 1; j < len(b.Units); j++ {
		b.Units[j].HP = 0
	}
	g.kill(1)
	if g.S.Death == nil || g.S.Death.End != EndVictory || g.InCrypt() || len(g.S.HallPending) != 1 || g.NeedsHero() || !g.Won() {
		t.Fatalf("kein Sieg: %+v", g.S.Death)
	}
}

// TestDeathInCrypt: wer in der Gruft stirbt, erwacht draußen.
func TestDeathInCrypt(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	atPlace(t, g, world.Ruin, false)
	g.Key(">")
	g.die("fall", "", 0, 0)
	if g.InCrypt() {
		t.Fatal("tot und noch in der Gruft")
	}
}
