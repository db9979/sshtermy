package view

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Kochen (K): links die Gerichte, rechts das gewählte mit Bild, Wirkung und
// Zutaten.

func dishName(id string) string {
	d, _ := content.Get().Dish(id)
	return d.Name.S()
}

func foodName(id string) string {
	for _, f := range content.Get().Kitchen.Foods {
		if f.ID == id {
			return f.Name.S()
		}
	}
	return id
}

func foodPic(id string, st sty) []string {
	if id == "kraut" {
		return spriteLines("m/kraut", st.base)
	}
	return spriteLines("kf/"+id, st.base)
}

func dishEffects(d content.Dish, lvl int) string {
	var ks, out []string
	for k := range d.Effects {
		ks = append(ks, k)
	}
	slices.Sort(ks)
	for _, k := range ks {
		v := game.DishEffect(d, k, lvl)
		if strings.HasSuffix(k, "_res") {
			out = append(out, fmt.Sprintf("%s +%d %%", EffectName(k), v))
		} else {
			out = append(out, effectText(k, v))
		}
	}
	return strings.Join(out, " · ")
}

func mealLine(h *game.Hero, w int, st sty) string {
	tail := " · " + fightsText(h.Meal.Left)
	if ansi.StringWidth(dishName(h.Meal.ID)+tail)+2 > w { // schmal: nur die Zahl
		tail = fmt.Sprintf(" (%d)", h.Meal.Left)
	}
	name := ansi.Truncate(dishName(h.Meal.ID), max(4, w-2-ansi.StringWidth(tail)), "…")
	return st.ok.Render("◆ "+name) + st.muted.Render(tail)
}

func dishDetail(g *game.Game, d content.Dish, w int, pic bool, st sty) []string {
	var out []string
	add := func(style func(...string) string, s string) {
		for _, l := range wrap(s, w) {
			out = append(out, style(l))
		}
	}
	h := &g.S.Hero
	if !g.KnowsDish(d) {
		add(st.muted.Render, "? ? ?")
		if pic {
			out = append(out, shadowLines("kd/"+d.ID, st.base, st.base.mix(toRGB(st.border.GetForeground()), 0.55))...)
		}
		add(st.text.Render, i18n.T("Das Rezept kennt ein Wirt, in dessen Ort es die Leibspeise ist. Bestell dort einen Teller."))
		return out
	}
	add(st.gold.Render, d.Name.S())
	if pic {
		// rechts daneben die Zutaten, solange sie hinpassen
		row, rw := spriteLines("kd/"+d.ID, st.base), SpriteCols
		for _, f := range content.Get().Kitchen.Foods {
			if d.In[f.ID] > 0 && rw+3+SpriteCols <= w {
				row, rw = joinH(row, foodPic(f.ID, st), 3), rw+3+SpriteCols
			}
		}
		out = append(out, row...)
	}
	add(st.ok.Render, dishEffects(d, h.Level))
	hold := i18n.T("Warm gekocht hält es %s. Ein neues Gericht verdrängt das alte.")
	if g.StationHere(game.StFire) == "" {
		hold = i18n.T("Kalte Küche: hält nur %s. Am Feuer gekocht hält es länger.")
	}
	add(st.muted.Render, fmt.Sprintf(hold, fightCount(g.MealFights())))
	out = append(out, "")
	for _, f := range content.Get().Kitchen.Foods {
		n := d.In[f.ID]
		if n == 0 {
			continue
		}
		have := h.FoodCount(f.ID)
		style, mark := st.ok, "✓ "
		if have < n {
			style, mark = st.danger, "× "
		}
		add(style.Render, fmt.Sprintf(i18n.T("%s%d× %s (du hast %d)"), mark, n, f.Name.S(), have))
		if have < n {
			add(st.muted.Render, "  "+f.From.S())
		}
	}
	out = append(out, "")
	add(st.muted.Render, d.Lore.S())
	return out
}

func cookScreen(g *game.Game, w, h int, st sty, o Options) []string {
	iw := roomW(w, 100)
	h = min(h, 28)
	ds := content.Get().Kitchen.Dishes
	sel := min(max(g.S.UI.Sel, 0), len(ds)-1)
	known := 0
	for _, d := range ds {
		if g.KnowsDish(d) {
			known++
		}
	}
	head := st.gold.Render(fmt.Sprintf(i18n.T("Rezepte %d von %d"), known, len(ds)))
	if m := g.S.Hero.Meal; m != nil {
		head += st.muted.Render(" · ") + mealLine(&g.S.Hero, max(8, iw-ansi.StringWidth(head)-3), st)
	}
	act := i18n.T("↑↓ wählen · Enter kochen (%d Min.) · Esc zurück")
	if g.StationHere(game.StFire) == "" {
		act = i18n.T("↑↓ wählen · Enter kalt essen (%d Min.) · Esc zurück")
	}
	foot := append([]string{""}, st.keyRows(st.muted, fmt.Sprintf(act, g.CookTime()), iw)...)
	bodyH := max(1, h-5-len(foot))
	leftW := min(40, max(16, iw*2/5))
	rightW := iw - leftW - 3
	// unten links der Vorrat, wenn Platz ist
	var stock []string
	for _, f := range content.Get().Kitchen.Foods {
		if n := g.S.Hero.FoodCount(f.ID); n > 0 {
			stock = append(stock, fmt.Sprintf("%d× %s", n, f.Name.S()))
		}
	}
	store := i18n.T("Vorrat: ") + strings.Join(stock, ", ")
	if len(stock) == 0 {
		store = i18n.T("Vorrat: leer. Raste im Grünen, jage Tiere oder frag einen Bauern.")
	}
	low := wrap(store, leftW)
	listH := bodyH
	if bodyH >= len(ds)+1+len(low) {
		listH = bodyH - 1 - len(low)
	} else {
		low = nil
	}
	first := max(0, min(sel-listH/2, len(ds)-listH))
	var left []string
	for i := first; i < min(len(ds), first+listH); i++ {
		d := ds[i]
		mark, name := "  ", st.muted.Render("? ? ?")
		if i == sel {
			mark = st.accent.Render("▶ ")
		}
		switch g.CookBlock(d) {
		case "known":
		case "food":
			name = st.muted.Render(d.Name.S())
		default:
			name = st.ok.Render("✓ ") + st.text.Render(d.Name.S())
		}
		left = append(left, st.pick(i == sel, ansi.Truncate(mark+name, leftW, "…"), leftW, NoTab, i))
	}
	if low != nil {
		left = steady(left, nil, listH+1)
		for _, l := range low {
			left = append(left, st.muted.Render(l))
		}
	}
	right := dishDetail(g, ds[sel], rightW, bodyH >= 16 && rightW >= SpriteCols, st)
	body := joinH(steady(left, nil, bodyH), steady(right, nil, bodyH), 3)
	return frame(steady(append([]string{ansi.Truncate(head, iw, "…"), stationLine(g, game.StFire, iw, st), ""}, body...), foot, h-2), iw, i18n.T("Kochen · K"), st, o)
}

// fightCount: „1 Kampf“, „4 Kämpfe“.
func fightCount(n int) string {
	if n == 1 {
		return i18n.T("1 Kampf")
	}
	return fmt.Sprintf(i18n.T("%d Kämpfe"), n)
}

func cookedText(e game.Entry) string {
	n, err := strconv.Atoi(e.Arg2)
	if err != nil {
		n = 3 // Einträge aus älteren Spielständen
	}
	return fmt.Sprintf(i18n.T("Du isst: %s. Das hält %s."), dishName(e.Arg), fightCount(n))
}

func cookEntry(e game.Entry) string {
	switch e.Kind {
	case game.EvForage:
		return fmt.Sprintf(i18n.T("Für den Topf: %s× %s."), e.Arg2, foodName(e.Arg))
	case game.EvCook:
		return cookedText(e)
	case game.EvMealEnd:
		return fmt.Sprintf(i18n.T("Der Magen knurrt wieder (%s)."), dishName(e.Arg))
	case game.EvCookNo:
		switch e.Arg {
		case "known":
			return i18n.T("Dieses Rezept kennst du nicht.")
		}
		return i18n.T("Dafür fehlen Zutaten.")
	}
	return ""
}
