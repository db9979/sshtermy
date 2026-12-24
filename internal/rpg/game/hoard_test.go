package game

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// hoardGame: Held am ersten Podest der ersten Schatzkammer dieser Welten.
func hoardGame(t *testing.T, class string, lvl int) *Game {
	t.Helper()
	for num := range 12 {
		g := classGame(t, class, lvl)
		s := s1
		s.Number = num
		w := taleGame(t, s, TaleSalt, HardNormal)
		w.S.Hero = g.S.Hero
		if intoHoard(w) {
			return w
		}
	}
	t.Fatal("keine Schatzkammer")
	return nil
}

func intoHoard(g *Game) bool {
	for i := range g.W.Places {
		for f := range g.CryptDepth(i) {
			if !g.hoardOn(i, f) {
				continue
			}
			g.S.Crypt = &Crypt{Place: i, Floor: f, Fight: -1, Seen: make([]bool, CryptW*CryptH)}
			if k := slices.Index(g.cryptCells(), CPlinth); k >= 0 {
				g.S.Crypt.Pos = Point{X: k % CryptW, Y: k / CryptW}
				return true
			}
		}
	}
	return false
}

// TestHoard: vier verschiedene Schätze, die Auswahl bleibt stehen, nur einer
// darf mit, danach ist Schluss und die Ebene ist wach.
func TestHoard(t *testing.T) {
	for _, cl := range content.Get().Classes {
		g := hoardGame(t, cl.ID, 6)
		if !g.Key("enter") || g.S.UI.Screen != ScrHoard {
			t.Fatalf("%s: kein Fenster", cl.ID)
		}
		items := slices.Clone(g.Hoard().Items)
		if len(items) != HoardSize {
			t.Fatalf("%s: %d Schätze", cl.ID, len(items))
		}
		seen := map[string]bool{}
		for i, it := range items {
			if !it.valid() || it.Unknown {
				t.Errorf("%s: Schatz %d ungültig oder unerkannt: %+v", cl.ID, i, it)
			}
			seen[it.BaseOf().Slot+it.Spell] = true
			if v, ok := g.Judge(it); ok && v.Total > 60 {
				t.Errorf("%s: %s bringt %d %%", cl.ID, it.Base, v.Total)
			}
		}
		if len(seen) != HoardSize {
			t.Errorf("%s: gleiche Schätze: %v", cl.ID, seen)
		}
		// weggehen, laden, stärker werden: es liegt noch dasselbe da
		g.Key("esc")
		g.S.Hero.Level++
		b, _ := json.Marshal(g.S.World.Hoards)
		g.S.World.Hoards = nil
		if err := json.Unmarshal(b, &g.S.World.Hoards); err != nil {
			t.Fatal(err)
		}
		g.sanitizeHoards()
		g.Key("enter")
		for i, it := range g.Hoard().Items {
			if it.Key() != items[i].Key() {
				t.Fatalf("%s: Schatz %d hat gewechselt", cl.ID, i)
			}
		}
		g.S.Crypt.Mobs = []Mob{{Enemy: "skelett", X: 1, Y: 1, N: 1}}
		g.S.Hero.Inv = nil
		g.Key("3")
		g.Key("enter")
		if inv := g.S.Hero.Inv; len(inv) != 1 || inv[0].Key() != items[2].Key() {
			t.Fatalf("%s: im Gepäck liegt %v", cl.ID, inv)
		}
		if !g.HoardDone() || g.Hoard().Took != 3 || g.S.UI.Screen != "" || !g.S.Crypt.Mobs[0].Awake {
			t.Errorf("%s: Kammer nicht geschlossen: %+v", cl.ID, g.Hoard())
		}
		if g.Key("enter"); g.S.UI.Screen == ScrHoard {
			t.Errorf("%s: ein zweiter Schatz", cl.ID)
		}
	}
	// volles Gepäck: nichts geht verloren
	g := hoardGame(t, "krieger", 6)
	for len(g.S.Hero.Inv) < MaxInv {
		g.S.Hero.Inv = append(g.S.Hero.Inv, newItem("dolch", 0, 1))
	}
	g.Key("enter")
	g.Key("enter")
	if g.HoardDone() || g.S.UI.Screen != ScrHoard {
		t.Error("volles Gepäck: Schatz verloren")
	}
}

// TestHoardOdds: in jeder Welt ein paar Kammern, höchstens eine je Gruft, und
// die Podeste stehen nie im Weg.
func TestHoardOdds(t *testing.T) {
	crypts, with := 0, 0
	for num := range 8 {
		s := s1
		s.Number = num
		g := taleGame(t, s, TaleSalt, HardNormal)
		for i := range g.W.Places {
			n := 0
			for f := range g.CryptDepth(i) {
				g.S.Crypt = &Crypt{Place: i, Floor: f, Fight: -1}
				cells := g.cryptCells()
				p := 0
				for k, c := range cells {
					if c == CPlinth {
						if g.Plinth(k%CryptW, k/CryptW) != p {
							t.Error("Podeste falsch gezählt")
						}
						if cells[k+CryptW] == CWall {
							t.Error("Podest ohne Platz davor")
						}
						p++
					}
				}
				if p != 0 && p != HoardSize {
					t.Errorf("%d Podeste", p)
				}
				n += p / HoardSize
			}
			if n > 1 {
				t.Errorf("%d Kammern in einer Gruft", n)
			}
			if g.CryptDepth(i) > 0 {
				crypts++
				with += n
			}
		}
	}
	t.Logf("%d Kammern in %d Grüften", with, crypts)
	if with*100 < crypts*15 || with*100 > crypts*50 {
		t.Errorf("%d Kammern in %d Grüften", with, crypts)
	}
	// im tiefen Schacht kommen sie regelmäßig, aber nie dicht an dicht
	g := taleGame(t, s1, TaleDeep, HardNormal)
	last, n := -hoardEvery, 0
	for f := range g.CryptDepth(g.Camp()) {
		if g.hoardOn(g.Camp(), f) {
			n++
			if f/hoardEvery == last/hoardEvery && last >= 0 {
				t.Error("zwei Kammern in einem Abschnitt")
			}
			last = f
		}
	}
	t.Logf("Schacht: %d Kammern auf %d Ebenen", n, g.CryptDepth(g.Camp()))
}

// TestHoardBalance: jeder Schatz lohnt sich etwa gleich, und keiner macht den
// Rest der Beute überflüssig.
func TestHoardBalance(t *testing.T) {
	for _, lvl := range []int{3, 6, 10} {
		var sum, n [HoardSize]int
		top, best := 0, 0
		for ci, cl := range content.Get().Classes {
			for r := range 3 {
				g := hoardGame(t, cl.ID, lvl)
				gearHero(g, uint64(ci*10+r))
				g.S.World.Hoards = nil
				b := 0
				for i, it := range g.rollHoard() {
					if v, ok := g.Judge(it); ok {
						sum[i] += v.Total
						n[i]++
						top = max(top, v.Total)
						b = max(b, v.Total)
					}
				}
				best += b
			}
		}
		avg := best / (3 * len(content.Get().Classes))
		t.Logf("Stufe %d: je Podest %d %d %d %d %%, bestes im Schnitt %d %%, höchstens %d %%", lvl, sum[0]/max(1, n[0]), sum[1]/max(1, n[1]), sum[2]/max(1, n[2]), sum[3]/max(1, n[3]), avg, top)
		if avg < 6 || avg > 28 || top > 45 {
			t.Errorf("Stufe %d: Schätze fallen aus dem Rahmen", lvl)
		}
	}
}
