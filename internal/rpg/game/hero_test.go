package game

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

var std = [6]int{15, 14, 13, 12, 10, 8}

// TestEveryCombination: jede Kombination aus Volk, Klasse und Hintergrund
// ergibt einen gültigen Helden mit sinnvollen Werten.
func TestEveryCombination(t *testing.T) {
	c := content.Get()
	for _, r := range c.Races {
		for _, cl := range c.Classes {
			for _, b := range c.Backgrounds {
				h, err := NewHero("Test", r.ID, cl.ID, b.ID, std, true)
				if err != nil {
					t.Fatalf("%s/%s/%s: %v", r.ID, cl.ID, b.ID, err)
				}
				if h.MaxHP() < 4 || h.MaxSP() < 1 || h.HP != h.MaxHP() || h.AC() < 8 {
					t.Fatalf("%s/%s/%s: LP %d AU %d RK %d", r.ID, cl.ID, b.ID, h.MaxHP(), h.MaxSP(), h.AC())
				}
				if (cl.Res == "ma") != (h.MaxMP() > 0) {
					t.Fatalf("%s: Mana passt nicht zur Klasse", cl.ID)
				}
			}
		}
	}
}

func TestPointBuy(t *testing.T) {
	if BuyCost(std) != 27 || BuyCost([6]int{8, 8, 8, 8, 8, 8}) != 0 || BuyCost([6]int{16, 8, 8, 8, 8, 8}) != -1 {
		t.Fatal("Punktekosten")
	}
	if _, err := NewHero("X", "elf", "magier", "waise", [6]int{15, 15, 15, 15, 8, 8}, false); err == nil {
		t.Fatal("zu teurer Punktekauf angenommen")
	}
	if _, err := NewHero("X", "elf", "runenschmied", "waise", std, false); err == nil {
		t.Fatal("Hybridklasse ohne Sieg angenommen")
	}
	if _, err := NewHero("  ", "elf", "magier", "waise", std, false); err == nil {
		t.Fatal("leerer Name angenommen")
	}
}

// TestLevelsAndTalents: Stufen bis 60, Punkte, Talente in Reihenfolge.
func TestLevelsAndTalents(t *testing.T) {
	h, _ := NewHero("X", "mensch", "krieger", "deserteur", std, false)
	if h.TalentPts != 2 { // Mensch: einer mehr
		t.Fatalf("Talentpunkte zu Beginn: %d", h.TalentPts)
	}
	first := "waffenmeister.hartschlag"
	if h.CanLearn("waffenmeister.kampfrausch") != TalentNeedsPrev || h.CanLearn("schuetze.ruhige_hand") != TalentForeign {
		t.Fatal("Reihenfolge/fremder Baum")
	}
	if !h.Learn(first) || h.Learn(first) {
		t.Fatal("Lernen")
	}
	if h.CanLearn("waffenmeister.kampfrausch") != TalentNeedsLevel {
		t.Fatal("Stufe 10 nötig")
	}
	hp := h.MaxHP()
	for h.Level < MaxLevel {
		h.GainXP(XPToNext(h.Level))
	}
	if h.MaxHP() <= hp*10 || h.AttrPts != 15 || h.TalentPts != 1+12 {
		t.Fatalf("Stufe 60: LP %d Attr %d Talent %d", h.MaxHP(), h.AttrPts, h.TalentPts)
	}
	n := 0
	for _, tr := range []string{"waffenmeister", "bollwerk"} {
		for _, x := range content.Get().TreeTalents(tr) {
			if h.Learn(x.ID) {
				n++
			}
		}
	}
	if n != 11 || h.TalentPts != 2 {
		t.Fatalf("gelernt %d, übrig %d", n, h.TalentPts)
	}
	if h.GainXP(1000) != 0 {
		t.Fatal("über Stufe 60 hinaus")
	}
}

func TestHeroEffects(t *testing.T) {
	g := newGame(t, s1, world.Small) // Zwerg, Köhlerkind
	if g.StepCost(world.Forest) != world.Cost(world.Plain) {
		t.Fatal("Köhlerkind: Wald kostet extra")
	}
	if g.ClimbBonus() != g.S.Hero.mod("str")+2 {
		t.Fatal("Zwerg: Klettern")
	}
}

// TestHeroSaveLoad: Held übersteht Speichern und Laden, Unsinn wird gekappt.
func TestHeroSaveLoad(t *testing.T) {
	g := newGame(t, s1, world.Small)
	g.S.Hero.Talents = append(g.S.Hero.Talents, "gibt.es.nicht", "gibt.es.nicht")
	g.S.Hero.HP = 9999
	data, _ := json.Marshal(g.S)
	h, err := Load(data, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(h.S.Hero.Talents) != 0 || h.S.Hero.HP != h.S.Hero.MaxHP() {
		t.Fatalf("nicht gekappt: %+v", h.S.Hero)
	}
	// Welt ohne Held (Spielstand aus Meilenstein 2)
	w, _ := New(context.Background(), s1, Normal, world.Small, t0)
	data, _ = w.Marshal()
	k, err := Load(data, false)
	if err != nil || !k.NeedsHero() {
		t.Fatal("Welt ohne Held")
	}
	if k.Key("l") {
		t.Fatal("Schritt ohne Held")
	}
}
