package ui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/i18n"
)

// Rechtsklick-Menü im Manager: dieselben Aktionen wie die Tasten in der
// Fußzeile, nur zum Anklicken. Für Verbindungen und Ordner.

func (a *App) mgrMenu(r mgrRow, x, y int) *modal {
	if r.isFolder() {
		return a.mgrFolderMenu(r, x, y)
	}
	k := a.keys
	c := r.conn
	items := []menuItem{
		{label: i18n.T("Verbinden"), hint: "⏎", run: func() tea.Cmd { return a.connect(c) }},
		{label: i18n.T("Bearbeiten …"), hint: "e", sep: true, run: func() tea.Cmd { return a.openConnForm(c) }},
		{label: i18n.T("In Ordner verschieben …"), hint: k.label(actMoveTo), run: func() tea.Cmd { return a.moveToDialog(r) }},
	}
	if !c.Protocol.Raw() && !c.Protocol.NoHost() {
		items = append(items,
			menuItem{label: i18n.T("Tunnel …"), hint: "t", sep: true, run: func() tea.Cmd { return a.mgrNewTunnel(c) }},
			menuItem{label: i18n.T("SSH-Schlüssel erzeugen / übertragen …"), hint: k.label(actSSHKey), run: func() tea.Cmd { return a.openSSHKeyForm(c) }})
	}
	if deskAvailable(c) {
		items = append(items, menuItem{label: i18n.T("Desktop öffnen (RDP/VNC)"), hint: k.label(actDesktop), sep: true, run: func() tea.Cmd { return a.openDesktop(c) }})
	}
	if vsAvailable(c) {
		items = append(items, menuItem{label: i18n.T("In VS Code öffnen"), hint: k.label(actVSCode), sep: !deskAvailable(c), run: func() tea.Cmd { return a.openVSCode(c, "") }})
	}
	items = append(items, menuItem{label: i18n.T("Schnellbefehle …"), hint: k.label(actQuickEdit), run: func() tea.Cmd { return a.openQuickForm(c, "") }},
		menuItem{label: i18n.T("Aufgaben …"), hint: k.label(actTasks), run: func() tea.Cmd { return a.openTasks(c.ID, c.Group) }})
	if !c.Protocol.NoHost() && c.JumpHostID == "" && !a.connected(c.ID) {
		items = append(items, menuItem{label: i18n.T("Aufwecken (Wake-on-LAN)"), hint: orDefault(c.MAC, i18n.T("MAC fehlt")), run: func() tea.Cmd { return a.wake(c) }})
	}
	mark := i18n.T("Markieren (für Sammeländerung)")
	if a.mgr.marked[c.ID] {
		mark = i18n.T("Markierung aufheben")
	}
	items = append(items,
		menuItem{label: mark, hint: i18n.T("Leertaste"), sep: true, run: func() tea.Cmd { a.mgrToggleMark(c.ID); return nil }},
		menuItem{label: i18n.T("Löschen"), hint: "d", sep: true, run: func() tea.Cmd { a.mgrDeleteConn(c); return nil }})
	return &modal{kind: mMenu, title: trunc(c.Alias, 30), items: items, at: [2]int{x, y}, anchored: true}
}

func (a *App) mgrFolderMenu(r mgrRow, x, y int) *modal {
	k := a.keys
	n := r.node
	open := i18n.T("Zuklappen")
	if n.Collapsed {
		open = i18n.T("Aufklappen")
	}
	items := []menuItem{
		{label: open, hint: "⏎", run: func() tea.Cmd { a.toggleFolder(n.Path, !n.Collapsed); return nil }},
		{label: i18n.T("Neue Verbindung hier …"), hint: "n", icon: "new", run: func() tea.Cmd {
			c := newConnDefaults()
			c.Group = n.Path
			return a.openConnForm(c)
		}},
		{label: i18n.T("Neuer Ordner hier …"), hint: k.label(actFolderNew), icon: "folder", run: func() tea.Cmd { return a.newFolderDialog() }},
		{label: i18n.T("Alle als Raster öffnen"), hint: k.label(actFolderGrid), icon: "grid", run: func() tea.Cmd { return a.openFolderGrid(n.Path) }},
		{label: i18n.T("Aufgaben …"), hint: k.label(actTasks), icon: "tasks", run: func() tea.Cmd { return a.openTasks("", n.Path) }},
		{label: i18n.T("Bearbeiten …"), hint: "e", sep: true, run: func() tea.Cmd { return a.openFolderForm(n.Path) }},
		{label: i18n.T("In Ordner verschieben …"), hint: k.label(actMoveTo), run: func() tea.Cmd { return a.moveToDialog(r) }},
		{label: i18n.T("Löschen …"), hint: "d", sep: true, run: func() tea.Cmd { a.deleteFolderDialog(n); return nil }},
	}
	return &modal{kind: mMenu, title: trunc(r.name(), 30), items: items, at: [2]int{x, y}, anchored: true}
}

// mgrBlankMenu: Rechtsklick auf freie Fläche im Manager. Alles, was sonst
// nur eine Taste hat, ist so auch per Maus erreichbar.
func (a *App) mgrBlankMenu(x, y int) tea.Cmd {
	k := a.keys
	fold := func(collapse bool) func() tea.Cmd {
		return func() tea.Cmd {
			if err := a.st.SetCollapsed(collapse); err != nil {
				a.flashErr(humanErr(err))
			}
			return nil
		}
	}
	items := []menuItem{
		{label: i18n.T("Neue Verbindung …"), hint: "n", run: func() tea.Cmd { return a.openConnForm(newConnDefaults()) }},
		{label: i18n.T("Neuer Ordner …"), hint: k.label(actFolderNew), run: func() tea.Cmd { return a.newFolderDialog() }},
		{label: i18n.T("Verbindungen importieren …"), hint: k.label(actImport), sep: true, run: func() tea.Cmd { return a.openImport() }},
		{label: i18n.T("Server live aus Proxmox, NetBox, Hetzner, AWS …"), run: func() tea.Cmd { return a.openIsrc() }},
		{label: i18n.T("Netz scannen …"), hint: k.label(actScan), run: func() tea.Cmd { return a.openScan() }},
		{label: i18n.T("Nach Tag filtern …"), hint: k.label(actTagFilter), sep: true, run: func() tea.Cmd { return a.tagDialog() }},
		{label: i18n.T("Alle Ordner zuklappen"), hint: k.label(actFoldAll), run: fold(true)},
		{label: i18n.T("Alle Ordner aufklappen"), hint: k.label(actUnfoldAll), run: fold(false)},
	}
	a.modal = &modal{kind: mMenu, title: i18n.T("Verbindungen"), items: items, at: [2]int{x, y}, anchored: true}
	return nil
}
