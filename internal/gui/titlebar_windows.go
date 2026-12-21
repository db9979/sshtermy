//go:build windows

package gui

import (
	"image/color"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Windows 11 (22000+) färbt die Leiste per DwmSetWindowAttribute genau ein.
// Windows 10 kennt die Attribute nicht (Fehler) – dort bleibt es bei der
// dunklen/hellen Leiste, die Ebiten über DWMWA_USE_IMMERSIVE_DARK_MODE setzt.

const (
	dwmwaBorderColor  = 34
	dwmwaCaptionColor = 35
	dwmwaTextColor    = 36
)

var (
	dwmapi                    = windows.NewLazySystemDLL("dwmapi.dll")
	procDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
	enumCB                    = syscall.NewCallback(enumOwnWindow)
	foundHWND                 windows.HWND
)

// enumOwnWindow sucht das sichtbare GLFW-Fenster dieses Prozesses (die
// unsichtbare GLFW-Nachrichtenleiste hat dieselbe Klasse).
func enumOwnWindow(h windows.HWND, _ uintptr) uintptr {
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(h, &pid); err != nil || pid != windows.GetCurrentProcessId() {
		return 1
	}
	if !windows.IsWindowVisible(h) {
		return 1
	}
	buf := make([]uint16, 32)
	n, err := windows.GetClassName(h, &buf[0], int32(len(buf)))
	if err != nil || windows.UTF16ToString(buf[:n]) != "GLFW30" {
		return 1
	}
	foundHWND = h
	return 0
}

func ownWindow() windows.HWND {
	foundHWND = 0
	_ = windows.EnumWindows(enumCB, nil) // Abbruch per 0 meldet einen Fehler
	return foundHWND
}

// colorRef: 0x00BBGGRR.
func colorRef(c color.RGBA) uint32 {
	return uint32(c.R) | uint32(c.G)<<8 | uint32(c.B)<<16
}

func setTitleBarColor(bg, fg color.RGBA, _ bool) bool {
	if procDwmSetWindowAttribute.Find() != nil {
		return true // kein DWM: nichts zu tun
	}
	h := ownWindow()
	if h == 0 {
		return false // Fenster noch nicht da, später erneut
	}
	set := func(attr uint32, v uint32) {
		_, _, _ = procDwmSetWindowAttribute.Call(uintptr(h), uintptr(attr), uintptr(unsafe.Pointer(&v)), unsafe.Sizeof(v))
	}
	set(dwmwaCaptionColor, colorRef(bg))
	set(dwmwaTextColor, colorRef(fg))
	set(dwmwaBorderColor, colorRef(bg))
	return true
}
