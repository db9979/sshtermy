// Package appmenu beschreibt die Menüleiste des eigenen Fensters (auf dem Mac
// die echte Menüleiste oben am Bildschirm). Die Oberfläche (internal/ui) baut
// die Einträge aus ihrer Tastenbelegung, das Fenster (internal/gui) zeigt sie
// an. Das Paket selbst braucht kein Fenster und ist überall testbar.
package appmenu

import (
	"strconv"
	"strings"
)

// Eingebaute Mac-Funktionen (Item.Role). Sie tragen ihre festen Mac-Kürzel
// selbst (⌘Q, ⌘H, ⌘M, ⌘V, ⌘+, ⌘−, ⌘0, ⌃⌘F) und brauchen kein Programm.
const (
	RoleServices    = "services"
	RoleHide        = "hide"
	RoleHideOthers  = "hide_others"
	RoleShowAll     = "show_all"
	RoleQuit        = "quit" // fragt wie das Schließen des Fensters nach
	RoleMinimize    = "minimize"
	RoleZoom        = "zoom"
	RoleFront       = "front"
	RoleFullscreen  = "fullscreen"
	RolePaste       = "paste"
	RoleFontBigger  = "font_bigger"
	RoleFontSmaller = "font_smaller"
	RoleFontReset   = "font_reset"
)

// Menüarten (Menu.Role), damit macOS sie richtig einordnet.
const (
	MenuApp    = "app"    // erstes Menü, Titel = App-Name
	MenuWindow = "window" // macOS hängt die Fensterliste an
	MenuHelp   = "help"   // macOS setzt das Suchfeld davor
)

// Item ist ein Eintrag. Ohne Titel ist er ein Trennstrich.
type Item struct {
	ID    string // Aktion der Oberfläche; ein Klick schickt Msg{ID}
	Title string
	// Key: Taste aus der Tastenbelegung („alt+n“, „f10“). Das Menü zeigt
	// sie (Alt = ⌘) und reicht sie beim Drücken unverändert als Taste
	// weiter: Tastatur und Menü verhalten sich also genau gleich.
	Key string
	// Fixed: festes Mac-Kürzel („cmd+,“), löst den Eintrag selbst aus.
	Fixed string
	Role  string // eingebaute Mac-Funktion statt ID
}

// Separator ist ein Trennstrich.
func Separator() Item { return Item{} }

// IsSeparator meldet einen Trennstrich.
func (it Item) IsSeparator() bool { return it.Title == "" }

// Menu ist ein Menü der Leiste.
type Menu struct {
	Title string
	Role  string
	Items []Item
}

// Msg geht an die Oberfläche, wenn jemand einen Eintrag anklickt.
type Msg struct{ ID string }

// Modifier für Equivalent (Werte wie NSEventModifierFlags).
const (
	ModShift   = 1 << 17
	ModControl = 1 << 18
	ModOption  = 1 << 19
	ModCommand = 1 << 20
)

// Equivalent übersetzt einen Tastennamen („alt+n“, „shift+f10“, „cmd+,“)
// in das Mac-Kürzel eines Menüeintrags: Zeichen und Modifier. Im eigenen
// Fenster ist ⌘ die Alt-Taste, „alt+“ wird also ⌘. ok = false für Tasten,
// die ein Menü nicht sinnvoll zeigen kann (Leertaste, Enter, einzelne
// Buchstaben ohne Modifier, die zum Tippen gebraucht werden).
func Equivalent(key string) (char string, mods uint, ok bool) {
	k := strings.ToLower(strings.TrimSpace(key))
	if k == "" {
		return "", 0, false
	}
	for {
		switch {
		case strings.HasPrefix(k, "ctrl+") && len(k) > 5:
			mods |= ModControl
			k = k[5:]
			continue
		case strings.HasPrefix(k, "shift+") && len(k) > 6:
			mods |= ModShift
			k = k[6:]
			continue
		case strings.HasPrefix(k, "alt+") && len(k) > 4:
			mods |= ModCommand
			k = k[4:]
			continue
		case strings.HasPrefix(k, "cmd+") && len(k) > 4:
			mods |= ModCommand
			k = k[4:]
			continue
		case strings.HasPrefix(k, "opt+") && len(k) > 4:
			mods |= ModOption
			k = k[4:]
			continue
		}
		break
	}
	if n, err := strconv.Atoi(strings.TrimPrefix(k, "f")); err == nil && strings.HasPrefix(k, "f") && n >= 1 && n <= 35 {
		// NSF1FunctionKey = 0xF704 …
		return string(rune(0xF704 + n - 1)), mods, true
	}
	if mods&(ModCommand|ModControl) == 0 {
		return "", 0, false // ohne ⌘/⌃ gehört die Taste dem Tippen
	}
	switch {
	case len(k) == 1 && (k[0] >= 'a' && k[0] <= 'z' || k[0] >= '0' && k[0] <= '9'):
		return k, mods, true
	case k == "," || k == "+" || k == "-" || k == "." || k == "=":
		return k, mods, true
	}
	return "", 0, false
}

// Label: Mac-Schreibweise eines Tastennamens („alt+n“ → „⌘N“), "" wenn das
// Menü ihn nicht zeigen kann. Für Doku und Tests.
func Label(key string) string {
	c, m, ok := Equivalent(key)
	if !ok {
		return ""
	}
	var b strings.Builder
	for _, x := range []struct {
		f uint
		s string
	}{{ModControl, "⌃"}, {ModOption, "⌥"}, {ModShift, "⇧"}, {ModCommand, "⌘"}} {
		if m&x.f != 0 {
			b.WriteString(x.s)
		}
	}
	if r := []rune(c); len(r) == 1 && r[0] >= 0xF704 {
		b.WriteString("F" + strconv.Itoa(int(r[0]-0xF704+1)))
	} else {
		b.WriteString(strings.ToUpper(c))
	}
	return b.String()
}

// Fixed-Kürzel der eingebauten Funktionen.
var roleKeys = map[string]string{
	RoleHide:        "cmd+h",
	RoleHideOthers:  "opt+cmd+h",
	RoleQuit:        "cmd+q",
	RoleMinimize:    "cmd+m",
	RoleFullscreen:  "ctrl+cmd+f",
	RolePaste:       "cmd+v",
	RoleFontBigger:  "cmd++",
	RoleFontSmaller: "cmd+-",
	RoleFontReset:   "cmd+0",
}

// Shortcut: das Kürzel, das der Eintrag im Menü trägt (Fixed, eingebaute
// Funktion oder Taste der Belegung) und ob es eine Taste der Belegung ist.
func (it Item) Shortcut() (key string, passThrough bool) {
	switch {
	case it.Fixed != "":
		return it.Fixed, false
	case it.Role != "":
		return roleKeys[it.Role], false
	case it.Key != "":
		return it.Key, true
	}
	return "", false
}

// Reserved: Tasten, die die Menüleiste fest belegt. Eine Taste der Belegung,
// die damit kollidiert, zeigt das Menü nicht (sonst gewänne das Mac-Kürzel
// still).
func Reserved(menus []Menu) map[string]bool {
	out := map[string]bool{}
	for _, m := range menus {
		for _, it := range m.Items {
			if k, pass := it.Shortcut(); k != "" && !pass {
				if c, mods, ok := Equivalent(k); ok {
					out[c+"|"+strconv.Itoa(int(mods))] = true
				}
			}
		}
	}
	return out
}

// Clean entfernt Tasten der Belegung, die das Menü nicht zeigen kann oder
// die mit einem festen Mac-Kürzel kollidieren, und doppelte Trennstriche.
func Clean(menus []Menu) []Menu {
	res := Reserved(menus)
	seen := map[string]bool{}
	out := make([]Menu, 0, len(menus))
	for _, m := range menus {
		var items []Item
		for _, it := range m.Items {
			if it.IsSeparator() {
				if len(items) == 0 || items[len(items)-1].IsSeparator() {
					continue
				}
				items = append(items, it)
				continue
			}
			if k, pass := it.Shortcut(); pass {
				c, mods, ok := Equivalent(k)
				sig := c + "|" + strconv.Itoa(int(mods))
				if !ok || res[sig] || seen[sig] {
					it.Key = ""
				} else {
					seen[sig] = true
				}
			}
			items = append(items, it)
		}
		for len(items) > 0 && items[len(items)-1].IsSeparator() {
			items = items[:len(items)-1]
		}
		m.Items = items
		out = append(out, m)
	}
	return out
}
