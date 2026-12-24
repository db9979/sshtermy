package view

import (
	"fmt"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Gruft (Meilenstein 8): Gewölbe mit Fackelschein, Gegner nur im Licht.

var (
	cWallBg   = hexc("#2a2738")
	cWallFg   = hexc("#3e3a56")
	cFloorBg  = hexc("#17161e")
	cFloorFg  = hexc("#3a3848")
	cBoneFg   = hexc("#8a8478")
	cStairFg  = hexc("#e0c068")
	cAltarFg  = hexc("#f7768e")
	cBossFg   = hexc("#bb9af7")
	cLeadFg   = hexc("#ffb347")
	cShrineFg = hexc("#7dcfff")
)

func cryptCell(t game.CTile) (ch rune, fg, bg rgb, bold bool) {
	switch t {
	case game.CWall:
		if Board() {
			return '▓', cBoneFg, cWallBg, false
		}
		return '▓', cWallFg, cWallBg, false
	case game.CBones:
		return ',', cBoneFg, cFloorBg, false
	case game.CUp:
		return '<', cStairFg, cFloorBg, true
	case game.CDown:
		return '>', cStairFg, cFloorBg, true
	case game.CChest:
		return '□', cStairFg, cFloorBg, true
	case game.CShrine:
		return '†', cShrineFg, cFloorBg, true
	case game.CRiddle:
		return '◈', cLeadFg, cFloorBg, true
	case game.CForge:
		return '▣', forgeFg, cFloorBg, true
	case game.CPlinth:
		return '■', cStairFg, cFloorBg, true
	case game.CAltar:
		return '◎', cAltarFg, cFloorBg, true
	}
	return '·', cFloorFg, cFloorBg, false
}

func cryptRows(g *game.Game, iw, ih int, st sty, o Options) []string {
	if o.Scene != nil {
		rows, gr := sceneCrypt(g, iw, ih, o)
		return withMini(g, rows, iw, gr, st, o)
	}
	base := st.base
	c := g.S.Crypt
	// kleine Gewölbe füllen das Fenster: größer zeichnen, wenn Platz ist
	cw, ch := fitZoom(game.CryptW, game.CryptH, iw, ih)
	vw, vh := max(1, iw/cw), max(1, ih/ch)
	x0, y0 := view0(c.Pos.X, vw, game.CryptW), view0(c.Pos.Y, vh, game.CryptH)
	wg := make([][]mcell, vh)
	for r := range vh {
		wg[r] = make([]mcell, vw)
		for col := range vw {
			x, y := x0+col, y0+r
			if !g.CryptSeen(x, y) {
				wg[r][col] = mcell{' ', base, base, false}
				continue
			}
			gl, fg, bg, bold := cryptCell(g.CryptAt(x, y))
			lit := g.CryptVisible(x, y)
			if g.CryptAt(x, y) == game.CShrine && g.ShrineUsed() {
				fg = cBoneFg
			}
			if g.CryptAt(x, y) == game.CForge && g.ForgeUsed() {
				fg = cBoneFg
			}
			if g.CryptAt(x, y) == game.CRiddle && g.RiddleDone() || g.CryptAt(x, y) == game.CPlinth && g.HoardDone() {
				fg = cBoneFg
			}
			if i := g.MobAt(x, y); i >= 0 && lit {
				m := c.Mobs[i]
				e, _ := content.Get().Enemy(m.Enemy)
				gl, fg, bold = []rune(e.Glyph)[0], dangerColor(g.Danger(g.MobLevel(m), m.Boss)), true
				switch {
				case m.Boss:
					fg = cBossFg
				case m.Lead != "":
					fg = cLeadFg
				}
			}
			if x == c.Pos.X && y == c.Pos.Y {
				gl, fg, bg, bold = '@', heroFg, heroBg, true
			} else if !lit {
				fg, bg = fogTint(fg, base), fogTint(bg, base)
			}
			wg[r][col] = mcell{gl, fg, bg, bold}
		}
	}
	out := make([]string, ih)
	for r, row := range zoomed(wg, cw, ch, iw, ih, base) {
		var w cellWriter
		for _, m := range row {
			w.field(m.ch, m.fg, m.bg, m.bold)
		}
		out[r] = w.String()
	}
	return withMini(g, out, iw, Grid{Plane: "gruft", X0: x0, Y0: y0, CW: cw, CH: ch}, st, o)
}

// nearMob: nächster Gegner im Licht (−1: keiner).
func nearMob(g *game.Game) int {
	c := g.S.Crypt
	best, bd := -1, 1<<30
	for i, m := range c.Mobs {
		if !g.CryptVisible(m.X, m.Y) {
			continue
		}
		if d := game.Dist(c.Pos, game.Point{X: m.X, Y: m.Y}); d < bd {
			best, bd = i, d
		}
	}
	return best
}

func cryptSide(g *game.Game, w, h int, st sty) []string {
	c := g.S.Crypt
	t := func(s string) string { return ansi.Truncate(s, w, "…") }
	pl := g.W.Places[c.Place]
	out := []string{st.gold.Render(t(pl.Name)) + st.muted.Render(t(" · "+KindName(pl.Kind))),
		st.text.Render(t(fmt.Sprintf(i18n.T("Ebene %d von %d"), c.Floor+1, g.CryptDepth(c.Place))))}
	kind := g.VaultHere()
	if s := " · " + VaultName(kind); lipgloss.Width(out[1]+s) <= w {
		out[1] += st.accent.Render(s)
	} else {
		out[0] = st.gold.Render(t(pl.Name)) // der Platz geht vor: „Ruine“ steht auch auf der Karte
		out[1] = st.text.Render(t(fmt.Sprintf(i18n.T("Ebene %d/%d"), c.Floor+1, g.CryptDepth(c.Place)))) + st.accent.Render(t(s))
	}
	switch g.CryptAt(c.Pos.X, c.Pos.Y) {
	case game.CUp:
		if c.Floor == 0 || g.InAbyss() && g.AbyssFloor()%game.AbyssRope == 0 {
			out = append(out, st.gold.Render(t(i18n.T("< hinaus ins Freie"))))
		} else {
			out = append(out, st.gold.Render(t(i18n.T("< eine Ebene zurück"))))
		}
	case game.CDown:
		out = append(out, st.gold.Render(t(i18n.T("> weiter in die Tiefe"))))
	case game.CRiddle:
		if g.RiddleDone() {
			out = append(out, st.muted.Render(t(i18n.T("Diese Pforte ist erledigt."))))
		} else {
			out = append(out, st.keyRows(st.gold, i18n.T("Enter Pforte ansehen"), w)...)
		}
	case game.CPlinth:
		out = append(out, hoardSide(g, w, st)...)
	case game.CForge:
		out = append(out, st.gold.Render(t(spotName(game.AtCrypt, game.StAnvil))))
		if g.ForgeUsed() {
			out = append(out, st.muted.Render(t(i18n.T("Der Amboss ist zersprungen."))))
		} else {
			out = append(out, st.keyRows(st.gold, i18n.T("Enter ein Werk schmieden"), w)...)
			if nearMob(g) < 0 && w >= SpriteCols {
				out = append(out, spriteLines(spotPic(game.AtCrypt, game.StAnvil), st.base)...)
			}
		}
	case game.CShrine:
		if g.ShrineUsed() {
			out = append(out, st.muted.Render(t(i18n.T("Der Schrein schweigt jetzt."))))
		} else {
			out = append(out, st.keyRows(st.gold, i18n.T("Enter Schrein ansehen"), w)...)
		}
	}
	if g.InAbyss() {
		out = append(append(abyssSide(g, w, st), st.accent.Render(t(VaultName(kind)))), out[2:]...)
	}
	if b, ok := g.BossOf(c.Place); ok && !g.InAbyss() {
		switch {
		case g.BossDown(c.Place):
			out = append(out, st.ok.Render(t(fmt.Sprintf(i18n.T("%s ist besiegt"), b.Name.S()))))
		case g.S.World.BossSeen != nil && containsInt(g.S.World.BossSeen, c.Place):
			d := g.Danger(b.Level, true)
			for _, l := range wrap(bossLine(b)+" · "+dangerName(d), w) {
				out = append(out, dangerStyle(d).Render(l))
			}
		default:
			s := i18n.T("Ganz unten wartet ein Wächter.")
			if g.SealPlace(c.Place) {
				s = lordHint(g)
			} else if b.Final {
				s = fmt.Sprintf(i18n.T("Ganz unten wartet: %s."), b.Name.S())
			}
			for _, l := range wrap(s, w) {
				out = append(out, st.muted.Render(l))
			}
		}
	}
	// roomy: n Zeilen mehr, und die Aktionen behalten ihre Namen
	roomy := func(n int) bool {
		rows := len(worldActions(g))
		if w >= 30 { // zweispaltig
			rows = (rows + 1) / 2
		}
		return len(out)+n+rows+2 <= h
	}
	if i := nearMob(g); i >= 0 {
		m := c.Mobs[i]
		e, _ := content.Get().Enemy(m.Enemy)
		out = append(out, "")
		name := e.Name.S()
		if m.Lead != "" {
			name = fmt.Sprintf(i18n.T("%s (Anführer)"), name)
		}
		if m.N > 1 {
			name = fmt.Sprintf("%d× %s", m.N, name)
		}
		style := st.danger
		if m.Lead != "" {
			style = st.gold
		}
		if m.Boss {
			style = st.accent
			if b, ok := g.BossOf(c.Place); ok && b.ID == m.Enemy {
				e = b // Wächter sind stärker als ihresgleichen
			}
		}
		if g.InAbyss() {
			e.Level = g.MobLevel(m)
		}
		info := []string{style.Render(ansi.Truncate(name, max(4, w-SpriteCols-2), "…")),
			st.muted.Render(ansi.Truncate(fmt.Sprintf(i18n.T("Stufe %d"), e.Level), max(4, w-SpriteCols-2), "…")),
			dangerStyle(g.Danger(e.Level, m.Boss)).Render(ansi.Truncate(dangerName(g.Danger(e.Level, m.Boss)), max(4, w-SpriteCols-2), "…"))}
		if sp := enemySprite(g, e.ID, st.base); sp != nil && w >= SpriteCols+2+10 {
			out = append(out, joinH(sp, info, 2)...)
		} else {
			out = append(out, info...)
		}
		if m.Boss {
			if lore := wrap(e.Lore.S(), w); roomy(len(lore) + len(m.Traits())) {
				for _, l := range lore {
					out = append(out, st.text.Render(l))
				}
			}
		}
		out = append(out, traitLines(m.Traits(), w, st)...)
	}
	if g.InAbyss() && nearMob(g) < 0 && w >= SpriteCols {
		out = append(append(out, ""), spriteLines("x/abgrund", st.base)...)
	}
	// ein Satz zum Gewölbe, solange die Aktionen ihre Namen behalten
	if note := wrap(vaultNote(kind), w); roomy(len(note) + 1) {
		out = append(out, "")
		for _, l := range note {
			out = append(out, st.muted.Render(l))
		}
	}
	return st.withActions(g, out, w, h)
}

// lordHint: was der Herr dieser Gruft für die Geschichte hütet.
func lordHint(g *game.Game) string {
	switch g.Tale() {
	case game.TaleWinter:
		return i18n.T("Ganz unten wartet ein Herr mit einem Glutkern.")
	case game.TaleCrime:
		return i18n.T("Ganz unten wartet ein Herr, und bei ihm liegt eine Spur.")
	case game.TaleWar:
		return i18n.T("Ganz unten wartet ein Herr, der seine Leute an den Kriegstreiber vermietet.")
	case game.TaleOwn:
		return i18n.T("Ganz unten wartet der Herr dieser Gruft.")
	case game.TaleBlood:
		return i18n.T("Ganz unten wartet ein Herr, und er hütet eine Erinnerung.")
	}
	return i18n.T("Ganz unten wartet ein Herr mit Siegel.")
}

// bossLine: „Herr: …, Stufe n“ bzw. Wächter.
func bossLine(b content.Enemy) string {
	if !b.Boss {
		return fmt.Sprintf(i18n.T("Wächter: %s, Stufe %d"), b.Name.S(), b.Level)
	}
	return fmt.Sprintf(i18n.T("Herr: %s, Stufe %d"), b.Name.S(), b.Level)
}

func containsInt(xs []int, v int) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

// cryptView: Gruft mit Seitenspalte und Protokoll (wie die Gegend).
func cryptView(g *game.Game, w, h int, st sty, o Options) []string {
	side := 0
	if w >= 96 {
		side = min(36, w/4)
	}
	logH := 0
	switch {
	case h >= 30:
		logH = 5
	case h >= 18:
		logH = 3
	}
	if side > 0 && actsLow(w, h) {
		st.low, logH = true, 7
	}
	mapH := h
	if logH > 0 {
		mapH = h - logH - 2
	}
	mapW := w - side
	if side > 0 {
		mapW--
	}
	iw, ih := max(1, mapW-2), max(1, mapH-2)
	c, place := g.S.Crypt, i18n.T("Gruft")
	title := fmt.Sprintf(i18n.T("Gruft · %s · Ebene %d/%d"), g.W.Places[c.Place].Name, c.Floor+1, g.CryptDepth(c.Place))
	if g.Deep() {
		title = fmt.Sprintf(i18n.T("Schacht · Ebene %d von %d"), c.Floor+1, game.ShaftDepth)
	}
	if g.InAbyss() {
		place = i18n.T("Abgrund")
		title = fmt.Sprintf(i18n.T("Abgrund unter %s · Ebene %d"), g.W.Places[c.Place].Name, g.AbyssFloor()+1)
	}
	box := tightFrame(cryptRows(g, iw, ih, st, o), iw, title, st, o)
	if side > 0 {
		hl := heroLines(g, side-4, st)
		if heroH := min(14, (mapH-4)/2); heroH > 0 {
			hl = steady(hl, nil, heroH)
		}
		col := frame(hl, side-4, i18n.T("Held · c"), st, o)
		hereH := max(1, mapH-2-len(col))
		col = append(col, frame(steady(cryptSide(g, side-4, hereH, st), nil, hereH), side-4, place, st, o)...)
		box = joinH(box, col, 1)
	}
	if logH > 0 {
		box = append(box, logRow(g, w, logH, st, o)...)
	}
	return box
}

// cryptEntry: Protokolltexte zu Grüften und Bossen.
func cryptEntry(e game.Entry) string {
	switch e.Kind {
	case game.EvCryptIn:
		return fmt.Sprintf(i18n.T("Du betrittst die Gewölbe von %s (%s Ebenen). Die Fackel reicht nicht weit."), e.Arg, e.Arg2)
	case game.EvCryptOut:
		return fmt.Sprintf(i18n.T("Du verlässt %s und atmest frische Luft."), e.Arg)
	case game.EvCryptNo:
		return i18n.T("Hier gibt es keinen Weg hinab. Gewölbe haben nur Ruinen und Türme.")
	case game.EvCryptFloor:
		return fmt.Sprintf(i18n.T("Ebene %s von %s."), e.Arg, e.Arg2)
	case game.EvCryptWoke:
		return i18n.T("Irgendwo in der Tiefe scharrt etwas. Es kommt näher.")
	case game.EvCryptStairs:
		return i18n.T("Hier ist keine Treppe.")
	case game.EvCryptChest:
		return fmt.Sprintf(i18n.T("Eine alte Truhe: %s Salz und mehr."), e.Arg)
	case game.EvBossSeen:
		return fmt.Sprintf(i18n.T("Dort wartet %s."), EnemyName(e.Arg))
	case game.EvBossFight:
		return fmt.Sprintf(i18n.T("%s erhebt sich!"), EnemyName(e.Arg))
	case game.EvBossDown:
		return fmt.Sprintf(i18n.T("%s ist gefallen. %s gehört wieder den Lebenden."), EnemyName(e.Arg), e.Arg2)
	case game.EvGuardDown:
		return fmt.Sprintf(i18n.T("Der Wächter von %s ist gefallen: %s. Er hütete nichts, was der Geschichte hilft."), e.Arg2, EnemyName(e.Arg))
	case game.EvSummon:
		return fmt.Sprintf(i18n.T("%s ruft Hilfe herbei (%s)."), EnemyName(e.Arg), e.Arg2)
	case game.EvVictoryRun:
		return fmt.Sprintf(i18n.T("%s hat %s besiegt. Sieg!"), e.Arg, EnemyName(e.Arg2))
	}
	return ""
}
