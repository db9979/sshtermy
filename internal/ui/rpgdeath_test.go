package ui

import (
	"context"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/save"
	"github.com/db9979/sshtermy/internal/rpg/world"
	"github.com/db9979/sshtermy/internal/syncx"
)

// rpgCliff: Held mit 1 LP an den Fuß eines Gebirges stellen; liefert die Taste hinauf.
func rpgCliff(t *testing.T, g *game.Game) string {
	t.Helper()
	dirs := map[string][2]int{"h": {-1, 0}, "l": {1, 0}, "k": {0, -1}, "j": {0, 1}}
	for y := 1; y < g.W.H-1; y++ {
		for x := 1; x < g.W.W-1; x++ {
			b := g.W.At(x, y).Biome
			if !world.Passable(b) || b == world.Mount || g.W.PlaceAt(x, y) >= 0 || g.GraveAt(x, y) >= 0 {
				continue
			}
			for k, d := range dirs {
				if g.W.At(x+d[0], y+d[1]).Biome == world.Mount {
					g.S.Pos = game.Point{X: x, Y: y}
					return k
				}
			}
		}
	}
	t.Fatal("kein Gebirge")
	return ""
}

// rpgDie: im Spiel abstürzen, bis der Bericht kommt.
func rpgDie(t *testing.T, a *App) {
	t.Helper()
	for range 300 {
		g := a.rpg.g
		k := rpgCliff(t, g)
		g.S.Hero.HP = 1
		a.rpgPress(t, k, k)
		if a.rpg.g != nil && a.rpg.g.S.Death != nil {
			return
		}
	}
	t.Fatal("kein Sturz")
}

// TestRPGIronDeath: Eisen-Tod → Bericht → Hallen → neuer Held in derselben Welt.
func TestRPGIronDeath(t *testing.T) {
	a := rpgTestApp(t)
	a.rpgPress(t, "alt+r")
	a.rpg.g.S.Mode = game.Iron
	name := a.rpg.g.S.Hero.Name
	rpgDie(t, a)
	if !a.rpg.g.NeedsHero() || a.rpg.g.S.UI.Screen != game.ScrDeath {
		t.Fatal("Eisen-Tod ohne Bericht")
	}
	halls := rpgHalls(a.rpg.st)
	if len(halls) != 1 || halls[0].Name != name || halls[0].Device == "" || halls[0].At.IsZero() {
		t.Fatalf("Hallen: %+v", halls)
	}
	a.rpgPress(t, "H")
	if a.rpg.halls == nil || len(a.rpg.halls.List) != 1 {
		t.Fatal("Hallen nicht offen")
	}
	a.rpgPress(t, "esc", "r") // kein Zurückspulen in Eisen
	if a.rpg.rewind != nil {
		t.Fatal("Rückblick in Eisen")
	}
	a.rpgPress(t, "enter", "right", "enter") // Auswahl: neuer Held, gleiche Welt
	if a.rpg.create == nil || a.rpg.pending == nil {
		t.Fatal("nach dem Bericht fehlt die Erschaffung")
	}
	a.rpgPress(t, "enter", "enter") // Geschichte, Held
	if a.rpg.g == nil || a.rpg.g.NeedsHero() || len(a.rpg.g.S.World.Graves) != 1 {
		t.Fatal("neuer Held nicht in derselben Welt")
	}
	a.rpgPress(t, "f10")
	if g := rpgSaved(t, a); g.NeedsHero() || len(g.S.HallPending) != 0 {
		t.Fatal("gespeicherter Stand falsch")
	}
}

// TestRPGRewindAfterDeath: Normal-Tod, dann zurückspulen.
func TestRPGRewindAfterDeath(t *testing.T) {
	a := rpgTestApp(t)
	a.rpgPress(t, "alt+r", ".")
	rpgDie(t, a)
	turn := a.rpg.g.S.Turn
	a.rpgPress(t, "r")
	if a.rpg.rewind == nil || len(a.rpg.rewind.Items) == 0 {
		t.Fatal("kein früherer Stand")
	}
	a.rpgPress(t, "enter")
	if g := a.rpg.g; g.S.Turn <= turn || g.S.Hero.Scars != 0 || g.S.Death != nil {
		t.Fatalf("Zurückspulen: Zug %d, Narben %d", g.S.Turn, g.S.Hero.Scars)
	}
}

func TestRPGDecide(t *testing.T) {
	m := func(id string, turn uint64, mode game.Mode) *game.Meta {
		return &game.Meta{ID: id, Turn: turn, Mode: mode}
	}
	base := save.SyncBase{ID: "w", Turn: 10}
	cases := []struct {
		l, r *game.Meta
		b    save.SyncBase
		want string
	}{
		{nil, nil, base, rpgKeep},
		{m("w", 12, game.Normal), nil, base, rpgUp},
		{nil, m("w", 12, game.Normal), base, rpgTake},
		{m("w", 15, game.Normal), m("w", 10, game.Normal), base, rpgUp},
		{m("w", 10, game.Normal), m("w", 15, game.Normal), base, rpgTake},
		{m("w", 12, game.Normal), m("w", 15, game.Normal), base, rpgAsk},
		{m("w", 12, game.Iron), m("w", 15, game.Iron), base, rpgTake},
		{m("w", 18, game.Iron), m("w", 15, game.Iron), base, rpgUp},
		{m("w", 12, game.Normal), m("w", 12, game.Normal), base, rpgKeep},
		{m("neu", 3, game.Normal), m("w", 10, game.Normal), base, rpgUp},
		{m("w", 10, game.Normal), m("neu", 3, game.Normal), base, rpgTake},
		{m("a", 5, game.Normal), m("b", 5, game.Normal), save.SyncBase{}, rpgAsk},
	}
	for i, c := range cases {
		if got := rpgDecide(c.l, c.r, c.b); got != c.want {
			t.Errorf("Fall %d: %q, erwartet %q", i, got, c.want)
		}
	}
}

// TestRPGSyncTwoDevices: Stand wandert über den Sync-Ordner zum zweiten Rechner.
func TestRPGSyncTwoDevices(t *testing.T) {
	a := rpgTestApp(t)
	b := vulnTestApp(t)
	b.scr = scrManager
	t.Cleanup(func() { b.parkRPG() })
	k, _ := syncx.NewKey([]byte("sync-passwort-lang-genug"))
	be := syncx.Folder{Dir: t.TempDir()}
	ctx := context.Background()

	if d := runRPGSync(ctx, be, k, a.st.Dir); d.err != nil || d.in != nil {
		t.Fatalf("A: %+v", d)
	}
	d := runRPGSync(ctx, be, k, b.st.Dir)
	if d.err != nil || d.in == nil {
		t.Fatalf("B bekommt nichts: %+v", d)
	}
	b.rpgSyncIn(d)
	if b.rpgIn != nil || rpgSaved(t, b).S.Hero.Name != "Ilsa" {
		t.Fatal("B hat den Stand nicht übernommen")
	}
	// B spielt weiter, A holt es sich
	b.rpgPress(t, "alt+r", ".", ".", ".", "f10")
	if d := runRPGSync(ctx, be, k, b.st.Dir); d.err != nil || d.in != nil {
		t.Fatalf("B hoch: %+v", d)
	}
	d = runRPGSync(ctx, be, k, a.st.Dir)
	a.rpgSyncIn(d)
	if g := rpgSaved(t, a); g.S.Turn != 3 {
		t.Fatalf("A: Zug %d (B: %d) %+v", g.S.Turn, rpgSaved(t, b).S.Turn, d)
	}
	// beide spielen weiter: Rückfrage beim Öffnen
	a.rpgPress(t, "alt+r", ".", "f10")
	b.rpgPress(t, "alt+r", ".", ".", "f10")
	_ = runRPGSync(ctx, be, k, b.st.Dir)
	d = runRPGSync(ctx, be, k, a.st.Dir)
	a.rpgSyncIn(d)
	if a.rpgIn == nil {
		t.Fatal("Abweichung nicht erkannt")
	}
	a.rpgPress(t, "alt+r")
	if !a.rpg.conflict {
		t.Fatal("keine Auswahl beim Öffnen")
	}
	a.rpgPress(t, "2")
	if a.rpg.conflict || a.rpg.g.S.Turn != 5 {
		t.Fatalf("fremder Stand nicht übernommen: Zug %d", a.rpg.g.S.Turn)
	}
	// Hallen wandern mit
	_ = a.rpg.st.UpdateHalls(time.Now(), func([]byte) ([]byte, bool) { return []byte(`[{"run":"x","end":"tod","name":"Odo"}]`), true })
	a.rpgPress(t, "f10")
	_ = runRPGSync(ctx, be, k, a.st.Dir)
	if d := runRPGSync(ctx, be, k, b.st.Dir); !d.halls {
		t.Fatal("Hallen nicht angekommen")
	}
	st, _ := save.Open(b.st.Dir)
	if h := rpgHalls(st); len(h) != 1 || h[0].Name != "Odo" {
		t.Fatalf("Hallen auf B: %+v", h)
	}
}

// TestRPGBattlePark: mitten im Kampf parken und genau dort weitermachen.
func TestRPGBattlePark(t *testing.T) {
	a := rpgTestApp(t)
	a.rpgPress(t, "alt+r")
	if !a.rpg.g.Fight() {
		t.Fatal("kein Kampf")
	}
	a.rpgSubmit()
	if k := a.rpgKeys(); k[1][0] != "f" {
		t.Fatalf("Kampftasten fehlen: %v", k)
	}
	a.rpgPress(t, "f10")
	a.rpgPress(t, "alt+r")
	if a.rpg.g.S.Battle == nil {
		t.Fatal("Kampf nach dem Fortsetzen weg")
	}
	turn := a.rpg.g.S.Turn
	a.rpgPress(t, ".")
	if a.rpg.g.S.Turn != turn+1 && a.rpg.g.S.Battle != nil {
		t.Fatal("Warten im Kampf zählt keinen Zug")
	}
}
