package ui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/version"
)

// Bildschirmsperre
//
// Nach Leerlauf (Einstellung „Automatisch sperren“, Standard 15 Minuten),
// nach dem Aufwachen aus dem Ruhezustand oder per Palette
// („Jetzt sperren“) verdeckt sshTermy alles und fragt das Master-Passwort.
// Ohne offene Sitzungen wird wie bisher der ganze Store gesperrt. Mit
// offenen Sitzungen bleibt der Store offen, damit Shells, Tunnel,
// Protokolle und Auto-Reconnect weiterlaufen; nur Bildschirm und Tastatur
// sind gesperrt. Benachrichtigungen nennen dann keinen Befehl.

type lockState struct {
	in    textinput.Model
	err   string
	busy  bool
	tries int
}

type lockDoneMsg struct{ err error }

// lockChoices: Stufen der automatischen Sperre in Minuten, -1 = aus.
// Settings.LockAfterMin 0 (nie gesetzt) gilt als lockDefault: seit Dezember
// 2026 sperrt sshTermy ab Werk nach 15 Minuten. Ältere Versionen lesen -1
// als „aus“ (nur > 0 sperrt), es bleibt also überall aus, wer es ausschaltet.
var lockChoices = []int{-1, 5, 15, 30, 60}

const lockDefault = 15

// lockSetting: gespeicherter Wert, wie ihn die Auswahl zeigt (0 → Standard).
func lockSetting(v int) int {
	if v == 0 {
		return lockDefault
	}
	return v
}

// lockMinutes: wirksame Minuten bis zur Sperre, 0 = aus.
func lockMinutes(v int) int { return max(lockSetting(v), 0) }

func lockLabel(v int) string {
	min := lockMinutes(v)
	if min <= 0 {
		return i18n.T("aus")
	}
	return fmt.Sprintf(i18n.T("nach %d min"), min)
}

// cycleLockAfter: nächste (dir=1) oder vorige (dir=-1) Stufe der
// automatischen Sperre, rundherum. Ein Wert zwischen den Stufen springt auf
// die nächstgrößere bzw. nächstkleinere.
func (a *App) cycleLockAfter(dir int) tea.Cmd {
	cur := lockSetting(a.st.Settings().LockAfterMin)
	n := len(lockChoices)
	next, found := 0, false
	for i, c := range lockChoices {
		if c == cur {
			next, found = lockChoices[cycleIndex(i, n, dir)], true
			break
		}
	}
	if !found {
		if dir > 0 {
			next = lockChoices[0]
			for _, c := range lockChoices {
				if c > cur {
					next = c
					break
				}
			}
		} else {
			next = lockChoices[n-1]
			for i := n - 1; i >= 0; i-- {
				if lockChoices[i] < cur {
					next = lockChoices[i]
					break
				}
			}
		}
	}
	_ = a.st.UpdateSettings(func(s *domain.Settings) { s.LockAfterMin = next })
	return nil
}

// sleptSince: lag der Rechner im Ruhezustand? Der Sekundentakt misst die
// Wanduhr (ohne monotone Uhr, die unter Linux im Ruhezustand stehen
// bleibt). Mehr als zwei Minuten zwischen zwei Takten = geschlafen.
func (a *App) sleptSince(now time.Time) bool {
	wall := now.Round(0)
	prev := a.lastTickWall
	a.lastTickWall = wall
	return !prev.IsZero() && wall.Sub(prev) > 2*time.Minute
}

// lockNow: per Palette sperren.
func (a *App) lockNow() tea.Cmd {
	if len(a.sessions) == 0 {
		a.closeBook()
		a.st.Lock()
		a.unlock = newUnlock(a.st)
		a.scr = scrUnlock
		a.pal, a.modal, a.pick = nil, nil, nil
		return nil
	}
	return a.lockScreen()
}

// lockScreen: Bildschirm sperren, Sitzungen laufen weiter.
func (a *App) lockScreen() tea.Cmd {
	if a.lock != nil {
		return nil
	}
	in := newInput("", true)
	in.Placeholder = i18n.T("Master-Passwort")
	a.lock = &lockState{in: in}
	a.pal = nil // Palette zu; Rückfragen (Host-Key, Passwort) bleiben offen
	a.clearToasts()
	return a.lock.in.Focus()
}

// lockMsg fängt Tastatur und Einfügen ab, solange gesperrt ist.
func (a *App) lockMsg(msg tea.Msg) (tea.Cmd, bool) {
	if m, ok := msg.(lockDoneMsg); ok {
		if a.lock == nil {
			return nil, true
		}
		a.lock.busy = false
		if m.err != nil {
			a.lock.tries++
			a.lock.err = i18n.T("Falsches Passwort")
			a.lock.in.SetValue("")
			return nil, true
		}
		a.lock = nil
		a.lastKey = time.Now() // sonst sperrt der nächste Tick gleich wieder
		return nil, true
	}
	l := a.lock
	if l == nil {
		return nil, false
	}
	switch m := msg.(type) {
	case tea.KeyPressMsg:
		if l.busy {
			return nil, true
		}
		switch m.String() {
		case "enter":
			pw := []byte(l.in.Value())
			if len(pw) == 0 {
				return nil, true
			}
			l.busy, l.err = true, ""
			v := a.st.V
			return func() tea.Msg { return lockDoneMsg{v.CheckPassword(pw)} }, true
		case "esc":
			l.in.SetValue("")
			return nil, true
		}
		var cmd tea.Cmd
		l.in, cmd = l.in.Update(msg)
		return cmd, true
	case tea.PasteMsg:
		var cmd tea.Cmd
		l.in, cmd = l.in.Update(msg)
		return cmd, true
	case tea.KeyReleaseMsg:
		return nil, true
	}
	return nil, false
}

// viewLock: nur Logo, Hinweis und Passwortfeld; vom Inhalt ist nichts zu sehen.
func (a *App) viewLock() string {
	l := a.lock
	s := a.s
	var b strings.Builder
	b.WriteString(s.Accent.Render(logoArt) + "\n\n")
	b.WriteString(s.Text.Render(i18n.T("Bildschirm gesperrt.")) + "\n")
	running := 0
	for _, x := range a.sessions {
		if x.state == stConnected || x.state == stReconnect {
			running++
		}
	}
	b.WriteString(s.Muted.Render(plural(running, i18n.T("Sitzung läuft"), i18n.T("Sitzungen laufen"))+i18n.T(" im Hintergrund weiter.")) + "\n\n")
	b.WriteString(s.Label.Render(i18n.T("Master-Passwort")) + themedInput(l.in) + "\n")
	if l.busy {
		b.WriteString("\n" + s.AI.Render(i18n.T("⠿ Passwort wird geprüft …")))
	}
	if l.err != "" {
		msg := l.err
		if l.tries > 1 {
			msg += fmt.Sprintf(" (%d×)", l.tries)
		}
		b.WriteString("\n" + s.Danger.Render("× "+msg))
	}
	keys := [][2]string{{"⏎", i18n.T("entsperren")}, {"Esc", i18n.T("Feld leeren")}}
	box := s.dialog(dialog{icon: "◆", title: version.Name, sub: i18n.T("gesperrt"), body: b.String(), keys: keys, width: min(64, a.w-8), noClose: true}, a.w)
	return lipgloss.Place(a.w, a.h, lipgloss.Center, lipgloss.Center, box)
}
