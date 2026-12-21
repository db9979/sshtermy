// Package seed: Welt-Seed als lesbare Wortkette, z. B. „eiche-zwerg-137-blitz“.
//
// Die Kette besteht aus drei Wörtern fester Listen und einer Zahl. Jedes Wort
// gibt es auf Deutsch und Englisch; beide Fassungen meinen dieselbe Stelle der
// Liste. So ergibt „oak-dwarf-137-lightning“ dieselbe Welt wie
// „eiche-zwerg-137-blitz“, egal in welcher Sprache sshTermy läuft. Die Listen
// dürfen nur hinten wachsen, sonst ändern sich bestehende Welten.
package seed

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
)

type word struct{ de, en string }

// Listen: Natur, Gestalt, Himmel. Nur Kleinbuchstaben a–z, keine Umlaute,
// damit sich ein Seed auf jeder Tastatur abtippen lässt.
var (
	nature = []word{
		{"eiche", "oak"}, {"esche", "ash"}, {"birke", "birch"}, {"linde", "linden"},
		{"ulme", "elm"}, {"erle", "alder"}, {"eibe", "yew"}, {"tanne", "fir"},
		{"kiefer", "pine"}, {"weide", "willow"}, {"buche", "beech"}, {"ahorn", "maple"},
		{"holunder", "elder"}, {"dorn", "thorn"}, {"moos", "moss"}, {"farn", "fern"},
		{"heide", "heath"}, {"moor", "bog"}, {"fels", "rock"}, {"quelle", "spring"},
		{"bach", "brook"}, {"see", "lake"}, {"hain", "grove"}, {"grat", "ridge"},
		{"klamm", "gorge"}, {"furt", "ford"}, {"wiese", "meadow"}, {"salz", "salt"},
		{"asche", "cinder"}, {"kohle", "coal"}, {"nebel", "mist"}, {"bernstein", "amber"},
	}
	figure = []word{
		{"zwerg", "dwarf"}, {"riese", "giant"}, {"hexe", "witch"}, {"ritter", "knight"},
		{"bettler", "beggar"}, {"hirte", "shepherd"}, {"schmied", "smith"}, {"wolf", "wolf"},
		{"rabe", "raven"}, {"eule", "owl"}, {"fuchs", "fox"}, {"hirsch", "stag"},
		{"otter", "otter"}, {"drache", "dragon"}, {"wyrm", "wyrm"}, {"geist", "ghost"},
		{"pilger", "pilgrim"}, {"barde", "bard"}, {"dieb", "thief"}, {"magier", "mage"},
		{"druide", "druid"}, {"wanderer", "wanderer"}, {"kaiser", "emperor"}, {"bote", "herald"},
		{"narr", "fool"}, {"kind", "child"}, {"greis", "elder"}, {"fischer", "fisher"},
		{"jaegerin", "huntress"}, {"koehler", "collier"}, {"gaukler", "juggler"}, {"waise", "orphan"},
	}
	sky = []word{
		{"blitz", "lightning"}, {"donner", "thunder"}, {"regen", "rain"}, {"sturm", "storm"},
		{"frost", "frost"}, {"schnee", "snow"}, {"hagel", "hail"}, {"glut", "ember"},
		{"flamme", "flame"}, {"wind", "wind"}, {"tau", "dew"}, {"mond", "moon"},
		{"sonne", "sun"}, {"stern", "star"}, {"nacht", "night"}, {"morgen", "dawn"},
		{"abend", "dusk"}, {"winter", "winter"}, {"sommer", "summer"}, {"herbst", "autumn"},
		{"lenz", "springtide"}, {"eis", "ice"}, {"flut", "flood"}, {"rauch", "smoke"},
		{"staub", "dust"}, {"echo", "echo"}, {"ruf", "call"}, {"glocke", "bell"},
		{"funke", "spark"}, {"schatten", "shadow"}, {"licht", "light"}, {"komet", "comet"},
	}
)

// MaxNumber: die Zahl im Seed liegt in 0 … MaxNumber.
const MaxNumber = 999

// Seed: Stellen in den drei Listen und die Zahl. Gespeichert werden nur diese
// Stellen, nie der Text, damit die Sprache keine Rolle spielt.
type Seed struct {
	Nature int `json:"nature"`
	Figure int `json:"figure"`
	Number int `json:"number"`
	Sky    int `json:"sky"`
}

// ErrFormat: Text ist kein gültiger Seed.
var ErrFormat = errors.New("seed: Form wort-wort-zahl-wort erwartet")

// Random würfelt einen neuen Seed.
func Random(r *rand.Rand) Seed {
	return Seed{
		Nature: r.IntN(len(nature)),
		Figure: r.IntN(len(figure)),
		Number: r.IntN(MaxNumber + 1),
		Sky:    r.IntN(len(sky)),
	}
}

// Valid: alle Stellen liegen in ihren Listen.
func (s Seed) Valid() bool {
	return s.Nature >= 0 && s.Nature < len(nature) && s.Figure >= 0 && s.Figure < len(figure) &&
		s.Number >= 0 && s.Number <= MaxNumber && s.Sky >= 0 && s.Sky < len(sky)
}

// Text: lesbare Kette in der gewünschten Sprache.
func (s Seed) Text(english bool) string {
	if !s.Valid() {
		return "?"
	}
	pick := func(w word) string {
		if english {
			return w.en
		}
		return w.de
	}
	return pick(nature[s.Nature]) + "-" + pick(figure[s.Figure]) + "-" + strconv.Itoa(s.Number) + "-" + pick(sky[s.Sky])
}

// Value: Zahl für den Zufallsgenerator der Welt. Bitgenau fest: dieselben
// Stellen ergeben auf jedem Rechner denselben Wert.
func (s Seed) Value() uint64 {
	v := uint64(s.Nature)<<48 | uint64(s.Figure)<<32 | uint64(s.Number)<<8 | uint64(s.Sky)
	// splitmix64: verteilt die wenigen Bits über den ganzen Wert
	v += 0x9e3779b97f4a7c15
	v = (v ^ (v >> 30)) * 0xbf58476d1ce4e5b9
	v = (v ^ (v >> 27)) * 0x94d049bb133111eb
	return v ^ (v >> 31)
}

// Parse liest eine Kette in Deutsch oder Englisch (auch gemischt). Groß- und
// Kleinschreibung, Leerzeichen und „_“ statt „-“ sind egal.
func Parse(text string) (Seed, error) {
	t := strings.ToLower(strings.TrimSpace(text))
	t = strings.Join(strings.Fields(strings.ReplaceAll(t, "_", "-")), "-") // Leerzeichen wie „-“
	parts := strings.Split(t, "-")
	if len(parts) != 4 {
		return Seed{}, ErrFormat
	}
	find := func(list []word, w string) (int, error) {
		for i, x := range list {
			if x.de == w || x.en == w {
				return i, nil
			}
		}
		return 0, fmt.Errorf("%w: unbekanntes Wort %q", ErrFormat, w)
	}
	var s Seed
	var err error
	if s.Nature, err = find(nature, parts[0]); err != nil {
		return Seed{}, err
	}
	if s.Figure, err = find(figure, parts[1]); err != nil {
		return Seed{}, err
	}
	n, err := strconv.Atoi(parts[2])
	if err != nil || n < 0 || n > MaxNumber {
		return Seed{}, fmt.Errorf("%w: Zahl 0–%d erwartet", ErrFormat, MaxNumber)
	}
	s.Number = n
	if s.Sky, err = find(sky, parts[3]); err != nil {
		return Seed{}, err
	}
	return s, nil
}
