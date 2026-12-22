package ui

import (
	"time"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/rpg/scene"
	"github.com/db9979/sshtermy/internal/rpg/view"
	"github.com/db9979/sshtermy/internal/termemu"
)

// rpgSlot: Platz der großen Spielfläche (gfx.SetScene).
const rpgSlot = 0

// rpgScene stellt den Ausschnitt auf die Bühne und gibt die Platzhalter
// zurück, die das eigene Fenster durch die Szene ersetzt.
func (a *App) rpgScene(gr view.Grid, iw, ih int) []string {
	r := a.rpg
	if r.stage == nil {
		r.stage = scene.NewStage()
	}
	win := scene.Window{Plane: gr.Plane, X0: gr.X0, Y0: gr.Y0, CW: gr.CW, CH: gr.CH,
		Cols: float64(iw) / float64(gr.CW), Rows: float64(ih) / float64(gr.CH)}
	if gr.Plane == view.PlaneDig {
		r.stage.Set(scene.BuildDig(r.edit.DigView(), win), time.Now())
	} else {
		r.stage.Set(scene.Build(r.g, win), time.Now())
	}
	r.staged = true
	gfx.SetScene(rpgSlot, r.stage, iw, ih)
	return gfx.ScenePlate(rpgSlot, iw, ih, termemu.KittyDiacritics())
}
