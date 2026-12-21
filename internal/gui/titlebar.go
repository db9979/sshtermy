//go:build windows || darwin || linux

package gui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

// Fensterleiste des Systems in den Theme-Farben: Ebitens Hell/Dunkel-Wahl
// (Windows 10+, macOS, Linux/X11) plus, wo das System es kann, die genaue
// Grundfarbe des Themes (Windows 11: DWM-Leistenfarbe, macOS: durchsichtige
// Titelleiste über dem Fenstergrund). Siehe titlebar_*.go.

type titleBarState struct {
	bg, fg  color.RGBA
	mode    ebiten.ColorMode
	done    bool // Farbe sitzt
	retryAt int  // nächster Versuch (Ticks), solange das Fenster fehlt
}

// syncTitleBar prüft alle 15 Ticks die Grundfarben (OSC 10/11) und färbt
// die Leiste bei einer Änderung neu.
func (w *window) syncTitleBar() {
	if w.ticks%15 != 1 {
		return
	}
	fg, bg := baseColors(w.term.DefaultColors())
	s := &w.bar
	if s.done && bg == s.bg && fg == s.fg {
		return
	}
	if !s.done && bg == s.bg && fg == s.fg && w.ticks < s.retryAt {
		return
	}
	mode := barMode(bg)
	if mode != s.mode {
		ebiten.SetPreferredColorMode(mode)
		s.mode = mode
	}
	s.bg, s.fg = bg, fg
	s.done = setTitleBarColor(bg, fg, mode == ebiten.ColorModeDark)
	s.retryAt = w.ticks + 60
}

// barMode: dunkle Leiste (helle Knöpfe/Schrift) auf dunklem Grund.
func barMode(bg color.RGBA) ebiten.ColorMode {
	if lumaDiff(bg, color.RGBA{A: 0xFF}) < 0.5 {
		return ebiten.ColorModeDark
	}
	return ebiten.ColorModeLight
}
