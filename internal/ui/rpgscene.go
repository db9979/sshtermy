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
	board := view.Board()
	if r.stage == nil || r.stage.Board() != board {
		r.stage = scene.NewStage()
		if board {
			r.stage = scene.NewBoard()
		}
	}
	win := scene.Window{Plane: gr.Plane, X0: gr.X0, Y0: gr.Y0, CW: gr.CW, CH: gr.CH,
		Board: board, Cols: float64(iw) / float64(gr.CW), Rows: float64(ih) / float64(gr.CH)}
	if gr.Plane == view.PlaneDig {
		r.stage.Set(scene.BuildDig(r.edit.DigView(), win), time.Now())
	} else {
		m := scene.Build(r.g, win)
		if gr.Plane == "kampf" {
			a.rpgStageFight(m)
		}
		r.stage.Set(m, time.Now())
	}
	r.staged = true
	gfx.SetScene(rpgSlot, r.stage, iw, ih)
	return gfx.ScenePlate(rpgSlot, iw, ih, termemu.KittyDiacritics())
}

// rpgBehind: Liegt ein Fenster vor dem Spiel, steht dahinter abgedunkelt der
// Ort, an dem der Held gerade ist (Karte, Gruft, Ort oder Kampf).
func (a *App) rpgBehind() {
	r := a.rpg
	if r.staged || view.Board() || r.g == nil || r.g.W == nil {
		gfx.SetBackScene(nil, 0, 0)
		r.behind = nil
		return
	}
	if r.behind == nil {
		r.behind = scene.NewStage()
	}
	gr := view.BackGrid(r.g, a.w, a.h)
	r.behind.Set(scene.Build(r.g, scene.Window{Plane: gr.Plane, X0: gr.X0, Y0: gr.Y0, CW: gr.CW, CH: gr.CH,
		Cols: float64(a.w) / float64(gr.CW), Rows: float64(a.h) / float64(gr.CH)}), time.Now())
	gfx.SetBackScene(r.behind, a.w, a.h)
}
