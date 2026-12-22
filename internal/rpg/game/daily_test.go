package game

import (
	"context"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// dailyBot spielt einen Tageslauf bis zum Ende: zieht durchs Land, kämpft,
// rastet. home: verlässt den Startort nie (Rasten bringt keine Punkte).
func dailyBot(t *testing.T, d Daily, salt uint64, home bool) Report {
	t.Helper()
	g, err := newDaily(context.Background(), d, t0)
	if err != nil {
		t.Fatal(d, err)
	}
	r := rand.New(rand.NewPCG(d.Seed.Value()^salt, 0xb07))
	h := &g.S.Hero
	for tier := range 3 { // Talente verteilt jeder Spieler zuerst
		for _, tr := range h.class().Trees {
			h.Learn(content.Get().TreeTalents(tr)[tier].ID)
		}
	}
	keys := []string{"h", "j", "k", "l", "y", "u", "b", "n"}
	dir := keys[r.IntN(8)]
	for range 20000 {
		h = &g.S.Hero
		switch {
		case g.S.Death != nil:
			return *g.S.Death
		case g.S.UI.Screen != "" || g.S.UI.Help || g.S.Town != nil:
			g.Key("esc")
		case g.InBattle() && h.HP*5 < h.MaxHP()*2 && botDrinks(g):
		case g.InBattle():
			simBot(g)
		case home || h.HP*4 < h.MaxHP()*3 || h.MaxMP() > 0 && h.MP*3 < h.MaxMP():
			g.Key(".")
		default:
			d := dirs[dir]
			if g.Zone(g.S.Pos.X+d.X, g.S.Pos.Y+d.Y) > g.Zone(g.S.Pos.X, g.S.Pos.Y) || r.IntN(8) == 0 || !g.Key(dir) {
				dir = keys[r.IntN(8)]
			}
			g.S.UI.Confirm = ""
		}
	}
	t.Fatal("Tageslauf endet nicht: ", d)
	return Report{}
}

// botDrinks: Heiltrank im Kampf, wenn einer da ist.
func botDrinks(g *Game) bool {
	if g.S.UI.Screen != "" || !slices.ContainsFunc(g.S.Hero.Inv, func(it Item) bool { return it.Base == "heiltrank" }) {
		return false
	}
	g.Key("i")
	for i, r := range g.InvRows() {
		if r.Idx >= 0 && g.S.Hero.Inv[r.Idx].Base == "heiltrank" {
			g.S.UI.Sel = i
			g.Key("enter")
			break
		}
	}
	if g.S.UI.Screen == ScrInv {
		g.Key("esc")
	}
	return true
}

// TestDailySame: am selben Tag überall derselbe Held in derselben Welt, am
// nächsten Tag ein anderer.
func TestDailySame(t *testing.T) {
	a, err := NewDaily(context.Background(), "2026-12-22", t0)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := NewDaily(context.Background(), "2026-12-22", t0.Add(7*time.Hour))
	c, _ := NewDaily(context.Background(), "2026-12-23", t0)
	key := func(g *Game) string {
		h := g.S.Hero
		return fmt.Sprint(g.S.Seed, h.Name, h.Race, h.Class, h.Background, h.Base, h.Level, h.Salt, g.S.Pos, g.S.Mode, g.S.Hard)
	}
	if key(a) != key(b) || key(a) == key(c) {
		t.Errorf("a %s\nb %s\nc %s", key(a), key(b), key(c))
	}
	for _, k := range []string{"l", "l", "j", "j", "l"} {
		a.Key(k)
		b.Key(k)
	}
	if a.S.Pos != b.S.Pos || a.S.Hero.HP != b.S.Hero.HP || (a.S.Battle == nil) != (b.S.Battle == nil) {
		t.Error("gleiche Tasten, anderer Verlauf")
	}
	if a.S.Hero.Level != dailyLevel || a.S.Hero.TalentPts < 1 || a.S.Daily == "" {
		t.Errorf("Held des Tages: %+v", a.S.Hero)
	}
	seen := map[string]int{}
	for i := range 200 {
		seen[DailyOf(DailyDate(t0.AddDate(0, 0, i))).Class]++
	}
	for _, cl := range content.Get().Classes {
		if (seen[cl.ID] == 0) != cl.Hybrid {
			t.Errorf("%s kommt %d-mal in 200 Tagen", cl.ID, seen[cl.ID])
		}
	}
}

// TestDailyEnds: nach fünf Tagen ist Schluss, mit Punkten, Buch und Erfolg.
func TestDailyEnds(t *testing.T) {
	g, _ := NewDaily(context.Background(), "2026-12-22", t0)
	g.S.Hero.Stats.Kills, g.S.Hero.Stats.Quests = 7, 2
	g.S.Minute = DailyDays*24*60 + startMinute - 5
	if g.DailyLeft() != 5 {
		t.Error("Rest", g.DailyLeft())
	}
	_, want := g.DailyScore(true)
	g.S.Battle = nil
	g.Key(".")
	for g.S.Battle != nil { // beim Rasten überrascht
		g.S.Battle = nil
		g.Key(".")
	}
	r := g.S.Death
	if r == nil || r.End != EndDaily || r.Daily != "2026-12-22" || r.Score != want || !g.NeedsHero() {
		t.Fatalf("Ende: %+v, erwartet %d Punkte", r, want)
	}
	halls := g.TakeHalls()
	if len(halls) != 1 || halls[0].Score != want {
		t.Fatalf("Hallen: %+v", halls)
	}
	n := newGame(t, s1, world.Small)
	n.KeepFinds(g.S.Finds)
	n.Key(".")
	if _, ok := n.S.Finds[trophyPrefix+"tageswerk"]; !ok {
		t.Error("Erfolg Tagwerk fehlt")
	}
	if _, ok := n.S.Finds[trophyPrefix+"woche"]; ok {
		t.Error("eine Woche nach einem Tag")
	}
	n.KeepFinds(map[string]Find{"tag:gestern": {}, "erfolg:gibtsnicht": {}})
	if len(n.S.Finds) != len(g.S.Finds)+1 && n.S.Finds["tag:gestern"] != (Find{}) {
		t.Error("Unbekanntes übernommen")
	}
	if _, ok := n.S.Finds["tag:gestern"]; ok {
		t.Error("ungültiger Tag übernommen")
	}
}

func TestDailyRanks(t *testing.T) {
	l := []Report{
		{Daily: "2026-12-22", Score: 900, At: t0.Add(time.Hour)}, // zweiter Versuch
		{Daily: "2026-12-22", Score: 300, At: t0},
		{Daily: "2026-12-22", Score: 500, Player: "Mara", At: t0},
		{Daily: "2026-12-21", Score: 999, At: t0}, {Score: 5000},
	}
	got := DailyRanks(l, "2026-12-22")
	if len(got) != 2 || got[0].Player != "Mara" || got[1].Score != 300 {
		t.Errorf("%+v", got)
	}
	g, _ := NewDaily(context.Background(), "2026-12-22", t0)
	if q := g.QuitDaily(); len(q) != 1 || q[0].Daily == "" || !g.NeedsHero() {
		t.Errorf("Aufgeben: %+v", q)
	}
}

// TestDailyBalance: jede Klasse kann mithalten, Herumsitzen lohnt nicht.
func TestDailyBalance(t *testing.T) {
	if testing.Short() || raceBuild {
		t.Skip()
	}
	const days = 6
	med := map[string]int{}
	for _, cl := range content.Get().Classes {
		if cl.Hybrid {
			continue
		}
		var pts []int
		alive, lvl, kills := 0, 0, 0
		for i := range days {
			d := DailyOf(DailyDate(t0.AddDate(0, 0, i)))
			d.Class = cl.ID
			r := dailyBot(t, d, uint64(i), false)
			pts = append(pts, r.Score)
			lvl += r.Level
			if r.End == EndDaily {
				alive++
			}
			for _, x := range r.Deeds {
				if x.Kind == DeedKills {
					kills += int(x.N)
				}
			}
		}
		slices.Sort(pts)
		med[cl.ID] = (pts[days/2] + pts[days/2-1]) / 2
		t.Logf("%-14s Punkte %v, überlebt %d/%d, Stufe Ø %.1f, Siege Ø %d", cl.ID, pts, alive, days, float64(lvl)/days, kills/days)
	}
	lo, hi := 1<<30, 0
	for _, m := range med {
		lo, hi = min(lo, m), max(hi, m)
	}
	idle := dailyBot(t, DailyOf(DailyDate(t0)), 1, true)
	t.Logf("schwächste %d, stärkste %d, Stubenhocker %d (%s)", lo, hi, idle.Score, idle.End)
	if lo <= idle.Score {
		t.Errorf("Herumsitzen bringt %d, die schwächste Klasse %d", idle.Score, lo)
	}
	if hi > 8*max(1, lo) { // am selben Tag spielen alle dieselbe Klasse
		t.Errorf("Spanne zu groß: %d bis %d", lo, hi)
	}
}
