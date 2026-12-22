package game

import (
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// lootRun: Funde eines Helden, der bis Stufe top spielt: gewöhnliche Kämpfe,
// alle zwei Stufen eine Gruft mit drei Truhen und Wächter oder Herr.
func lootRun(t *testing.T, class string, run, top int) (rars [content.NumRarities]int, ups int) {
	g := classGame(t, class, 1)
	g.rng.Seed(uint64(run), 11)
	g.S.Seed.Number = run % 100
	h := &g.S.Hero
	take := func(it Item) {
		if it.BaseOf().IsUse() {
			return
		}
		rars[it.Rar]++
		it.Unknown = false
		if v, ok := g.Judge(it); ok && v.Total > 0 {
			ups++
			nh := h.wearing(it)
			h.Equip = nh.Equip
		}
		if it.Mythic() {
			g.keepsakes()
			if _, ok := g.S.Finds[it.Uniq]; !ok {
				if g.S.Finds == nil {
					g.S.Finds = map[string]Find{}
				}
				g.S.Finds[it.Uniq] = Find{Hero: "x"}
			}
		}
	}
	a := &Aftermath{}
	src := func(f func()) { // sammelt, was gain() bringt
		a.Loot = nil
		g.looting = a
		f()
		g.looting = nil
		for _, it := range a.Loot {
			take(it)
		}
	}
	for h.Level < top {
		var es []content.Enemy
		for _, e := range content.Get().Enemies {
			if !e.Boss && e.Level >= h.Level-2 && e.Level <= h.Level+1 {
				es = append(es, e)
			}
		}
		lvl := h.Level
		for h.Level == lvl {
			e := es[pick(g.rng, len(es))]
			g.S.Turn++
			h.Stats.Kills++
			g.S.Battle = &Battle{}
			g.dropFrom(e)
			loot := g.S.Battle.Loot
			g.S.Battle = nil
			for _, it := range loot {
				take(it)
			}
			h.GainXP(e.XP)
		}
		if lvl%2 == 0 {
			for f := range 3 {
				g.S.Turn += 5
				src(func() {
					g.gain(rollItem(g.rng, lvl+1+f, content.RarUncommon, content.RarSet))
					g.gainMythic(mythCrypt)
				})
			}
			g.S.Turn++
			src(func() {
				if lvl >= 6 {
					g.gain(rollItem(g.rng, lvl+2, content.RarLegendary, content.RarSet))
					g.gainMythic(mythLord)
				} else {
					g.gain(rollItem(g.rng, lvl+1, content.RarRare, content.RarEpic))
					g.gainMythic(mythGuard)
				}
			})
		}
	}
	return rars, ups
}

// TestLootBalance: Looten lohnt sich, ohne dass es Glanzstücke regnet. Ein
// Lauf bis Stufe 12 bringt im Schnitt ein mythisches Stück und einige
// legendäre, einzigartige und Set-Teile.
func TestLootBalance(t *testing.T) {
	const runs = 40
	for _, class := range []string{"krieger", "magier", "waldlaeufer"} {
		var sum [content.NumRarities]float64
		ups, none := 0.0, 0
		for n := range runs {
			r, u := lootRun(t, class, n, 12)
			for i := range r {
				sum[i] += float64(r[i]) / runs
			}
			ups += float64(u) / runs
			if r[content.RarMythic] == 0 {
				none++
			}
		}
		top := sum[content.RarLegendary] + sum[content.RarUnique] + sum[content.RarSet]
		all := 0.0
		for _, x := range sum {
			all += x
		}
		t.Logf("%s: je Lauf %.1f Stücke %.1f, Glanzstücke %.1f, mythisch %.2f (ohne: %d von %d Läufen), Verbesserungen %.1f", class, all, sum, top, sum[content.RarMythic], none, runs, ups)
		if m := sum[content.RarMythic]; m < 0.8 || m > 2.2 {
			t.Errorf("%s: %.2f mythische Stücke je Lauf, gewollt 0,8 bis 2,2", class, m)
		}
		if top < 3 || top > 9 {
			t.Errorf("%s: %.1f Glanzstücke je Lauf, gewollt 3 bis 9", class, top)
		}
		if common := sum[content.RarCommon] / all; common > 0.45 {
			t.Errorf("%s: %.0f %% gewöhnlich", class, common*100)
		}
		if ups < 7 || ups > 20 {
			t.Errorf("%s: %.1f Verbesserungen je Lauf, gewollt 7 bis 20", class, ups)
		}
	}
}

// TestMythicBalance: ein mythisches Stück macht stark, aber nicht
// unbesiegbar: höchstens drei Viertel mehr als ein legendäres derselben Art.
func TestMythicBalance(t *testing.T) {
	type key struct {
		class string
		lvl   int
	}
	games := map[key]*Game{}
	for _, c := range content.Get().Classes {
		for _, lvl := range []int{8, 16} {
			games[key{c.ID, lvl}] = gearGame(t, c.ID, lvl)
		}
	}
	for _, u := range content.Get().Items.Uniques {
		if !u.Mythic {
			continue
		}
		best := -100
		for _, c := range content.Get().Classes {
			for _, lvl := range []int{8, 16} {
				g := games[key{c.ID, lvl}]
				old := g.S.Hero.Equip
				// Vergleich mit einem legendären Stück derselben Art
				leg := newItem(u.Base, content.RarLegendary, lvl)
				for range 4 {
					leg.addAffix(g.rng)
				}
				nh := g.S.Hero.wearing(leg)
				g.S.Hero.Equip = nh.Equip
				it := newItem(u.Base, content.RarMythic, lvl)
				it.Uniq = u.ID
				v, ok := g.Judge(it)
				g.S.Hero.Equip = old
				if !ok {
					t.Fatalf("%s nicht anlegbar", u.ID)
				}
				if v.Total > 75 {
					t.Errorf("%s für %s auf Stufe %d: %+d %%", u.ID, c.ID, lvl, v.Total)
				}
				best = max(best, v.Total)
			}
		}
		t.Logf("%s: bester Zuwachs %+d %%", u.ID, best)
		if best < 8 {
			t.Errorf("%s lohnt sich für niemanden (%+d %%)", u.ID, best)
		}
	}
}

// gearGame: Held der Stufe lvl mit seltener Ausrüstung auf jedem Platz.
func gearGame(t *testing.T, class string, lvl int) *Game {
	g := classGame(t, class, lvl)
	h := &g.S.Hero
	for range 40 {
		it := rollItem(g.rng, lvl, content.RarRare, content.RarEpic)
		it.Unknown = false
		if v, ok := g.Judge(it); ok && v.Total > 0 {
			nh := h.wearing(it)
			h.Equip = nh.Equip
		}
	}
	return g
}

func wearMythic(g *Game, id string) *Item {
	u, _ := content.Get().Unique(id)
	it := newItem(u.Base, content.RarMythic, max(g.S.Hero.Level, u.Level))
	it.Uniq = id
	nh := g.S.Hero.wearing(it)
	g.S.Hero.Equip = nh.Equip
	for _, x := range g.S.Hero.Equip {
		if x != nil && x.Uniq == id {
			return x
		}
	}
	return nil
}

// TestMythicPowers: jede Kraft wirkt im echten Kampf und meldet sich im
// Protokoll.
func TestMythicPowers(t *testing.T) {
	seen := map[string]bool{}
	for _, u := range content.Get().Items.Uniques {
		if !u.Mythic || seen[u.Power] {
			continue
		}
		seen[u.Power] = true
		if u.Power == "gluecksfund" {
			continue // wirkt beim Fallenlassen, siehe unten
		}
		ok := false
		for n := uint64(0); n < 40 && !ok; n++ {
			g := classGame(t, "magier", 9)
			if u.Power != "quell" {
				g = classGame(t, "krieger", 9)
			}
			g.rng.Seed(n, 5)
			wearMythic(g, u.ID)
			e, _ := content.Get().Enemy("wolf")
			if u.Power == "phoenix" { // muss treffen, bevor der Held sich heilt
				e, _ = content.Get().Enemy("waldtroll")
			}
			g.battleWith("grass", e, 3)
			if u.Power == "phoenix" {
				g.S.Hero.HP = 3
			}
			if u.Power == "ernte" {
				g.S.Hero.HP = g.S.Hero.MaxHP() / 2
			}
			for range 120 {
				if g.S.Battle == nil {
					break
				}
				simBot(g)
			}
			for _, l := range g.S.Log {
				ok = ok || l.Kind == EvPower && l.Arg == u.Power
			}
		}
		if !ok {
			t.Errorf("%s (%s) wirkt nie", u.Power, u.ID)
		}
	}
	if len(seen) != len(content.Get().Items.Powers) {
		t.Errorf("%d Kräfte benutzt, %d beschrieben", len(seen), len(content.Get().Items.Powers))
	}
	g := classGame(t, "krieger", 9)
	wearMythic(g, "auge_der_tiefe")
	e, _ := content.Get().Enemy("wolf")
	for range 300 {
		g.S.Battle = &Battle{}
		g.dropFrom(e)
		for _, it := range g.S.Battle.Loot {
			if !it.BaseOf().IsUse() && it.Rar == content.RarCommon {
				t.Fatal("Auge der Tiefe: Gewöhnliches gefallen")
			}
		}
	}
}

// TestFindsBook: Mythisches wächst mit, das Fundbuch überlebt Tod und
// Weltwechsel, und das Glück sammelt sich bis zum Fund.
func TestFindsBook(t *testing.T) {
	g := classGame(t, "krieger", 6)
	it := wearMythic(g, "morgenrot")
	was := it.Effect("dmg")
	g.S.Hero.Level = 16
	g.Key("c")
	it = g.S.Hero.Equip[EqWeapon]
	if it.Lvl != 16 || it.Effect("dmg") <= was {
		t.Errorf("wächst nicht: Stufe %d, Schaden %d → %d", it.Lvl, was, it.Effect("dmg"))
	}
	f, ok := g.S.Finds["morgenrot"]
	if !ok || f.Hero != g.S.Hero.Name {
		t.Fatalf("nicht im Fundbuch: %+v", g.S.Finds)
	}
	data, err := g.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	g2, err := Load(data, false)
	if err != nil || len(g2.S.Finds) != len(g.S.Finds) || g2.S.Finds["morgenrot"] != f {
		t.Fatalf("nach dem Laden: %v %v", err, g2.S.Finds)
	}
	n := newGame(t, s1, world.Small)
	n.KeepFinds(g.S.Finds)
	if n.S.Finds["morgenrot"] != f {
		t.Error("neue Welt hat das Fundbuch verloren")
	}
	// Glück: jeder Fehlschlag erhöht die Chance, ein Fund setzt zurück
	h := &g.S.Hero
	last := 0
	for i := range uint64(400) {
		g.S.Turn++
		if _, ok := g.mythic(mythLord, i); ok {
			if h.Luck != 0 {
				t.Error("Glück nach dem Fund nicht zurückgesetzt")
			}
			break
		}
		if h.Luck <= last {
			t.Fatal("Glück steigt nicht")
		}
		last = h.Luck
	}
	if last > 12*mythLord {
		t.Errorf("Pech ohne Ende: %d", last)
	}
	h.Level = 3
	if _, ok := g.mythic(1000, 1); ok {
		t.Error("vor Stufe 5 gibt es nichts Mythisches")
	}
}

// TestMythicVsLords: Herren bleiben auch mit einem mythischen Stück eine
// Aufgabe: die Siegchance steigt, der Kampf wird aber kein Spaziergang.
func TestMythicVsLords(t *testing.T) {
	if testing.Short() || raceBuild {
		t.Skip("lange Simulation")
	}
	var lords []content.Enemy
	for _, e := range content.Get().Enemies {
		if e.Boss && e.Level >= 6 && len(lords) < 3 {
			lords = append(lords, e)
		}
	}
	rate := func(id string, plain bool) int {
		won, n := 0, 0
		for _, e := range lords {
			for _, cl := range []string{"krieger", "magier", "schurke", "berserker"} {
				for f := range 8 {
					g := classGame(t, cl, e.Level)
					gearHero(g, uint64(f))
					g.rng.Seed(uint64(f), uint64(e.Level))
					if it := wearMythic(g, id); plain {
						// dasselbe Stück als seltenes, nicht als mythisches
						it.Rar, it.Uniq = content.RarRare, ""
						it.addAffix(g.rng)
						it.addAffix(g.rng)
						g.rng.Seed(uint64(f), uint64(e.Level))
					}
					g.S.Hero.Restore()
					g.battleWith("gruft", e, 1)
					for k := 0; g.S.Battle != nil && k < 300; k++ {
						bossBot(g)
					}
					n++
					if g.S.Battle == nil && g.S.Death == nil {
						won++
					}
				}
			}
		}
		return won * 100 / n
	}
	for _, id := range []string{"drachenherz", "siebter_ring", "windlaeufer", "koenigsfaust", "spiegelwall"} {
		plain, p := rate(id, true), rate(id, false)
		t.Logf("%s: %d %% statt %d %%", id, p, plain)
		if p > plain+25 || p < plain-3 {
			t.Errorf("%s macht Herren zu leicht: %d %% statt %d %%", id, p, plain)
		}
	}
}
