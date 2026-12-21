//go:build darwin

package gui

import "github.com/ebitengine/purego/objc"

var (
	selIsActive       = objc.RegisterName("isActive")
	selKeyWindow      = objc.RegisterName("keyWindow")
	selMainWindow     = objc.RegisterName("mainWindow")
	selOcclusionState = objc.RegisterName("occlusionState")
)

// macWindowState: für das Debug-Protokoll beim Start (Vollbild hing, bis
// eine Taste kam). occl: NSWindowOcclusionState, Bit 2 = sichtbar.
func macWindowState() (active, key bool, occl uint64) {
	app := objc.ID(objc.GetClass("NSApplication")).Send(selShared)
	if app == 0 {
		return
	}
	active = app.Send(selIsActive)&0xff != 0
	win := app.Send(selKeyWindow)
	key = win != 0
	if win == 0 {
		win = app.Send(selMainWindow)
	}
	if win != 0 {
		occl = uint64(win.Send(selOcclusionState))
	}
	return
}
