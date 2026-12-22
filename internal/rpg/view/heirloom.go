package view

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Erbtruhe (T): links die Truhe mit Startstücken und Erbstücken, rechts das
// Gepäck (nur in Siedlungen kann man etwas hineinlegen), unten Angaben und
// Vergleich zum gewählten Stück.
func chestScreen(g *game.Game, w, h int, st sty, o Options) []string {
	hero := &g.S.Hero
	iw := roomW(w, 116)
	colW := max(24, (iw-3)/2)
	rightW := iw - colW - 3
	town := g.InSettlement()
	rows := g.ChestRows()
	side := g.S.UI.Side
	if !town {
		side = 0
	}
	sel := g.S.UI.Sel
	mark := func(s, i int) string {
		if side == s && i == sel {
			return st.accent.Render("▶ ")
		}
		return "  "
	}
	para := func(s lipgloss.Style, text string, n int) []string {
		var out []string
		for _, l := range wrap(text, n) {
			out = append(out, s.Render(l))
		}
		return out
	}
	title := func(s int, text string) string {
		if side == s {
			return st.accent.Render(text)
		}
		return st.muted.Render(text)
	}

	// Kopf: Bild und ein Satz, was hier zu tun ist
	intro := i18n.T("Was Helden vor dir hinterlassen haben, wartet hier auf den nächsten.")
	switch {
	case len(hero.Gifts) > 0:
		intro = i18n.T("Vor deinem Aufbruch öffnest du die alte Truhe. Ein Heiltrank liegt schon in deinem Gepäck. Nimm dir eins der Startstücke, die anderen zerfallen zu Salz.")
	case town:
		intro = i18n.T("Lege bis zu drei Stücke hinein: fällt dein Held, nimmt sich der nächste in dieser Welt eins davon.")
	}
	var head []string
	if pic := spriteLines("x/erbtruhe", st.base); pic != nil && h >= 32 && iw >= SpriteCols+40 {
		head = steady(joinH(pic, append([]string{""}, para(st.text, intro, iw-SpriteCols-3)...), 3), nil, SpriteRows)
	} else {
		head = steady(para(st.text, intro, iw), nil, 2)
		if iw < 90 {
			head = steady(para(st.text, intro, iw), nil, 3)
		}
	}
	head = append(head, "")

	foot := []string{""}
	keys := i18n.T("↑↓ wählen · Enter nehmen · Esc zurück")
	if town {
		keys = i18n.T("Tab Seite · ↑↓ wählen · Enter nehmen bzw. hineinlegen · x wegwerfen · Esc zurück")
	} else if len(g.S.World.Heirs) > 0 {
		keys = i18n.T("↑↓ wählen · Enter nehmen · x wegwerfen · Esc zurück")
	}
	if g.S.UI.Confirm == "chest" {
		foot = append(foot, st.keys(st.danger, i18n.T("Wirklich wegwerfen? x noch einmal.")))
	} else {
		foot = append(foot, st.keyRows(st.muted, keys, iw)...)
	}

	detailH := shopDetail
	listH := max(3, h-2-len(head)-len(foot)-detailH-1)

	// links: die Truhe
	var left []string
	at := 0 // Zeile der Auswahl
	if len(hero.Gifts) > 0 {
		left = append(left, title(0, i18n.T("Startstück (nimm eins)")))
	}
	for i, r := range rows {
		if !r.Gift && (i == 0 || rows[i-1].Gift) {
			if i > 0 && listH > game.NumGifts+game.MaxHeirs+2 {
				left = append(left, "")
			}
			left = append(left, title(0, fmt.Sprintf(i18n.T("Erbstücke (%d von %d)"), len(g.S.World.Heirs), game.MaxHeirs)))
		}
		if i == sel && side == 0 {
			at = len(left)
		}
		left = append(left, st.pick(side == 0 && i == sel, tagged(mark(0, i)+itemLabel(r.Item, st), verdictTag(g, r.Item, st), colW), colW, 0, i))
	}
	if len(g.S.World.Heirs) == 0 && len(hero.Gifts) == 0 {
		left = append(left, title(0, fmt.Sprintf(i18n.T("Erbstücke (%d von %d)"), 0, game.MaxHeirs)), st.muted.Render(i18n.T("  leer")))
	}

	if len(left) > listH { // wenig Platz: mitrollen
		left = left[max(0, min(at-listH/2, len(left)-listH)):]
	}

	// rechts: Gepäck oder der Hinweis, wo man etwas hineinlegen kann
	var right []string
	if town {
		right = append(right, title(1, i18n.T("Dein Gepäck")))
		n := listH - 1
		first := 0
		if side == 1 {
			first = max(0, min(sel-n/2, len(hero.Inv)-n))
		}
		for i := first; i < min(len(hero.Inv), first+n); i++ {
			right = append(right, st.pick(side == 1 && i == sel, tagged(mark(1, i)+itemLabel(hero.Inv[i], st), verdictTag(g, hero.Inv[i], st), rightW), rightW, 1, i))
		}
		if len(hero.Inv) == 0 {
			right = append(right, st.muted.Render(i18n.T("  leer")))
		}
	} else {
		right = append(right, st.muted.Render(i18n.T("Hinterlassen")))
		right = append(right, para(st.muted, i18n.T("In jeder Siedlung kannst du hier bis zu drei Stücke für deinen nächsten Helden hineinlegen."), rightW)...)
	}
	body := joinH(steady(padTo(left, colW), nil, listH), steady(right, nil, listH), 3)

	// unten: Angaben, Vergleich, Herkunft
	var it *game.Item
	note := ""
	switch {
	case side == 1 && sel < len(hero.Inv):
		it = &hero.Inv[sel]
		switch {
		case it.BaseOf().IsUse():
			note = i18n.T("Verbrauchsgüter gehören nicht in die Truhe.")
		case len(g.S.World.Heirs) >= game.MaxHeirs:
			note = i18n.T("Die Truhe ist voll: erst ein altes Stück wegwerfen oder zurücknehmen.")
		}
	case side == 0 && sel < len(rows):
		it = &rows[sel].Item
		switch r := rows[sel]; {
		case r.Own:
			note = i18n.T("Von dir hineingelegt, du kannst es zurücknehmen.")
		case !r.Gift && !g.CanInherit():
			note = fmt.Sprintf(i18n.T("Von %s. Du hast dein Erbstück schon genommen."), r.From)
		case !r.Gift:
			note = fmt.Sprintf(i18n.T("Von %s. Jeder Held nimmt sich ein Erbstück."), r.From)
		}
	}
	var d, cmp []string
	if it != nil {
		dw := colW
		pic := itemPic(*it, st.base)
		if h < 34 || colW < SpriteCols+30 {
			pic = nil
		}
		if pic != nil {
			dw -= SpriteCols + 2
		}
		d = itemDetail(*it, dw, st)
		if pic != nil {
			d = joinH(pic, d, 2)
		}
		if note != "" {
			cmp = para(st.gold, note, rightW)
		}
		cmp = append(cmp, compareLines(g, *it, rightW, st)...)
	}
	d = padTo(steady(d, nil, detailH), colW)
	lines := append(append(head, body...), "")
	lines = append(lines, joinH(d[:detailH], cmp[:min(len(cmp), detailH)], 3)...)
	return frame(steady(lines, foot, h-2), iw, i18n.T("Erbtruhe · T"), st, o)
}

// padTo: Zeilen auf feste Breite auffüllen, damit daneben nichts wandert.
func padTo(lines []string, w int) []string {
	out := make([]string, 0, len(lines)+1)
	for _, l := range lines {
		out = append(out, l+strings.Repeat(" ", max(0, w-lipgloss.Width(l))))
	}
	return append(out, strings.Repeat(" ", w))
}
