package ui

import (
	"sync/atomic"
	"time"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/update"
)

// Zwei sshTermy auf demselben Tresor (zweites Fenster, zweiter Start): der
// Store lädt neu, sobald das andere Programm gespeichert hat (store.Fresh).
// Hier wird das im Sekundentakt angestoßen und einmal pro Minute gemeldet,
// damit niemand sich wundert, warum eine Verbindung plötzlich da ist.

const freshToastEvery = time.Minute

type storeFresh struct {
	reloaded atomic.Bool // OnReload kann aus jedem Läufer kommen
	toastAt  time.Time

	saveErr   atomic.Pointer[error] // letzter Fehler beim Speichern (OnSaveError)
	saveErrAt time.Time

	sideErr atomic.Pointer[sideFileErr] // unlesbare Nebendatei (OnSideFileError)

	ticks     int  // Sekunden seit dem Start (für updateTick)
	confirmed bool // Update als funktionierend gemeldet
}

// confirmAfter: läuft die Oberfläche so viele Sekunden, gilt ein frisch
// installiertes Update als funktionierend (update/guard.go).
const confirmAfter = 20

// Variablen für Tests: die echten fassen Dateien neben der Programmdatei an.
var (
	confirmUpdate    = update.Confirm
	takeRollbackNote = update.TakeRollbackNote
)

// updateTick: beim ersten Takt melden, falls ein Update zurückgenommen
// wurde; nach confirmAfter Sekunden das laufende Update bestätigen.
func (a *App) updateTick() {
	f := &a.fresh
	f.ticks++
	if f.ticks == 1 {
		if v := takeRollbackNote(); v != "" {
			a.pushToast(toastWarn, i18n.F("Das Update auf v%s ist zweimal nicht sauber gestartet und wurde zurückgenommen. Es wird nicht erneut angeboten; die nächste Version kommt wie gewohnt.", v))
		}
	}
	if !f.confirmed && f.ticks >= confirmAfter {
		f.confirmed = true
		go confirmUpdate()
	}
}

type sideFileErr struct {
	path string
	err  error
}

func (a *App) hookFresh() {
	a.st.OnReload = func() { a.fresh.reloaded.Store(true) }
	a.st.OnSaveError = func(err error) { a.fresh.saveErr.Store(&err) }
	a.st.OnSideFileError = func(path string, err error) { a.fresh.sideErr.Store(&sideFileErr{path, err}) }
}

// sideErrTick: eine Nebendatei (brief.enc, metrics.enc, inventory.enc) ist
// unlesbar; der Store schreibt sie nicht, damit nichts verloren geht, aber
// Neues wird dort so lange auch nicht gespeichert. Der Store meldet das je
// Datei nur einmal.
func (a *App) sideErrTick() {
	p := a.fresh.sideErr.Swap(nil)
	if p == nil {
		return
	}
	a.pushToast(toastErr, i18n.F("%s lässt sich nicht lesen (%s). Steckbriefe, Messwerte bzw. Inventar werden so lange nicht gespeichert. Datei umbenennen oder löschen, sshTermy legt sie neu an.", p.path, p.err.Error()))
}

// saveErrTick meldet einen Fehler beim Speichern, auch wenn die Stelle, die
// gespeichert hat, ihn verworfen hat. Höchstens einmal pro halbe Minute.
func (a *App) saveErrTick() {
	p := a.fresh.saveErr.Swap(nil)
	if p == nil || time.Since(a.fresh.saveErrAt) < 30*time.Second {
		return
	}
	a.fresh.saveErrAt = time.Now()
	a.pushToast(toastErr, i18n.F("Speichern fehlgeschlagen: %s. Die Änderung gilt nur, bis sshTermy beendet wird.", (*p).Error()))
}

func (a *App) freshTick() {
	a.saveErrTick()
	a.sideErrTick()
	a.updateTick()
	a.st.Fresh()
	if !a.fresh.reloaded.Swap(false) {
		return
	}
	if time.Since(a.fresh.toastAt) < freshToastEvery {
		return
	}
	a.fresh.toastAt = time.Now()
	a.pushToast(toastInfo, i18n.T("Ein anderes sshTermy hat gespeichert: Verbindungen und Einstellungen wurden neu geladen."))
}
