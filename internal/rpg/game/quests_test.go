package game

import (
	"reflect"
	"slices"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// settlement: erste Siedlung (mit Fraktion), Held steht dort.
func settlement(t *testing.T, g *Game, want string) int {
	t.Helper()
	for i, pl := range g.W.Places {
		if f := g.PlaceFaction(i); f != "" && (want == "" || f == want) {
			g.S.Pos = Point{X: pl.X, Y: pl.Y}
			return i
		}
	}
	t.Skipf("keine Siedlung der Fraktion %q", want)
	return -1
}

func TestPlaceFactions(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	seen := map[string]int{}
	for i, pl := range g.W.Places {
		f := g.PlaceFaction(i)
		switch pl.Kind {
		case world.Village, world.Town:
			fac, ok := content.Get().Faction(f)
			if !ok || !fac.Settled {
				t.Fatalf("%s ohne Fraktion: %q", pl.Name, f)
			}
			seen[f]++
		default:
			if f != "" {
				t.Fatalf("%s (%s) gehört %q", pl.Name, pl.Kind, f)
			}
		}
	}
	if len(seen) < 3 {
		t.Fatalf("zu wenig Vielfalt: %v", seen)
	}
}

func TestRepSpreadsAndClamps(t *testing.T) {
	g := newGame(t, s1, world.Small)
	g.addRep("salzgilde", 30)
	if g.Rep("salzgilde") != 30 || g.Rep("grauer_orden") != 10 || g.Rep("freie_klingen") != -10 {
		t.Fatalf("Ruf: %v", g.S.World.Rep)
	}
	g.addRep("salzgilde", 500)
	if g.Rep("salzgilde") != RepMax || RepTier(RepMax) != RepRevered || RepTier(-30) != RepHostile {
		t.Fatal("Grenzen")
	}
	// Ein Bandit weniger: Klingen sauer, Gilde froh
	g2 := newGame(t, s1, world.Small)
	e, _ := content.Get().Enemy("wegelagerer")
	g2.killRep(e)
	if g2.Rep("freie_klingen") >= 0 || g2.Rep("salzgilde") <= 0 {
		t.Fatalf("Ruf nach Kampf: %v", g2.S.World.Rep)
	}
}

func TestBoardDeterministic(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	i := settlement(t, g, "")
	b := g.board(i)
	if len(b.Offers) == 0 {
		t.Fatal("leerer Anschlag")
	}
	offers := append([]Quest(nil), b.Offers...)
	g.S.Board = nil
	if !reflect.DeepEqual(g.board(i).Offers, offers) {
		t.Fatal("Anschlag nicht fest")
	}
	for _, q := range offers {
		if q.XP <= 0 || q.Faction != g.PlaceFaction(i) || q.Giver != i {
			t.Fatalf("Angebot: %+v", q)
		}
	}
	// Erzählter Auftrag zuerst, wenn es einen gibt
	f := g.PlaceFaction(i)
	for _, s := range content.Get().Quests.Stories {
		if s.Giver == f {
			if offers[0].Story == "" {
				t.Fatalf("erzählter Auftrag fehlt: %+v", offers[0])
			}
			break
		}
	}
}

// takeTpl: Auftrag einer Art annehmen (selbst gebaut, falls der Anschlag keinen hat).
func takeTpl(t *testing.T, g *Game, i int, tpl, target, fac string) *Quest {
	t.Helper()
	q, ok := g.makeQuest(g.rng, i, g.PlaceFaction(i), tpl, target, fac, 0)
	if !ok {
		t.Skipf("keine %s in dieser Welt", tpl)
	}
	q.ID = "t-" + tpl
	g.S.Board = &Board{Place: i, Week: (g.Day() - 1) / 7, Offers: []Quest{q}}
	if !g.takeQuest(0) {
		t.Fatal("nicht angenommen")
	}
	return &g.S.Quests[len(g.S.Quests)-1]
}

func TestCourierQuest(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	i := settlement(t, g, "")
	q := takeTpl(t, g, i, "courier", "", "")
	target, salt, xp, f := q.Place, g.S.Hero.Salt, g.S.Hero.XP, q.Faction
	rep := g.Rep(f)
	g.questArrive(target)
	if len(g.S.Quests) != 0 || g.S.Hero.Salt <= salt || g.Rep(f) <= rep || (g.S.Hero.XP <= xp && g.S.Hero.Level == 1) || g.S.Hero.Stats.Quests != 1 {
		t.Fatalf("Botengang nicht erledigt: %+v", g.S.Quests)
	}
	if g.S.Log[len(g.S.Log)-1].Kind != EvXP && !slices.ContainsFunc(g.S.Log, func(e Entry) bool { return e.Kind == EvQuestDone }) {
		t.Fatal("kein Eintrag")
	}
}

func TestBountyQuest(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	i := settlement(t, g, "")
	q := takeTpl(t, g, i, "bounty", "", "freie_klingen")
	e, _ := content.Get().Enemy("wegelagerer")
	wolf, _ := content.Get().Enemy("wolf")
	g.questKill(wolf)
	if g.S.Quests[0].Have != 0 {
		t.Fatal("Wolf zählt fürs Kopfgeld")
	}
	for range q.N {
		g.questKill(e)
	}
	if g.S.Quests[0].Stage != 1 || g.S.Quests[0].QuestGoal() != i {
		t.Fatalf("nicht bereit: %+v", g.S.Quests[0])
	}
	g.questArrive(i)
	if len(g.S.Quests) != 0 {
		t.Fatal("Kopfgeld nicht ausgezahlt")
	}
}

func TestFetchAndOffering(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	i := settlement(t, g, "")
	q := takeTpl(t, g, i, "fetch", "", "")
	ruin := q.Place
	g.questArrive(ruin)
	if g.S.Quests[0].Stage != 1 {
		t.Fatal("Erbstück nicht gefunden")
	}
	g.questArrive(i)
	if len(g.S.Quests) != 0 {
		t.Fatal("Bergung nicht abgeschlossen")
	}
	o := takeTpl(t, g, i, "offering", "", "")
	g.S.Hero.Salt = 0
	g.questArrive(o.Place)
	if len(g.S.Quests) != 1 {
		t.Fatal("Opfer ohne Salz angenommen")
	}
	g.S.Hero.Salt = 1000
	g.questArrive(g.S.Quests[0].Place)
	if len(g.S.Quests) != 0 || g.S.Hero.Salt >= 1000 {
		t.Fatal("Opfer nicht gebracht")
	}
}

func TestQuestLimitAndAbandon(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	i := settlement(t, g, "")
	for range MaxQuests {
		takeTpl(t, g, i, "bounty", "", "rabenkult")
	}
	takeTpl(t, g, i, "bounty", "", "rabenkult")
	if len(g.S.Quests) != MaxQuests {
		t.Fatalf("%d Aufträge", len(g.S.Quests))
	}
	f := g.S.Quests[0].Faction
	rep := g.Rep(f)
	g.S.UI.Screen, g.S.UI.Side, g.S.UI.Sel = ScrQuests, 0, 0
	g.Key("d")
	if len(g.S.Quests) != MaxQuests {
		t.Fatal("Aufgeben ohne Rückfrage")
	}
	g.Key("d")
	if len(g.S.Quests) != MaxQuests-1 || g.Rep(f) >= rep {
		t.Fatal("Aufgeben kostet keinen Ruf")
	}
}

func TestShunnedAndRitual(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	i := settlement(t, g, "")
	f := g.PlaceFaction(i)
	g.S.Hero.Salt = 100
	found := len(g.S.World.Found)
	g.Key("s")
	if g.Rep(f) < 6 || g.S.Hero.Salt != 100-g.RitualCost() || len(g.S.World.Found) != found+1 && found < len(g.W.Places) {
		t.Fatalf("Salz teilen: Ruf %d, Salz %d", g.Rep(f), g.S.Hero.Salt)
	}
	g.Key("s")
	if g.S.Hero.Salt != 100-g.RitualCost() {
		t.Fatal("zweimal in einer Woche")
	}
	g.addRep(f, -80)
	if !g.Shunned(i) || g.CurrentBoard() != nil {
		t.Fatal("verhasst, aber Anschlag offen")
	}
	g.S.UI.Screen = ""
	g.Key("e")
	if g.S.UI.Screen == ScrShop || g.S.Log[len(g.S.Log)-1].Kind != EvShunned {
		t.Fatal("Händler handelt trotz schlechtem Ruf")
	}
}

func TestStoryOncePerWorld(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	i := settlement(t, g, "")
	b := g.board(i)
	if len(b.Offers) == 0 || b.Offers[0].Story == "" {
		t.Skip("keine Geschichte für diese Fraktion")
	}
	story := b.Offers[0].Story
	g.takeQuest(0)
	k := len(g.S.Quests) - 1
	g.completeQuest(k)
	g.S.Board = nil
	for _, q := range g.board(i).Offers {
		if q.Story == story {
			t.Fatal("Geschichte zweimal")
		}
	}
}

func TestQuestsSurviveSaveAndRunEnd(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	i := settlement(t, g, "")
	takeTpl(t, g, i, "bounty", "", "rabenkult")
	g.addRep("salzgilde", 40)
	data, _ := g.Marshal()
	g2, err := Load(data, false)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g2.S.Quests, g.S.Quests) || g2.Rep("salzgilde") != 40 {
		t.Fatal("Aufträge oder Ruf verloren")
	}
	g2.S.Mode = Iron
	fallToDeath(t, g2)
	if len(g2.S.Quests) != 0 || g2.Rep("salzgilde") != 20 {
		t.Fatalf("nach Eisen-Tod: %d Aufträge, Ruf %d", len(g2.S.Quests), g2.Rep("salzgilde"))
	}
}
