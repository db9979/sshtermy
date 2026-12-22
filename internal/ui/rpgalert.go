package ui

import (
	"strconv"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/view"
)

// Rabenpost: Solange Deimelis offen ist, steht in seiner Kopfzeile, welcher
// Tab wartet oder fertig ist. F10 springt dann gleich dorthin statt zur
// Ansicht von vorher.

// rpgAlertTab: der dringendste Tab mit Marke (-1: keiner) und wie viele es sind.
func (a *App) rpgAlertTab() (int, int) {
	best, rank, n := -1, 99, 0
	for i, s := range a.sessions {
		r := noticeRank(s)
		if key, _ := a.goalAttention(s); key != "" {
			r = 0
		}
		if r < 0 {
			continue
		}
		n++
		if r < rank {
			best, rank = i, r
		}
	}
	return best, n
}

// rpgAlert: Hinweis für die Kopfzeile des Spiels (nil: nichts los).
func (a *App) rpgAlert() *view.Alert {
	i, n := a.rpgAlertTab()
	if i < 0 {
		return nil
	}
	s := a.sessions[i]
	al := &view.Alert{Key: a.keys.label(actManager), Tab: trunc(s.tabName(), 24)}
	_, why := a.goalAttention(s)
	switch {
	case why != "":
		al.Text, al.Wait = why, true
	case s.notice == noticeWait:
		al.Text, al.Wait = waitLabel(s.wait.kind), true
	case s.notice == noticeAgent:
		al.Text, al.Wait = i18n.F("%s wartet auf deine Freigabe", s.agentW.name), true
	case s.notice == noticeFail:
		al.Text = i18n.T("fehlgeschlagen")
	case s.notice == noticeOK:
		al.Text = i18n.T("fertig")
	default:
		al.Text = i18n.T("hat sich gemeldet")
	}
	if n > 1 {
		al.More = "+" + strconv.Itoa(n-1)
	}
	return al
}

// rpgLeaveKey: F10 im Spiel. Wartet ein Tab, geht es dorthin.
func (a *App) rpgLeaveKey() {
	i, _ := a.rpgAlertTab()
	a.leaveRPG()
	if i >= 0 {
		a.focusSession(i)
		a.scr = scrTerminal
	}
}
