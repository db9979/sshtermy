package gfx

import (
	"image"
	"sync/atomic"
)

type backdrop struct {
	img image.Image
	id  string
}

var back atomic.Pointer[backdrop]

// SetBackdrop: Bild hinter den Fenstern (nur mit Layout.Tome), id wechselt
// mit dem Bild; nil = keins.
func SetBackdrop(id string, img image.Image) {
	if old := back.Load(); old != nil && old.id == id || old == nil && img == nil {
		return
	}
	if img == nil {
		back.Store(nil)
	} else {
		back.Store(&backdrop{img, id})
	}
	gen.Add(1)
}

// Backdrop: gemeldetes Bild und seine Kennung.
func Backdrop() (image.Image, string) {
	if b := back.Load(); b != nil {
		return b.img, b.id
	}
	return nil, ""
}
