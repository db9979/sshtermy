package game

import (
	"slices"
	"strings"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Bestiarium (B): alle Wesen, denen je ein Held begegnet ist. Es steht im
// Fundbuch und bleibt daher über alle Helden und Welten. Wer eine Art oft
// genug besiegt hat, kennt ihre Lücken in der Deckung.

const (
	ScrBeasts = "beasts"

	// Kenner: ab so vielen Siegen zählt die Rüstung der Art eins weniger.
	BeastMaster = 10

	beastPrefix = "wesen:"
)

func isBeast(id string) bool {
	b, ok := strings.CutPrefix(id, beastPrefix)
	if !ok {
		return false
	}
	_, ok = content.Get().Enemy(b)
	return ok
}

// Beast: was das Bestiarium über eine Art weiß (N: Siege).
func (g *Game) Beast(id string) (Find, bool) {
	f, ok := g.S.Finds[beastPrefix+id]
	return f, ok
}

// Mastered: kennt der Held die Art so gut, dass er Lücken findet?
func (g *Game) Mastered(id string) bool {
	f, _ := g.Beast(id)
	return f.N >= BeastMaster
}

// meetBeasts: nach jeder Eingabe, wer im Kampf dabei ist, kommt ins Buch.
func (g *Game) meetBeasts() {
	if g.S.Battle == nil {
		return
	}
	for _, u := range g.S.Battle.Units[1:] {
		g.beast(u.Enemy, 0)
	}
}

// beast: Eintrag anlegen und n Siege dazuzählen.
func (g *Game) beast(id string, n int) {
	key := beastPrefix + id
	f, ok := g.S.Finds[key]
	if ok && n == 0 || !isBeast(key) {
		return
	}
	if !ok {
		f = Find{Hero: g.S.Hero.Name, Day: g.Day(), Lvl: g.S.Hero.Level}
	}
	f.N += n
	if g.S.Finds == nil {
		g.S.Finds = map[string]Find{}
	}
	g.S.Finds[key] = f
	if n > 0 && f.N == BeastMaster {
		g.log(EvMaster, id, "")
	}
}

// BeastRow: eine Zeile im Bestiarium.
type BeastRow struct {
	Enemy content.Enemy
	Find  Find
	Known bool
}

// Beasts: erst die Wesen nach Stufe, dann die Herren. Endgegner anderer
// Geschichten stehen nur darin, wenn man sie kennt (sonst verriete das Buch
// sie); total zählt daher nur, was jeder finden kann.
func (g *Game) Beasts() (rows []BeastRow, known, total int) {
	for _, e := range g.wildlife() {
		f, ok := g.Beast(e.ID)
		if e.Tale != "" && !ok {
			continue
		}
		rows = append(rows, BeastRow{e, f, ok})
		if ok {
			known++
		}
	}
	slices.SortStableFunc(rows, func(a, b BeastRow) int {
		if a.Enemy.Boss != b.Enemy.Boss {
			if b.Enemy.Boss {
				return -1
			}
			return 1
		}
		return a.Enemy.Level - b.Enemy.Level
	})
	return rows, known, len(rows)
}

func (g *Game) beastKey(k string) bool {
	rows, _, _ := g.Beasts()
	if c := g.S.UI.Cols; c > 0 && k != "pgup" && k != "pgdown" && k != "home" && k != "end" {
		return g.colsKey(k, "B", len(rows), c)
	}
	return g.listKey(k, "B", len(rows))
}

// listKey: Tasten einer einfachen Liste mit n Zeilen, open schließt sie auch.
func (g *Game) listKey(k, open string, n int) bool {
	ui := &g.S.UI
	switch k {
	case "esc", "q", open:
		ui.Screen = ""
	case "up", "k":
		ui.Sel = max(0, ui.Sel-1)
	case "down", "j":
		ui.Sel = max(0, min(n-1, ui.Sel+1))
	case "pgup":
		ui.Sel = max(0, ui.Sel-10)
	case "pgdown":
		ui.Sel = max(0, min(n-1, ui.Sel+10))
	case "home":
		ui.Sel = 0
	case "end":
		ui.Sel = max(0, n-1)
	default:
		return false
	}
	return true
}
