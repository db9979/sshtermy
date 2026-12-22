package game

import (
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// TestNemesis: wer einen Helden erschlägt, bekommt Namen und Rang, taucht
// wieder auf und lässt bei seinem Ende reiche Beute.
func TestNemesis(t *testing.T) {
	g := classGame(t, "krieger", 6)
	g.markNemesis("rattenkoenig", false)
	if g.S.World.Nemesis != nil {
		t.Fatal("Herr als Erzfeind")
	}
	g.markNemesis("wolf", false)
	n := g.S.World.Nemesis
	if n == nil || n.Enemy != "wolf" || n.Rank != 1 || n.Kills != 1 || n.Name == "" {
		t.Fatalf("Erzfeind: %+v", n)
	}
	g.markNemesis("ratte", false)
	if n.Enemy != "wolf" || n.Kills != 1 {
		t.Fatal("anderer Gegner ersetzt den Erzfeind")
	}
	g.markNemesis("wolf", true)
	if n.Rank != 2 || n.Kills != 2 {
		t.Fatalf("Aufstieg: %+v", n)
	}
	base, _ := content.Get().Enemy("wolf")
	if b := boosted(base, 2); b.HP <= base.HP || b.Hit <= base.Hit || b.XP <= base.XP {
		t.Fatal("Erzfeind nicht stärker")
	}
	// taucht nach der Ruhezeit auf
	g.S.Minute += 4 * 24 * 60
	seen := false
	for range 60 {
		g.S.Turn++
		if g.startBattle(world.Forest) {
			if b := g.S.Battle; b.Units[1].Nem == 2 {
				seen = true
				if b.Units[1].HP != boosted(base, 2).HP {
					t.Fatal("Lebenspunkte nicht verstärkt")
				}
				break
			}
			g.S.Battle = nil
		}
	}
	if !seen {
		t.Fatal("Erzfeind taucht nie auf")
	}
	g.kill(1)
	if g.S.World.Nemesis != nil {
		t.Fatal("Erzfeind lebt weiter")
	}
	g.TakeAll()
	rare := false
	for _, it := range g.S.Hero.Inv {
		rare = rare || it.Rar >= content.RarRare
	}
	if !rare || g.S.Hero.Mats["seelensplitter"] < 1 {
		t.Fatalf("Rache ohne Beute: %v", g.S.Hero.Mats)
	}
	// Tod durch den Erzfeind im Kampf: Rang steigt über den Lauf hinaus
	g.markNemesis("wolf", false)
	g.S.Minute += 4 * 24 * 60
	for g.S.Battle == nil || g.S.Battle.Units[1].Nem == 0 {
		g.S.Battle = nil
		g.S.Turn++
		g.startBattle(world.Forest)
	}
	g.S.Hero.HP = 1
	g.hurtHero(50, "wolf", "")
	if g.S.World.Nemesis.Rank != 2 {
		t.Fatalf("Rang nach Tod: %+v", g.S.World.Nemesis)
	}
}

// TestWeather: fest je Seed und Zeit, sinnvolle Verteilung, mit Wirkung.
func TestWeather(t *testing.T) {
	g := classGame(t, "waldlaeufer", 4)
	n := map[string]int{}
	for slot := range 400 {
		w := g.weatherAt(int64(slot) * 6 * 60)
		if w != g.weatherAt(int64(slot)*6*60+359) {
			t.Fatal("Wetter wechselt innerhalb von sechs Stunden")
		}
		n[w]++
	}
	if n[WClear] < 160 || n[WRain] < 60 || n[WFog] < 30 || n[WStorm] < 10 {
		t.Fatalf("Verteilung %v", n)
	}
	find := func(want string) {
		for g.Weather() != want {
			g.S.Minute += 6 * 60
		}
	}
	find(WClear)
	clear := g.SightRange()
	find(WFog)
	if g.SightRange() >= clear && clear > 2 {
		t.Fatal("Nebel kürzt die Sicht nicht")
	}
	find(WStorm)
	g.Fight()
	storm := g.RangedBonus()
	g.S.Battle.Weather = WClear
	if g.RangedBonus() != storm+2 {
		t.Fatal("Sturm stört Fernangriffe nicht")
	}
	g.S.Battle.Weather = WRain
	g.S.Battle.set(5, 3, TGrass, 0)
	g.element("fire", Point{X: 5, Y: 3}, true)
	if g.S.Battle.At(5, 3) == TFire {
		t.Fatal("nasses Gras brennt")
	}
}

// TestWars: jede Woche ein Zusammenstoß, lange Abwesenheit höchstens vier.
func TestWars(t *testing.T) {
	g := classGame(t, "krieger", 3)
	g.pass(7 * 24 * 60)
	if len(g.S.World.Power) == 0 || g.S.World.WarWeek != 1 {
		t.Fatalf("keine Woche nachgerechnet: %v", g.S.World.Power)
	}
	wars := func() int {
		c := 0
		for _, e := range g.S.Log {
			if e.Kind == EvWar {
				c++
			}
		}
		return c
	}
	before := wars()
	g.pass(20 * 7 * 24 * 60)
	if d := wars() - before; d != 4 {
		t.Fatalf("%d Zusammenstöße nach 20 Wochen", d)
	}
	sum := 0
	for _, v := range g.S.World.Power {
		sum += v
		if v < -maxPower || v > maxPower {
			t.Fatal("Macht ohne Grenze")
		}
	}
	if sum != 0 {
		t.Fatalf("Macht entsteht aus dem Nichts: %v", g.S.World.Power)
	}
	if hi, lo := g.Strongest(); hi == "" || hi == lo {
		t.Fatal("keine Stärkste")
	}
	g.S.World.Power["gibtsnicht"] = 99
	g.S.World.Power["salzgilde"] = 99
	g.sanitizeLively()
	if _, ok := g.S.World.Power["gibtsnicht"]; ok || g.Power("salzgilde") != maxPower {
		t.Fatal("sanitize")
	}
}

// TestAmbush: im Hinterhalt stehen die Gegner nah; nachts, im Nebel und im
// Wald kommt das öfter vor, wachsame Spurenleser halbieren es.
func TestAmbush(t *testing.T) {
	g := classGame(t, "magier", 3)
	w, _ := content.Get().Enemy("wolf")
	g.ambushNext = true
	if !g.battleWith("wiese", w, 1) {
		t.Fatal("kein Kampf")
	}
	b := g.S.Battle
	if !b.Ambush || b.Units[1].X != ArenaW-2-AmbushShift {
		t.Fatalf("Hinterhalt: %v, Gegner bei %d", b.Ambush, b.Units[1].X)
	}
	if g.ambushNext {
		t.Fatal("Hinterhalt bleibt hängen")
	}
	g.S.Battle = nil
	count := func(bk string, night bool) int {
		n := 0
		for i := range 2000 {
			g.S.Turn = uint64(i)
			g.S.Minute = 12 * 60 // Mittag
			if night {
				g.S.Minute = 23 * 60
			}
			if g.rollAmbush(bk) {
				n++
			}
		}
		return n
	}
	day, night, forest := count("wiese", false), count("wiese", true), count("wald", false)
	g.S.Hero.Level = 1
	if count("wald", true) != 0 {
		t.Fatal("Hinterhalt für Anfänger")
	}
	if day < 250 || day > 600 || night <= day || forest <= day {
		t.Fatalf("Hinterhalte je 2000: Tag %d, Nacht %d, Wald %d", day, night, forest)
	}
}

// TestGrit: ein einzelner Treffer tötet nie aus mehr als halbem Leben, aus
// der Hälfte oder weniger aber schon.
func TestGrit(t *testing.T) {
	g := classGame(t, "magier", 2)
	w, _ := content.Get().Enemy("wolf")
	if !g.battleWith("wiese", w, 1) {
		t.Fatal("kein Kampf")
	}
	h := &g.S.Hero
	h.HP = h.MaxHP()
	g.hurtHero(999, "wolf", "")
	if g.S.Death != nil || h.HP != 1 || g.S.Log[len(g.S.Log)-1].Kind != EvGrit {
		t.Fatalf("Held tot oder nicht auf 1: %d", h.HP)
	}
	g.hurtHero(999, "wolf", "")
	if g.S.Death == nil {
		t.Fatal("aus 1 Lebenspunkt überlebt")
	}
}
