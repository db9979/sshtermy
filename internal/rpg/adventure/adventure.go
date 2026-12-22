// Package adventure: selbst gebaute Abenteuer für Deimelis. Ein Abenteuer
// besteht nur aus Daten (Gelände, Orte, Texte) und kann nichts ausführen. Es
// darf von Fremden stammen, deshalb prüft Decode jede Angabe.
package adventure

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Format: Fassung der Datei.
const Format = 1

// Grenzen eines Abenteuers.
const (
	MaxFile   = 512 << 10 // gepackt
	maxRaw    = 4 << 20   // entpackt
	MaxPlaces = 200
	MaxTitle  = 48
	MaxName   = 28
	MaxNote   = 600
	// MaxOrigins: so viele frühere Urheber stehen in der Datei.
	MaxOrigins = 20
)

var (
	// ErrFile: keine lesbare Abenteuer-Datei.
	ErrFile = errors.New("adventure: Datei ist kein Abenteuer oder beschädigt")
	// ErrNewer: Datei aus einer neueren Fassung.
	ErrNewer = errors.New("adventure: Datei stammt aus einer neueren Version")
)

// Adventure: ein Abenteuer.
type Adventure struct {
	Format int    `json:"format"`
	ID     string `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author,omitempty"`
	// Origins: frühere Urheber, der erste zuerst (Weiterbauen).
	Origins []string `json:"origins,omitempty"`
	Note    string   `json:"note,omitempty"`  // Klappentext
	Cover   string   `json:"cover,omitempty"` // Titelbild, eine der Bildtafeln
	Hard    int      `json:"hard,omitempty"`  // 1 leicht … 3 schwer, 0 = keine Angabe
	Land    Land     `json:"land"`
	Story   *Story   `json:"story,omitempty"` // eigene Geschichte, nil: eine der sechs
	Cast             // eigene Figuren und Gegenstände
}

// Land: die Welt eines Abenteuers, erzeugt aus einem Seed und übermalt.
type Land struct {
	Seed   seed.Seed     `json:"seed"`
	Gen    int           `json:"gen"`
	Size   world.Size    `json:"size"`
	Patch  []byte        `json:"patch,omitempty"`
	Places []world.Place `json:"places"`
	Start  world.Point   `json:"start"`
}

// FromWorld: Land aus einer Welt.
func FromWorld(s seed.Seed, w *world.World) Land {
	return Land{Seed: s, Gen: w.Gen, Size: w.Size, Patch: w.Patch(), Places: append([]world.Place(nil), w.Places...), Start: w.Start}
}

// World: Welt eines Landes.
func (l *Land) World() (*world.World, error) {
	w, err := world.Restore(l.Seed.Value(), l.Gen, l.Size, append([]world.Place(nil), l.Places...), l.Start)
	if err != nil {
		return nil, err
	}
	if err := w.SetPatch(l.Patch); err != nil {
		return nil, err
	}
	return w, nil
}

// Encode: Abenteuer als gepackte Datei.
func (a *Adventure) Encode() ([]byte, error) {
	c := *a
	c.Format = Format
	if err := c.clean(); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(&c)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	if _, err := z.Write(raw); err != nil {
		return nil, err
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	if b.Len() > MaxFile {
		return nil, ErrFile
	}
	return b.Bytes(), nil
}

// Decode liest eine Datei, die von anderen stammen kann.
func Decode(data []byte) (*Adventure, error) {
	if len(data) > MaxFile {
		return nil, ErrFile
	}
	z, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, ErrFile
	}
	raw, err := io.ReadAll(io.LimitReader(z, maxRaw+1))
	if err != nil || len(raw) > maxRaw {
		return nil, ErrFile
	}
	var a Adventure
	if json.Unmarshal(raw, &a) != nil || a.Format < 1 {
		return nil, ErrFile
	}
	if a.Format > Format || a.Land.Gen > world.Gen {
		return nil, ErrNewer
	}
	if err := a.clean(); err != nil {
		return nil, err
	}
	return &a, nil
}

// clean prüft alle Angaben und nimmt Texten alles, was ein Terminal steuern
// könnte.
func (a *Adventure) clean() error {
	a.Title, a.Author, a.Note = Line(a.Title, MaxTitle), Line(a.Author, MaxName), Line(a.Note, MaxNote)
	a.Hard, a.Cover = min(max(a.Hard, 0), 3), cleanPic(a.Cover)
	a.Origins = append([]string(nil), a.Origins[:min(len(a.Origins), MaxOrigins)]...)
	for i, o := range a.Origins {
		a.Origins[i] = Line(o, MaxName)
	}
	l := &a.Land
	if !validID(a.ID) || a.Title == "" || !l.Seed.Valid() || l.Gen < 1 || !world.ValidSize(l.Size) || len(l.Places) > MaxPlaces {
		return ErrFile
	}
	l.Places = append([]world.Place(nil), l.Places...)
	w, h := world.Dims(l.Size)
	in := func(x, y int) bool { return x >= 0 && y >= 0 && x < w && y < h }
	used := map[world.Point]bool{}
	for i := range l.Places {
		p := &l.Places[i]
		p.Name = Line(p.Name, MaxName)
		at := world.Point{X: p.X, Y: p.Y}
		if p.Name == "" || !in(p.X, p.Y) || !world.ValidKind(p.Kind) || used[at] {
			return ErrFile
		}
		used[at] = true
	}
	if !in(l.Start.X, l.Start.Y) {
		return ErrFile
	}
	if _, err := l.World(); err != nil {
		return ErrFile
	}
	if err := a.Cast.Clean(); err != nil {
		return err
	}
	if a.Story != nil {
		st := *a.Story
		a.Story = &st
		return a.Story.Clean(a.Cast)
	}
	return nil
}

func validID(id string) bool {
	if len(id) < 4 || len(id) > 40 {
		return false
	}
	for _, r := range id {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' {
			return false
		}
	}
	return true
}

// Line: Text ohne Steuerzeichen, Umbrüche werden Leerzeichen, höchstens n
// Zeichen.
func Line(s string, n int) string {
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, "")
	}
	s = strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\t':
			return ' '
		case !unicode.IsPrint(r):
			return -1
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > n {
		s = strings.TrimSpace(string(r[:n]))
	}
	return s
}
