package game

import (
	"slices"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// wayWorth: grober Wert in Salz-Einheiten.
func wayWorth(o *content.WayTurn) float64 {
	if o == nil {
		return 0
	}
	v := float64(o.Salt) + 6*float64(o.Item) + 0.7*float64(o.XP) + 0.05*float64(o.HP) + 0.02*float64(o.MP) + 2.5*float64(o.N)
	for _, r := range o.Rep {
		v += 0.4 * float64(r.N)
	}
	if o.Secret {
		v += 3
	}
	if o.Foes != "" {
		v -= 1.5 // gefährlich, bringt aber auch Beute
	}
	return v
}

// TestWayContent: jedes Ereignis vollständig, jede Möglichkeit lohnt sich
// etwa gleich, keine ist eine Falle.
func TestWayContent(t *testing.T) {
	c := content.Get()
	if len(c.Ways) < 35 {
		t.Fatalf("nur %d Ereignisse", len(c.Ways))
	}
	seen := map[string]bool{}
	text := func(x content.Text, what string) {
		if x.De == "" || x.En == "" {
			t.Errorf("%s: Text fehlt", what)
		}
	}
	known := []string{"tief", "wasser", "sand", "wiese", "heide", "wald", "moor", "huegel", "fels", "schnee"}
	for _, w := range c.Ways {
		if seen[w.ID] || w.Pic == "" || len(w.Opts) < 2 || len(w.Opts) > 3 || w.When != "" && w.When != "tag" && w.When != "nacht" {
			t.Errorf("%s: unvollständig oder doppelt", w.ID)
		}
		seen[w.ID] = true
		text(w.Name, w.ID)
		text(w.Text, w.ID)
		for _, b := range w.At {
			if !slices.Contains(known, b) {
				t.Errorf("%s: Gelände %q", w.ID, b)
			}
		}
		lo, hi := 1e9, -1e9
		for _, o := range w.Opts {
			text(o.Name, w.ID+"/"+o.ID)
			if (o.Test == nil) != (o.Bad == nil) {
				t.Errorf("%s/%s: Probe ohne zweiten Ausgang", w.ID, o.ID)
			}
			for _, x := range []*content.WayTurn{&o.Good, o.Bad, o.Later} {
				if x == nil {
					continue
				}
				text(x.Say, w.ID+"/"+o.ID)
				for _, r := range x.Rep {
					if _, ok := c.Faction(r.F); !ok {
						t.Errorf("%s: Fraktion %q", w.ID, r.F)
					}
				}
				if _, ok := c.Faction(x.Foes); x.Foes != "" && !ok {
					t.Errorf("%s: Gegner %q", w.ID, x.Foes)
				}
				if it := newItem(x.Give, content.RarCommon, 1); (x.Give == "") != (x.N == 0) || x.Give != "" && !it.valid() {
					t.Errorf("%s: Gegenstand %q", w.ID, x.Give)
				}
			}
			p := 1.0
			if o.Test != nil {
				if AttrIndex(o.Test.Attr) < 0 || o.Test.DC < 10 || o.Test.DC > 15 {
					t.Errorf("%s/%s: Probe %+v", w.ID, o.ID, *o.Test)
				}
				p = float64(21+2-o.Test.DC) / 20
			}
			v := p*wayWorth(&o.Good) + (1-p)*wayWorth(o.Bad) - float64(o.Cost) + wayWorth(o.Later)
			lo, hi = min(lo, v), max(hi, v)
			if v < 0.9 || v > 5.6 {
				t.Errorf("%s/%s: Wert %.1f", w.ID, o.ID, v)
			}
		}
		if hi-lo > 2.4 {
			t.Errorf("%s: Möglichkeiten zu verschieden, %.1f bis %.1f", w.ID, lo, hi)
		}
	}
	for _, b := range known[2:] { // überall und immer gibt es genug davon
		for _, night := range []bool{false, true} {
			n := 0
			for _, w := range c.Ways {
				if w.Fits(b, night) {
					n++
				}
			}
			if n < 8 {
				t.Errorf("%s nachts=%v: nur %d Ereignisse", b, night, n)
			}
		}
	}
}

// TestWays: jede Möglichkeit jedes Ereignisses lässt sich wählen, wirkt,
// tötet nie und holt den Helden später ein.
func TestWays(t *testing.T) {
	fights := 0
	for _, w := range content.Get().Ways {
		for i, o := range w.Opts {
			for seed := range uint64(4) {
				g := classGame(t, "krieger", 3)
				outside(t, g)
				g.rng.Seed(seed, 7)
				h := &g.S.Hero
				h.HP, h.Salt = 1, 500
				g.S.Way, g.S.UI.Screen, g.S.UI.Side = w.ID, ScrWay, 0
				for range i {
					g.Key("j")
				}
				if !g.Key("enter") || g.S.UI.Side != 1 || g.S.Way != "" {
					t.Fatalf("%s/%s nicht gewählt", w.ID, o.ID)
				}
				d, _ := g.WayLast()
				_, _, turn, ok := d.Data()
				if !ok || d.Opt != i || h.HP < 1 || g.S.Death != nil {
					t.Fatalf("%s/%s: %+v, Leben %d", w.ID, o.ID, d, h.HP)
				}
				data, _ := g.Marshal()
				if g2, err := Load(data, false); err != nil || g2.S.UI.Screen != ScrWay || len(g2.S.Ways) != 1 {
					t.Fatalf("%s: nach dem Laden weg (%v)", w.ID, err)
				}
				if g.Key("enter"); g.S.UI.Screen != "" || (g.S.Battle != nil) != (turn.Foes != "") {
					t.Fatalf("%s/%s: danach %q, Kampf %v", w.ID, o.ID, g.S.UI.Screen, g.S.Battle != nil)
				}
				if g.S.Battle != nil {
					fights++
					continue
				}
				if (d.Due > 0) != (o.Later != nil && d.Good) {
					t.Fatalf("%s/%s: Folge %+v", w.ID, o.ID, d)
				}
				if d.Due == 0 {
					continue
				}
				h.HP = h.MaxHP()
				if g.wayEcho() {
					t.Fatalf("%s/%s: Folge zu früh", w.ID, o.ID)
				}
				g.S.Minute = int64(d.Due+1) * 24 * 60
				if !g.wayEcho() || g.S.UI.Screen != ScrWayEcho {
					t.Fatalf("%s/%s: Folge bleibt aus", w.ID, o.ID)
				}
				if g.Key("enter"); g.wayEcho() {
					t.Fatalf("%s/%s: Folge zweimal", w.ID, o.ID)
				}
			}
		}
	}
	if fights == 0 {
		t.Error("kein Ereignis endet im Kampf")
	}
}

// TestWayPace: Ereignisse kommen ab und zu, nicht ständig, und wiederholen
// sich erst, wenn alle anderen dran waren.
func TestWayPace(t *testing.T) {
	g := classGame(t, "magier", 4)
	outside(t, g)
	g.S.UI.Tour = 0
	got, steps := []string{}, 6000
	for i := range steps {
		g.S.Hero.Stats.Steps++
		g.S.Turn++
		g.S.Calm = 0
		if g.wayStep(world.Plain) {
			got = append(got, g.S.Way)
			g.S.Ways = append(g.S.Ways, WayDone{ID: g.S.Way})
			g.S.Way, g.S.UI.Screen = "", ""
			if len(got) > 1 && i == 0 {
				t.Fatal("ohne Pause")
			}
		}
	}
	if every := steps / max(len(got), 1); every < 80 || every > 140 {
		t.Errorf("alle %d Schritte ein Ereignis", every)
	}
	for i, id := range got[:min(15, len(got))] {
		if slices.Contains(got[:i], id) {
			t.Errorf("%s kommt zu früh wieder", id)
		}
	}
	// arm: nicht wählbar, was man nicht bezahlen kann
	g.S.Hero.Salt = 0
	g.S.Way, g.S.UI.Screen, g.S.UI.Side = "zoll", ScrWay, 0
	if g.Key("enter"); g.S.UI.Side != 0 {
		t.Error("Zoll ohne Salz bezahlt")
	}
	if g.Key("esc"); g.S.UI.Screen != "" || g.S.Way != "" {
		t.Error("Esc geht nicht weiter")
	}
}
