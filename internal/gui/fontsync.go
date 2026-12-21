package gui

import "sync/atomic"

// Schriftgröße mit dem Programm abgleichen: Das Programm legt die Größe im
// Sync je Betriebssystem ab (Settings.FontOS) und schickt eine von einem
// anderen Rechner gekommene Größe per SetFont herein.

var (
	fontIn     = make(chan float64, 1)
	fontReport atomic.Pointer[func(float64)]
)

// SetFont: neue Schriftgröße (logische Pixel), wirkt beim nächsten Bild.
// Ohne laufendes Fenster wird sie für das nächste gemerkt.
func SetFont(size float64) {
	if size < 8 || size > 40 {
		return
	}
	select {
	case <-fontIn: // ältere Größe verwerfen
	default:
	}
	select {
	case fontIn <- size:
	default:
	}
}

// OnFont: f bekommt jede Größe, die jemand im Fenster einstellt
// (Strg/Cmd +/−/0). Läuft in der Ebiten-Goroutine, f darf nicht blockieren.
func OnFont(f func(float64)) { fontReport.Store(&f) }

func reportFont(size float64) {
	if f := fontReport.Load(); f != nil && *f != nil {
		(*f)(size)
	}
}

// handleFont läuft in Update.
func (w *window) handleFont() {
	select {
	case size := <-fontIn:
		if w.opts.attach || size == w.fontSize {
			return
		}
		w.fontSize = size
		w.setFaces(w.scale)
		w.cols, w.rows = 0, 0
		w.saveFont()
	default:
	}
}
