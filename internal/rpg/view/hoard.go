package view

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Schatzkammer: vier Podeste nebeneinander, darunter Angaben und Vergleich
// zum gewählten Schatz.

// hoardArt: Bild eines Schatzes, beim Zauberbuch das des Zaubers.
func hoardArt(it game.Item) Art {
	if it.Spell != "" {
		return Art{ID: "z/" + it.Spell}
	}
	return itemArt(it)
}

// hoardNote: rechte Hälfte unten, Vergleich bzw. was der Zauber kann.
func hoardNote(g *game.Game, it game.Item, w int, st sty) []string {
	if sp, ok := content.Get().Spell(it.Spell); ok {
		out := []string{st.accent.Render(sp.Name.S())}
		for _, l := range wrap(sp.Desc.S(), w) {
			out = append(out, st.text.Render(l))
		}
		return append(out, spellFacts(g, sp, w, st)...)
	}
	return compareLines(g, it, w, st)
}

// hoardCard: ein Podest: Nummer, Bild, Name (zwei Zeilen) und Urteil.
func hoardCard(g *game.Game, it game.Item, i, w, picH int, st sty) []string {
	on := g.S.UI.Sel == i
	mid := func(s string) string {
		free := max(0, w-lipgloss.Width(s))
		return strings.Repeat(" ", free/2) + s + strings.Repeat(" ", free-free/2)
	}
	no := st.muted.Render(strconv.Itoa(i + 1))
	if on {
		no = st.accent.Render("▸ " + strconv.Itoa(i+1) + " ◂")
	}
	head := mid(no)
	if on {
		head = " " + st.lit(ansi.Cut(head, 1, w-1)) + " "
	}
	out := []string{head}
	if picH > 0 {
		a := hoardArt(it)
		a.Cols, a.Rows = 2*picH, picH
		pic := a.lines(st.base)
		if pic == nil {
			pic = itemPic(it, st.base)
		}
		for k := range picH {
			l := ""
			if k < len(pic) {
				l = pic[k]
			}
			out = append(out, mid(l))
		}
	}
	name := wrap(content.Get().Rarity(it.Rar).Glyph+" "+ItemName(it), w-2)
	for k := range 2 {
		l := ""
		if k < len(name) {
			l = itemStyled(it, name[k], st)
		}
		if k == 1 && len(name) > 2 {
			l += st.muted.Render("…")
		}
		out = append(out, mid(l))
	}
	tag := verdictTag(g, it, st)
	if tag == "" {
		tag = st.gold.Render(kindName(it.BaseOf()))
	}
	out = append(out, mid(tag))
	for k := range out {
		out[k] = st.o.pick(out[k], NoTab, i)
	}
	return out
}

func hoardScreen(g *game.Game, w, h int, st sty, o Options) []string {
	hoard := g.Hoard()
	if hoard == nil || len(hoard.Items) == 0 {
		return nil
	}
	items := hoard.Items
	sel := min(max(g.S.UI.Sel, 0), len(items)-1)
	iw := roomW(w, 116)
	foot := append([]string{""}, st.keyRows(st.muted, i18n.T("←→ ansehen · Enter diesen nehmen · Esc noch überlegen"), iw)...)
	room := h - 2 - len(foot)

	var lines []string
	for _, l := range wrap(i18n.T("Vier Schätze, und über jedem hängt ein offener Käfig. Nimm einen, dann fallen die anderen zu, und der Lärm weckt alles auf dieser Ebene."), iw) {
		lines = append(lines, st.text.Render(l))
	}
	lines = append(lines, "")

	// unten so viel Platz, wie der längste Schatz braucht: nichts wackelt
	colW := (iw - 3) / 2
	low := 0
	for _, it := range items {
		low = max(low, len(itemDetail(it, colW, st)), len(hoardNote(g, it, iw-colW-3, st)))
	}
	cell := iw / len(items)
	if cell < 16 || room < len(lines)+5+4 { // schmal: eine Liste
		for i, it := range items {
			mark := "  "
			if i == sel {
				mark = st.accent.Render("▶ ")
			}
			lines = append(lines, st.pick(i == sel, tagged(mark+st.muted.Render(strconv.Itoa(i+1)+" ")+itemLabel(it, st), verdictTag(g, it, st), iw), iw, NoTab, i))
		}
	} else {
		picH := min(12, (cell-2)/2, room-len(lines)-low-5)
		if picH < 5 {
			picH = 0
		}
		cards := make([]string, 4+picH)
		for i, it := range items {
			for k, l := range hoardCard(g, it, i, cell, picH, st) {
				cards[k] += l
			}
		}
		lines = append(lines, cards...)
	}
	lines = append(lines, "")
	it := items[sel]
	if iw >= 70 {
		lines = append(lines, joinH(steady(padTo(itemDetail(it, colW, st), colW), nil, low), hoardNote(g, it, iw-colW-3, st), 3)...)
	} else {
		lines = append(append(lines, itemDetail(it, iw, st)...), hoardNote(g, it, iw, st)...)
	}
	return frame(steady(lines, foot, h-2), iw, i18n.T("Schatzkammer"), st, o)
}

// hoardSide: was in der Spalte steht, wenn man an einem Podest steht.
func hoardSide(g *game.Game, w int, st sty) []string {
	if g.HoardDone() {
		return wrapped(st.muted, i18n.T("Die Käfige sind zu. Hier gibt es nichts mehr."), w)
	}
	out := append(wrapped(st.gold, i18n.T("Eine Schatzkammer: einer von vier darf mit."), w), st.keyRows(st.gold, i18n.T("Enter Schätze ansehen"), w)...)
	if nearMob(g) < 0 && w >= 24 && hasScene("x_schatzkammer") {
		out = append(append(out, ""), Art{ID: "x/schatzkammer", Cols: w, Rows: sceneRows(w)}.lines(st.base)...)
	}
	return out
}

func wrapped(s lipgloss.Style, text string, w int) []string {
	var out []string
	for _, l := range wrap(text, w) {
		out = append(out, s.Render(l))
	}
	return out
}

// hoardEntry: Protokolltexte.
func hoardEntry(e game.Entry) string {
	switch e.Kind {
	case game.EvHoardSee:
		return i18n.T("Eine Schatzkammer! Vier Podeste, vier Schätze, und über jedem ein Käfig an einer Kette.")
	case game.EvHoardTake:
		it, _ := game.ItemOfKey(e.Arg)
		return fmt.Sprintf(i18n.T("Du nimmst: %s. Die anderen Käfige krachen herunter, und der Lärm rollt durch alle Gänge."), ItemName(it))
	}
	return ""
}
