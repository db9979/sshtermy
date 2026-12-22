package game

import (
	"encoding/json"
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// TestKit: Ein neuer Held trägt die Startausrüstung seiner Klasse; ein
// Held aus einem älteren Spielstand bekommt sie beim Laden.
func TestKit(t *testing.T) {
	g := newGame(t, s1, world.Small)
	h := &g.S.Hero
	if !h.Kit || h.Equip[EqWeapon] == nil || h.Equip[EqWeapon].Base != "langschwert" || h.Equip[EqOffhand] == nil || h.Equip[EqBody] == nil {
		t.Fatalf("Ausrüstung: %+v", h.Equip)
	}
	if len(h.Inv) != 1 || h.Inv[0].Base != "heiltrank" || h.Inv[0].Count() != 2 {
		t.Fatalf("Gepäck: %+v", h.Inv)
	}
	if n, die, _ := h.MeleeDice(); n != 1 || die != 8 {
		t.Fatalf("Langschwert: %dW%d", n, die)
	}
	if h.AC() != 10+h.mod("dex")+h.Effect("ac") || h.Effect("ac") < 2 {
		t.Fatalf("Rüstung %d (Effekt %d)", h.AC(), h.Effect("ac"))
	}
	// alter Stand: Held ohne Ausrüstung
	h.Kit, h.Equip, h.Inv = false, [NumEquip]*Item{}, nil
	data, _ := g.Marshal()
	g2, err := Load(data, false)
	if err != nil {
		t.Fatal(err)
	}
	if !g2.S.Hero.Kit || g2.S.Hero.Equip[EqWeapon] == nil {
		t.Fatal("alter Held bekommt keine Startausrüstung")
	}
}

// TestLootDistribution: Seltenheiten werden seltener, Affixe passen zur
// Seltenheit und zur Stufe, unbekannt erst ab episch, gleicher Würfel =
// gleiche Beute.
func TestLootDistribution(t *testing.T) {
	c := content.Get()
	count := make([]int, content.NumRarities)
	r := rand.NewPCG(1, 2)
	for range 20000 {
		it := rollItem(r, 12, 0, content.RarSet)
		if !it.valid() {
			t.Fatalf("ungültig: %+v", it)
		}
		count[it.Rar]++
		if it.Unknown != (it.Rar >= content.RarEpic) {
			t.Fatalf("unbekannt falsch: %+v", it)
		}
		groups := map[string]bool{}
		for _, a := range it.Aff {
			x, _ := c.Affix(a.ID)
			if groups[x.Group] || !x.Fits(it.BaseOf().Slot) {
				t.Fatalf("Affix doppelt oder am falschen Platz: %+v", it)
			}
			groups[x.Group] = true
			tier := x.Tiers[x.TierFor(it.Lvl)]
			if a.V < tier[1] || a.V > tier[2] {
				t.Fatalf("Wert außerhalb der Stufe: %+v", it)
			}
		}
		if it.Uniq == "" && len(it.Aff) > c.Rarity(it.Rar).Affixes {
			t.Fatalf("zu viele Affixe: %+v", it)
		}
		if it.Rar >= content.RarUnique && it.Uniq == "" {
			t.Fatalf("einzigartig ohne Vorlage: %+v", it)
		}
	}
	for i := 1; i <= content.RarLegendary; i++ {
		if count[i] >= count[i-1] || count[i] == 0 {
			t.Fatalf("Verteilung: %v", count)
		}
	}
	if count[content.RarUnique] == 0 || count[content.RarSet] == 0 {
		t.Fatalf("keine Einzigartigen oder Sets: %v", count)
	}
	// Stufe 1: nichts Episches
	for range 2000 {
		if it := rollItem(r, 1, 0, content.RarSet); it.Rar >= content.RarEpic {
			t.Fatalf("Stufe 1 würfelt %d", it.Rar)
		}
	}
	a, b := rand.NewPCG(7, 7), rand.NewPCG(7, 7)
	for range 100 {
		if x, y := rollItem(a, 9, 0, content.RarSet), rollItem(b, 9, 0, content.RarSet); !reflect.DeepEqual(x, y) {
			t.Fatal("gleicher Würfel, andere Beute")
		}
	}
}

func TestEquipRules(t *testing.T) {
	g := newGame(t, s1, world.Small)
	h := &g.S.Hero
	h.addItem(newItem("zweihaender", 0, 5))
	if !g.Equip(len(h.Inv) - 1) {
		t.Fatal("Zweihänder nicht angelegt")
	}
	if h.Equip[EqWeapon].Base != "zweihaender" || h.Equip[EqOffhand] != nil {
		t.Fatalf("Schild bleibt beim Zweihänder: %+v", h.Equip[EqOffhand])
	}
	if !hasBase(h.Inv, "langschwert") || !hasBase(h.Inv, "holzschild") {
		t.Fatalf("Alte Ausrüstung nicht im Gepäck: %+v", h.Inv)
	}
	// Schild anlegen nimmt den Zweihänder ab
	if !g.Equip(indexOf(h.Inv, "holzschild")) || h.Equip[EqWeapon] != nil || h.Equip[EqOffhand].Base != "holzschild" {
		t.Fatal("Schild und Zweihänder zugleich")
	}
	// Ringe: zwei Plätze
	for range 3 {
		h.addItem(newItem("ring", 0, 1))
		g.Equip(len(h.Inv) - 1)
	}
	if h.Equip[EqRing1] == nil || h.Equip[EqRing2] == nil {
		t.Fatal("zweiter Ring nicht angelegt")
	}
	if !g.Unequip(EqRing2) || h.Equip[EqRing2] != nil {
		t.Fatal("Ablegen")
	}
	// Im Kampf wird nichts umgezogen
	arenaWith(t, g, "ratte", 5, 4)
	if g.Equip(indexOf(h.Inv, "langschwert")) {
		t.Fatal("Ausrüsten im Kampf")
	}
}

func hasBase(xs []Item, base string) bool { return indexOf(xs, base) >= 0 }

func indexOf(xs []Item, base string) int {
	for i, x := range xs {
		if x.Base == base {
			return i
		}
	}
	return -1
}

// TestGearEffects: Affixe, Zerbrochenes, Unbekanntes und Set-Boni.
func TestGearEffects(t *testing.T) {
	g := newGame(t, s1, world.Small)
	h := &g.S.Hero
	str := h.Attr(0)
	ring := newItem("ring", content.RarUncommon, 10)
	ring.Aff = []Aff{{ID: "baer", V: 2}}
	h.Equip[EqRing1] = &ring
	if h.Attr(0) != str+2 {
		t.Fatalf("Stärke %d, erwartet %d", h.Attr(0), str+2)
	}
	ring.Unknown = true
	if h.Attr(0) != str {
		t.Fatal("unbekanntes Affix wirkt schon")
	}
	ring.Unknown = false
	ring.MaxDur, ring.Dur = 10, 0
	if h.Attr(0) != str {
		t.Fatal("zerbrochener Ring wirkt")
	}
	// Set: zwei Teile geben den Bonus ab 2
	hp := h.MaxHP()
	helm, shield := newItem("eisenhelm", content.RarSet, 5), newItem("rundschild", content.RarSet, 5)
	helm.Uniq, shield.Uniq = "ww_helm", "ww_schild"
	h.Equip[EqHead] = &helm
	one := h.MaxHP()
	h.Equip[EqOffhand] = &shield
	if h.SetCount("wegwaechter") != 2 || h.MaxHP() < one+8 || one <= hp {
		t.Fatalf("Set-Bonus fehlt: %d → %d → %d", hp, one, h.MaxHP())
	}
}

// TestDurability: Waffen nutzen sich ab und zerbrechen; der Händler repariert.
func TestDurability(t *testing.T) {
	g := newGame(t, s1, world.Small)
	w := g.S.Hero.Equip[EqWeapon]
	w.Dur = 1
	for range 200 {
		g.wear(EqWeapon, 2)
	}
	if !w.Broken() {
		t.Fatal("nicht zerbrochen")
	}
	if _, ok := g.S.Hero.Weapon(); ok {
		t.Fatal("zerbrochene Waffe zählt")
	}
	if g.S.Log[len(g.S.Log)-1].Kind != EvBroken {
		t.Fatal("kein Eintrag")
	}
}

// TestShop: Händler im Dorf: Ware fest je Woche, kaufen, verkaufen,
// feilschen einmal am Tag, reparieren, erkennen.
func TestShop(t *testing.T) {
	g := newGame(t, s1, world.Small)
	h := &g.S.Hero
	if g.Key("e"); g.S.UI.Screen == ScrShop && g.ShopHere() < 0 {
		t.Fatal("Händler ohne Siedlung")
	}
	vi := -1
	for i, pl := range g.W.Places {
		if pl.Kind == world.Village || pl.Kind == world.Town {
			vi = i
			break
		}
	}
	g.S.Pos = Point{X: g.W.Places[vi].X, Y: g.W.Places[vi].Y}
	g.S.UI.Screen = ""
	g.Key("e")
	if g.S.UI.Screen != ScrShop || g.S.Shop == nil || len(g.S.Shop.Stock) < 6 {
		t.Fatalf("Händler: %+v", g.S.Shop)
	}
	stock := append([]Item(nil), g.S.Shop.Stock...)
	if again := g.stock(vi, g.S.Shop.Week); !reflect.DeepEqual(again, stock) {
		t.Fatal("Ware nicht fest")
	}
	for _, it := range stock {
		if it.Unknown || it.Rar > content.RarRare {
			t.Fatalf("Händler verkauft Unbekanntes: %+v", it)
		}
	}
	h.Salt = 10000
	inv := len(h.Inv)
	p := g.BuyPrice(stock[0])
	g.Key("enter")
	if h.Salt != 10000-p || len(h.Inv) != inv+1 || len(g.S.Shop.Stock) != len(stock)-1 {
		t.Fatalf("Kauf: Salz %d, Gepäck %d", h.Salt, len(h.Inv))
	}
	// Verkaufen: zahlt weniger, als es kostet
	g.Key("tab")
	g.S.UI.Sel = len(h.Inv) - 1
	salt := h.Salt
	sp := g.SellPrice(h.Inv[len(h.Inv)-1])
	g.Key("enter")
	if h.Salt != salt+sp || sp >= p || len(h.Inv) != inv {
		t.Fatalf("Verkauf: %d (Preis %d, gekauft %d)", h.Salt-salt, sp, p)
	}
	// Feilschen: einmal am Tag
	g.Key("f")
	if g.S.Shop.Deal == 0 || g.HaggleChance() != -1 {
		t.Fatal("Feilschen wirkt nicht")
	}
	g.Key("f")
	if g.S.Log[len(g.S.Log)-1].Arg != "again" {
		t.Fatal("zweimal feilschen")
	}
	// Reparieren
	h.Equip[EqWeapon].Dur = 1
	if c := g.RepairCost(); c <= 0 {
		t.Fatal("Reparatur kostenlos")
	}
	g.Key("r")
	if h.Equip[EqWeapon].Dur != h.Equip[EqWeapon].MaxDur {
		t.Fatal("nicht repariert")
	}
	// Erkennen
	x := rollItem(rand.NewPCG(3, 3), 20, content.RarEpic, content.RarEpic)
	h.addItem(x)
	g.Key("E")
	if g.Unknowns() != 0 {
		t.Fatal("nicht erkannt")
	}
	g.Key("esc")
	if g.S.UI.Screen != "" {
		t.Fatal("Händler bleibt offen")
	}
}

// TestGraveItems: Im Modus Normal bleibt die Ausrüstung im Grab; wer es
// findet, holt sie heraus, etwas angerostet.
func TestGraveItems(t *testing.T) {
	g := newGame(t, s1, world.Small)
	n := len(g.S.Hero.Inv)
	for _, it := range g.S.Hero.Equip {
		if it != nil {
			n++
		}
	}
	fallToDeath(t, g)
	if g.S.Death.LostItems != n || g.S.Hero.Equip[EqWeapon] != nil || len(g.S.Hero.Inv) != 0 {
		t.Fatalf("Ausrüstung nicht im Grab: %d von %d", g.S.Death.LostItems, n)
	}
	g.Key("enter")
	gr := g.S.World.Graves[0]
	if len(gr.Items) != n {
		t.Fatalf("Grab: %+v", gr.Items)
	}
	g.pass(3 * 24 * 60)
	g.S.Pos = Point{X: gr.X, Y: gr.Y}
	g.takeGrave()
	if len(g.S.Hero.Inv) != n || len(g.S.World.Graves[0].Items) != 0 {
		t.Fatalf("nicht geborgen: %d", len(g.S.Hero.Inv))
	}
	sword := g.S.Hero.Inv[indexOf(g.S.Hero.Inv, "langschwert")]
	if sword.Dur >= sword.MaxDur || sword.Dur < 1 {
		t.Fatalf("kein Rost: %d/%d", sword.Dur, sword.MaxDur)
	}
}

// TestPotionInBattle: Trank im Kampf heilt und kostet den Zug.
func TestPotionInBattle(t *testing.T) {
	g := newGame(t, s1, world.Small)
	h := &g.S.Hero
	b := arenaWith(t, g, "ratte", 10, 4)
	h.HP = 1
	turn := g.S.Turn
	g.Key("i")
	if g.S.UI.Screen != ScrInv || len(g.InvRows()) != 1 {
		t.Fatalf("Inventar im Kampf: %v", g.InvRows())
	}
	g.Key("enter")
	if h.HP <= 1 || g.S.Turn == turn || g.S.UI.Screen != "" || h.Inv[0].Count() != 1 {
		t.Fatalf("Trank: LP %d, Zug %d", h.HP, g.S.Turn)
	}
	_ = b
}

// TestThrowFire: Feuerflasche trifft das Ziel und entzündet Gras.
func TestThrowFire(t *testing.T) {
	g := newGame(t, s1, world.Small)
	h := &g.S.Hero
	b := arenaWith(t, g, "ratte", 4, 4)
	for i := range b.Cells {
		b.Cells[i] = TGrass
	}
	h.addItem(newItem("feuerflasche", 0, 3))
	g.Use(indexOf(h.Inv, "feuerflasche"))
	if b.At(4, 4) != TFire && g.S.Battle != nil {
		t.Fatal("kein Feuer")
	}
	if hasBase(h.Inv, "feuerflasche") {
		t.Fatal("Flasche nicht verbraucht")
	}
}

// TestItemsSaveLoad: Ausrüstung, Gepäck und Grab überstehen Speichern und Laden.
func TestItemsSaveLoad(t *testing.T) {
	g := newGame(t, s1, world.Small)
	h := &g.S.Hero
	h.addItem(rollItem(rand.NewPCG(5, 5), 12, content.RarLegendary, content.RarLegendary))
	data, err := g.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	g2, err := Load(data, false)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g2.S.Hero.Equip, h.Equip) || !reflect.DeepEqual(g2.S.Hero.Inv, h.Inv) {
		t.Fatal("Gegenstände verändert")
	}
	// Unbekannte Kennungen fallen beim Laden weg, statt den Stand zu brechen
	var raw map[string]any
	_ = json.Unmarshal(data, &raw)
	hero := raw["hero"].(map[string]any)
	hero["inv"] = []any{map[string]any{"b": "gibtsnicht"}, map[string]any{"b": "heiltrank", "n": 99}}
	data, _ = json.Marshal(raw)
	g3, err := Load(data, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(g3.S.Hero.Inv) != 1 || g3.S.Hero.Inv[0].Count() != maxStack {
		t.Fatalf("bereinigt: %+v", g3.S.Hero.Inv)
	}
}

// TestCompare: Vergleich zeigt bessere Rüstung als Gewinn, ändert nichts.
func TestCompare(t *testing.T) {
	g := newGame(t, s1, world.Small)
	h := &g.S.Hero
	h.addItem(newItem("plattenruestung", 0, 12))
	before := *h.Equip[EqBody]
	st := g.Compare(len(h.Inv) - 1)
	found := false
	for _, s := range st {
		if s.Key == "ac" {
			found = s.After > s.Before
		}
	}
	if !found || h.Equip[EqBody].Base != before.Base {
		t.Fatalf("Vergleich: %+v", st)
	}
}

// TestChestInRuin: Ruinen und Türme haben beim ersten Besuch eine Truhe.
func TestChestInRuin(t *testing.T) {
	g := newGame(t, s1, world.Medium)
	for i, pl := range g.W.Places {
		if pl.Kind != world.Ruin && pl.Kind != world.Tower {
			continue
		}
		inv := len(g.S.Hero.Inv)
		g.chest(g.W.Places[i])
		if len(g.S.Hero.Inv) <= inv {
			t.Fatal("Truhe leer")
		}
		return
	}
	t.Skip("keine Ruine in dieser Welt")
}

// TestInvLimit: das Gepäck wächst nie über seine Plätze hinaus.
func TestInvLimit(t *testing.T) {
	g := newGame(t, s1, world.Small)
	h := &g.S.Hero
	h.Spent[0] = 15 // Traglast soll hier nicht bremsen
	h.Inv = nil
	for range MaxInv {
		h.Inv = append(h.Inv, Item{Base: "zauberrolle", Spell: "a", N: 1})
	}
	if h.addItem(Item{Base: "zauberrolle", Spell: "b", N: 1}) || len(h.Inv) != MaxInv {
		t.Errorf("andere Rolle passt in volles Gepäck: %d Plätze", len(h.Inv))
	}
	if !h.addItem(Item{Base: "zauberrolle", Spell: "a", N: 1}) || len(h.Inv) != MaxInv {
		t.Error("gleiche Rolle stapelt nicht")
	}
	w, o := newItem("langschwert", 0, 1), newItem("rundschild", 0, 1)
	h.Equip[EqWeapon], h.Equip[EqOffhand] = &w, &o
	h.Inv[0] = newItem("zweihaender", 0, 1)
	g.Equip(0)
	if len(h.Inv) > MaxInv || h.Equip[EqOffhand] == nil {
		t.Errorf("Wechsel auf zweihändig: %d Plätze", len(h.Inv))
	}
}
