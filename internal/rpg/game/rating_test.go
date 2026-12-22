package game

import (
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// TestJudge: das Urteil folgt den Werten. Besseres ist besser, Gleiches
// gleich, und der Held bleibt, wie er war.
func TestJudge(t *testing.T) {
	g := classGame(t, "krieger", 5)
	h := &g.S.Hero
	h.Equip[EqWeapon] = &Item{Base: "langschwert", Lvl: 5, Dur: 50, MaxDur: 50}
	before := h.Power()
	same := *h.Equip[EqWeapon]
	if v, ok := g.Judge(same); !ok || v.Total != 0 || v.Attack != 0 {
		t.Errorf("dasselbe Schwert: %+v", v)
	}
	good := same
	good.Rar, good.Uniq, good.Base = content.RarUnique, "frostbiss", "langschwert"
	if v, _ := g.Judge(good); v.Attack <= 0 || v.Total <= 0 {
		t.Errorf("Frostbiss sollte besser sein: %+v", v)
	}
	if v, _ := g.Judge(Item{Base: "dolch", Lvl: 1, Dur: 50, MaxDur: 50}); v.Attack >= 0 {
		t.Errorf("Dolch statt Langschwert: %+v", v)
	}
	good.Unknown = true
	if v, _ := g.Judge(good); !v.Guess || v.Attack != 0 {
		t.Errorf("Unbekanntes verrät nichts: %+v", v)
	}
	if _, ok := g.Judge(Item{Base: "heiltrank", N: 1}); ok {
		t.Error("Trank hat kein Urteil")
	}
	if after := h.Power(); after != before {
		t.Error("Vergleich hat den Helden verändert")
	}
	// Rüstung zählt als Schutz, nicht als Angriff
	h.Equip[EqBody] = nil
	if v, _ := g.Judge(Item{Base: "plattenruestung", Lvl: 12, Dur: 50, MaxDur: 50}); v.Guard <= 10 || v.Attack != 0 {
		t.Errorf("Platte: %+v", v)
	}
	// Zauberklassen: ein Stab mit Zauberschaden schlägt ein Schwert
	m := classGame(t, "magier", 5)
	m.S.Hero.Equip[EqWeapon] = &Item{Base: "zweihaender", Lvl: 5, Dur: 50, MaxDur: 50}
	if v, _ := m.Judge(Item{Base: "runenstab", Lvl: 6, Dur: 50, MaxDur: 50}); v.Attack <= 0 {
		t.Errorf("Runenstab für Magier: %+v", v)
	}
}

// TestAttrGain: jeder Punkt zeigt, was sich ändert, passend zum echten Ausgeben.
func TestAttrGain(t *testing.T) {
	for _, c := range content.Get().Classes {
		g := classGame(t, c.ID, 4)
		for i := range 6 {
			want := g.AttrGain(i)
			h := g.S.Hero // Kopie
			h.AttrPts = 1
			h.SpendAttr(i)
			for _, x := range want {
				if x.Key == "hp" && x.After != float64(h.MaxHP()) || x.Key == "ac" && x.After != float64(h.AC()) || x.Key == "mp" && x.After != float64(h.MaxMP()) {
					t.Errorf("%s, Attribut %d, %s: %v versprochen", c.ID, i, x.Key, x.After)
				}
			}
		}
	}
}
