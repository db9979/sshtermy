package game

import (
	"slices"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

func testShades(n int) (out []Shade) {
	for i := range n {
		out = append(out, Shade{ID: string(rune('a' + i)), Player: "Mara", Name: "Brun", Race: "zwerg", Class: content.Get().Classes[i%12].ID, Level: 4, End: EndDeath, At: t0.Add(-time.Duration(i) * time.Hour)})
	}
	return
}

// TestTraces: Spuren stehen immer am selben Platz, nie auf Orten, nie im
// Tageslauf; ein Stein gibt einmal Erfahrung, ein Geist je Tag.
func TestTraces(t *testing.T) {
	g := newGame(t, s1, world.Small)
	notes := []Note{{ID: "n1", Player: "Mara", Text: "Obacht"}}
	g.SetTraces(testShades(5), notes)
	a := slices.Clone(g.Traces())
	if len(a) != MaxTraces+1 {
		t.Fatalf("%d Spuren", len(a))
	}
	g.SetTraces(testShades(5), notes)
	for i, tr := range g.Traces() {
		if tr.P != a[i].P {
			t.Error("Spur wandert")
		}
		if g.W.PlaceAt(tr.P.X, tr.P.Y) >= 0 || !world.Passable(g.W.At(tr.P.X, tr.P.Y).Biome) {
			t.Error("Spur auf unmöglichem Feld")
		}
	}
	stand := func(p Point) {
		g.S.Pos, g.S.UI.Screen, g.S.Battle = p, "", nil
		if !g.traceStep() {
			t.Fatal("nichts gefunden")
		}
	}
	xp := g.S.Hero.XP
	stand(a[MaxTraces].P)
	once := g.S.Hero.XP
	stand(a[MaxTraces].P)
	if once <= xp || g.S.Hero.XP != once {
		t.Error("Stein: Erfahrung nicht genau einmal")
	}
	g.S.Hero.Salt, g.S.Hero.HP = 100, 1
	stand(a[0].P)
	if !g.Key("1") || g.S.Hero.HP != g.S.Hero.MaxHP() || g.S.Hero.Salt != 100-g.WatchPrice() || g.S.UI.Screen != "" {
		t.Errorf("Totenwache: %d LP, %d Salz", g.S.Hero.HP, g.S.Hero.Salt)
	}
	stand(a[1].P)
	if g.Key("2"); g.S.Battle != nil || !g.ShadeWaits() {
		t.Error("zweiter Geist am selben Tag")
	}
	g.S.Minute += 24 * 60
	if g.Key("2"); g.S.Battle == nil || g.S.Battle.Shade == nil || g.S.Battle.Units[1].Echo != 1 {
		t.Fatal("kein Kampf mit dem Geist")
	}
	inv := len(g.S.Hero.Inv)
	g.S.Battle.Units[1].HP = 0
	g.endBattle(true)
	if len(g.S.Hero.Inv)+len(g.S.After.Loot) <= inv || !slices.Contains(g.S.Met, a[1].ID()) {
		t.Error("Geist ohne Lohn")
	}
	g.SetTraces(testShades(2), notes)
	if len(g.Traces()) != 0 {
		t.Errorf("Besuchtes steht noch da: %d", len(g.Traces()))
	}
	g.S.Daily = "2026-12-22"
	if g.SetTraces(testShades(5), nil); len(g.Traces()) != 0 {
		t.Error("Spuren im Tageslauf")
	}
}

// TestParcels: nur in Siedlungen, nichts Mythisches, und wer zu schwach ist,
// kann es noch nicht tragen.
func TestParcels(t *testing.T) {
	g := newGame(t, s1, world.Small)
	h := &g.S.Hero
	sword := Item{Base: "langschwert", Rar: content.RarRare, Lvl: 9, Dur: 10, MaxDur: 40}
	h.Inv = []Item{sword, {Base: "langschwert", Uniq: "morgenrot", Rar: content.RarMythic, Lvl: 1}}
	for _, i := range g.settlements() {
		g.S.Pos = Point{X: g.W.Places[i].X, Y: g.W.Places[i].Y}
		break
	}
	if !g.CanParcel(0) || g.CanParcel(1) || g.CanParcel(7) {
		t.Fatal("CanParcel")
	}
	it, ok := g.SendParcel(0, "Mara")
	if !ok || len(h.Inv) != 1 {
		t.Fatal("nicht verschickt")
	}
	if !g.Collect(it, "Jonas") || !h.Locked(h.Inv[1]) {
		t.Errorf("Paket Stufe 9 für Stufe 1: %+v", h.Inv)
	}
	g.S.Pos.X++
	if g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y) < 0 && g.Collect(it, "Jonas") {
		t.Error("Rabe mitten in der Wildnis")
	}
}

// TestShadeBalance: der Geist ist fordernd, aber für jede Klasse zu schaffen.
func TestShadeBalance(t *testing.T) {
	if testing.Short() || raceBuild {
		t.Skip()
	}
	const n = 24
	for _, lvl := range []int{3, 5, 6, 7, 8, 9, 11, 13} {
		sum, worst, who := 0, 101, ""
		for _, cl := range content.Get().Classes {
			won := 0
			for i := range n {
				g := classGame(t, cl.ID, lvl)
				typicalHero(g)
				outside(t, g)
				g.S.Minute += int64(i) * 24 * 60
				g.rng.Seed(uint64(i), uint64(lvl))
				s := testShades(12)[i%12]
				g.traces = []Trace{{Shade: &s, P: g.S.Pos}}
				g.S.UI.Screen, g.S.UI.Sel = ScrTrace, 0
				if g.Key("2"); g.S.Battle == nil {
					t.Fatal("kein Kampf")
				}
				for k := 0; g.S.Battle != nil && k < 300; k++ {
					simBot(g)
				}
				if g.S.Death == nil && g.S.Battle == nil {
					won++
				}
			}
			p := won * 100 / n
			sum += p
			if p < worst {
				worst, who = p, cl.ID
			}
		}
		avg := sum / len(content.Get().Classes)
		t.Logf("Stufe %d: Schnitt %d %%, schwächste %s %d %%", lvl, avg, who, worst)
		if avg < 55 || avg > 97 || worst < 20 {
			t.Errorf("Stufe %d unausgewogen", lvl)
		}
	}
}
