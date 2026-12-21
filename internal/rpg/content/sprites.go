package content

// Pixelbilder (Stil B, Dominik 2026-12-21): je Bild 16×12 Pixel, gezeigt
// als 16×6 Zeichen aus Halbblöcken. Px: Zeilen aus Buchstaben, Pal: Farbe je
// Buchstabe ("." und unbekannte Buchstaben = durchsichtig).

// Sprite: ein Pixelbild.
type Sprite struct {
	Pal map[string]string `json:"pal"`
	Px  []string          `json:"px"`
}

// Größe eines Pixelbilds in Pixeln.
const (
	SpriteW = 16
	SpriteH = 12
)

// Sprite: Bild zu einer Kennung (Gegner, später Gegenstände, Orte, Personen).
func (s *Set) Sprite(id string) (Sprite, bool) {
	sp, ok := s.Sprites[id]
	return sp, ok
}
