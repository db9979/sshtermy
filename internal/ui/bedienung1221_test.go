package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
)

// Strg+G/F/T gehören im Vollbild (nano, vim, less) dem Programm.
func TestCtrlKeysPassThroughInAltScreen(t *testing.T) {
	a := dangerApp(t)
	s, out := typedSession(domain.Connection{ID: "c1", Alias: "lab"}, "$ ", "")
	a.sessions, a.cur = []*session{s}, 0
	_, _ = s.term.Write([]byte("\x1b[?1049h")) // nano startet
	for _, k := range []string{"ctrl+g", "ctrl+f", "ctrl+t"} {
		a.updateTerminal(keyPressOf(k))
	}
	if a.modal != nil || s.search.open {
		t.Fatalf("Taste abgefangen: modal=%v suche=%v", a.modal, s.search.open)
	}
	waitFor(t, func() bool {
		got := out.String()
		return strings.Contains(got, "\x07") && strings.Contains(got, "\x06") && strings.Contains(got, "\x14")
	})

	// Ohne Vollbild bleiben Suche und Aufteilung bei sshTermy.
	s2, out2 := typedSession(domain.Connection{ID: "c2", Alias: "lab2"}, "$ ", "")
	a.sessions, a.cur = []*session{s2}, 0
	a.updateTerminal(keyPressOf("ctrl+f"))
	if !s2.search.open {
		t.Fatal("Strg+F am Prompt öffnet die Suche nicht mehr")
	}
	if strings.Contains(out2.String(), "\x06") {
		t.Fatal("Strg+F am Prompt öffnet die Suche nicht mehr")
	}
}

// Strg+G am leeren Prompt geht an die Shell (Hinweis kommt trotzdem),
// mit getipptem Satz nimmt sshTermy die Taste.
func TestCtrlGOnlyWithTypedText(t *testing.T) {
	a := dangerApp(t)
	s, out := typedSession(domain.Connection{ID: "c1", Alias: "lab"}, "$ ", "")
	a.sessions, a.cur = []*session{s}, 0
	a.updateTerminal(keyPressOf("ctrl+g"))
	waitFor(t, func() bool { return strings.Contains(out.String(), "\x07") }) // leerer Prompt: an die Shell
	s2, out2 := typedSession(domain.Connection{ID: "c2", Alias: "lab"}, "$ ", "größte ordner zuerst")
	a.sessions, a.cur = []*session{s2}, 0
	a.updateTerminal(keyPressOf("ctrl+g"))
	s2.term.SendText("§") // Marke: alles davor ist angekommen
	waitFor(t, func() bool { return strings.Contains(out2.String(), "§") })
	if strings.Contains(out2.String(), "\x07") {
		t.Fatal("getippter Satz: Strg+G ging an die Shell statt zum Befehl")
	}
}

// Esc im Formular: unverändert sofort zu, geändert erst nachfragen.
func TestFormEscAsksWhenDirty(t *testing.T) {
	a := dangerApp(t)
	a.scr = scrManager
	esc := tea.KeyPressMsg{Code: tea.KeyEscape}

	a.openSettings()
	a.updateForm(esc)
	if a.form != nil || a.scr != scrManager || a.modal != nil {
		t.Fatalf("unverändert: Esc schließt nicht sofort (scr=%v modal=%v)", a.scr, a.modal)
	}

	a.openSettings()
	a.form.setFocus(1) // Base-URL
	a.updateForm(tea.KeyPressMsg{Code: 'x', Text: "x"})
	a.updateForm(esc)
	if a.form == nil || a.modal == nil || a.modal.kind != mConfirm {
		t.Fatal("geändert: Esc hat die Eingabe ohne Rückfrage verworfen")
	}
	a.modalKey(tea.KeyPressMsg{Code: 'n', Text: "n"})
	if a.form == nil || a.scr != scrSettings {
		t.Fatal("n muss das Formular offen lassen")
	}
	a.updateForm(esc)
	a.modalKey(tea.KeyPressMsg{Code: 'j', Text: "j"})
	if a.form != nil || a.scr != scrManager {
		t.Fatal("j verwirft und schließt")
	}
}

// Einstellungen und Tastenkürzel aus dem Terminal führen dorthin zurück.
func TestSettingsAndKeysReturnToTerminal(t *testing.T) {
	a := dangerApp(t)
	s, _ := typedSession(domain.Connection{ID: "c1", Alias: "lab"}, "$ ", "")
	a.sessions, a.cur = []*session{s}, 0

	a.scr = scrTerminal
	a.openSettings()
	a.updateForm(tea.KeyPressMsg{Code: tea.KeyEscape})
	if a.scr != scrTerminal {
		t.Fatalf("Einstellungen: zurück nach %v statt ins Terminal", a.scr)
	}

	a.scr = scrTerminal
	a.openKeys()
	a.updateKeys(tea.KeyPressMsg{Code: tea.KeyEscape})
	if a.scr != scrTerminal {
		t.Fatalf("Tastenkürzel: zurück nach %v statt ins Terminal", a.scr)
	}

	a.scr = scrManager
	a.openKeys()
	a.updateKeys(tea.KeyPressMsg{Code: tea.KeyEscape})
	if a.scr != scrManager {
		t.Fatal("aus dem Manager geöffnet: zurück in den Manager")
	}
}

// q heißt in den Unteransichten „zurück“, im Manager tut es nichts mehr;
// Schnellbefehle bearbeiten liegt auf F9 (wie die Liste im Terminal).
func TestManagerQDoesNothing(t *testing.T) {
	g := newGold(t, i18n.DE, 120, 40, true)
	a := g.a
	if a.scr != scrManager || len(a.mgrRows()) == 0 {
		t.Skip("kein Manager mit Verbindungen")
	}
	for i, r := range a.mgrRows() {
		if !r.isFolder() {
			a.mgr.sel = i
			break
		}
	}
	a.updateManager(keyPressOf("q"))
	if a.scr != scrManager || a.form != nil || a.modal != nil {
		t.Fatalf("q im Manager öffnet etwas: scr=%v", a.scr)
	}
	if got := a.keys.label(actQuickEdit); got != "F9" {
		t.Fatalf("Schnellbefehle bearbeiten: %q", got)
	}
	a.updateManager(keyPressOf("f9"))
	if a.scr != scrQuickForm {
		t.Fatalf("F9 öffnet die Schnellbefehle nicht (scr=%v)", a.scr)
	}
	if !strings.Contains(managerLetters, "q") || !strings.Contains(managerLetters, "l") || !strings.Contains(managerLetters, "p") {
		t.Fatal("managerLetters unvollständig")
	}
	if c := a.keys.conflicts(); c[actQuickEdit] != "" {
		t.Fatalf("F9 kollidiert mit %s", c[actQuickEdit])
	}
}

// Rückfragen: ⏎ bestätigt nicht, sagt aber, was gilt; j/n per yesNo
// (Feststelltaste) auch beim Einfügen.
func TestConfirmEnterHintAndYesNo(t *testing.T) {
	a := dangerApp(t)
	yes := false
	a.modal = confirmModal("Tab schließen?", "x", func() tea.Cmd { yes = true; return nil })
	a.modalKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	if yes || a.modal == nil {
		t.Fatal("⏎ darf nicht bestätigen")
	}
	if !strings.Contains(ansi.Strip(a.modalView()), " j  ja,  n  nein") {
		t.Fatal("kein Hinweis nach ⏎")
	}
	a.modalKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	if strings.Count(a.modal.body, "j = ja") != 1 {
		t.Fatal("Hinweis doppelt")
	}
	a.modalKey(tea.KeyPressMsg{Code: 'J', Text: "J", Mod: tea.ModCapsLock})
	if !yes {
		t.Fatal("J (Feststelltaste) bestätigt nicht")
	}

	s, out := typedSession(domain.Connection{ID: "c1", Alias: "lab"}, "$ ", "")
	a.sessions, a.cur = []*session{s}, 0
	a.modal = &modal{kind: mPaste, paste: &pasteCheck{sid: s.id, text: "echo hi"}}
	a.modalKey(tea.KeyPressMsg{Code: 'Y', Text: "Y", Mod: tea.ModCapsLock})
	if a.modal != nil {
		t.Fatal("Y (Feststelltaste) fügt nicht ein")
	}
	waitFor(t, func() bool { return strings.Contains(out.String(), "echo hi") })
}
