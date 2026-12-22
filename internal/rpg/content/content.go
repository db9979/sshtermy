// Package content: Inhalte von Deimelis (Völker, Klassen, Hintergründe,
// Talente …) als eingebettetes JSON in Deutsch und Englisch. Spielstände
// speichern nur die festen Kennungen (id), nie Texte: ein Sprachwechsel
// ändert so nichts am Spiel.
package content

import (
	"embed"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/db9979/sshtermy/internal/i18n"
)

//go:embed *.json
var files embed.FS

// Text: ein Text in beiden Sprachen.
type Text struct {
	De string `json:"de"`
	En string `json:"en"`
}

// S: Text in der eingestellten Sprache.
func (t Text) S() string {
	if i18n.English() && t.En != "" {
		return t.En
	}
	return t.De
}

// Attribute in fester Reihenfolge.
var Attrs = []string{"str", "dex", "con", "int", "wis", "cha"}

// Race: Volk.
type Race struct {
	ID      string         `json:"id"`
	Name    Text           `json:"name"`
	Desc    Text           `json:"desc"`
	Attrs   map[string]int `json:"attrs"`
	Effects map[string]int `json:"effects"`
	Trait   Text           `json:"trait"`
}

// Class: Klasse. Hybride schaltet ein Sieg frei.
type Class struct {
	ID      string         `json:"id"`
	Name    Text           `json:"name"`
	Desc    Text           `json:"desc"`
	HD      int            `json:"hd"`  // Trefferwürfel
	Res     string         `json:"res"` // "ma" (Mana) oder "au" (Ausdauer)
	Primary []string       `json:"primary"`
	Hybrid  bool           `json:"hybrid"`
	Trees   []string       `json:"trees"`
	Attack  Attack         `json:"attack"`
	Grow    map[string]int `json:"grow,omitempty"` // Klassengabe: Wirkung → 1, dazu 1 je so viele Stufen
	Kit     []string       `json:"kit"`            // Startausrüstung (Grundgegenstände)
}

// Attack: Grundangriffe einer Klasse, solange es noch keine Waffen gibt.
type Attack struct {
	Melee struct {
		Die  int    `json:"die"`
		Attr string `json:"attr"`
	} `json:"melee"`
	Ranged Ranged `json:"ranged"`
}

// Ranged: Fernangriff (f): Wurf, Bogen oder Zauber.
type Ranged struct {
	Kind    string `json:"kind"` // throw, bow, spell
	Die     int    `json:"die"`
	Attr    string `json:"attr"`
	Range   int    `json:"range"`
	Element string `json:"element,omitempty"` // fire, cold, lightning, radiant, sonic, wild
	Cost    int    `json:"cost,omitempty"`    // Mana
}

// Dice: nW + Bonus.
type Dice struct {
	Die   int `json:"die"`
	N     int `json:"n"`
	Bonus int `json:"bonus"`
}

// Telegraph: großer Angriff mit Ansage eine Runde vorher.
type Telegraph struct {
	Name  Text   `json:"name"`
	Die   int    `json:"die"`
	N     int    `json:"n"`
	Shape string `json:"shape"` // line, cone, ring
	Len   int    `json:"len"`
}

// Enemy: Gegner.
type Enemy struct {
	ID        string     `json:"id"`
	Name      Text       `json:"name"`
	Glyph     string     `json:"glyph"`
	Level     int        `json:"level"`
	HP        int        `json:"hp"`
	AC        int        `json:"ac"`
	Hit       int        `json:"hit"`
	Dmg       Dice       `json:"dmg"`
	Range     int        `json:"range"`
	Speed     int        `json:"speed"`
	Biomes    []string   `json:"biomes"`
	Night     bool       `json:"night,omitempty"` // nur nachts unterwegs
	Behavior  string     `json:"behavior"`        // melee, ranged
	Role      string     `json:"role,omitempty"`  // Rolle im Kampf (game/roles.go)
	Element   string     `json:"element,omitempty"`
	Resist    []string   `json:"resist,omitempty"`
	Vuln      []string   `json:"vuln,omitempty"`
	Swim      bool       `json:"swim,omitempty"`
	Telegraph *Telegraph `json:"telegraph,omitempty"`
	Boss      bool       `json:"boss,omitempty"`   // Herr einer Gruft (Meilenstein 8)
	Home      string     `json:"home,omitempty"`   // ruin oder tower
	Summon    string     `json:"summon,omitempty"` // ruft bei halben Lebenspunkten zwei davon
	Phase     *Phase     `json:"phase,omitempty"`  // Herr: so kämpft er ab halben Lebenspunkten
	Final     bool       `json:"final,omitempty"`  // Endgegner: Sieg beendet den Lauf
	Tale      string     `json:"tale,omitempty"`   // Endgegner dieser Geschichte (leer: das verlorene Salz)
	Lore      Text       `json:"lore,omitempty"`
	XP        int64      `json:"xp"`
	Salt      int        `json:"salt"`
	Inflict   *Inflict   `json:"inflict,omitempty"` // Treffer hängen einen Zustand an
}

// Phase: zweite Hälfte eines Kampfes gegen einen Herrn (game/phase.go).
type Phase struct {
	Kind  string `json:"kind"`
	Shout Text   `json:"shout"` // was er dabei ruft
}

// Inflict: Zustand für so viele Runden.
type Inflict struct {
	Cond  string `json:"cond"`
	Turns int    `json:"turns"`
}

// Background: Hintergrund mit Folge.
type Background struct {
	ID          string         `json:"id"`
	Name        Text           `json:"name"`
	Desc        Text           `json:"desc"`
	Attrs       map[string]int `json:"attrs"`
	Effects     map[string]int `json:"effects"`
	Salt        int            `json:"salt"`
	Consequence Text           `json:"consequence"`
}

// Tree: Talentbaum einer Klasse.
type Tree struct {
	ID    string `json:"id"`
	Class string `json:"class"`
	Name  Text   `json:"name"`
}

// Talent: Stufe tier im Baum (0 … 5), braucht das vorige im selben Baum.
type Talent struct {
	ID      string         `json:"id"`
	Tree    string         `json:"tree"`
	Tier    int            `json:"tier"`
	Name    Text           `json:"name"`
	Desc    Text           `json:"desc"`
	Effects map[string]int `json:"effects,omitempty"`
	Spell   string         `json:"spell,omitempty"` // bringt diesen Kniff (t_…)
}

// Set: alle Inhalte.
type Set struct {
	Races       []Race
	Classes     []Class
	Backgrounds []Background
	Trees       []Tree
	Talents     []Talent
	Enemies     []Enemy
	Items       Items
	Quests      Quests
	Sprites     map[string]Sprite // Pixelbilder (bilder.json)
	Figures     Figures           // Ebenen der Heldenfigur (figuren.json)
	Spells      Spells            // Zauberbuch (zauber.json)
	Saga        Saga              // Hauptgeschichte „Das verlorene Salz“ (geschichte.json)
	Tales       Tales             // wählbare Geschichten (geschichten.json)
	Deeds       []Deed            // Erfolge (erfolge.json)
	Marvels     Marvels           // Schreine und Anführer (schreine.json)
	Panels      map[string]Sprite // Bildtafeln der Geschichten (tafeln.json)
	Parley      Parley            // Gespräche (reden.json)
	Kitchen     Kitchen           // Kochen (kueche.json)
	Pals        []Pal             // Gefährten (gefaehrten.json)
	Mutations   []Mutation        // Mutationen (mutationen.json)
	Craft       Craft             // Handwerk (handwerk.json)
	Fates       []Fate            // Weichen nach Aufträgen (folgen.json)
	Ways        []Way             // Ereignisse unterwegs (unterwegs.json)
	Towns       Towns             // Siedlungen, Leute, Gerüchte (orte.json)

	at index
}

// index: Stelle in der jeweiligen Liste nach Kennung. Im Kampf wird hier
// tausendfach nachgeschlagen.
type index struct{ talents, enemies, bases, uniques, spells map[string]int }

func places[T any](list []T, id func(T) string) map[string]int {
	m := make(map[string]int, len(list))
	for i, x := range list {
		if _, ok := m[id(x)]; !ok {
			m[id(x)] = i
		}
	}
	return m
}

func (s *Set) sortIn() {
	s.at = index{
		talents: places(s.Talents, func(t Talent) string { return t.ID }),
		enemies: places(s.Enemies, func(e Enemy) string { return e.ID }),
		bases:   places(s.Items.Bases, func(b ItemBase) string { return b.ID }),
		uniques: places(s.Items.Uniques, func(u Unique) string { return u.ID }),
		spells:  places(s.Spells.List, func(p Spell) string { return p.ID }),
	}
}

var (
	once sync.Once
	all  *Set
	err  error
)

// Get: Inhalte (einmal geladen, danach geteilt und unveränderlich).
func Get() *Set {
	once.Do(func() { all, err = load() })
	if err != nil {
		panic("rpg/content: " + err.Error()) // eingebettete Daten: Fehler zeigt schon jeder Test
	}
	return all
}

func read(name string, v any) error {
	b, err := files.ReadFile(name)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func load() (*Set, error) {
	s := &Set{}
	var tal struct {
		Trees   []Tree   `json:"trees"`
		Talents []Talent `json:"talents"`
	}
	for _, f := range []struct {
		name string
		v    any
	}{{"voelker.json", &s.Races}, {"klassen.json", &s.Classes}, {"hintergruende.json", &s.Backgrounds}, {"talente.json", &tal}, {"gegner.json", &s.Enemies}, {"gegenstaende.json", &s.Items}, {"fraktionen.json", &s.Quests}, {"bilder.json", &s.Sprites}, {"figuren.json", &s.Figures}, {"zauber.json", &s.Spells}, {"geschichte.json", &s.Saga}, {"geschichten.json", &s.Tales}, {"tafeln.json", &s.Panels}, {"handwerk.json", &s.Craft}, {"orte.json", &s.Towns}, {"schreine.json", &s.Marvels}, {"mutationen.json", &s.Mutations}, {"kueche.json", &s.Kitchen}, {"reden.json", &s.Parley}, {"gefaehrten.json", &s.Pals}, {"folgen.json", &s.Fates}, {"unterwegs.json", &s.Ways}, {"erfolge.json", &s.Deeds}} {
		if err := read(f.name, f.v); err != nil {
			return nil, err
		}
	}
	s.Trees, s.Talents = tal.Trees, tal.Talents
	s.sortIn()
	return s, nil
}

// Race: Volk nach Kennung.
func (s *Set) Race(id string) (Race, bool) {
	for _, r := range s.Races {
		if r.ID == id {
			return r, true
		}
	}
	return Race{}, false
}

// Class: Klasse nach Kennung.
func (s *Set) Class(id string) (Class, bool) {
	for _, c := range s.Classes {
		if c.ID == id {
			return c, true
		}
	}
	return Class{}, false
}

// Background: Hintergrund nach Kennung.
func (s *Set) Background(id string) (Background, bool) {
	for _, b := range s.Backgrounds {
		if b.ID == id {
			return b, true
		}
	}
	return Background{}, false
}

// Talent: Talent nach Kennung.
func (s *Set) Talent(id string) (Talent, bool) {
	if i, ok := s.at.talents[id]; ok {
		return s.Talents[i], true
	}
	return Talent{}, false
}

// Tree: Baum nach Kennung.
func (s *Set) Tree(id string) (Tree, bool) {
	for _, t := range s.Trees {
		if t.ID == id {
			return t, true
		}
	}
	return Tree{}, false
}

// TreeTalents: Talente eines Baums nach Stufe.
func (s *Set) TreeTalents(tree string) []Talent {
	var out []Talent
	for _, t := range s.Talents {
		if t.Tree == tree {
			out = append(out, t)
		}
	}
	return out
}

// Enemy: Gegner nach Kennung.
func (s *Set) Enemy(id string) (Enemy, bool) {
	if IsOwn(id) {
		return ownEnemy(id)
	}
	if i, ok := s.at.enemies[id]; ok {
		return s.Enemies[i], true
	}
	return Enemy{}, false
}
