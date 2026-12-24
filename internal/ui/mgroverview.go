package ui

// Überblick unten in der rechten Spalte des Managers: der Platz unter den
// Details blieb leer. Jetzt stehen dort Kacheln je Ordner (wie viele
// erreichbar, verbunden, nicht erreichbar), die zuletzt benutzten
// Verbindungen und offene Warnungen (Grenzwerte offener Sitzungen,
// nicht erreichbare Server). Nur, wenn genug Platz ist.

import (
	"fmt"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
)

// mgrOverviewMin: so viele freie Zeilen braucht der Überblick mindestens.
const mgrOverviewMin = 9

type folderTally struct {
	name, path           string
	total, up, down, con int
}

// tallyFolders: Ordner der obersten Ebene, Verbindungen ohne Ordner zuletzt.
func (a *App) tallyFolders(root *domain.TreeNode) []folderTally {
	if root == nil {
		return nil
	}
	count := func(t *folderTally, c domain.Connection) {
		t.total++
		switch {
		case a.connected(c.ID):
			t.con++
			t.up++
		default:
			if r, ok := a.reach.res[c.ID]; ok && a.reachEnabled() {
				if r.ok {
					t.up++
				} else {
					t.down++
				}
			}
		}
	}
	var walk func(t *folderTally, n *domain.TreeNode)
	walk = func(t *folderTally, n *domain.TreeNode) {
		for _, c := range n.Conns {
			count(t, c)
		}
		for _, f := range n.Folders {
			walk(t, f)
		}
	}
	var out []folderTally
	for _, f := range root.Folders {
		t := folderTally{name: f.Name, path: f.Path}
		walk(&t, f)
		out = append(out, t)
	}
	if len(root.Conns) > 0 {
		t := folderTally{name: i18n.T("Ohne Ordner")}
		for _, c := range root.Conns {
			count(&t, c)
		}
		out = append(out, t)
	}
	return out
}

// mgrOverview: Überblick auf w × room Zellen ("" = kein Platz).
func (a *App) mgrOverview(w, room int) string {
	if room < mgrOverviewMin || w < 30 {
		return ""
	}
	st := a.s
	tree := a.mgr.tree
	if tree == nil {
		tree = a.st.Tree()
	}
	conns := a.st.Connections()
	if len(conns) == 0 {
		return ""
	}
	var lines []string
	add := func(s string) { lines = append(lines, strings.Split(s, "\n")...) }
	inner := w - 2 // ein Zeichen Rand links wie die Details darüber

	// Kacheln je Ordner
	tal := a.tallyFolders(tree)
	if len(tal) > 0 {
		add(" " + a.sectionHead(i18n.T("Überblick"), a.sectionCount(plural(len(conns), i18n.T("Verbindung"), i18n.T("Verbindungen"))), inner, nil))
		tileW := 24
		per := max(1, (inner+1)/(tileW+1))
		tileW = (inner+1)/per - 1
		maxRows := max(1, (room-len(lines)-6)/4) // Platz für Zuletzt/Warnungen lassen
		var row []string
		shown := 0
		for i, t := range tal {
			if i/per >= maxRows {
				break
			}
			body := st.OK.Render(fmt.Sprintf("● %d", t.up)) + st.Muted.Render(i18n.T(" erreichbar"))
			if t.down > 0 {
				body = st.OK.Render(fmt.Sprintf(i18n.T("● %d ok"), t.up)) + "  " + st.Danger.Render(fmt.Sprintf(i18n.T("● %d weg"), t.down))
			}
			if t.con > 0 {
				body += "  " + st.Accent.Render(fmt.Sprintf("◉ %d", t.con))
			}
			if t.up == 0 && t.down == 0 && t.con == 0 {
				body = st.Muted.Render(i18n.T("○ nicht geprüft"))
			}
			name := t.name
			c := a.card(trunc(name, max(4, tileW-10)), a.sectionCount(fmt.Sprint(t.total)), body, "", tileW, t.down > 0)
			ft := t
			c = a.z.Click(c, func(tea.Mouse, bool) tea.Cmd {
				if ft.path != "" {
					a.mgr.want = "f:" + ft.path
				}
				return nil
			})
			row = append(row, c)
			shown++
			if len(row) == per {
				add(indentBlock(cardsRow(row...), 1))
				row = nil
			}
		}
		if len(row) > 0 {
			add(indentBlock(cardsRow(row...), 1))
		}
		if hidden := len(tal) - shown; hidden > 0 {
			add("  " + st.Muted.Render(fmt.Sprintf(i18n.T("+%d weitere Ordner"), hidden)))
		}
	}

	// zuletzt benutzt
	recent := append([]domain.Connection(nil), conns...)
	sort.SliceStable(recent, func(i, j int) bool { return recent[i].LastUsed.After(recent[j].LastUsed) })
	var rl []string
	for _, c := range recent {
		if c.LastUsed.IsZero() || len(rl) >= 4 {
			break
		}
		dot, dc := a.reachDot(c)
		l := "  " + glyph(dot, dc, nil) + " " + st.Text.Render(fmt.Sprintf("%-18s", trunc(c.Alias, 18))) + " " + st.Muted.Render(ago(c.LastUsed))
		cc := c
		rl = append(rl, a.z.Click(l, func(_ tea.Mouse, double bool) tea.Cmd {
			if double {
				return a.connect(cc)
			}
			a.mgr.want = "c:" + cc.ID
			return nil
		}))
	}
	if len(rl) > 0 && room-len(lines) >= len(rl)+2 {
		add("")
		add(" " + a.sectionHead(i18n.T("Zuletzt"), "", inner, nil))
		lines = append(lines, rl...)
	}

	// offene Warnungen
	var wl []string
	for _, s := range a.sessions {
		for _, al := range s.host.alerts {
			wl = append(wl, "  "+st.Warn.Render("▲ "+trunc(s.conn.Alias, 16)+" · "+al.Text()))
		}
	}
	for _, c := range conns {
		if r, ok := a.reach.res[c.ID]; ok && a.reachEnabled() && !r.ok && !a.connected(c.ID) {
			wl = append(wl, "  "+st.Danger.Render("● "+trunc(c.Alias, 16))+st.Muted.Render(i18n.T(" · nicht erreichbar")))
		}
	}
	if left := room - len(lines) - 2; left >= 2 {
		add("")
		add(" " + a.sectionHead(i18n.T("Warnungen"), a.sectionCount(fmt.Sprint(len(wl))), inner, nil))
		if len(wl) == 0 {
			add("  " + st.Muted.Render(i18n.T("Keine offenen Warnungen.")))
		}
		for i, l := range wl {
			if i >= left-1 && len(wl) > left {
				add("  " + st.Muted.Render(fmt.Sprintf(i18n.T("+%d weitere"), len(wl)-i)))
				break
			}
			add(lipgloss.NewStyle().MaxWidth(w).Render(l))
		}
	}
	if len(lines) > room {
		lines = lines[:room]
	}
	return strings.Join(lines, "\n")
}

// indentBlock: jede Zeile um n Leerzeichen einrücken.
func indentBlock(s string, n int) string {
	pad := strings.Repeat(" ", n)
	return pad + strings.ReplaceAll(s, "\n", "\n"+pad)
}
