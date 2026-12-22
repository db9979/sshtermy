package game

import (
	"math/rand/v2"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// atTown: Held mit Salz und Werkstoffen in einer Siedlung.
func atTown(t *testing.T, class string, lvl int) *Game {
	g := classGame(t, class, lvl)
	for i, pl := range g.W.Places {
		if pl.Kind == world.Town || pl.Kind == world.Village {
			g.goTo(i)
			break
		}
	}
	h := &g.S.Hero
	h.Salt, h.Mats = 100000, map[string]int{}
	for _, m := range content.Get().Craft.Mats {
		h.Mats[m.ID] = 50
	}
	return g
}

func TestRuneWords(t *testing.T) {
	c := content.Get()
	for _, w := range c.Craft.Words {
		var base content.ItemBase
		for _, b := range c.Items.Bases {
			if WordFits(w, b) {
				base = b
				break
			}
		}
		if base.ID == "" {
			t.Errorf("%s passt nirgends", w.ID)
			continue
		}
		g := atTown(t, "krieger", 6)
		atStation(t, g, StAnvil)
		it := newItem(base.ID, 0, 6)
		it.Sock = len(w.Gems)
		for i, id := range w.Gems {
			if _, _, ok := it.Word(); ok {
				t.Errorf("%s wirkt schon mit %d Steinen", w.ID, i)
			}
			gem := id + "_2"
			if i == 0 {
				gem = id + "_1"
			}
			g.S.Hero.Mats[gem]++
			g.SetGem(&it, gem)
		}
		got, grade, ok := it.Word()
		if !ok || got.ID != w.ID || grade != 1 || !g.KnowsWord(w.ID) {
			t.Fatalf("%s: %v %d %v", w.ID, got.ID, grade, ok)
		}
		for k, v := range w.Effects {
			if it.Effect(k) != it.BaseOf().Effects[k]+it.gemEffect(k)+v[0] {
				t.Errorf("%s: %s = %d", w.ID, k, it.Effect(k))
			}
		}
		g = reload(t, g)
		if !g.KnowsWord(w.ID) {
			t.Errorf("%s nach dem Laden vergessen", w.ID)
		}
		n := classGame(t, "magier", 1)
		n.KeepFinds(g.S.Finds)
		if !n.KnowsWord(w.ID) {
			t.Errorf("%s nicht in die neue Welt mitgenommen", w.ID)
		}
	}
}

func TestImprint(t *testing.T) {
	g := atTown(t, "krieger", 8)
	atStation(t, g, StAnvil)
	h := &g.S.Hero
	r := rand.NewPCG(3, 4)
	var src Item
	for src = rollItem(r, 8, content.RarRare, content.RarEpic); ; src = rollItem(r, 8, content.RarRare, content.RarEpic) {
		src.Unknown = false
		a, _ := src.bestAff()
		if x, _ := content.Get().Affix(a.ID); x.Fits(content.SlotWeapon) {
			break
		}
	}
	want, _ := src.bestAff()
	h.Inv = []Item{src}
	h.Mats["seelensplitter"] = 1
	g.S.UI.Screen, g.S.UI.Side = ScrCraft, 1
	for i, row := range g.GearRows() {
		if row.Slot < 0 {
			g.S.UI.Sel = i
		}
	}
	g.Key("K")
	if len(h.Inv) != 1 {
		t.Fatal("ohne Rückfrage zerstört")
	}
	g.Key("K")
	if h.Vial == nil || h.Vial.Aff != want || len(h.Inv) != 0 {
		t.Fatalf("nicht gezogen: %+v, %d", h.Vial, len(h.Inv))
	}
	g = reload(t, g)
	h = &g.S.Hero
	it := h.Equip[EqWeapon]
	x, _ := content.Get().Affix(want.ID)
	before := it.Effect(x.Key)
	g.Imprint(it)
	if h.Vial != nil || !it.Imp || it.Effect(x.Key) <= before-1 || h.Mats["seelensplitter"] != 0 {
		t.Fatalf("nicht geprägt: %+v", it)
	}
	h.Vial = &Vial{Aff: want}
	h.Mats["seelensplitter"] = 1
	if g.Imprint(it); h.Vial == nil {
		t.Error("zweimal geprägt")
	}
}

// TestGambleBalance: der Tisch gewinnt auf Dauer, aber manchmal lohnt es sich.
func TestGambleBalance(t *testing.T) {
	for _, l := range []int{1, 4, 8, 12} {
		g := atTown(t, "krieger", l)
		g.openShop()
		paid, sold, good, n := 0, 0, 0, 0
		for _, slot := range GambleSlots {
			for i := range 150 {
				g.S.Hero.Inv = nil
				g.S.Hero.Stats.Gambles, g.S.Hero.Salt = i, 10000
				before := g.S.Hero.Salt
				g.Gamble(slot)
				it := g.S.Hero.Inv[0]
				if it.BaseOf().Slot != slot || it.Unknown {
					t.Fatalf("%s: %+v", slot, it)
				}
				if last, ok := g.LastGamble(); !ok || last.Base != it.Base {
					t.Fatal("letzter Fund fehlt")
				}
				paid += before - g.S.Hero.Salt
				sold += g.SellPrice(it)
				if it.Rar >= content.RarEpic {
					good++
				}
				n++
			}
		}
		back := sold * 100 / paid
		t.Logf("Stufe %d: Einsatz Ø %d, Rückkauf %d %%, episch oder besser %d ‰", l, paid/n, back, good*1000/n)
		if back < 10 || back > 85 {
			t.Errorf("Stufe %d: Glücksspiel zahlt %d %% zurück", l, back)
		}
	}
}

// TestWordBalance: ein Runenwort und geprägte Stücke machen stärker, aber
// nicht übermächtig: Angriff und Schutz wachsen höchstens um ein Drittel.
func TestWordBalance(t *testing.T) {
	c := content.Get()
	for _, cl := range c.Classes {
		for _, l := range []int{6, 12} {
			g := classGame(t, cl.ID, l)
			gearHero(g, 1)
			h := &g.S.Hero
			for _, slot := range []int{EqWeapon, EqBody} {
				if h.Equip[slot] == nil {
					continue
				}
				old := *h.Equip[slot]
				for _, w := range c.Craft.Words {
					if !WordFits(w, old.BaseOf()) {
						continue
					}
					it := old
					it.Sock, it.Gems = len(w.Gems), nil
					grade := "_1"
					if l >= 12 {
						grade = "_2"
					}
					for _, id := range w.Gems {
						it.Gems = append(it.Gems, id+grade)
					}
					*h.Equip[slot] = it
					p := h.Power()
					// Vergleich: dieselben Steine ohne Wort (ein Sockel mehr bleibt leer).
					h.Equip[slot].Sock++
					base := h.Power()
					a, d := p.Attack/base.Attack, p.Guard/base.Guard
					if a > 1.33 || d > 1.33 || a < 0.8 || d < 0.8 {
						t.Errorf("%s Stufe %d mit %s: Angriff ×%.2f, Schutz ×%.2f", cl.ID, l, w.ID, a, d)
					}
				}
				*h.Equip[slot] = old
			}
		}
	}
}

// TestWordFights: Kämpfe gegen Anführer mit den besten Runenworten und
// denselben Steinen ohne Wort. Worte helfen, entscheiden aber nicht allein.
func TestWordFights(t *testing.T) {
	if raceBuild {
		t.Skip("lange Simulation")
	}
	fit := func(open int) func(g *Game) {
		return func(g *Game) {
			h := &g.S.Hero
			for _, slot := range []int{EqWeapon, EqOffhand, EqBody} {
				it := h.Equip[slot]
				if it == nil {
					continue
				}
				best, top := *it, 0.0
				for _, w := range content.Get().Craft.Words {
					if !WordFits(w, it.BaseOf()) {
						continue
					}
					c := *it
					c.Sock, c.Gems = len(w.Gems), nil
					for _, id := range w.Gems {
						c.Gems = append(c.Gems, id+"_2")
					}
					*h.Equip[slot] = c
					if p := h.Power(); p.Attack*p.Guard > top {
						best, top = c, p.Attack*p.Guard
					}
				}
				best.Sock += open
				*h.Equip[slot] = best
			}
		}
	}
	for _, l := range []int{7, 9} {
		traits := func(r *rand.PCG) []string { return rollTraits(r, l, l-1) }
		stones, words := leadFights(t, l, traits, fit(1)), leadFights(t, l, traits, fit(0))
		t.Logf("Stufe %d: Steine %d %%, Runenworte %d %%", l, stones, words)
		if words < stones-5 || words > stones+20 {
			t.Errorf("Stufe %d: Runenworte unausgewogen: %d %% gegen %d %%", l, words, stones)
		}
	}
}
