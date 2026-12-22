package game

import (
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// withPal: gibt dem Helden einen gesunden Gefährten.
func withPal(g *Game, kind, mode string, wins int) {
	p := &Pal{Kind: kind, Name: "Merle", Paid: 1 << 20, Mode: mode, Wins: wins}
	g.S.Hero.Pal = p
	p.HP = g.PalStats(*p).HP
}

// TestPalHire: anwerben in der Taverne, Lohn je Tag, ohne Salz geht er.
func TestPalHire(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	i := g.settlements()[0]
	g.goTo(i)
	if !g.enterTown() {
		t.Fatal("kein Ort")
	}
	of := g.PalOffers()
	if len(of) != palTry || of[0].Kind == of[1].Kind || of[0].Name != g.PalOffers()[0].Name {
		t.Fatalf("Angebot %+v", of)
	}
	g.S.Hero.Salt = 0
	g.S.UI.Screen = ScrPal
	g.Key("enter")
	if g.S.Hero.Pal != nil {
		t.Fatal("ohne Salz angeworben")
	}
	g.S.Hero.Salt = g.PalHire(of[0].Kind) + g.PalWage(of[0].Kind)
	g.Key("enter")
	p := g.S.Hero.Pal
	if p == nil || g.S.Hero.Salt != g.PalWage(p.Kind) {
		t.Fatal("nicht angeworben", g.S.Hero.Salt)
	}
	g.S.Town, g.S.UI.Screen = nil, ""
	g.pass(24 * 60)
	if g.S.Hero.Pal == nil || g.S.Hero.Salt != 0 {
		t.Fatal("Lohn nicht gezahlt", g.S.Hero.Salt)
	}
	g.pass(24 * 60)
	if g.S.Hero.Pal != nil {
		t.Fatal("bleibt ohne Lohn")
	}
	withPal(g, "hund", "", 0)
	g.Key("C")
	g.Key("x")
	if g.S.Hero.Pal == nil {
		t.Fatal("ohne Nachfrage entlassen")
	}
	g.Key("x")
	if g.S.Hero.Pal != nil {
		t.Fatal("nicht entlassen")
	}
}

// TestPalBattle: Platz neben dem Helden, tauschen, Befehl, Sturz, Laden.
func TestPalBattle(t *testing.T) {
	g := classGame(t, "krieger", 6)
	withPal(g, "schild", "", 0)
	e, _ := content.Get().Enemy("eiswitwe")
	plain := e.HP
	g.battleWith("gruft", e, 1)
	b := g.S.Battle
	if b.Pal == nil || b.Units[1].HP != plain*(100+PalLords)/100 {
		t.Fatalf("%+v", b.Pal)
	}
	g.Key("C")
	if g.S.Hero.Pal.Mode != PalGuard {
		t.Error("Befehl")
	}
	h, p := b.Units[0].pos(), b.Pal.pos()
	g.heroMove(Point{X: p.X - h.X, Y: p.Y - h.Y})
	if b.Units[0].pos() != p {
		t.Error("nicht getauscht")
	}
	data, _ := g.Marshal()
	if l, err := Load(data, false); err != nil || l.S.Battle == nil || l.S.Battle.Pal == nil {
		t.Error("Laden", err)
	}
	g.S.Battle.Pal = &PalUnit{X: 0, Y: 0}
	g.hurtPal(999, "wolf")
	if g.S.Battle.Pal != nil || g.PalReady() {
		t.Error("steht noch")
	}
	if q := g.S.Hero.Pal; q != nil {
		g.S.Battle = nil
		g.pass(2 * 24 * 60)
		if !g.PalReady() || q.HP != g.PalStats(*q).HP {
			t.Errorf("nicht genesen: %+v", q)
		}
	}
}

// TestPalBalance: jeder Gefährte hilft spürbar, keiner macht das Spiel zum
// Selbstläufer; gegen Herren bleibt der Vorteil klein.
func TestPalBalance(t *testing.T) {
	if raceBuild {
		t.Skip("lange Simulation")
	}
	for _, lvl := range []int{4, 8} {
		base := toughFights(t, lvl, nil)
		for _, p := range content.Get().Pals {
			t.Run(p.ID, func(t *testing.T) {
				t.Parallel()
				at := toughFights(t, lvl, func(g *Game) { withPal(g, p.ID, PalAttack, 6) })
				gd := toughFights(t, lvl, func(g *Game) { withPal(g, p.ID, PalGuard, 6) })
				t.Logf("Stufe %d %s: allein %d %%, angreifen %d %%, beschützen %d %%", lvl, p.ID, base, at, gd)
				if at < base || at > base+20 {
					t.Error("aus dem Rahmen")
				}
			})
		}
	}
}
