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

type backScene struct {
	s          Scene
	cols, rows int
}

var backStage atomic.Pointer[backScene]

// SetBackScene: Szene hinter den Fenstern statt eines Bildes, cols × rows
// Zellen groß; nil = keine.
func SetBackScene(s Scene, cols, rows int) {
	old := backStage.Load()
	switch {
	case s == nil && old == nil, s != nil && old != nil && old.s == s && old.cols == cols && old.rows == rows:
		return
	case s == nil:
		backStage.Store(nil)
	default:
		backStage.Store(&backScene{s, cols, rows})
	}
	gen.Add(1)
}

// BackScene: gemeldete Szene hinter den Fenstern und ihre Größe in Zellen.
func BackScene() (Scene, int, int) {
	if b := backStage.Load(); b != nil {
		return b.s, b.cols, b.rows
	}
	return nil, 0, 0
}
