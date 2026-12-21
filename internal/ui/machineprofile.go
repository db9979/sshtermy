package ui

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
)

// Rechnerprofil im Sync: Was nur auf einem Rechner gilt (Tasten und Werte
// „nur hier“, Panel-Lage, Kopfzeile, eigene Key-Pfade, offene Tabs …),
// legt jeder Rechner unter seinem Namen in die Sync-Datei. Angewendet wird
// es nie von selbst auf einem anderen Rechner:
//
//   - Neuinstallation: Beim ersten Abgleich eines Rechners, dessen Name
//     schon ein Profil hat, kommt es automatisch zurück.
//   - „Rechnerprofil übernehmen …“: Werte eines anderen Rechners als
//     Vorlage (ohne Key-Pfade, gemerkte Ordner, Syslog).
//   - „Tabs von anderem Rechner öffnen …“: dort offene Verbindungen hier
//     öffnen, tmux/screen wird wieder angehängt.

// profileTabsMaxAge: ältere Tab-Listen bietet sshTermy nicht mehr an.
const profileTabsMaxAge = 14 * 24 * time.Hour

// ownProfile: das Profil dieses Rechners für den Sync. At bleibt gleich,
// solange sich nichts ändert (sonst schriebe jeder Abgleich die Datei neu).
func (a *App) ownProfile(d *domain.Data) domain.MachineProfile {
	p := domain.MachineProfile{
		OS:        domain.ThisOS(),
		Settings:  d.Settings.LocalPart(),
		ConnHere:  d.ConnHere,
		LocalKeys: d.LocalKeys,
		Tabs:      a.openTabRefs(),
	}
	cfg := a.st.SyncConfig()
	sig := profileSig(p)
	if sig != cfg.ProfileSig || cfg.ProfileAt.IsZero() {
		cfg.ProfileSig, cfg.ProfileAt = sig, time.Now().UTC()
		_ = a.st.SetSyncConfig(cfg)
	}
	p.At = cfg.ProfileAt
	return p
}

func profileSig(p domain.MachineProfile) string {
	p.At = time.Time{}
	b, _ := json.Marshal(p)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// openTabRefs: offene Tabs mit gespeicherter Verbindung.
func (a *App) openTabRefs() []domain.TabRef {
	var out []domain.TabRef
	for _, s := range a.sessions {
		if s.state == stClosed || s.conn.ID == "" {
			continue
		}
		if _, ok := a.st.Connection(s.conn.ID); !ok {
			continue
		}
		s.checkMuxGone()
		out = append(out, domain.TabRef{ConnID: s.conn.ID, Mux: s.mux.kind, MuxName: s.mux.name, Title: s.title})
	}
	return out
}

// otherProfiles: Profile der anderen Rechner, zuletzt geändert zuerst.
func (a *App) otherProfiles(withTabs bool) []string {
	d, _, err := a.st.Snapshot()
	if err != nil {
		return nil
	}
	var names []string
	for dev, p := range d.Profiles {
		if strings.EqualFold(dev, deviceName()) {
			continue
		}
		if withTabs && (len(p.Tabs) == 0 || time.Since(p.At) > profileTabsMaxAge) {
			continue
		}
		names = append(names, dev)
	}
	sort.Slice(names, func(i, j int) bool { return d.Profiles[names[i]].At.After(d.Profiles[names[j]].At) })
	return names
}

// restoreOwnProfile: nach dem ersten Abgleich eines (neu aufgesetzten)
// Rechners das Profil mit seinem Namen zurückholen, wenn hier noch nichts
// Eigenes eingestellt ist.
func (a *App) restoreOwnProfile(first bool) {
	if !first {
		return
	}
	d, _, err := a.st.Snapshot()
	if err != nil {
		return
	}
	p, ok := d.Profiles[deviceName()]
	if !ok || p.OS != domain.ThisOS() {
		return
	}
	empty, _ := json.Marshal(domain.LocalSettings{})
	cur, _ := json.Marshal(d.Settings.LocalPart())
	if string(cur) != string(empty) || len(d.ConnHere) > 0 || len(d.LocalKeys) > 0 {
		return
	}
	a.applyProfile(p, true)
	a.pushToast(toastOK, i18n.T("Rechnerprofil von „")+deviceName()+i18n.T("“ zurückgeholt (Tasten, Werte nur hier, Key-Pfade)"))
}

// applyProfile übernimmt ein Profil. same: derselbe Rechner (Neuinstallation).
func (a *App) applyProfile(p domain.MachineProfile, same bool) {
	_ = a.st.Update(func(d *domain.Data) {
		d.Settings.ApplyLocal(p.Settings, same)
		if d.ConnHere == nil {
			d.ConnHere = map[string]domain.ConnHere{}
		}
		for id, h := range p.ConnHere {
			if !same {
				h.SerialPort = "" // Schnittstellen heißen auf jedem Rechner anders
			}
			if h != (domain.ConnHere{}) {
				d.ConnHere[id] = h
			}
		}
		if same {
			if d.LocalKeys == nil {
				d.LocalKeys = map[string]string{}
			}
			for id, k := range p.LocalKeys {
				d.LocalKeys[id] = k
			}
		}
	})
	a.lookSig = ""
	a.applyLook()
	a.afterSyncSettings()
}

// openProfileMenu: Profil eines anderen Rechners übernehmen.
func (a *App) openProfileMenu() tea.Cmd {
	names := a.otherProfiles(false)
	if len(names) == 0 {
		a.flash(i18n.T("Noch kein anderer Rechner mit Profil im Sync"))
		return nil
	}
	d, _, _ := a.st.Snapshot()
	var items []menuItem
	for _, dev := range names {
		p := d.Profiles[dev]
		items = append(items, menuItem{label: dev, hint: domain.OSLabel(p.OS) + " · " + ago(p.At), run: func() tea.Cmd {
			a.modal = confirmModal(i18n.T("Rechnerprofil übernehmen"),
				fmt.Sprintf(i18n.T("Tasten und Werte „nur dieser Rechner“, Panel-Lage, Kopfzeile, Editor und Shell/Startordner je Verbindung von „%s“ hier übernehmen? Key-Pfade, gemerkte Ordner und Syslog bleiben, wie sie sind."), dev),
				func() tea.Cmd {
					a.applyProfile(p, false)
					a.flashOK(i18n.T("Rechnerprofil von „") + dev + i18n.T("“ übernommen"))
					return nil
				})
			return nil
		}})
	}
	return a.showMenu(i18n.T("Rechnerprofil übernehmen von …"), items)
}

// openOtherTabsMenu: Tabs, die auf einem anderen Rechner offen sind.
func (a *App) openOtherTabsMenu() tea.Cmd {
	names := a.otherProfiles(true)
	if len(names) == 0 {
		a.flash(i18n.T("Auf keinem anderen Rechner sind gerade Tabs offen (Stand des letzten Sync)"))
		return nil
	}
	d, _, _ := a.st.Snapshot()
	var items []menuItem
	for _, dev := range names {
		p := d.Profiles[dev]
		items = append(items, menuItem{label: dev, hint: plural(len(p.Tabs), i18n.T("Tab"), i18n.T("Tabs")) + " · " + ago(p.At),
			run: func() tea.Cmd { return a.openOtherTabs(dev, p.Tabs) }})
	}
	return a.showMenu(i18n.T("Tabs von anderem Rechner öffnen"), items)
}

// openOtherTabs öffnet die Tabs eines anderen Rechners hier.
func (a *App) openOtherTabs(dev string, tabs []domain.TabRef) tea.Cmd {
	var cmds []tea.Cmd
	first := len(a.sessions)
	for _, t := range tabs {
		s, cmd := a.openRef(restoreTab{ConnID: t.ConnID, Mux: t.Mux, MuxName: t.MuxName, Title: t.Title})
		if s != nil {
			cmds = append(cmds, cmd)
		}
	}
	n := len(a.sessions) - first
	if n == 0 {
		a.flash(i18n.T("Die Verbindungen gibt es hier nicht (mehr)"))
		return nil
	}
	a.focusSession(first)
	a.scr = scrTerminal
	a.flashOK(plural(n, i18n.T("Tab"), i18n.T("Tabs")) + i18n.T(" von „") + dev + i18n.T("“ geöffnet"))
	return tea.Batch(cmds...)
}
