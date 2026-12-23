package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/appmenu"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/version"
)

// Menüleiste der Mac-App (internal/gui zeigt sie oben am Bildschirm).
// Einträge mit einer Taste aus der Belegung zeigen sie als Mac-Kürzel
// (Alt = ⌘) und reichen sie beim Drücken unverändert weiter: Menü und
// Tastatur tun also immer dasselbe. Ein Klick schickt appmenu.Msg; was hier
// keinen eigenen Fall hat, löst die Taste der Aktion aus.

// Adressen für das Hilfe-Menü
const (
	siteURL    = "https://db9979.github.io/sshtermy/"
	issuesURL  = "https://github.com/db9979/sshtermy/issues/new"
	handoutDE  = siteURL + "handout/sshtermy-kurzreferenz-de.pdf"
	handoutEN  = siteURL + "handout/sshtermy-quickref-en.pdf"
	menuIDSite = "site"
)

// MacMenu: die Menüleiste in der aktuellen Sprache und Tastenbelegung.
func (a *App) MacMenu() []appmenu.Menu {
	key := func(id action) string {
		if ks := a.keys.keys[id]; len(ks) > 0 {
			return ks[0]
		}
		return ""
	}
	act := func(id action, title string) appmenu.Item {
		return appmenu.Item{ID: string(id), Title: i18n.T(title), Key: key(id)}
	}
	click := func(id, title string) appmenu.Item { return appmenu.Item{ID: id, Title: i18n.T(title)} }
	role := func(r, title string) appmenu.Item { return appmenu.Item{Role: r, Title: title} }
	sep := appmenu.Separator()
	name := version.Name
	// Standardbegriffe der Mac-Menüs, wie macOS sie in der Sprache nennt
	// (nicht über den Katalog: dort heißt „Ablage“ z. B. „Storage“).
	mac := func(de, en string, a ...any) string {
		s := de
		if i18n.English() {
			s = en
		}
		if len(a) > 0 {
			s = fmt.Sprintf(s, a...)
		}
		return s
	}
	return []appmenu.Menu{
		{Title: name, Role: appmenu.MenuApp, Items: []appmenu.Item{
			act(actAbout, "Über sshTermy und Update"),
			sep,
			{ID: "settings", Title: i18n.T("Einstellungen …"), Fixed: "cmd+,"},
			click(string(actKeys), "Tastenkürzel anpassen …"),
			click(string(actNextLook), "Farbschema …"),
			sep,
			role(appmenu.RoleServices, mac("Dienste", "Services")),
			sep,
			role(appmenu.RoleHide, mac("%s ausblenden", "Hide %s", name)),
			role(appmenu.RoleHideOthers, mac("Andere ausblenden", "Hide Others")),
			role(appmenu.RoleShowAll, mac("Alle einblenden", "Show All")),
			sep,
			role(appmenu.RoleQuit, mac("%s beenden", "Quit %s", name)),
		}},
		{Title: mac("Ablage", "File"), Items: []appmenu.Item{
			act(actNewTab, "Neuer Tab"),
			act(actLocal, "Lokale Shell"),
			act(actManager, "Verbindungen (Manager)"),
			sep,
			click(string(actImport), "Verbindungen importieren …"),
			click(string(actSSHKey), "SSH-Schlüssel erzeugen / übertragen …"),
			sep,
			act(actFiles, "Dateien (SFTP)"),
			act(actTunnels, "Tunnel"),
			act(actHost, "Host-Übersicht"),
			act(actDesktop, "Desktop öffnen (RDP/VNC)"),
			act(actVSCode, "In VS Code öffnen"),
			sep,
			act(actCloseTab, "Tab schließen"),
		}},
		{Title: mac("Bearbeiten", "Edit"), Items: []appmenu.Item{
			role(appmenu.RolePaste, mac("Einsetzen", "Paste")),
			act(actClipHist, "Zwischenablage-Verlauf …"),
			act(actCopyMode, "Markieren per Tastatur"),
			sep,
			act(actSearch, "Im Verlauf suchen"),
			act(actSearchAll, "In allen Tabs suchen"),
			act(actCmdList, "Befehle dieses Tabs"),
			sep,
			act(actClearScreen, "Bildschirm leeren"),
		}},
		{Title: mac("Darstellung", "View"), Items: []appmenu.Item{
			role(appmenu.RoleFontBigger, mac("Schrift größer", "Bigger")),
			role(appmenu.RoleFontSmaller, mac("Schrift kleiner", "Smaller")),
			role(appmenu.RoleFontReset, mac("Originalgröße", "Actual Size")),
			sep,
			act(actSplit, "Ansicht teilen …"),
			act(actZoom, "Bereich zoomen / zurück"),
			act(actSyncInput, "Eingabe an alle Bereiche"),
			sep,
			act(actCheat, "Tastenzeile erklären"),
			sep,
			role(appmenu.RoleFullscreen, mac("Vollbild ein/aus", "Toggle Full Screen")),
		}},
		{Title: mac("KI", "AI"), Items: []appmenu.Item{
			act(actGoal, "Ziel-Modus"),
			act(actAsk, "KI fragen"),
			act(actWish, "Satz am Prompt wird zum Befehl"),
			act(actExplain, "Befehl erklären"),
			sep,
			act(actCompanion, "KI-Begleiter"),
			act(actCompanionBar, "Begleiter-Leiste"),
			act(actVorgang, "Vorgang über mehrere Fenster"),
			act(actLogScan, "Log-Blick"),
		}},
		{Title: mac("Fenster", "Window"), Role: appmenu.MenuWindow, Items: []appmenu.Item{
			role(appmenu.RoleMinimize, mac("Im Dock ablegen", "Minimize")),
			role(appmenu.RoleZoom, mac("Zoomen", "Zoom")),
			sep,
			act(actPrevTab, "Tab zurück"),
			act(actNextTab, "Tab vor"),
			act(actTabList, "Alle Tabs …"),
			act(actNextNotice, "Zum Tab, der sich gemeldet hat"),
			act(actOverview, "Übersicht: wartet, läuft, zuletzt …"),
			sep,
			act(actDetach, "Tab in eigenes Fenster / zurückholen"),
			sep,
			role(appmenu.RoleFront, mac("Alle nach vorne bringen", "Bring All to Front")),
		}},
		{Title: mac("Hilfe", "Help"), Role: appmenu.MenuHelp, Items: []appmenu.Item{
			act(actHelp, "sshTermy-Hilfe"),
			click(string(actPalette), "Befehlspalette"),
			click("changelog", "Was ist neu"),
			sep,
			click("handout", "Kurzreferenz (PDF)"),
			click(menuIDSite, "Webseite"),
			click("issue", "Problem melden …"),
		}},
	}
}

// SetMenuHook: das Fenster bekommt die Menüleiste neu, sobald sich Sprache
// oder Tastenbelegung ändern.
func (a *App) SetMenuHook(f func([]appmenu.Menu)) {
	a.menuHook = f
	a.publishMenu()
}

func (a *App) publishMenu() {
	if a.menuHook == nil {
		return
	}
	m := a.MacMenu()
	sig := fmt.Sprint(m)
	if sig == a.menuSig {
		return
	}
	a.menuSig = sig
	a.menuHook(m)
}

// menuMsg: Eintrag der Menüleiste angeklickt.
func (a *App) menuMsg(id string) tea.Cmd {
	if a.scr == scrUnlock || a.lock != nil || a.intro != nil {
		return nil // gesperrt: das Menü öffnet nichts
	}
	switch id {
	case "handout":
		if i18n.English() {
			return a.openURL(handoutEN)
		}
		return a.openURL(handoutDE)
	case menuIDSite:
		return a.openURL(siteURL)
	case "issue":
		return a.openURL(issuesURL)
	}
	// Ein offener Dialog bleibt Herr der Lage (Rückfrage, Gefahr …): dann
	// verhält sich der Eintrag wie seine Taste.
	busy := a.modal != nil || a.pick != nil
	if !busy {
		a.pal = nil
		switch id {
		case "settings":
			cmd := a.openPalette()
			a.pal.menu = "settings"
			return cmd
		case string(actPalette):
			return a.openPalette()
		case string(actAbout):
			a.modal = a.aboutModal()
			return nil
		case string(actHelp):
			a.modal = a.helpModal()
			return nil
		case "changelog":
			a.modal = a.changelogModal(nil)
			return nil
		case string(actNewTab):
			return a.openNewTab()
		case string(actLocal):
			return a.openLocal("")
		case string(actOverview):
			if a.scr == scrTerminal || a.scr == scrManager {
				return a.openOverview()
			}
		case string(actManager):
			if a.scr == scrTerminal || a.scr == scrManager {
				a.scr = scrManager
				return nil
			}
		case string(actKeys), string(actNextLook), string(actImport), string(actSSHKey):
			// Tasten des Managers: dorthin wechseln und auslösen
			if a.scr == scrTerminal || a.scr == scrManager {
				a.scr = scrManager
				if ks := a.keys.keys[action(id)]; len(ks) > 0 {
					return pressKey(ks[0])
				}
			}
			return nil
		}
	}
	if ks := a.keys.keys[action(id)]; len(ks) > 0 {
		return pressKey(ks[0])
	}
	return nil
}
