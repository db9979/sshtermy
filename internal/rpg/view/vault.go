package view

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Fundbuch (F): eine Vitrine mit allen besonderen Stücken. Gefundenes steht
// als Pixelbild im Fach, Fehlendes nur als Schatten.

// itemPic: Bild eines Gegenstands, mythische haben ihr eigenes.
func itemPic(it game.Item, base rgb) []string {
	a := itemArt(it)
	a.Cols, a.Rows = SpriteCols, SpriteRows
	if l := a.lines(base); l != nil {
		return l
	}
	if it.Mythic() && !it.Unknown {
		if p := spriteLines("u/"+it.Uniq, base); p != nil {
			return p
		}
	}
	return spriteLines("i/"+it.Base, base)
}

// shadowLines: Umriss eines Bilds in einer Farbe.
func shadowLines(id string, base, c rgb) []string {
	a := spriteArt(id)
	a.Shadow = true
	if l := a.lines(base); l != nil {
		return l
	}
	sp, ok := content.Get().Sprite(id)
	if !ok {
		return nil
	}
	px := make([][]string, content.SpriteH)
	for y := range px {
		px[y] = make([]string, content.SpriteW)
		for x := range px[y] {
			if _, solid := sp.Pal[sp.Px[y][x:x+1]]; solid {
				px[y][x] = c.hex()
			}
		}
	}
	return pixelRows(px, 0, 0, content.SpriteW, content.SpriteH, base)
}

// vaultItem: Gegenstand zum Fach (für Name, Farbe und Angaben).
func vaultItem(r game.VaultRow, lvl int) game.Item {
	rar := content.RarUnique
	switch {
	case r.Unique.Mythic:
		rar = content.RarMythic
	case r.Unique.Set != "":
		rar = content.RarSet
	}
	return game.Item{Base: r.Unique.Base, Uniq: r.Unique.ID, Rar: rar, Lvl: max(lvl, r.Unique.Level)}
}

func vaultScreen(g *game.Game, w, h int, st sty, o Options) []string {
	iw := min(w-4, 116)
	rows := g.Vault()
	sel := min(max(g.S.UI.Sel, 0), len(rows)-1)
	found, myth, mythAll := 0, 0, 0
	for _, r := range rows {
		if r.Unique.Mythic {
			mythAll++
		}
		if r.Found {
			found++
			if r.Unique.Mythic {
				myth++
			}
		}
	}
	head := st.gold.Render(fmt.Sprintf(i18n.T("Gefunden %d von %d"), found, len(rows))) + st.muted.Render(" · ") +
		rainbow(fmt.Sprintf(i18n.T("mythisch %d von %d"), myth, mythAll), st.base)
	foot := append([]string{""}, st.keyRows(st.muted, i18n.T("←→ ↑↓ wählen · Esc zurück"), iw)...)

	// Angaben zum gewählten Fach
	r := rows[sel]
	it := vaultItem(r, g.S.Hero.Level)
	info := func(n int) []string {
		var out []string
		add := func(s lipgloss.Style, text string) {
			for _, l := range wrap(text, n) {
				out = append(out, s.Render(l))
			}
		}
		if !r.Found {
			out = append(out, st.muted.Render("? ? ?"))
			switch {
			case r.Unique.Mythic:
				add(st.text, i18n.T("Mythisch. Hüten vor allem Herren und Wächter der Gewölbe, auch der Erzfeind. Je länger du suchst, desto wahrscheinlicher wird der nächste Fund."))
			case r.Unique.Set != "":
				add(st.text, fmt.Sprintf(i18n.T("Teil eines Sets, zu finden ab etwa Stufe %d."), max(1, r.Unique.Level-2)))
			default:
				add(st.text, fmt.Sprintf(i18n.T("Einzigartig, zu finden ab etwa Stufe %d in Truhen und bei starken Gegnern."), max(1, r.Unique.Level-2)))
			}
			return out
		}
		out = append(out, itemStyled(it, ItemName(it), st))
		add(st.muted, fmt.Sprintf(i18n.T("%s · gefunden von %s, Tag %d"), kindName(it.BaseOf()), r.Find.Hero, r.Find.Day))
		var eff []string
		for _, k := range it.EffectKeys(false) {
			if v := it.Effect(k); v != 0 {
				eff = append(eff, effectText(k, v))
			}
		}
		add(st.ok, strings.Join(eff, " · "))
		if p, ok := content.Get().Items.Powers[r.Unique.Power]; ok {
			add(st.gold, p.S())
		}
		if d := r.Unique.Desc.S(); d != "" {
			add(st.muted, "„"+d+"“")
		}
		return out
	}
	const infoH = 6
	bottom := steady(info(iw), nil, infoH)

	room := h - 2 - 2 - len(foot) - infoH - 1
	body := st.shelves(len(rows), sel, iw, room, func(i, cell int) ([]string, string) {
		x := rows[i]
		xi := vaultItem(x, 0)
		if x.Found {
			return itemPic(xi, st.base), itemStyled(xi, ansi.Truncate(ItemName(xi), cell, "…"), st)
		}
		id := "i/" + x.Unique.Base
		if x.Unique.Mythic {
			id = "u/" + x.Unique.ID
		}
		return shadowLines(id, st.base, st.base.mix(toRGB(st.border.GetForeground()), 0.55)), st.muted.Render("? ? ?")
	}, func(i int) string {
		if rows[i].Found {
			return itemLabel(vaultItem(rows[i], 0), st)
		}
		return st.muted.Render("? ? ?")
	})
	lines := append([]string{head, ""}, body...)
	lines = append(append(lines, ""), bottom...)
	return frame(steady(lines, foot, h-2), iw, i18n.T("Fundbuch · F"), st, o)
}

// shelves: n Fächer in Regalreihen zu game.VaultCols, bei wenig Platz als
// Liste; immer so viele Zeilen, wie dafür passen. box liefert Bild und Namen
// eines Fachs, row die Listenzeile.
func (st sty) shelves(n, sel, iw, room int, box func(i, cell int) ([]string, string), row func(i int) string) []string {
	room = max(0, room)
	cell := SpriteCols + 2
	var body []string
	if iw < game.VaultCols*cell+4 || room < SpriteRows+2 {
		first := max(0, min(sel-room/2, n-room))
		for i := first; i < min(n, first+room); i++ {
			mark := "  "
			if i == sel {
				mark = st.accent.Render("▶ ")
			}
			body = append(body, st.pick(i == sel, mark+row(i), iw, NoTab, i))
		}
		return steady(body, nil, room)
	}
	gap := (iw - game.VaultCols*cell) / (game.VaultCols - 1)
	shelfH := SpriteRows + 2 // Bild, Name, Brett
	shown := room / shelfH
	total := (n + game.VaultCols - 1) / game.VaultCols
	first := max(0, min(sel/game.VaultCols-shown/2, total-shown))
	_, _, _, _, hz, _ := corners(st.o)
	for s := first; s < min(total, first+shown); s++ {
		var shelf []string
		for i := s * game.VaultCols; i < min(n, (s+1)*game.VaultCols); i++ {
			pic, name := box(i, cell)
			if i == sel {
				name = st.accent.Render("▶ ") + ansi.Truncate(name, cell-2, "…")
			}
			b := append(append([]string{}, pic...), name)
			for j := range b {
				b[j] = st.o.pick(b[j]+strings.Repeat(" ", max(0, cell-lipgloss.Width(b[j]))), NoTab, i)
			}
			if shelf == nil {
				shelf = b
			} else {
				shelf = joinH(shelf, b, gap)
			}
		}
		body = append(append(body, shelf...), st.border.Render(strings.Repeat(hz, iw)))
	}
	return steady(body, nil, shown*shelfH)
}
