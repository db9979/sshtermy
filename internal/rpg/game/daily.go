package game

import (
	"context"
	"hash/fnv"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Tageslauf: jeden Tag dieselbe Welt und derselbe Held für alle, in Eisen,
// ohne Erbtruhe und ohne Wissen früherer Helden. Nach DailyDays Tagen
// Weltzeit ist Schluss, gewertet wird nach Punkten. Er ist eine eigene Welt
// im Regal, der eigentliche Spielstand bleibt unberührt.

const (
	// DailyDays: so lange dauert ein Tageslauf (Weltzeit).
	DailyDays = 5
	// dailyLevel: Stufe des Helden am Anfang, damit gleich etwas zu wählen ist.
	dailyLevel = 3
	// dailyPotions: Heiltränke zum Auftakt (Eisen verzeiht nichts).
	dailyPotions = 3
	// EndDaily: die Tage sind um (Report.End).
	EndDaily = "tageslauf"
)

// Punkte des Tageslaufs.
const (
	ptLevel  = 100 // je Stufe über dailyLevel
	ptKill   = 10
	ptBoss   = 400
	ptQuest  = 80
	ptVisit  = 25
	ptRiddle = 60
	ptSalt   = 5  // Salz je Punkt
	ptAlive  = 25 // Prozent obendrauf für den, der durchhält
)

// Daily: Plan eines Tages, für alle gleich.
type Daily struct {
	Date  string // 2026-12-22
	Seed  seed.Seed
	Name  string
	Race  string
	Class string
	Back  string
}

// DailyDate: Tag des Tageslaufs zur Uhrzeit t.
func DailyDate(t time.Time) string { return t.Format(time.DateOnly) }

// DailyOf: der Plan zum Tag. Gleich auf allen Rechnern.
func DailyOf(date string) Daily {
	f := fnv.New64a()
	f.Write([]byte("tageslauf/" + date))
	r := rand.New(rand.NewPCG(f.Sum64(), 0xda117))
	c := content.Get()
	var classes []content.Class
	for _, cl := range c.Classes {
		if !cl.Hybrid {
			classes = append(classes, cl)
		}
	}
	at := func(n int) int { return int(r.Uint64() % uint64(n)) }
	d := Daily{Date: date, Seed: seed.Random(r)}
	d.Race, d.Class, d.Back = c.Races[at(len(c.Races))].ID, classes[at(len(classes))].ID, c.Backgrounds[at(len(c.Backgrounds))].ID
	d.Name = SuggestName(r.Uint64(), r.Uint64())
	return d
}

// AutoBase: Punktekauf nach Klasse (Hauptwerte zuerst), 27 Punkte.
func AutoBase(cl content.Class) [6]int {
	order := append([]string{}, cl.Primary...)
	for _, a := range []string{"con", "dex", "wis", "str", "int", "cha"} {
		if !slices.Contains(order, a) {
			order = append(order, a)
		}
	}
	vals := []int{15, 14, 13, 12, 10, 8}
	var b [6]int
	for i, a := range order {
		b[AttrIndex(a)] = vals[i]
	}
	return b
}

// NewDaily: Welt und Held des Tages.
func NewDaily(ctx context.Context, date string, now time.Time) (*Game, error) {
	return newDaily(ctx, DailyOf(date), now)
}

func newDaily(ctx context.Context, d Daily, now time.Time) (*Game, error) {
	g, err := New(ctx, d.Seed, Iron, world.Small, now)
	if err != nil {
		return nil, err
	}
	cl, _ := content.Get().Class(d.Class)
	h, err := NewHero(d.Name, d.Race, d.Class, d.Back, AutoBase(cl), false)
	if err != nil {
		return nil, err
	}
	g.S.Daily = d.Date
	if !g.ChooseTale(TaleSalt, HardNormal) || !g.SetHero(h, Iron) {
		return nil, ErrHero
	}
	for g.S.Hero.Level < dailyLevel {
		g.climbLevels(XPToNext(g.S.Hero.Level) - g.S.Hero.XP)
	}
	for range dailyPotions {
		g.S.Hero.addItem(newItem("heiltrank", content.RarCommon, 1))
	}
	g.S.Hero.Restore()
	g.S.UI.Tour = 0
	return g, nil
}

// DailyLeft: Minuten Weltzeit bis zum Ende (0 außerhalb des Tageslaufs).
func (g *Game) DailyLeft() int {
	if g.S.Daily == "" {
		return 0
	}
	return max(0, DailyDays*24*60+startMinute-int(g.S.Minute))
}

// ScoreRow: eine Zeile der Punkterechnung.
type ScoreRow struct {
	Kind string // wie Deed.Kind, dazu ScoreQuests …
	N    int
	Pts  int
}

// Zeilen der Punkterechnung, die keine Taten sind.
const (
	ScoreQuests  = "quests"
	ScoreRiddles = "riddles"
	ScoreSalt    = "salt"
	ScoreAlive   = "alive"
)

// DailyScore: Punkte bis jetzt, aufgeschlüsselt. alive: die Tage überstanden.
func (g *Game) DailyScore(alive bool) (rows []ScoreRow, sum int) {
	h := &g.S.Hero
	add := func(kind string, n, pts int) {
		if n > 0 && pts > 0 {
			rows = append(rows, ScoreRow{kind, n, pts})
			sum += pts
		}
	}
	add(DeedLevel, h.Level, (h.Level-dailyLevel)*ptLevel)
	add(DeedKills, h.Stats.Kills, h.Stats.Kills*ptKill)
	add(DeedBosses, h.Stats.Bosses, h.Stats.Bosses*ptBoss)
	add(ScoreQuests, h.Stats.Quests, h.Stats.Quests*ptQuest)
	add(DeedVisited, h.Stats.Visited, h.Stats.Visited*ptVisit)
	add(ScoreRiddles, h.Stats.Riddles, h.Stats.Riddles*ptRiddle)
	add(ScoreSalt, h.Salt, h.Salt/ptSalt)
	if alive {
		add(ScoreAlive, DailyDays, sum*ptAlive/100)
	}
	return rows, sum
}

// dailyCheck: nach jeder Eingabe, sind die Tage um? Ein Kampf wird noch zu
// Ende geführt.
func (g *Game) dailyCheck() {
	if g.S.Daily == "" || g.NeedsHero() || g.S.Battle != nil || g.S.Death != nil || g.DailyLeft() > 0 {
		return
	}
	r := g.report(EndDaily, "", "", 0, 0)
	g.dailyScored(&r)
	g.S.Crypt = nil
	g.endRun(r)
	g.S.Death = &r
	g.S.UI.Screen, g.S.UI.Help, g.S.UI.Confirm = ScrDeath, false, ""
}

// dailyScored: Punkte in den Bericht und ins Buch, bevor der Held geht.
func (g *Game) dailyScored(r *Report) {
	if g.S.Daily == "" {
		return
	}
	r.Daily = g.S.Daily
	_, r.Score = g.DailyScore(r.End == EndDaily)
	if g.S.Finds == nil {
		g.S.Finds = map[string]Find{}
	}
	g.S.Finds[dayPrefix+r.Daily] = Find{Hero: r.Name, Day: r.Day, Lvl: r.Level, N: r.Score}
}

// QuitDaily: laufender Tageslauf wird aufgegeben (Welt gelöscht). Der
// Versuch zählt trotzdem.
func (g *Game) QuitDaily() []Report {
	if g.S.Daily != "" && !g.NeedsHero() {
		r := g.report(EndRetire, "", "", 0, 0)
		g.dailyScored(&r)
		g.endRun(r)
	}
	return g.TakeHalls()
}

// DailyRanks: Tagesläufe eines Tages, die meisten Punkte zuerst; je Rechner
// und Spieler zählt der erste Versuch.
func DailyRanks(halls []Report, date string) []Report {
	first := map[string]int{}
	var out []Report
	for _, r := range halls {
		if r.Daily != date {
			continue
		}
		who := r.Player
		if i, ok := first[who]; ok {
			if r.At.Before(out[i].At) {
				out[i] = r
			}
			continue
		}
		first[who] = len(out)
		out = append(out, r)
	}
	slices.SortStableFunc(out, func(a, b Report) int { return b.Score - a.Score })
	return out
}
