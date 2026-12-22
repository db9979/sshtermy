package adventure

import (
	"encoding/base64"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Bibliothek: was dieser Rechner sich zu den Abenteuern merkt (Herkunft,
// Sterne, Bestenliste). Steht nie im Abenteuer selbst und geht nur über die
// Runde hinaus, dort als Mark.

// Grenzen der Bibliothek.
const (
	MaxStars = 5
	MaxRuns  = 20  // je Abenteuer
	maxBooks = 500 // Einträge
)

// Run: ein beendeter Lauf in einem eigenen Abenteuer.
type Run struct {
	Hero   string    `json:"hero"`
	Class  string    `json:"class,omitempty"`
	Level  int       `json:"level"`
	Day    int       `json:"day"`
	Won    bool      `json:"won,omitempty"`
	At     time.Time `json:"at,omitzero"`
	Player string    `json:"player,omitempty"` // Mitspieler (leer: ich)
}

// Clean prüft einen Lauf, der von anderen stammen kann.
func (r Run) Clean() (Run, bool) {
	r.Hero, r.Player = Line(r.Hero, 24), Line(r.Player, MaxName)
	r.Level, r.Day = min(max(r.Level, 1), 60), min(max(r.Day, 1), 99999)
	if _, ok := content.Get().Class(r.Class); !ok {
		r.Class = ""
	}
	return r, r.Hero != ""
}

// Better: Sieg vor Niederlage. Von zwei Siegern steht der schnellere vorn, von
// zwei Verlierern der mit der höheren Stufe.
func (r Run) Better(o Run) bool {
	switch {
	case r.Won != o.Won:
		return r.Won
	case r.Won && r.Day != o.Day:
		return r.Day < o.Day
	case r.Level != o.Level:
		return r.Level > o.Level
	case r.Day != o.Day:
		return r.Day > o.Day
	}
	return r.At.Before(o.At)
}

// Rank: Läufe, der beste zuerst.
func Rank(rs []Run) []Run {
	out := slices.Clone(rs)
	slices.SortStableFunc(out, func(a, b Run) int {
		switch {
		case a.Better(b):
			return -1
		case b.Better(a):
			return 1
		}
		return 0
	})
	return out
}

// Book: Merkzettel zu einem Abenteuer.
type Book struct {
	ID     string `json:"id"`
	From   string `json:"from,omitempty"`   // von wem es kam
	Got    bool   `json:"got,omitempty"`    // von anderen, nicht selbst gebaut
	Stars  int    `json:"stars,omitempty"`  // eigene Wertung, 0: keine
	Shared bool   `json:"shared,omitempty"` // liegt in der Runde
	Played int    `json:"played,omitempty"` // beendete Läufe
	Won    int    `json:"won,omitempty"`
	Runs   []Run  `json:"runs,omitempty"` // die besten
}

// Library: alle Merkzettel. Name: Verfasser neuer Abenteuer.
type Library struct {
	Name  string `json:"name,omitempty"`
	Books []Book `json:"books,omitempty"`
}

// ParseLibrary liest die Datei; Unlesbares ergibt eine leere Bibliothek.
func ParseLibrary(data []byte) *Library {
	var l Library
	if json.Unmarshal(data, &l) != nil {
		return &Library{}
	}
	l.Name = Line(l.Name, MaxName)
	l.Books = slices.DeleteFunc(l.Books, func(b Book) bool { return !validID(b.ID) })
	l.Books = l.Books[max(0, len(l.Books)-maxBooks):]
	for i := range l.Books {
		b := &l.Books[i]
		b.From, b.Stars = Line(b.From, MaxName), min(max(b.Stars, 0), MaxStars)
	}
	return &l
}

// Book: Merkzettel zu id (leer, wenn es keinen gibt).
func (l *Library) Book(id string) Book {
	for _, b := range l.Books {
		if b.ID == id {
			return b
		}
	}
	return Book{ID: id}
}

// Change ändert den Merkzettel zu id und legt ihn bei Bedarf an.
func (l *Library) Change(id string, fn func(*Book)) {
	if !validID(id) {
		return
	}
	for i := range l.Books {
		if l.Books[i].ID == id {
			fn(&l.Books[i])
			return
		}
	}
	b := Book{ID: id}
	fn(&b)
	l.Books = append(l.Books, b)
}

// Drop vergisst id.
func (l *Library) Drop(id string) {
	l.Books = slices.DeleteFunc(l.Books, func(b Book) bool { return b.ID == id })
}

// Add trägt einen beendeten Lauf ein.
func (l *Library) Add(id string, r Run) {
	r, ok := r.Clean()
	if !ok {
		return
	}
	r.Player = ""
	l.Change(id, func(b *Book) {
		b.Played++
		if r.Won {
			b.Won++
		}
		b.Runs = Rank(append(b.Runs, r))
		b.Runs = b.Runs[:min(len(b.Runs), MaxRuns)]
	})
}

// Mark: was Mitspieler der Runde zu einem Abenteuer erfahren.
type Mark struct {
	ID    string `json:"id"`
	Stars int    `json:"stars,omitempty"`
	Best  *Run   `json:"best,omitempty"`
}

// Clean prüft eine fremde Mark.
func (m Mark) Clean() (Mark, bool) {
	m.Stars = min(max(m.Stars, 0), MaxStars)
	if m.Best != nil {
		if r, ok := m.Best.Clean(); ok {
			r.Player = ""
			m.Best = &r
		} else {
			m.Best = nil
		}
	}
	return m, validID(m.ID) && (m.Stars > 0 || m.Best != nil)
}

// Marks: eigene Sterne und beste Läufe, höchstens n, die neuesten.
func (l *Library) Marks(n int) []Mark {
	var out []Mark
	for _, b := range l.Books {
		m := Mark{ID: b.ID, Stars: b.Stars}
		if len(b.Runs) > 0 {
			r := b.Runs[0]
			m.Best = &r
		}
		if m, ok := m.Clean(); ok {
			out = append(out, m)
		}
	}
	return out[max(0, len(out)-n):]
}

// ---------------------------------------------------------------- Weitergeben

// codeMark: Anfang eines Abenteuers als Text.
const codeMark = "DEIMELIS-ABENTEUER1:"

// MaxCode: längere Texte verschickt man besser als Datei.
const MaxCode = 32 << 10

// Code: gepackte Datei als Text zum Verschicken.
func Code(data []byte) string { return codeMark + base64.RawURLEncoding.EncodeToString(data) }

// FromCode holt die Datei aus einem Text, auch wenn ein Chat ihn umbrochen
// oder etwas davor geschrieben hat. false: kein solcher Text.
func FromCode(s string) ([]byte, bool) {
	i := strings.Index(s, codeMark)
	if i < 0 || len(s) > 3*MaxFile {
		return nil, false
	}
	s = strings.Join(strings.Fields(s[i+len(codeMark):]), "")
	if end := strings.IndexFunc(s, func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '-' && r != '_'
	}); end >= 0 {
		s = s[:end]
	}
	data, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, true // sah so aus, ist aber beschädigt
	}
	return data, true
}

// Branch: Fassung zum Weiterbauen. Wer es bisher gebaut hat, bleibt genannt.
func (a *Adventure) Branch(id, author, unknown string) *Adventure {
	b := *a
	b.ID, b.Author = id, author
	last := a.Author
	if last == "" {
		last = unknown
	}
	b.Origins = slices.Clone(a.Origins)
	if n := len(b.Origins); n == 0 || b.Origins[n-1] != last {
		b.Origins = append(b.Origins, last)
	}
	if n := len(b.Origins); n > MaxOrigins { // der erste Urheber bleibt immer
		b.Origins = append(b.Origins[:1:1], b.Origins[n-MaxOrigins+1:]...)
	}
	return &b
}

// CoverPic: Titelbild, das gewählte oder das des Finales.
func (a *Adventure) CoverPic() string {
	switch {
	case a.Cover != "":
		return a.Cover
	case a.Story != nil && a.Story.Final.Pic != "":
		return a.Story.Final.Pic
	}
	return "zufall"
}

// TurnCover blättert durch die Titelbilder.
func (a *Adventure) TurnCover(d int) {
	pics := append([]string{""}, Pics()...)
	n := len(pics)
	a.Cover = pics[((max(slices.Index(pics, a.Cover), 0)+d)%n+n)%n]
}
