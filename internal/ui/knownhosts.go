package ui

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/audit"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/sshx"
)

// Vertraute Host-Keys (Idee aus Netrix): alle gespeicherten Server-Schlüssel
// ansehen, suchen und einzelne löschen, z. B. nach Neuinstallation eines
// Servers, bevor man neu verbindet. Der Name der Verbindung steht vorn, damit
// man nicht nach IP-Adressen suchen muss.

// khHostName: [host]:port → host:port, sonst unverändert.
func khHostName(h string) string {
	if strings.HasPrefix(h, "[") {
		if i := strings.Index(h, "]:"); i > 0 {
			return h[1:i] + ":" + h[i+2:]
		}
	}
	return h
}

// knownHostItems: eine Zeile je Eintrag, Name der Verbindung (falls bekannt).
func (a *App) knownHostItems() []pickItem {
	byHost := map[string]string{}
	for _, c := range a.st.Connections() {
		if c.Host == "" {
			continue
		}
		port := c.Port
		if port == 0 {
			port = 22
		}
		key := c.Host
		if port != 22 {
			key = c.Host + ":" + strconv.Itoa(port)
		}
		if _, ok := byHost[key]; !ok {
			byHost[key] = c.Alias
		}
	}
	var items []pickItem
	for i, e := range a.hostKeys.Entries() {
		var names []string
		alias := ""
		for _, h := range e.Hosts {
			n := khHostName(h)
			names = append(names, n)
			if alias == "" {
				alias = byHost[n]
			}
		}
		hosts := strings.Join(names, ", ")
		if e.Hashed {
			hosts = strings.TrimPrefix(hosts+", "+i18n.T("(verschlüsselter Name)"), ", ")
		}
		label := alias
		if label == "" {
			label = hosts
		}
		detail := hosts
		if detail == label {
			detail = ""
		}
		if e.Marker != "" {
			detail = strings.TrimSpace(e.Marker + " " + detail)
		}
		items = append(items, pickItem{value: strconv.Itoa(i), label: label, detail: detail,
			hint: shortType(e.Type) + " " + trunc(strings.TrimPrefix(e.Fingerprint, "SHA256:"), 12), search: e.Fingerprint + " " + e.Type})
	}
	return items
}

func (a *App) knownHostEntry(it *pickItem) (sshx.KnownEntry, bool) {
	if it == nil {
		return sshx.KnownEntry{}, false
	}
	i, err := strconv.Atoi(it.value)
	es := a.hostKeys.Entries()
	if err != nil || i < 0 || i >= len(es) {
		return sshx.KnownEntry{}, false
	}
	return es[i], true
}

// openKnownHosts: Liste der vertrauten Host-Keys.
func (a *App) openKnownHosts() tea.Cmd {
	if a.hostKeys == nil {
		return nil
	}
	items := a.knownHostItems()
	if len(items) == 0 {
		a.flash(i18n.T("Noch keine Host-Keys gespeichert. Sie kommen beim ersten Verbinden dazu."))
		return nil
	}
	var p *picker
	p = newPicker(i18n.F("Vertraute Host-Keys · %d", len(items)), i18n.T("Name, Adresse oder Fingerprint"), items, "\x00", func(it pickItem) tea.Cmd {
		if e, ok := a.knownHostEntry(&it); ok {
			a.showKnownHost(e)
		}
		return nil
	})
	p.reload = a.knownHostItems
	p.keys = [][2]string{{"⏎", i18n.T("Details")}, {"Entf", i18n.T("löschen")}, {"Esc", i18n.T("zurück")}}
	p.onKey = func(key string, it *pickItem) (tea.Cmd, bool) {
		switch key {
		case "delete", "ctrl+d":
			e, ok := a.knownHostEntry(it)
			if !ok {
				return nil, true
			}
			a.askRemoveKnownHost(e, p)
			return nil, true
		}
		return nil, false
	}
	return a.openPicker(p)
}

func knownHostText(e sshx.KnownEntry) string {
	var b strings.Builder
	names := make([]string, 0, len(e.Hosts))
	for _, h := range e.Hosts {
		names = append(names, khHostName(h))
	}
	if e.Hashed {
		names = append(names, i18n.T("(verschlüsselter Name)"))
	}
	fmt.Fprintf(&b, "%s %s\n", i18n.T("Server:"), strings.Join(names, ", "))
	fmt.Fprintf(&b, "%s %s\n", i18n.T("Typ:"), e.Type)
	fmt.Fprintf(&b, "%s %s\n", i18n.T("Fingerprint:"), e.Fingerprint)
	if e.Marker != "" {
		fmt.Fprintf(&b, "%s %s\n", i18n.T("Markierung:"), e.Marker)
	}
	return b.String()
}

func (a *App) showKnownHost(e sshx.KnownEntry) {
	body := knownHostText(e) + "\n" + i18n.T("Vergleichen am Server: ssh-keygen -lf /etc/ssh/ssh_host_*_key.pub")
	a.modal = &modal{kind: mText, title: i18n.T("Host-Key"), lines: strings.Split(body, "\n"), copy: e.Fingerprint}
}

func (a *App) askRemoveKnownHost(e sshx.KnownEntry, p *picker) {
	body := knownHostText(e) + "\n" + i18n.T("Danach fragt sshTermy beim nächsten Verbinden wie bei einem neuen Server nach dem Schlüssel. Ist Sync an, kann ein anderer Rechner den Eintrag wieder mitbringen.") + "\n\n" + i18n.T("Eintrag löschen?")
	a.modal = confirmModal(i18n.T("Host-Key löschen"), body, func() tea.Cmd {
		if err := a.hostKeys.Remove(e.Line); err != nil {
			a.flashErr(i18n.T("Host-Key nicht gelöscht: ") + humanErr(err))
			return nil
		}
		if a.audit != nil {
			a.audit.Add(audit.EvSettings, strings.Join(e.Hosts, ","), "Host-Key gelöscht: "+e.Fingerprint)
		}
		a.flash(i18n.T("Host-Key gelöscht"))
		if a.pick == p {
			p.items = a.knownHostItems()
			if p.sel >= len(p.visible()) {
				p.sel = max(0, len(p.visible())-1)
			}
		}
		return nil
	})
}
