package content

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"maps"
	"slices"
	"strings"
	"sync/atomic"
)

// Eigene Figuren und Gegenstände aus selbst gebauten Abenteuern. Der
// Verfasser wählt Gestalt, Farbe, Stufe und Rolle; die Werte rechnet immer
// Forge aus, damit nichts stärker wird als das, was das Spiel selbst kennt.
//
// Die Kennung nennt Gestalt, Farbe und einen Fingerabdruck der Angaben:
// eigen~wolf~rot~1a2b3c4d. So hat jede Fassung ihre eigene, und Bilder
// finden ihre Vorlage, ohne nachzuschlagen.

const (
	ownPrefix = "eigen~"
	noTint    = "-"
)

// IsOwn: Kennung einer eigenen Figur oder eines eigenen Gegenstands?
func IsOwn(id string) bool { return strings.HasPrefix(id, ownPrefix) }

func ownID(kind, tint string, v any) string {
	b, _ := json.Marshal(v) // nur Texte und Zahlen
	h := fnv.New64a()
	h.Write(b)
	if tint == "" {
		tint = noTint
	}
	return fmt.Sprintf("%s%s~%s~%012x", ownPrefix, kind, tint, h.Sum64()&0xffffffffffff)
}

// Form: Vorlage und Farbe einer Bildkennung, auch mit Verzeichnis:
// eigen~wolf~rot~… und wolf~rot sind wolf in Rot, i/ring~blau ein blauer Ring.
func Form(id string) (kind, tint string) {
	if !strings.Contains(id, "~") {
		return id, ""
	}
	dir := ""
	if i := strings.LastIndexByte(id, '/'); i >= 0 {
		dir, id = id[:i+1], id[i+1:]
	}
	kind, tint, _ = strings.Cut(strings.TrimPrefix(id, ownPrefix), "~")
	tint, _, _ = strings.Cut(tint, "~")
	if tint == noTint {
		tint = ""
	}
	return dir + kind, tint
}

// Kind: Vorlage einer Kennung, alles andere bleibt, wie es ist.
func Kind(id string) string {
	k, _ := Form(id)
	return k
}

// Tinted: Bildkennung der Vorlage in einer Farbe.
func Tinted(kind, tint string) string {
	if tint == "" {
		return kind
	}
	return kind + "~" + tint
}

// ---------------------------------------------------------------- Farben

// Tints: Farben für eigene Figuren und Gegenstände ("" = wie die Vorlage).
var Tints = []string{"", "rot", "gold", "gruen", "blau", "violett", "bleich", "dunkel"}

var dyes = map[string][3]float64{
	"rot": {214, 62, 44}, "gold": {226, 176, 60}, "gruen": {84, 168, 74}, "blau": {62, 116, 226},
	"violett": {150, 78, 206}, "bleich": {226, 230, 234}, "dunkel": {52, 52, 66},
}

// Dye färbt einen Bildpunkt um; k (0 … 1) sagt, wie stark. Hell und dunkel
// bleiben, wo sie sind, damit die Zeichnung erhalten bleibt.
func Dye(tint string, r, g, b uint8, k float64) (uint8, uint8, uint8) {
	d, ok := dyes[tint]
	if !ok {
		return r, g, b
	}
	l := (0.30*float64(r) + 0.59*float64(g) + 0.11*float64(b)) / 255
	k *= 0.68
	mix := func(c uint8, d float64) uint8 {
		v := d * l * 1.7
		if v > 255 {
			v = 255
		}
		v += (255 - v) * max(0, l-0.72) // Glanzlichter bleiben hell
		return uint8(float64(c)*(1-k) + v*k)
	}
	return mix(r, d[0]), mix(g, d[1]), mix(b, d[2])
}

// ---------------------------------------------------------------- Figuren

// Rollen, Elemente und Zustände, die eine eigene Figur haben darf.
var (
	OwnRoles    = []string{"", "schild", "rudel", "schuetze", "heiler", "schleicher", "brecher", "feig"}
	OwnElements = []string{"", "fire", "cold", "lightning", "radiant", "sonic"}
	OwnConds    = []string{"", "gift", "blutung", "fluch", "furcht", "betaeubt"}
	OwnHomes    = []string{"wiese", "heide", "wald", "moor", "sand", "huegel", "fels", "schnee", "gruft"}
)

// Stufen eigener Figuren und Gegenstände.
const (
	OwnTop      = 14 // höchste Stufe
	OwnBossLow  = 9  // ein Endgegner steht am Ende einer Reise
	OwnBossHigh = 12
	OwnHomesMax = 3
	OwnTale     = "eigen" // Endgegner nur für eigene Geschichten
)

// Design: was der Verfasser an einer Figur bestimmt.
type Design struct {
	Name    string   `json:"name"`
	Like    string   `json:"like"` // Gestalt: ein Wesen des Spiels
	Tint    string   `json:"tint,omitempty"`
	Final   bool     `json:"final,omitempty"` // Endgegner statt gewöhnlich
	Level   int      `json:"level"`
	Role    string   `json:"role,omitempty"`
	Element string   `json:"element,omitempty"`
	Cond    string   `json:"cond,omitempty"`
	Homes   []string `json:"homes,omitempty"`
	Night   bool     `json:"night,omitempty"`
	Lore    string   `json:"lore,omitempty"`
}

type grade struct {
	hp, ac, hit int
	dmg         Dice
	xp          int64
	salt        int
}

// grades: Werte je Stufe, die Mitte dessen, was das Spiel auf dieser Stufe kennt.
var grades = [OwnTop + 1]grade{
	1: {6, 12, 2, Dice{4, 1, 0}, 25, 2}, 2: {12, 12, 3, Dice{6, 1, 1}, 60, 4},
	3: {16, 12, 4, Dice{6, 1, 2}, 105, 6}, 4: {20, 13, 5, Dice{6, 1, 3}, 160, 8},
	5: {30, 13, 6, Dice{8, 1, 3}, 225, 10}, 6: {42, 13, 6, Dice{8, 2, 1}, 300, 12},
	7: {47, 14, 7, Dice{8, 2, 1}, 380, 14}, 8: {52, 14, 8, Dice{8, 2, 2}, 480, 18},
	9: {63, 14, 8, Dice{10, 2, 1}, 590, 20}, 10: {70, 15, 9, Dice{10, 2, 2}, 700, 22},
	11: {76, 15, 9, Dice{10, 2, 2}, 820, 24}, 12: {84, 16, 10, Dice{10, 2, 3}, 950, 26},
	13: {90, 16, 10, Dice{10, 2, 3}, 1080, 28}, 14: {98, 16, 11, Dice{12, 2, 2}, 1220, 30},
}

var bossGrades = map[int]grade{
	9: {120, 15, 8, Dice{6, 3, 1}, 2200, 180}, 10: {138, 15, 9, Dice{10, 2, 1}, 2600, 190},
	11: {150, 15, 9, Dice{10, 2, 1}, 3000, 200}, 12: {164, 16, 9, Dice{10, 2, 3}, 3000, 200},
}

// roleHP: Lebenspunkte in Prozent. Wer schießt, heilt oder im Rudel kommt,
// hält dafür weniger aus.
var roleHP = map[string]int{"": 100, "brecher": 115, "schild": 90, "schleicher": 80, "feig": 85, "rudel": 75, "schuetze": 70, "heiler": 65}

var condTurns = map[string]int{"gift": 3, "blutung": 2, "fluch": 2, "furcht": 2, "betaeubt": 1}

var opposite = map[string]string{"fire": "cold", "cold": "fire", "lightning": "sonic", "sonic": "lightning"}

// Tidy rückt Angaben zurecht; false: diese Gestalt gibt es nicht.
func (d *Design) Tidy() bool {
	like, ok := Get().Enemy(d.Like)
	if !ok || IsOwn(d.Like) || like.Tale == "blut" {
		return false
	}
	d.Tint, d.Role = known(Tints, d.Tint), known(OwnRoles, d.Role)
	d.Element, d.Cond = known(OwnElements, d.Element), known(OwnConds, d.Cond)
	d.Level = min(max(d.Level, 1), OwnTop)
	if d.Final {
		d.Level = min(max(d.Level, OwnBossLow), OwnBossHigh)
		if d.Role != "schuetze" { // sonst kommt er zum Helden
			d.Role = ""
		}
		d.Homes, d.Night = nil, false
	}
	var homes []string
	for _, h := range d.Homes {
		if slices.Contains(OwnHomes, h) && !slices.Contains(homes, h) && len(homes) < OwnHomesMax {
			homes = append(homes, h)
		}
	}
	d.Homes = homes
	return true
}

func known(list []string, v string) string {
	if slices.Contains(list, v) {
		return v
	}
	return ""
}

// Enemy: die fertige Figur mit den Werten, die das Spiel ihr gibt.
func (d Design) Enemy() Enemy {
	like, _ := Get().Enemy(d.Like)
	gr := grades[min(max(d.Level, 1), OwnTop)]
	hp := roleHP[d.Role]
	if d.Final {
		gr = bossGrades[min(max(d.Level, OwnBossLow), OwnBossHigh)]
		hp = 100
	}
	e := Enemy{ID: ownID(d.Like, d.Tint, d), Name: Text{De: d.Name, En: d.Name}, Glyph: like.Glyph, Level: d.Level, AC: gr.ac, Hit: gr.hit,
		Dmg: gr.dmg, Range: 1, Speed: min(max(like.Speed, 1), 2), Biomes: slices.Clone(d.Homes), Night: d.Night, Behavior: "melee", Role: d.Role,
		Element: d.Element, Swim: like.Swim, Lore: Text{De: d.Lore, En: d.Lore}, XP: gr.xp, Salt: gr.salt}
	switch d.Role {
	case "schuetze", "heiler":
		e.Behavior, e.Range, e.Speed = "ranged", 5, 1
		switch {
		case d.Final:
			hp = 92
		case d.Level >= 10: // der Weg zu ihm kostet schon Leben
			e.Dmg.Bonus -= 3
		case d.Level >= 5:
			e.Dmg.Bonus--
		}
	case "schild":
		e.AC += 2
	case "schleicher":
		e.AC++
	case "rudel":
		if d.Level > 1 {
			e.Dmg.Bonus--
		}
	}
	if n := condTurns[d.Cond]; n > 0 {
		e.Inflict = &Inflict{Cond: d.Cond, Turns: n}
		if hp -= 10; d.Final {
			hp += 7
		}
	}
	big := like.Telegraph
	if big == nil && d.Level >= 10 && !d.Final { // holt nie aus, schlägt also jede Runde zu
		hp -= 18
		e.Hit--
	}
	e.HP = max(3, gr.hp*hp/100)
	if d.Element != "" {
		e.Resist = []string{d.Element}
		if o := opposite[d.Element]; o != "" {
			e.Vuln = []string{o}
		}
	} else {
		e.Resist, e.Vuln = slices.Clone(like.Resist), slices.Clone(like.Vuln)
	}
	if d.Final {
		e.Boss, e.Final, e.Home, e.Tale = true, true, "tower", OwnTale
		if big == nil {
			lord, _ := Get().Enemy("schlund")
			big = lord.Telegraph
		}
	}
	if big != nil && (d.Final || d.Level >= 3) {
		t := *big
		t.Die, t.N = 8, 3
		if d.Level < 5 {
			t.N = 2
		}
		e.Telegraph = &t
	}
	return e
}

// ---------------------------------------------------------------- Gegenstände

// RelicEffects: so viele Wirkungen hat ein eigener Gegenstand höchstens.
const RelicEffects = 3

// Relic: was der Verfasser an einem Gegenstand bestimmt.
type Relic struct {
	Name    string   `json:"name"`
	Base    string   `json:"base"`
	Tint    string   `json:"tint,omitempty"`
	Level   int      `json:"level"`
	Effects []string `json:"effects,omitempty"` // Wirkungen, ihre Höhe legt die Stufe fest
	Desc    string   `json:"desc,omitempty"`
}

// RelicChoice: Wirkungen, die auf diesen Grundgegenstand und diese Stufe
// passen, mit ihrer Höhe: der beste Wurf, den es dort zu finden gibt.
func RelicChoice(base string, lvl int) (keys []string, worth map[string]int) {
	b, _ := Get().Base(base)
	worth = map[string]int{}
	for _, a := range Get().Items.Affixes {
		t := a.TierFor(lvl)
		if t < 0 || !a.Fits(b.Slot) || (a.Key == "range" && b.Kind != "bow") {
			continue
		}
		if _, ok := worth[a.Key]; !ok {
			keys = append(keys, a.Key)
		}
		worth[a.Key] = max(worth[a.Key], a.Tiers[t][2])
	}
	return keys, worth
}

// RelicBases: Grundgegenstände für eigene Gegenstände, alles, was man anlegt.
func RelicBases() []ItemBase {
	var out []ItemBase
	for _, b := range Get().Items.Bases {
		if !b.IsUse() {
			out = append(out, b)
		}
	}
	return out
}

// Tidy rückt Angaben zurecht; false: diesen Grundgegenstand gibt es nicht.
func (r *Relic) Tidy() bool {
	b, ok := Get().Base(r.Base)
	if !ok || b.IsUse() {
		return false
	}
	r.Tint = known(Tints, r.Tint)
	r.Level = min(max(r.Level, b.Level, 1), OwnTop)
	keys, _ := RelicChoice(r.Base, r.Level)
	var eff []string
	for _, k := range r.Effects {
		if slices.Contains(keys, k) && !slices.Contains(eff, k) && len(eff) < RelicEffects {
			eff = append(eff, k)
		}
	}
	r.Effects = eff
	return true
}

// Unique: der fertige Gegenstand.
func (r Relic) Unique() Unique {
	_, worth := RelicChoice(r.Base, r.Level)
	u := Unique{ID: ownID(r.Base, r.Tint, r), Name: Text{De: r.Name, En: r.Name}, Base: r.Base, Level: r.Level, Effects: map[string]int{}, Desc: Text{De: r.Desc, En: r.Desc}}
	for _, k := range r.Effects {
		u.Effects[k] = worth[k]
	}
	return u
}

// ---------------------------------------------------------------- Verzeichnis

type ownBook struct {
	enemies map[string]Enemy
	uniques map[string]Unique
}

var ownNow atomic.Pointer[ownBook]

// Learn macht eigene Figuren und Gegenstände unter ihrer Kennung bekannt.
// Bekanntes bleibt: Kennungen hängen am Inhalt, nichts überschreibt sich.
func Learn(es []Enemy, us []Unique) {
	for {
		old := ownNow.Load()
		b := &ownBook{enemies: map[string]Enemy{}, uniques: map[string]Unique{}}
		if old != nil {
			b.enemies, b.uniques = maps.Clone(old.enemies), maps.Clone(old.uniques)
		}
		for _, e := range es {
			b.enemies[e.ID] = e
		}
		for _, u := range us {
			b.uniques[u.ID] = u
		}
		if ownNow.CompareAndSwap(old, b) {
			return
		}
	}
}

func ownEnemy(id string) (Enemy, bool) {
	if b := ownNow.Load(); b != nil {
		e, ok := b.enemies[id]
		return e, ok
	}
	return Enemy{}, false
}

func ownUnique(id string) (Unique, bool) {
	if b := ownNow.Load(); b != nil {
		u, ok := b.uniques[id]
		return u, ok
	}
	return Unique{}, false
}
