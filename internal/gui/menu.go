//go:build windows || darwin || linux

package gui

import (
	"strconv"
	"strings"
	"sync/atomic"
	"unicode/utf8"

	uv "github.com/charmbracelet/ultraviolet"

	"github.com/db9979/sshtermy/internal/appmenu"
)

// Menüleiste (macOS): Die Oberfläche beschreibt die Einträge
// (internal/appmenu), menu_darwin.go baut daraus die echte Mac-Menüleiste.
// Auf Windows und Linux gibt es (noch) keine; dort bleibt alles beim Alten.

// menuEvent: ein Eintrag wurde gewählt, per Klick oder per Kürzel.
type menuEvent struct {
	item  appmenu.Item
	byKey bool
}

// Ereignisse aus dem Mac-Hauptthread; Update holt sie ab. Gepuffert und
// nie blockierend: ein Menü darf das Fenster nicht anhalten.
var menuEvents = make(chan menuEvent, 32)

// menuReady: Ebiten hat das Fenster und seine Standardleiste angelegt; erst
// danach darf die eigene Leiste sie ersetzen (sonst überschreibt Ebiten sie
// beim Start wieder).
var menuReady atomic.Bool

// SetMenu ersetzt die Menüleiste (aus jeder Goroutine). Die Oberfläche ruft
// es, wenn sich Sprache oder Tastenbelegung ändern.
func SetMenu(menus []appmenu.Menu) {
	storeMenu(appmenu.Clean(menus))
	if menuReady.Load() {
		applyMenu()
	}
}

// startMenu: einmal nach dem ersten Bild.
func startMenu() {
	if !menuReady.Swap(true) {
		applyMenu()
	}
}

// handleMenu läuft in Update (Ebiten-Goroutine).
func (w *window) handleMenu() {
	for {
		select {
		case ev := <-menuEvents:
			w.menuEvent(ev)
		default:
			return
		}
	}
}

func (w *window) menuEvent(ev menuEvent) {
	it := ev.item
	switch it.Role {
	case appmenu.RolePaste:
		w.paste()
		return
	case appmenu.RoleFontBigger:
		w.zoom(1)
		return
	case appmenu.RoleFontSmaller:
		w.zoom(-1)
		return
	case appmenu.RoleFontReset:
		w.zoom(defaultFontSize - w.fontSize)
		return
	case appmenu.RoleFullscreen:
		w.toggleFullscreen()
		return
	}
	// Kürzel aus der Tastenbelegung: genau so weiterreichen, als hätte das
	// Menü die Taste nicht abgefangen.
	if ev.byKey && it.Key != "" {
		if k, ok := keyFromName(it.Key); ok {
			if w.scroll > 0 {
				w.setScroll(0)
			}
			w.sendOrdered(encodeKey(k))
			return
		}
	}
	if it.ID != "" && w.onMenu != nil {
		w.onMenu(it.ID)
	}
}

// keyFromName: Tastenname der Belegung („alt+n“, „shift+f10“) als Taste.
func keyFromName(s string) (uv.Key, bool) {
	var mod uv.KeyMod
	s = strings.ToLower(strings.TrimSpace(s))
	for {
		switch {
		case strings.HasPrefix(s, "ctrl+") && len(s) > 5:
			mod |= uv.ModCtrl
			s = s[5:]
			continue
		case strings.HasPrefix(s, "shift+") && len(s) > 6:
			mod |= uv.ModShift
			s = s[6:]
			continue
		case strings.HasPrefix(s, "alt+") && len(s) > 4:
			mod |= uv.ModAlt
			s = s[4:]
			continue
		}
		break
	}
	if n, err := strconv.Atoi(strings.TrimPrefix(s, "f")); err == nil && strings.HasPrefix(s, "f") && n >= 1 && n <= 12 {
		return uv.Key{Code: uv.KeyF1 + rune(n-1), Mod: mod}, true
	}
	if r, size := utf8.DecodeRuneInString(s); size == len(s) && size > 0 {
		return uv.Key{Code: r, Mod: mod}, true
	}
	return uv.Key{}, false
}
