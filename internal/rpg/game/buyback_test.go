package game

import (
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/world"
)

func shopGame(t *testing.T) *Game {
	t.Helper()
	g := newGame(t, s1, world.Small)
	for _, pl := range g.W.Places {
		if pl.Kind == world.Village || pl.Kind == world.Town {
			g.S.Pos = Point{X: pl.X, Y: pl.Y}
			break
		}
	}
	g.S.UI.Screen, g.S.Town = "", nil
	if g.openShop(); g.S.UI.Screen != ScrShop {
		t.Fatal("kein Händler")
	}
	return g
}

// TestBuyBack: Verkauftes kommt unverändert, aber teurer zurück, übersteht
// das Speichern und ist nach einer Woche weg.
func TestBuyBack(t *testing.T) {
	g := shopGame(t)
	h := &g.S.Hero
	it := newItem("langschwert", 2, 5)
	it.Dur = 7
	h.Inv = []Item{it}
	h.Salt = 1000
	g.S.UI.Side = 1
	g.Key("enter")
	paid := h.Salt - 1000
	if len(h.Inv) != 0 || paid < 1 || len(g.S.Sold) != 1 {
		t.Fatalf("Verkauf: %+v", g.S.Sold)
	}
	data, err := g.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	g2, err := Load(data, false)
	if err != nil || len(g2.S.Sold) != 1 {
		t.Fatal("nach dem Laden weg", err)
	}
	g.Key("z")
	p := g.BackPrice(0)
	g.Key("enter")
	if len(h.Inv) != 1 || h.Inv[0].Key() != it.Key() || h.Salt != 1000+paid-p || p*2 < paid*3 || len(g.S.Sold) != 0 {
		t.Fatalf("Rückkauf für %d nach %d: %+v", p, paid, h.Inv)
	}
	// ohne Salz bleibt es liegen
	g.S.UI.Side, g.S.UI.Sel = 1, 0
	g.Key("enter")
	h.Salt = 0
	g.Key("z")
	g.Key("enter")
	if len(g.S.Sold) != 1 || len(h.Inv) != 0 {
		t.Fatal("ohne Salz gekauft")
	}
	// woanders gibt es das nicht, nach einer Woche auch hier nicht mehr
	g.S.Shop.Place++
	if l, _ := g.SoldHere(); len(l) != 0 {
		t.Error("anderer Händler hat es")
	}
	g.S.Shop.Place--
	g.S.Minute += SoldDays * 24 * 60
	if l, _ := g.SoldHere(); len(l) != 0 {
		t.Error("liegt noch nach einer Woche")
	}
	if g.pruneSold(); len(g.S.Sold) != 0 {
		t.Error("nicht aufgeräumt")
	}
}

// TestBuyBackNoProfit: auch wer mit schlechten Preisen verkauft und danach
// die besten bekommt, verdient am Hin und Her nichts.
func TestBuyBackNoProfit(t *testing.T) {
	g := shopGame(t)
	for _, it := range append(g.S.Shop.Stock, newItem("langschwert", 4, 20)) {
		it.N = 1
		g.S.Hero.Base[5] = 6
		g.S.Shop.DealDay, g.S.Shop.Deal = g.Day(), -haggle
		g.keepSold(it, g.SellPrice(it))
		g.S.Hero.Base[5] = 20
		g.S.Shop.Deal = haggle
		i := len(g.S.Sold) - 1
		if b, s := g.BackPrice(i), g.SellPrice(it); b <= s || b <= g.S.Sold[i].Paid {
			t.Errorf("%s: zurück für %d, verkauft für %d", it.Base, b, s)
		}
		g.S.Sold = nil
	}
}

// TestBuyBackLimit: der Händler hebt nur das Neueste auf, Tränke stapeln.
func TestBuyBackLimit(t *testing.T) {
	g := shopGame(t)
	for i := range SoldKeep + 3 {
		g.keepSold(newItem("langschwert", 0, 1+i), 10)
	}
	if l, _ := g.SoldHere(); len(l) != SoldKeep || l[0].Lvl != SoldKeep+3 {
		t.Fatalf("%d Stück, oben Stufe %d", len(l), l[0].Lvl)
	}
	for range 3 {
		g.keepSold(newItem("heiltrank", 0, 1), 4)
	}
	if l, _ := g.SoldHere(); l[0].Count() != 3 {
		t.Errorf("Stapel: %+v", l[0])
	}
}
