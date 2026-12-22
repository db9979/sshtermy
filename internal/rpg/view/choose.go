package view

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Tales: Wahl der Hauptgeschichte und der Schwierigkeit, vor der Erschaffung
// des Helden.
type Tales struct {
	Sel  int // Index der Geschichte, hinter der letzten: Überraschung
	Hard int
	Seen []string // schon erlebte Enden (Kennungen)
	// Blood: gefallener Held für „Das eigene Blut“ (nil: noch verschlossen)
	Blood *game.Blood
	// Grades: höchster freier Salzgrad (0: noch keiner)
	Grades int
	Own    *content.Tale // Geschichte des eigenen Abenteuers, dann die einzige
	Back   bool          // Esc führt zurück zu „Neue Welt“
}

// HardTab: Reiter-Kennung der Schwierigkeit für die Maus.
const HardTab = 1

// Count: Zeilen der Auswahl samt „Überrasch mich“.
func (t *Tales) Count() int {
	if t.Own != nil {
		return 1
	}
	return len(t.list()) + 1
}

func (t *Tales) list() []content.Tale {
	if t.Own != nil {
		return []content.Tale{*t.Own}
	}
	return content.Get().Tales.List
}

// NewTales: Auswahl mit der ersten Geschichte, die noch kein Ende hat.
func NewTales(seen []string, hard int, back bool) *Tales {
	t := &Tales{Hard: hard, Seen: seen, Back: back}
	for i, tl := range content.Get().Tales.List {
		if t.ends(tl.ID) == 0 {
			t.Sel = i
			break
		}
	}
	return t
}

// ends: Zahl der erlebten Enden einer Geschichte.
func (t *Tales) ends(id string) int {
	n := 0
	for _, e := range content.Get().TaleEnds(id) {
		if slices.Contains(t.Seen, e.ID) {
			n++
		}
	}
	return n
}

// Select: Geschichte nach Kennung auswählen.
func (t *Tales) Select(id string) {
	for i, tl := range content.Get().Tales.List {
		if tl.ID == id {
			t.Sel = i
		}
	}
}

// Choice: gewählte Geschichte. Bei „Überrasch mich“ entscheidet das Los,
// zuerst unter denen ohne erlebtes Ende.
func (t *Tales) Choice(pick func(n int) int) string {
	list := t.list()
	if t.Sel >= 0 && t.Sel < len(list) {
		return list[t.Sel].ID
	}
	var open, fresh []content.Tale
	for _, tl := range list {
		if t.Locked(tl) {
			continue
		}
		open = append(open, tl)
		if t.ends(tl.ID) == 0 {
			fresh = append(fresh, tl)
		}
	}
	if len(fresh) == 0 {
		fresh = open
	}
	return fresh[pick(len(fresh))].ID
}

// Locked: Geschichte noch verschlossen?
func (t *Tales) Locked(tl content.Tale) bool { return tl.Locked && t.Blood == nil }

// SelLocked: die gewählte Geschichte ist noch verschlossen.
func (t *Tales) SelLocked() bool {
	list := t.list()
	return t.Sel >= 0 && t.Sel < len(list) && t.Locked(list[t.Sel])
}

// diamonds: ◆◆◇ für die Grundschwierigkeit einer Geschichte.
func diamonds(n int, o Options) string {
	if o.Plain {
		return strings.Repeat("#", n) + strings.Repeat("-", max(0, 3-n))
	}
	return strings.Repeat("◆", n) + strings.Repeat("◇", max(0, 3-n))
}

// RenderTales: Bildschirm „Geschichte wählen“. Links die Liste, rechts
// Bildtafel und Beschreibung; Größe und Rahmen bleiben beim Blättern stehen.
func RenderTales(c Tales, w, h int, p Palette, o Options) string {
	st := styles(p)
	st.o = o
	if w < 20 || h < 6 {
		return fit([]string{i18n.T("Fenster zu klein für Deimelis")}, w, h)
	}
	full := h
	h = dlgH(h)
	list := c.list()
	sel := min(max(c.Sel, 0), len(list))
	iw := min(w-4, 104)
	lw := min(34, iw)
	wide := iw >= lw+4+content.PanelW-6
	if !wide {
		lw = iw
	}

	left := []string{}
	for i := range c.Count() {
		mark, style := "  ", st.text
		if i == sel {
			mark, style = "▶ ", st.gold
		}
		if i == len(list) {
			left = append(left, st.pick(i == sel, mark+style.Render(i18n.T("Überrasch mich")), lw, NoTab, i))
			continue
		}
		tl := list[i]
		if c.Locked(tl) && i != sel {
			style = st.muted
		}
		row := mark + style.Render(padCell(tl.Title.S(), lw-6)) + st.accent.Render(diamonds(tl.Hard, o))
		left = append(left, st.pick(i == sel, row, lw, NoTab, i))
		if wide || h >= 26 {
			ends := len(content.Get().TaleEnds(tl.ID))
			line := st.muted.Render(padCell("  "+i18n.T("eigenes Abenteuer"), lw))
			if c.Own == nil {
				line = st.muted.Render(padCell("  "+fmt.Sprintf(i18n.T("Enden %d von %d"), c.ends(tl.ID), ends), lw))
			}
			if c.Locked(tl) {
				line = st.muted.Render(padCell("  "+i18n.T("noch verschlossen"), lw))
			}
			left = append(left, o.pick(line, NoTab, i))
		}
	}
	left = append(left, "", st.accent.Render(ansi.Truncate(i18n.T("Schwierigkeit"), lw, "…")))
	for i, hd := range []int{game.HardTale, game.HardNormal, game.HardHard, max(c.Hard, game.HardHard+1)} {
		name := HardName(hd)
		if i == 3 {
			switch {
			case c.Grades == 0:
				left = append(left, st.muted.Render(padCell("    "+i18n.T("Salzgrade nach einem Sieg"), lw)))
				continue
			case hd == c.Hard:
				name = fmt.Sprintf(i18n.T("Salzgrad ‹%d› von %d"), game.GradeOf(hd), c.Grades)
			default:
				name = fmt.Sprintf(i18n.T("Salzgrad 1 bis %d"), c.Grades)
			}
		}
		box, style := "○ ", st.muted
		if o.Plain {
			box = "- "
		}
		if hd == c.Hard {
			box, style = "● ", st.gold
			if o.Plain {
				box = "* "
			}
		}
		left = append(left, o.pick(style.Render(padCell("  "+box+name, lw)), HardTab, i))
	}
	if wide {
		for _, l := range wrap(hardDesc(c.Hard), lw-2) {
			left = append(left, "  "+st.muted.Render(l))
		}
	}

	rw := iw
	if wide {
		rw = iw - lw - 4
	}
	foot := append([]string{""}, st.keyRows(st.muted, talesKeys(c), iw)...)
	room := h - 2 - len(foot)
	var right []string
	if sel == len(list) {
		if wide && room >= content.PanelH/2+8 { // Raum der Bildtafel halten
			right = append(right, panelLines("zufall", st.base)...)
			right = append(right, "")
		}
		right = append(right, st.gold.Render(ansi.Truncate(i18n.T("Überrasch mich"), rw, "…")))
		for _, l := range wrap(i18n.T("Das Los entscheidet, welche Geschichte diese Welt erzählt. Am liebsten eine, die du noch nicht zu Ende gebracht hast."), rw) {
			right = append(right, st.text.Render(l))
		}
	} else {
		tl := list[sel]
		if wide && room >= content.PanelH/2+8 {
			pic := tl.ID
			if c.Own != nil {
				pic = "n_ruf"
			}
			right = append(right, panelLines(pic, st.base)...)
			right = append(right, "")
		}
		right = append(right, st.gold.Render(ansi.Truncate(tl.Title.S(), rw, "…")))
		for _, l := range wrap(tl.Lead.S(), rw) {
			right = append(right, st.text.Render(l))
		}
		if tl.Locked {
			s, note := st.danger, i18n.T("Noch verschlossen. Bring erst einen Helden zu Ende, durch Sieg, Ruhestand oder Tod.")
			if c.Blood != nil {
				s, note = st.gold, fmt.Sprintf(i18n.T("Es ist %s: %s, %s."), c.Blood.Name, RaceName(c.Blood.Race), ClassName(c.Blood.Class))
			}
			for _, l := range wrap(note, rw) {
				right = append(right, s.Render(l))
			}
		}
		right = append(right, "")
		for _, l := range wrap(tl.Feel.S(), rw) {
			right = append(right, st.muted.Render(l))
		}
		if c.Own == nil {
			for _, l := range wrap(fmt.Sprintf(i18n.T("Länge: %s"), tl.Length.S()), rw) {
				right = append(right, st.muted.Render(l))
			}
		}
		if n := c.ends(tl.ID); n > 0 {
			var names []string
			for _, e := range content.Get().TaleEnds(tl.ID) {
				if slices.Contains(c.Seen, e.ID) {
					names = append(names, e.Title.S())
				}
			}
			for _, l := range wrap(i18n.T("Erlebt: ")+strings.Join(names, " · "), rw) {
				right = append(right, st.ok.Render(l))
			}
		}
	}
	var lines []string
	if wide {
		lines = joinH(steady(left, nil, room), right, 4)
	} else {
		lines = append(append(left, ""), right...)
	}
	box := frame(steady(lines, foot, h-2), iw, i18n.T("Geschichte wählen · Deimelis"), st, o)
	return fit(place(box, w, full), w, full)
}

func talesKeys(c Tales) string {
	keys := i18n.T("↑↓ Geschichte · ←→ Schwierigkeit · Enter weiter zum Helden")
	if c.SelLocked() {
		keys = i18n.T("↑↓ Geschichte · ←→ Schwierigkeit")
	}
	if c.Back {
		keys += i18n.T(" · Esc zurück")
	}
	return keys
}
