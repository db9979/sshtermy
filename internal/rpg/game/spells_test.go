package game

import (
	"context"
	"fmt"
	"math/rand/v2"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// classGame: neue Welt mit einem Helden dieser Klasse auf Stufe lvl (mit den
// Zaubern, die er beim Aufstieg gelernt hätte).
func classGame(t *testing.T, class string, lvl int) *Game {
	t.Helper()
	g, err := New(context.Background(), s1, Normal, world.Small, t0)
	if err != nil {
		t.Fatal(err)
	}
	cl, _ := content.Get().Class(class)
	base := [6]int{10, 10, 12, 10, 10, 10}
	for i, a := range cl.Primary {
		base[AttrIndex(a)] = []int{15, 14}[min(i, 1)]
	}
	h, err := NewHero("Ilsa Sturmfels", "mensch", class, "koehlerkind", base, true)
	if err != nil {
		t.Fatal(class, err)
	}
	if !g.SetHero(h, Lenient) {
		t.Fatal("SetHero")
	}
	for g.S.Hero.Level < lvl {
		g.S.Hero.Level++
		if g.S.Hero.Level%4 == 0 {
			g.S.Hero.Spent[AttrIndex(cl.Primary[0])]++
		}
		g.learnOnLevel()
	}
	g.S.Hero.Restore()
	g.S.Calm = 1 << 30
	return g
}

// typicalHero: Ausrüstung und Talente, wie sie ein Held dieser Stufe
// üblicherweise hat: getragene Startsachen werden ab Stufe 4 ungewöhnlich,
// ab Stufe 8 selten (mit Affixen seiner Stufe), Talentpunkte
// gehen der Reihe nach in beide Bäume.
func typicalHero(g *Game) { gearHero(g, 7) }

// gearHero: wie typicalHero, mit anderen Zaubern auf der Ausrüstung je seed.
func gearHero(g *Game, seed uint64) {
	h := &g.S.Hero
	rar := content.RarCommon
	switch {
	case h.Level >= 8:
		rar = content.RarRare
	case h.Level >= 4:
		rar = content.RarUncommon
	}
	r := rand.NewPCG(uint64(h.Level), seed)
	for _, it := range h.Equip {
		if it == nil || rar == content.RarCommon {
			continue
		}
		it.Rar, it.Lvl, it.Aff = rar, h.Level, nil
		for range content.Get().Rarity(rar).Affixes {
			it.addAffix(r)
		}
	}
	h.TalentPts = h.talentDue(h.Level) - len(h.Talents)
	c := content.Get()
	for tier := 0; tier < 6 && h.TalentPts > 0; tier++ {
		for _, tr := range h.class().Trees {
			if tt := c.TreeTalents(tr); tier < len(tt) {
				h.Learn(tt[tier].ID)
			}
		}
	}
	h.Restore()
}

func TestStartSpells(t *testing.T) {
	for _, cl := range content.Get().Classes {
		g := classGame(t, cl.ID, 1)
		h := g.S.Hero
		if len(h.Spells) == 0 {
			t.Errorf("%s: keine Zauber", cl.ID)
		}
		if _, ok := h.ActiveSpell(); ok != h.IsCaster() {
			t.Errorf("%s: aktiver Zauber %q, Zauberklasse %v", cl.ID, h.Active, h.IsCaster())
		}
	}
	// ältere Stände bekommen die Startzauber nach
	g := newGame(t, s1, world.Small)
	g.S.Hero.Spells, g.S.Hero.Active = nil, ""
	g.S.Hero.sanitize()
	if !g.S.Hero.Knows("deckung") {
		t.Error("alter Krieger ohne Kniff")
	}
}

func TestLearnOnLevel(t *testing.T) {
	g := classGame(t, "magier", 12)
	if n := len(g.S.Hero.Spells); n < 12 {
		t.Errorf("Magier Stufe 12 kennt nur %d Zauber", n)
	}
	for _, id := range g.S.Hero.Spells {
		if !content.Get().CanLearn("magier", id) {
			t.Errorf("Magier kennt fremden Zauber %s", id)
		}
		if sp, _ := content.Get().Spell(id); sp.Level > 12 {
			t.Errorf("%s ist Stufe %d", id, sp.Level)
		}
	}
	k := classGame(t, "krieger", 8)
	if n := len(k.S.Hero.Spells); n != 2+4 {
		t.Errorf("Krieger Stufe 8 kennt %d Kniffe, erwartet 6", n)
	}
}

// castOn: Kampf gegen enemy auf freiem Boden, Zauber id wirken.
func castOn(t *testing.T, g *Game, id, enemy string, ex int) *Battle {
	t.Helper()
	b := arenaWith(t, g, enemy, ex, 4)
	if !g.S.Hero.Knows(id) {
		g.S.Hero.Spells = append(g.S.Hero.Spells, id)
	}
	g.S.Hero.MP, g.S.Hero.SP = 99, 99
	g.Cast(id)
	return b
}

func TestCastKinds(t *testing.T) {
	g := classGame(t, "magier", 10)
	held := func() bool {
		for _, e := range g.S.Log {
			if e.Kind == EvHeld {
				return true
			}
		}
		return false
	}
	b := castOn(t, g, "eishauch", "wolf", 4)
	for !held() && g.S.Battle != nil {
		b.Cool = nil
		g.S.Hero.MP = 99
		b.Units[0].X, b.Units[0].Y = 1, 4
		g.Cast("eishauch")
	}
	if g.S.Battle == nil || !held() {
		t.Fatal("Eishauch hält nicht")
	}
	if b.Cool["eishauch"] == 0 {
		t.Error("Eishauch ohne Abklingzeit")
	}
	before := g.S.Hero.MP
	g.Cast("eishauch")
	if g.S.Hero.MP != before || g.S.Log[len(g.S.Log)-1].Kind != EvCastNo {
		t.Error("Abklingzeit wird nicht beachtet")
	}

	// Fläche trifft alle um das Ziel
	g = classGame(t, "magier", 10)
	b = arenaWith(t, g, "ratte", 6, 4)
	b.Units = append(b.Units, Unit{Enemy: "ratte", N: 2, X: 7, Y: 4, HP: 99}, Unit{Enemy: "ratte", N: 3, X: 6, Y: 5, HP: 99}, Unit{Enemy: "ratte", N: 4, X: 10, Y: 1, HP: 99})
	b.Order = []int{0, 1, 2, 3, 4}
	g.S.Hero.Spells = append(g.S.Hero.Spells, "feuerball")
	g.S.Hero.MP = 99
	g.Cast("feuerball")
	for i, want := range []bool{true, true, true, false} {
		if hit := b.Units[i+1].HP < 99; hit != want {
			t.Errorf("Feuerball Figur %d getroffen=%v", i+1, hit)
		}
	}

	// Schild hebt die Rüstung, Schwächen senkt die des Ziels
	g = classGame(t, "priester", 4)
	ac := g.HeroAC(false)
	b = castOn(t, g, "segensschild", "wolf", 8)
	if g.HeroAC(false) <= ac || b.ShieldT == 0 {
		t.Error("Segensschild wirkt nicht")
	}
	g = classGame(t, "magier", 6)
	b = castOn(t, g, "glutmal", "wolf", 4)
	for b.Units[1].WeakT == 0 && g.S.Battle != nil {
		g.S.Hero.MP = 99
		b.Units[0].X, b.Units[0].Y = 1, 4
		g.Cast("glutmal")
	}
	if b.UnitAC(1, true) >= enemyOf(b.Units[1]).AC {
		t.Error("Glutmal senkt die Rüstung nicht")
	}

	// Heilung, Saugen
	g = classGame(t, "paktierer", 9)
	b = castOn(t, g, "seelenzug", "wolf", 4)
	g.S.Hero.HP = 1
	for i := 0; i < 30 && g.S.Hero.HP == 1 && g.S.Battle != nil; i++ {
		g.S.Hero.MP = 99
		b.Units[1].HP = 99
		b.Units[0].X, b.Units[0].Y = 1, 4
		g.Cast("seelenzug")
	}
	if g.S.Hero.HP <= 1 {
		t.Error("Seelenzug heilt nicht")
	}
}

func TestFieldSpells(t *testing.T) {
	g := classGame(t, "priester", 1)
	g.S.Hero.MP = 99
	g.Cast("heiliges_licht")
	if last := g.S.Log[len(g.S.Log)-1]; last.Kind != EvCastNo || last.Arg2 != "field" {
		t.Errorf("Kampfzauber unterwegs: %+v", last)
	}
	g.S.Hero.Spells = append(g.S.Hero.Spells, "fackellicht")
	g.Cast("fackellicht")
	if g.S.Light == 0 || g.CryptLight() <= cryptTorch {
		t.Error("Fackellicht ohne Wirkung")
	}
	g.S.Hero.HP = 1
	g.Cast("linderung")
	if g.S.Hero.HP <= 1 {
		t.Error("Linderung heilt nicht")
	}

	d := classGame(t, "druide", 4)
	d.S.Hero.Spells = append(d.S.Hero.Spells, "spurlesen")
	d.S.Hero.MP = 99
	seen := func() int {
		n := 0
		for y := range d.W.H {
			for x := range d.W.W {
				if d.Seen(x, y) {
					n++
				}
			}
		}
		return n
	}
	before := seen()
	d.Cast("spurlesen")
	if seen() <= before {
		t.Error("Spurlesen erkundet nichts")
	}

	r := classGame(t, "runenschmied", 6)
	r.S.Hero.Spells = append(r.S.Hero.Spells, "heimkehrrune")
	r.S.Hero.MP = 99
	r.S.Pos = Point{X: r.S.Home.X + 5, Y: r.S.Home.Y}
	r.Cast("heimkehrrune")
	if r.S.Pos != r.S.Home {
		t.Error("Heimkehrrune bringt nicht heim")
	}

	b := classGame(t, "barde", 4)
	b.S.Calm = 0
	b.S.Hero.Spells = append(b.S.Hero.Spells, "friedenslied")
	b.S.Hero.MP = 99
	b.Cast("friedenslied")
	if b.S.Calm < 20 {
		t.Error("Friedenslied ohne Ruhe")
	}
}

func TestScrolls(t *testing.T) {
	g := classGame(t, "magier", 5)
	h := &g.S.Hero
	// eigenes Buch: sicher gelernt
	var learn string
	for _, sp := range content.Get().ClassSpells("magier") {
		if sp.Level <= 7 && !h.Knows(sp.ID) {
			learn = sp.ID
			break
		}
	}
	h.Inv = append(h.Inv, Item{Base: "zauberfibel", Lvl: 3, N: 1, Spell: learn})
	g.Use(len(h.Inv) - 1)
	if !h.Knows(learn) {
		t.Fatal("Zauberbuch nicht gelernt")
	}
	// fremde Schule: nicht lernbar, Feldzauber wird gewirkt
	h.Inv = append(h.Inv, Item{Base: "zauberrolle", Lvl: 3, N: 1, Spell: "segensschild"})
	g.Use(len(h.Inv) - 1)
	if h.Knows("segensschild") || len(h.Inv) == 0 || h.Inv[len(h.Inv)-1].Spell != "segensschild" {
		t.Error("fremde Rolle gelernt oder verbraucht")
	}
	h.Inv = append(h.Inv, Item{Base: "zauberrolle", Lvl: 1, N: 1, Spell: "fackellicht"})
	g.Use(len(h.Inv) - 1)
	if g.S.Light == 0 {
		t.Error("fremde Fackellicht-Rolle nicht gewirkt")
	}
	// im Kampf wirkt eine Rolle einmal ohne Kosten, auch fremd
	b := arenaWith(t, g, "wolf", 4, 4)
	h.MP = 0
	h.Inv = append(h.Inv, Item{Base: "zauberrolle", Lvl: 3, N: 1, Spell: "funkenregen"}, Item{Base: "zauberrolle", Lvl: 1, N: 1, Spell: "dornenpfeil"})
	n := len(h.Inv)
	g.Use(n - 1)
	if len(h.Inv) != n-1 || b.Round == 0 {
		t.Error("Rolle im Kampf nicht gewirkt")
	}
	// Rollen stapeln sich nur mit gleichem Zauber
	h.Inv = nil
	h.addItem(Item{Base: "zauberrolle", Lvl: 1, Spell: "dornenpfeil"})
	h.addItem(Item{Base: "zauberrolle", Lvl: 1, Spell: "dornenpfeil"})
	h.addItem(Item{Base: "zauberrolle", Lvl: 1, Spell: "ranken"})
	if len(h.Inv) != 2 || h.Inv[0].Count() != 2 {
		t.Errorf("Stapel falsch: %+v", h.Inv)
	}
	// Rolle ohne Zauber ist ungültig
	if (&Item{Base: "zauberrolle", N: 1}).valid() {
		t.Error("leere Zauberrolle gültig")
	}
}

func TestSpellbookKeys(t *testing.T) {
	g := classGame(t, "magier", 8)
	g.Key("z")
	if g.S.UI.Screen != ScrSpells {
		t.Fatal("z öffnet das Zauberbuch nicht")
	}
	rows := g.BookRows()
	// zum ersten bekannten Zauber, der nicht aktiv ist, und auf f legen
	for i, sp := range rows {
		if g.S.Hero.Knows(sp.ID) && sp.ID != g.S.Hero.Active && sp.InBattle() {
			g.S.UI.Sel = i
			break
		}
	}
	want := rows[g.S.UI.Sel].ID
	g.Key("enter")
	if g.S.Hero.Active != want {
		t.Errorf("aktiv %q, erwartet %q", g.S.Hero.Active, want)
	}
	g.Key("z")
	g.Key("tab")
	if rows[g.S.UI.Sel].School == "feuer" && rows[0].School == "feuer" && g.S.UI.Sel != 0 {
		t.Error("Tab springt nicht zur nächsten Schule")
	}
	g.Key("esc")
	if g.S.UI.Screen != "" {
		t.Error("Esc schließt nicht")
	}
	// w wechselt im Kampf
	arenaWith(t, g, "wolf", 8, 4)
	a := g.S.Hero.Active
	g.Key("w")
	if g.S.Hero.Active == a {
		t.Error("w wechselt nicht")
	}
}

// simBot: Spieler mit Zaubern: heilen bei wenig Leben, Schild im Nahkampf,
// Fläche bei Gruppen, sonst der stärkste Schaden in Reichweite.
func simBot(g *Game) {
	b := g.S.Battle
	h := &g.S.Hero
	g.retarget()
	tg := b.Units[b.Target]
	hero := b.Units[0].pos()
	d := Dist(hero, tg.pos())
	near := 0
	for _, u := range b.Units[1:] {
		if u.Alive() && Dist(u.pos(), tg.pos()) <= 1 {
			near++
		}
	}
	can := func(sp content.Spell) bool {
		if !h.CanPay(sp) || b.Cool[sp.ID] > 0 || !sp.InBattle() || sp.Rest && g.RestLeft(sp.ID) > 0 {
			return false
		}
		if sp.Targeted() {
			return d <= h.SpellRange(sp) && (sp.Trick() && b.Sight(hero, tg.pos()) || !sp.Trick() && b.SpellSight(hero, tg.pos()))
		}
		return true
	}
	var best content.Spell
	bestV := 0.0
	for _, sp := range h.KnownSpells() {
		if !can(sp) {
			continue
		}
		v, always := 0.0, false
		switch sp.Kind {
		case "heal", "cleanse":
			if h.HP*10 < h.MaxHP()*4 {
				v = 1000
			}
		case "buff":
			if v = simBuff(g, sp, d); v > 0 {
				always = true
			}
		case "ally":
			v, always = 9, !b.has(0, CondAlly)
			if !always {
				v = 0
			}
		case "nova":
			n := 0
			for _, u := range b.Units[1:] {
				if u.Alive() && Dist(u.pos(), hero) <= sp.Radius {
					n++
				}
			}
			if v = h.SpellAvg(sp) * float64(n); n > 0 && sp.Cond != "" {
				v += 4
			}
		case "counter":
			if tg.Wind {
				v, always = 50, true
			}
		case "curse":
			if tg.Cond[sp.Cond] == 0 && tg.HP > 12 {
				v = 6
			}
		case "flurry":
			n := sp.Amount
			if sp.Radius > 0 {
				n = 1 + near
			}
			v = h.AvgMelee() * float64(n)
		case "blink", "rain":
		case "shield":
			if d <= 1 && b.ShieldT == 0 {
				v = 6
			}
		case "hold":
			if tg.Frozen == 0 && tg.HP > 10 {
				v = 5
			}
		case "weaken":
		case "area":
			v = h.SpellAvg(sp) * float64(near)
		case "chain":
			v = h.SpellAvg(sp) * float64(min(near, 1+sp.Jumps))
		default:
			v = h.SpellAvg(sp)
		}
		if d <= 1 && v < h.AvgMelee()*float64(g.strikes()) && !always && sp.Kind != "heal" && sp.Kind != "shield" {
			continue // daneben lieber zuschlagen
		}
		if v > bestV {
			best, bestV = sp, v
		}
	}
	if g.InForm() && bestV < 1000 {
		bestV = 0 // in Tiergestalt wird gebissen
	}
	if bestV > 0 {
		g.Cast(best.ID)
		return
	}
	if !h.IsCaster() && !g.InForm() && d > 1 && d <= g.RangedReach() && g.HeroSight(hero, tg.pos()) {
		g.heroRanged()
		return
	}
	botStep(g, tg.pos())
}

// simBuff: was dem Testspieler ein Zustand jetzt wert ist.
func simBuff(g *Game, sp content.Spell, d int) float64 {
	b, h := g.S.Battle, &g.S.Hero
	if b.has(0, sp.Cond) || g.InForm() {
		return 0
	}
	switch sp.Cond {
	case CondHidden, CondDark:
		if d <= 2 && h.HP*10 < h.MaxHP()*8 {
			return 60
		}
		return 0
	case CondFrenzy, CondFury, CondTime:
		if d <= 1 || h.IsCaster() && d <= 5 {
			return 70
		}
		return 0
	case CondWolf, CondBear, CondPrimal:
		if d <= 2 {
			return map[string]float64{CondPrimal: 40, CondBear: 30, CondWolf: 20}[sp.Cond]
		}
		return 0
	}
	if d <= 4 {
		return 7
	}
	return 0
}

func botStep(g *Game, to Point) {
	b := g.S.Battle
	hero := b.Units[0].pos()
	next, ok := b.stepToward(b.Units[0], to, false)
	if Dist(hero, to) <= 1 {
		next, ok = to, true
	}
	if !ok {
		g.Key(".")
		return
	}
	for k, d := range dirs {
		if len(k) == 1 && d == (Point{X: next.X - hero.X, Y: next.Y - hero.Y}) {
			g.Key(k)
			return
		}
	}
	g.Key(".")
}

// TestClassBalance: jede Klasse gewinnt auf jeder Stufe die meisten Kämpfe
// gegen passende Gegner, und keine ist viel stärker als die anderen
// (Dominik: „immer auf Balancing achten“). Mana und Leben werden zwischen
// den Kämpfen nur halb aufgefüllt, damit Kosten zählen.
func TestClassBalance(t *testing.T) {
	if testing.Short() || raceBuild {
		t.Skip()
	}
	type res struct {
		class      string
		lvl, wins  int
		turns, hpL float64
	}
	var all []res
	const fights = 40
	for _, cl := range content.Get().Classes {
		for _, lvl := range []int{1, 4, 8, 12} {
			g := classGame(t, cl.ID, lvl)
			typicalHero(g)
			r := res{class: cl.ID, lvl: lvl}
			for range fights {
				h := &g.S.Hero
				h.XP = 0 // kein Aufstieg mitten in der Messung
				if !g.startBattle(world.Plain) {
					t.Fatal("kein Kampf")
				}
				turns := 0
				for g.S.Battle != nil && turns < 300 {
					simBot(g)
					turns++
				}
				if g.S.Battle != nil {
					g.S.Battle = nil
				}
				if g.S.Death != nil {
					g.Key("enter")
					g.S.Hero.Level = lvl
				} else {
					r.wins++
					r.turns += float64(turns)
					r.hpL += float64(h.MaxHP()-h.HP) / float64(h.MaxHP())
				}
				h = &g.S.Hero
				h.HP = max(h.HP, h.MaxHP()*3/4)
				h.MP = max(h.MP, h.MaxMP()/2)
				h.SP = max(h.SP, h.MaxSP()/2)
				g.S.Hero.Level = lvl
			}
			all = append(all, r)
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].lvl < all[j].lvl })
	var sb strings.Builder
	byLvl := map[int][]float64{}
	for _, r := range all {
		w := float64(r.wins) / fights
		byLvl[r.lvl] = append(byLvl[r.lvl], w)
		fmt.Fprintf(&sb, "Stufe %2d %-13s Siege %3.0f %%  Runden Ø %4.1f  Leben verloren Ø %3.0f %%\n", r.lvl, r.class, w*100, r.turns/float64(max(1, r.wins)), 100*r.hpL/float64(max(1, r.wins)))
		if w < 0.6 {
			t.Errorf("%s Stufe %d gewinnt nur %.0f %%", r.class, r.lvl, w*100)
		}
	}
	for lvl, ws := range byLvl {
		lo, hi := slices.Min(ws), slices.Max(ws)
		if hi-lo > 0.4 {
			t.Errorf("Stufe %d: Klassen zu ungleich (%.0f … %.0f %%)", lvl, lo*100, hi*100)
		}
	}
	t.Log("\n" + sb.String())
}

// TestClassStamina: Kämpfe am Stück ohne Rast (Leben, Mana und Ausdauer
// werden nicht aufgefüllt). Zauberklassen gewinnen den einzelnen Kampf oft
// ohne Kratzer, ihnen geht aber das Mana aus; Nahkämpfer halten mit Kniffen
// wie „Verschnaufen“ durch. Keine Klasse darf hier weit abfallen.
func TestClassStamina(t *testing.T) {
	if testing.Short() || raceBuild {
		t.Skip()
	}
	const runs, most = 8, 12
	var sb strings.Builder
	for _, lvl := range []int{1, 4, 8} {
		floor := map[int]float64{1: 3, 4: 3, 8: 2}[lvl]
		for _, cl := range content.Get().Classes {
			total := 0
			for run := range runs {
				g := classGame(t, cl.ID, lvl)
				typicalHero(g)
				g.S.Minute += int64(run * 97) // Tag und Nacht, anderes Wetter
				for n := 0; n < most; n++ {
					g.S.Hero.XP = 0
					if !g.startBattle(world.Plain) {
						t.Fatal("kein Kampf")
					}
					for k := 0; g.S.Battle != nil && k < 300; k++ {
						simBot(g)
					}
					g.S.Battle = nil
					if g.S.Death != nil {
						break
					}
					g.S.Hero.Level = lvl
					total++
				}
			}
			avg := float64(total) / runs
			fmt.Fprintf(&sb, "Stufe %2d %-13s Kämpfe am Stück Ø %4.1f\n", lvl, cl.ID, avg)
			if avg < floor {
				t.Errorf("%s Stufe %d hält nur %.1f Kämpfe am Stück durch", cl.ID, lvl, avg)
			}
		}
	}
	t.Log("\n" + sb.String())
}
