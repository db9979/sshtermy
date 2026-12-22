package game

import (
	"slices"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

func design(name, like, role string, lvl int, homes ...string) content.Design {
	return content.Design{Name: name, Like: like, Tint: "rot", Level: lvl, Role: role, Homes: homes}
}

// castGame: Welt mit eigenen Figuren, Gegenständen und einer Geschichte.
func castGame(t *testing.T) (*Game, *world.World) {
	t.Helper()
	w := ownWorld(t)
	s := adventure.NewStory(w, "Anfang", "Finale", "Ein Ende")
	lair := pointOf(w, s.Final.At, world.Ruin)
	s.Steps = []adventure.Step{{Title: "Jagd", Goal: adventure.GoalHunt, Enemy: "w1", N: 1, Gift: "g1"}, {Title: "Hin", Goal: adventure.GoalVisit, At: pointOf(w, s.Final.At, world.Town, world.Village)}}
	s.Final.Boss = "w3"
	boss := design("Der Graue", "waldtroll", "", 11)
	boss.Final = true
	cast := adventure.Cast{
		Beasts: []adventure.Beast{
			{Ref: "w1", Design: design("Blutwolf", "wolf", "rudel", 1, "wald", "wiese", "heide")},
			{Ref: "w2", Design: design("Aschenmönch", "kultist", "heiler", 2, "gruft")},
			{Ref: "w3", Design: boss}},
		Relics: []adventure.Relic{
			{Ref: "g1", Relic: content.Relic{Name: "Wolfszahn", Base: "dolch", Tint: "rot", Level: 5, Effects: []string{"dmg", "crit"}}},
			{Ref: "g2", Relic: content.Relic{Name: "Grubenring", Base: "ring", Level: 3, Effects: []string{"hp"}}, At: lair},
			{Ref: "g3", Relic: content.Relic{Name: "Fundstück", Base: "amulett", Level: 2, Effects: []string{"mp"}}}},
	}
	raw, err := (&adventure.Adventure{ID: "test-werkstatt", Title: "Werkstatt", Land: adventure.FromWorld(s1, w), Story: s, Cast: cast}).Encode()
	if err != nil {
		t.Fatal(err)
	}
	a, err := adventure.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	g, err := NewModule(a, Normal, t0)
	if err != nil {
		t.Fatal(err)
	}
	g.ChooseTale(TaleOwn, HardNormal)
	h, err := NewHero("Ilsa Sturmfels", "zwerg", "krieger", "koehlerkind", [6]int{15, 13, 14, 8, 12, 10}, false)
	if err != nil || !g.SetHero(h, Normal) {
		t.Fatal("SetHero", err)
	}
	g.S.Calm = 1 << 30
	return g, w
}

// TestOwnCast: Eigenes taucht in Wildnis, Gruft und Geschichte auf, jeden
// Gegenstand gibt es einmal, der Spielstand behält alles, und nichts davon
// verlässt seine Welt.
func TestOwnCast(t *testing.T) {
	g, _ := castGame(t)
	foes := g.S.Module.foes
	if len(foes) != 3 || g.Story().Final.Boss != foes[2].ID || g.Story().Steps[0].Enemy != foes[0].ID {
		t.Fatalf("%+v", g.Story())
	}
	has := func(list []content.Enemy, id string) bool {
		return slices.ContainsFunc(list, func(e content.Enemy) bool { return e.ID == id })
	}
	if !has(g.candidatesIn("wald", ZoneSafe), foes[0].ID) {
		t.Error("Blutwolf fehlt im Wald")
	}
	if b, ok := g.BossOf(g.FinalTower()); !ok || b.ID != foes[2].ID {
		t.Error("Endgegner sitzt nicht im Turm")
	}
	for i := range g.W.Places { // sonst nirgends
		if b, ok := g.lordOf(i); ok && i != g.FinalTower() && content.IsOwn(b.ID) {
			t.Error("Endgegner an fremdem Ort")
		}
	}

	g.ownKill(foes[0])
	i := slices.IndexFunc(g.S.Hero.Inv, func(it Item) bool { return content.IsOwn(it.Uniq) })
	if i < 0 {
		t.Fatal("kein Dank für den Schritt")
	}
	gift := g.S.Hero.Inv[i]
	if gift.Need != 5 || !g.S.Hero.Locked(gift) || gift.Effect("dmg") < 1 || g.CanParcel(i) {
		t.Errorf("Dank: %+v", gift)
	}
	if _, ok := CleanItem(gift); ok {
		t.Error("eigener Gegenstand käme in einem Paket an")
	}
	g.thank("g1")
	n := 0
	for _, it := range g.S.Hero.Inv {
		if content.IsOwn(it.Uniq) {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d× derselbe Dank", n)
	}

	// Hort des Gruftherrn und seltene Beute
	lair := g.S.Module.Relics[1].At
	g.S.Crypt = &Crypt{Place: g.W.PlaceAt(lair.X, lair.Y)}
	good := newItem("langschwert", content.RarLegendary, 4)
	if it := g.hoard(good); it.BaseOf().ID != "ring" {
		t.Errorf("Hort: %+v", it)
	}
	g.S.Crypt = nil
	found := 0
	for range 40 {
		if it := g.ownLoot(good); content.IsOwn(it.Uniq) {
			if found++; it.Base != "amulett" {
				t.Errorf("falsches Fundstück %+v", it)
			}
		}
	}
	if found != 1 || content.IsOwn(g.ownLoot(newItem("ring", content.RarRare, 9)).Uniq) {
		t.Errorf("Fundstück %d×", found)
	}

	g.battleWith("wald", foes[0], 1)
	raw, err := g.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	l, err := Load(raw, false)
	if err != nil || l.Story() == nil || l.S.Battle == nil || l.S.Battle.Units[1].Enemy != foes[0].ID || len(l.S.World.Given) != 3 {
		t.Fatalf("Laden: %v", err)
	}
	if !slices.ContainsFunc(l.S.Hero.Inv, func(it Item) bool { return it.Uniq == gift.Uniq }) {
		t.Error("Gegenstand beim Laden verloren")
	}
	l.S.Battle = nil
	l.Key("g") // legt das Fundbuch an
	other := newGame(t, s1, world.Small)
	other.KeepFinds(map[string]Find{gift.Uniq: {N: 1}, beastPrefix + foes[0].ID: {N: 3}, beastPrefix + "wolf": {N: 1}})
	if len(other.S.Finds) != 1 {
		t.Errorf("Eigenes im Fundbuch einer anderen Welt: %v", other.S.Finds)
	}
}

// TestDesignBalance: eigene Figuren sind so gefährlich wie die des Spiels auf
// derselben Stufe, in jeder Rolle; eigene Endgegner so wie die eingebauten.
func TestDesignBalance(t *testing.T) {
	if raceBuild {
		t.Skip("lange Simulation")
	}
	for _, lvl := range []int{2, 5, 8, 12} {
		t.Run("", func(t *testing.T) {
			t.Parallel()
			sum, n := 0, 0
			for _, e := range content.Get().Enemies {
				if !e.Boss && len(e.Biomes) > 0 && e.Level == lvl {
					all, _, _ := bossRate(t, e, lvl, 4)
					sum, n = sum+all, n+1
				}
			}
			mean := sum / max(n, 1)
			for _, role := range content.OwnRoles {
				d := design("X", "wolf", role, lvl, "wald") // holt nie aus
				d.Cond = "gift"
				content.Learn([]content.Enemy{d.Enemy()}, nil)
				a, _, _ := bossRate(t, d.Enemy(), lvl, 4)
				d.Cond, d.Like = "", "salzgolem" // holt aus
				content.Learn([]content.Enemy{d.Enemy()}, nil)
				b, _, _ := bossRate(t, d.Enemy(), lvl, 4)
				t.Logf("Stufe %d %-10s %d %% / mit Gift %d %%, das Spiel %d %%", lvl, role, b, a, mean)
				for _, x := range []int{a, b} {
					if x < mean-28 || x > mean+28 {
						t.Errorf("Stufe %d %s: %d %%, das Spiel %d %%", lvl, role, x, mean)
					}
				}
			}
		})
	}
	for lvl := content.OwnBossLow; lvl <= content.OwnBossHigh; lvl++ {
		for _, role := range []string{"", "schuetze"} {
			for _, cond := range []string{"", "furcht", "betaeubt"} {
				t.Run("", func(t *testing.T) {
					t.Parallel()
					d := design("X", "wolf", role, lvl)
					d.Final, d.Cond = true, cond
					d.Tidy()
					e := d.Enemy()
					e.Biomes = nil
					content.Learn([]content.Enemy{e}, nil)
					at, _, _ := bossRate(t, e, lvl, 8)
					t.Logf("Endgegner %d %s %s: %d %%", lvl, role, cond, at)
					if at < 35 || at > 88 {
						t.Errorf("Endgegner Stufe %d %s %s: %d %%, gewollt 35 bis 88", lvl, role, cond, at)
					}
				})
			}
		}
	}
}
