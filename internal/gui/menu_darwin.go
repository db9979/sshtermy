//go:build darwin

package gui

import (
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/db9979/sshtermy/internal/appmenu"
)

// Echte Mac-Menüleiste über die Objective-C-Laufzeit (purego, ohne cgo).
// Ebiten legt beim Start eine schlichte Leiste an (Über, Ausblenden,
// Beenden, Fenster); setNativeMenu ersetzt sie durch die von sshTermy.
// AppKit verlangt den Hauptthread: Aufbau per
// performSelectorOnMainThread, Klicks kommen dort an und gehen über
// menuEvents an die Ebiten-Goroutine.

var (
	menuMu      sync.Mutex
	menuPending []appmenu.Menu
	menuItems   []appmenu.Item // Index = Tag des NSMenuItem (nur Hauptthread)

	menuOnce   sync.Once
	menuTarget objc.ID

	selAlloc           = objc.RegisterName("alloc")
	selInit            = objc.RegisterName("init")
	selRelease         = objc.RegisterName("release")
	selInitWithUTF8    = objc.RegisterName("initWithUTF8String:")
	selInitWithTitle   = objc.RegisterName("initWithTitle:")
	selInitItem        = objc.RegisterName("initWithTitle:action:keyEquivalent:")
	selAddItem         = objc.RegisterName("addItem:")
	selSeparatorItem   = objc.RegisterName("separatorItem")
	selSetSubmenu      = objc.RegisterName("setSubmenu:")
	selSetTarget       = objc.RegisterName("setTarget:")
	selSetTag          = objc.RegisterName("setTag:")
	selTag             = objc.RegisterName("tag")
	selSetModMask      = objc.RegisterName("setKeyEquivalentModifierMask:")
	selShared          = objc.RegisterName("sharedApplication")
	selSetMainMenu     = objc.RegisterName("setMainMenu:")
	selSetServicesMenu = objc.RegisterName("setServicesMenu:")
	selSetWindowsMenu  = objc.RegisterName("setWindowsMenu:")
	selSetHelpMenu     = objc.RegisterName("setHelpMenu:")
	selCurrentEvent    = objc.RegisterName("currentEvent")
	selType            = objc.RegisterName("type")
	selPerformMain     = objc.RegisterName("performSelectorOnMainThread:withObject:waitUntilDone:")
	selMenuAction      = objc.RegisterName("sshtermyMenuAction:")
	selMenuRebuild     = objc.RegisterName("sshtermyRebuild:")
)

// eingebaute Funktionen: Standard-Selektoren an die Responder-Kette
var roleSelectors = map[string]string{
	appmenu.RoleHide:       "hide:",
	appmenu.RoleHideOthers: "hideOtherApplications:",
	appmenu.RoleShowAll:    "unhideAllApplications:",
	appmenu.RoleQuit:       "terminate:", // Ebiten meldet das als Schließen → Rückfrage
	appmenu.RoleMinimize:   "performMiniaturize:",
	appmenu.RoleZoom:       "performZoom:",
	appmenu.RoleFront:      "arrangeInFront:",
}

const nsEventTypeKeyDown = 10

func storeMenu(menus []appmenu.Menu) {
	menuMu.Lock()
	menuPending = menus
	menuMu.Unlock()
}

func applyMenu() {
	menuMu.Lock()
	empty := len(menuPending) == 0
	menuMu.Unlock()
	if empty {
		return
	}
	menuOnce.Do(registerMenuTarget)
	if menuTarget == 0 {
		return
	}
	menuTarget.Send(selPerformMain, selMenuRebuild, objc.ID(0), false)
}

func registerMenuTarget() {
	cls, err := objc.RegisterClass("SSHTermyMenuTarget", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: selMenuAction, Fn: menuAction},
		{Cmd: selMenuRebuild, Fn: menuRebuild},
	})
	if err != nil {
		return
	}
	menuTarget = objc.ID(cls).Send(selAlloc).Send(selInit)
}

func menuAction(_ objc.ID, _ objc.SEL, sender objc.ID) {
	tag := int(sender.Send(selTag))
	if tag < 0 || tag >= len(menuItems) {
		return
	}
	byKey := false
	if ev := objc.ID(objc.GetClass("NSApplication")).Send(selShared).Send(selCurrentEvent); ev != 0 {
		byKey = uint(ev.Send(selType)) == nsEventTypeKeyDown
	}
	postMenuEvent(menuEvent{item: menuItems[tag], byKey: byKey})
}

func postMenuEvent(ev menuEvent) {
	select {
	case menuEvents <- ev:
	default:
	}
}

func nsString(s string) objc.ID {
	return objc.ID(objc.GetClass("NSString")).Send(selAlloc).Send(selInitWithUTF8, s)
}

func menuRebuild(_ objc.ID, _ objc.SEL, _ objc.ID) {
	menuMu.Lock()
	menus := menuPending
	menuMu.Unlock()
	if len(menus) == 0 {
		return
	}
	app := objc.ID(objc.GetClass("NSApplication")).Send(selShared)
	clsMenu := objc.ID(objc.GetClass("NSMenu"))
	clsItem := objc.ID(objc.GetClass("NSMenuItem"))

	var items []appmenu.Item
	var strs []objc.ID
	str := func(s string) objc.ID {
		id := nsString(s)
		strs = append(strs, id)
		return id
	}
	bar := clsMenu.Send(selAlloc).Send(selInit)
	for _, m := range menus {
		top := clsItem.Send(selAlloc).Send(selInitItem, str(m.Title), objc.SEL(0), str(""))
		sub := clsMenu.Send(selAlloc).Send(selInitWithTitle, str(m.Title))
		for _, it := range m.Items {
			if it.IsSeparator() {
				sub.Send(selAddItem, clsItem.Send(selSeparatorItem))
				continue
			}
			if it.Role == appmenu.RoleServices {
				svc := clsMenu.Send(selAlloc).Send(selInitWithTitle, str(it.Title))
				mi := clsItem.Send(selAlloc).Send(selInitItem, str(it.Title), objc.SEL(0), str(""))
				mi.Send(selSetSubmenu, svc)
				sub.Send(selAddItem, mi)
				app.Send(selSetServicesMenu, svc)
				mi.Send(selRelease)
				svc.Send(selRelease)
				continue
			}
			char, mods := "", uint(0)
			if k, _ := it.Shortcut(); k != "" {
				if c, m, ok := appmenu.Equivalent(k); ok {
					char, mods = c, m
				}
			}
			action, target := selMenuAction, menuTarget
			if s, ok := roleSelectors[it.Role]; ok {
				action, target = objc.RegisterName(s), 0
			}
			mi := clsItem.Send(selAlloc).Send(selInitItem, str(it.Title), action, str(char))
			mi.Send(selSetModMask, uintptr(mods))
			if target != 0 {
				mi.Send(selSetTarget, target)
				mi.Send(selSetTag, len(items))
				items = append(items, it)
			}
			sub.Send(selAddItem, mi)
			mi.Send(selRelease)
		}
		top.Send(selSetSubmenu, sub)
		bar.Send(selAddItem, top)
		switch m.Role {
		case appmenu.MenuWindow:
			app.Send(selSetWindowsMenu, sub)
		case appmenu.MenuHelp:
			app.Send(selSetHelpMenu, sub)
		}
		sub.Send(selRelease)
		top.Send(selRelease)
	}
	menuItems = items
	app.Send(selSetMainMenu, bar)
	bar.Send(selRelease)
	for _, s := range strs {
		s.Send(selRelease)
	}
}
