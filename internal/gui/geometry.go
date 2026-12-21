//go:build windows || darwin || linux

package gui

import (
	"runtime"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/db9979/sshtermy/internal/debuglog"
	"github.com/db9979/sshtermy/internal/winstate"
)

// Fensterzustand merken: Startart (Vollbild/maximiert/wie zuletzt),
// Größe, Position und Schriftgröße (internal/winstate). F11 schaltet das
// Vollbild um (Alt+⏎ bleibt für Programme im Terminal frei).

func (w *window) applySaved() {
	s := w.saved
	if w.opts.StateDir == "" || w.script != nil { // Bildschirmfotos: feste Größe
		return
	}
	if s.W > 200 && s.H > 120 {
		ebiten.SetWindowSize(s.W, s.H)
	}
	if s.HasXY {
		ebiten.SetWindowPosition(s.X, s.Y)
	}
	switch s.Mode() {
	case winstate.StartFull:
		w.startFullscreen()
	case winstate.StartMax:
		ebiten.MaximizeWindow()
	case winstate.StartLast:
		if s.Full {
			w.startFullscreen()
		} else if s.Max {
			ebiten.MaximizeWindow()
		}
	}
}

// startFullscreen: Vollbild beim Start. Auf dem Mac erst, wenn das Fenster
// schon ein paar Bilder gezeigt hat und vorne ist (pendingFull, Update):
// Ging das Fenster gleich beim Öffnen ins Vollbild, hielt macOS es danach
// für verdeckt, Ebiten zeigte keine neuen Bilder mehr, und die
// Startanimation stand im ersten Bild, bis eine Taste kam.
func (w *window) startFullscreen() {
	if runtime.GOOS == "darwin" {
		w.pendingFull = true
		return
	}
	ebiten.SetFullscreen(true)
}

// Bilder (60 je Sekunde), bevor das aufgeschobene Vollbild kommt; nach
// fullLatest auch dann, wenn das Fenster noch nicht vorne ist.
const fullAfter, fullLatest = 20, 120

func (w *window) pendingFullscreen() {
	if !w.pendingFull || w.ticks < fullAfter {
		return
	}
	if !ebiten.IsFocused() && w.ticks < fullLatest {
		return
	}
	w.pendingFull = false
	ebiten.SetFullscreen(true)
	w.forceDraw = true
}

func (w *window) toggleFullscreen() {
	ebiten.SetFullscreen(!ebiten.IsFullscreen())
	w.forceDraw = true
}

func (w *window) rememberFont() {
	if !w.opts.attach {
		reportFont(w.fontSize)
	}
	w.saveFont()
}

// saveFont: Größe in window.json merken (ohne sie dem Programm zu melden).
func (w *window) saveFont() {
	if w.opts.StateDir == "" {
		return
	}
	w.saved = winstate.Load(w.opts.StateDir) // Startart kann das Programm geändert haben
	w.saved.Font = w.fontSize
	if w.fontSize == defaultFontSize {
		w.saved.Font = 0
	}
	_ = winstate.Save(w.opts.StateDir, w.saved)
}

// rememberGeometry: höchstens einmal pro Sekunde prüfen, nur bei Änderung
// schreiben (force: beim Schließen sofort).
func (w *window) rememberGeometry(force bool) {
	if w.opts.StateDir == "" || (!force && time.Since(w.savedAt) < time.Second) {
		return
	}
	w.savedAt = time.Now()
	cur := w.saved
	cur.Full = ebiten.IsFullscreen()
	cur.Max = !cur.Full && ebiten.IsWindowMaximized()
	if !cur.Full && !cur.Max && !ebiten.IsWindowMinimized() {
		cur.W, cur.H = ebiten.WindowSize()
		cur.X, cur.Y = ebiten.WindowPosition()
		cur.HasXY = true
	}
	if cur == w.saved {
		return
	}
	disk := winstate.Load(w.opts.StateDir)
	cur.Start = disk.Start // Startart stellt das Programm ein
	w.saved = cur
	_ = winstate.Save(w.opts.StateDir, cur)
}

// logStart: die ersten Sekunden im Debug-Protokoll (Vollbild, Fokus, ob
// macOS das Fenster für sichtbar hält, ob neue Bilder ankommen).
func (w *window) logStart() {
	if !debuglog.On() || w.ticks > 15*60 || w.ticks%30 != 1 {
		return
	}
	active, key, occl := macWindowState()
	debuglog.Printf("window", "Start t=%d Vollbild=%v aufgeschoben=%v Fokus=%v aktiv=%v key=%v occlusion=%d Ausgabe=%d gezeichnet=%d",
		w.ticks, ebiten.IsFullscreen(), w.pendingFull, ebiten.IsFocused(), active, key, occl, w.dirty.Load(), w.drawn)
}
