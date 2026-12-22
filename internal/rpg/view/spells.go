package view

import (
	"fmt"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/dice"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// SpellName: Name eines Zaubers.
func SpellName(id string) string {
	if sp, ok := content.Get().Spell(id); ok {
		return sp.Name.S()
	}
	return id
}

// SchoolName: Name einer Schule.
func SchoolName(id string) string {
	if sc, ok := content.Get().School(id); ok {
		return sc.Name.S()
	}
	return id
}

func spellKindName(k string) string {
	switch k {
	case "bolt":
		return i18n.T("Geschoss")
	case "area":
		return i18n.T("Fläche")
	case "chain":
		return i18n.T("Kette")
	case "drain":
		return i18n.T("Saugen")
	case "heal":
		return i18n.T("Heilung")
	case "shield":
		return i18n.T("Schutz")
	case "hold":
		return i18n.T("Festhalten")
	case "weaken":
		return i18n.T("Schwächen")
	case "light":
		return i18n.T("Licht")
	case "reveal":
		return i18n.T("Erkunden")
	case "home":
		return i18n.T("Reise")
	case "calm":
		return i18n.T("Ruhe")
	}
	return k
}

// poolName: Mana oder Ausdauer.
func poolName(sp content.Spell) string {
	if sp.Trick() {
		return i18n.T("Ausdauer")
	}
	return i18n.T("Mana")
}

// spellEffect: Wirkung als kurzer Satz mit den Werten dieses Helden.
func spellEffect(h *game.Hero, sp content.Spell) string {
	n, die, bonus := h.SpellDice(sp)
	dmg := fmt.Sprintf("%dW%d", n, die)
	if bonus != 0 {
		dmg += signed(bonus)
	}
	el := elementName(sp.Element)
	if sp.Element == "wild" {
		el = i18n.T("Feuer, Kälte oder Blitz")
	}
	if el != "" {
		dmg += " " + el
	}
	switch sp.Kind {
	case "bolt":
		return fmt.Sprintf(i18n.T("%s Schaden am Ziel"), dmg)
	case "area":
		return fmt.Sprintf(i18n.T("%s Schaden an allen im Umkreis %d ums Ziel"), dmg, sp.Radius)
	case "chain":
		return fmt.Sprintf(i18n.T("%s Schaden, springt %d-mal weiter (je halb so viel)"), dmg, sp.Jumps)
	case "drain":
		return fmt.Sprintf(i18n.T("%s Schaden, die Hälfte heilt dich"), dmg)
	case "heal":
		return fmt.Sprintf(i18n.T("heilt %dW%d%s Lebenspunkte"), n, die, signed(bonus))
	case "shield":
		return fmt.Sprintf(i18n.T("Rüstung +%d für %d Runden"), sp.Amount, sp.Turns)
	case "hold":
		return fmt.Sprintf(i18n.T("Ziel setzt %d Runden aus (Herren halb so lang)"), sp.Turns)
	case "weaken":
		return fmt.Sprintf(i18n.T("Rüstung des Ziels −%d für %d Runden"), sp.Amount, sp.Turns)
	case "light":
		return fmt.Sprintf(i18n.T("in Grüften %d Felder weiter sehen, %d Schritte lang"), 4, sp.Turns)
	case "reveal":
		return fmt.Sprintf(i18n.T("erkundet das Land im Umkreis %d"), sp.Amount)
	case "home":
		return i18n.T("zurück in die letzte Siedlung (eine halbe Stunde)")
	case "calm":
		return fmt.Sprintf(i18n.T("%d Schritte lang keine Begegnungen"), sp.Amount)
	}
	return ""
}

// spellFacts: alle Angaben zu einem Zauber (Zauberbuch, Rollen im Inventar).
func spellFacts(g *game.Game, sp content.Spell, w int, st sty) []string {
	h := &g.S.Hero
	t := func(s string) string { return ansi.Truncate(s, w, "…") }
	out := []string{st.muted.Render(t(fmt.Sprintf(i18n.T("%s · %s · Stufe %d"), SchoolName(sp.School), spellKindName(sp.Kind), sp.Level)))}
	for _, l := range wrap(spellEffect(h, sp), w) {
		out = append(out, st.text.Render(l))
	}
	switch {
	case sp.Range == 0:
		out = append(out, st.text.Render(t(i18n.T("wirkt auf dich"))))
	case sp.Trick():
		out = append(out, st.text.Render(t(fmt.Sprintf(i18n.T("Reichweite %d · braucht freie Sicht"), h.SpellRange(sp)))))
	default:
		for _, l := range wrap(fmt.Sprintf(i18n.T("Reichweite %d · geht durch Bäume, nicht durch Fels"), h.SpellRange(sp)), w) {
			out = append(out, st.text.Render(l))
		}
	}
	cost := fmt.Sprintf(i18n.T("Kosten %d %s"), sp.Cost, poolName(sp))
	switch {
	case sp.Cool == 1:
		cost += i18n.T(" · danach eine Runde Pause")
	case sp.Cool > 1:
		cost += fmt.Sprintf(i18n.T(" · danach %d Runden Pause"), sp.Cool)
	}
	out = append(out, st.text.Render(t(cost)))
	if b := g.S.Battle; b != nil {
		if a, ok := g.AimSpell(sp, b.Target); ok {
			out = append(out, st.gold.Render(t(fmt.Sprintf(i18n.T("Gegen %s: %d %% · %s Schaden"), EnemyName(b.Units[b.Target].Enemy), a.Hit, dmgSpan(a)))),
				aimLine(a, t, st))
		}
	} else if sp.Targeted() {
		out = append(out, st.muted.Render(t(fmt.Sprintf(i18n.T("Treffer %s gegen die Rüstung des Ziels"), signed(h.SpellHit(sp))))))
	}
	where := i18n.T("nur im Kampf")
	switch {
	case sp.Field && sp.InBattle():
		where = i18n.T("im Kampf und unterwegs")
	case sp.Field:
		where = i18n.T("nur unterwegs")
	}
	out = append(out, st.muted.Render(t(where)))
	for _, l := range wrap("„"+sp.Desc.S()+"“", w) {
		out = append(out, st.muted.Render(l))
	}
	return out
}

// book: Zauberbuch (z). Links alle Zauber der Schulen dieser Klasse,
// Unbekanntes verdeckt; rechts Bild und Angaben.
func book(g *game.Game, w, h int, st sty, o Options) []string {
	hero := &g.S.Hero
	iw := min(w-4, 116)
	leftW := min(40, max(24, iw/2-4))
	rightW := max(20, iw-leftW-3)
	rows := g.BookRows()
	sel := min(max(g.S.UI.Sel, 0), max(0, len(rows)-1))
	listH := max(3, h-8)
	// Liste mit Schulköpfen
	type line struct {
		text string
		row  int
	}
	var all []line
	known := 0
	for i, sp := range rows {
		if i == 0 || rows[i-1].School != sp.School {
			all = append(all, line{st.accent.Render(ansi.Truncate(SchoolName(sp.School), leftW, "…")), -1})
		}
		mark := "  "
		if i == sel {
			mark = st.accent.Render("▶ ")
		}
		var txt string
		switch {
		case hero.Knows(sp.ID):
			known++
			txt = st.text.Render(SpellName(sp.ID))
			if sp.ID == hero.Active && hero.IsCaster() {
				txt += st.gold.Render(" · ") + st.key.Render("f")
			}
			if c := g.SpellCool(sp.ID); c > 0 {
				txt += st.muted.Render(fmt.Sprintf(i18n.T(" · %d Rd."), c))
			}
		case sp.Level <= hero.Level:
			txt = st.muted.Render(fmt.Sprintf(i18n.T("· · · unbekannt, Stufe %d"), sp.Level))
		default:
			txt = st.border.Render(fmt.Sprintf(i18n.T("· · · ab Stufe %d"), sp.Level))
		}
		tag := ""
		if hero.Knows(sp.ID) {
			tag = spellTag(hero, sp, st)
			if b := g.S.Battle; b != nil { // im Kampf zählt das Ziel, nicht der Durchschnitt
				if a, ok := g.AimSpell(sp, b.Target); ok {
					s := st.text
					if a.Kill >= 50 {
						s = st.gold
					}
					tag = s.Render(fmt.Sprintf("%d %% · %s", a.Hit, dmgSpan(a)))
				}
			}
		}
		all = append(all, line{st.pick(i == sel, tagged(mark+txt, tag, leftW), leftW, NoTab, i), i})
	}
	at := 0
	for k, l := range all {
		if l.row == sel {
			at = k
		}
	}
	first := max(0, min(at-listH/2, len(all)-listH))
	var left []string
	for k := first; k < len(all) && len(left) < listH; k++ {
		left = append(left, all[k].text)
	}
	if len(rows) == 0 {
		left = append(left, st.muted.Render(i18n.T("Diese Klasse kennt keine Zauber.")))
	}
	var right []string
	if sel < len(rows) {
		sp := rows[sel]
		if hero.Knows(sp.ID) || sp.Level <= hero.Level {
			t := func(s string) string { return ansi.Truncate(s, rightW, "…") }
			name := SpellName(sp.ID)
			if !hero.Knows(sp.ID) {
				name = i18n.T("Noch nicht gelernt")
			}
			head := []string{st.gold.Render(t(name))}
			if hero.Knows(sp.ID) {
				if pic := spriteLines("z/"+sp.ID, st.base); pic != nil && rightW >= SpriteCols {
					head = append(head, pic...)
				}
				right = append(head, "")
				right = append(right, spellFacts(g, sp, rightW, st)...)
				if c := spellCompare(g, sp, rightW, st); c != nil && len(right)+1+len(c) <= listH {
					right = append(append(right, ""), c...)
				}
			} else {
				right = append(head, st.muted.Render(t(fmt.Sprintf(i18n.T("%s · Stufe %d"), SchoolName(sp.School), sp.Level))), "")
				for _, l := range wrap(i18n.T("Kommt mit einem Stufenaufstieg, aus einer Zauberrolle (Probe) oder einer Zauberfibel (sicher). Rollen und Fibeln findet man in Truhen, Grüften, bei Herren und Händlern."), rightW) {
					right = append(right, st.muted.Render(l))
				}
			}
		}
	}
	res := i18n.T("Mana")
	cur, mx := hero.MP, hero.MaxMP()
	if !hero.IsCaster() {
		res, cur, mx = i18n.T("Ausdauer"), hero.SP, hero.MaxSP()
	}
	head := st.muted.Render(ansi.Truncate(fmt.Sprintf(i18n.T("Bekannt %d von %d · %s %d/%d"), known, len(rows), res, cur, mx), iw, "…"))
	lines := []string{head, ""}
	lines = append(lines, joinH(left, right, 3)...)
	keys := i18n.T("↑↓ wählen · Tab nächste Schule · Enter wirken bzw. auf f legen · Esc zurück")
	if g.InBattle() {
		keys = i18n.T("↑↓ wählen · Enter wirken (kostet den Zug) · Esc zurück zum Kampf")
	}
	foot := append([]string{""}, st.keyRows(st.muted, keys, iw)...)
	title := i18n.T("Zauberbuch · z")
	if !hero.IsCaster() {
		title = i18n.T("Kniffe · z")
	}
	return frame(steady(lines, foot, h-2), iw, title, st, o)
}

// spellEntry: Protokolltexte des Zauberbuchs.
func spellEntry(e game.Entry) string {
	switch e.Kind {
	case game.EvLearn:
		switch e.Arg2 {
		case "scroll":
			return fmt.Sprintf(i18n.T("Du entzifferst die Rolle und lernst %s."), SpellName(e.Arg))
		case "book":
			return fmt.Sprintf(i18n.T("Du liest die Fibel und lernst %s."), SpellName(e.Arg))
		}
		return fmt.Sprintf(i18n.T("Neu im Zauberbuch: %s (z)."), SpellName(e.Arg))
	case game.EvLearnFail:
		return fmt.Sprintf(i18n.T("Die Zeichen verschwimmen (%s). Die Rolle zerfällt, %s bleibt fremd."), rollText(e.Arg2), SpellName(e.Arg))
	case game.EvLearnNo:
		switch e.Arg2 {
		case "known":
			return fmt.Sprintf(i18n.T("%s kennst du schon."), SpellName(e.Arg))
		case "level":
			sp, _ := content.Get().Spell(e.Arg)
			return fmt.Sprintf(i18n.T("%s ist noch zu schwer für dich (ab Stufe %d)."), SpellName(e.Arg), max(1, sp.Level-2))
		}
		return fmt.Sprintf(i18n.T("%s gehört zu einer fremden Schule. Im Kampf kannst du die Rolle trotzdem einmal wirken."), SpellName(e.Arg))
	case game.EvCast:
		switch sp, _ := content.Get().Spell(e.Arg); sp.Kind {
		case "heal":
			return fmt.Sprintf(i18n.T("%s: +%s Lebenspunkte."), SpellName(e.Arg), e.Arg2)
		case "shield":
			return fmt.Sprintf(i18n.T("%s: Rüstung +%s."), SpellName(e.Arg), e.Arg2)
		case "light":
			return fmt.Sprintf(i18n.T("%s: dein Licht reicht weiter."), SpellName(e.Arg))
		case "calm":
			return fmt.Sprintf(i18n.T("%s: eine Weile lässt man dich in Ruhe."), SpellName(e.Arg))
		}
		return fmt.Sprintf(i18n.T("Du wirkst %s."), SpellName(e.Arg))
	case game.EvScrollCast:
		return fmt.Sprintf(i18n.T("Die Rolle flammt auf: %s."), SpellName(e.Arg))
	case game.EvCastNo:
		switch e.Arg2 {
		case "cost":
			sp, _ := content.Get().Spell(e.Arg)
			return fmt.Sprintf(i18n.T("Für %s fehlt dir %s (braucht %d)."), SpellName(e.Arg), poolName(sp), sp.Cost)
		case "cool":
			return fmt.Sprintf(i18n.T("%s braucht noch eine Pause."), SpellName(e.Arg))
		case "battle":
			return fmt.Sprintf(i18n.T("%s geht nicht im Kampf."), SpellName(e.Arg))
		case "field":
			return fmt.Sprintf(i18n.T("%s wirkt nur im Kampf."), SpellName(e.Arg))
		case "crypt":
			return fmt.Sprintf(i18n.T("%s findet aus der Gruft keinen Weg."), SpellName(e.Arg))
		case "full":
			return i18n.T("Du bist unverletzt.")
		}
	case game.EvHeld:
		return fmt.Sprintf(i18n.T("%s ist gebannt (%s Runden)."), EnemyName(e.Arg), e.Arg2)
	case game.EvWeakened:
		return fmt.Sprintf(i18n.T("%s ist geschwächt: Rüstung −%s."), EnemyName(e.Arg), e.Arg2)
	case game.EvDrain:
		return fmt.Sprintf(i18n.T("Du nimmst dir %s Lebenspunkte."), e.Arg2)
	case game.EvRevealed:
		return fmt.Sprintf(i18n.T("Das Land zeigt sich: %s neu erkundet."), fieldsS(e.Arg2))
	case game.EvGoneHome:
		return fmt.Sprintf(i18n.T("Ein Schritt, ein Ziehen hinter dem Nabel, und du stehst in %s."), e.Arg)
	case game.EvActive:
		return fmt.Sprintf(i18n.T("%s liegt jetzt auf f."), SpellName(e.Arg))
	}
	return ""
}

// scrollStatus: passt die Rolle zum Helden?
func scrollStatus(g *game.Game, it game.Item, w int, st sty) string {
	h := &g.S.Hero
	t := func(s string) string { return ansi.Truncate(s, w, "…") }
	switch {
	case h.Knows(it.Spell):
		return st.muted.Render(t(i18n.T("Kennst du schon.")))
	case content.Get().CanLearn(h.Class, it.Spell):
		return st.ok.Render(t(fmt.Sprintf(i18n.T("Deine Schule (%s): lernbar."), SchoolName(spellSchool(it.Spell)))))
	}
	return st.muted.Render(t(fmt.Sprintf(i18n.T("Fremde Schule (%s): nur einmal wirken."), SchoolName(spellSchool(it.Spell)))))
}

func spellSchool(id string) string {
	sp, _ := content.Get().Spell(id)
	return sp.School
}

// scrollFacts: Angaben zum Zauber einer Rolle bzw. Fibel im Inventar.
func scrollFacts(g *game.Game, it game.Item, w int, st sty) []string {
	sp, ok := content.Get().Spell(it.Spell)
	if !ok {
		return nil
	}
	out := []string{"", scrollStatus(g, it, w, st)}
	if pic := spriteLines("z/"+sp.ID, st.base); pic != nil && w >= SpriteCols {
		out = append(out, pic...)
	}
	out = append(out, spellFacts(g, sp, w, st)...)
	if c := spellCompare(g, sp, w, st); c != nil {
		out = append(append(out, ""), c...)
	}
	return out
}

// ShieldUp: Schutzzauber läuft.
func ShieldUp(g *game.Game) bool { b := g.S.Battle; return b != nil && b.ShieldT > 0 }

// activeLine: Zeile zum aktiven Zauber gegen das Ziel i im Abstand d.
func activeLine(g *game.Game, sp content.Spell, d, i int, t func(string) string, st sty) string {
	h := &g.S.Hero
	b := g.S.Battle
	hu, u := b.Units[0], b.Units[i]
	switch {
	case g.SpellCool(sp.ID) > 0:
		return st.keys(st.muted, t(fmt.Sprintf(i18n.T("f %s: noch %d Runden Pause"), SpellName(sp.ID), g.SpellCool(sp.ID))))
	case h.MP < sp.Cost:
		return st.keys(st.danger, t(fmt.Sprintf(i18n.T("f %s: zu wenig Mana (%d)"), SpellName(sp.ID), sp.Cost)))
	case !sp.Targeted():
		return st.keys(st.text, t(fmt.Sprintf(i18n.T("f %s: %s"), SpellName(sp.ID), spellEffect(h, sp))))
	case d > h.SpellRange(sp):
		return st.keys(st.muted, t(fmt.Sprintf(i18n.T("f: zu weit (%d von %d Feldern)"), d, h.SpellRange(sp))))
	case !b.SpellSight(game.Point{X: hu.X, Y: hu.Y}, game.Point{X: u.X, Y: u.Y}):
		return st.keys(st.muted, t(i18n.T("f: keine freie Sicht")))
	}
	pct := dice.Chance(h.SpellHit(sp), b.UnitAC(i, true), dice.Plain)
	am, ok := g.AimSpell(sp, i)
	if sp.Kind == "area" {
		s := fmt.Sprintf(i18n.T("f %s: trifft sicher · %s · Umkreis %d"), SpellName(sp.ID), dmgSpan(am), sp.Radius)
		if t(s) != s { // schmal: Umkreis steht im Zauberbuch
			s = fmt.Sprintf(i18n.T("f %s: sicher · %s"), SpellName(sp.ID), dmgSpan(am))
		}
		return st.keys(st.text, t(s))
	}
	if !ok {
		return st.keys(st.text, t(fmt.Sprintf(i18n.T("f %s: %d %%"), SpellName(sp.ID), pct)))
	}
	return st.keys(st.text, t(fmt.Sprintf(i18n.T("f %s: %d %% · %s"), SpellName(sp.ID), pct, dmgSpan(am))))
}
