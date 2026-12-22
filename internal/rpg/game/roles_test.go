package game

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

func roleFight(t *testing.T, ids ...string) *Game {
	t.Helper()
	g := classGame(t, "krieger", 6)
	e, ok := content.Get().Enemy(ids[0])
	if !ok || !g.battleWith("wiese", e, 1) {
		t.Fatal("kein Kampf")
	}
	b := g.S.Battle
	for i := range b.Cells {
		b.Cells[i] = TFloor
	}
	for k, id := range ids[1:] {
		m, _ := content.Get().Enemy(id)
		b.Units = append(b.Units, Unit{Enemy: id, N: 1, X: 9, Y: k, HP: m.HP})
		b.Order = append(b.Order, len(b.Units)-1)
	}
	return g
}

func put(b *Battle, i, x, y int) { b.Units[i].X, b.Units[i].Y = x, y }

// TestRolesKnown: jeder gewöhnliche Gegner hat eine Rolle, die es gibt.
func TestRolesKnown(t *testing.T) {
	seen := map[string]int{}
	for _, e := range content.Get().Enemies {
		if e.Boss {
			continue
		}
		if !slices.Contains(Roles, e.Role) {
			t.Errorf("%s: Rolle %q", e.ID, e.Role)
		}
		seen[e.Role]++
	}
	for _, r := range Roles {
		if seen[r] < 2 {
			t.Errorf("Rolle %s nur %d-mal", r, seen[r])
		}
	}
}

// TestRoles: jede Rolle tut, was die Anzeige verspricht.
func TestRoles(t *testing.T) {
	// Schildträger deckt Nachbarn, nicht sich selbst
	g := roleFight(t, "kultist", "todesritter")
	b := g.S.Battle
	put(b, 0, 0, 0)
	put(b, 1, 6, 3)
	put(b, 2, 9, 3)
	free := b.UnitAC(1, false)
	put(b, 2, 7, 3)
	if b.UnitAC(1, false) != free+shieldAC || b.Guarded(2) {
		t.Error("Schild deckt nicht")
	}
	// Heiler heilt, höchstens nach seiner Stufe, und nicht jede Runde
	b.Units[2].HP = 10
	k, _ := content.Get().Enemy("kultist")
	if !g.roleTurn(1, k) || b.Units[2].HP != 10+mendLevel*k.Level || g.roleTurn(1, k) {
		t.Errorf("Heiler: %d", b.Units[2].HP)
	}
	// Rudel und Schleicher treffen besser
	g = roleFight(t, "wolf", "schatten")
	b = g.S.Battle
	put(b, 0, 5, 3)
	put(b, 1, 5, 4)
	put(b, 2, 9, 0)
	alone := b.foe(1, false).Hit
	put(b, 2, 5, 2)
	if b.foe(1, false).Hit != alone+packHit {
		t.Error("Rudel")
	}
	first := b.foe(2, false).Hit
	b.Units[2].Struck = true
	if b.foe(2, false).Hit != first-sneakHit {
		t.Error("Schleicher")
	}
	// Feigling läuft und entkommt über den Rand
	g = roleFight(t, "wegelagerer")
	b = g.S.Battle
	put(b, 0, 8, 3)
	put(b, 1, 9, 3)
	b.Units[1].HP = 1
	xp := g.S.Hero.XP
	w, _ := content.Get().Enemy("wegelagerer")
	for range 6 {
		if g.S.Battle != nil {
			g.roleTurn(1, w)
		}
	}
	if g.S.Battle != nil || g.S.After == nil || g.S.After.Foes[0].Killed != 0 || g.S.Hero.XP <= xp {
		t.Errorf("Feigling: %+v", g.S.After)
	}
}

// TestFleePrice: Flucht kostet, was angezeigt wird; mit „disengage“ nichts.
func TestFleePrice(t *testing.T) {
	g := roleFight(t, "wolf", "armbruster", "mumie")
	b := g.S.Battle
	put(b, 0, 0, 3)
	put(b, 1, 2, 3) // schnell: holt ihn ein
	put(b, 2, 5, 3) // schießt
	put(b, 3, 9, 6) // langsam und weit weg
	g.S.Hero.Salt = 200
	g.S.Hero.HP = g.S.Hero.MaxHP()
	hits, salt := g.FleePrice()
	if !slices.Equal(hits, []int{1, 2}) || salt != 20 {
		t.Fatal(hits, salt)
	}
	g.heroMove(Point{X: -1})
	if g.S.Battle != nil || g.S.Hero.Salt != 180 {
		t.Error("Salz", g.S.Hero.Salt)
	}
}

// TestMixedGroups: gemischte Gruppen kommen vor und bleiben zu schaffen.
func TestMixedGroups(t *testing.T) {
	if raceBuild {
		t.Skip("lange Simulation")
	}
	mixed, groups, wins := 0, 0, 0
	for _, cl := range content.Get().Classes {
		g := classGame(t, cl.ID, 8)
		typicalHero(g)
		for f := range uint64(40) {
			g.rng = rand.NewPCG(f, 8)
			g.S.Turn++
			g.S.Hero.Restore()
			if !g.Fight() {
				t.Fatal("kein Kampf")
			}
			b := g.S.Battle
			if len(b.Units) > 2 {
				groups++
			}
			if len(b.Units) < 3 || b.Units[1].Enemy == b.Units[len(b.Units)-1].Enemy {
				g.S.Battle = nil
				continue
			}
			mixed++
			for k := 0; g.S.Battle != nil && k < 300; k++ {
				simBot(g)
			}
			if g.S.Battle == nil && g.S.Death == nil {
				wins++
			}
			g.S.Battle, g.S.Death, g.S.UI.Screen, g.S.Hero.Level = nil, nil, "", 8
		}
	}
	t.Logf("%d von %d Gruppen gemischt, %d %% gewonnen", mixed, groups, wins*100/max(1, mixed))
	if mixed*100 < groups*20 || wins*100 < mixed*75 {
		t.Error("gemischte Gruppen zu selten oder zu schwer")
	}
}
