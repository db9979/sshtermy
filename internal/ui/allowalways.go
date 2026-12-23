package ui

// „Immer erlauben“ (Idee aus opencode-manager)
//
// Hält der Agent bei einem Befehl an, merkt a ein Muster für diese
// Verbindung, z. B. „systemctl status *“. Passende Befehle laufen danach
// ohne Rückfrage, in jeder Stufe. Vorrang haben immer: Gefahrenbefehle,
// Befehle, die Geheimnisse lesen, Netzwerkgeräte, ein freigegebener Plan
// und Code in der Zeile (python -c …). Ketten und Umleitungen (; && | > $( ))
// passen nie zu einem Muster. Die Liste steht in der Palette unter
// „Immer erlaubte Befehle“ und lässt sich dort löschen.

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/safety"
)

// allowPatterns: gemerkte Muster der Verbindung (frisch aus dem Speicher).
func (a *App) allowPatterns(s *session) []string {
	if c, ok := a.st.Connection(s.conn.ID); ok {
		return c.AllowCmds
	}
	return s.conn.AllowCmds
}

// allowedAlways: gibt ein gemerktes Muster diesen Befehl frei?
func (a *App) allowedAlways(s *session, cmd string) (string, bool) {
	if s.netDevice() || safety.InlineCode(cmd) {
		return "", false
	}
	return safety.AllowAny(a.allowPatterns(s), cmd)
}

// canAllowAlways: lässt sich für den angehaltenen Schritt ein Muster merken?
func (a *App) canAllowAlways(s *session) bool {
	g := &s.goal
	return g.auto && g.paused && g.cur != nil && g.cur.File == nil && g.cur.Question == "" && len(g.cur.Danger) == 0 &&
		s.conn.ID != "" && !strings.HasPrefix(s.conn.ID, quickPrefix) && !s.netDevice()
}

// askAllowAlways (Taste a im angehaltenen Agenten): Muster vorschlagen,
// speichern, Schritt ausführen.
func (a *App) askAllowAlways(s *session) tea.Cmd {
	g := &s.goal
	if !a.canAllowAlways(s) {
		return nil
	}
	cmd := g.cur.Command
	switch {
	case safety.Sensitive(cmd) != "":
		a.flash(i18n.T("Befehle, die Geheimnisse lesen, fragen immer"))
		return nil
	case !safety.AllowSimple(cmd) || safety.InlineCode(cmd):
		a.flash(i18n.T("Ketten, Umleitungen und Code in der Zeile gehen nicht als Muster (; && | > $( ) python -c)"))
		return nil
	}
	step := g.cur
	m := inputModal(i18n.T("Immer erlauben auf ")+s.conn.Alias,
		i18n.T("Befehle, die zu diesem Muster passen, führt der Agent hier künftig ohne Rückfrage aus. * steht für beliebigen Text. Gefahrenbefehle fragen trotzdem."),
		safety.AllowSuggest(cmd), func(p string) tea.Cmd {
			p = strings.Join(strings.Fields(p), " ")
			switch {
			case p == "":
				return nil
			case !safety.AllowPatternOK(p):
				a.flashErr(i18n.T("Muster muss mit einem festen Wort anfangen und ohne ; & | < > $ ( ) auskommen"))
				return nil
			case !safety.AllowMatch(p, cmd):
				a.flashErr(i18n.T("Das Muster passt nicht zum aktuellen Befehl: ") + trunc(cmd, 50))
				return nil
			}
			if err := a.setAllowPatterns(s.conn.ID, func(ps []string) []string { return appendUnique(ps, p) }); err != nil {
				a.flashErr(humanErr(err))
				return nil
			}
			a.flashOK(i18n.T("Immer erlaubt auf ") + s.conn.Alias + ": " + p)
			if s.goal.cur != step || !s.goal.paused {
				return nil
			}
			return a.agentResume(s)
		})
	a.modal = m
	return m.in.Focus()
}

func appendUnique(list []string, x string) []string {
	for _, y := range list {
		if y == x {
			return list
		}
	}
	return append(append([]string(nil), list...), x)
}

// setAllowPatterns ändert die Muster einer Verbindung (Speicher und offene Tabs).
func (a *App) setAllowPatterns(connID string, fn func([]string) []string) error {
	var now []string
	err := a.st.Update(func(d *domain.Data) {
		for i := range d.Connections {
			if d.Connections[i].ID == connID {
				d.Connections[i].AllowCmds = fn(d.Connections[i].AllowCmds)
				d.Connections[i].UpdatedAt = time.Now().UTC()
				now = d.Connections[i].AllowCmds
			}
		}
	})
	if err != nil {
		return err
	}
	for _, x := range a.sessions {
		if x.conn.ID == connID {
			x.conn.AllowCmds = now
		}
	}
	return nil
}

// openAllowList: gemerkte Muster einer Verbindung ansehen und löschen.
func (a *App) openAllowList(c domain.Connection) tea.Cmd {
	if fresh, ok := a.st.Connection(c.ID); ok {
		c = fresh
	}
	if len(c.AllowCmds) == 0 {
		a.flash(i18n.T("Noch nichts immer erlaubt. Hält der Agent an, merkt a ein Muster."))
		return nil
	}
	var items []menuItem
	for _, p := range c.AllowCmds {
		items = append(items, menuItem{label: p, hint: i18n.T("⏎ löschen"), run: func() tea.Cmd {
			_ = a.setAllowPatterns(c.ID, func(ps []string) []string {
				var out []string
				for _, x := range ps {
					if x != p {
						out = append(out, x)
					}
				}
				return out
			})
			a.flash(i18n.T("Nicht mehr immer erlaubt: ") + p)
			return a.openAllowList(c)
		}})
	}
	return a.showMenu(i18n.T("Immer erlaubt auf ")+c.Alias, items)
}
