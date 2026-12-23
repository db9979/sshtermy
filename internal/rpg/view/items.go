package view

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Beute: Inventar (i), Händler (e) und Namen der Gegenstände. Seltenheit
// steht immer dreifach da: Farbe, Zeichen und Wort.

var unknownAdj = content.Affix{Name: content.Text{De: "unbekannt", En: "Unknown"}}

// ItemName: Name eines Gegenstands in der Sprache. Höchstens eine
// Vorsilbe und ein Nachsatz (die übrigen Affixe stehen in der Beschreibung).
func ItemName(it game.Item) string {
	c := content.Get()
	b := it.BaseOf()
	name := b.Name.S()
	switch {
	case it.Unknown:
		name = unknownAdj.Adjective(b.G) + " " + name
	case it.Uniq != "":
		if u, ok := c.Unique(it.Uniq); ok {
			name = u.Name.S()
		}
	default:
		pre, suf := "", ""
		for _, a := range it.Aff {
			x, ok := c.Affix(a.ID)
			switch {
			case !ok:
			case x.Pre && pre == "":
				pre = x.Adjective(b.G) + " "
			case !x.Pre && suf == "":
				suf = " " + x.Name.S()
			}
		}
		name = pre + name + suf
	}
	if it.Spell != "" {
		name += ": " + SpellName(it.Spell)
	}
	if it.Count() > 1 {
		name = fmt.Sprintf("%d× %s", it.Count(), name)
	}
	return name
}

// rarity colors: fest für episch und Set (das Theme hat dafür keine Farbe).
var (
	epicFg = lipgloss.Color("#b48cff")
	setFg  = lipgloss.Color("#4fc8a8")
)

func rarityStyle(r int, st sty) lipgloss.Style {
	switch r {
	case content.RarUncommon:
		return st.ok
	case content.RarRare:
		return st.accent
	case content.RarEpic:
		return lipgloss.NewStyle().Foreground(epicFg).Bold(true)
	case content.RarLegendary, content.RarUnique, content.RarMythic:
		return st.gold
	case content.RarSet:
		return lipgloss.NewStyle().Foreground(setFg).Bold(true)
	}
	return st.text
}

// RarityColor: Farbe einer Seltenheit (für Tests der Lesbarkeit).
func RarityColor(r int) color.Color {
	switch r {
	case content.RarEpic:
		return epicFg
	case content.RarSet:
		return setFg
	}
	return nil
}

// itemStyled: Text in der Farbe der Seltenheit.
func itemStyled(it game.Item, s string, st sty) string {
	if it.Mythic() {
		return rainbow(s, st.base)
	}
	return rarityStyle(it.Rar, st).Render(s)
}

// itemLabel: Zeichen + Name in Farbe der Seltenheit.
func itemLabel(it game.Item, st sty) string {
	r := content.Get().Rarity(it.Rar)
	s := itemStyled(it, r.Glyph+" "+ItemName(it), st)
	if it.Broken() {
		s += st.danger.Render(i18n.T(" (zerbrochen)"))
	}
	return s
}

// SlotName: Ausrüstungsplatz.
func SlotName(s int) string {
	return [...]string{i18n.T("Waffe"), i18n.T("Nebenhand"), i18n.T("Kopf"), i18n.T("Körper"), i18n.T("Hände"),
		i18n.T("Füße"), i18n.T("Hals"), i18n.T("Ring"), i18n.T("Ring")}[s]
}

func filterName(f int) string {
	return [...]string{i18n.T("Alle"), i18n.T("Waffen"), i18n.T("Rüstung"), i18n.T("Schmuck"), i18n.T("Verbrauch")}[f]
}

func kindName(b content.ItemBase) string {
	switch b.Kind {
	case "melee":
		return i18n.T("Nahkampfwaffe")
	case "staff":
		return i18n.T("Stab")
	case "bow":
		return i18n.T("Fernwaffe")
	case "shield":
		return i18n.T("Schild")
	case "focus":
		return i18n.T("Fokus")
	case "jewel":
		return i18n.T("Schmuck")
	case "potion":
		return i18n.T("Trank")
	case "throw":
		return i18n.T("Wurfgeschoss")
	case "scroll":
		return i18n.T("Schriftrolle")
	case "tool":
		return i18n.T("Werkzeug")
	}
	return i18n.T("Rüstung")
}

// EffectName: Wirkung mit Namen.
func EffectName(k string) string {
	for i, a := range content.Attrs {
		if a == k {
			return AttrName(i)
		}
	}
	switch k {
	case "hp":
		return i18n.T("Lebenspunkte")
	case "mp":
		return i18n.T("Mana")
	case "sp":
		return i18n.T("Ausdauer")
	case "ac":
		return i18n.T("Rüstung")
	case "hit":
		return i18n.T("Treffer")
	case "hit_ranged":
		return i18n.T("Treffer im Fernkampf")
	case "dmg":
		return i18n.T("Schaden")
	case "spell_dmg":
		return i18n.T("Zauberschaden")
	case "crit":
		return i18n.T("Kritisch (Schwelle)")
	case "leech":
		return i18n.T("Lebensraub %")
	case "travel":
		return i18n.T("Reisetempo %")
	case "sight":
		return i18n.T("Sicht")
	case "night_sight":
		return i18n.T("Nachtsicht")
	case "initiative":
		return i18n.T("Initiative")
	case "range":
		return i18n.T("Reichweite")
	case "fire_res":
		return i18n.T("Feuerschutz")
	case "cold_res":
		return i18n.T("Kälteschutz")
	case "lightning_res":
		return i18n.T("Blitzschutz")
	case "dmg_reduce":
		return i18n.T("Schaden weniger")
	case "forest_walk":
		return i18n.T("Waldläufer")
	case "poison_res":
		return i18n.T("Giftschutz")
	case "swamp_walk":
		return i18n.T("Moorgänger")
	case "thorns":
		return i18n.T("Dornen")
	case "block":
		return i18n.T("Blocken %")
	case "dodge":
		return i18n.T("Ausweichen %")
	case "save":
		return i18n.T("Rettung")
	case "heal":
		return i18n.T("Heilzauber")
	case "spell_crit":
		return i18n.T("Kritische Zauber")
	case "melee":
		return i18n.T("Nahkampf Ø")
	case "ranged":
		return i18n.T("Fernkampf Ø")
	}
	return k
}

// effectText: „+2 Stärke“; Schutz und Fähigkeiten ohne Zahl.
func effectText(k string, v int) string {
	switch k {
	case "fire_res", "cold_res", "lightning_res":
		return EffectName(k) + i18n.T(" (halber Schaden)")
	case "forest_walk":
		return EffectName(k) + i18n.T(" (Wald kostet keine Zeit)")
	}
	return signed(v) + " " + EffectName(k)
}

func kg(w int) string {
	s := fmt.Sprintf("%d.%d", w/10, w%10)
	if !i18n.English() {
		s = strings.Replace(s, ".", ",", 1)
	}
	return s
}

// itemDetail: Beschreibung eines Gegenstands.
func itemDetail(it game.Item, w int, st sty) []string {
	c := content.Get()
	b := it.BaseOf()
	r := c.Rarity(it.Rar)
	t := func(s string) string { return ansi.Truncate(s, w, "…") }
	out := []string{itemStyled(it, t(r.Glyph+" "+ItemName(it)), st)}
	head := r.Name.S() + " · " + kindName(b)
	if !b.IsUse() {
		head += fmt.Sprintf(i18n.T(" · Stufe %d"), it.Lvl)
	}
	out = append(out, st.muted.Render(t(head)))
	if it.Need > 1 {
		text := i18n.T("Erbstück: tragbar ab Stufe %d")
		if content.IsOwn(it.Uniq) {
			text = i18n.T("Tragbar ab Stufe %d.")
		}
		out = append(out, st.gold.Render(t(fmt.Sprintf(text, it.Need))))
	}
	if b.Die > 0 {
		a := strings.ToUpper(b.Attr)
		switch b.Attr {
		case "str":
			a = AttrShort(0)
		case "dex":
			a = AttrShort(1)
		case "finesse":
			a = AttrShort(0) + "/" + AttrShort(1)
		}
		s := fmt.Sprintf(i18n.T("Schaden %dW%d + %s"), b.N, b.Die, a)
		if b.Range > 0 {
			s += fmt.Sprintf(i18n.T(" · Reichweite %d"), b.Range)
		}
		if b.Two {
			s += i18n.T(" · zweihändig")
		}
		out = append(out, st.text.Render(t(s)))
	}
	if u := b.Use; u != nil {
		switch u.Kind {
		case "heal":
			out = append(out, st.text.Render(t(fmt.Sprintf(i18n.T("heilt %dW%d+%d Lebenspunkte"), u.N, u.Die, u.Bonus))))
		case "mana":
			out = append(out, st.text.Render(t(fmt.Sprintf(i18n.T("gibt %dW%d+%d Mana"), u.N, u.Die, u.Bonus))))
		case "throw":
			out = append(out, st.text.Render(t(fmt.Sprintf(i18n.T("im Kampf aufs Ziel: %dW%d %s, Reichweite %d"), u.N, u.Die, elementName(u.Element), u.Range))))
		case "identify":
			out = append(out, st.text.Render(t(i18n.T("erkennt einen unbekannten Gegenstand"))))
		case "repair":
			out = append(out, st.text.Render(t(fmt.Sprintf(i18n.T("+%d Haltbarkeit für die Waffe"), u.Bonus))))
		case "spell":
			out = append(out, st.text.Render(t(i18n.T("im Kampf: wirkt einmal, ohne Kosten"))))
			out = append(out, st.text.Render(t(i18n.T("unterwegs: lernen mit einer Probe (eigene Schule)"))))
		case "learn":
			out = append(out, st.text.Render(t(i18n.T("lehrt den Zauber sicher (eigene Schule)"))))
		}
	}
	for _, k := range it.EffectKeys(false) {
		if v := it.Effect(k); v != 0 || it.Broken() {
			sty := st.ok
			if v < 0 {
				sty = st.danger
			}
			out = append(out, sty.Render(t(effectText(k, v))))
		}
	}
	if it.Unknown {
		out = append(out, st.muted.Render(t(i18n.T("? Weitere Kräfte unbekannt: Rolle des Erkennens, Händler oder einen Sieg lang tragen."))))
	}
	if u, ok := c.Unique(it.Uniq); ok && !it.Unknown {
		if p, ok := c.Items.Powers[u.Power]; ok {
			for _, l := range wrap(p.S(), w) {
				out = append(out, st.gold.Render(l))
			}
			out = append(out, st.text.Render(t(i18n.T("Wächst mit deiner Stufe."))))
		}
		if d := u.Desc.S(); d != "" {
			for _, l := range wrap("„"+d+"“", w) {
				out = append(out, st.muted.Render(l))
			}
		}
		if set, ok := c.ItemSet(u.Set); ok {
			out = append(out, rarityStyle(content.RarSet, st).Render(t(fmt.Sprintf(i18n.T("Set: %s (%d Teile)"), set.Name.S(), len(c.SetPieces(set.ID))))))
			for _, need := range []string{"2", "3", "4"} {
				if eff, ok := set.Bonus[need]; ok {
					var parts []string
					for _, k := range sortedKeys(eff) {
						parts = append(parts, effectText(k, eff[k]))
					}
					out = append(out, st.muted.Render(t(fmt.Sprintf(i18n.T("  ab %s: %s"), need, strings.Join(parts, ", ")))))
				}
			}
		}
	}
	out = append(out, socketDetail(it, w, st)...)
	if it.MaxDur > 0 {
		s := st.muted
		if it.Dur*4 <= it.MaxDur {
			s = st.danger
		}
		out = append(out, s.Render(t(fmt.Sprintf(i18n.T("Haltbarkeit %d/%d"), it.Dur, it.MaxDur))))
	}
	out = append(out, st.muted.Render(t(fmt.Sprintf(i18n.T("Gewicht %s kg · Wert %d Salz"), kg(it.Weight()), it.Value()))))
	return out
}

func sortedKeys(m map[string]int) []string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	return keys
}

// compareLines: ▲▼ absolut und in Prozent gegen das, was jetzt da ist.
func compareLines(g *game.Game, it game.Item, w int, st sty) []string {
	stats := g.CompareItem(it)
	if len(stats) == 0 {
		return nil
	}
	t := func(s string) string { return ansi.Truncate(s, w, "…") }
	var cur string
	s := -1
	for i, name := range game.EquipSlot {
		if name == it.BaseOf().Slot {
			s = i
			break
		}
	}
	if s >= 0 && g.S.Hero.Equip[s] != nil {
		cur = ItemName(*g.S.Hero.Equip[s])
	} else {
		cur = i18n.T("nichts")
	}
	out := append([]string{st.accent.Render(t(fmt.Sprintf(i18n.T("Angelegt statt %s:"), cur)))}, verdictLines(g, it, w, st)...)
	for _, x := range stats {
		d := x.After - x.Before
		mark, sty := "=", st.muted
		switch {
		case d > 0.001:
			mark, sty = "▲", st.ok
		case d < -0.001:
			mark, sty = "▼", st.danger
		}
		delta := ""
		if mark != "=" {
			delta = " " + signedF(d)
			if x.Before != 0 {
				delta += fmt.Sprintf(" (%+.0f %%)", d*100/abs(x.Before))
			}
		}
		name := EffectName(x.Key)
		row := fmt.Sprintf("%-18s %5s → %-5s %s%s", name, num(x.Before), num(x.After), mark, delta)
		if w < 46 { // schmal: nur die Änderung
			row = fmt.Sprintf("%-13s %s%s", ansi.Truncate(name, 13, "…"), mark, delta)
		}
		out = append(out, sty.Render(t(row)))
	}
	return out
}

func abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}

func num(f float64) string {
	if f == float64(int(f)) {
		return fmt.Sprintf("%d", int(f))
	}
	s := fmt.Sprintf("%.1f", f)
	if !i18n.English() {
		s = strings.Replace(s, ".", ",", 1)
	}
	return s
}

func signedF(f float64) string {
	if f >= 0 {
		return "+" + num(f)
	}
	return "−" + num(-f)
}

// buildLine: Überblick über den Helden mit dieser Ausrüstung.
func buildLine(g *game.Game) string {
	h := &g.S.Hero
	ranged := fmt.Sprintf(i18n.T("Fernkampf Ø %s (%s)"), num(h.AvgRanged()), signed(g.RangedBonus()))
	if sp, ok := h.ActiveSpell(); ok {
		ranged = fmt.Sprintf(i18n.T("%s Ø %s (%s) · %d Mana"), SpellName(sp.ID), num(h.SpellAvg(sp)), signed(h.SpellHit(sp)), sp.Cost)
	}
	return fmt.Sprintf(i18n.T("Nahkampf Ø %s (%s) · %s · Rüstung %d · Plätze %d/%d"),
		num(h.AvgMelee()), signed(g.MeleeBonus()), ranged, h.AC(),
		len(h.Inv), game.MaxInv)
}

// ---------------------------------------------------------------- Inventar

func inventory(g *game.Game, w, h int, st sty, o Options) []string {
	hero := &g.S.Hero
	iw := roomW(w, 116)
	leftW := min(46, max(28, iw/2-2))
	rightW := max(20, iw-leftW-3)
	wide := w-4 >= 46+48+dollCols(st, o)+6 && h >= 30 && !g.InBattle()
	if wide {
		iw = min(w-4, 46+64+dollCols(st, o)+6)
		rightW = iw - leftW - dollCols(st, o) - 6
	}
	var tabs []string
	for f := range game.NumFilters {
		if f == g.S.UI.Filter {
			tabs = append(tabs, o.tab(st.accent.Render("["+filterName(f)+"]"), f))
		} else {
			tabs = append(tabs, o.tab(st.muted.Render(filterName(f)), f))
		}
	}
	head := strings.Join(tabs, "  ")
	if g.InBattle() {
		head = st.danger.Render(i18n.T("Im Kampf: ein Trank oder Wurf kostet den Zug."))
	}
	rows := g.InvRows()
	sel := min(max(g.S.UI.Sel, 0), max(0, len(rows)-1))
	listH := max(3, h-8)
	first := max(0, min(sel-listH/2, len(rows)-listH))
	var left []string
	for i := first; i < len(rows) && len(left) < listH; i++ {
		r := rows[i]
		mark := "  "
		if i == sel {
			mark = st.accent.Render("▶ ")
		}
		var line string
		if r.Slot >= 0 {
			lab := st.muted.Render(fmt.Sprintf("%-9s ", ansi.Truncate(SlotName(r.Slot), 9, "")))
			if it := hero.Equip[r.Slot]; it != nil {
				line = lab + itemLabel(*it, st)
			} else {
				line = lab + st.border.Render(i18n.T("— leer —"))
			}
		} else {
			line = itemLabel(hero.Inv[r.Idx], st)
			if r.Slot < 0 && i > 0 && rows[i-1].Slot >= 0 {
				_, _, _, _, hz, _ := corners(o)
				left = append(left, st.border.Render(strings.Repeat(hz, leftW-2)))
			}
		}
		tag := ""
		if r.Idx >= 0 && !g.InBattle() {
			tag = verdictTag(g, hero.Inv[r.Idx], st)
		}
		left = append(left, st.pick(i == sel, tagged(mark+line, tag, leftW), leftW, NoTab, i))
	}
	if len(rows) == 0 {
		left = append(left, st.muted.Render(i18n.T("Nichts dabei.")))
	}
	if free := listH - len(left); free > scaleH && !g.InBattle() && leftW >= scaleW {
		left = append(steady(left, nil, listH-scaleH), scalePic(hero, st)...)
	}
	var right []string
	it, r := g.SelItem()
	// Figur mit allen Plätzen: neben der Liste, solange etwas Getragenes (oder
	// ein leerer Platz) gewählt ist, auf breiten Bildschirmen immer
	target := r.Slot
	if it != nil && r.Slot < 0 {
		target = hero.SlotFor(*it)
	}
	doll := h >= 30 && !g.InBattle() && (wide || rightW >= dollCols(st, o) && r.Slot >= 0)
	if it != nil && doll && !wide {
		right = itemDetail(*it, rightW, st)
	} else if it != nil {
		right = itemDetail(*it, rightW, st)
		right = append(right, scrollFacts(g, *it, rightW, st)...)
		if r.Idx >= 0 && !it.BaseOf().IsUse() {
			right = append(right, "")
			right = append(right, compareLines(g, hero.Inv[r.Idx], rightW, st)...)
		}
		if h >= 34 && rightW >= SpriteCols { // das Bild nimmt, was die Angaben übrig lassen
			p := bigItem(*it, st.base, rightW, listH-len(right))
			right = append(append(right[:1:1], p...), right[1:]...)
		}
	}
	if doll && !wide {
		right = append(append(dollLines(g, target, st, o), ""), right...)
	}
	lines := []string{head, ""}
	body := joinH(steady(left, []string{strings.Repeat(" ", leftW)}, listH), right, 3)
	if wide {
		for i := range body { // mittlere Spalte gleich breit, damit die Figur steht
			body[i] += strings.Repeat(" ", max(0, iw-dollCols(st, o)-3-lipgloss.Width(body[i])))
		}
		body = joinH(body, dollLines(g, target, st, o), 3)
	}
	lines = append(lines, body...)
	// Überblick umbrechen statt abschneiden; immer zwei Zeilen, damit das
	// Fenster beim Wechsel der Ausrüstung nicht springt
	bl := wrap(buildLine(g), iw)
	for len(bl) < 2 {
		bl = append(bl, "")
	}
	foot := []string{""}
	for _, l := range bl[:2] {
		foot = append(foot, st.muted.Render(l))
	}
	weight := 0
	if it != nil {
		weight = it.Weight()
	}
	last := loadLine(hero, weight, iw, st)
	if hero.Overloaded() {
		if s := " · " + i18n.T("jeder Schritt dauert doppelt so lang"); lipgloss.Width(last+s) <= iw {
			last += st.danger.Render(s)
		}
	}
	foot = append(foot, ansi.Truncate(last, iw, "…"))
	keys := i18n.T("↑↓ wählen · Enter anlegen, benutzen · x zerlegen · d wegwerfen · Tab Filter · Esc")
	switch g.S.UI.Confirm {
	case "drop":
		keys = i18n.T("Noch einmal d: wirklich wegwerfen? Andere Taste bricht ab.")
	case "salvage":
		keys = i18n.T("Noch einmal x: zerlegen (Werkstoffe in den Beutel)? Andere Taste bricht ab.")
	default:
		if g.InBattle() {
			keys = i18n.T("↑↓ wählen · Enter benutzen (kostet den Zug) · Esc zurück zum Kampf")
		}
	}
	foot = append(foot, st.keyRows(st.muted, keys, iw)...)
	return frame(steady(lines, foot, h-2), iw, fmt.Sprintf(i18n.T("Inventar · i · Salz %d"), hero.Salt), st, o)
}

// ---------------------------------------------------------------- Händler

// shopDetail: Zeilen für Angaben und Vergleich unter den beiden Listen.
const shopDetail = 9

func shop(g *game.Game, w, h int, st sty, o Options) []string {
	hero := &g.S.Hero
	s := g.S.Shop
	if s == nil {
		return nil
	}
	iw := roomW(w, 116)
	colW := max(24, (iw-3)/2)
	t := func(x string, n int) string { return ansi.Truncate(x, n, "…") }
	list := func(items []game.Item, side int, price func(int) int, head string) []string {
		out := []string{head}
		listH := max(3, h-shopDetail-6)
		sel := g.S.UI.Sel
		first := 0
		if g.S.UI.Side == side {
			first = max(0, min(sel-listH/2, len(items)-listH))
		}
		for i := first; i < len(items) && len(out) <= listH; i++ {
			mark := "  "
			if g.S.UI.Side == side && i == sel {
				mark = st.accent.Render("▶ ")
			}
			p := fmt.Sprintf(" %d", price(i))
			tag := st.gold.Render(fmt.Sprintf("%5s", p))
			if v := verdictTag(g, items[i], st); v != "" {
				tag = v + "  " + tag
			}
			out = append(out, st.pick(g.S.UI.Side == side && i == sel, tagged(mark+itemLabel(items[i], st), tag, colW), colW, side, i))
		}
		if len(items) == 0 {
			out = append(out, st.muted.Render(i18n.T("  leer")))
		}
		return out
	}
	pl := g.W.Places[s.Place]
	back, backIdx := g.SoldHere()
	tab := func(title string, side, room int) string {
		if g.S.UI.Side == side {
			return o.tab(st.accent.Render(t(title, room)), side)
		}
		return o.tab(st.muted.Render(t(title, room)), side)
	}
	backTitle := fmt.Sprintf(i18n.T("Zurückkaufen (%d)"), len(back))
	bw := ansi.StringWidth(backTitle)
	head := tab(fmt.Sprintf(i18n.T("Ware von %s"), pl.Name), 0, max(4, colW-bw-3)) + st.muted.Render(" · ") + tab(backTitle, 2, bw)
	left := list(s.Stock, 0, func(i int) int { return g.BuyPrice(s.Stock[i]) }, head)
	if g.S.UI.Side == 2 {
		left = list(back, 2, func(i int) int { return g.BackPrice(backIdx[i]) }, head)
		if len(back) == 0 {
			left = []string{head}
			for _, l := range wrap(i18n.T("Was du hier verkaufst, liegt eine Woche bereit. Zurück bekommst du es teurer, als du es verkauft hast."), colW) {
				left = append(left, st.muted.Render(l))
			}
		}
	}
	right := list(hero.Inv, 1, func(i int) int { return g.SellPrice(hero.Inv[i]) }, tab(i18n.T("Dein Gepäck (Verkauf)"), 1, colW))
	deal := ""
	switch hc := g.HaggleChance(); {
	case hc >= 0:
		deal = fmt.Sprintf(i18n.T("Feilschen (f): Chance %d %%"), hc)
	case s.Deal > 0:
		deal = fmt.Sprintf(i18n.T("Heute %d %% günstiger"), s.Deal)
	default:
		deal = fmt.Sprintf(i18n.T("Heute %d %% teurer: der Händler ist verstimmt"), -s.Deal)
	}
	lines := []string{st.gold.Render(fmt.Sprintf(i18n.T("Salz %d"), hero.Salt)) + st.keys(st.muted, "  ·  "+deal), ""}
	// Spalten und Angaben bleiben beim Wechsel der Seite an ihrem Platz
	rows := min(max(len(s.Stock), len(hero.Inv), len(back), 2), max(3, h-shopDetail-6)) + 1
	left = steady(left, []string{strings.Repeat(" ", colW)}, rows+1)
	lines = append(lines, joinH(left, right, 3)...)
	var sel *game.Item
	if g.S.UI.Side == 0 && g.S.UI.Sel < len(s.Stock) {
		sel = &s.Stock[g.S.UI.Sel]
	} else if g.S.UI.Side == 1 && g.S.UI.Sel < len(hero.Inv) {
		sel = &hero.Inv[g.S.UI.Sel]
	} else if g.S.UI.Side == 2 && g.S.UI.Sel < len(back) {
		sel = &back[g.S.UI.Sel]
	}
	if sel != nil {
		// links Angaben (mit Bild), rechts der Vergleich mit dem Getragenen
		var d, cmp []string
		pic := itemPic(*sel, st.base)
		if h < 34 || colW < SpriteCols+30 {
			pic = nil
		}
		dw := colW
		if pic != nil {
			dw -= SpriteCols + 2
		}
		d = itemDetail(*sel, dw, st)
		cmp = compareLines(g, *sel, iw-colW-3, st)
		if sp, ok := content.Get().Spell(sel.Spell); ok {
			cmp = append([]string{scrollStatus(g, *sel, iw-colW-3, st)}, spellCompare(g, sp, iw-colW-3, st)...)
		}
		if g.S.UI.Side == 2 {
			var paid []string // zuerst, damit lange Vergleiche es nicht verdrängen
			for _, l := range wrap(soldText(g, backIdx[g.S.UI.Sel]), iw-colW-3) {
				paid = append(paid, st.gold.Render(l))
			}
			cmp = append(paid, cmp...)
		}
		if pic != nil {
			d = joinH(pic, d, 2)
		}
		d = append(steady(d, nil, shopDetail)[:shopDetail:shopDetail], strings.Repeat(" ", colW))
		lines = append(lines, joinH(d, cmp[:min(len(cmp), shopDetail)], 3)...)
	}
	extra := []string{}
	if c := g.RepairCost(); c > 0 {
		extra = append(extra, fmt.Sprintf(i18n.T("r reparieren (%d Salz)"), c))
	}
	if n := g.Unknowns(); n > 0 {
		extra = append(extra, fmt.Sprintf(i18n.T("E erkennen (%d Salz)"), n*game.IdentifyCost))
	}
	keys := i18n.T("Tab Seite · ↑↓ wählen · Enter kaufen bzw. verkaufen · z zurückkaufen · G Glücksspiel")
	if len(extra) > 0 {
		keys += " · " + strings.Join(extra, " · ")
	}
	foot := append([]string{""}, st.keyRows(st.muted, keys+i18n.T(" · Esc zurück"), iw)...)
	return frame(steady(lines, foot, h-2), iw, fmt.Sprintf(i18n.T("Händler · %s"), KindName(pl.Kind)), st, o)
}

// soldText: was es beim Verkauf gab und wie lange es noch liegt.
func soldText(g *game.Game, i int) string {
	s := g.S.Sold[i]
	if n := game.SoldDays - g.Day() + s.Day; n > 1 {
		return fmt.Sprintf(i18n.T("Verkauft für %d Salz, liegt noch %d Tage hier."), s.Paid, n)
	}
	return fmt.Sprintf(i18n.T("Verkauft für %d Salz, morgen ist es fort."), s.Paid)
}

// ---------------------------------------------------------------- Protokoll

func itemArg(s string) string {
	if it, ok := game.ItemOfKey(s); ok {
		return ItemName(it)
	}
	return "?"
}

// powerText: eine mythische Kraft hat gewirkt.
func powerText(k, v string) string {
	switch k {
	case "sprung":
		return i18n.T("Der Treffer springt weiter.")
	case "ernte":
		return fmt.Sprintf(i18n.T("Die Ernte gibt dir %s Lebenspunkte."), v)
	case "phoenix":
		return fmt.Sprintf(i18n.T("Du fällst und stehst aus der Asche wieder auf: %s Lebenspunkte!"), v)
	case "spiegel":
		return fmt.Sprintf(i18n.T("Der Spiegel wirft %s Schaden zurück."), v)
	case "erstschlag":
		return i18n.T("Erstschlag: der Treffer ist kritisch.")
	case "quell":
		return i18n.T("Die Quelle sprudelt: dieser Zauber kostet nichts.")
	case "wind":
		return i18n.T("Der Wind trägt dich: gleich noch ein Zug.")
	}
	return ""
}

func lootEntry(e game.Entry) string {
	switch e.Kind {
	case game.EvLoot:
		return fmt.Sprintf(i18n.T("Beute: %s."), itemArg(e.Arg))
	case game.EvMythic:
		return fmt.Sprintf(i18n.T("Mythischer Fund: %s!"), itemArg(e.Arg))
	case game.EvFind:
		return fmt.Sprintf(i18n.T("Neu im Fundbuch (F): %s."), itemArg(e.Arg))
	case game.EvPower:
		return powerText(e.Arg, e.Arg2)
	case game.EvLeftLoot:
		if e.Arg == "1" {
			return i18n.T("Ein Stück Beute bleibt liegen.")
		}
		return fmt.Sprintf(i18n.T("%s Stücke Beute bleiben liegen."), e.Arg)
	case game.EvLootLost:
		return fmt.Sprintf(i18n.T("Kein Platz mehr: %s bleibt liegen."), itemArg(e.Arg))
	case game.EvChest:
		return fmt.Sprintf(i18n.T("In %s steht eine alte Truhe."), e.Arg)
	case game.EvIdent:
		return fmt.Sprintf(i18n.T("Erkannt: %s."), itemArg(e.Arg))
	case game.EvBroken:
		return fmt.Sprintf(i18n.T("%s ist zerbrochen. Ein Händler kann es reparieren."), itemArg(e.Arg))
	case game.EvGift:
		return fmt.Sprintf(i18n.T("Aus der Erbtruhe genommen: %s."), itemArg(e.Arg))
	case game.EvInherit:
		return fmt.Sprintf(i18n.T("Erbstück von %s: %s."), e.Arg2, itemArg(e.Arg))
	case game.EvBequest:
		return fmt.Sprintf(i18n.T("In die Erbtruhe gelegt: %s. Wer nach dir kommt, wird es brauchen."), itemArg(e.Arg))
	case game.EvNeedLvl:
		return fmt.Sprintf(i18n.T("%s ist ein Erbstück und erst ab Stufe %s zu gebrauchen."), itemArg(e.Arg), e.Arg2)
	case game.EvDrop:
		return fmt.Sprintf(i18n.T("Weggeworfen: %s."), itemArg(e.Arg))
	case game.EvEquip:
		return fmt.Sprintf(i18n.T("Angelegt: %s."), itemArg(e.Arg))
	case game.EvUnequip:
		return fmt.Sprintf(i18n.T("Abgelegt: %s."), itemArg(e.Arg))
	case game.EvInvFull:
		return i18n.T("Das Gepäck ist voll (oder zu schwer).")
	case game.EvUse:
		return fmt.Sprintf(i18n.T("%s benutzt: +%s."), itemArg(e.Arg), e.Arg2)
	case game.EvUseNo:
		switch e.Arg2 {
		case "full":
			return i18n.T("Das brauchst du gerade nicht.")
		case "battle":
			return i18n.T("Das wirft man im Kampf.")
		}
		return i18n.T("Dafür gibt es gerade nichts zu tun.")
	case game.EvThrow:
		return fmt.Sprintf(i18n.T("Du wirfst %s."), itemArg(e.Arg))
	case game.EvNoShop:
		return i18n.T("Hier ist kein Händler. Händler gibt es in Dörfern und Städten (e).")
	case game.EvNoSalt:
		return fmt.Sprintf(i18n.T("Zu wenig Salz (%s nötig)."), e.Arg)
	case game.EvBuy:
		return fmt.Sprintf(i18n.T("Gekauft: %s für %s Salz."), itemArg(e.Arg), e.Arg2)
	case game.EvSell:
		return fmt.Sprintf(i18n.T("Verkauft: %s für %s Salz."), itemArg(e.Arg), e.Arg2)
	case game.EvRepair:
		if e.Arg == "0" {
			return i18n.T("Alles ist heil.")
		}
		return fmt.Sprintf(i18n.T("Repariert für %s Salz."), e.Arg)
	case game.EvHaggle:
		switch e.Arg {
		case "ok":
			return fmt.Sprintf(i18n.T("Gefeilscht (Wurf %s): heute 10 %% günstiger."), e.Arg2)
		case "fail":
			return fmt.Sprintf(i18n.T("Gefeilscht (Wurf %s): der Händler ist verstimmt, heute 10 %% teurer."), e.Arg2)
		}
		return i18n.T("Heute wurde schon gefeilscht.")
	case game.EvGraveItems:
		return fmt.Sprintf(i18n.T("Aus dem Grab von %s: %s Gegenstände geborgen, etwas angerostet."), e.Arg, e.Arg2)
	case game.EvOverload:
		return i18n.T("Zu schwer beladen: du kommst nur langsam voran.")
	}
	return ""
}
