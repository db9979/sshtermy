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

// ---------------------------------------------------------------- Talente (t)

// Talentbaum: je Baum ein Pfad aus Kästen, von oben nach unten verbunden.
// Gegangene Wege sind durchgezogen, offene gestrichelt. Rechts (oder unten,
// wenn es schmal ist) steht, was das gewählte Talent bringt.

const (
	talentBoxW  = 36 // Kasten samt Rahmen
	talentSteps = 6
	talentIconW = 6 // Bild links am Kasten
	talentTreeH = 2 + talentSteps*3 + talentSteps - 1
)

func talentStateText(s game.TalentState, tier int) string {
	switch s {
	case game.TalentLearned:
		return i18n.T("gelernt")
	case game.TalentOpen:
		return i18n.T("lernbar")
	case game.TalentNoPoints:
		return i18n.T("kein Punkt frei")
	case game.TalentNeedsLevel:
		return fmt.Sprintf(i18n.T("ab Stufe %d"), game.TalentLevel(tier))
	case game.TalentNeedsPrev:
		return i18n.T("braucht das vorige")
	}
	return ""
}

// talentPics: Bild je Wirkung, aus den vorhandenen Pixelbildern.
var talentPics = map[string]string{
	"dmg": "i/langschwert", "sp": "i/lederstiefel", "hit": "i/rapier", "cleave": "i/grossaxt", "crit": "i/dolch",
	"riposte": "i/saebel", "hp": "u/drachenherz", "ac": "i/plattenruestung", "no_push": "i/eisenstiefel",
	"save": "i/amulett", "hit_ranged": "i/kurzbogen", "range": "i/langbogen", "multishot": "i/kompositbogen",
	"mark": "i/fokuskristall", "crit_ranged": "i/armbrust", "travel": "i/reisestiefel", "traps": "i/morgenstern",
	"sight": "i/laterne", "night_sight": "u/seelenlaterne", "herbs": "m/kraut", "stealth": "i/kapuze",
	"sneak_dmg": "i/dolch", "poison_hit": "i/sichel", "extra_attack": "i/bastardschwert", "locks": "x/erbtruhe",
	"barter": "f/salzgilde", "dodge": "i/lederstiefel", "fence": "p/hehler", "lucky": "u/siebter_ring",
	"pickpocket": "i/lederhandschuhe", "spell_dmg": "i/sternenstab", "chain": "i/donnerkugel",
	"spell_crit": "i/runenstab", "mp": "i/manatrank", "ward": "i/talisman", "lore": "i/zauberbuch",
	"heal": "i/heiltrank", "ward_undead": "i/siegelring", "radiant": "u/morgenrot", "revive": "x/grab",
	"martyr": "i/flegel", "claws": "i/lederhandschuhe", "thorns": "m/holz", "rumours": "p/wirt",
	"all_checks": "i/stirnreif", "guest": "p/wirt", "fame": "u/salzkrone", "smite_dmg": "i/kriegshammer",
	"fear_immune": "i/visierhelm", "block": "i/turmschild", "last_stand": "i/grosser_heiltrank",
	"stun": "u/koenigsfaust", "arrow_catch": "i/panzerhandschuhe", "blood_mana": "m/rubin_3", "leech": "m/rubin_2",
	"debt": "m/seelensplitter", "fear": "i/kriegssense", "blight": "m/knochen", "surge": "m/essenz",
	"twin": "m/amethyst_3", "rage_dmg": "i/streitaxt", "reckless": "i/zweihaender", "dmg_reduce": "i/schuppenpanzer",
	"craft": "w/umschmieden", "durability": "i/wetzstein", "fire_res": "i/feuerflasche", "socket": "w/bohren",
	"masterwork": "w/aufwerten", "initiative": "u/windlaeufer", "bleed": "i/sichel", "disengage": "i/reisestiefel",
}

// talentPic: Kennung des Bilds zu einem Talent.
func talentPic(x content.Talent) string {
	if x.Spell != "" {
		return "z/" + x.Spell
	}
	best := ""
	for k := range x.Effects {
		if best == "" || k < best {
			best = k
		}
	}
	return talentPics[best]
}

// talentArt: das eigene Bild des Talents, solange es fehlt das seiner Wirkung;
// was noch gesperrt ist, bleibt blass.
func talentArt(x content.Talent, cols, rows int, pale bool, st sty) []string {
	for _, id := range []string{"ta/" + x.ID, talentPic(x)} {
		if l := (Art{ID: id, Cols: cols, Rows: rows, Pale: pale}).lines(st.base); l != nil {
			return l
		}
	}
	return nil
}

// talentShow: der eigene Held führt vor, was das Talent im Kampf bewirkt.
func talentShow(g *game.Game, x content.Talent, w, room int, st sty) []string {
	id := "probe/z/" + x.Spell
	if x.Spell == "" {
		best := ""
		for k := range x.Effects {
			if best == "" || k < best {
				best = k
			}
		}
		id = fmt.Sprintf("probe/%s/%d", best, x.Effects[best])
	}
	h := &g.S.Hero
	return Art{ID: id, Look: &content.Look{Race: h.Race, Class: h.Class}}.wide(w, room, st.base)
}

// talentTree: ein Baum als Pfad.
func talentTree(g *game.Game, ti int, tree string, st sty, o Options) []string {
	hero, c := &g.S.Hero, content.Get()
	tr, _ := c.Tree(tree)
	tl, tr2, bl, br, hz, vt := corners(o)
	down, up, dots := "┬", "┴", "┆"
	if o.Plain {
		down, up, dots = "+", "+", ":"
	}
	boxW, icon := talentBoxW, 0
	list := c.TreeTalents(tree)
	if o.Scene != nil && len(list) > 0 && talentArt(list[0], talentIconW, 3, false, st) != nil {
		boxW, icon = talentBoxW-talentIconW, talentIconW
	}
	iw := boxW - 4
	mid := (boxW - 2) / 2
	got := 0
	for _, x := range list {
		if hero.HasTalent(x.ID) {
			got++
		}
	}
	name, head := fmt.Sprintf("%s %d/%d", tr.Name.S(), got, len(list)), st.muted
	if g.S.UI.Tree == ti {
		name, head = "▶ "+name, st.gold
	}
	name = ansi.Truncate(name, talentBoxW, "…")
	out := []string{o.tab(strings.Repeat(" ", max(0, (talentBoxW-lipgloss.Width(name))/2))+head.Render(name), ti), ""}
	for i, x := range list {
		s := hero.CanLearn(x.ID)
		mark, style, edge, tag := "○", st.muted, st.border, ""
		switch s {
		case game.TalentLearned:
			mark, style, edge = "●", st.ok, st.ok
		case game.TalentOpen:
			mark, style, edge = "◌", st.text, st.gold
			if o.Pulse {
				mark = "◉"
			}
		default:
			if hero.Level < game.TalentLevel(x.Tier) {
				tag = fmt.Sprintf(i18n.T("ab %d"), game.TalentLevel(x.Tier))
			}
		}
		sel := g.S.UI.Tree == ti && g.S.UI.Sel == i
		if sel {
			style, edge = st.accent, st.accent
		}
		label := style.Render(ansi.Truncate(mark+" "+x.Name.S(), iw-lipgloss.Width(tag)-1, "…"))
		label += strings.Repeat(" ", max(0, iw-lipgloss.Width(label)-lipgloss.Width(tag))) + st.muted.Render(tag)
		join := func(ch string) string {
			return strings.Repeat(hz, mid) + ch + strings.Repeat(hz, boxW-3-mid)
		}
		top, bottom := hz, hz
		if i > 0 {
			top = up
		}
		if i < len(list)-1 {
			bottom = down
		}
		box := []string{o.pick(edge.Render(tl+join(top)+tr2), ti, i),
			edge.Render(vt) + st.pick(sel, " "+label+" ", iw+2, ti, i) + edge.Render(vt),
			o.pick(edge.Render(bl+join(bottom)+br), ti, i)}
		if icon > 0 {
			pale := s != game.TalentLearned && s != game.TalentOpen && !sel
			if p := talentArt(x, icon, 3, pale, st); p != nil {
				box = joinH(p, box, 0)
			} else {
				box = joinH(steady(nil, []string{strings.Repeat(" ", icon)}, 3), box, 0)
			}
		}
		out = append(out, box...)
		if i < len(list)-1 {
			line, way := dots, st.border
			if s == game.TalentLearned {
				line, way = vt, st.ok
			}
			out = append(out, strings.Repeat(" ", icon+mid+1)+way.Render(line))
		}
	}
	return out
}

// talentPath: derselbe Baum als Liste, wenn die Höhe für Kästen nicht reicht.
func talentPath(g *game.Game, ti int, tree string, w int, st sty, o Options) []string {
	hero, c := &g.S.Hero, content.Get()
	tr, _ := c.Tree(tree)
	head, name := st.muted, "  "+tr.Name.S()
	if g.S.UI.Tree == ti {
		head, name = st.gold, "▶ "+tr.Name.S()
	}
	out := []string{o.tab(head.Render(ansi.Truncate(name, w, "…")), ti)}
	for i, x := range c.TreeTalents(tree) {
		s := hero.CanLearn(x.ID)
		mark, style := "○", st.muted
		switch s {
		case game.TalentLearned:
			mark, style = "●", st.ok
		case game.TalentOpen:
			mark, style = "◌", st.text
		}
		sel, prefix := g.S.UI.Tree == ti && g.S.UI.Sel == i, "  "
		if sel {
			style, prefix = st.accent, "▶ "
		}
		out = append(out, st.pick(sel, style.Render(ansi.Truncate(prefix+mark+" "+x.Name.S(), w, "…")), w, ti, i))
	}
	return out
}

// talentDetail: Bild, Wirkung und was sich an den Werten ändert.
func talentDetail(g *game.Game, x content.Talent, w, room int, pic bool, st sty) []string {
	hero := &g.S.Hero
	s := hero.CanLearn(x.ID)
	var out []string
	mark := st.muted
	switch s {
	case game.TalentLearned:
		mark = st.ok
	case game.TalentOpen:
		mark = st.gold
	}
	out = append(out, st.accent.Render(ansi.Truncate(x.Name.S(), w-20, "…"))+mark.Render("  "+talentStateText(s, x.Tier)))
	for _, l := range wrap(x.Desc.S(), w) {
		out = append(out, st.text.Render(l))
	}
	for _, v := range g.TalentGain(x) {
		style := st.ok
		if v.After < v.Before {
			style = st.danger
		}
		out = append(out, style.Render(ansi.Truncate(fmt.Sprintf("%-18s %5s → %s", gainName(v.Key), num(v.Before), num(v.After)), w, "…")))
	}
	if sp, ok := content.Get().Spell(x.Spell); ok {
		out = append(append(out, ""), spellFacts(g, sp, w, st)...)
		out = append(out, st.keyRows(st.muted, i18n.T("z im Zauberbuch wählen · f wirkt im Kampf"), w)...)
	}
	if !pic {
		return out
	}
	// darüber die Vorführung und darunter, wenn Platz ist, das eigene Bild;
	// ohne Kampfwirkung ein großes Bild
	n := room - len(out) - 1
	top := n
	if n >= 13+12 { // so bleibt unter dem Text Platz für das eigene Bild
		top = n - 12
	}
	if show := talentShow(g, x, w, top, st); show != nil {
		out = append(append(centeredIn(show, w), ""), out...)
		if l := (Art{ID: "ta/" + x.ID}).large(min(w, 44), room-len(out)-1, st.base, func() []string { return nil }); l != nil {
			out = append(append(out, ""), centeredIn(l, w)...)
		}
		return out
	}
	for _, id := range []string{"ta/" + x.ID, talentPic(x)} {
		if l := (Art{ID: id}).large(min(w, 44), min(n, 22), st.base, func() []string { return nil }); l != nil {
			return append(append(centeredIn(l, w), ""), out...)
		}
	}
	if l := st.pic(talentPic(x), w); l != nil && len(l) <= n {
		return append(append(centeredIn(l, w), ""), out...)
	}
	return out
}

func talents(g *game.Game, w, h int, st sty, o Options) []string {
	hero := &g.S.Hero
	cl, _ := content.Get().Class(hero.Class)
	iw := roomW(w, 116)
	trees := cl.Trees[:min(2, len(cl.Trees))]
	free := fmt.Sprintf(i18n.T("Talentpunkte frei: %d"), hero.TalentPts)
	if n := hero.NextTalent(); n > 0 {
		free += " · " + fmt.Sprintf(i18n.T("der nächste kommt auf Stufe %d"), n)
	}
	freeSt := st.muted
	if hero.TalentPts > 0 {
		freeSt = st.gold
	}
	legend := i18n.T("● gelernt  ◌ lernbar  ○ gesperrt")
	foot := []string{"", freeSt.Render(ansi.Truncate(free, iw, "…"))}
	if lipgloss.Width(free)+3+lipgloss.Width(legend) <= iw {
		foot[1] += st.muted.Render("   " + legend)
	} else {
		foot = append(foot, st.muted.Render(ansi.Truncate(legend, iw, "…")))
	}
	foot = append(foot, st.keyRows(st.muted, i18n.T("←→ Baum · ↑↓ Talent · Enter lernen · c Held · Esc zurück"), iw)...)
	title := fmt.Sprintf(i18n.T("Talente · %s"), cl.Name.S())
	x, ok := g.SelTalent()

	var cols [2][]string
	if iw >= 2*talentBoxW+34 && h-2 >= talentTreeH+len(foot) {
		for ti, tree := range trees {
			cols[ti] = talentTree(g, ti, tree, st, o)
		}
		left := joinH(cols[0], cols[1], 2)
		dw := iw - 2*talentBoxW - 5
		n := max(talentTreeH, dlgH(h)-2-len(foot))
		var det []string
		if ok {
			det = talentDetail(g, x, dw, n, true, st)
		}
		return frame(steady(joinH(left, steady(det, nil, n), 3), foot, n+len(foot)), iw, title, st, o)
	}
	colW := (iw - 3) / 2
	for ti, tree := range trees {
		cols[ti] = talentPath(g, ti, tree, colW, st, o)
	}
	lines := append(joinH(padTo(cols[0], colW), cols[1], 3), "")
	if ok {
		lines = append(lines, talentDetail(g, x, iw, 0, false, st)...)
	}
	return frame(steady(lines, foot, h-2), iw, title, st, o)
}
