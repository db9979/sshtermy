package ui

import (
	"strconv"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/i18n"
)

// Frei belegbare Tastenkürzel. Jede Aktion hat Standardtasten; in den
// Einstellungen (Settings.Keys) lässt sich pro Aktion eine eigene Taste
// hinterlegen, die dann die Standardtasten ersetzt.
//
// Standard ohne Alt+⏎: Windows Terminal schaltet damit in den Vollbildmodus,
// die Taste kommt bei sshTermy gar nicht an.

type action string

const (
	actPalette   action = "palette"
	actHelp      action = "help"
	actAbout     action = "about"
	actQuit      action = "quit"
	actUndo      action = "undo"
	actGoal      action = "goal"
	actAsk       action = "ask"
	actTunnels   action = "tunnels"
	actFiles     action = "files"
	actHost      action = "host"
	actPrevTab   action = "prev_tab"
	actNextTab   action = "next_tab"
	actManager   action = "manager"
	actChip1     action = "chip1"
	actChip2     action = "chip2"
	actChip3     action = "chip3"
	actChip4     action = "chip4"
	actNewline   action = "newline"
	actImport    action = "import"
	actKeys      action = "keys"
	actNextLook  action = "theme"
	actCheat     action = "cheat"
	actQuickEdit action = "quick_edit"
	actQuickMenu action = "quick_menu"
	actSSHKey    action = "ssh_key"

	// Ordner im Manager
	actFolderNew    action = "folder_new"
	actRename       action = "rename"
	actMoveTo       action = "move_to"
	actMoveUp       action = "move_up"
	actMoveDown     action = "move_down"
	actTagFilter    action = "tag_filter"
	actFoldAll      action = "fold_all"
	actUnfoldAll    action = "unfold_all"
	actBroadcast    action = "broadcast"
	actScan         action = "scan"
	actSplit        action = "split"
	actSearch       action = "search"
	actDetach       action = "detach"
	actSyncInput    action = "syncinput"
	actNewTab       action = "new_tab"
	actCloseTab     action = "close_tab"
	actTabList      action = "tab_list"
	actSearchAll    action = "search_all"
	actLocal        action = "local_shell"
	actRPG          action = "rpg"
	actZoom         action = "zoom"
	actGrowLeft     action = "pane_left"
	actGrowRight    action = "pane_right"
	actGrowUp       action = "pane_up"
	actGrowDown     action = "pane_down"
	actWorkspace    action = "workspaces"
	actFolderGrid   action = "folder_grid"
	actSchedule     action = "schedules"
	actCompanion    action = "companion"
	actCompanionBar action = "companion_bar"
	actLogScan      action = "log_scan"
	actVorgang      action = "vorgang"
	actCmdList      action = "cmd_list"
	actPrevCmd      action = "prev_cmd"
	actNextCmd      action = "next_cmd"
	actScrollUp     action = "scroll_up"
	actScrollDown   action = "scroll_down"
	actScrollTop    action = "scroll_top"
	actScrollBottom action = "scroll_bottom"
	actClearScreen  action = "clear_screen"
	actNextNotice   action = "next_notice"
	actCopyMode     action = "copy_mode"
	actClipHist     action = "clip_history"
	actTasks        action = "tasks"
	actTasksTerm    action = "tasks_terminal"
	actWish         action = "wish"        // Satz am Prompt wird zum Befehl (wish.go)
	actExplain      action = "explain_cmd" // Befehl erklären ohne KI (wish.go)
	actOverview     action = "overview"    // Wartet / Läuft / Zuletzt über alle Tabs (overview.go)
	actDesktop      action = "desktop"     // Remotedesktop RDP/VNC (desktop.go)
	actVSCode       action = "vscode"      // In VS Code öffnen (vscodeopen.go)
)

// Schnellbefehle ⇧F1 … ⇧F8 (manche Terminals senden dafür F13 … F20).
var actQuick = [maxQuick]action{"quick1", "quick2", "quick3", "quick4", "quick5", "quick6", "quick7", "quick8"}

type actionDef struct {
	id    action
	label string
	area  string
	def   []string // bubbletea-Tastennamen; die erste wird angezeigt
}

var actionDefs = []actionDef{
	{actPalette, "Befehlspalette", "Überall", []string{"ctrl+space", "ctrl+@"}},
	{actHelp, "Hilfe", "Überall", []string{"f1"}},
	{actManager, "Manager ↔ Terminal", "Überall", []string{"f10"}},
	{actAbout, "Über & Update", "Überall", []string{"f12"}},
	{actCheat, "Tastenzeile erklären an/aus", "Überall", []string{"shift+f9", "f21"}},
	{actQuit, "Beenden", "Überall", []string{"ctrl+q"}},
	{actLocal, "Lokale Shell öffnen", "Überall", []string{"alt+l"}},
	{actOverview, "Übersicht: wartet, läuft, zuletzt (alle Tabs)", "Überall", []string{"alt+b"}},
	{actDesktop, "Desktop öffnen (RDP/VNC)", "Überall", []string{"alt+d"}},
	{actVSCode, "In VS Code öffnen", "Überall", []string{"alt+p"}},
	{actGoal, "Ziel-Modus (Agent)", "Terminal", []string{"f2"}},
	{actAsk, "KI fragen", "Terminal", []string{"f3"}},
	{actCompanion, "KI-Begleiter ‹Stufe›", "Terminal", []string{"alt+k"}},
	{actCompanionBar, "Begleiter-Leiste", "Terminal", []string{"alt+j"}},
	{actVorgang, "Vorgang über mehrere Fenster (KI sieht alle)", "Terminal", []string{"alt+v"}},
	{actTunnels, "Tunnel", "Terminal", []string{"f4"}},
	{actFiles, "Dateien (SFTP)", "Terminal", []string{"f5"}},
	{actHost, "Host-Übersicht", "Terminal", []string{"f6"}},
	{actLogScan, "Log-Blick (Auffälligkeiten in den Logs)", "Terminal", []string{"alt+e"}},
	{actWish, "Satz am Prompt wird zum Befehl", "Terminal", []string{"ctrl+g"}},
	{actExplain, "Befehl erklären (man-Seite, ohne KI)", "Terminal", []string{"alt+h"}},
	{actPrevTab, "Tab zurück", "Terminal", []string{"f7"}},
	{actNextTab, "Tab vor", "Terminal", []string{"f8"}},
	{actNewTab, "Neuer Tab", "Terminal", []string{"alt+n"}},
	{actCloseTab, "Tab schließen", "Terminal", []string{"alt+w"}},
	{actTabList, "Alle Tabs (Liste)", "Terminal", []string{"alt+t"}},
	{actNextNotice, "Zum nächsten Tab, der wartet oder sich gemeldet hat", "Terminal", []string{"alt+g"}},
	{actQuickMenu, "Schnellbefehle (Liste)", "Terminal", []string{"f9"}},
	{actQuick[0], "Schnellbefehl 1", "Terminal", []string{"shift+f1", "f13"}},
	{actQuick[1], "Schnellbefehl 2", "Terminal", []string{"shift+f2", "f14"}},
	{actQuick[2], "Schnellbefehl 3", "Terminal", []string{"shift+f3", "f15"}},
	{actQuick[3], "Schnellbefehl 4", "Terminal", []string{"shift+f4", "f16"}},
	{actQuick[4], "Schnellbefehl 5", "Terminal", []string{"shift+f5", "f17"}},
	{actQuick[5], "Schnellbefehl 6", "Terminal", []string{"shift+f6", "f18"}},
	{actQuick[6], "Schnellbefehl 7", "Terminal", []string{"shift+f7", "f19"}},
	{actQuick[7], "Schnellbefehl 8", "Terminal", []string{"shift+f8", "f20"}},
	{actSearch, "Im Verlauf suchen", "Terminal", []string{"ctrl+f"}},
	{actSearchAll, "In allen Tabs suchen", "Terminal", []string{"alt+s"}},
	{actCmdList, "Befehle dieses Tabs (Ausgabe kopieren, an KI)", "Terminal", []string{"alt+o"}},
	{actScrollUp, "Im Verlauf eine Seite zurückblättern", "Terminal", []string{"shift+pgup"}},
	{actScrollDown, "Im Verlauf eine Seite vorblättern", "Terminal", []string{"shift+pgdown"}},
	{actScrollTop, "Zum Anfang des Verlaufs", "Terminal", []string{"shift+home"}},
	{actScrollBottom, "Zurück nach unten (Ende des Verlaufs)", "Terminal", []string{"shift+end"}},
	{actCopyMode, "Markieren per Tastatur (v, y kopiert)", "Terminal", []string{"alt+c"}},
	{actClipHist, "Zwischenablage-Verlauf (zuletzt Kopiertes einfügen)", "Terminal", []string{"alt+y"}},
	{actTasksTerm, "Aufgaben dieser Verbindung", "Terminal", []string{"alt+a"}},
	{actClearScreen, "Bildschirm und Verlauf leeren (Eingabezeile bleibt)", "Terminal", []string{"alt+x"}},
	{actPrevCmd, "Zum vorigen Befehl springen", "Terminal", []string{"alt+pgup"}},
	{actNextCmd, "Zum nächsten Befehl springen", "Terminal", []string{"alt+pgdown"}},
	{actSplit, "Ansicht teilen (Aufteilung wählen)", "Terminal", []string{"ctrl+t"}},
	{actZoom, "Bereich zoomen / zurück", "Terminal", []string{"alt+z"}},
	{actGrowLeft, "Trennlinie nach links", "Terminal", []string{"alt+shift+left"}},
	{actGrowRight, "Trennlinie nach rechts", "Terminal", []string{"alt+shift+right"}},
	{actGrowUp, "Trennlinie nach oben", "Terminal", []string{"alt+shift+up"}},
	{actGrowDown, "Trennlinie nach unten", "Terminal", []string{"alt+shift+down"}},
	{actDetach, "Tab in eigenes Fenster / zurückholen", "Terminal", []string{"shift+f10", "f22"}},
	{actSyncInput, "Eingabe an alle geteilten Bereiche", "Terminal", []string{"alt+i"}},
	{actChip1, "Folgebefehl 1 einfügen", "Terminal", []string{"alt+1"}},
	{actChip2, "Folgebefehl 2 einfügen", "Terminal", []string{"alt+2"}},
	{actChip3, "Folgebefehl 3 einfügen", "Terminal", []string{"alt+3"}},
	{actChip4, "Folgebefehl 4 einfügen", "Terminal", []string{"alt+4"}},
	{actNewline, "Neue Zeile in KI-Eingabe", "KI-Eingabe", []string{"shift+enter", "ctrl+j"}},
	{actUndo, "Löschen rückgängig machen", "Manager", []string{"ctrl+z"}},
	{actImport, "Verbindungen importieren", "Manager", []string{"i"}},
	{actNextLook, "Farbschema wählen", "Manager", []string{"a"}},
	{actKeys, "Tastenkürzel anpassen", "Manager", []string{"b"}},
	{actQuickEdit, "Schnellbefehle bearbeiten", "Manager", []string{"f9"}},
	{actSSHKey, "SSH-Schlüssel erzeugen / übertragen", "Manager", []string{"c"}},
	{actFolderNew, "Neuer Ordner", "Manager", []string{"o"}},
	{actRename, "Ordner bearbeiten", "Manager", []string{"r"}},
	{actMoveTo, "In Ordner verschieben", "Manager", []string{"v"}},
	{actMoveUp, "Nach oben schieben", "Manager", []string{"shift+up", "alt+up"}},
	{actMoveDown, "Nach unten schieben", "Manager", []string{"shift+down", "alt+down"}},
	{actTagFilter, "Nach Tag filtern", "Manager", []string{"#"}},
	{actFoldAll, "Alle Ordner zuklappen", "Manager", []string{"-"}},
	{actUnfoldAll, "Alle Ordner aufklappen", "Manager", []string{"+"}},
	{actBroadcast, "Broadcast an mehrere Hosts", "Manager", []string{"m"}},
	{actScan, "Netzwerk-Scan", "Manager", []string{"f"}},
	{actWorkspace, "Arbeitsplätze", "Manager", []string{"w"}},
	{actTasks, "Aufgaben der Verbindung bzw. des Ordners", "Manager", []string{"u"}},
	{actFolderGrid, "Ordner als Raster öffnen", "Manager", []string{"g"}},
	{actSchedule, "Zeitpläne (Broadcast/Runbook nach Uhrzeit)", "Manager", []string{"z"}},
}

// hiddenDefs: Tasten, die in keiner Liste, Hilfe oder Kurzreferenz stehen.
// Deimelis ist ein Easter Egg: Alt+R öffnet es, verraten wird das nirgends.
var hiddenDefs = []actionDef{
	{actRPG, "Deimelis", "Überall", []string{"alt+r"}},
}

// hiddenKey: Taste einer versteckten Aktion, die keine sichtbare belegt
// (eine eigene Belegung geht immer vor).
func (km keymap) hiddenKey(id action, key string) bool {
	if !km.is(id, key) {
		return false
	}
	for _, d := range actionDefs {
		if km.is(d.id, key) {
			return false
		}
	}
	return true
}

func defOf(id action) actionDef {
	for _, d := range actionDefs {
		if d.id == id {
			return d
		}
	}
	return actionDef{id: id}
}

// keymap: aktuelle Belegung Aktion → Tasten.
type keymap struct {
	keys map[action][]string
}

func newKeymap(over map[string]string) keymap {
	km := keymap{keys: map[action][]string{}}
	for _, d := range append(actionDefs[:len(actionDefs):len(actionDefs)], hiddenDefs...) {
		km.keys[d.id] = d.def
		if k := strings.TrimSpace(over[string(d.id)]); k != "" {
			km.keys[d.id] = []string{k}
		}
	}
	return km
}

// activeKeys: Belegung für Stellen ohne App-Zugriff (Hilfe, Eingabefelder).
var activeKeys = newKeymap(nil)

func (km keymap) is(id action, key string) bool {
	for _, k := range km.keys[id] {
		if k == key {
			return true
		}
	}
	return false
}

// which: welche Aktion liegt auf der Taste (oder "")?
func (km keymap) which(key string, among ...action) action {
	for _, id := range among {
		if km.is(id, key) {
			return id
		}
	}
	return ""
}

// label: angezeigte Taste der Aktion, z. B. „F2“ oder „Strg+G“.
func (km keymap) label(id action) string {
	ks := km.keys[id]
	if len(ks) == 0 {
		return "—"
	}
	return keyLabel(ks[0])
}

// conflicts: Aktionen, die sich eine Taste teilen (nur im selben oder im
// globalen Bereich ein Problem).
func (km keymap) conflicts() map[action]action {
	out := map[action]action{}
	for i, a := range actionDefs {
		for _, b := range actionDefs[i+1:] {
			if a.area != b.area && a.area != "Überall" && b.area != "Überall" {
				continue
			}
			for _, ka := range km.keys[a.id] {
				if km.is(b.id, ka) {
					out[a.id], out[b.id] = b.id, a.id
				}
			}
		}
	}
	return out
}

// keyLabel macht aus „ctrl+g“ die Anzeige „Strg+G“ (umkehrbar mit keyFromLabel).
func keyLabel(k string) string {
	parts := strings.Split(k, "+")
	if len(parts) > 1 && parts[len(parts)-1] == "" { // „ctrl++“
		parts = append(parts[:len(parts)-2], "+")
	}
	for i, p := range parts {
		if i < len(parts)-1 {
			parts[i] = map[string]string{"ctrl": i18n.T("Strg"), "alt": "Alt", "shift": "Shift", "super": "Super", "meta": "Meta"}[p]
			if parts[i] == "" {
				parts[i] = p
			}
			continue
		}
		switch {
		case p == "enter":
			parts[i] = "⏎"
		case p == "space":
			parts[i] = "Space"
		case p == "esc":
			parts[i] = "Esc"
		case p == "tab":
			parts[i] = "Tab"
		case p == "backspace":
			parts[i] = "Bksp"
		case p == "delete":
			parts[i] = i18n.T("Entf")
		case p == "@":
			parts[i] = "@"
		case p == "up" || p == "down" || p == "left" || p == "right":
			parts[i] = map[string]string{"up": "↑", "down": "↓", "left": "←", "right": "→"}[p]
		case len(p) >= 2 && p[0] == 'f' && p[1] >= '0' && p[1] <= '9':
			parts[i] = strings.ToUpper(p)
		case utf8.RuneCountInString(p) == 1 && i > 0:
			parts[i] = strings.ToUpper(p)
		default:
			parts[i] = p
		}
	}
	return strings.Join(parts, "+")
}

// reservedKey: Tasten, die sich nicht sinnvoll belegen lassen.
func reservedKey(k string) string {
	switch k {
	case "esc", "enter", "tab", "backspace", "up", "down", "left", "right", "space":
		return i18n.T("wird zum Bedienen gebraucht")
	case "alt+enter":
		return i18n.T("Windows Terminal schaltet damit auf Vollbild")
	case "alt+f4":
		return i18n.T("schließt unter Windows das Fenster")
	case "ctrl+c", "ctrl+d", "ctrl+z", "ctrl+v":
		return i18n.T("gehört der Shell bzw. dem Einfügen")
	}
	if utf8.RuneCountInString(k) == 1 {
		return i18n.T("einzelne Zeichen braucht die Shell (nur im Manager sinnvoll)")
	}
	return ""
}

// overrides: nur die Abweichungen vom Standard (für Settings.Keys).
func (km keymap) overrides() map[string]string {
	out := map[string]string{}
	for _, d := range actionDefs {
		ks := km.keys[d.id]
		if len(ks) == 1 && (len(d.def) != 1 || d.def[0] != ks[0]) {
			out[string(d.id)] = ks[0]
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// relabelDefault ersetzt eine Standard-Tastenbeschriftung (Hilfe-Tabelle)
// durch die aktuelle Belegung. Einzelne Buchstaben (Manager-Aktionen) nur
// im Manager-Abschnitt, sonst würde z. B. „i“ im Ziel-Modus umbenannt.
func relabelDefault(lbl string, ctx helpCtx) string {
	switch lbl {
	case "Alt+1…4":
		if activeKeys.label(actChip1) == "Alt+1" && activeKeys.label(actChip4) == "Alt+4" {
			return i18n.T(lbl)
		}
		return activeKeys.label(actChip1) + "…"
	case "F7 / F8":
		return activeKeys.label(actPrevTab) + " / " + activeKeys.label(actNextTab)
	case "⇧⏎ / Strg+J":
		ks := activeKeys.keys[actNewline]
		if len(ks) == 2 && ks[0] == "shift+enter" && ks[1] == "ctrl+j" {
			return i18n.T(lbl) // passt in die Spalte
		}
		if len(ks) == 2 {
			return keyLabel(ks[0]) + " / " + keyLabel(ks[1])
		}
		return activeKeys.label(actNewline)
	}
	for _, d := range actionDefs {
		if d.area == "Manager" && ctx != hcManager {
			continue
		}
		if len(d.def) > 0 && keyLabel(d.def[0]) == i18n.T(lbl) {
			return activeKeys.label(d.id)
		}
	}
	return i18n.T(lbl)
}

// pressNamed: Tastennamen der Keymap mit eigenem Code.
var pressNamed = map[string]rune{
	"enter": tea.KeyEnter, "esc": tea.KeyEscape, "tab": tea.KeyTab, "space": tea.KeySpace,
	"backspace": tea.KeyBackspace, "delete": tea.KeyDelete, "up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft,
	"right": tea.KeyRight, "pgup": tea.KeyPgUp, "pgdown": tea.KeyPgDown, "home": tea.KeyHome, "end": tea.KeyEnd,
}

// keyPressOf: Tastendruck zu einem Tastennamen der Keymap („alt+e“, „f6“,
// „shift+f10“), z. B. um eine Aktion aus Palette oder Hilfe auszulösen.
func keyPressOf(s string) tea.KeyPressMsg {
	var mod tea.KeyMod
	for {
		switch {
		case strings.HasPrefix(s, "ctrl+") && len(s) > 5:
			mod |= tea.ModCtrl
			s = s[5:]
			continue
		case strings.HasPrefix(s, "shift+") && len(s) > 6:
			mod |= tea.ModShift
			s = s[6:]
			continue
		case strings.HasPrefix(s, "alt+") && len(s) > 4:
			mod |= tea.ModAlt
			s = s[4:]
			continue
		}
		break
	}
	if r, ok := pressNamed[s]; ok {
		return tea.KeyPressMsg{Code: r, Mod: mod}
	}
	if n, err := strconv.Atoi(strings.TrimPrefix(s, "f")); err == nil && strings.HasPrefix(s, "f") && n >= 1 && n <= 63 {
		return tea.KeyPressMsg{Code: tea.KeyF1 + rune(n-1), Mod: mod}
	}
	r, _ := utf8.DecodeRuneInString(s)
	k := tea.KeyPressMsg{Code: r, Mod: mod}
	if mod == 0 {
		k.Text = s
	}
	return k
}
