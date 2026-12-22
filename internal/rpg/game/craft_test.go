package game

import (
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

func lastKind(g *Game) (string, string) {
	e := g.S.Log[len(g.S.Log)-1]
	return e.Kind, e.Arg
}

// TestSalvage: Zerlegen gibt Werkstoffe nach Art, Stufe und Seltenheit,
// Steine kommen heil zurück, und manchmal lernt man ein Rezept.
func TestSalvage(t *testing.T) {
	g := classGame(t, "krieger", 12)
	h := &g.S.Hero
	h.Inv = nil
	it := newItem("langschwert", content.RarEpic, 12)
	it.Sock, it.Gems = 1, []string{"rubin_2"}
	h.Inv = append(h.Inv, it)
	g.S.UI.Screen, g.S.UI.Filter, g.S.UI.Sel = ScrInv, 0, 0
	for _, r := range g.InvRows() {
		if r.Idx == 0 {
			break
		}
		g.S.UI.Sel++
	}
	g.Key("x")
	if len(h.Inv) != 1 || g.S.UI.Confirm != "salvage" {
		t.Fatal("x zerlegt ohne Rückfrage")
	}
	g.Key("x")
	if len(h.Inv) != 0 {
		t.Fatal("nicht zerlegt")
	}
	if h.Mats["eisen"] < 2 || h.Mats["runenstaub"] != 1 || h.Mats["essenz"] != 1 || h.Mats["sternmetall"] != 1 || h.Mats["rubin_2"] != 1 {
		t.Fatalf("Ausbeute %v", h.Mats)
	}
	if h.Stats.Salvaged != 1 {
		t.Fatal("nicht gezählt")
	}
	learned := false
	for range 12 {
		h.addItem(newItem("heiltrank", 0, 1))
		g.Salvage(len(h.Inv) - 1)
		g.S.Turn++
		learned = learned || g.KnowsRecipe("grosser_heiltrank") || g.KnowsRecipe("manatrank")
	}
	if !learned || h.Mats["kraut"] < 12 {
		t.Fatalf("Tränke zerlegen: gelernt %v, Kraut %d", h.Recipes, h.Mats["kraut"])
	}
}

// TestCraftRecipes: Werkbank stellt her, verbraucht genau die Zutaten,
// Ausrüstung nur am Amboss, Steine veredeln.
func TestCraftRecipes(t *testing.T) {
	g := classGame(t, "krieger", 8)
	h := &g.S.Hero
	h.Inv = nil
	h.Mats = map[string]int{"kraut": 5, "rubin_1": 7, "eisen": 10, "holz": 2}
	if g.Craft("heiltrank"); h.Mats["kraut"] != 5 {
		t.Fatal("Trank ohne Kessel")
	}
	atStation(t, g, StKettle)
	for range 2 {
		if !g.Craft("heiltrank") {
			t.Fatal("Craft")
		}
	}
	if len(h.Inv) != 1 || h.Inv[0].Base != "heiltrank" || h.Inv[0].Count() != 2 || h.Mats["kraut"] != 1 {
		t.Fatalf("Heiltrank: %+v %v", h.Inv, h.Mats)
	}
	if g.Craft("heiltrank"); h.Mats["kraut"] != 1 {
		t.Fatal("ohne Zutaten hergestellt")
	}
	if k, a := lastKind(g); k != EvCraftNo || a != "mats" {
		t.Fatalf("Meldung %s %s", k, a)
	}
	if g.Craft("rubin_2"); h.Mats["rubin_1"] != 4 || h.Mats["rubin_2"] != 1 {
		t.Fatalf("Veredeln: %v", h.Mats)
	}
	if g.Craft("manatrank"); h.Mats["kraut"] != 1 {
		t.Fatal("unbekanntes Rezept")
	}
	h.Salt = 500
	g.LearnRecipe("klinge")
	g.S.Town = nil
	if g.Craft("klinge"); h.Mats["eisen"] != 10 {
		t.Fatal("Klinge ohne Amboss")
	}
	if k, a := lastKind(g); k != EvCraftNo || a != "forge" {
		t.Fatalf("Meldung %s %s", k, a)
	}
	atStation(t, g, StAnvil)
	g.Craft("klinge")
	if h.Mats["eisen"] != 6 || h.Mats["holz"] != 1 || h.Salt != 460 || len(h.Inv) != 2 {
		t.Fatalf("Klinge: %v Salz %d, %d Dinge", h.Mats, h.Salt, len(h.Inv))
	}
	w := h.Inv[1]
	if w.BaseOf().Kind != "melee" || w.Rar < content.RarUncommon || w.Rar > content.RarRare || w.Sock != 1 || w.Unknown || w.Lvl != 8 || len(w.Aff) == 0 {
		t.Fatalf("Klinge: %+v", w)
	}
}

// TestSockets: Stein einsetzen wirkt je Platzgruppe, Schmied bohrt bis zur
// Grenze, löst Steine heil, schmiedet um und wertet auf.
func TestSockets(t *testing.T) {
	g := classGame(t, "krieger", 10)
	h := &g.S.Hero
	h.Salt = 2000
	h.Mats = map[string]int{"rubin_2": 2, "saphir_3": 1, "eisen": 20, "runenstaub": 20, "essenz": 20, "sternmetall": 5}
	w := h.Equip[EqWeapon]
	if w == nil {
		t.Fatal("keine Waffe")
	}
	dmg := h.Effect("dmg")
	g.SetGem(w, "rubin_2")
	if k, a := lastKind(g); k != EvCraftNo || a != "sockets" {
		t.Fatalf("Stein ohne Sockel: %s %s", k, a)
	}
	if g.Drill(w); w.Sock != 0 {
		t.Fatal("gebohrt ohne Amboss")
	}
	atStation(t, g, StAnvil)
	mx := MaxSockets(w.BaseOf())
	for range mx + 1 {
		g.Drill(w)
	}
	if w.Sock != mx || h.Salt != 2000-30*mx {
		t.Fatalf("Sockel %d/%d, Salz %d", w.Sock, mx, h.Salt)
	}
	g.SetGem(w, "rubin_2")
	if h.Effect("dmg") != dmg+2 || h.Mats["rubin_2"] != 1 {
		t.Fatalf("Rubin in der Waffe: %d → %d", dmg, h.Effect("dmg"))
	}
	if k, _ := GemEffect("rubin_2", content.SlotBody); k != "hp" {
		t.Fatal("Rubin in der Rüstung")
	}
	if k, v := GemEffect("saphir_3", content.SlotRing); k != "int" || v != 3 {
		t.Fatal("Saphir im Ring")
	}
	g.Unsocket(w)
	if len(w.Gems) != 0 || h.Mats["rubin_2"] != 2 || h.Effect("dmg") != dmg {
		t.Fatalf("Lösen: %v", h.Mats)
	}
	ring := newItem("ring", content.RarCommon, 10)
	ring.Gems = []string{"rubin_1"}
	if ring.valid(); len(ring.Gems) != 0 {
		t.Fatal("Stein ohne Sockel geladen")
	}
	ring.Sock = 9
	if ring.valid(); ring.Sock != 1 {
		t.Fatal("zu viele Sockel")
	}
	h.Inv = append(h.Inv[:0], ring)
	g.Upgrade(&h.Inv[0])
	if r := h.Inv[0]; r.Rar != content.RarUncommon || len(r.Aff) != content.Get().Rarity(content.RarUncommon).Affixes {
		t.Fatalf("Aufwerten: %+v", r)
	}
	h.Inv[0].Rar = content.RarEpic
	if g.Upgrade(&h.Inv[0]); h.Inv[0].Rar != content.RarEpic {
		t.Fatal("über episch aufgewertet")
	}
	before := append([]Aff(nil), h.Inv[0].Aff...)
	changed := false
	for range 6 {
		g.S.Turn++
		g.Reforge(&h.Inv[0])
		for i, a := range h.Inv[0].Aff {
			changed = changed || a.V != before[i].V
			if a.ID != before[i].ID {
				t.Fatal("Umschmieden tauscht Affixe")
			}
		}
	}
	if !changed {
		t.Fatal("Umschmieden ändert nichts")
	}
}

// TestGatherAndDrops: Rasten im Grünen bringt Kräuter, Gegner Werkstoffe,
// Herren immer einen Seelensplitter.
func TestGatherAndDrops(t *testing.T) {
	g := classGame(t, "krieger", 3)
	h := &g.S.Hero
	for g.W.At(g.S.Pos.X, g.S.Pos.Y).Biome != world.Forest {
		g.S.Pos.X = (g.S.Pos.X + 1) % g.W.W
		if g.S.Pos.X == 0 {
			g.S.Pos.Y++
		}
	}
	for range 600 {
		g.Key(".")
	}
	if n := h.Mats["kraut"]; n < 60 || n > 140 {
		t.Fatalf("600 Mal gerastet: %d Kräuter", n)
	}
	got := 0
	for i := range 200 {
		g.S.Battle = &Battle{XP: int64(i)}
		g.S.Turn++
		e, _ := content.Get().Enemy("skelett")
		g.matDrop(e)
		got += g.S.Battle.Mats["knochen"]
	}
	if got < 100 || got > 300 {
		t.Fatalf("200 Skelette: %d Knochen", got)
	}
	boss, _ := content.Get().Enemy("rattenkoenig")
	g.S.Battle = &Battle{}
	g.matDrop(boss)
	if g.S.Battle.Mats["seelensplitter"] != 1 || len(g.S.Battle.Mats) != 2 {
		t.Fatalf("Herr: %v", g.S.Battle.Mats)
	}
	g.S.Battle = nil
}

// TestCraftSaveRoundTrip: Beutel, Rezepte, Sockel überstehen Speichern
// und Laden; Unsinn fällt weg.
func TestCraftSaveRoundTrip(t *testing.T) {
	g := classGame(t, "krieger", 3)
	h := &g.S.Hero
	h.Mats = map[string]int{"eisen": 3, "quatsch": 2, "rubin_9": 1, "topas_1": 400}
	h.Recipes = []string{"manatrank", "manatrank", "heiltrank", "gibtsnicht"}
	h.Equip[EqWeapon].Sock = 1
	h.Equip[EqWeapon].Gems = []string{"smaragd_1"}
	data, err := g.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	g2, err := Load(data, false)
	if err != nil {
		t.Fatal(err)
	}
	h2 := &g2.S.Hero
	if len(h2.Mats) != 2 || h2.Mats["topas_1"] != maxMat || len(h2.Recipes) != 1 || h2.Equip[EqWeapon].Gems[0] != "smaragd_1" {
		t.Fatalf("geladen: %v %v %+v", h2.Mats, h2.Recipes, h2.Equip[EqWeapon])
	}
}

// TestCraftBalance: Steine bleiben unter den besten Affixen, Handwerk ist
// nie besser als seltene Beute, und Werkstoffe reichen für Tränke.
func TestCraftBalance(t *testing.T) {
	c := content.Get()
	best := map[string]int{}
	for _, a := range c.Items.Affixes {
		best[a.Key] = max(best[a.Key], a.Tiers[len(a.Tiers)-1][2])
	}
	for _, gm := range c.Craft.Gems {
		for grp, e := range gm.Effects {
			if b, ok := best[e.Key]; ok && e.V[2] > b {
				t.Errorf("%s in %s: %d über bestem Affix %d", gm.ID, grp, e.V[2], b)
			}
		}
	}
	// Ausrüstung vom Amboss: nie episch, im Schnitt nicht mehr Affixe als Beute
	g := classGame(t, "krieger", 10)
	h := &g.S.Hero
	atStation(t, g, StAnvil)
	for _, id := range []string{"klinge", "ruestung", "schmuck"} {
		g.LearnRecipe(id)
	}
	affs, n := 0, 0
	for i := range 90 {
		h.Inv, h.Salt = nil, 10000
		h.Mats = map[string]int{"eisen": 50, "holz": 50, "leder": 50, "salzkristall": 50, "runenstaub": 50}
		g.S.Turn++
		g.Craft([]string{"klinge", "ruestung", "schmuck"}[i%3])
		if len(h.Inv) != 1 || h.Inv[0].Rar > content.RarRare {
			t.Fatalf("Amboss: %+v", h.Inv)
		}
		affs += len(h.Inv[0].Aff)
		n++
	}
	if avg := float64(affs) / float64(n); avg > 2.0 {
		t.Errorf("Amboss im Schnitt %.2f Affixe", avg)
	}
	// Ein Heiltrank kostet zwei Kräuter: etwa zwölf Mal Rasten im Grünen.
	r, _ := c.Recipe("heiltrank")
	if r.In["kraut"]*gatherOdds < 8 || r.In["kraut"]*gatherOdds > 18 {
		t.Errorf("Heiltrank: %d Kräuter", r.In["kraut"])
	}
}
