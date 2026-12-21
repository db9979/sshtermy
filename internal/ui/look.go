package ui

import (
	"encoding/json"
	"fmt"
	"github.com/db9979/sshtermy/internal/gfx"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
)

// Aussehen (Theme, Symbole) und eigene Tastenkürzel. Alles liegt in den
// Einstellungen und wird mit dem Sync auf andere Rechner übertragen.

// fontHint: Die Schriftgröße gehört dem Terminalfenster, nicht dem Programm
// darin; ein TUI kann sie nicht ändern.
func fontHint() string {
	return i18n.T("Schriftgröße: Strg + Plus/Minus im Terminalfenster (macOS: ⌘ + / −)")
}

// setStyles: Farben des Themes, Knöpfe in Dialogen werden klickbar.
func (a *App) setStyles(t Theme) {
	a.s = NewStyles(t)
	a.s.zoneKey = a.keyZone
	keyCapStyle = a.s.Key // Tasten im Fließtext (keytext.go)
	a.styleGen++          // gemerkte Terminalbilder (termView) sind veraltet
}

// applyLook übernimmt Theme und Tasten aus den Einstellungen.
// themeGen zählt Theme-Wechsel; Eingabefelder, die länger leben, holen
// damit ihre Farben nach (aiInput.restyle).
var themeGen int

func (a *App) applyLook() {
	a.applyLang()
	set := a.st.Settings()
	_ = syncIntroFile(a.st.Dir, set.Intro)
	accessible = set.Accessible
	motionSetting = set.Motion
	setFrames(set.Frames)
	gfx.SetOff(set.NoWindowGfx) // echte Grafik im eigenen Fenster (wingfx.go)
	gfx.SetProseOff(!set.WindowProse)
	iconWide = gfx.On() // Symbole mit freier Zelle dahinter (icons.go)
	sig, _ := json.Marshal([]any{set.Theme, set.Keys, set.KeysOS, set.KeysHere, set.Colors, set.Icons, set.NerdFont, set.Frames})
	if string(sig) == a.lookSig {
		return
	}
	first := a.lookSig == ""
	a.lookSig = string(sig)
	t := themeOf(set)
	if iconChoice != set.IconsNow() && set.Icons == iconNerd && set.NerdFont == "nein" && !first {
		// Nerd-Font-Symbole kamen per Sync von einem anderen Rechner.
		a.flash(i18n.T("Nerd-Font-Symbole sind auf einem anderen Rechner an; hier erst nach der Probe (Einstellungen › Symbole)"))
	}
	iconChoice = set.IconsNow()
	iconSet = effectiveIcons(iconChoice, gfx.Available())
	activeTheme = t
	themeGen++
	a.setStyles(t)
	a.tabTheme = "" // eigenes Farbschema des Tabs kommt beim nächsten Bild wieder (conntheme.go)
	a.keys = newKeymap(set.KeysNow())
	activeKeys = a.keys
	// Felder, die schon existieren, bekommen die neuen Farben.
	a.mgr.search.SetStyles(inputStyles(t))
	for _, s := range a.sessions {
		s.search.in.SetStyles(inputStyles(t))
	}
}

func (a *App) setTheme(name string) tea.Cmd {
	if err := a.st.UpdateSettings(func(s *domain.Settings) { s.Theme = name }); err != nil {
		a.flashErr(humanErr(err))
		return nil
	}
	a.applyLook()
	a.flash(i18n.T("Aussehen: ") + i18n.T(ThemeByName(name).Label) + " · " + fontHint())
	return nil
}

// ---------------------------------------------------------------- Tasten-Editor

type keyEditor struct {
	sel       int
	capturing bool
	scope     domain.Scope // wofür neue Tasten gelten (Keys, KeysOS, KeysHere)
	err       string
}

func (a *App) openKeys() tea.Cmd {
	a.keyEd = keyEditor{}
	a.returnToTerminal = a.scr == scrTerminal // aus der Palette im Terminal: dorthin zurück
	a.scr = scrKeys
	return nil
}

// managerLetters: Tasten, die der Manager selbst braucht.
var managerLetters = "nedtsy/jkqlp*" // q: Zurück in allen Unteransichten, im Manager bewusst frei

func (a *App) setKey(id action, key string) error {
	d := defOf(id)
	if key != "" {
		if why := reservedKey(key); why != "" && !(d.area == "Manager" && len([]rune(key)) == 1) {
			return fmt.Errorf("%s %s", keyLabel(key), why)
		}
		if d.area == "Manager" && len([]rune(key)) == 1 && strings.Contains(managerLetters, key) {
			return fmt.Errorf(i18n.T("%s ist im Manager schon belegt"), key)
		}
	}
	scope := a.keyEd.scope
	set := a.st.Settings()
	osk := domain.ThisOS()
	src := set.Keys
	switch scope {
	case domain.ScopeOS:
		src = set.KeysOS[osk]
	case domain.ScopeHere:
		src = set.KeysHere
	}
	over := map[string]string{}
	for k, v := range src {
		over[k] = v
	}
	delete(over, string(id))
	// nur hier bzw. je System: auch die Standardtaste merken, sie geht dann
	// vor einer geänderten Taste für alle Rechner
	if key != "" && (scope != domain.ScopeAll || !(len(d.def) == 1 && d.def[0] == key)) {
		over[string(id)] = key
	}
	if len(over) == 0 {
		over = nil
	}
	if err := a.st.UpdateSettings(func(s *domain.Settings) { setScopedKeys(s, scope, over) }); err != nil {
		return err
	}
	a.applyLook()
	return nil
}

func (a *App) keysKeys() [][2]string {
	if a.keyEd.capturing {
		return [][2]string{{i18n.T("neue Taste"), i18n.T("drücken")}, {"Esc", i18n.T("abbrechen")}}
	}
	where := scopeLabel(a.keyEd.scope.Next())
	return [][2]string{{"⏎", i18n.T("neu belegen")}, {i18n.T("Entf"), i18n.T("Standard")}, {"l", where}, {"r", i18n.T("alle zurücksetzen")}, {"Esc", i18n.T("zurück")}}
}

func (a *App) updateKeys(msg tea.Msg) tea.Cmd {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	e := &a.keyEd
	key := k.String()
	if e.capturing {
		e.capturing = false
		if key == "esc" {
			e.err = ""
			return nil
		}
		id := actionDefs[e.sel].id
		if err := a.setKey(id, key); err != nil {
			e.err = err.Error()
			return nil
		}
		e.err = ""
		if other, ok := a.keys.conflicts()[id]; ok {
			e.err = i18n.T("Achtung: ") + keyLabel(key) + i18n.T(" ist auch „") + i18n.T(defOf(other).label) + i18n.T("“")
		} else if ctrlLetter(key) && defOf(id).area == "Terminal" {
			e.err = fmt.Sprintf(i18n.T("Hinweis: %s nutzt auch die Shell (readline); in vim, nano, less geht die Taste ans Programm"), keyLabel(key))
		}
		return nil
	}
	switch key {
	case "esc", "q":
		a.scr = scrManager
		if a.returnToTerminal {
			a.scr, a.returnToTerminal = scrTerminal, false
		}
	case "up", "k":
		e.sel = max(0, e.sel-1)
	case "down", "j":
		e.sel = min(len(actionDefs)-1, e.sel+1)
	case "enter":
		e.capturing, e.err = true, ""
	case "l":
		e.scope, e.err = e.scope.Next(), ""
	case "delete", "backspace":
		if err := a.setKey(actionDefs[e.sel].id, ""); err != nil {
			e.err = err.Error()
		}
	case "r":
		q := i18n.T("Alle Tastenkürzel auf Standard zurücksetzen?")
		switch e.scope {
		case domain.ScopeHere:
			q = i18n.T("Eigene Tasten dieses Rechners entfernen? Dann gilt die Belegung aus dem Sync.")
		case domain.ScopeOS:
			q = i18n.T("Eigene Tasten für ") + scopeLabel(domain.ScopeOS) + i18n.T(" entfernen? Dann gilt die Belegung für alle Rechner.")
		}
		scope := e.scope
		a.modal = confirmModal(i18n.T("Tastenkürzel"), q, func() tea.Cmd {
			if err := a.st.UpdateSettings(func(s *domain.Settings) { setScopedKeys(s, scope, nil) }); err != nil {
				a.flashErr(humanErr(err))
			}
			a.applyLook()
			return nil
		})
	}
	return nil
}

func (a *App) viewKeys() string {
	s := a.s
	e := &a.keyEd
	var lines []string
	selLine := 0
	conf := a.keys.conflicts()
	hereKeys := a.st.Settings().KeysHere
	osKeys := a.st.Settings().KeysOS[domain.ThisOS()]
	// Spalte so breit wie die längste Bezeichnung (höchstens 45 und nicht
	// mehr als das halbe Fenster), sonst rutschte die Taste aus der Spalte.
	colW := 10
	for _, d := range actionDefs {
		colW = max(colW, ansi.StringWidth(i18n.T(d.label)))
	}
	colW = min(colW, 45, max(10, a.w/2))
	area := ""
	for i, d := range actionDefs {
		if d.area != area {
			area = d.area
			lines = append(lines, s.Muted.Render(" "+strings.ToUpper(i18n.T(area))))
		}
		cur := a.keys.label(d.id)
		if len(a.keys.keys[d.id]) > 1 {
			cur += " / " + keyLabel(a.keys.keys[d.id][1])
		}
		mark := ""
		if _, ok := hereKeys[string(d.id)]; ok {
			mark = s.Warn.Render(i18n.T(" ◆ nur hier")) + s.Muted.Render(i18n.T(" Standard: ")) + keyCapStyle.Render(keyLabel(d.def[0]))
		} else if _, ok := osKeys[string(d.id)]; ok {
			mark = s.AI.Render(" ◇ "+domain.OSLabel(domain.ThisOS())) + s.Muted.Render(i18n.T(" Standard: ")) + keyCapStyle.Render(keyLabel(d.def[0]))
		} else if _, ok := a.keys.overrides()[string(d.id)]; ok {
			mark = s.AI.Render(" ●") + s.Muted.Render(i18n.T(" Standard: ")) + keyCapStyle.Render(keyLabel(d.def[0]))
		}
		if o, ok := conf[d.id]; ok {
			mark += s.Danger.Render(i18n.T(" ▲ auch „") + i18n.T(defOf(o).label) + i18n.T("“"))
		}
		keyTxt := s.Key.Render(cur)
		if i == e.sel && e.capturing {
			keyTxt = s.BadgeAI.Render(i18n.T("Taste drücken …"))
		}
		line := " " + padRight(ansi.Truncate(i18n.T(d.label), colW, "…"), colW) + " "
		if i == e.sel {
			line = s.Selected.Render("▸"+line[1:]) + keyTxt + mark
		} else {
			line = s.Text.Render(line) + keyTxt + mark
		}
		i := i
		if i == e.sel {
			selLine = len(lines)
		}
		lines = append(lines, a.z.Click(line, func(_ tea.Mouse, double bool) tea.Cmd {
			e.sel = i
			if double {
				e.capturing = true
			}
			return nil
		}))
	}
	var b strings.Builder
	scope := keyText(s.Muted, i18n.T("   ⏎/Doppelklick belegt neu · gilt auf allen Rechnern · l = ")+scopeLabel(domain.ScopeOS))
	switch e.scope {
	case domain.ScopeOS:
		scope = s.AI.Render(i18n.T("   ◇ neue Tasten gelten für ")+scopeLabel(domain.ScopeOS)) + keyText(s.Muted, i18n.T(" · l = nur dieser Rechner"))
	case domain.ScopeHere:
		scope = s.Warn.Render(i18n.T("   ◆ neue Tasten gelten nur auf diesem Rechner")) + keyText(s.Muted, i18n.T(" · l = wieder alle Rechner"))
	}
	b.WriteString(s.screenHead(titleIconAs("▪", "keys"), i18n.T("Tastenkürzel anpassen"), "") + scope + "\n\n")
	rows := max(5, a.h-2-2-4)
	start := 0
	if selLine >= rows {
		start = selLine - rows + 1
	}
	end := min(len(lines), start+rows)
	vis := append([]string(nil), lines[start:end]...)
	if start > 0 && selLine > start {
		vis[0] = s.moreLine(" ", true)
	}
	if end < len(lines) && selLine < end-1 {
		vis[len(vis)-1] = s.moreLine(" ", false)
	}
	b.WriteString(strings.Join(vis, "\n") + "\n\n")
	if e.err != "" {
		b.WriteString(" " + s.Danger.Render(e.err) + "\n")
	}
	b.WriteString(keyText(s.Muted, i18n.T(" Alt+⏎ ist gesperrt: Windows Terminal schaltet damit auf Vollbild.\n ")+fontHint()))
	return b.String()
}

// setScopedKeys: eigene Tasten einer Ebene setzen (nil = Ebene leeren).
func setScopedKeys(s *domain.Settings, scope domain.Scope, keys map[string]string) {
	switch scope {
	case domain.ScopeHere:
		s.KeysHere = keys
	case domain.ScopeOS:
		osk := domain.ThisOS()
		next := map[string]map[string]string{} // neue Karte: Kopien der Einstellungen teilen die alte
		for k, v := range s.KeysOS {
			next[k] = v
		}
		delete(next, osk)
		if keys != nil {
			next[osk] = keys
		}
		s.KeysOS = next
		if len(next) == 0 {
			s.KeysOS = nil
		}
	default:
		s.Keys = keys
	}
}
