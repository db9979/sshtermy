package ui

import (
	"github.com/db9979/sshtermy/internal/i18n"
)

// Ansicht von Deimelis (Taste V): Zeichen in wenigen Farben (anfangs) oder
// gemalte Bilder. Gilt für diesen Rechner und bleibt über Neustarts.

func (a *App) rpgBoard() bool { return a.rpg == nil || !a.rpg.tell.Painted }

func (a *App) rpgToggleLook() {
	t := &a.rpg.tell
	t.Painted = !t.Painted
	a.rpgSaveTell()
	if t.Painted {
		a.pushToast(toastOK, i18n.T("Ansicht: gemalte Bilder. V schaltet zurück."))
	} else {
		a.pushToast(toastOK, i18n.T("Ansicht: Zeichen. V schaltet zurück."))
	}
}
