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
	ID      string   `json:"id"`
	Name    Text     `json:"name"`
	Desc    Text     `json:"desc"`
	HD      int      `json:"hd"`  // Trefferwürfel
	Res     string   `json:"res"` // "ma" (Mana) oder "au" (Ausdauer)
	Primary []string `json:"primary"`
	Hybrid  bool     `json:"hybrid"`
	Trees   []string `json:"trees"`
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
	Effects map[string]int `json:"effects"`
}

// Set: alle Inhalte.
type Set struct {
	Races       []Race
	Classes     []Class
	Backgrounds []Background
	Trees       []Tree
	Talents     []Talent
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
	}{{"voelker.json", &s.Races}, {"klassen.json", &s.Classes}, {"hintergruende.json", &s.Backgrounds}, {"talente.json", &tal}} {
		if err := read(f.name, f.v); err != nil {
			return nil, err
		}
	}
	s.Trees, s.Talents = tal.Trees, tal.Talents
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
	for _, t := range s.Talents {
		if t.ID == id {
			return t, true
		}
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
