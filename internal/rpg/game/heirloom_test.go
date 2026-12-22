package game

import (
	"math/rand/v2"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// classHero: Held der Klasse, wie ihn die Erschaffung vorschlägt.
func classHero(t *testing.T, g *Game, class string) {
	t.Helper()
	h, err := NewHero("Test", "mensch", class, "koehlerkind", [6]int{13, 13, 13, 12, 12, 8}, true)
	if err != nil {
		t.Fatal(err)
	}
	h.giveKit()
	h.Run = g.S.Hero.Run
	g.S.Hero = h
}

// TestGiftsFit: jede Klasse bekommt drei verschiedene, höchstens
// ungewöhnliche Stücke, die etwas bringen, aber die ersten Stufen nicht
// verschenken.
func TestGiftsFit(t *testing.T) {
	g := newGame(t, s1, world.Small)
	for _, c := range content.Get().Classes {
		for run := range 6 {
			classHero(t, g, c.ID)
			g.S.Hero.Run = string(rune('a' + run))
			g.GiveChest()
			gifts := g.S.Hero.Gifts
			if len(gifts) != NumGifts || g.S.UI.Screen != ScrChest {
				t.Fatalf("%s: %d Startstücke", c.ID, len(gifts))
			}
			good, seen := 0, map[string]bool{}
			for _, it := range gifts {
				v, ok := g.Judge(it)
				if !ok || !it.valid() || it.Rar > content.RarUncommon || v.Total > giftMax || seen[it.BaseOf().Slot] {
					t.Errorf("%s: %+v bringt %d %%", c.ID, it, v.Total)
				}
				seen[it.BaseOf().Slot] = true
				if v.Total >= giftMin {
					good++
				}
			}
			if good < 2 {
				t.Errorf("%s: nur %d nützliche Startstücke", c.ID, good)
			}
		}
	}
}

// TestGiftBalance: mit Startstück gewinnt man auf Stufe 1 und 2 etwas
// öfter, aber nicht von selbst.
func TestGiftBalance(t *testing.T) {
	if testing.Short() || raceBuild {
		t.Skip()
	}
	g := newGame(t, s1, world.Small)
	g.S.Mode = Lenient
	var foes []content.Enemy
	for _, e := range content.Get().Enemies {
		if e.Level <= 2 && !e.Boss {
			foes = append(foes, e)
		}
	}
	win := map[bool]int{}
	n := 0
	for _, c := range content.Get().Classes {
		for f := range 60 {
			n++
			for _, with := range []bool{false, true} {
				classHero(t, g, c.ID)
				if with {
					g.S.Hero.Gifts = g.rollGifts()
					g.takeChest(g.ChestRows()[f%NumGifts])
				}
				h := &g.S.Hero
				h.Restore()
				h.HP = h.MaxHP() * 6 / 10 // angeschlagen, sonst gewinnt man fast immer
				g.rng.Seed(uint64(f), uint64(n))
				g.S.Death, g.S.Battle, g.S.UI.Screen = nil, nil, ""
				if !g.battleWith("wald", foes[f%len(foes)], 1) {
					continue
				}
				for turn := 0; g.S.Battle != nil && turn < 120; turn++ {
					simBot(g)
				}
				if g.S.Death == nil && g.S.Battle == nil {
					win[with]++
				}
				g.S.Death = nil
			}
		}
	}
	a, b := win[false]*100/n, win[true]*100/n
	t.Logf("Stufe 1, angeschlagen: %d %% ohne, %d %% mit Startstück", a, b)
	if b < a || b > a+12 {
		t.Errorf("Startstück: %d %% statt %d %%", b, a)
	}
}

// TestHeirloom: hineinlegen, Tod, der nächste Held nimmt eins und trägt es
// erst ab seiner Stufe; verkaufen und zerlegen geht so lange nicht.
func TestHeirloom(t *testing.T) {
	g := newGame(t, s1, world.Small)
	h := &g.S.Hero
	if !g.InSettlement() {
		t.Skip("Start nicht in einer Siedlung")
	}
	h.Inv = nil
	r := rand.NewPCG(1, 2)
	for range 4 {
		it := newItem("langschwert", content.RarEpic, 9)
		it.addAffix(r)
		h.Inv = append(h.Inv, it)
	}
	h.Inv = append(h.Inv, newItem("heiltrank", 0, 1))
	g.Key("T")
	g.Key("tab")
	for range 5 {
		g.Key("enter")
	}
	if len(g.S.World.Heirs) != MaxHeirs || len(h.Inv) != 2 {
		t.Fatalf("%d in der Truhe, %d im Gepäck", len(g.S.World.Heirs), len(h.Inv))
	}
	// eigenes zurücknehmen und wieder hineinlegen
	g.Key("tab")
	g.Key("enter")
	if len(g.S.World.Heirs) != 2 || h.Inv[len(h.Inv)-1].Need != 0 || h.Inherited {
		t.Fatal("eigenes Stück lässt sich nicht sauber zurücknehmen")
	}
	// neuer Held in derselben Welt, auch nach dem Speichern
	raw, err := g.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if g, err = Load(raw, false); err != nil {
		t.Fatal(err)
	}
	g.S.Hero = Hero{}
	n, _ := NewHero("Nachfolger", "mensch", "krieger", "koehlerkind", [6]int{15, 13, 14, 8, 12, 10}, false)
	if !g.SetHero(n, Normal) {
		t.Fatal("SetHero")
	}
	g.S.Hero.Run = "anderer"
	g.GiveChest()
	h = &g.S.Hero
	rows := g.ChestRows()
	if len(rows) != NumGifts+2 || rows[NumGifts].Item.Need != 9 || rows[NumGifts].Own {
		t.Fatalf("Truhe: %+v", rows)
	}
	g.Key("enter")
	if len(h.Gifts) != 0 || g.S.UI.Screen != ScrChest {
		t.Fatal("Startstück nicht genommen")
	}
	g.Key("enter")
	g.Key("enter") // das zweite bleibt für den übernächsten
	if !h.Inherited || len(g.S.World.Heirs) != 1 {
		t.Fatalf("Erbe: %v, noch %d in der Truhe", h.Inherited, len(g.S.World.Heirs))
	}
	i := -1
	for j, it := range h.Inv {
		if it.Need > 0 {
			i = j
		}
	}
	worn := h.Equip[EqWeapon].Rar
	n0 := len(h.Inv)
	g.Equip(i)
	g.Salvage(i)
	if h.Equip[EqWeapon].Rar != worn || len(h.Inv) != n0 {
		t.Fatal("Erbstück schon auf Stufe 1 zu gebrauchen")
	}
	h.Level = 9
	g.Equip(i)
	if h.Equip[EqWeapon].Rar != content.RarEpic {
		t.Fatal("Erbstück auf Stufe 9 nicht tragbar")
	}
	// Mythisches fängt klein an und wächst mit dem neuen Träger
	x := inherited(Item{Base: "langschwert", Uniq: "morgenrot", Rar: content.RarMythic, Lvl: 18})
	if x.Need < 5 || x.Need > 10 || x.Lvl != x.Need {
		t.Errorf("mythisches Erbstück: Stufe %d ab %d", x.Lvl, x.Need)
	}
}
