package content

import "fmt"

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
	kind, tint := Form(id)
	sp, ok := s.Sprites[kind]
	if ok && tint != "" {
		pal := make(map[string]string, len(sp.Pal))
		for k, c := range sp.Pal {
			var r, g, b uint8
			if n, _ := fmt.Sscanf(c, "#%02x%02x%02x", &r, &g, &b); n == 3 {
				r, g, b = Dye(tint, r, g, b, 1)
				c = fmt.Sprintf("#%02x%02x%02x", r, g, b)
			}
			pal[k] = c
		}
		sp.Pal = pal
	}
	return sp, ok
}
