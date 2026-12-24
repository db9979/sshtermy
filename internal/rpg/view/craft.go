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

// Werkbank (Meilenstein 9): Rezepte, Sockel und Amboss, Beutel.

// MatName: Werkstoff oder Stein ("rubin_2") in der Sprache.
func MatName(id string) string {
	c := content.Get()
	if m, ok := c.Mat(id); ok {
		return m.Name.S()
	}
	if gm, grade, ok := c.GemOf(id); ok && grade <= len(gm.Names) {
		return gm.Names[grade-1].S()
	}
	return id
}

// matList: "2 Eisenschrott, 1 Runenstaub".
func matList(s string) string {
	var parts []string
	for _, p := range game.MatsOf(s) {
		parts = append(parts, p[1]+" "+MatName(p[0]))
	}
	return strings.Join(parts, ", ")
}

// RecipeName: Name eines Rezepts.
func RecipeName(r content.Recipe) string {
	switch r.Kind {
	case "make":
		b, _ := content.Get().Base(r.Out)
		if r.N > 1 {
			return fmt.Sprintf("%d× %s", r.N, b.Name.S())
		}
		return b.Name.S()
	case "gem":
		return fmt.Sprintf(i18n.T("%s veredeln"), MatName(r.Out))
	}
	return r.Name.S()
}

func recipePic(r content.Recipe) string {
	switch r.Kind {
	case "make":
		return "i/" + r.Out
	case "gem":
		return "m/" + r.Out
	}
	return "i/" + r.Pic
}

// gemFacts: Wirkung eines Steins je Platzgruppe.
func gemFacts(id string, w int, st sty) []string {
	var out []string
	for _, g := range []struct{ slot, label string }{{content.SlotWeapon, i18n.T("in Waffen")}, {content.SlotBody, i18n.T("in Rüstung und Schild")}, {content.SlotRing, i18n.T("in Schmuck")}} {
		if k, v := game.GemEffect(id, g.slot); k != "" {
			out = append(out, st.text.Render(ansi.Truncate(g.label+": "+effectText(k, v), w, "…")))
		}
	}
	return out
}

// socketLine: ■ besetzt, □ frei.
func socketLine(it game.Item) string {
	if it.Sock == 0 {
		return ""
	}
	return strings.Repeat("■", len(it.Gems)) + strings.Repeat("□", it.Sock-len(it.Gems))
}

// socketDetail: Zeilen zu den Sockeln eines Gegenstands (für itemDetail).
func socketDetail(it game.Item, w int, st sty) []string {
	if it.Sock == 0 {
		return nil
	}
	var parts []string
	for _, gm := range it.Gems {
		k, v := game.GemEffect(gm, it.BaseOf().Slot)
		parts = append(parts, "■ "+MatName(gm)+" ("+effectText(k, v)+")")
	}
	for range it.Sock - len(it.Gems) {
		parts = append(parts, "□ "+i18n.T("frei"))
	}
	out := []string{st.gold.Render(ansi.Truncate(i18n.T("Sockel: ")+strings.Join(parts, " · "), w, "…"))}
	if word, _, ok := it.Word(); ok {
		out = append(out, st.accent.Render(ansi.Truncate(fmt.Sprintf(i18n.T("Runenwort: %s"), word.Name.S()), w, "…")))
	}
	return out
}

// needLine: Zutat mit Bestand, grün wenn genug.
func needLine(id string, n, have int, w int, st sty) string {
	s := st.ok
	if have < n {
		s = st.danger
	}
	return s.Render(ansi.Truncate(fmt.Sprintf(i18n.T("  %d %s (%d da)"), n, MatName(id), have), w, "…"))
}

func costLines(in map[string]int, salt int, g *game.Game, w int, st sty) []string {
	h := &g.S.Hero
	var out []string
	for _, p := range game.MatsOf(matsKey(in)) {
		n, _ := strconv.Atoi(p[1])
		out = append(out, needLine(p[0], n, h.Mats[p[0]], w, st))
	}
	if salt > 0 {
		s := st.ok
		if h.Salt < salt {
			s = st.danger
		}
		out = append(out, s.Render(ansi.Truncate(fmt.Sprintf(i18n.T("  %d Salz (du hast %d)"), salt, h.Salt), w, "…")))
	}
	return out
}

// matsKey: Zutaten sortiert als Text (wie im Protokoll).
func matsKey(in map[string]int) string {
	var parts []string
	for _, k := range sortedKeys(in) {
		parts = append(parts, k+":"+strconv.Itoa(in[k]))
	}
	return strings.Join(parts, ",")
}

func craftWhy(why string) string {
	switch why {
	case "forge":
		return i18n.T("Dafür brauchst du einen Amboss.")
	case "kettle":
		return i18n.T("Dafür brauchst du einen Kessel.")
	case "mats":
		return i18n.T("Es fehlen Zutaten.")
	case "salt":
		return i18n.T("Zu wenig Salz.")
	case "sockets":
		return i18n.T("Kein freier Sockel (mehr).")
	case "gem":
		return i18n.T("Kein Stein da.")
	case "kind":
		return i18n.T("Geht bei diesem Gegenstand nicht.")
	case "full":
		return i18n.T("Kein Platz im Gepäck.")
	case "vial":
		return i18n.T("Das Fläschchen ist noch voll. Erst einprägen.")
	case "novial":
		return i18n.T("Das Fläschchen ist leer. Erst eine Kraft herausziehen.")
	case "known":
		return i18n.T("Rezept unbekannt.")
	}
	return ""
}

func craftScreen(g *game.Game, w, h int, st sty, o Options) []string {
	iw := roomW(w, 116)
	leftW := min(40, max(26, iw/2-4))
	rightW := max(20, iw-leftW-3)
	ui := g.S.UI
	var tabs []string
	for i, name := range []string{i18n.T("Rezepte"), i18n.T("Sockel und Amboss"), i18n.T("Beutel"), i18n.T("Runenworte")} {
		if i == ui.Side {
			tabs = append(tabs, o.tab(st.accent.Render("["+name+"]"), i))
		} else {
			tabs = append(tabs, o.tab(st.muted.Render(name), i))
		}
	}
	head := ansi.Truncate(strings.Join(tabs, "  "), iw, "…")
	listH := max(3, h-10)
	pic := h >= 30
	st.fill = h - 9 // so viele Zeilen haben Bild und Angaben zusammen
	var left, right []string
	var keys string
	switch ui.Side {
	case 0:
		left, right = recipePage(g, leftW, rightW, listH, pic, st)
		keys = i18n.T("↑↓ wählen · Enter herstellen · Tab Seite · Esc zurück")
	case 1:
		left, right = socketPage(g, leftW, rightW, listH, pic, st)
		keys = i18n.T("←→ Stein · Enter einsetzen · b bohren · x lösen · u umschmieden · a aufwerten · K Kraft ziehen · P prägen · Esc")
		switch ui.Confirm {
		case "x":
			keys = i18n.T("Noch einmal x: Steine herauslösen? Andere Taste bricht ab.")
		case "u":
			keys = i18n.T("Noch einmal u: Werte neu schmieden? Andere Taste bricht ab.")
		case "a":
			keys = i18n.T("Noch einmal a: aufwerten? Andere Taste bricht ab.")
		case "K":
			keys = i18n.T("Noch einmal K: Das Stück zerfällt, die Kraft bleibt. Andere Taste bricht ab.")
		case "P":
			keys = i18n.T("Noch einmal P: Kraft einprägen, je Stück nur einmal. Andere Taste bricht ab.")
		}
	case 3:
		left, right = wordPage(g, leftW, rightW, listH, pic, st)
		keys = i18n.T("↑↓ wählen · Tab Seite · Esc zurück")
	default:
		left, right = pouchPage(g, leftW, rightW, listH, pic, st)
		keys = i18n.T("↑↓ wählen · Tab Seite · Esc zurück · Zerlegen: x im Inventar")
	}
	lines := []string{head, stationLine(g, g.CraftStation(), iw, st), ""}
	lines = append(lines, joinH(left, right, 3)...)
	note := ""
	if n := len(g.S.Log); n > 0 && g.S.Log[n-1].Kind == game.EvCraftNo {
		note = st.danger.Render(ansi.Truncate(craftWhy(g.S.Log[n-1].Arg), iw, "…"))
	} else if n > 0 {
		if s := craftEntry(g.S.Log[n-1]); s != "" {
			note = st.ok.Render(ansi.Truncate(s, iw, "…"))
		}
	}
	foot := append([]string{"", note}, st.keyRows(st.muted, keys, iw)...)
	return frame(steady(lines, foot, h-2), iw, fmt.Sprintf(i18n.T("Werkbank · w · %d von %d Rezepten"), len(g.KnownRecipes()), game.RecipeTotal()), st, o)
}

func listWindow(sel, n, listH int) int { return max(0, min(sel-listH/2, n-listH)) }

func recipePage(g *game.Game, leftW, rightW, listH int, pic bool, st sty) (left, right []string) {
	rs := g.KnownRecipes()
	sel := min(max(g.S.UI.Sel, 0), max(0, len(rs)-1))
	for i := listWindow(sel, len(rs), listH); i < len(rs) && len(left) < listH; i++ {
		r := rs[i]
		mark := "  "
		if i == sel {
			mark = st.accent.Render("▶ ")
		}
		s := st.text
		tag := ""
		switch g.CraftBlock(r) {
		case "":
			tag = st.ok.Render(" ✓")
		case "forge":
			s = st.muted
			tag = st.muted.Render(" · " + stationName(game.StAnvil))
		case "kettle":
			s = st.muted
			tag = st.muted.Render(" · " + stationName(game.StKettle))
		default:
			s = st.muted
		}
		left = append(left, st.pick(i == sel, mark+s.Render(RecipeName(r))+tag, leftW, NoTab, i))
	}
	if len(rs) == 0 {
		return []string{st.muted.Render(i18n.T("Noch keine Rezepte."))}, nil
	}
	r := rs[sel]
	t := func(s string) string { return ansi.Truncate(s, rightW, "…") }
	head := []string{st.gold.Render(t(RecipeName(r)))}
	switch r.Kind {
	case "make":
		b, _ := content.Get().Base(r.Out)
		it := game.Item{Base: b.ID, Lvl: g.S.Hero.Level, N: 1}
		d := itemDetail(it, rightW, st)
		if len(d) > 2 {
			right = append(right, d[2])
		}
	case "gear":
		right = append(right, st.text.Render(t(fmt.Sprintf(i18n.T("Zufällig aus dieser Art, Stufe %d,"), g.S.Hero.Level))))
		right = append(right, st.text.Render(t(i18n.T("ungewöhnlich oder selten, mit einem Sockel."))))
	case "gem":
		right = append(right, gemFacts(r.Out, rightW, st)...)
	}
	right = append(right, "", st.muted.Render(t(i18n.T("Zutaten:"))))
	right = append(right, costLines(r.In, r.Salt, g, rightW, st)...)
	if r.Station != "" {
		s := st.muted
		if g.StationHere(r.Station) == "" {
			s = st.danger
		}
		right = append(right, s.Render(t(fmt.Sprintf(i18n.T("Braucht: %s"), stationName(r.Station)))))
	}
	if pic {
		var side []string
		for _, m := range content.Get().Craft.Mats {
			if r.In[m.ID] > 0 {
				side = append(side, "m/"+m.ID)
			}
		}
		return left, fillPic(recipePic(r), head, right, rightW, st.fill, st, side...)
	}
	return left, append(head, right...)
}

func socketPage(g *game.Game, leftW, rightW, listH int, pic bool, st sty) (left, right []string) {
	rows := g.GearRows()
	hero := &g.S.Hero
	sel := min(max(g.S.UI.Sel, 0), max(0, len(rows)-1))
	for i := listWindow(sel, len(rows), listH); i < len(rows) && len(left) < listH; i++ {
		r := rows[i]
		it := g.GearAt(r)
		mark := "  "
		if i == sel {
			mark = st.accent.Render("▶ ")
		}
		lab := st.muted.Render(fmt.Sprintf("%-9s ", ansi.Truncate(i18n.T("Gepäck"), 9, "")))
		if r.Slot >= 0 {
			lab = st.muted.Render(fmt.Sprintf("%-9s ", ansi.Truncate(SlotName(r.Slot), 9, "")))
		}
		s := ""
		if sl := socketLine(*it); sl != "" {
			s = st.gold.Render(sl) + " "
		}
		left = append(left, st.pick(i == sel, mark+lab+s+itemLabel(*it, st), leftW, NoTab, i))
	}
	if len(rows) == 0 {
		return []string{st.muted.Render(i18n.T("Nichts zum Sockeln dabei."))}, nil
	}
	it := g.GearAt(rows[sel])
	t := func(s string) string { return ansi.Truncate(s, rightW, "…") }
	head := []string{itemStyled(*it, t(ItemName(*it)), st)}
	mx := game.MaxSockets(it.BaseOf())
	if it.Sock == 0 {
		right = append(right, st.muted.Render(t(fmt.Sprintf(i18n.T("Keine Sockel (bis %d möglich)"), mx))))
	} else {
		right = append(right, socketDetail(*it, rightW, st)...)
		right = append(right, st.muted.Render(t(fmt.Sprintf(i18n.T("%d von höchstens %d Sockeln"), it.Sock, mx))))
	}
	gems := g.PouchGems()
	if len(gems) > 0 {
		gm := gems[min(g.S.UI.Pick, len(gems)-1)]
		k, v := game.GemEffect(gm, it.BaseOf().Slot)
		right = append(right, "", st.gold.Render(t(fmt.Sprintf(i18n.T("← %s (%d) →  %s"), MatName(gm), hero.Mats[gm], effectText(k, v)))))
	} else {
		right = append(right, "", st.muted.Render(t(i18n.T("Keine Steine im Beutel."))))
	}
	if a, ok := it.BestAff(); ok {
		right = append(right, st.muted.Render(t(i18n.T("Ziehbare Kraft: ")+affText(a))))
	}
	if v := hero.Vial; v != nil {
		right = append(right, st.accent.Render(t(i18n.T("Im Fläschchen: ")+affText(v.Aff))))
	}
	right = append(right, "")
	for _, sv := range []struct{ key, id string }{{"b", "bohren"}, {"x", "loesen"}, {"u", "umschmieden"}, {"a", "aufwerten"}, {"K", "ziehen"}, {"P", "praegen"}} {
		s := content.Get().Craft.Services[sv.id]
		why := g.ServiceBlock(sv.id, it)
		sty := st.text
		if why != "" {
			sty = st.muted
		}
		right = append(right, st.keys(sty, t(fmt.Sprintf("%s %s · %s, %d %s", sv.key, s.Name.S(), matList(matsKey(s.In)), s.Salt, i18n.T("Salz")))))
	}
	if pic {
		return left, fillArt(itemArt(*it), func() []string { return itemPic(*it, st.base) }, head, right, rightW, st.fill, st, nil)
	}
	return left, append(head, right...)
}

// matSample: solange der Beutel leer ist, die Werkstoffe in Bildern, damit
// man weiß, wonach man Ausschau hält.
func matSample(w, room int, st sty) []string {
	const cell, picW, picH = 18, 14, 7
	per := min(w/cell, 4)
	if per < 2 {
		return nil
	}
	mats := content.Get().Craft.Mats
	var out []string
	for at := 0; at < len(mats) && len(out)+picH+2 <= room; at += per {
		block := make([]string, picH+2)
		for _, m := range mats[at:min(at+per, len(mats))] {
			p := Art{ID: "m/" + m.ID, Cols: picW, Rows: picH}.lines(st.base)
			if p == nil {
				return nil
			}
			p = append(p, st.muted.Render(ansi.Truncate(MatName(m.ID), cell-1, "…")))
			for y := range block {
				l := ""
				if y < len(p) {
					l = p[y]
				}
				block[y] += l + strings.Repeat(" ", max(0, cell-lipgloss.Width(l)))
			}
		}
		out = append(out, block...)
	}
	return out
}

func pouchPage(g *game.Game, leftW, rightW, listH int, pic bool, st sty) (left, right []string) {
	rows := g.PouchRows()
	hero := &g.S.Hero
	sel := min(max(g.S.UI.Sel, 0), max(0, len(rows)-1))
	for i := listWindow(sel, len(rows), listH); i < len(rows) && len(left) < listH; i++ {
		mark := "  "
		if i == sel {
			mark = st.accent.Render("▶ ")
		}
		left = append(left, st.pick(i == sel, mark+st.text.Render(fmt.Sprintf("%2d  %s", hero.Mats[rows[i]], MatName(rows[i]))), leftW, NoTab, i))
	}
	if len(rows) == 0 {
		var out []string
		for _, l := range wrap(i18n.T("Der Beutel ist leer. Werkstoffe kommen aus zerlegten Gegenständen (x im Inventar), von besiegten Gegnern und beim Rasten im Grünen (Heilkraut)."), leftW) {
			out = append(out, st.keys(st.muted, l))
		}
		if pic {
			right = matSample(rightW, listH, st)
		}
		return out, right
	}
	id := rows[sel]
	t := func(s string) string { return ansi.Truncate(s, rightW, "…") }
	head := []string{st.gold.Render(t(MatName(id)))}
	if m, ok := content.Get().Mat(id); ok {
		right = append(right, st.muted.Render(t(fmt.Sprintf(i18n.T("Werkstoff · Seltenheit %d von 5"), m.Tier))))
		for _, l := range wrap(m.Desc.S(), rightW) {
			right = append(right, st.text.Render(l))
		}
	} else {
		_, grade, _ := content.Get().GemOf(id)
		right = append(right, st.muted.Render(t(fmt.Sprintf(i18n.T("Edelstein · Güte %d von 3"), grade))))
		right = append(right, gemFacts(id, rightW, st)...)
		if grade < content.GemGrades {
			right = append(right, st.muted.Render(t(i18n.T("Drei gleiche ergeben die nächste Güte."))))
		}
	}
	if pic {
		return left, fillPic("m/"+id, head, right, rightW, st.fill, st)
	}
	return left, append(head, right...)
}

// craftEntry: Protokolltexte des Handwerks.
func craftEntry(e game.Entry) string {
	item := itemArg
	switch e.Kind {
	case game.EvSalvage:
		if e.Arg2 == "" {
			return fmt.Sprintf(i18n.T("%s zerlegt."), item(e.Arg))
		}
		return fmt.Sprintf(i18n.T("%s zerlegt: %s."), item(e.Arg), matList(e.Arg2))
	case game.EvRecipe:
		if r, ok := content.Get().Recipe(e.Arg); ok {
			return fmt.Sprintf(i18n.T("Neues Rezept gelernt: %s (w)."), RecipeName(r))
		}
	case game.EvCraft:
		if _, _, ok := content.Get().GemOf(e.Arg2); ok {
			return fmt.Sprintf(i18n.T("Hergestellt: %s."), MatName(e.Arg2))
		}
		return fmt.Sprintf(i18n.T("Hergestellt: %s."), item(e.Arg2))
	case game.EvCraftNo:
		return craftWhy(e.Arg)
	case game.EvGather:
		return fmt.Sprintf(i18n.T("Beim Rasten gesammelt: %s."), MatName(e.Arg))
	case game.EvMats:
		return fmt.Sprintf(i18n.T("Für den Beutel: %s."), matList(e.Arg))
	case game.EvSocket:
		return fmt.Sprintf(i18n.T("Der Schmied bohrt einen Sockel in %s."), item(e.Arg))
	case game.EvGemSet:
		return fmt.Sprintf(i18n.T("%s sitzt jetzt in %s."), MatName(e.Arg), item(e.Arg2))
	case game.EvGemOut:
		return fmt.Sprintf(i18n.T("Der Schmied löst %s Steine aus %s."), e.Arg2, item(e.Arg))
	case game.EvWord:
		return fmt.Sprintf(i18n.T("Die Steine sprechen ein Wort: %s!"), wordName(e.Arg))
	case game.EvWordHint:
		return fmt.Sprintf(i18n.T("Eine Steintafel nennt ein Runenwort: %s (w)."), wordName(e.Arg))
	case game.EvExtract:
		return fmt.Sprintf(i18n.T("%s zerfällt. Die Kraft schimmert im Fläschchen."), item(e.Arg))
	case game.EvImprint:
		return fmt.Sprintf(i18n.T("Die Kraft wohnt jetzt in: %s."), item(e.Arg))
	case game.EvReforge:
		return fmt.Sprintf(i18n.T("Umgeschmiedet: %s."), item(e.Arg))
	case game.EvUpgrade:
		return fmt.Sprintf(i18n.T("Aufgewertet: %s."), item(e.Arg))
	}
	return ""
}
