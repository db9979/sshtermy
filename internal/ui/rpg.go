package ui

// Deimelis: das Rollenspiel in sshTermy (internal/rpg). Diese Datei hängt
// es an die Oberfläche: öffnen (Alt+R), parken (F10, Tab-Wechsel, Sperren,
// Beenden), schließen (F10 zweimal schnell) und die Marke in der Kopfzeile.
//
// Seit Meilenstein 5 ist Deimelis für alle da. Ausblenden lässt es sich je
// Rechner in den Einstellungen (NoRPG); SSHTERMY_NO_RPG schaltet es immer ab.

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/paint"
	"github.com/db9979/sshtermy/internal/rpg/round"
	"github.com/db9979/sshtermy/internal/rpg/save"
	"github.com/db9979/sshtermy/internal/rpg/scene"
	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/view"
	"github.com/db9979/sshtermy/internal/rpg/world"
	"github.com/db9979/sshtermy/internal/ui/clickzone"
)

// rpgReleased: Deimelis ist in jedem Build dabei, aber versteckt (rpgKnown).
const rpgReleased = true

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
	g                     *game.Game            // nil, solange noch keine Welt existiert
	setup                 *view.Setup           // Bildschirm „Neue Welt“ offen
	studio                *view.Studio          // Malstube offen (rpgstudio.go)
	wishes                map[string]*view.Wish // Wünsche an Bilder
	painting              string                // dieses Bild entsteht gerade
	next                  *view.Next            // Lauf zu Ende: neues Spiel oder neuer Held? (rpgnext.go)
	tales                 *view.Tales           // Geschichte wählen (Vorrang vor create)
	tale                  string                // gewählte Geschichte und Schwierigkeit
	hard                  int
	create                *view.Create // Held erschaffen (Vorrang vor setup)
	pending               *game.Game   // fertige Welt, wartet auf den Helden
	genStop               context.CancelFunc
	genSeq                int
	st                    *save.Store
	w                     *save.Writer         // nil, solange geparkt
	back                  screen               // Ansicht vor dem Öffnen
	active                bool                 // gerade zu sehen
	parkedAt              time.Time            // für F10 zweimal schnell
	lastAct               time.Time            // letzte Eingabe (Spielzeit)
	touched               time.Time            // letztes Lebenszeichen der Sperre
	conflict              bool                 // zwei Stände nach dem Sync: Auswahl zeigen (rpgsync.go)
	finds                 map[string]game.Find // Fundbuch der vorigen Welt, kommt in die neue mit
	worlds                *view.Worlds         // Welten nebeneinander (rpgworlds.go)
	forge                 *view.Forge          // eigene Abenteuer (rpglibrary.go)
	lib                   *adventure.Library   // Merkzettel dazu
	edit                  *adventure.Editor    // Welt-Editor offen
	trial                 *rpgTrial            // Probespiel zum Abenteuer im Editor
	forged                string               // Abenteuer, aus dem pending stammt
	forgeKey              string               // gemerkte kleine Karte
	forgeMap              []string
	daily                 *view.Daily  // Tageslauf offen (rpgdaily.go)
	round                 *round.Round // Mitspieler (rpgrunde.go), nil: keine Runde
	rounds                *view.Round  // Bildschirm „Runde“ offen
	traced                *game.Game   // hier stehen die Spuren schon
	roundTry              time.Time    // letzter Abgleich
	roundBusy, roundDirty bool
	tell                  rpgTell      // KI-Texte (rpgtell.go)
	muse                  rpgMuse      // Mitautor im Editor (rpgmuse.go)
	tells                 *view.Tell   // Bildschirm „KI-Texte“ offen
	sagaCmd               tea.Cmd      // wartet auf den Rückweg aus dem Zug
	saga                  *view.Saga   // Saga offen
	halls                 *view.Halls  // Hallen der Gefallenen offen
	rewind                *view.Rewind // Rückblick-Auswahl offen
	walk                  []string     // Weg per Mausklick, Schritt für Schritt (rpgmouse.go)
	goal                  rpgGoal      // im Ort: wohin der Weg führt
	walkSeq               int
	pulse                 bool         // Phase des Pulsierens (freie Punkte)
	pulsing               bool         // Takt läuft
	flash                 bool         // Getroffene blitzen gerade auf
	behind                *scene.Stage // dieselbe Szene, abgedunkelt hinter einem Fenster
	finale                *game.Battle // der entschiedene Kampf, solange sein Ende noch läuft (rpgfinale.go)
	finaleOn              bool         // Takt läuft
	stage                 *scene.Stage // Karte, Gruft, Ort und Kampf im eigenen Fenster (rpgscene.go)
	staged                bool         // im letzten Bild zu sehen
	flashing              bool         // Takt zum Ausblenden läuft
}

// StartRPG: nach dem Entsperren gleich Deimelis öffnen (`sshtermy -rpg`).
func (a *App) StartRPG() { a.rpgPending = rpgAvailable() }

// rpgOn: Deimelis ist da und auf diesem Rechner nicht ausgeblendet.
func (a *App) rpgOn() bool {
	return rpgAvailable() && (a.st == nil || !a.st.Settings().NoRPG)
}

// rpgKnown: auf diesem Rechner wurde Deimelis schon entdeckt. Erst dann
// finden es die Suche der Palette und der Sync-Assistent; vorher verrät die
// Oberfläche nichts (Easter Egg, Dominik 2026-12-22).
func (a *App) rpgKnown() bool {
	if !rpgAvailable() || a.st == nil {
		return false
	}
	if a.rpg != nil || a.st.Settings().NoRPG {
		return true
	}
	_, err := os.Stat(filepath.Join(a.st.Dir, save.SubDir, save.File))
	return err == nil
}

// toggleRPG: Deimelis in den Einstellungen ein- oder ausblenden.
func (a *App) toggleRPG() tea.Cmd {
	on := !a.rpgOn()
	if err := a.st.UpdateSettings(func(s *domain.Settings) { s.NoRPG = !on }); err != nil {
		a.flashErr(i18n.T("Einstellung nicht gespeichert: ") + humanErr(err))
		return nil
	}
	if on {
		a.flash(i18n.T("Deimelis ist da · ") + a.rpgKeyLabel() + i18n.T(" öffnet"))
	} else {
		if a.rpg != nil {
			a.closeRPG()
		}
		a.flash(i18n.T("Deimelis ausgeblendet"))
	}
	return nil
}

// rpgOpenKey: Taste zum Öffnen gedrückt (und Deimelis an)?
func (a *App) rpgOpenKey(key string) bool {
	return a.keys.hiddenKey(actRPG, key) && a.rpgOn()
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
	if !a.rpgOn() || a.scr == scrRPG || a.scr == scrUnlock || a.lock != nil {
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
	prev := a.rpg
	a.rpg = r
	r.conflict = a.rpgTakeIncoming(r.st) // Stand von einem anderen Rechner?
	g, err := rpgLoad(r.st)
	if err != nil {
		a.rpg = prev
		r.st.Unlock()
		a.flashErr(rpgErrText(err))
		return nil
	}
	a.rpgFromHalls(g)
	r.halls, r.rewind, r.worlds, r.daily, r.rounds = nil, nil, nil, nil, nil
	r.tells, r.saga, r.forge, r.studio = nil, nil, nil, nil
	a.rpgLoadRound()
	a.rpgLoadTell()
	a.rpgLoadPics()
	a.rpgLoadStudio()
	a.rpgUse(g)
	r.w = save.NewWriter(r.st, time.Now)
	r.back = a.scr
	r.active, r.lastAct, r.touched = true, now, now
	a.rpg = r
	a.scr = scrRPG
	a.rpgSubmit() // neue Welt gleich auf die Platte
	return nil
}

// rpgUse: geladenes Spiel anzeigen (ohne Welt: „Neue Welt“, ohne Held:
// Erschaffung; ein offener Bericht wird zuerst gezeigt).
func (a *App) rpgUse(g *game.Game) {
	r := a.rpg
	r.g, r.setup, r.next, r.tales, r.create, r.pending = g, nil, nil, nil, nil, nil
	switch {
	case g == nil:
		r.setup = newSetup(false) // noch keine Welt: zuerst „Neue Welt“
	case g.NeedsHero() && g.S.Death == nil && g.S.Daily != "":
		a.rpgDailyOver() // Tageslauf vorbei: zurück in die eigene Welt
	case g.NeedsHero() && g.S.Death == nil:
		r.g, r.pending = nil, g // Welt ohne Held
		a.rpgOpenNext()
	}
}

// rpgLoad: Spielstand lesen (nil, nil: noch keiner).
func rpgLoad(st *save.Store) (*game.Game, error) {
	data, tampered, err := st.Load()
	if errors.Is(err, save.ErrNoSave) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return game.Load(data, tampered)
}

func (a *App) rpgSubmit() {
	r := a.rpg
	if r == nil || r.w == nil || r.g == nil {
		return
	}
	if data, err := r.g.Marshal(); err == nil {
		r.w.Submit(data)
	}
}

// parkRPG: Spielzeit gutschreiben, speichern, Sperre freigeben. Die Ansicht
// wechselt der Aufrufer (oder sie hat schon gewechselt).
func (a *App) parkRPG() {
	a.rpgEditSave()
	r := a.rpg
	if r == nil || r.w == nil {
		return
	}
	now := time.Now()
	if r.genStop != nil {
		r.genStop() // Welt entsteht gerade: abbrechen
		r.genStop = nil
		if r.setup != nil {
			r.setup.Busy = false
		}
	}
	a.rpgPlay(now)
	a.rpgSubmit()
	err := r.w.Close()
	r.w = nil
	r.st.Unlock()
	r.active, r.parkedAt = false, now
	gfx.SetScene(rpgSlot, nil, 0, 0)
	gfx.SetBackScene(nil, 0, 0)
	stills.clear()
	if a.rpgIn != nil {
		a.rpgTakeIncoming(r.st) // wartender Stand von einem anderen Rechner
	}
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
	if d > 0 && r.g != nil {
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
	a.flash(i18n.T("Deimelis geparkt · ") + a.rpgKeyLabel() + i18n.T(" setzt fort"))
}

// closeRPG: Spiel ganz schließen und den Speicher freigeben.
func (a *App) closeRPG() {
	if a.rpg == nil {
		return
	}
	a.parkRPG()
	if a.rpg != nil {
		a.rpg.endTrial()
	}
	a.rpg = nil
	a.flash(i18n.T("Deimelis geschlossen"))
}

func (a *App) rpgKeyLabel() string { return a.keys.label(actRPG) }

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
	if pm, ok := msg.(tea.PasteMsg); ok && r.tells != nil && r.tells.Typing {
		a.rpgPicType(pm.Content)
		return nil
	}
	if pm, ok := msg.(tea.PasteMsg); ok && r.rounds == nil && r.g != nil && r.g.Voice.Typing {
		a.rpgAskType(pm.Content)
		return nil
	}
	if pm, ok := msg.(tea.PasteMsg); ok && r.edit != nil {
		r.edit.Type(pm.Content)
		return nil
	}
	if pm, ok := msg.(tea.PasteMsg); ok && r.studio != nil {
		return a.rpgStudioKey(tea.KeyPressMsg{Text: strings.Join(strings.Fields(pm.Content), " ")})
	}
	if pm, ok := msg.(tea.PasteMsg); ok && r.forge != nil {
		return a.rpgForgePaste(pm.Content)
	}
	if pm, ok := msg.(tea.PasteMsg); ok && r.rounds != nil {
		return a.rpgRoundPaste(pm.Content)
	}
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	key := k.String()
	r.walk = nil // jede Taste hält einen Weg an
	if !a.keys.is(actManager, key) && a.rpgFinaleSkip() {
		return nil
	}
	if r.conflict && a.rpgIn != nil && !a.keys.is(actManager, key) {
		return a.rpgConflictKey(key)
	}
	if r.studio != nil && !a.keys.is(actManager, key) {
		return a.rpgStudioKey(k)
	}
	if key == rpgStudioKeyName {
		a.rpgOpenStudio()
		return nil
	}
	if r.saga != nil && !a.keys.is(actManager, key) {
		return a.rpgSagaKey(key)
	}
	if r.tells != nil && !a.keys.is(actManager, key) {
		return a.rpgTellKey(k)
	}
	if r.rounds != nil && !a.keys.is(actManager, key) {
		return a.rpgRoundKey(k)
	}
	if r.daily != nil && !a.keys.is(actManager, key) {
		return a.rpgDailyKey(key)
	}
	if r.edit != nil && !a.keys.is(actManager, key) {
		return a.rpgEditKey(k)
	}
	if r.forge != nil && !a.keys.is(actManager, key) {
		return a.rpgForgeKey(k)
	}
	if r.worlds != nil && !a.keys.is(actManager, key) {
		return a.rpgWorldsKey(key)
	}
	if r.next != nil && r.halls == nil && !a.keys.is(actManager, key) {
		return a.rpgNextKey(key)
	}
	if r.tales != nil && !a.keys.is(actManager, key) {
		return a.rpgTalesKey(key)
	}
	if r.create != nil && !a.keys.is(actManager, key) {
		return a.rpgCreateKey(k)
	}
	if r.setup != nil && !a.keys.is(actManager, key) {
		return a.rpgSetupKey(k)
	}
	switch {
	case a.keys.is(actManager, key):
		a.rpgLeaveKey()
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
	if r.halls != nil {
		a.rpgHallsKey(key)
		return nil
	}
	if r.rewind != nil {
		a.rpgRewindKey(key)
		return nil
	}
	if r.g == nil {
		return nil
	}
	if r.g.Voice.Typing {
		return a.rpgAskKey(k)
	}
	if key == "ctrl+n" {
		r.setup = newSetup(true)
		return nil
	}
	if !r.g.S.UI.Help {
		switch {
		case key == "H" && (r.g.S.UI.Screen == "" || r.g.S.UI.Screen == game.ScrDeath):
			r.halls = &view.Halls{List: rpgHalls(r.st), Tell: a.rpgTellOn(view.TellSaga)}
			return nil
		case key == "W" && (r.g.S.UI.Screen == "" || r.g.S.UI.Screen == game.ScrDeath):
			a.rpgOpenWorlds()
			return nil
		case key == "D" && (r.g.S.UI.Screen == "" || r.g.S.UI.Screen == game.ScrDeath):
			a.rpgOpenDaily()
			return nil
		case len(key) == 1 && key >= "0" && key <= "9" && r.g.S.UI.Screen == "" && r.g.S.Town != nil && r.g.S.Town.NPC < 0:
			return a.rpgVisit((int(key[0]-'0') + 9) % 10)
		case key == "b" && r.g.S.UI.Screen == "" && r.g.S.Battle == nil:
			a.rpgOpenStudio()
			return nil
		case key == "V" && r.g.S.UI.Screen == "":
			a.rpgToggleLook()
			return nil
		case key == "I" && r.g.S.UI.Screen == "":
			a.rpgOpenTell()
			return nil
		case key == "S" && r.g.S.UI.Screen == game.ScrDeath && r.g.S.Death != nil && r.g.S.Death.Saga != "":
			a.rpgOpenSaga(*r.g.S.Death)
			return nil
		case key == "N" && (r.g.S.UI.Screen == "" || r.g.S.UI.Screen == game.ScrDeath):
			return a.rpgOpenRound()
		case key == "n" && r.g.S.UI.Screen == game.ScrDeath && r.g.S.Daily == "":
			r.setup = newSetup(true)
			return nil
		case key == "r" && r.g.S.UI.Screen == game.ScrDeath && r.g.S.Mode != game.Iron && !r.g.NeedsHero() && !rpgWonNow(r.g):
			a.rpgOpenRewind()
			return nil
		}
	}
	a.rpgGameKey(key)
	return nil
}

// rpgGameKey: Taste ans Spiel; true, wenn sie etwas bewirkt hat.
func (a *App) rpgGameKey(key string) bool {
	r := a.rpg
	if a.rpgFinaleSkip() {
		return true
	}
	fight := r.g.S.Battle
	if !r.g.Key(key) {
		return false
	}
	a.rpgFinaleStart(fight)
	a.rpgPlay(time.Now())
	if ids := r.g.TakeTrophies(); len(ids) > 0 {
		a.pushToast(toastOK, view.TrophyNews(ids))
	}
	a.rpgAfterTurn()
	a.rpgSubmit() // Journal nach jedem Zug, in jedem Modus
	if b := r.g.S.Battle; b != nil && len(b.Fx) > 0 && motionLevel() > 0 {
		r.flash = true // Treffer blitzen kurz auf (rpgmouse.go)
	}
	if r.g.NeedsHero() && r.g.S.Death == nil && r.g.S.Daily != "" {
		a.rpgDailyOver()
		return true
	}
	if r.g.NeedsHero() && r.g.S.Death == nil {
		// Lauf zu Ende und Bericht gelesen: neues Spiel oder neuer Held?
		r.pending, r.g = r.g, nil
		a.rpgOpenNext()
	}
	return true
}

// rpgAfterTurn: beendete Läufe in die Hallen, Rückblick-Stand ablegen.
func (a *App) rpgAfterTurn() {
	r := a.rpg
	now := time.Now().UTC()
	if r.round != nil && len(r.g.S.Met) > 0 && r.round.MarkRead(r.g.S.Met, now) {
		r.roundDirty = true
		a.rpgSaveRound()
	}
	if d := r.g.S.Death; r.round != nil && d != nil && d.End == game.EndDeath && d.Daily == "" {
		s := *d // auch wer wieder aufwacht, hinterlässt den anderen ein Grab
		if s.At.IsZero() {
			s.At = now
		}
		if n := len(r.round.Me.Shades); n == 0 || r.round.Me.Shades[n-1].ID != game.ShadeOf(s).ID {
			r.round.Share([]game.Report{s})
			r.round.Me.At, r.roundDirty = now, true
			a.rpgSaveRound()
		}
	}
	if done := a.rpgOwnRuns(r.g.TakeHalls(), now); len(done) > 0 {
		for _, d := range done {
			a.rpgPicDeath(d)
			if d.Daily == "" && a.rpgTellOn(view.TellSaga) {
				r.sagaCmd = a.rpgSagaStart(d)
			}
		}
		defer a.rpgShareRound()
		if d := r.g.S.Death; d != nil {
			d.At, d.Device = now, deviceName()
		}
		err := rpgToHalls(r.st, done)
		if err != nil {
			r.g.S.HallPending = append(r.g.S.HallPending, done...) // beim nächsten Zug erneut
		}
	}
	if r.g.SnapWanted() {
		if data, err := r.g.Marshal(); err == nil {
			_ = r.st.PushRewind(data, now)
		}
	}
}

// rpgHalls: Hallen der Gefallenen (neueste zuerst).
func rpgHalls(st *save.Store) []game.Report {
	data, err := st.Halls()
	if err != nil || data == nil {
		return nil
	}
	var list []game.Report
	_ = json.Unmarshal(data, &list)
	return list
}

func (a *App) rpgHallsKey(key string) {
	h := a.rpg.halls
	switch key {
	case "S":
		if h.Sel < len(h.List) && (h.List[h.Sel].Saga != "" || h.Tell) {
			a.rpgOpenSaga(h.List[h.Sel])
		}
	case "esc", "q", "H", "enter":
		a.rpg.halls = nil
	case "j", "down":
		h.Sel = min(h.Sel+1, max(0, len(h.List)-1))
	case "k", "up":
		h.Sel = max(h.Sel-1, 0)
	}
}

// rpgOpenRewind: frühere Stände dieses Helden zur Auswahl.
func (a *App) rpgOpenRewind() {
	r := a.rpg
	rw := &view.Rewind{}
	for _, data := range r.st.Rewinds() {
		m, err := game.Peek(data)
		if err != nil || m.ID != r.g.S.ID || m.Run != r.g.S.Hero.Run || m.Mode == game.Iron {
			continue
		}
		rw.Items = append(rw.Items, m)
		rw.Data = append(rw.Data, data)
	}
	r.rewind = rw
}

func (a *App) rpgRewindKey(key string) {
	r := a.rpg
	rw := r.rewind
	switch key {
	case "esc", "q", "r":
		r.rewind = nil
	case "j", "down":
		rw.Sel = min(rw.Sel+1, max(0, len(rw.Items)-1))
	case "k", "up":
		rw.Sel = max(rw.Sel-1, 0)
	case "enter":
		if rw.Sel >= len(rw.Data) {
			return
		}
		ng, err := game.Rewind(r.g, rw.Data[rw.Sel])
		if err != nil {
			a.flashErr(rpgErrText(err))
			return
		}
		r.g, r.rewind = ng, nil
		a.rpgPlay(time.Now())
		a.rpgSubmit()
	}
}

// viewRPG: Spielbild in der Fläche zwischen Kopf- und Tastenzeile.
func (a *App) viewRPG() string {
	t := a.s.T
	p := view.Palette{Bg: t.Bg, Surface: t.Surface, Text: t.Text, Muted: t.Muted, Accent: t.Accent,
		Gold: t.Warn, Danger: t.Danger, OK: t.OK, Border: t.Border}
	board := a.rpgBoard()
	view.SetBoard(board)
	if board {
		p = view.BoardPalette()
	}
	o := view.Options{Square: framesSetting != framesRund, English: i18n.English(), Cell: a.rpgCellZone,
		Press: a.rpgPressZone, Pick: a.rpgPickZone, Pulse: a.rpg.pulse, Flash: a.rpg.flash, Alert: a.rpgAlert()}
	if gfx.On() {
		o.Scene = a.rpgScene
	}
	view.SetArt(rpgArt)
	stills.begin()
	a.rpg.staged = false
	img := view.MarkChips(view.Readable(a.viewRPG0(p, o), p.Bg), p, func(s, label string) string { return a.keyZone(label, s) })
	if !a.rpg.staged {
		gfx.SetScene(rpgSlot, nil, 0, 0)
	}
	stills.end()
	if gfx.On() {
		a.rpgBehind()
		if board {
			gfx.SetBackdrop("", nil)
		} else {
			a.rpgBackdrop()
		}
		img = view.MarkPixels(img, func(s string) string { return a.z.Mark(s, clickzone.Action{Raw: true}) })
	}
	if board { // der Grund gehört zum Bild, nicht zum Farbschema
		rows := strings.Split(img, "\n")
		for i, l := range rows {
			rows[i] = fillDefaultColors(l+strings.Repeat(" ", max(0, a.w-ansi.StringWidth(l))), p.Text, p.Bg) + "\x1b[m"
		}
		img = strings.Join(rows, "\n")
	}
	return img
}

// rpgBackdrop: gemalte Landschaft hinter den Fenstern, passend zum Ort.
func (a *App) rpgBackdrop() {
	id := "ruine"
	if g := a.rpg.g; g != nil {
		id = g.Scenery()
	}
	name := "grund/" + id
	if _, old := gfx.Backdrop(); old == name {
		return
	}
	if !paint.Has(name) {
		gfx.SetBackdrop("", nil)
		return
	}
	if img := paint.Cover(name, 960, 540, 0.5); img != nil {
		gfx.SetBackdrop(name, img)
	}
}

func (a *App) viewRPG0(p view.Palette, o view.Options) string {
	if a.rpg.conflict && a.rpgIn != nil {
		return view.RenderConflict(a.rpgConflictView(), a.w, max(1, a.h-2), p, o)
	}
	if a.rpg.studio != nil {
		return view.RenderStudio(a.rpgStudioView(), a.w, max(1, a.h-2), p, o)
	}
	if d := a.rpg.saga; d != nil {
		return view.RenderSaga(*d, a.w, max(1, a.h-2), p, o)
	}
	if a.rpg.tells != nil {
		return view.RenderTell(a.rpgTellView(), a.w, max(1, a.h-2), p, o)
	}
	if a.rpg.rounds != nil {
		return view.RenderRound(a.rpgRoundView(), a.rpg.g, a.w, max(1, a.h-2), p, o)
	}
	if d := a.rpg.daily; d != nil {
		return view.RenderDaily(*d, a.w, max(1, a.h-2), p, o)
	}
	if h := a.rpg.halls; h != nil {
		return view.RenderHalls(*h, a.w, max(1, a.h-2), p, o)
	}
	if rw := a.rpg.rewind; rw != nil {
		return view.RenderRewind(*rw, a.w, max(1, a.h-2), p, o)
	}
	if e := a.rpg.edit; e != nil {
		if t := a.rpg.trial; t != nil && t.open {
			return view.RenderTrial(&t.Trial, e, a.w, max(1, a.h-2), p, o)
		}
		a.rpgMuseNow()
		return view.RenderEdit(e, a.w, max(1, a.h-2), p, o)
	}
	if f := a.rpg.forge; f != nil {
		return view.RenderForge(*f, a.rpgForgeMap(p), a.w, max(1, a.h-2), p, o)
	}
	if c := a.rpg.worlds; c != nil {
		return view.RenderWorlds(*c, a.w, max(1, a.h-2), p, o)
	}
	if c := a.rpg.next; c != nil {
		return view.RenderNext(*c, a.w, max(1, a.h-2), p, o)
	}
	if c := a.rpg.tales; c != nil {
		return view.RenderTales(*c, a.w, max(1, a.h-2), p, o)
	}
	if c := a.rpg.create; c != nil {
		return view.RenderCreate(*c, a.w, max(1, a.h-2), p, o)
	}
	if s := a.rpg.setup; s != nil {
		return view.RenderSetup(*s, a.w, max(1, a.h-2), p, o)
	}
	if a.rpg.finale != nil {
		return a.viewFinale(p, o)
	}
	return view.Render(a.rpg.g, a.w, max(1, a.h-2), p, o)
}

func (a *App) rpgKeys() [][2]string {
	if a.rpg != nil && a.rpg.studio != nil {
		if a.rpg.studio.Open != "" {
			return [][2]string{{"m", i18n.T("neu malen")}, {"n", i18n.T("nehmen")}, {"o", i18n.T("Original")}, {"Esc", i18n.T("zurück")}, {a.keys.label(actManager), i18n.T("parken")}}
		}
		return [][2]string{{"⏎", i18n.T("öffnen")}, {"Tab", i18n.T("Gruppe")}, {"x", i18n.T("ausgeben")}, {"Esc", i18n.T("zurück")}, {a.keys.label(actManager), i18n.T("parken")}}
	}
	if r := a.rpg; r != nil {
		switch {
		case r.conflict && a.rpgIn != nil:
			return [][2]string{{"1", i18n.T("diesen behalten")}, {"2", i18n.T("anderen nehmen")}, {"Esc", i18n.T("später")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.saga != nil:
			return [][2]string{{"↑/↓", i18n.T("blättern")}, {"Esc", i18n.T("zurück")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.tells != nil:
			return [][2]string{{"↑/↓", i18n.T("wählen")}, {"⏎", i18n.T("umschalten")}, {"Esc", i18n.T("zurück")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.g != nil && r.g.Voice.Typing:
			return [][2]string{{"⏎", i18n.T("fragen")}, {"Esc", i18n.T("abbrechen")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.rounds != nil:
			return [][2]string{{"⏎", i18n.T("wählen")}, {"Tab", i18n.T("Seite")}, {"Esc", i18n.T("zurück")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.g != nil && r.g.S.UI.Screen == game.ScrTrace && !r.g.S.UI.Help:
			return [][2]string{{"↑/↓", i18n.T("wählen")}, {"⏎", i18n.T("weiter")}, {"Esc", i18n.T("weitergehen")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.daily != nil:
			keys := [][2]string{{"←/→", i18n.T("Tag")}, {"Esc", i18n.T("zurück")}, {a.keys.label(actManager), i18n.T("parken")}}
			if r.daily.CanStart() {
				keys = append([][2]string{{"⏎", i18n.T("aufbrechen")}}, keys...)
			}
			return keys
		case r.edit != nil && r.trial != nil && r.trial.open:
			return [][2]string{{"↑/↓", i18n.T("wählen")}, {"d", i18n.T("Schwierigkeit übernehmen")}, {"Esc", i18n.T("zur Karte")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.edit != nil && r.edit.Field != adventure.NoField:
			return [][2]string{{"⏎", i18n.T("übernehmen")}, {"Esc", i18n.T("abbrechen")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.edit != nil && r.edit.Plot != nil:
			return [][2]string{{"↑/↓", i18n.T("wählen")}, {"⏎", i18n.T("ändern")}, {"n", i18n.T("neuer Schritt")}, {"Esc", i18n.T("zurück")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.edit != nil && r.edit.Shop != nil:
			return [][2]string{{"↑/↓", i18n.T("wählen")}, {"⏎", i18n.T("ändern")}, {"n", i18n.T("neue Figur")}, {"g", i18n.T("neuer Gegenstand")}, {"Esc", i18n.T("zurück")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.edit != nil && r.edit.Dig != nil:
			return [][2]string{{"Tab", i18n.T("Werkzeug")}, {"v/n", i18n.T("Gegner wählen")}, {"e", i18n.T("andere Ebene")}, {"Esc", i18n.T("zur Karte")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.edit != nil:
			return [][2]string{{"Tab", i18n.T("Werkzeug")}, {"⏎", i18n.T("spielen")}, {"Esc", i18n.T("fertig")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.forge != nil && r.forge.Mode == view.ForgeShare:
			return [][2]string{{"↑/↓", i18n.T("wählen")}, {"⏎", i18n.T("teilen")}, {"Esc", i18n.T("zurück")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.forge != nil && r.forge.Mode == view.ForgeFetch:
			return [][2]string{{"↑/↓", i18n.T("wählen")}, {"⏎", i18n.T("holen")}, {"Esc", i18n.T("zurück")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.forge != nil:
			return [][2]string{{"⏎", i18n.T("spielen")}, {"t", i18n.T("teilen")}, {"h", i18n.T("holen")}, {"n", i18n.T("neues Abenteuer")}, {"Esc", i18n.T("zurück")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.worlds != nil:
			return [][2]string{{"⏎", i18n.T("spielen")}, {"n", i18n.T("neue Welt")}, {"d", i18n.T("löschen")}, {"Esc", i18n.T("zurück")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.halls != nil:
			return [][2]string{{"↑/↓", i18n.T("auswählen")}, {"Esc", i18n.T("zurück")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.rewind != nil:
			return [][2]string{{"⏎", i18n.T("zurückspulen")}, {"↑/↓", i18n.T("auswählen")}, {"Esc", i18n.T("zurück")}}
		case r.g != nil && r.g.S.Battle != nil && r.g.S.UI.Screen == "" && !r.g.S.UI.Help:
			if r.g.S.Hero.IsCaster() {
				return [][2]string{{"hjkl", i18n.T("gehen/angreifen")}, {"f", i18n.T("zaubern")}, {"w", i18n.T("Zauber wechseln")}, {"z", i18n.T("Zauberbuch")}, {"Tab", i18n.T("Ziel")}, {a.keys.label(actManager), i18n.T("parken")}}
			}
			return [][2]string{{"hjkl", i18n.T("gehen/angreifen")}, {"f", i18n.T("Fernangriff")}, {"z", i18n.T("Kniffe")}, {"Tab", i18n.T("Ziel")}, {"i", i18n.T("Trank")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.g != nil && r.g.S.UI.Screen == game.ScrInv && !r.g.S.UI.Help:
			return [][2]string{{"⏎", i18n.T("anlegen/benutzen")}, {"Tab", i18n.T("Filter")}, {"x", i18n.T("zerlegen")}, {"d", i18n.T("wegwerfen")}, {"Esc", i18n.T("zurück")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.g != nil && r.g.S.UI.Screen == game.ScrShop && !r.g.S.UI.Help:
			return [][2]string{{"⏎", i18n.T("kaufen/verkaufen")}, {"Tab", i18n.T("Seite")}, {"z", i18n.T("zurückkaufen")}, {"f", i18n.T("feilschen")}, {"G", i18n.T("Glücksspiel")}, {"Esc", i18n.T("zurück")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.g != nil && r.g.S.UI.Screen == game.ScrGamble && !r.g.S.UI.Help:
			return [][2]string{{"↑/↓", i18n.T("wählen")}, {"⏎", i18n.T("setzen")}, {"Esc", i18n.T("zurück")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.g != nil && r.g.S.UI.Screen == game.ScrRiddle && !r.g.S.UI.Help:
			return [][2]string{{"h", i18n.T("Hinweis")}, {"Esc", i18n.T("später")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.g != nil && r.g.S.UI.Screen == game.ScrTrek && !r.g.S.UI.Help:
			return [][2]string{{"↑/↓", i18n.T("wählen")}, {"⏎", i18n.T("kaufen, bauen")}, {"Esc", i18n.T("zurück")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.g != nil && r.g.S.UI.Screen == game.ScrWay && r.g.S.UI.Side == 0 && !r.g.S.UI.Help:
			return [][2]string{{"↑/↓", i18n.T("wählen")}, {"⏎", i18n.T("entscheiden")}, {"Esc", i18n.T("weitergehen")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.g != nil && r.g.S.UI.Screen == game.ScrFate && r.g.S.UI.Side == 0 && !r.g.S.UI.Help:
			return [][2]string{{"↑/↓", i18n.T("wählen")}, {"⏎", i18n.T("entscheiden")}, {"Esc", i18n.T("später")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.g != nil && (r.g.S.UI.Screen == game.ScrFate || r.g.S.UI.Screen == game.ScrEcho || r.g.S.UI.Screen == game.ScrWay || r.g.S.UI.Screen == game.ScrWayEcho) && !r.g.S.UI.Help:
			return [][2]string{{"⏎", i18n.T("weiter")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.g != nil && r.g.S.UI.Screen == game.ScrHoard && !r.g.S.UI.Help:
			return [][2]string{{"←/→", i18n.T("ansehen")}, {"⏎", i18n.T("nehmen")}, {"Esc", i18n.T("überlegen")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.g != nil && r.g.S.UI.Screen == game.ScrShrine && !r.g.S.UI.Help:
			return [][2]string{{"⏎", i18n.T("beten")}, {"Esc", i18n.T("weitergehen")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.g != nil && r.g.InCrypt() && r.g.S.UI.Screen == "" && r.g.S.Battle == nil && !r.g.S.UI.Help:
			return [][2]string{{"hjkl", i18n.T("gehen")}, {"<", i18n.T("hinauf")}, {">", i18n.T("hinab")}, {"i", i18n.T("Inventar")}, {".", i18n.T("warten")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.g != nil && r.g.S.UI.Screen == game.ScrQuests && !r.g.S.UI.Help:
			return [][2]string{{"⏎", i18n.T("annehmen")}, {"Tab", i18n.T("Seite")}, {"d", i18n.T("aufgeben")}, {"Esc", i18n.T("zurück")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.g != nil && r.g.S.UI.Screen == game.ScrSpells && !r.g.S.UI.Help:
			return [][2]string{{"⏎", i18n.T("wirken/auf f")}, {"Tab", i18n.T("Schule")}, {"Esc", i18n.T("zurück")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.g != nil && r.g.InTown() && r.g.S.Town.NPC >= 0 && !r.g.S.UI.Help:
			return [][2]string{{"↑/↓", i18n.T("wählen")}, {"⏎", i18n.T("sagen")}, {"Esc", i18n.T("Gespräch beenden")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.g != nil && r.g.InTown() && !r.g.S.UI.Help:
			return [][2]string{{"hjkl", i18n.T("gehen")}, {"⏎", i18n.T("ansprechen")}, {"Esc", i18n.T("hinaus")}, {"i", i18n.T("Inventar")}, {"w", i18n.T("Werkbank")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.g != nil && r.g.S.UI.Screen == game.ScrCraft && !r.g.S.UI.Help:
			return [][2]string{{"⏎", i18n.T("herstellen/einsetzen")}, {"Tab", i18n.T("Seite")}, {"Esc", i18n.T("zurück")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.g != nil && r.g.S.UI.Screen == game.ScrStory && !r.g.S.UI.Help:
			return [][2]string{{"↑/↓", i18n.T("wählen")}, {"⏎", i18n.T("entscheiden")}, {"Esc", i18n.T("zurück")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.g != nil && r.g.S.UI.Screen == game.ScrRep && !r.g.S.UI.Help:
			return [][2]string{{"↑/↓", i18n.T("wählen")}, {"Esc", i18n.T("zurück")}, {a.keys.label(actManager), i18n.T("parken")}}
		case r.g != nil && r.g.S.UI.Screen == game.ScrDeath:
			keys := [][2]string{{"⏎", i18n.T("weiter")}, {"n", i18n.T("neues Spiel")}, {"H", i18n.T("Hallen")}}
			if r.g.S.Daily != "" {
				keys = append(keys[:1], keys[2:]...)
			}
			if r.g.S.Mode != game.Iron && !r.g.NeedsHero() && !rpgWonNow(r.g) {
				keys = append(keys, [2]string{"r", i18n.T("zurückspulen")})
			}
			return append(keys, [2]string{a.keys.label(actManager), i18n.T("parken")})
		}
	}
	if a.rpg != nil && a.rpg.next != nil {
		return [][2]string{{"⏎", i18n.T("weiter")}, {"←/→", i18n.T("wählen")}, {a.keys.label(actManager), i18n.T("parken")}}
	}
	if a.rpg != nil && a.rpg.tales != nil {
		return [][2]string{{"⏎", i18n.T("weiter")}, {"↑/↓", i18n.T("Geschichte")}, {"←/→", i18n.T("Schwierigkeit")}, {a.keys.label(actManager), i18n.T("parken")}}
	}
	if a.rpg != nil && a.rpg.create != nil {
		return [][2]string{{"⏎", i18n.T("aufbrechen")}, {"↑/↓", i18n.T("Feld")}, {"←/→", i18n.T("ändern")}, {a.keys.label(actManager), i18n.T("parken")}}
	}
	if a.rpg != nil && a.rpg.setup != nil {
		return [][2]string{{"⏎", i18n.T("erschaffen")}, {"←/→", i18n.T("Größe")}, {"Tab", i18n.T("neuer Seed")}, {a.keys.label(actManager), i18n.T("parken")}}
	}
	if a.rpg != nil && a.rpg.g != nil && a.rpg.g.S.UI.Screen == game.ScrMap {
		return [][2]string{{"⏎", i18n.T("reisen")}, {"↑/↓", i18n.T("Ziel")}, {"m/Esc", i18n.T("zurück")}, {"F1", i18n.T("Hilfe")}, {a.keys.label(actManager), i18n.T("parken")}}
	}
	return [][2]string{{a.keys.label(actManager), i18n.T("parken")}, {"F1", i18n.T("Hilfe")}, {"hjkl", i18n.T("gehen")}, {"i", i18n.T("Inventar")}, {"z", i18n.T("Zauber")}, {"q", i18n.T("Aufträge")}, {"g", i18n.T("Geschichte")}, {"m", i18n.T("Übersicht")}}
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

// ---------------------------------------------------------------- Neue Welt

func randomSeedText() string {
	return seed.Random(rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))).Text(i18n.English())
}

func newSetup(canCancel bool) *view.Setup {
	return &view.Setup{Seed: randomSeedText(), Size: world.Medium, CanCancel: canCancel}
}

// rpgWorldMsg: Welt fertig erschaffen (oder abgebrochen).
type rpgWorldMsg struct {
	seq int
	g   *game.Game
	err error
}

func (a *App) rpgSetupKey(k tea.KeyPressMsg) tea.Cmd {
	r := a.rpg
	s := r.setup
	if s.Busy {
		if k.String() == "esc" && r.genStop != nil {
			r.genStop()
		}
		return nil
	}
	sizeIdx := 0
	for i, z := range world.Sizes {
		if z == s.Size {
			sizeIdx = i
		}
	}
	switch key := k.String(); key {
	case "esc":
		switch {
		case s.Forge:
			a.rpgOpenForge("")
		case s.CanCancel && r.g != nil:
			r.setup = nil
		case s.CanCancel && r.pending != nil:
			a.rpgOpenNext()
		case s.CanCancel: // Welt ohne Held: wieder von der Platte
			if g, err := rpgLoad(r.st); err == nil && g != nil {
				a.rpgUse(g)
			}
		}
	case "left":
		s.Size = world.Sizes[max(0, sizeIdx-1)]
	case "right":
		s.Size = world.Sizes[min(len(world.Sizes)-1, sizeIdx+1)]
	case "tab":
		s.Seed, s.Err = randomSeedText(), ""
	case "backspace":
		if rs := []rune(s.Seed); len(rs) > 0 {
			s.Seed, s.Err = string(rs[:len(rs)-1]), ""
		}
	case "ctrl+u":
		s.Seed, s.Err = "", ""
	case "enter":
		sd, err := seed.Parse(s.Seed)
		if err != nil {
			s.Err = i18n.T("Seed in der Form wort-wort-zahl-wort, z. B. ") + randomSeedText()
			return nil
		}
		if s.Forge {
			return a.rpgForgeStart(sd)
		}
		ctx, stop := context.WithCancel(context.Background())
		r.genStop = stop
		r.genSeq++
		seq, size, mode := r.genSeq, s.Size, game.Normal
		s.Busy, s.Err = true, ""
		if r.pending != nil {
			r.finds = r.pending.S.Finds // Fundbuch einer Welt, deren Held gefallen ist
		}
		r.pending = nil
		if r.create == nil {
			a.rpgNewHero(true) // Geschichte und Held wählen, während die Welt entsteht
		}
		return func() tea.Msg {
			g, err := game.New(ctx, sd, mode, size, time.Now())
			return rpgWorldMsg{seq: seq, g: g, err: err}
		}
	default:
		if t := strings.ToLower(k.Text); t != "" && len([]rune(s.Seed)) < 48 {
			for _, c := range t {
				if c == ' ' || c == '-' || c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || strings.ContainsRune("äöüß", c) {
					s.Seed += string(c)
				}
			}
			s.Err = ""
		}
	}
	return nil
}

// rpgMsg: Nachrichten des Spiels, egal welche Ansicht gerade offen ist.
func (a *App) rpgMsg(msg tea.Msg) (tea.Cmd, bool) {
	if m, ok := msg.(rpgTellMsg); ok {
		return a.rpgTellReady(m), true
	}
	if m, ok := msg.(rpgLibraryMsg); ok {
		a.rpgLibraryMsg(m)
		return nil, true
	}
	if m, ok := msg.(rpgPicMsg); ok {
		a.rpgPicReady(m)
		return nil, true
	}
	if m, ok := msg.(rpgStudioMsg); ok {
		a.rpgStudioDone(m)
		return nil, true
	}
	if m, ok := msg.(rpgPicModelsMsg); ok {
		a.rpgPicModelsReady(m)
		return nil, true
	}
	if m, ok := msg.(rpgTrialMsg); ok {
		a.rpgTrialMsg(m)
		return nil, true
	}
	if m, ok := msg.(rpgForgeMsg); ok {
		a.rpgForgeReady(m)
		return nil, true
	}
	if m, ok := msg.(rpgRoundMsg); ok {
		a.rpgRoundReady(m)
		return nil, true
	}
	if m, ok := msg.(rpgDailyMsg); ok {
		a.rpgDailyReady(m)
		return nil, true
	}
	m, ok := msg.(rpgWorldMsg)
	if !ok {
		return nil, false
	}
	r := a.rpg
	if r == nil || m.seq != r.genSeq || r.setup == nil || r.create == nil {
		return nil, true // geschlossen oder überholt
	}
	if r.genStop != nil {
		r.genStop()
		r.genStop = nil
	}
	r.setup.Busy = false
	switch {
	case errors.Is(m.err, context.Canceled):
		return nil, true
	case m.err != nil:
		r.setup.Err = rpgErrText(m.err)
		r.tales, r.create = nil, nil
		return nil, true
	}
	r.pending = m.g
	if r.create.Waiting {
		a.rpgFinish()
	}
	return nil, true
}

// ---------------------------------------------------------------- Held erschaffen

func newCreate(st *save.Store) *view.Create {
	c := &view.Create{Mode: 1, Name: game.SuggestName(rand.Uint64(), rand.Uint64())}
	// Hybridklassen schaltet ein Sieg frei, dauerhaft (Hallen gehen mit dem Sync)
	if st != nil {
		for _, rep := range rpgHalls(st) {
			if rep.End == game.EndVictory {
				c.Hybrids = true
			}
		}
	}
	c.Base = game.AutoBase(c.Classes()[0])
	return c
}

// rpgNewHero: erst die Geschichte wählen, dann den Helden. back: es gibt den
// Bildschirm „Neue Welt“ dahinter.
func (a *App) rpgNewHero(back bool) {
	r := a.rpg
	var seen []string
	halls := rpgHalls(r.st)
	for _, rep := range halls {
		if rep.End == game.EndVictory {
			seen = append(seen, rep.CauseArg)
		}
	}
	hard := r.hard
	for _, g := range []*game.Game{r.pending, r.g} {
		if g != nil {
			hard = g.S.Hard // wie beim letzten Helden
		}
	}
	r.tales, r.create = view.NewTales(seen, hard, back || a.rpgHasWorlds()), newCreate(r.st)
	if r.pending != nil && r.pending.Story() != nil {
		m := r.pending.S.Module
		r.tales.Own = &content.Tale{ID: game.TaleOwn, Title: content.Text{De: m.Title}, Lead: content.Text{De: m.Note}, Hard: cmp.Or(m.Hard, 2)}
		r.tales.Sel = 0
	}
	r.tales.Blood = rpgBlood(r.st)
	r.tales.Grades = game.OpenGrade(halls)
	r.tales.Hard = min(r.tales.Hard, game.HardHard+r.tales.Grades)
}

// rpgBlood: wer in „Das eigene Blut“ umgeht: der letzte Held aus den Hallen,
// sonst einer, der in einer anderen Welt schon gestorben ist (nil: keiner).
func rpgBlood(st *save.Store) *game.Blood {
	if st == nil {
		return nil
	}
	if l := rpgHalls(st); len(l) > 0 {
		return game.BloodOf(l[0])
	}
	for _, w := range rpgWorldList(st) {
		if w.Meta.Scars > 0 {
			return &game.Blood{Name: w.Meta.Name, Race: w.Meta.Race, Class: w.Meta.Class, Level: w.Meta.Level, Place: w.Meta.Place}
		}
	}
	return nil
}

func rpgWithBlood(g *game.Game, st *save.Store) *game.Game {
	if g.Tale() == game.TaleBlood {
		g.SetBlood(rpgBlood(st))
	}
	return g
}

// rpgTalesKey: ↑↓ Geschichte, ←→ Schwierigkeit, Enter weiter, Esc zurück.
func (a *App) rpgTalesKey(key string) tea.Cmd {
	r := a.rpg
	t := r.tales
	switch key {
	case "up", "k", "shift+tab":
		t.Sel = cycle(t.Sel, -1, t.Count())
	case "down", "j", "tab":
		t.Sel = cycle(t.Sel, 1, t.Count())
	case "left", "h", "right", "l":
		d := 1
		if key == "left" || key == "h" {
			d = -1
		}
		hs := t.Hards()
		t.Hard = hs[min(max(slices.Index(hs, t.Hard)+d, 0), len(hs)-1)]
	case "enter", "space":
		if t.SelLocked() {
			return nil
		}
		r.tale, r.hard, r.tales = t.Choice(rand.IntN), t.Hard, nil
	case "esc":
		if r.forged != "" {
			a.rpgOpenForge(r.forged)
			return nil
		}
		if r.setup == nil && r.pending != nil {
			a.rpgOpenNext() // Welt ohne Held: zurück zur Auswahl
			return nil
		}
		a.rpgBackToSetup()
	}
	return nil
}

// rpgBackToSetup: zurück zu Seed und Größe; die Welt entsteht dann neu.
func (a *App) rpgBackToSetup() {
	r := a.rpg
	if r.setup == nil {
		return
	}
	if r.genStop != nil {
		r.genStop()
		r.genStop = nil
	}
	r.setup.Busy, r.tales, r.create, r.pending = false, nil, nil, nil
}

func cycle(v, d, n int) int { return ((v+d)%n + n) % n }

func (a *App) rpgCreateKey(k tea.KeyPressMsg) tea.Cmd {
	r := a.rpg
	c := r.create
	if c.Waiting {
		return nil
	}
	key := k.String()
	cs := content.Get()
	d := 0
	switch key {
	case "up", "shift+tab":
		c.Focus = cycle(c.Focus, -1, view.CrCount)
		return nil
	case "down", "tab":
		c.Focus = cycle(c.Focus, 1, view.CrCount)
		return nil
	case "left":
		d = -1
	case "right":
		d = 1
	case "ctrl+r":
		c.Name = game.SuggestName(rand.Uint64(), rand.Uint64())
		return nil
	case "esc":
		// zurück zur Geschichte
		tale, hard := r.tale, r.hard
		c.Err, c.IronWarned = "", false
		a.rpgNewHero(r.setup != nil)
		r.create, r.tales.Hard = c, hard
		r.tales.Select(tale)
		return nil
	case "enter":
		hero, err := c.Hero()
		if err != nil {
			c.Err = i18n.T("Der Held braucht einen Namen und höchstens 27 Punkte.")
			return nil
		}
		_ = hero
		if view.Modes[c.Mode] == game.Iron && !c.IronWarned {
			c.IronWarned = true
			return nil
		}
		c.Waiting = true
		if r.pending != nil {
			a.rpgFinish()
		}
		return nil
	}
	c.Err = ""
	switch {
	case c.Focus == view.CrName:
		switch {
		case key == "backspace":
			if rs := []rune(c.Name); len(rs) > 0 {
				c.Name = string(rs[:len(rs)-1])
			}
		case key == "ctrl+u":
			c.Name = ""
		case k.Text != "" && len([]rune(c.Name)) < 24:
			for _, ch := range k.Text {
				if unicode.IsLetter(ch) || ch == ' ' || ch == '-' || ch == '\'' {
					c.Name += string(ch)
				}
			}
		}
	case d == 0:
	case c.Focus == view.CrRace:
		c.Race = cycle(c.Race, d, len(cs.Races))
	case c.Focus == view.CrClass:
		touched := c.Base != game.AutoBase(c.Classes()[c.Class])
		c.Class = cycle(c.Class, d, len(c.Classes()))
		if !touched {
			c.Base = game.AutoBase(c.Classes()[c.Class])
		}
	case c.Focus == view.CrBackground:
		c.Background = cycle(c.Background, d, len(cs.Backgrounds))
	case c.Focus == view.CrMode:
		c.Mode = cycle(c.Mode, d, len(view.Modes))
		c.IronWarned = false
	case c.Focus >= view.CrAttr0 && c.Focus < view.CrMode:
		i := c.Focus - view.CrAttr0
		nb := c.Base
		nb[i] = min(max(nb[i]+d, game.BuyMin), game.BuyMax)
		if cost := game.BuyCost(nb); cost >= 0 && cost <= game.BuyBudget {
			c.Base = nb
		}
	}
	return nil
}

// rpgFinish: Held und Welt zusammen: der Lauf beginnt.
func (a *App) rpgFinish() {
	r := a.rpg
	c := r.create
	hero, err := c.Hero()
	if err != nil || r.pending == nil || !r.pending.ChooseTale(r.tale, r.hard) || !rpgWithBlood(r.pending, r.st).SetHero(hero, view.Modes[c.Mode]) {
		c.Waiting, c.Err = false, i18n.T("Der Held passt nicht zu dieser Welt.")
		return
	}
	r.pending.KeepFinds(r.finds)
	r.finds = nil
	if r.g != nil { // Fundbuch gehört dem Spieler, nicht der Welt
		r.pending.KeepFinds(r.g.S.Finds)
	}
	a.rpgShelveOther(r.pending.S.ID) // die vorige Welt bleibt erhalten
	r.g, r.pending, r.create, r.setup, r.forged = r.pending, nil, nil, nil, ""
	r.g.GiveChest()
	r.lastAct = time.Now()
	a.rpgSubmit()
}

// rpgWonNow: der offene Bericht erzählt vom Sieg (nichts zurückzuspulen).
func rpgWonNow(g *game.Game) bool { return g.S.Death != nil && g.S.Death.End == game.EndVictory }
