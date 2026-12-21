package ui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
)

// Farbschema je Verbindung oder Ordner (Idee aus Netrix): Ist ein Tab vorn,
// dessen Verbindung (oder einer ihrer Ordner) ein eigenes Farbschema hat,
// zeigt die ganze Oberfläche dieses Schema, z. B. Produktivserver immer in
// „Rot“. Im Manager und in anderen Tabs gilt wieder das normale Schema.

// connTheme: wirksames Farbschema einer Verbindung ("" = das normale).
func (a *App) connTheme(c domain.Connection) (name, from string) {
	if c.ID != "" {
		if cur, ok := a.st.Connection(c.ID); ok {
			c = cur
		}
	}
	if c.Theme != "" {
		return c.Theme, ""
	}
	return a.st.FolderTheme(c.Group)
}

// syncTabTheme (vor jedem Bild): eigenes Schema des vorderen Tabs an/aus.
func (a *App) syncTabTheme() {
	want := ""
	if a.scr == scrTerminal {
		if s := a.current(); s != nil {
			want, _ = a.connTheme(s.conn)
		}
	}
	if want == a.tabTheme {
		return
	}
	a.tabTheme = want
	if want == "" {
		a.lookSig = ""
		a.applyLook()
		return
	}
	t := ThemeByName(want)
	activeTheme = t
	themeGen++
	a.setStyles(t)
	a.tabTheme = want
}

// themeChoices: Liste für die Auswahl, „wie sonst“ zuerst.
func themeChoices(inherit string) []pickItem {
	items := []pickItem{{value: "", label: i18n.T("Kein eigenes Farbschema"), detail: inherit}}
	for _, t := range Themes {
		items = append(items, pickItem{value: t.Name, label: i18n.T(t.Label), detail: i18n.T(themeGroup(t))})
	}
	return items
}

// openConnTheme: Farbschema für eine Verbindung wählen.
func (a *App) openConnTheme(c domain.Connection) tea.Cmd {
	inherit := i18n.T("wie überall")
	if t, from := a.st.FolderTheme(c.Group); t != "" {
		inherit = i18n.F("wie Ordner %s: %s", from, i18n.T(ThemeByName(t).Label))
	}
	return a.openPicker(newPicker(i18n.F("Farbschema für %s", c.Alias), i18n.T("Farbschema suchen"), themeChoices(inherit), c.Theme, func(it pickItem) tea.Cmd {
		cur, ok := a.st.Connection(c.ID)
		if !ok {
			return nil
		}
		cur.Theme = it.value
		if _, err := a.st.UpsertConnection(cur); err != nil {
			a.flashErr(humanErr(err))
			return nil
		}
		for _, s := range a.sessions {
			if s.conn.ID == c.ID {
				s.conn.Theme = it.value
			}
		}
		a.flash(i18n.F("Farbschema für %s: %s", c.Alias, it.label))
		return nil
	}))
}

// openFolderTheme: Farbschema für einen Ordner wählen.
func (a *App) openFolderTheme(path string) tea.Cmd {
	cur := ""
	for _, f := range a.st.Folders() {
		if f.Path == domain.NormPath(path) {
			cur = f.Theme
		}
	}
	inherit := i18n.T("wie überall")
	if t, from := a.st.FolderTheme(domain.PathParent(path)); t != "" {
		inherit = i18n.F("wie Ordner %s: %s", from, i18n.T(ThemeByName(t).Label))
	}
	return a.openPicker(newPicker(i18n.F("Farbschema für Ordner %s", path), i18n.T("Farbschema suchen"), themeChoices(inherit), cur, func(it pickItem) tea.Cmd {
		if err := a.st.SetFolderTheme(path, it.value); err != nil {
			a.flashErr(humanErr(err))
			return nil
		}
		a.flash(i18n.F("Farbschema für Ordner %s: %s", path, it.label))
		return nil
	}))
}

// connThemeHint: kurzer Hinweis in der Palette (wirksames eigenes Schema).
func (a *App) connThemeHint(c domain.Connection) string {
	if t, _ := a.connTheme(c); t != "" {
		return i18n.T(ThemeByName(t).Label)
	}
	return ""
}
