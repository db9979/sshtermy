package ui

import (
	"fmt"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/scene"
	"github.com/db9979/sshtermy/internal/rpg/view"
)

// Bühnenmomente im Kampf (nur eigenes Fenster mit Bewegung): ein Herr tritt
// mit Bild und Namen auf, ruft beim Phasenwechsel etwas, und der letzte
// Schlag ist noch zu sehen, bevor die Beute kommt. Jede Taste überspringt es.

const (
	finaleShort = 900 * time.Millisecond
	finaleLong  = 3400 * time.Millisecond
	finaleSlow  = 2.4
)

type rpgFinaleMsg struct{ b *game.Battle }

// lordly: gehört der Kampf einem Herrn, Wächter oder Wiedergänger? i ist sein
// Platz, 0 = nein.
func lordly(b *game.Battle) int {
	for i := 1; i < len(b.Units); i++ {
		u := b.Units[i]
		if e, ok := content.Get().Enemy(u.Enemy); ok && (e.Boss || u.Guard || u.Echo > 0) {
			return i
		}
	}
	return 0
}

// rpgFinaleStart: der Kampf ging mit dieser Taste zu Ende.
func (a *App) rpgFinaleStart(b *game.Battle) {
	r := a.rpg
	if b == nil || r.g == nil || r.g.S.Battle != nil || gfx.Motion() == 0 || motionLevel() == 0 || len(b.Fx) == 0 {
		return
	}
	if af := r.g.S.After; r.g.S.Death == nil && (af == nil || !af.Open || !af.Won) {
		return // geflohen
	}
	r.finale, r.finaleOn = b, false
}

// rpgFinaleSkip beendet das Finale; true, wenn eins lief.
func (a *App) rpgFinaleSkip() bool {
	if a.rpg == nil || a.rpg.finale == nil {
		return false
	}
	a.rpg.finale = nil
	return true
}

func (a *App) rpgFinaleLong() bool {
	return lordly(a.rpg.finale) > 0 || a.rpg.g != nil && a.rpg.g.S.Death != nil
}

func (a *App) rpgFinaleTick() tea.Cmd {
	r := a.rpg
	if r == nil || r.finale == nil || r.finaleOn {
		return nil
	}
	r.finaleOn = true
	d, b := finaleShort, r.finale
	if a.rpgFinaleLong() {
		d = finaleLong
	}
	return tea.Tick(d, func(time.Time) tea.Msg { return rpgFinaleMsg{b} })
}

func (a *App) rpgFinaleMsg(msg tea.Msg) bool {
	m, ok := msg.(rpgFinaleMsg)
	if ok && a.rpg != nil && a.rpg.finale == m.b {
		a.rpg.finale = nil
	}
	return ok
}

// viewFinale zeichnet noch einmal den Kampfbildschirm mit dem letzten Stand.
func (a *App) viewFinale(p view.Palette, o view.Options) string {
	s := &a.rpg.g.S
	battle, screen, help := s.Battle, s.UI.Screen, s.UI.Help
	s.Battle, s.UI.Screen, s.UI.Help = a.rpg.finale, "", false
	defer func() { s.Battle, s.UI.Screen, s.UI.Help = battle, screen, help }()
	return view.Render(a.rpg.g, a.w, max(1, a.h-2), p, o)
}

// rpgStageFight: Auftritt, Ausruf oder Ende für die Bühne.
func (a *App) rpgStageFight(m *scene.Model) {
	r := a.rpg
	b := r.g.S.Battle
	if b == nil {
		return
	}
	i := lordly(b)
	if r.finale != nil {
		if !a.rpgFinaleLong() {
			return
		}
		m.Slow = finaleSlow
		switch {
		case r.g.S.Death != nil:
			m.Banner = scene.Banner{Key: m.Key + ":tod", Title: r.g.S.Hero.Name, Sub: i18n.T("fällt."), Wait: 1500 * time.Millisecond, Hold: 1600 * time.Millisecond}
		case i > 0:
			u := b.Units[i]
			m.Banner = scene.Banner{Key: m.Key + ":sieg", Fig: u.Enemy, Title: view.UnitName(r.g, u), Sub: i18n.T("ist besiegt."), Bright: true, Wait: 1300 * time.Millisecond, Hold: 1800 * time.Millisecond}
		}
		return
	}
	if i == 0 {
		return
	}
	u := b.Units[i]
	e, _ := content.Get().Enemy(u.Enemy)
	fell := !u.Alive() && slices.ContainsFunc(b.Fx, func(f game.Fx) bool { return f.Unit == i })
	switch {
	case fell: // seine Helfer stehen noch
		m.Banner = scene.Banner{Key: m.Key + ":sieg", Fig: u.Enemy, Title: view.UnitName(r.g, u), Sub: i18n.T("ist besiegt."), Bright: true, Wait: 700 * time.Millisecond, Hold: 1300 * time.Millisecond}
	case !u.Alive():
	case u.Phase == 1 && e.Phase != nil:
		m.Banner = scene.Banner{Key: m.Key + ":phase", Fig: u.Enemy, Title: view.UnitName(r.g, u), Sub: fmt.Sprintf(i18n.T("„%s“"), e.Phase.Shout.S()), Wait: 350 * time.Millisecond, Hold: 1900 * time.Millisecond}
	case b.Round <= 1 && b.Tally.Hits+b.Tally.Misses == 0:
		m.Banner = scene.Banner{Key: m.Key + ":auftritt", Fig: u.Enemy, Title: view.UnitName(r.g, u), Sub: e.Lore.S(), Hold: 2300 * time.Millisecond}
	}
}
