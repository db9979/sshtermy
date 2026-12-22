package content

import (
	"strings"
	"testing"
)

func both(t *testing.T, where string, x Text) {
	t.Helper()
	if strings.TrimSpace(x.De) == "" || strings.TrimSpace(x.En) == "" {
		t.Errorf("%s: Text fehlt in einer Sprache: %+v", where, x)
	}
}

// TestContentComplete: jede Kennung einmalig, jeder Text zweisprachig,
// Bezüge stimmen, Umfang wie im Konzept.
func TestContentComplete(t *testing.T) {
	s := Get()
	if len(s.Races) != 12 {
		t.Errorf("%d Völker, Konzept: 12", len(s.Races))
	}
	normal, hybrid := 0, 0
	for _, c := range s.Classes {
		if c.Hybrid {
			hybrid++
		} else {
			normal++
		}
	}
	if normal != 12 || hybrid != 2 {
		t.Errorf("Klassen %d + %d Hybride, Konzept: 12 + 2", normal, hybrid)
	}
	ids := map[string]bool{}
	uniq := func(kind, id string) {
		if id == "" || ids[kind+id] || strings.ToLower(id) != id || strings.ContainsAny(id, "äöüß ") {
			t.Errorf("%s: Kennung %q leer, doppelt oder nicht klein/ASCII", kind, id)
		}
		ids[kind+id] = true
	}
	attr := map[string]bool{}
	for _, a := range Attrs {
		attr[a] = true
	}
	for _, r := range s.Races {
		uniq("race", r.ID)
		both(t, r.ID, r.Name)
		both(t, r.ID, r.Desc)
		both(t, r.ID, r.Trait)
		for a := range r.Attrs {
			if !attr[a] {
				t.Errorf("%s: unbekanntes Attribut %s", r.ID, a)
			}
		}
	}
	for _, b := range s.Backgrounds {
		uniq("bg", b.ID)
		both(t, b.ID, b.Name)
		both(t, b.ID, b.Desc)
		both(t, b.ID, b.Consequence)
	}
	for _, c := range s.Classes {
		uniq("class", c.ID)
		both(t, c.ID, c.Name)
		both(t, c.ID, c.Desc)
		if c.HD < 6 || c.HD > 12 || (c.Res != "ma" && c.Res != "au") || len(c.Trees) != 2 || len(c.Primary) == 0 {
			t.Errorf("Klasse %s unvollständig", c.ID)
		}
		for _, tr := range c.Trees {
			if x, ok := s.Tree(tr); !ok || x.Class != c.ID {
				t.Errorf("Klasse %s: Baum %s fehlt", c.ID, tr)
			}
			tt := s.TreeTalents(tr)
			if len(tt) != 6 {
				t.Errorf("Baum %s: %d Talente", tr, len(tt))
			}
			for i, x := range tt {
				if x.Tier != i {
					t.Errorf("Baum %s: Stufe %d an Stelle %d", tr, x.Tier, i)
				}
			}
		}
	}
	for _, x := range s.Talents {
		uniq("talent", x.ID)
		both(t, x.ID, x.Name)
		both(t, x.ID, x.Desc)
		if len(x.Effects) == 0 && x.Spell == "" {
			t.Errorf("Talent %s ohne Wirkung", x.ID)
		}
	}
}

// TestEnemies: Gegner vollständig, jedes begehbare Gelände hat welche.
func TestEnemies(t *testing.T) {
	c := Get()
	if len(c.Enemies) < 12 {
		t.Fatalf("%d Gegner", len(c.Enemies))
	}
	ids := map[string]bool{}
	biomes := map[string]bool{}
	for _, e := range c.Enemies {
		if ids[e.ID] || e.Name.De == "" || e.Name.En == "" || len([]rune(e.Glyph)) != 1 || e.HP <= 0 || e.Dmg.Die <= 0 || e.Dmg.N <= 0 || e.Speed <= 0 || e.Range <= 0 || e.Level <= 0 {
			t.Errorf("Gegner %q unvollständig", e.ID)
		}
		ids[e.ID] = true
		for _, b := range e.Biomes {
			biomes[b] = true
		}
		if tg := e.Telegraph; tg != nil && (tg.Name.De == "" || tg.Name.En == "" || tg.Len <= 0) {
			t.Errorf("Ansage von %q unvollständig", e.ID)
		}
	}
	for _, b := range []string{"sand", "wiese", "heide", "wald", "moor", "huegel", "fels", "schnee"} {
		if !biomes[b] {
			t.Errorf("keine Gegner in %s", b)
		}
	}
	for _, cl := range c.Classes {
		a := cl.Attack
		if a.Melee.Die <= 0 || a.Ranged.Die <= 0 || a.Ranged.Range <= 0 {
			t.Errorf("Klasse %s ohne Angriff", cl.ID)
		}
	}
}

// TestItems: Beute vollständig: Kennungen einmalig, Texte zweisprachig,
// Bezüge (Einzigartige → Grundgegenstand, Set-Teile → Set, Startausrüstung)
// stimmen, sieben Raritäten, Affixe aus 14 Gruppen.
func TestItems(t *testing.T) {
	c := Get()
	it := c.Items
	if len(it.Rarities) != NumRarities {
		t.Fatalf("%d Raritäten, Konzept: %d", len(it.Rarities), NumRarities)
	}
	ids := map[string]bool{}
	slots := map[string]bool{SlotWeapon: true, SlotOffhand: true, SlotHead: true, SlotBody: true, SlotHands: true, SlotFeet: true, SlotNeck: true, SlotRing: true, SlotUse: true}
	for _, b := range it.Bases {
		both(t, "Gegenstand "+b.ID, b.Name)
		if ids[b.ID] || !slots[b.Slot] || b.Level < 1 || b.Value <= 0 || b.Weight <= 0 || !strings.Contains("mfnp", b.G) || b.G == "" {
			t.Errorf("Gegenstand %q unvollständig", b.ID)
		}
		ids[b.ID] = true
		if b.Slot == SlotWeapon && (b.Die <= 0 || b.N <= 0 || b.Attr == "") {
			t.Errorf("Waffe %q ohne Schaden", b.ID)
		}
		if b.Kind == "bow" && b.Range <= 0 {
			t.Errorf("Fernwaffe %q ohne Reichweite", b.ID)
		}
		if b.IsUse() != (b.Use != nil) {
			t.Errorf("Verbrauchsgut %q ohne Wirkung (oder umgekehrt)", b.ID)
		}
	}
	groups := map[string]bool{}
	for _, a := range it.Affixes {
		both(t, "Affix "+a.ID, a.Name)
		if ids[a.ID] || a.Key == "" || len(a.Slots) == 0 || len(a.Tiers) == 0 || a.TierFor(60) < 0 {
			t.Errorf("Affix %q unvollständig", a.ID)
		}
		ids[a.ID] = true
		groups[a.Group] = true
		for _, s := range a.Slots {
			if !slots[s] || s == SlotUse {
				t.Errorf("Affix %q: Platz %q", a.ID, s)
			}
		}
	}
	if len(groups) != 14 {
		t.Errorf("%d Affix-Gruppen, Konzept: 14", len(groups))
	}
	for _, u := range it.Uniques {
		both(t, "Einzigartig "+u.ID, u.Name)
		b, ok := c.Base(u.Base)
		if ids[u.ID] || !ok || b.IsUse() || len(u.Effects) == 0 {
			t.Errorf("Einzigartig %q unvollständig", u.ID)
		}
		ids[u.ID] = true
		if u.Mythic {
			if x, ok := it.Powers[u.Power]; !ok || x.De == "" || x.En == "" {
				t.Errorf("%q: Kraft %q fehlt", u.ID, u.Power)
			}
			if _, ok := c.Sprite("u/" + u.ID); !ok {
				t.Errorf("%q ohne eigenes Bild", u.ID)
			}
		}
		if u.Set != "" {
			if _, ok := c.ItemSet(u.Set); !ok {
				t.Errorf("%q: Set %q fehlt", u.ID, u.Set)
			}
		} else {
			both(t, "Beschreibung "+u.ID, u.Desc)
		}
	}
	for _, s := range it.Sets {
		both(t, "Set "+s.ID, s.Name)
		if n := len(c.SetPieces(s.ID)); n < 2 || len(s.Bonus) == 0 {
			t.Errorf("Set %q: %d Teile", s.ID, n)
		}
	}
	for _, cl := range c.Classes {
		if len(cl.Kit) == 0 {
			t.Errorf("Klasse %s ohne Startausrüstung", cl.ID)
		}
		for _, k := range cl.Kit {
			if _, ok := c.Base(k); !ok {
				t.Errorf("Klasse %s: %q fehlt", cl.ID, k)
			}
		}
	}
}

func TestAdjective(t *testing.T) {
	a := Affix{Name: Text{De: "flammend", En: "Flaming"}}
	for g, want := range map[string]string{"m": "Flammender", "f": "Flammende", "n": "Flammendes", "p": "Flammende"} {
		if got := a.Adjective(g); got != want {
			t.Errorf("%s: %q, erwartet %q", g, got, want)
		}
	}
}

// TestFactionsAndQuests: jede Fraktion und jeder Auftrag vollständig,
// jeder Gegner gehört zu einer Fraktion, Bezüge stimmen.
func TestFactionsAndQuests(t *testing.T) {
	c := Get()
	q := c.Quests
	ids := map[string]bool{}
	settled := 0
	for _, f := range q.Factions {
		both(t, "Fraktion "+f.ID, f.Name)
		both(t, "Fraktion "+f.ID, f.Desc)
		if ids[f.ID] {
			t.Errorf("Fraktion %q doppelt", f.ID)
		}
		ids[f.ID] = true
		if f.Settled {
			settled++
		}
	}
	if len(q.Factions) != 8 || settled < 5 {
		t.Errorf("%d Fraktionen, %d mit Dörfern", len(q.Factions), settled)
	}
	for _, f := range q.Factions {
		for _, o := range append(append([]string{}, f.Allies...), f.Foes...) {
			if !ids[o] || o == f.ID {
				t.Errorf("%s: Bezug %q", f.ID, o)
			}
		}
	}
	for _, e := range c.Enemies {
		if !ids[c.EnemyFaction(e.ID)] {
			t.Errorf("Gegner %s ohne Fraktion", e.ID)
		}
	}
	for _, k := range []string{"bounty", "hunt", "courier", "explore", "offering", "fetch"} {
		tp, ok := q.Templates[k]
		if !ok {
			t.Errorf("Auftragsart %s fehlt", k)
			continue
		}
		both(t, "Auftragsart "+k, tp.Name)
		both(t, "Auftragsart "+k, tp.Text)
	}
	seen := map[string]bool{}
	for _, s := range q.Stories {
		both(t, "Auftrag "+s.ID, s.Name)
		both(t, "Auftrag "+s.ID, s.Intro)
		both(t, "Auftrag "+s.ID, s.Done)
		f, ok := c.Faction(s.Giver)
		if seen[s.ID] || !ok || !f.Settled {
			t.Errorf("Auftrag %s: Geber %q", s.ID, s.Giver)
		}
		seen[s.ID] = true
		if _, ok := q.Templates[s.Tpl]; !ok {
			t.Errorf("Auftrag %s: Art %q", s.ID, s.Tpl)
		}
		switch s.Tpl {
		case "bounty":
			if !ids[s.Faction] || s.N <= 0 {
				t.Errorf("Auftrag %s: Kopfgeld ohne Ziel", s.ID)
			}
		case "hunt":
			if _, ok := c.Enemy(s.Target); !ok || s.N <= 0 {
				t.Errorf("Auftrag %s: Jagd ohne Ziel", s.ID)
			}
		case "offering":
			if s.N <= 0 {
				t.Errorf("Auftrag %s: Opfer ohne Salz", s.ID)
			}
		}
	}
}

// TestSprites: jeder Gegner hat ein Bild, jedes Bild hat 16×12 Pixel und nur
// Farben aus seiner Palette.
func TestSprites(t *testing.T) {
	c := Get()
	for _, e := range c.Enemies {
		if _, ok := c.Sprite(e.ID); !ok {
			t.Errorf("Gegner %s ohne Bild", e.ID)
		}
	}
	need := []string{"x/grab", "x/titel", "x/erbtruhe"}
	for _, k := range c.Classes {
		need = append(need, "k/"+k.ID)
	}
	for _, f := range c.Quests.Factions {
		need = append(need, "f/"+f.ID)
	}
	for _, id := range need {
		if _, ok := c.Sprite(id); !ok {
			t.Errorf("Bild %s fehlt", id)
		}
	}
	for id, sp := range c.Sprites {
		if len(sp.Px) != SpriteH {
			t.Errorf("%s: %d Zeilen", id, len(sp.Px))
		}
		for _, row := range sp.Px {
			if len(row) != SpriteW {
				t.Errorf("%s: Zeile %q", id, row)
			}
			for _, ch := range row {
				if _, ok := sp.Pal[string(ch)]; ch != '.' && !ok {
					t.Errorf("%s: Farbe %q fehlt", id, ch)
				}
			}
		}
		for k, col := range sp.Pal {
			if len(col) != 7 || col[0] != '#' {
				t.Errorf("%s: Farbe %s=%q", id, k, col)
			}
		}
	}
}

// TestEnemyCurve: Gegner der Oberwelt wachsen gleichmäßig mit ihrer Stufe
// (Leben 3–9 je Stufe, Trefferbonus höchstens Stufe+3), und bis Stufe 14
// fehlt nie mehr als eine Stufe, damit es auch später Ebenbürtiges gibt.
func TestEnemyCurve(t *testing.T) {
	lv := map[int]bool{}
	for _, e := range Get().Enemies {
		if e.Boss {
			continue
		}
		lv[e.Level] = true
		if e.HP < 3*e.Level || e.HP > 9*e.Level+6 || e.Hit > e.Level+3 {
			t.Errorf("%s (Stufe %d): Leben %d, Treffer +%d außerhalb der Kurve", e.ID, e.Level, e.HP, e.Hit)
		}
		avg := float64(e.Dmg.N*(e.Dmg.Die+1))/2 + float64(e.Dmg.Bonus)
		if avg > float64(2*e.Level+8) {
			t.Errorf("%s (Stufe %d): Schaden Ø %.1f zu hoch", e.ID, e.Level, avg)
		}
	}
	for l := 1; l < 14; l++ {
		if !lv[l] && !lv[l+1] {
			t.Errorf("keine Gegner der Stufen %d und %d", l, l+1)
		}
	}
}

// TestUniqueBudget: Einzigartige sind stark, aber nicht stärker als ihre
// Stufe erlaubt (Punkte: Attribut/Schaden/Rüstung 1, Leben 1/4, Mana 1/3,
// Reisetempo und Lebensraub 1/5).
func TestUniqueBudget(t *testing.T) {
	w := map[string]float64{"travel": 5, "leech": 5, "hp": 4, "mp": 3}
	for _, u := range Get().Items.Uniques {
		p := 0.0
		for k, v := range u.Effects {
			d := w[k]
			if d == 0 {
				d = 1
			}
			p += float64(v) / d
		}
		budget := 4 + float64(u.Level)/2
		if u.Mythic {
			budget += 3 // dazu kommt die Kraft
		}
		if p > budget {
			t.Errorf("%s (Stufe %d): %.1f Punkte, erlaubt %.1f", u.ID, u.Level, p, budget)
		}
	}
}
