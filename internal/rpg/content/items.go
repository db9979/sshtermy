package content

import (
	"unicode"
	"unicode/utf8"

	"github.com/db9979/sshtermy/internal/i18n"
)

// Beute (Meilenstein 6): Grundgegenstände, Raritäten, Affixe, Einzigartige
// und Sets aus gegenstaende.json. Ein Gegenstand im Spielstand nennt nur
// Kennungen und Zahlen (game.Item); Namen entstehen hier in der Sprache.

// Ausrüstungsplätze eines Grundgegenstands; "use" sind Verbrauchsgüter.
const (
	SlotWeapon  = "weapon"
	SlotOffhand = "offhand"
	SlotHead    = "head"
	SlotBody    = "body"
	SlotHands   = "hands"
	SlotFeet    = "feet"
	SlotNeck    = "neck"
	SlotRing    = "ring"
	SlotUse     = "use"
)

// ItemBase: Grundgegenstand.
type ItemBase struct {
	ID      string         `json:"id"`
	Name    Text           `json:"name"`
	G       string         `json:"g"` // Geschlecht im Deutschen: m, f, n, p (Mehrzahl)
	Slot    string         `json:"slot"`
	Kind    string         `json:"kind"` // melee, staff, bow, shield, focus, armor, jewel, potion, throw, scroll, tool
	Level   int            `json:"level"`
	Weight  int            `json:"weight"` // in 100 g
	Value   int            `json:"value"`  // Salz
	Die     int            `json:"die,omitempty"`
	N       int            `json:"n,omitempty"`
	Attr    string         `json:"attr,omitempty"` // str, dex, finesse (das bessere von beiden)
	Range   int            `json:"range,omitempty"`
	Two     bool           `json:"two,omitempty"` // zweihändig: Nebenhand bleibt leer
	Dur     int            `json:"dur,omitempty"` // Haltbarkeit (0 = hält ewig)
	Effects map[string]int `json:"effects,omitempty"`
	Use     *Use           `json:"use,omitempty"`
}

// Use: Wirkung eines Verbrauchsguts.
type Use struct {
	Kind    string `json:"kind"` // heal, mana, throw, identify, repair
	Die     int    `json:"die,omitempty"`
	N       int    `json:"n,omitempty"`
	Bonus   int    `json:"bonus,omitempty"`
	Element string `json:"element,omitempty"`
	Range   int    `json:"range,omitempty"`
}

// Rarity: Seltenheit. Die Reihenfolge in der Datei ist die Stufe (0 … 6).
type Rarity struct {
	ID      string `json:"id"`
	Name    Text   `json:"name"`
	Glyph   string `json:"glyph"`
	Affixes int    `json:"affixes"`
	Weight  int    `json:"weight"` // Häufigkeit beim Würfeln
	MinLvl  int    `json:"minlvl"` // erst ab dieser Gegenstandsstufe
}

// Stufen der Seltenheit.
const (
	RarCommon = iota
	RarUncommon
	RarRare
	RarEpic
	RarLegendary
	RarUnique
	RarSet
	RarMythic // nie gewürfelt, siehe game/mythic.go
	NumRarities
)

// Affix: Vorsilbe (Pre) oder Nachsatz; je Gruppe höchstens eines.
type Affix struct {
	ID    string   `json:"id"`
	Group string   `json:"group"`
	Pre   bool     `json:"pre"`
	Name  Text     `json:"name"` // Vorsilbe: Stamm des Adjektivs (deutsch ohne Endung)
	Key   string   `json:"key"`  // Wirkung (wie Effects)
	Slots []string `json:"slots"`
	Tiers [][3]int `json:"tiers"` // ab Stufe, kleinster, größter Wert
}

// Unique: einzigartiger Gegenstand oder Set-Teil.
type Unique struct {
	ID      string         `json:"id"`
	Name    Text           `json:"name"`
	Base    string         `json:"base"`
	Level   int            `json:"level"`
	Set     string         `json:"set,omitempty"`
	Mythic  bool           `json:"mythic,omitempty"`
	Power   string         `json:"power,omitempty"` // mythische Kraft (Items.Powers)
	Effects map[string]int `json:"effects"`
	Desc    Text           `json:"desc"`
}

// ItemSet: Set mit Bonus ab 2 bzw. 3 getragenen Teilen.
type ItemSet struct {
	ID    string                    `json:"id"`
	Name  Text                      `json:"name"`
	Bonus map[string]map[string]int `json:"bonus"`
}

// Items: alles zur Beute.
type Items struct {
	Rarities []Rarity        `json:"rarities"`
	Bases    []ItemBase      `json:"items"`
	Affixes  []Affix         `json:"affixes"`
	Uniques  []Unique        `json:"uniques"`
	Sets     []ItemSet       `json:"sets"`
	Powers   map[string]Text `json:"powers"`
}

// Base: Grundgegenstand nach Kennung.
func (s *Set) Base(id string) (ItemBase, bool) {
	for _, b := range s.Items.Bases {
		if b.ID == id {
			return b, true
		}
	}
	return ItemBase{}, false
}

// Affix: nach Kennung.
func (s *Set) Affix(id string) (Affix, bool) {
	for _, a := range s.Items.Affixes {
		if a.ID == id {
			return a, true
		}
	}
	return Affix{}, false
}

// Unique: nach Kennung.
func (s *Set) Unique(id string) (Unique, bool) {
	if IsOwn(id) {
		return ownUnique(id)
	}
	for _, u := range s.Items.Uniques {
		if u.ID == id {
			return u, true
		}
	}
	return Unique{}, false
}

// ItemSet: nach Kennung.
func (s *Set) ItemSet(id string) (ItemSet, bool) {
	for _, x := range s.Items.Sets {
		if x.ID == id {
			return x, true
		}
	}
	return ItemSet{}, false
}

// SetPieces: Teile eines Sets.
func (s *Set) SetPieces(id string) []Unique {
	var out []Unique
	for _, u := range s.Items.Uniques {
		if u.Set == id {
			out = append(out, u)
		}
	}
	return out
}

// Rarity: Stufe r (begrenzt).
func (s *Set) Rarity(r int) Rarity {
	return s.Items.Rarities[min(max(r, 0), len(s.Items.Rarities)-1)]
}

// TierFor: Stufe eines Affixes für die Gegenstandsstufe (−1: zu niedrig).
func (a Affix) TierFor(lvl int) int {
	t := -1
	for i, x := range a.Tiers {
		if x[0] <= lvl {
			t = i
		}
	}
	return t
}

// Fits: passt das Affix auf diesen Platz?
func (a Affix) Fits(slot string) bool {
	for _, s := range a.Slots {
		if s == slot {
			return true
		}
	}
	return false
}

// Adjective: Vorsilbe mit deutscher Endung (stark, Nominativ) passend zum
// Geschlecht des Grundgegenstands: flammender Speer, flammende Axt,
// flammendes Schwert, flammende Stiefel.
func (a Affix) Adjective(g string) string {
	if i18n.English() && a.Name.En != "" {
		return a.Name.En
	}
	end := map[string]string{"m": "er", "f": "e", "n": "es", "p": "e"}[g]
	return capitalize(a.Name.De + end)
}

func capitalize(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}
	return string(unicode.ToUpper(r)) + s[n:]
}

// IsUse: Verbrauchsgut?
func (b ItemBase) IsUse() bool { return b.Slot == SlotUse }
