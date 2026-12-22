package view

import (
	"fmt"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// World: eine Zeile der Welten.
type World struct {
	Meta   game.Meta
	Saved  time.Time
	Active bool // läuft gerade
}

// Worlds: alle Welten nebeneinander (Taste W).
type Worlds struct {
	List    []World
	Sel     int
	Confirm bool // zweites d löscht
}

// worldName: Held oder „noch ohne Held“.
func worldName(m game.Meta) string {
	if m.Name == "" {
		return i18n.T("noch ohne Held")
	}
	if m.Daily != "" {
		return i18n.T("Tageslauf") + " · " + m.Name
	}
	return m.Name
}

// RenderWorlds: Liste links, rechts Bildtafel und Auskunft zur gewählten.
func RenderWorlds(c Worlds, w, h int, p Palette, o Options) string {
	st := styles(p)
	st.o = o
	if w < 20 || h < 6 {
		return fit([]string{i18n.T("Fenster zu klein für Deimelis")}, w, h)
	}
	full := h
	h = dlgH(h)
	iw := min(w-4, 104)
	lw := min(44, iw)
	wide := iw >= lw+4+28
	if !wide {
		lw = iw
	}
	sel := min(max(c.Sel, 0), max(0, len(c.List)-1))

	keys := i18n.T("↑↓ wählen · Enter spielen · n neue Welt · e eigene Abenteuer · Esc zurück")
	if len(c.List) > 0 && !c.List[sel].Active {
		keys = i18n.T("↑↓ wählen · Enter spielen · n neue Welt · e eigene Abenteuer · d löschen · Esc zurück")
	}
	if c.Confirm {
		keys = i18n.T("Noch einmal d: diese Welt für immer löschen. Andere Taste bricht ab.")
	}
	foot := append([]string{""}, st.keyRows(st.muted, keys, iw)...)
	room := h - 2 - len(foot)

	var info []string
	rw := iw
	if wide {
		rw = iw - lw - 4
	}
	if len(c.List) > 0 {
		x := c.List[sel]
		m := x.Meta
		add := func(s string, gold bool) {
			for i, l := range wrap(s, rw) {
				if gold && i == 0 {
					info = append(info, st.gold.Render(l))
				} else {
					info = append(info, st.text.Render(l))
				}
			}
		}
		if wide && rw >= content.PanelW && room >= content.PanelH/2+8 {
			tl, _ := content.Get().Tale(m.Tale)
			info = append(append(info, panelLines(tl.ID, st.base)...), "")
		}
		add(worldName(m), true)
		if m.Name != "" {
			ra, _ := content.Get().Race(m.Race)
			cl, _ := content.Get().Class(m.Class)
			add(fmt.Sprintf(i18n.T("%s · %s · Stufe %d"), ra.Name.S(), cl.Name.S(), m.Level), false)
			if m.Daily != "" {
				add(fmt.Sprintf(i18n.T("Tageslauf vom %s"), dayName(m.Daily)), false)
			}
			add(taleTitle(m.Tale), false)
			add(fmt.Sprintf(i18n.T("Schwierigkeit: %s · Todesmodus: %s"), HardName(m.Hard), modeName(m.Mode)), false)
		}
		add(fmt.Sprintf(i18n.T("Tag %d, nahe %s"), m.Day(), orDash(m.Place)), false)
		add("Seed "+m.Seed.Text(o.English), false)
		if x.Active {
			info = append(info, st.ok.Render(ansi.Truncate(i18n.T("Läuft gerade"), rw, "…")))
		} else if !x.Saved.IsZero() {
			info = append(info, st.muted.Render(ansi.Truncate(i18n.T("Zuletzt gespielt: ")+x.Saved.Local().Format("02.01.2006 15:04"), rw, "…")))
		}
	}

	rows := room
	if !wide {
		rows = max(2, room-len(info)-1)
	}
	var left []string
	if len(c.List) == 0 {
		left = append(left, st.muted.Render(ansi.Truncate(i18n.T("Noch keine Welt"), lw, "…")))
	}
	from := max(0, min(sel-rows/2, len(c.List)-rows))
	for i := from; i < len(c.List) && i < from+rows; i++ {
		x := c.List[i]
		mark, style := "  ", st.text
		if i == sel {
			mark, style = "▶ ", st.gold
		}
		dot := "  "
		if x.Active {
			dot = "● "
			if o.Plain {
				dot = "* "
			}
		}
		lvl := ""
		if x.Meta.Name != "" {
			lvl = fmt.Sprintf(i18n.T("Stufe %d"), x.Meta.Level)
		}
		left = append(left, st.pick(i == sel, mark+st.ok.Render(dot)+style.Render(padCell(worldName(x.Meta), max(6, lw-14)))+st.muted.Render(" "+lvl), lw, NoTab, i))
	}
	var lines []string
	if wide {
		lines = joinH(steady(left, nil, room), info, 4)
	} else {
		lines = append(append(left, ""), info...)
	}
	return fit(place(frame(steady(lines, foot, h-2), iw, i18n.T("Welten · Deimelis"), st, o), w, full), w, full)
}
