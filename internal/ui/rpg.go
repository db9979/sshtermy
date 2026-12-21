package ui

// Deimelis: das Rollenspiel in sshTermy (internal/rpg). Diese Datei hängt
// es an die Oberfläche: öffnen (Alt+R), parken (F10, Tab-Wechsel, Sperren,
// Beenden), schließen (F10 zweimal schnell) und die Marke in der Kopfzeile.
//
// Meilenstein 1 ist ein Gerüst und bleibt verborgen, bis Welt, Held und
// Kampf spielbar sind: Nur mit SSHTERMY_RPG=1 oder `sshtermy -rpg` gibt es
// Deimelis. SSHTERMY_NO_RPG schaltet es immer ab.

import (
	"errors"
	"math/rand/v2"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/save"
	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/view"
)

// rpgReleased: Deimelis ist für alle sichtbar (ab Meilenstein 5).
const rpgReleased = false

// rpgKey: öffnet bzw. setzt fort. Solange Deimelis verborgen ist, steht die
// Taste nicht im Tasteneditor; belegt der Nutzer Alt+R selbst, gilt seine
// Belegung.
const rpgKey = "alt+r"

// rpgDoubleF10: zweites F10 so schnell nach dem Parken schließt das Spiel.
const rpgDoubleF10 = 600 * time.Millisecond

// rpgEnv: Umgebungsvariablen zum Ein- und Abschalten.
const (
	rpgEnvOn  = "SSHTERMY_RPG"
	rpgEnvOff = "SSHTERMY_NO_RPG"
)

// EnableRPG: `sshtermy -rpg` schaltet das verborgene Spiel für diesen Start
// frei (auch für einen Hintergrunddienst, der die Umgebung erbt).
func EnableRPG() { _ = os.Setenv(rpgEnvOn, "1") }

// rpgAvailable: gibt es Deimelis in diesem Start?
func rpgAvailable() bool {
	if os.Getenv(rpgEnvOff) != "" {
		return false
	}
	return rpgReleased || os.Getenv(rpgEnvOn) == "1"
}

// rpgState: geöffnetes Spiel. Geparkt läuft kein Schreiber und keine
// Sperre; beim Fortsetzen wird der Stand neu von der Platte gelesen, damit
// ein anderes Fenster dazwischen weiterspielen konnte.
type rpgState struct {
	g        *game.Game
	st       *save.Store
	w        *save.Writer // nil, solange geparkt
	back     screen       // Ansicht vor dem Öffnen
	active   bool         // gerade zu sehen
	parkedAt time.Time    // für F10 zweimal schnell
	lastAct  time.Time    // letzte Eingabe (Spielzeit)
	touched  time.Time    // letztes Lebenszeichen der Sperre
}

// StartRPG: nach dem Entsperren gleich Deimelis öffnen (`sshtermy -rpg`).
func (a *App) StartRPG() { a.rpgPending = rpgAvailable() }

// rpgKeyFree: Alt+R gehört keiner anderen Aktion.
func (a *App) rpgKeyFree() bool {
	for _, ks := range a.keys.keys {
		for _, k := range ks {
			if k == rpgKey {
				return false
			}
		}
	}
	return true
}

// rpgOpenKey: Taste zum Öffnen gedrückt (und Deimelis verfügbar)?
func (a *App) rpgOpenKey(key string) bool {
	return key == rpgKey && rpgAvailable() && a.rpgKeyFree()
}

func rpgErrText(err error) string {
	switch {
	case errors.Is(err, save.ErrLocked):
		return i18n.T("Deimelis ist in einem anderen sshTermy-Fenster offen.")
	case errors.Is(err, save.ErrTooNew):
		return i18n.T("Der Spielstand stammt von einer neueren sshTermy-Version. Bitte zuerst aktualisieren.")
	case errors.Is(err, save.ErrNotSave), errors.Is(err, game.ErrState):
		return i18n.T("Der Spielstand ist beschädigt und lässt sich nicht laden.")
	}
	return i18n.T("Deimelis: ") + err.Error()
}

// openRPG öffnet Deimelis oder setzt es fort. force übernimmt den
// Spielstand aus einem anderen Fenster.
func (a *App) openRPG(force bool) tea.Cmd {
	if !rpgAvailable() || a.scr == scrRPG || a.scr == scrUnlock || a.lock != nil {
		return nil
	}
	now := time.Now()
	r := a.rpg
	if r == nil {
		st, err := save.Open(a.st.Dir)
		if err != nil {
			a.flashErr(rpgErrText(err))
			return nil
		}
		r = &rpgState{st: st}
	}
	if err := r.st.Lock(force, now); err != nil {
		if errors.Is(err, save.ErrLocked) {
			a.modal = confirmModal(i18n.T("Deimelis ist schon offen"),
				i18n.T("Deimelis läuft in einem anderen sshTermy-Fenster. Hier übernehmen? Das andere Fenster parkt das Spiel dann beim nächsten Zug."),
				func() tea.Cmd { return a.openRPG(true) })
			return nil
		}
		a.flashErr(rpgErrText(err))
		return nil
	}
	g, err := rpgLoad(r.st, now)
	if err != nil {
		r.st.Unlock()
		a.flashErr(rpgErrText(err))
		return nil
	}
	r.g = g
	r.w = save.NewWriter(r.st, time.Now)
	r.back = a.scr
	r.active, r.lastAct, r.touched = true, now, now
	a.rpg = r
	a.scr = scrRPG
	a.rpgSubmit() // neue Welt gleich auf die Platte
	return nil
}

// rpgLoad: Spielstand lesen oder eine neue Welt beginnen.
func rpgLoad(st *save.Store, now time.Time) (*game.Game, error) {
	data, tampered, err := st.Load()
	if errors.Is(err, save.ErrNoSave) {
		return game.New(seed.Random(rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))), game.Normal, now), nil
	}
	if err != nil {
		return nil, err
	}
	return game.Load(data, tampered)
}

func (a *App) rpgSubmit() {
	r := a.rpg
	if r == nil || r.w == nil {
		return
	}
	if data, err := r.g.Marshal(); err == nil {
		r.w.Submit(data)
	}
}

// parkRPG: Spielzeit gutschreiben, speichern, Sperre freigeben. Die Ansicht
// wechselt der Aufrufer (oder sie hat schon gewechselt).
func (a *App) parkRPG() {
	r := a.rpg
	if r == nil || r.w == nil {
		return
	}
	now := time.Now()
	a.rpgPlay(now)
	a.rpgSubmit()
	err := r.w.Close()
	r.w = nil
	r.st.Unlock()
	r.active, r.parkedAt = false, now
	switch {
	case errors.Is(err, save.ErrLocked):
		a.flashErr(i18n.T("Deimelis wurde in einem anderen Fenster übernommen und hier geparkt."))
	case err != nil:
		a.flashErr(i18n.T("Deimelis nicht gespeichert: ") + err.Error())
	}
}

// rpgPlay: Spielzeit seit der letzten Eingabe, höchstens eine Minute
// (wer weggeht, spielt nicht).
func (a *App) rpgPlay(now time.Time) {
	r := a.rpg
	d := min(now.Sub(r.lastAct), time.Minute)
	if d > 0 {
		r.g.AddPlay(d)
	}
	r.lastAct = now
}

// leaveRPG: parken und zur vorigen Ansicht zurück.
func (a *App) leaveRPG() {
	r := a.rpg
	a.parkRPG()
	a.scr = r.back
	if a.scr == scrTerminal && a.current() == nil {
		a.scr = scrManager
	}
	a.flash(i18n.T("Deimelis geparkt · ") + rpgKeyLabel() + i18n.T(" setzt fort"))
}

// closeRPG: Spiel ganz schließen und den Speicher freigeben.
func (a *App) closeRPG() {
	if a.rpg == nil {
		return
	}
	a.parkRPG()
	a.rpg = nil
	a.flash(i18n.T("Deimelis geschlossen"))
}

func rpgKeyLabel() string { return keyLabel(rpgKey) }

// rpgOverlay: Tasten vor allen Ansichten. Öffnen per Alt+R und F10 zweimal
// schnell nach dem Parken (dann wechselt F10 nicht noch einmal die Ansicht).
func (a *App) rpgOverlay(k tea.KeyPressMsg) (tea.Cmd, bool) {
	key := k.String()
	if r := a.rpg; r != nil && !r.active && a.keys.is(actManager, key) && time.Since(r.parkedAt) < rpgDoubleF10 {
		a.closeRPG()
		return nil, true
	}
	if a.rpgOpenKey(key) && a.scr != scrRPG && (a.scr == scrTerminal || a.scr == scrManager || a.scr == scrLogs || a.scr == scrDocker || a.scr == scrVuln || a.scr == scrLogScan) {
		return a.openRPG(false), true
	}
	return nil, false
}

// rpgAfter läuft nach jeder Nachricht: Hat etwas anderes die Ansicht
// gewechselt (Klick auf einen Tab, Sperre, neue Verbindung), wird geparkt.
// Solange gespielt wird, bekommt die Sperre ihr Lebenszeichen.
func (a *App) rpgAfter() {
	r := a.rpg
	if r == nil || !r.active {
		return
	}
	if a.lock != nil && a.scr == scrRPG {
		a.leaveRPG()
		return
	}
	if a.scr != scrRPG {
		a.parkRPG()
		return
	}
	if r.w != nil && errors.Is(r.w.Err(), save.ErrLocked) {
		a.leaveRPG() // anderes Fenster hat übernommen
		return
	}
	if now := time.Now(); now.Sub(r.touched) > 30*time.Second {
		r.st.Touch(now)
		r.touched = now
	}
}

// updateRPG: Eingaben im Spiel. Nichts davon erreicht eine Sitzung.
func (a *App) updateRPG(msg tea.Msg) tea.Cmd {
	r := a.rpg
	if r == nil {
		a.scr = scrManager
		return nil
	}
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	key := k.String()
	switch {
	case a.keys.is(actManager, key):
		a.leaveRPG()
		return nil
	case a.keys.is(actPrevTab, key), a.keys.is(actNextTab, key):
		// Tab-Wechsel parkt: zum vorigen bzw. nächsten Terminal-Tab
		if len(a.sessions) == 0 {
			return nil
		}
		a.leaveRPG()
		a.scr = scrTerminal
		d := 1
		if a.keys.is(actPrevTab, key) {
			d = -1
		}
		if r.back == scrTerminal {
			a.focusSession((a.cur + d + len(a.sessions)) % len(a.sessions))
		}
		return nil
	}
	if r.g.Key(key) {
		a.rpgPlay(time.Now())
		a.rpgSubmit() // Journal nach jedem Zug, in jedem Modus
	}
	return nil
}

// viewRPG: Spielbild in der Fläche zwischen Kopf- und Tastenzeile.
func (a *App) viewRPG() string {
	t := a.s.T
	p := view.Palette{Bg: t.Bg, Surface: t.Surface, Text: t.Text, Muted: t.Muted, Accent: t.Accent,
		Gold: t.Warn, Danger: t.Danger, OK: t.OK, Border: t.Border}
	return view.Render(a.rpg.g, a.w, max(1, a.h-2), p, view.Options{Square: framesSetting != framesRund, English: i18n.English()})
}

func (a *App) rpgKeys() [][2]string {
	return [][2]string{{a.keys.label(actManager), i18n.T("parken")}, {"F1", i18n.T("Hilfe")}, {"hjkl", i18n.T("gehen")}, {".", i18n.T("warten")}}
}

// rpgChip: Marke „Deimelis“ in der Kopfzeile, wie ein eigener Tab. Aktiv
// gefüllt, geparkt gedämpft mit ◌. Klick öffnet bzw. setzt fort.
func (a *App) rpgChip() string {
	r := a.rpg
	if r == nil {
		return ""
	}
	st := a.s
	if r.active {
		return st.TabActive.Background(st.T.Warn).Foreground(inkOn(st.T, st.T.Warn)).Render(activeMark+" Deimelis") + st.Header.Render(" ")
	}
	chip := st.Tab.Foreground(st.T.Muted).Render("◌ Deimelis")
	return a.z.Click(chip, func(tea.Mouse, bool) tea.Cmd { return a.openRPG(false) }) + st.Header.Render(" ")
}

// rpgChipWidth: Platz der Marke (für die Tab-Leiste).
func (a *App) rpgChipWidth() int { return lipgloss.Width(a.rpgChip()) }
