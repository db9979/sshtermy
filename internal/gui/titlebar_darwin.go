//go:build darwin

package gui

import (
	"image/color"
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego/objc"
)

// macOS: Titelleiste durchsichtig, darunter der Fenstergrund in der
// Theme-Farbe. Hell/Dunkel (Schrift, Ampelknöpfe) setzt Ebiten. AppKit
// verlangt den Hauptthread: wie die Menüleiste über
// performSelectorOnMainThread.

var (
	barMu      sync.Mutex
	barPending color.RGBA
	barOnce    sync.Once
	barTarget  objc.ID

	selBarApply       = objc.RegisterName("sshtermyTitleBar:")
	selWindows        = objc.RegisterName("windows")
	selCount          = objc.RegisterName("count")
	selObjectAtIndex  = objc.RegisterName("objectAtIndex:")
	selSetTransparent = objc.RegisterName("setTitlebarAppearsTransparent:")
	selSetBgColor     = objc.RegisterName("setBackgroundColor:")
	selColorSRGB      = objc.RegisterName("colorWithSRGBRed:green:blue:alpha:")
	selIsVisible      = objc.RegisterName("isVisible")
	barApplied        atomic.Bool // Hauptthread hat ein sichtbares Fenster gefärbt
)

func setTitleBarColor(bg, _ color.RGBA, _ bool) bool {
	barOnce.Do(func() {
		cls, err := objc.RegisterClass("SSHTermyTitleBar", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
			{Cmd: selBarApply, Fn: titleBarApply},
		})
		if err != nil {
			return
		}
		barTarget = objc.ID(cls).Send(selAlloc).Send(selInit)
	})
	if barTarget == 0 {
		return true
	}
	barMu.Lock()
	barPending = bg
	barMu.Unlock()
	// nie warten: der Hauptthread wartet evtl. gerade auf diese Goroutine.
	// Gemeldet wird der Stand des letzten Laufs; fehlte das Fenster noch,
	// versucht syncTitleBar es später erneut.
	barTarget.Send(selPerformMain, selBarApply, objc.ID(0), false)
	return barApplied.Load()
}

func titleBarApply(_ objc.ID, _ objc.SEL, _ objc.ID) {
	barMu.Lock()
	bg := barPending
	barMu.Unlock()
	app := objc.ID(objc.GetClass("NSApplication")).Send(selShared)
	if app == 0 {
		return
	}
	wins := app.Send(selWindows)
	n := int(wins.Send(selCount))
	if n == 0 {
		return
	}
	clr := objc.Send[objc.ID](objc.ID(objc.GetClass("NSColor")), selColorSRGB,
		float64(bg.R)/255, float64(bg.G)/255, float64(bg.B)/255, 1.0)
	for i := 0; i < n; i++ {
		win := wins.Send(selObjectAtIndex, i)
		if win == 0 || win.Send(selIsVisible)&0xff == 0 {
			continue
		}
		win.Send(selSetTransparent, true)
		win.Send(selSetBgColor, clr)
		barApplied.Store(true)
	}
}
