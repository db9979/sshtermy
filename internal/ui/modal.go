package ui

import (
	"context"
	"runtime"
	"strings"
	"time"
	"unicode"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/crash"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/update"
	"github.com/db9979/sshtermy/internal/version"
)

type modalKind int

const (
	mHostKey modalKind = iota
	mSecret
	mConfirm
	mAbout
	mHelp
	mBusy
	mChangelog
	mTour
	mPaste  // Einfügeschutz (pasteguard.go)
	mMenu   // Kontextmenü, z. B. zu Links (links.go)
	mInfo   // Ergebnis anzeigen (Ping)
	mInput  // eine Zeile Text (Ordnername)
	mQuick  // Schnellbefehle (quick.go)
	mText   // blätterbarer Text (Config-Diff, Konfiguration)
	mLLM    // KI-Status (llmhealth.go)
	mDanger // Gefahren-Check beim Tippen (dangerguard.go)
	mCrash  // Absturzbericht der letzten Sitzung (crash.go)
	mLayout // Auswahl der Aufteilung (layout.go)
)

type modal struct {
	kind       modalKind
	copy       string // mText: c kopiert diesen Text
	vuln       bool   // mText: Ergebnis des Sicherheitschecks über einen Ordner (vulnfolder.go)
	fw         bool   // mText: Firmware-Hinweise (firmware.go)
	patch      bool   // mText: Patch-Runde (patchround.go)
	harden     bool   // mText: Härtungs-Check (harden.go)
	tls        bool   // mText: TLS-Prüfer (tlsview.go)
	keyinv     bool   // mText: Schlüssel-Inventar, ein Schlüssel (keyinv.go)
	inv        bool   // mText: Inventar & Änderungen (inventory.go)
	brf        bool   // mText: Steckbrief (brief.go)
	tun        bool   // mText: Tunnel-Suche (tunnels.go)
	alr        bool   // mText: Alarm aus dem Monitoring (alerts.go)
	mail       string // mText: m öffnet diese mailto:-Adresse im Mailprogramm
	title      string
	body       string
	hk         hostKeyAskMsg
	sec        secretAskMsg
	in         textinput.Model
	onYes      func() tea.Cmd
	onText     func(string) tea.Cmd // nur Texteingabe
	onCancel   func() tea.Cmd       // Texteingabe mit Esc verlassen (optional)
	stop       func()               // mBusy: Esc bricht die laufende Arbeit ab (optional)
	live       func() string        // mBusy: Text bei jedem Zeichnen neu (Update-Fortschritt, updprogress.go)
	ctx        helpCtx              // nur Hilfe: aktueller Bereich
	helpTab    int                  // nur Hilfe: gewählter Reiter (helpTabs)
	filter     string               // nur Hilfe: getippter Suchtext über alle Reiter
	helpMinH   int                  // nur Hilfe: kleinste Höhe, damit der Rahmen beim Reiterwechsel stehen bleibt (steady.go)
	helpSel    int                  // nur Hilfe: gewählte Zeile (-1 = keine)
	helpRows   [][2]string          // nur Hilfe: sichtbare Zeilen (Taste, Text) beim letzten Zeichnen
	helpGo     int                  // nur Hilfe: 1 = Zeile ausführen, 2 = in der Palette zeigen
	helpFollow bool                 // nur Hilfe: Auswahl beim nächsten Zeichnen sichtbar machen
	scroll     int                  // Hilfe/Changelog/Text: Scroll-Position; Schnellbefehle: Auswahl
	quickSID   int                  // nur Schnellbefehle: Sitzung
	armed      int                  // nur Schnellbefehle: roter Befehl nach dem ersten ⏎
	lines      []string             // Changelog/Text: fertig gestaltete Zeilen
	relines    func() []string      // Text: Zeilen bei jedem Zeichnen neu (klickbare Karte, topo.go)
	styled     bool                 // Text: Zeilen tragen schon Farben (ANSI)

	paste    *pasteCheck // nur Einfügeschutz
	danger   *dangerAsk  // nur Gefahren-Check
	items    []menuItem  // nur Menü
	sel      int         // nur Menü: Auswahl
	at       [2]int      // nur Menü: Bildschirmposition (Mauszeiger)
	anchored bool        // am Mauszeiger statt mittig
	hints    [][2]string // Tastenhinweise (setzt modalView aus modalKeys)

	crash *crash.Report             // nur Absturzbericht
	recap bool                      // Menü ist der Rückblick des Begleiters (companion.go)
	quit  bool                      // Rückfrage beim Beenden (quitask.go)
	alt   map[string]func() tea.Cmd // Bestätigung: weitere Tasten (z. B. a = abkoppeln)

	guardUntil time.Time // von selbst aufgegangen: bis dahin keine Tasten (modalguard.go)
	twice      bool      // Bestätigen: Gefahr, j zweimal
	enterHint  bool      // ⏎ gedrückt: Hinweis „j = ja, n = nein“ steht schon da
	yesArmed   bool      // erstes j bei twice gedrückt
}

func hostKeyModal(m hostKeyAskMsg) *modal {
	return &modal{kind: mHostKey, title: i18n.T("Unbekannter Host"), hk: m,
		body: i18n.T("Der Server ") + m.host + i18n.T(" ist noch nicht bekannt.\n\n") +
			i18n.T("Schlüssel: ") + m.typ + i18n.T("\nFingerprint: ") + m.fp + "\n\n" +
			i18n.T("Vergleiche den Fingerprint mit dem Server (ssh-keygen -lf /etc/ssh/ssh_host_*_key.pub).")}
}

func secretModal(m secretAskMsg) *modal {
	in := newInput("", true)
	in.Focus()
	return &modal{kind: mSecret, title: i18n.T("Eingabe nötig"), body: m.label, sec: m, in: in}
}

func confirmModal(title, body string, yes func() tea.Cmd) *modal {
	return &modal{kind: mConfirm, title: title, body: body, onYes: yes}
}

type applyDoneMsg struct{ err error }

func (a *App) aboutModal() *modal {
	// Kopf, Version und Sicherheit malt aboutView; body trägt nur, was sich
	// ändert (Update verfügbar, installiert).
	b := ""
	if a.rel != nil {
		b += i18n.T("↑ Neue Version v") + a.rel.Version + i18n.T(" verfügbar.\n") + firstLines(cleanNotes(a.rel.Notes), 6)
		if cmd := update.Managed(); cmd != "" {
			b += "\n\n" + i18n.T("Aktualisieren mit: ") + cmd
		} else if !update.Signed() {
			b += "\n\n" + unsignedNote()
		}
	} else if a.restartPending != "" {
		b += "v" + a.restartPending + i18n.T(" ist installiert.")
	}
	b = strings.TrimRight(b, "\n")
	return &modal{kind: mAbout, title: i18n.T("Über ") + version.Name, body: b}
}

// aboutView: Inhalt von „Über sshTermy“: Logo mit Name und Version, darunter
// Abschnitte mit Überschrift und bündigen Bezeichnungen statt Fließtext.
func aboutView(s Styles, w int, extra string) string {
	t := s.T
	acc := lipgloss.NewStyle().Foreground(t.Accent).Bold(true)
	lbl := s.Muted.Width(12)
	section := func(title string) string {
		rule := max(0, w-lipgloss.Width(title)-4)
		return acc.Render("── "+title+" ") + s.Muted.Render(strings.Repeat("─", rule))
	}
	row := func(k, v string) string { return lbl.Render(k) + s.Text.Render(v) }
	ver := "v" + version.Version
	if version.Version == "dev" {
		ver = "dev"
	}
	logo := s.Logo.Render(">_")
	pad := strings.Repeat(" ", lipgloss.Width(logo)+2)
	head := logo + "  " + s.Text.Bold(true).Render(version.Name) + "  " + lipgloss.NewStyle().Foreground(t.OK).Render(ver) + "\n" +
		pad + s.Text.Render(i18n.T(version.Slogan)) + "\n" +
		pad + s.Muted.Render(i18n.T(version.Idea)+" · "+i18n.T("MIT-Lizenz"))
	build := version.Commit
	if d, err := time.Parse(time.RFC3339, version.Date); err == nil {
		build += " · " + d.Local().Format("02.01.2006 15:04")
	}
	lines := []string{head, "",
		section(i18n.T("Version")),
		row(i18n.T("Build"), build),
		row(i18n.T("System"), runtime.GOOS+"/"+runtime.GOARCH),
		row(i18n.T("Quelle"), "github.com/"+version.Repo),
		"",
		section(i18n.T("Sicherheit")),
		row(i18n.T("Tresor"), "AES-256-GCM · Argon2id · DPAPI (Windows)"),
		row(i18n.T("Hosts"), i18n.T("Host-Key-Prüfung beim ersten Verbinden (TOFU)")),
		row(i18n.T("KI"), i18n.T("ohne Werkzeuge: jeder Befehl braucht deine Bestätigung")),
		"",
		lipgloss.NewStyle().Foreground(t.Danger).Render("♥ ") + s.Text.Render(i18n.T("Gefällt dir sshTermy? ")) + s.Muted.Render(version.Coffee),
	}
	if extra != "" {
		lines = append(lines, "", section(i18n.T("Update")), s.Text.Render(extra))
	}
	return ansi.Wrap(strings.Join(lines, "\n"), w, "")
}

// unsignedNote: Hinweis für Builds ohne eingebauten Update-Schlüssel.
func unsignedNote() string {
	return i18n.T("▲ Dieser Build prüft die Signatur von Updates nicht (selbst gebaut, ohne UPDATE_PUBKEY).\n") +
		i18n.T("  Geprüft wird nur die Prüfsumme; wer das GitHub-Konto übernimmt, könnte ein Update unterschieben.\n") +
		i18n.T("  Sicherer: die offizielle Version installieren (github.com/db9979/sshtermy/releases).")
}

// cleanNotes: Release-Notizen ohne Markdown-Überschriften und Leerzeilen,
// Listenpunkte als „•“ (für den Dialog „Über sshTermy“).
func cleanNotes(s string) string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		if r, ok := strings.CutPrefix(l, "- "); ok {
			l = "• " + r
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

func firstLines(s string, n int) string {
	l := strings.Split(strings.TrimSpace(s), "\n")
	if len(l) > n {
		l = append(l[:n], "…")
	}
	return strings.Join(l, "\n")
}

// yesNo: 1 = ja (j/y), -1 = nein (n/Esc), 0 = andere Taste. Groß/klein egal
// (Feststelltaste) und unabhängig davon, ob das Terminal Text mitliefert
// (Windows-Konsole liefert je nach Modus nur Code/BaseCode).
func yesNo(k tea.KeyPressMsg) int {
	if k.Code == tea.KeyEscape {
		return -1
	}
	if k.Mod&^(tea.ModShift|tea.ModCapsLock|tea.ModNumLock) != 0 {
		return 0
	}
	rs := []rune{k.Code, k.ShiftedCode, firstRune(k.Text)}
	if k.Code == 0 {
		rs = append(rs, k.BaseCode) // Windows-VT-Eingabe: Zeichen nur in BaseCode
	}
	// BaseCode sonst nicht: das ist die US-Tastenposition (deutsches „z“ wäre „y“).
	for _, r := range rs {
		switch unicode.ToLower(r) {
		case 'j', 'y':
			return 1
		case 'n':
			return -1
		}
	}
	return 0
}

func firstRune(s string) rune {
	for _, r := range s {
		return r
	}
	return 0
}

func (a *App) modalKey(k tea.KeyPressMsg) tea.Cmd {
	m := a.modal
	if m.guarded(time.Now()) {
		return nil // gerade aufgegangen: die Taste galt noch etwas anderem
	}
	key := k.String()
	switch m.kind {
	case mBusy:
		if key == "esc" && m.stop != nil {
			m.stop()
			a.modal = nil
		}
		return nil
	case mHostKey:
		switch yesNo(k) {
		case 1:
			m.hk.reply <- true
			a.modal = nil
		case -1:
			m.hk.reply <- false
			a.modal = nil
		}
		return nil
	case mSecret:
		switch key {
		case "enter":
			m.sec.reply <- m.in.Value()
			a.modal = nil
			return nil
		case "esc":
			m.sec.reply <- "\x00cancel"
			a.modal = nil
			return nil
		}
		var cmd tea.Cmd
		m.in, cmd = m.in.Update(k)
		return cmd
	case mConfirm:
		if f := m.alt[key]; f != nil {
			a.modal = nil
			return f()
		}
		switch yesNo(k) {
		case 1:
			if m.twice && !m.yesArmed {
				m.yesArmed = true
				m.body += "\n\n" + i18n.T("▲ Gefahr: zum Ausführen nochmal j drücken")
				return nil
			}
			a.modal = nil
			if m.onYes != nil {
				return m.onYes()
			}
		case -1:
			a.modal = nil
			if m.onCancel != nil {
				return m.onCancel()
			}
		default:
			// ⏎ bestätigt hier absichtlich nicht (oft löscht/schließt „ja“
			// etwas); statt still nichts zu tun, sagen, welche Taste gilt.
			if key == "enter" && !m.enterHint {
				m.enterHint = true
				m.body += "\n\n" + i18n.T("j = ja, n = nein")
			}
		}
	case mAbout:
		switch key {
		case "u":
			if a.rel != nil && update.Managed() == "" {
				rel := a.rel
				apply := func() tea.Cmd {
					ctx, cancel := context.WithCancel(context.Background())
					prog := &update.Progress{}
					ctx = update.WithProgress(ctx, prog)
					a.modal = &modal{kind: mBusy, title: "Update", live: func() string { return updateProgressText(rel.Version, prog.Snapshot()) }, stop: cancel}
					return func() tea.Msg { defer cancel(); return applyDoneMsg{update.Apply(ctx, rel)} }
				}
				if !update.Signed() {
					a.modal = confirmModal(i18n.T("Update ohne Signaturprüfung?"), unsignedNote()+"\n\n"+
						i18n.T("j = trotzdem installieren · n = abbrechen"), apply)
					return nil
				}
				return apply()
			}
		case "c":
			a.modal = nil
			a.flash(i18n.T("Suche nach Updates …"))
			return a.checkUpdate()
		case "r":
			if a.restartPending != "" {
				return a.askRestart()
			}
		case "w":
			a.modal = a.changelogModal(nil)
		case "b":
			return a.openURL(version.Coffee)
		case "l":
			cmd := a.toggleLang()
			a.modal = a.aboutModal()
			return cmd
		case "esc", "q", "enter":
			a.modal = nil
		}
	case mInput:
		return a.inputKey(k)
	case mPaste:
		return a.pasteKey(k)
	case mDanger:
		return a.dangerKey(k)
	case mMenu:
		return a.menuKey(key)
	case mTasks:
		return a.tasksKey(key)
	case mLLM:
		return a.llmStatusKey(key)
	case mLayout:
		return a.layoutKey(key)
	case mCrash:
		return a.crashKey(key)
	case mInfo:
		if key == "esc" || key == "enter" || key == "q" {
			a.modal = nil
		}
	case mHelp:
		if m.helpKey(key) {
			a.modal = nil
			if m.helpGo != 0 {
				return a.helpGoCmd(m)
			}
		}
	case mChangelog:
		if key == "b" {
			return a.openURL(version.Coffee)
		}
		if m.changelogKey(key, a.h) {
			a.modal = nil
		}
	case mTour:
		return a.tourKey(key)
	case mQuick:
		return a.quickModalKey(key)
	case mText:
		if m.patch {
			if cmd, ok := a.patchKey(key); ok {
				return cmd
			}
		}
		if m.keyinv {
			if cmd, ok := a.keyinvKey(key); ok {
				return cmd
			}
		}
		if m.inv {
			if cmd, ok := a.invKey(key); ok {
				return cmd
			}
		}
		if m.brf {
			if cmd, ok := a.briefKey(key); ok {
				return cmd
			}
		}
		if m.tun {
			if cmd, ok := a.tunKey(key); ok {
				return cmd
			}
		}
		if m.alr {
			if cmd, ok := a.alertKey(key); ok {
				return cmd
			}
		}
		if m.textKey(key) {
			a.modal = nil
		}
	}
	return nil
}

func (m *modal) view(s Styles, w, h int) string {
	if m.kind == mHelp {
		return m.helpView(s, w, h)
	}
	if m.kind == mChangelog {
		return m.changelogView(s, w, h)
	}
	if m.kind == mTour {
		return m.tourView(s, w)
	}
	if m.kind == mText {
		if m.relines != nil {
			m.lines = m.relines()
		}
		return m.textView(s, w, h)
	}
	d := dialog{title: m.title, keys: m.hints, width: dialogInner(w)}
	switch m.kind {
	case mHostKey, mCrash:
		d.icon, d.tone = "▲", s.T.Warn
	case mConfirm:
		d.icon = "?"
	case mAbout:
		d.icon, d.iconAs = "◆", "about"
	case mBusy:
		d.icon, d.tone, d.noClose = "◌", s.T.AI, true
	case mInfo:
		d.icon = "i"
	case mInput:
		d.icon = "»"
	case mSecret:
		d.icon = "*"
	}
	text := m.body
	if m.live != nil {
		text = m.live()
	}
	body := ansi.Wrap(keyText(s.Text, text), d.width, "")
	if m.kind == mAbout {
		body = aboutView(s, d.width, m.body)
	}
	switch m.kind {
	case mInput:
		body += "\n\n" + themedInput(m.in)
	case mSecret:
		body += "\n\n" + themedInput(m.in) + "\n\n" + s.Muted.Render(i18n.T("Wird nicht gespeichert."))
	}
	d.body = body
	if m.kind != mAbout && m.kind != mHostKey && m.kind != mInput && m.kind != mSecret {
		d.width = 0 // kurze Dialoge nur so breit wie nötig
	}
	return s.dialog(d, w)
}

// helpAreaH: Höhe, mit der die Hilfe rechnet. Im Terminal liegen unter dem
// Inhalt noch die untere Rahmenzeile und eine Leerzeile vor der Tastenleiste;
// die mittig gesetzte Hilfe darf beide nicht überdecken (sonst stünde ihr
// unterer Rand unter dem Tab-Rahmen).
func (a *App) helpAreaH() int {
	if a.scr == scrTerminal {
		return max(8, a.h-3)
	}
	return a.h
}

// modalView: Dialoge, die das App-Objekt brauchen (Zonen, Breite), sonst view.
func (a *App) modalView() string {
	switch a.modal.kind {
	case mPaste:
		return a.pasteView(a.modal)
	case mDanger:
		return a.dangerView(a.modal)
	case mMenu:
		return a.menuView(a.modal)
	case mTasks:
		return a.tasksView()
	case mQuick:
		return a.quickModalView(a.modal)
	case mLLM:
		return a.llmStatusView()
	case mLayout:
		return a.layoutView()
	case mHelp:
		a.modal.hints = a.modalKeys()
		m, h := a.modal, a.helpAreaH()
		minH := a.steadyMinH("help") // steady.go: Fenster springt nicht
		if minH == 0 {
			// Höhe des höchsten Reiters vorab, an einer Kopie gemessen
			for i := range helpTabs {
				c := *m
				c.helpTab, c.filter, c.scroll, c.helpSel, c.helpMinH = i+1, "", 0, -1, 0
				minH = max(minH, lipgloss.Height(c.helpView(a.s, a.w, h)))
			}
		}
		m.helpMinH = minH
		box := m.helpViewZ(a.s, a.w, h, &helpMouse{z: &a.z, press: a.pressKey})
		a.steadyNote(lipgloss.Height(box))
		return box
	}
	a.modal.hints = a.modalKeys()
	return a.modal.view(a.s, a.w, a.h)
}
