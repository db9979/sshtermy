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
	if it.Mythic() && !it.Unknown {
		if p := spriteLines("u/"+it.Uniq, base); p != nil {
			return p
		}
	}
	return spriteLines("i/"+it.Base, base)
}

// shadowLines: Umriss eines Bilds in einer Farbe.
func shadowLines(id string, base, c rgb) []string {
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
	cell := SpriteCols + 2
	var body []string
	bodyH := max(0, room)
	if iw >= game.VaultCols*cell+4 && room >= SpriteRows+2 {
		// Regal: fünf Fächer je Reihe
		gap := (iw - game.VaultCols*cell) / (game.VaultCols - 1)
		shelfH := SpriteRows + 2 // Bild, Name, Brett
		shelves := room / shelfH
		bodyH = shelves * shelfH
		total := (len(rows) + game.VaultCols - 1) / game.VaultCols
		first := max(0, min(sel/game.VaultCols-shelves/2, total-shelves))
		_, _, _, _, hz, _ := corners(o)
		for s := first; s < min(total, first+shelves); s++ {
			var shelf []string
			for c := range game.VaultCols {
				i := s*game.VaultCols + c
				if i >= len(rows) {
					break
				}
				x := rows[i]
				xi := vaultItem(x, 0)
				id := "i/" + x.Unique.Base
				if x.Unique.Mythic {
					id = "u/" + x.Unique.ID
				}
				pic, name := shadowLines(id, st.base, st.base.mix(toRGB(st.border.GetForeground()), 0.55)), st.muted.Render("? ? ?")
				if x.Found {
					pic, name = itemPic(xi, st.base), itemStyled(xi, ansi.Truncate(ItemName(xi), cell, "…"), st)
				}
				if i == sel {
					name = st.accent.Render("▶ ") + ansi.Truncate(name, cell-2, "…")
				}
				box := append(append([]string{}, pic...), name)
				for j := range box {
					box[j] = o.pick(box[j]+strings.Repeat(" ", max(0, cell-lipgloss.Width(box[j]))), NoTab, i)
				}
				if shelf == nil {
					shelf = box
				} else {
					shelf = joinH(shelf, box, gap)
				}
			}
			body = append(append(body, shelf...), st.border.Render(strings.Repeat(hz, iw)))
		}
	} else {
		// wenig Platz: Liste
		first := max(0, min(sel-room/2, len(rows)-room))
		for i := first; i < min(len(rows), first+room); i++ {
			mark, name := "  ", st.muted.Render("? ? ?")
			if i == sel {
				mark = st.accent.Render("▶ ")
			}
			if rows[i].Found {
				name = itemLabel(vaultItem(rows[i], 0), st)
			}
			body = append(body, st.pick(i == sel, mark+name, iw, NoTab, i))
		}
	}
	lines := append([]string{head, ""}, steady(body, nil, bodyH)...)
	lines = append(append(lines, ""), bottom...)
	return frame(steady(lines, foot, h-2), iw, i18n.T("Fundbuch · F"), st, o)
}
