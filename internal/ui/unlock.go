package ui

import (
	"runtime"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/pwcheck"
	"github.com/db9979/sshtermy/internal/store"
	"github.com/db9979/sshtermy/internal/vault"
	"github.com/db9979/sshtermy/internal/version"
)

// unlockState: Ersteinrichtung oder Entsperren.
type unlockState struct {
	setup   bool
	pw, pw2 textinput.Model
	focus   int
	dpapi   bool
	err     string
	busy    bool
}

func newUnlock(st *store.Store) unlockState {
	u := unlockState{setup: !st.V.Exists(), pw: newInput("", true), pw2: newInput("", true), dpapi: vault.DPAPIAvailable()}
	u.pw.Placeholder = i18n.T("Master-Passwort")
	u.pw2.Placeholder = i18n.T("wiederholen")
	u.pw.Focus()
	return u
}

type unlockedMsg struct {
	err    error
	weakPw bool // Master-Passwort erfüllt die heutigen Regeln nicht (pwcheck)
}

// init: unter Windows zuerst still per DPAPI entsperren.
func (u unlockState) init() tea.Cmd { return nil }

func (a *App) tryDPAPI() tea.Cmd {
	if a.unlock.setup || !a.st.V.HasDPAPI() {
		return nil
	}
	st := a.st
	return func() tea.Msg {
		if err := st.V.UnlockDPAPI(); err != nil {
			return unlockedMsg{err: err}
		}
		return unlockedMsg{err: st.AfterUnlock()}
	}
}

func (a *App) updateUnlock(msg tea.Msg) tea.Cmd {
	u := &a.unlock
	switch m := msg.(type) {
	case unlockedMsg:
		u.busy = false
		if m.err != nil {
			if !strings.Contains(m.err.Error(), "DPAPI") {
				u.err = m.err.Error()
			}
			return nil
		}
		a.scr = scrManager
		if u.setup {
			// Neuer Store: die Sprache des Entsperr-Bildschirms übernehmen.
			_ = a.st.UpdateSettings(func(s *domain.Settings) { s.Language = i18n.Lang() })
		}
		a.lookSig = ""
		a.applyLook()
		a.startDebugLog()
		// known_hosts ab jetzt verschlüsselt (Klartext von früher wird übernommen)
		if err := a.hostKeys.EnableSeal(a.st); err != nil {
			a.pushToast(toastWarn, i18n.T("Vertraute Host-Keys nicht lesbar: ")+humanErr(err))
		}
		a.startAudit()
		a.startMCP()
		a.afterSyncSettings() // Audit für alle, MCP-Angebot, Schrift je System
		a.loadCmdSets()
		a.mgr = newManager()
		a.showWhatsNew(u.setup)
		a.menuFreshCheck() // NEU-Marken nach einem Update (palstate.go)
		a.maybeTour(u.setup)
		a.checkCrash()
		a.showStartNotice()
		if m.weakPw {
			a.pushToast(toastWarn, i18n.F("Dein Master-Passwort ist kürzer als %d Zeichen oder zu leicht zu erraten. Bitte ändern: Palette › „%s“.", pwcheck.MinMaster, i18n.T("Master-Passwort ändern …")))
		}
		cmds := []tea.Cmd{a.checkUpdate(), a.runSync(), a.restoreTabs(), a.isrcAutoStart()}
		if a.rpgPending { // sshtermy -rpg (rpg.go)
			a.rpgPending = false
			cmds = append(cmds, a.openRPG(false))
		}
		return tea.Batch(cmds...)
	case tea.KeyPressMsg:
		if u.busy {
			return nil
		}
		switch m.String() {
		case "esc":
			return a.quit()
		case "tab", "down", "up", "shift+tab":
			if u.setup {
				u.focus = (u.focus + 1) % 3
				u.pw.Blur()
				u.pw2.Blur()
				if u.focus == 0 {
					return u.pw.Focus()
				} else if u.focus == 1 {
					return u.pw2.Focus()
				}
			}
			return nil
		case "space":
			if u.setup && u.focus == 2 {
				u.dpapi = !u.dpapi && vault.DPAPIAvailable()
				return nil
			}
		case "enter":
			pw := []byte(u.pw.Value())
			st := a.st
			if u.setup {
				if u.focus == 0 {
					u.focus = 1
					u.pw.Blur()
					return u.pw2.Focus()
				}
				if u.pw.Value() != u.pw2.Value() {
					u.err = i18n.T("Passwörter stimmen nicht überein")
					return nil
				}
				dp := u.dpapi
				u.busy, u.err = true, ""
				return func() tea.Msg { return unlockedMsg{err: st.Init(pw, dp)} }
			}
			u.busy, u.err = true, ""
			return func() tea.Msg {
				defer vault.Wipe(pw)
				if err := st.V.UnlockPassword(pw); err != nil {
					return unlockedMsg{err: err}
				}
				if err := st.AfterUnlock(); err != nil {
					return unlockedMsg{err: err}
				}
				// Ältere Argon2id-Werte gleich mit dem eingegebenen Passwort
				// nachziehen; scheitert das, bleibt der alte (gültige) Wrap.
				_, _ = st.UpgradeKDF(pw)
				return unlockedMsg{weakPw: pwcheck.Weak(pw, pwcheck.MinMaster)}
			}
		}
	}
	var cmd tea.Cmd
	if u.focus == 0 {
		u.pw, cmd = u.pw.Update(msg)
	} else if u.focus == 1 {
		u.pw2, cmd = u.pw2.Update(msg)
	}
	return cmd
}

const logoArt = `
 ┌─┐┌─┐┬ ┬╔╦╗┌─┐┬─┐┌┬┐┬ ┬
 └─┐└─┐├─┤ ║ ├┤ ├┬┘│││└┬┘
 └─┘└─┘┴ ┴ ╩ └─┘┴└─┴ ┴ ┴ `

func (a *App) viewUnlock() string {
	u := a.unlock
	s := a.s
	var b strings.Builder
	b.WriteString(s.Accent.Render(logoArt) + "\n")
	b.WriteString(s.Muted.Render(" "+i18n.T(version.Slogan)+" · v"+version.Version) + "\n")
	b.WriteString(s.Muted.Italic(true).Render(" "+i18n.T(version.Idea)) + "\n\n")
	if u.setup {
		b.WriteString(s.Text.Render(i18n.T("Willkommen! Lege ein Master-Passwort für deinen verschlüsselten Store an.")) + "\n")
		b.WriteString(s.Muted.Render(i18n.T("Es wird nie gespeichert. Argon2id + AES-256-GCM schützen Passwörter, Keys und API-Keys.")) + "\n")
		b.WriteString(s.Muted.Render(i18n.F("Mindestens %d Zeichen, am besten mehrere Wörter, z. B. „Möwe Laterne Ostsee 17“.", pwcheck.MinMaster)) + "\n\n")
		b.WriteString(s.Label.Render(i18n.T("Master-Passwort")) + themedInput(u.pw) + "\n")
		b.WriteString(s.Label.Render(i18n.T("Wiederholen")) + themedInput(u.pw2) + "\n")
		mark := "○"
		if u.dpapi {
			mark = s.OK.Render("●")
		}
		lbl := i18n.T("Mit Windows-Anmeldung entsperren (DPAPI)")
		if !vault.DPAPIAvailable() {
			lbl = i18n.T("DPAPI nur unter Windows (") + runtime.GOOS + i18n.T(": nur Master-Passwort)")
		}
		focus := "  "
		if u.focus == 2 {
			focus = s.Accent.Render("▌ ")
		}
		b.WriteString(focus + mark + " " + s.Text.Render(lbl) + "\n")
	} else {
		b.WriteString(s.Text.Render(i18n.T("Store gesperrt.")) + "\n\n")
		b.WriteString(s.Label.Render(i18n.T("Master-Passwort")) + themedInput(u.pw) + "\n")
	}
	if u.busy {
		b.WriteString("\n" + s.AI.Render(i18n.T("⠿ Schlüssel wird abgeleitet (Argon2id) …")))
	}
	if u.err != "" {
		b.WriteString("\n" + s.Danger.Render("× "+u.err))
	}
	keys := [][2]string{{"⏎", i18n.T("weiter")}, {"Tab", i18n.T("Feld")}, {"Esc", i18n.T("beenden")}}
	box := s.dialog(dialog{icon: "◆", title: version.Name, sub: "v" + version.Version, body: b.String(), keys: keys, width: min(80, a.w-8), noClose: true}, a.w)
	return lipgloss.Place(a.w, a.h, lipgloss.Center, lipgloss.Center, box)
}
