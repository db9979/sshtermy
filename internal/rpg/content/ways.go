package content

import "slices"

// Ereignisse unterwegs aus unterwegs.json: eine kurze Szene, zwei oder drei
// Möglichkeiten, manche mit Probe, manche mit einer Folge Tage später.

// WayTurn: was geschieht.
type WayTurn struct {
	Say    Text      `json:"say"`
	Salt   int       `json:"salt,omitempty"` // in Einheiten, wächst mit der Stufe
	XP     int       `json:"xp,omitempty"`   // in Einheiten, wächst mit der Stufe
	HP     int       `json:"hp,omitempty"`   // in Prozent des Lebens, nie tödlich
	MP     int       `json:"mp,omitempty"`   // in Prozent von Mana oder Ausdauer
	Rep    []RepGain `json:"rep,omitempty"`
	Item   int       `json:"item,omitempty"` // 1: ungewöhnlich oder besser
	Give   string    `json:"give,omitempty"` // dieser Gegenstand, N Stück
	N      int       `json:"n,omitempty"`
	Secret bool      `json:"secret,omitempty"` // ein unbekannter Ort
	Foes   string    `json:"foes,omitempty"`   // diese Fraktion greift an
}

// WayTest: Probe W20 + Attribut gegen DC.
type WayTest struct {
	Attr string `json:"attr"`
	DC   int    `json:"dc"`
}

// WayOption: eine Möglichkeit. Ohne Probe geschieht immer Good.
type WayOption struct {
	ID    string   `json:"id"`
	Name  Text     `json:"name"`
	Test  *WayTest `json:"test,omitempty"`
	Cost  int      `json:"cost,omitempty"` // Salz in Einheiten
	Good  WayTurn  `json:"good"`
	Bad   *WayTurn `json:"bad,omitempty"`
	Later *WayTurn `json:"later,omitempty"` // Tage später, nur nach Good
}

// Way: ein Ereignis. At und When leer: überall und zu jeder Zeit.
type Way struct {
	ID   string      `json:"id"`
	Pic  string      `json:"pic"` // Bild szene/v_<Pic>
	Name Text        `json:"name"`
	Text Text        `json:"text"`
	At   []string    `json:"at,omitempty"`   // Gelände
	When string      `json:"when,omitempty"` // tag oder nacht
	Opts []WayOption `json:"opts"`
}

// Fits: kann das Ereignis hier und jetzt geschehen?
func (w Way) Fits(biome string, night bool) bool {
	return (len(w.At) == 0 || slices.Contains(w.At, biome)) && (w.When == "" || night == (w.When == "nacht"))
}

// Way: Ereignis nach Kennung.
func (s *Set) Way(id string) (Way, bool) {
	for _, w := range s.Ways {
		if w.ID == id {
			return w, true
		}
	}
	return Way{}, false
}
