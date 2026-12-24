package ui

import (
	"image/color"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/view"
)

// Echte Grafik im eigenen Fenster (internal/gui, gfx): Rahmen rund mit
// Schatten, Braille-Kurven als glatte Fläche, Balken abgerundet. Die
// Oberfläche bleibt Zeichen für Zeichen dieselbe; nur das Fenster malt sie
// anders. Im Terminal gibt es den Schalter nicht.

func (a *App) winGfxOn() bool { return a.st == nil || !a.st.Settings().NoWindowGfx }

func (a *App) toggleWinGfx() tea.Cmd {
	on := !a.winGfxOn()
	if err := a.st.UpdateSettings(func(s *domain.Settings) { s.NoWindowGfx = !on }); err != nil {
		a.flashErr(i18n.T("Einstellung nicht gespeichert: ") + humanErr(err))
		return nil
	}
	gfx.SetOff(!on)
	if on {
		a.flash(i18n.T("Echte Grafik im Fenster an"))
	} else {
		a.flash(i18n.T("Echte Grafik aus: Zeichen wie im Terminal"))
	}
	return nil
}

// winMotion: Das eigene Fenster bewegt Popups selbst (pixelweise), die
// Überblendung Zelle für Zelle entfällt dann.
func winMotion() bool { return gfx.On() && motionLevel() > 0 }

// stampOver: wie stamp, und das Fenster erfährt, dass hier etwas über der
// Server-Ausgabe liegt (dort darf es Rahmen rund malen).
func (a *App) stampOver(base, box string, x, y int) string {
	if gfx.On() {
		a.noteOver(x, y, lipgloss.Width(box), lipgloss.Height(box))
	}
	return stamp(base, box, x, y, a.w)
}

func (a *App) noteOver(x, y, w, h int) {
	if gfx.On() {
		a.gfxOver = append(a.gfxOver, gfx.Rect{X: x, Y: y, W: w, H: h})
	}
}

// publishGfx: Flächen mit Server-Ausgabe (Terminals) an das Fenster.
func (a *App) publishGfx() {
	if !gfx.On() {
		return
	}
	var raw []gfx.Rect
	add := func(s *session) {
		r := a.termBox(s)
		// schmales Fenster: das Terminal behält mindestens 20 Spalten und
		// läuft unter das Panel; das Panel selbst ist keine Server-Ausgabe
		if pb := a.panelBox(s); pb.w > 0 && a.panelDock(s) == dockRight && pb.x > r.x && pb.x < r.x+r.w {
			r.w = pb.x - r.x
		}
		raw = append(raw, gfx.Rect{X: r.x, Y: r.y, W: r.w, H: r.h})
	}
	if a.lock == nil && a.intro == nil && (a.scr == scrTerminal || a.scr == scrLogScan) {
		if s := a.current(); s != nil {
			switch {
			case a.split != splitOff && a.slotOf(s) >= 0 && !a.zoom:
				for _, x := range a.sessions {
					if a.slotOf(x) >= 0 {
						add(x)
					}
				}
			case s.files.open && !a.filesBeside(s):
			case s.panel == panelHost && s.host.live.wide && s.host.live.hasLive():
			default:
				add(s)
			}
		}
	}
	if a.lock == nil && a.intro == nil && a.scr == scrRPG {
		// Deimelis: Karte und Pixelbilder bleiben echte Pixel (keine Chips)
		for _, r := range a.z.Raws() {
			raw = append(raw, gfx.Rect{X: r.X0, Y: r.Y0, W: min(r.X1, a.w-1) - r.X0 + 1, H: r.Y1 - r.Y0 + 1})
		}
	}
	gfx.SetMotion(motionLevel())
	l := gfx.Layout{Raw: raw, Over: append([]gfx.Rect(nil), a.gfxOver...)}
	if a.gfxPop.W > 0 {
		l.Pop, l.PopID = a.gfxPop, a.popSeq
	}
	l.Tome = a.lock == nil && a.intro == nil && a.scr == scrRPG && !view.Board()
	if a.lock == nil && a.intro == nil && a.scr == scrRPG && view.Board() {
		r, g, b, _ := view.BoardPalette().Bg.RGBA()
		l.Ground = color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), 255}
	}
	gfx.SetLayout(l)
}

func (a *App) winProseOn() bool { return a.st != nil && a.st.Settings().WindowProse }

func (a *App) toggleWinProse() tea.Cmd {
	on := !a.winProseOn()
	if err := a.st.UpdateSettings(func(s *domain.Settings) { s.WindowProse = on }); err != nil {
		a.flashErr(i18n.T("Einstellung nicht gespeichert: ") + humanErr(err))
		return nil
	}
	gfx.SetProseOff(!on)
	if on {
		a.flash(i18n.T("Menüs in Inter"))
	} else {
		a.flash(i18n.T("Menüs in Festbreitenschrift"))
	}
	return nil
}
