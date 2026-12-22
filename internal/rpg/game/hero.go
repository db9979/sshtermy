package game

import (
	"errors"
	"strings"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/dice"
)

// Hero: der eine Held dieses Laufs. Gespeichert werden nur Kennungen und
// Zahlen; Namen und Texte kommen aus content in der eingestellten Sprache.
type Hero struct {
	Name       string           `json:"name"`
	Race       string           `json:"race"`
	Class      string           `json:"class"`
	Background string           `json:"background"`
	Base       [6]int           `json:"base"`  // Punktekauf (8 … 15)
	Spent      [6]int           `json:"spent"` // Attributpunkte aus Stufenaufstiegen
	Level      int              `json:"level"`
	XP         int64            `json:"xp"`
	HP         int              `json:"hp"`
	MP         int              `json:"mp"`
	SP         int              `json:"sp"`
	Talents    []string         `json:"talents,omitempty"`
	TalentPts  int              `json:"talent_pts"`
	AttrPts    int              `json:"attr_pts"`
	Salt       int              `json:"salt"`
	Run        string           `json:"run,omitempty"`   // Kennung dieses Laufs (Hallen, Sync)
	Scars      int              `json:"scars,omitempty"` // überlebte Tode (nachsichtig/normal)
	Stats      Stats            `json:"stats"`
	Equip      [NumEquip]*Item  `json:"equip"`
	Inv        []Item           `json:"inv,omitempty"`
	Luck       int              `json:"luck,omitempty"`      // aufgelaufenes Glück für mythische Funde
	Kit        bool             `json:"kit,omitempty"`       // Startausrüstung bekommen
	Rests      map[string]int64 `json:"rests,omitempty"`     // große Kniffe: Weltzeit, ab der sie wieder gehen
	Revived    bool             `json:"revived,omitempty"`   // Wiederkehr verbraucht
	Forged     bool             `json:"forged,omitempty"`    // Meisterwerk geschmiedet
	OnF        bool             `json:"on_f,omitempty"`      // Kniff liegt auf f (sonst die Waffe; nur ohne Mana)
	Chest      bool             `json:"chest,omitempty"`     // Erbtruhe schon geöffnet
	Gifts      []Item           `json:"gifts,omitempty"`     // Startstücke, eins davon darf er nehmen
	Inherited  bool             `json:"inherited,omitempty"` // Erbstück eines früheren Helden genommen
	Spells     []string         `json:"spells,omitempty"`    // bekannte Zauber bzw. Kniffe
	Active     string           `json:"active,omitempty"`    // Zauber auf f
	Mats       map[string]int   `json:"mats,omitempty"`      // Beutel: Werkstoffe und Steine
	Vial       *Vial            `json:"vial,omitempty"`      // herausgezogene Kraft
	Food       map[string]int   `json:"food,omitempty"`      // Vorrat an Zutaten
	Meal       *Meal            `json:"meal,omitempty"`      // Gericht im Bauch
	Secrets    []Secret         `json:"secrets,omitempty"`   // Geheimnisse im Kopf
	Pal        *Pal             `json:"pal,omitempty"`       // Gefährte
	Mount      string           `json:"mount,omitempty"`     // Reittier
	Fed        int              `json:"fed,omitempty"`       // Tag, an dem es wieder frisst
	Shaded     int              `json:"shaded,omitempty"`    // Tag des letzten Geistes eines Mitspielers
	Boat       bool             `json:"boat,omitempty"`      // Faltboot
	Camp       *HeroCamp        `json:"camp,omitempty"`      // eigenes Lager
	Muts       []string         `json:"muts,omitempty"`      // Mutationen
	MutOffer   []string         `json:"mut_offer,omitempty"` // drei stehen zur Wahl
	Life       []Entry          `json:"life,omitempty"`      // Lebenslauf (L)
	Boon       *Boon            `json:"boon,omitempty"`      // Segen eines Schreins
	Recipes    []string         `json:"recipes,omitempty"`   // gelernte Rezepte (ohne Grundrezepte)
}

// Stats: Taten des Helden, für Todesbericht und Hallen.
type Stats struct {
	Steps    int64 `json:"steps,omitempty"`
	Climbs   int   `json:"climbs,omitempty"`
	Found    int   `json:"found,omitempty"`
	Visited  int   `json:"visited,omitempty"`
	Graves   int   `json:"graves,omitempty"` // Salz aus Gräbern geholt
	Kills    int   `json:"kills,omitempty"`
	Quests   int   `json:"quests,omitempty"`
	Gambles  int   `json:"gambles,omitempty"` // gezogene verdeckte Stücke
	Bosses   int   `json:"bosses,omitempty"`
	Riddles  int   `json:"riddles,omitempty"` // geöffnete Rätselpforten
	Salvaged int   `json:"salvaged,omitempty"`
	Crafted  int   `json:"crafted,omitempty"`
}

// Punktekauf: Kosten je Wert, 27 Punkte.
const (
	BuyBudget = 27
	BuyMin    = 8
	BuyMax    = 15
	MaxLevel  = 60
)

var buyCost = map[int]int{8: 0, 9: 1, 10: 2, 11: 3, 12: 4, 13: 5, 14: 7, 15: 9}

// BuyCost: Punkte für die sechs Grundwerte (−1: ungültig).
func BuyCost(base [6]int) int {
	t := 0
	for _, v := range base {
		c, ok := buyCost[v]
		if !ok {
			return -1
		}
		t += c
	}
	return t
}

// ErrHero: Held ungültig (Kennung unbekannt, Punktekauf falsch, Hybrid gesperrt).
var ErrHero = errors.New("Held ungültig")

// NewHero baut einen Helden der Stufe 1. hybrids: Hybridklassen frei.
func NewHero(name, race, class, background string, base [6]int, hybrids bool) (Hero, error) {
	c := content.Get()
	cl, ok := c.Class(class)
	_, rok := c.Race(race)
	_, bok := c.Background(background)
	cost := BuyCost(base)
	name = strings.TrimSpace(name)
	if !ok || !rok || !bok || cost < 0 || cost > BuyBudget || name == "" || len([]rune(name)) > 24 || cl.Hybrid && !hybrids {
		return Hero{}, ErrHero
	}
	h := Hero{Name: name, Race: race, Class: class, Background: background, Base: base, Level: 1, TalentPts: 1}
	h.TalentPts += h.raceEffect("talent_pts")
	bg, _ := c.Background(background)
	h.Salt = bg.Salt + h.Effect("salt")
	h.learnStart()
	h.Restore()
	return h, nil
}

// Valid: Held vollständig (Spielstände vor Meilenstein 3 haben keinen).
func (h *Hero) Valid() bool {
	c := content.Get()
	_, ok1 := c.Race(h.Race)
	_, ok2 := c.Class(h.Class)
	_, ok3 := c.Background(h.Background)
	return ok1 && ok2 && ok3 && h.Level >= 1 && h.Level <= MaxLevel && BuyCost(h.Base) >= 0
}

func (h *Hero) raceEffect(k string) int {
	r, _ := content.Get().Race(h.Race)
	return r.Effects[k]
}

// Effect: Summe einer Wirkung aus Volk, Hintergrund und Talenten.
func (h *Hero) Effect(k string) int {
	c := content.Get()
	t := h.raceEffect(k)
	if b, ok := c.Background(h.Background); ok {
		t += b.Effects[k]
	}
	for _, id := range h.Talents {
		if x, ok := c.Talent(id); ok {
			t += x.Effects[k]
		}
	}
	if n := h.class().Grow[k]; n > 0 { // wächst mit der Stufe
		t += 1 + h.Level/n
	}
	return t + h.gearEffect(k) + h.boonEffect(k) + h.mutEffect(k) + h.mealEffect(k)
}

// Attr: Endwert eines Attributs (0 = STÄ … 5 = CHA).
func (h *Hero) Attr(i int) int {
	c := content.Get()
	a := content.Attrs[i]
	v := h.Base[i] + h.Spent[i] + h.Effect(a)
	if r, ok := c.Race(h.Race); ok {
		v += r.Attrs[a]
	}
	if b, ok := c.Background(h.Background); ok {
		v += b.Attrs[a]
	}
	return min(v, 30)
}

// AttrIndex: Index eines Attributs nach Kennung (oder -1).
func AttrIndex(a string) int {
	for i, x := range content.Attrs {
		if x == a {
			return i
		}
	}
	return -1
}

func (h *Hero) class() content.Class {
	c, _ := content.Get().Class(h.Class)
	return c
}

func (h *Hero) mod(a string) int { return dice.Mod(h.Attr(AttrIndex(a))) }

// MaxHP: Lebenspunkte.
func (h *Hero) MaxHP() int {
	hd := h.class().HD
	con := h.mod("con")
	return max(1, hd+con+(h.Level-1)*max(1, hd/2+1+con)+h.Effect("hp"))
}

// MaxMP: Mana (nur Klassen mit Mana).
func (h *Hero) MaxMP() int {
	cl := h.class()
	if cl.Res != "ma" || len(cl.Primary) == 0 {
		return 0
	}
	return max(1, 4+2*h.mod(cl.Primary[0])+2*h.Level+h.Effect("mp"))
}

// MaxSP: Ausdauer.
func (h *Hero) MaxSP() int { return max(1, 10+h.mod("con")+h.Level+h.Effect("sp")) }

// AC: Rüstung mit Ausrüstung (Effect enthält Rüstung, Schild und Affixe).
func (h *Hero) AC() int { return 10 + h.mod("dex") + h.Effect("ac") }

// Restore: alles voll (neuer Held, Stufenaufstieg, Rast im Dorf).
func (h *Hero) Restore() { h.HP, h.MP, h.SP = h.MaxHP(), h.MaxMP(), h.MaxSP() }

// XPToNext: Erfahrung bis zur nächsten Stufe.
func XPToNext(level int) int64 {
	l := int64(level)
	return 100*l + 15*l*l
}

// GainXP: Erfahrung; gibt die Zahl der Stufenaufstiege zurück.
func (h *Hero) GainXP(n int64) int {
	if n <= 0 || h.Level >= MaxLevel {
		return 0
	}
	h.XP += n
	ups := 0
	for h.Level < MaxLevel && h.XP >= XPToNext(h.Level) {
		h.XP -= XPToNext(h.Level)
		h.Level++
		ups++
		if h.Level%2 == 1 && h.talentDue(h.Level) > h.talentDue(h.Level-1) {
			h.TalentPts++
		}
		if h.Level%4 == 0 {
			h.AttrPts++
		}
	}
	if h.Level >= MaxLevel {
		h.XP = 0
	}
	if ups > 0 {
		h.Restore()
	}
	return ups
}

// TalentLevel: Mindeststufe für eine Talentstufe (1, 3, 5 … 11).
func TalentLevel(tier int) int { return 1 + 2*tier }

// talentDue: so viele Talentpunkte gibt es bis zur Stufe lvl insgesamt: einen
// zu Beginn und einen auf jeder ungeraden Stufe, bis alle Talente gelernt sind.
func (h *Hero) talentDue(lvl int) int {
	return min(6*len(h.class().Trees), 1+(lvl-1)/2+h.raceEffect("talent_pts"))
}

// NextTalent: Stufe des nächsten Talentpunkts (0: es kommt keiner mehr).
func (h *Hero) NextTalent() int {
	for l := h.Level + 1; l <= min(MaxLevel, h.Level+2); l++ {
		if h.talentDue(l) > h.talentDue(h.Level) {
			return l
		}
	}
	return 0
}

// HasTalent: gelernt?
func (h *Hero) HasTalent(id string) bool {
	for _, t := range h.Talents {
		if t == id {
			return true
		}
	}
	return false
}

// TalentState: warum ein Talent (nicht) lernbar ist.
type TalentState int

const (
	TalentLearned TalentState = iota
	TalentOpen
	TalentNoPoints
	TalentNeedsLevel
	TalentNeedsPrev
	TalentForeign
)

// CanLearn: Zustand eines Talents für diesen Helden.
func (h *Hero) CanLearn(id string) TalentState {
	c := content.Get()
	t, ok := c.Talent(id)
	if !ok {
		return TalentForeign
	}
	if h.HasTalent(id) {
		return TalentLearned
	}
	own := false
	for _, tr := range h.class().Trees {
		own = own || tr == t.Tree
	}
	switch {
	case !own:
		return TalentForeign
	case t.Tier > 0 && !h.HasTalent(c.TreeTalents(t.Tree)[t.Tier-1].ID):
		return TalentNeedsPrev
	case h.Level < TalentLevel(t.Tier):
		return TalentNeedsLevel
	case h.TalentPts <= 0:
		return TalentNoPoints
	}
	return TalentOpen
}

// Learn: Talent lernen (nur wenn TalentOpen).
func (h *Hero) Learn(id string) bool {
	if h.CanLearn(id) != TalentOpen {
		return false
	}
	hp, mp, sp := h.MaxHP(), h.MaxMP(), h.MaxSP()
	h.Talents = append(h.Talents, id)
	h.TalentPts--
	h.grantSpells()
	// mehr Höchstwert: der Zuwachs kommt sofort dazu
	h.HP += h.MaxHP() - hp
	h.MP += h.MaxMP() - mp
	h.SP += h.MaxSP() - sp
	return true
}

// SpendAttr: Attributpunkt ausgeben.
func (h *Hero) SpendAttr(i int) bool {
	if h.AttrPts <= 0 || i < 0 || i >= 6 || h.Attr(i) >= 30 {
		return false
	}
	hp := h.MaxHP()
	h.Spent[i]++
	h.AttrPts--
	h.HP += h.MaxHP() - hp
	return true
}

// sanitize: Werte nach dem Laden in ihre Grenzen.
func (h *Hero) sanitize() {
	h.Level = min(max(h.Level, 1), MaxLevel)
	h.XP = max(h.XP, 0)
	h.TalentPts = max(h.TalentPts, 0)
	h.AttrPts = max(h.AttrPts, 0)
	h.Salt = max(h.Salt, 0)
	h.Scars = max(h.Scars, 0)
	h.Luck = max(h.Luck, 0)
	for i := range h.Spent {
		h.Spent[i] = min(max(h.Spent[i], 0), 30)
	}
	kept := h.Talents[:0:0]
	for _, t := range h.Talents {
		if _, ok := content.Get().Talent(t); ok && !contains(kept, t) {
			kept = append(kept, t)
		}
	}
	h.Talents = kept
	if len(h.class().Trees) > 0 { // ältere Stände bekamen nur alle fünf Stufen einen Punkt
		h.TalentPts = max(h.TalentPts, h.talentDue(h.Level)-len(h.Talents))
	}
	h.sanitizeGear()
	h.sanitizeSpells()
	h.sanitizeCraft()
	h.HP = min(max(h.HP, 0), h.MaxHP())
	h.MP = min(max(h.MP, 0), h.MaxMP())
	h.SP = min(max(h.SP, 0), h.MaxSP())
}

// heroName: Vorschlag für einen Namen (in beiden Sprachen gleich).
var namePartsA = []string{"Ilsa", "Hauke", "Brann", "Wenna", "Odo", "Mira", "Jorin", "Tess", "Alrik", "Fenna", "Gero", "Liv", "Rasmus", "Elke", "Torge", "Svea", "Ansgar", "Rike", "Bodo", "Maren"}
var namePartsB = []string{"Sturmfels", "Moorwind", "Eschental", "Graufurt", "Salzweg", "Rabenhorst", "Kesselbrink", "Dornhag", "Lindquist", "Haldern", "Fahlberg", "Tannrode"}

// Dieselben Vornamen nach Geschlecht (für die Vorgeschichte des Königs).
var (
	namesShe = []string{"Ilsa", "Wenna", "Mira", "Tess", "Fenna", "Liv", "Elke", "Svea", "Rike", "Maren"}
	namesHe  = []string{"Hauke", "Brann", "Odo", "Jorin", "Alrik", "Gero", "Rasmus", "Torge", "Ansgar", "Bodo"}
)

// SuggestName: Name aus zwei Zufallszahlen.
func SuggestName(a, b uint64) string {
	return namePartsA[a%uint64(len(namePartsA))] + " " + namePartsB[b%uint64(len(namePartsB))]
}

func contains[T comparable](xs []T, v T) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}
