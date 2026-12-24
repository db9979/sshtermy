package view

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Kampfbildschirm: Initiative-Leiste, Feld mit zwei Zeichen je Feld,
// Seitenleiste mit Held, Ziel (Chance in Prozent) und Ansagen, Protokoll.

type tlook struct {
	bg, fg rgb
	ch     rune
}

var terrainLooks = [game.NumTerrain]tlook{
	game.TFloor: {hexc("#5e5444"), hexc("#6e6450"), ' '},
	game.TGrass: {hexc("#41662f"), hexc("#6f9a4c"), '"'},
	game.TTree:  {hexc("#24482a"), hexc("#7fbf6a"), '♣'},
	game.TRock:  {hexc("#55565e"), hexc("#a4a6b2"), '▲'},
	game.TWater: {hexc("#24507e"), hexc("#6fa3dc"), '~'},
	game.TMud:   {hexc("#4e3f2b"), hexc("#7a6446"), '≈'},
	game.TFire:  {hexc("#b5461a"), hexc("#ffd060"), '^'},
	game.TIce:   {hexc("#9cc0dc"), hexc("#e8f4ff"), '·'},
	game.TSand:  {hexc("#a08e5e"), hexc("#c8b47a"), '·'},
	game.TAsh:   {hexc("#3e3a38"), hexc("#6a6460"), '·'},
	game.TOil:   {hexc("#1f1a2e"), hexc("#7d6fb0"), '≈'},
	game.TKeg:   {hexc("#6e4a26"), hexc("#f0c070"), '◉'},
	game.TSpore: {hexc("#3d5a34"), hexc("#e07ad0"), '♠'},
}

var (
	enemyBg   = hexc("#2a1416")
	enemyFg   = hexc("#ff9a8a")
	targetBg  = hexc("#f0a050")
	dangerBg  = hexc("#8a1f28")
	dangerFg  = hexc("#ffd0d0")
	veilTint  = hexc("#ffffff")
	frozenBg  = hexc("#cfe6ff")
	shotFg    = hexc("#ffe8a0")
	heroPlate = hexc("#e0c068")
	hpHero    = hexc("#3f9a3a")
	hpEnemy   = hexc("#d8303e")
	hpEmpty   = hexc("#17171d")
)

// TerrainName: Gelände im Kampf mit Namen.
func TerrainName(t game.Terrain) string {
	return [...]string{
		i18n.T("Boden"), i18n.T("Gras"), i18n.T("Baum (Deckung)"), i18n.T("Fels"), i18n.T("Wasser (leitet Blitze)"),
		i18n.T("Schlamm (−2 Rüstung)"), i18n.T("Feuer"), i18n.T("Eis (−2 Rüstung)"), i18n.T("Sand"), i18n.T("Asche"),
		i18n.T("Öl (rutschig, brennt)"), i18n.T("Ölfass: anstoßen, zünden"), i18n.T("Giftpilze"),
	}[min(int(t), int(game.NumTerrain)-1)]
}

// EnemyName: Gegner mit Namen.
func EnemyName(id string) string {
	if e, ok := content.Get().Enemy(id); ok {
		return e.Name.S()
	}
	return id
}

func unitLabel(u game.Unit) string {
	e, _ := content.Get().Enemy(u.Enemy)
	return e.Glyph + strconv.Itoa(u.N)
}

// battle: ganzer Kampfbildschirm unter der Statuszeile.
func battle(g *game.Game, w, h int, st sty, o Options) []string {
	b := g.S.Battle
	out := []string{initiative(g, w, st)}
	z := arenaScale(w, h, o)
	arena := tightFrame(arenaRows(g, o, z), game.ArenaW*2*z, fmt.Sprintf(i18n.T("Kampf · Runde %d"), b.Round), st, o)
	side := w - (game.ArenaW*2*z + 2) - 1
	if side >= 24 {
		// feste Höhe: das Protokoll darunter springt nicht, wenn das Ziel
		// wechselt oder ein Gegner ausholt
		n := max(game.ArenaH*z, min(16, h-1-2-5))
		body, foot := battleSide(g, side-4, n, st)
		col := frame(steady(body, foot, n), side-4, i18n.T("Ziel und Lage"), st, o)
		arena = joinH(steady(arena, nil, n+2), col, 1)
	}
	out = append(out, arena...)
	// Schnellleiste, solange darunter noch drei Zeilen Protokoll bleiben
	rest := h - len(out) - 2
	if rest-5 >= quickRows {
		if bar := quickBar(g, w-4, min(rest-5, 2*quickRows), st, o); bar != nil {
			out = append(out, frame(bar, w-4, i18n.T("Bereit"), st, o)...)
			rest -= len(bar) + 2
		}
	} else if rest >= quickRows && w >= 110 { // flach: neben dem Protokoll
		if bar := quickBar(g, w*3/5-4, rest, st, o); bar != nil {
			bw := width(bar)
			left := frame(steady(bar, nil, rest), bw, i18n.T("Bereit"), st, o)
			return append(out, joinH(left, frame(logLines(g, w-bw-9, rest, st), w-bw-9, i18n.T("Protokoll"), st, o), 1)...)
		}
	}
	if rest >= 1 {
		out = append(out, frame(logLines(g, w-4, rest, st), w-4, i18n.T("Protokoll"), st, o)...)
	}
	return out
}

// arenaScale: so groß wie möglich (je Feld 2z×z Zeichen). Daneben bleibt
// Platz für die Lage, darunter für ein paar Zeilen Protokoll.
func arenaScale(w, h int, o Options) int {
	top := 4
	if o.Scene != nil {
		top = 8
	}
	for z := top; z > 1; z-- {
		if w-(game.ArenaW*2*z+2)-1 >= 36 && h-1-2-5 >= game.ArenaH*z {
			return z
		}
	}
	return 1
}

// initiative: Reihenfolge, wer dran ist, steht vorn.
func initiative(g *game.Game, w int, st sty) string {
	b := g.S.Battle
	var parts []string
	for k, i := range b.Order {
		u := b.Units[i]
		if !u.Alive() {
			continue
		}
		name := "@ " + g.S.Hero.Name
		if u.Enemy != "" {
			name = unitLabel(u) + " " + UnitName(g, u)
		}
		s := st.text
		switch {
		case k == b.Cur:
			s = st.gold
			name = "» " + name
		case u.Enemy != "":
			s = st.danger
		}
		parts = append(parts, s.Render(name))
	}
	return ansi.Truncate(st.muted.Render(" "+i18n.T("Reihenfolge "))+strings.Join(parts, st.muted.Render(" · ")), w, "…")
}

// arenaRows: das Kampffeld, je Feld zwei Zeichen.
func arenaRows(g *game.Game, o Options, z int) []string {
	if o.Scene != nil {
		return sceneArena(o, z)
	}
	b := g.S.Battle
	hero := game.Point{X: b.Units[0].X, Y: b.Units[0].Y}
	reach := g.RangedReach()
	var tgt game.Point
	var line []game.Point
	if b.Target > 0 && b.Target < len(b.Units) && b.Units[b.Target].Alive() {
		tgt = game.Point{X: b.Units[b.Target].X, Y: b.Units[b.Target].Y}
		line = game.Line(hero, tgt)
	}
	lineFg := shotFg
	if line != nil && (game.Dist(hero, tgt) > reach || !g.HeroSight(hero, tgt)) {
		lineFg = hpEnemy // zu weit oder verdeckt: Schusslinie in Rot
	}
	var danger []game.Point
	for _, u := range b.Units[1:] {
		if u.Alive() && u.Wind {
			danger = append(danger, u.Area...)
		}
	}
	grid := make([][]mcell, game.ArenaH)
	flash := map[int]string{} // Figur → Art des Treffers (Aufblitzen)
	if o.Flash {
		for _, f := range b.Fx {
			flash[f.Unit] = f.Kind
		}
	}
	for y := range game.ArenaH {
		grid[y] = make([]mcell, 0, game.ArenaW*2)
		for x := range game.ArenaW {
			p := game.Point{X: x, Y: y}
			t := b.At(x, y)
			l := terrainLooks[t]
			bg, fg := l.bg, l.fg
			a, c := l.ch, ' '
			if (x+y)%2 == 1 && t != game.TTree && t != game.TRock && t != game.TFire {
				a, c = ' ', l.ch
			}
			// Reichweite als Schleier
			if game.Dist(hero, p) <= reach && g.HeroSight(hero, p) {
				bg = bg.mix(veilTint, 0.10)
			}
			bold := false
			if slices.Contains(line, p) && p != tgt {
				a, c, fg, bold = '•', ' ', lineFg, true
			}
			if slices.Contains(danger, p) {
				bg, fg, a, c, bold = dangerBg, dangerFg, '!', '!', true
			}
			if b.PalAt(x, y) && g.S.Hero.Pal != nil {
				r := []rune(g.S.Hero.Pal.Name)
				bg, fg, a, c, bold = palPlate, heroFg, r[0], r[min(1, len(r)-1)], true
			}
			if i := b.UnitAt(x, y); i >= 0 {
				u := b.Units[i]
				if i == 0 {
					bg, fg, a, c, bold = heroPlate, heroFg, '@', ' ', true
				} else {
					lab := []rune(unitLabel(u))
					a, c, fg, bold = lab[0], lab[len(lab)-1], enemyFg, true
					switch {
					case i == b.Target:
						bg, fg = targetBg, heroFg
					case u.Frozen > 0 || u.Cond[game.CondStun] > 0:
						bg, fg = frozenBg, heroFg
					default:
						bg = enemyBg
					}
				}
			}
			if i := b.UnitAt(x, y); i >= 0 {
				switch flash[i] {
				case game.FxHit, game.FxHurt:
					bg, fg = flashBg, heroFg
				case game.FxMiss:
					bg = bg.mix(rgb{255, 255, 255}, 0.25)
				}
			}
			grid[y] = append(grid[y], mcell{a, fg, bg, bold}, mcell{c, fg, bg, bold})
		}
	}
	if z > 1 {
		grid = arenaZoom(grid, z)
		for y := range game.ArenaH {
			for x := range game.ArenaW {
				if b.At(x, y) == game.TKeg {
					drawKeg(grid, x, y, z)
				}
			}
		}
		for i := range b.Units {
			drawUnit(grid, g, i, z)
		}
	}
	fxNumbers(grid, b, z)
	rows := make([]string, len(grid))
	for y, row := range grid {
		var cw cellWriter
		for _, m := range row {
			cw.field(m.ch, m.fg, m.bg, m.bold)
		}
		rows[y] = cw.String()
	}
	return o.cells(rows, Grid{Plane: "kampf", CW: 2 * z, CH: z})
}

// arenaZoom: jedes Feld (zwei Zeichen) auf 2z×z Zeichen. Gelände wiederholt
// sein Muster versetzt, Figuren und Marken stehen einmal in der Mitte.
func arenaZoom(grid [][]mcell, z int) [][]mcell {
	out := make([][]mcell, 0, len(grid)*z)
	for _, row := range grid {
		for dy := range z {
			line := make([]mcell, 0, len(row)*z)
			for x := 0; x+1 < len(row); x += 2 {
				a, c := row[x], row[x+1]
				for dx := range 2 * z {
					m := a
					if (dx+dy)%2 == 1 {
						m = c
					}
					if a.bold {
						m = mcell{' ', a.fg, a.bg, false}
						switch {
						case dy == (z-1)/2 && dx == z-1:
							m = a
						case dy == (z-1)/2 && dx == z:
							m = c
						}
					}
					line = append(line, m)
				}
			}
			out = append(out, line)
		}
	}
	return out
}

// drawKeg: Fass aus Halbblöcken, 2z×2z Punkte auf Boden.
func drawKeg(grid [][]mcell, x, y, z int) {
	n := 2 * z
	floor := terrainLooks[game.TFloor].bg
	wood, light, band := hexc("#8a5a2c"), hexc("#b07c40"), hexc("#3a3a44")
	at := func(px, py int) rgb {
		in := px > 0 && px < n-1
		if py == 0 || py == n-1 {
			in = px > n/4 && px < n-1-n/4 || z == 2 && px > 0 && px < n-1
		}
		switch {
		case !in:
			return floor
		case py == n/4 || py == n-1-n/4:
			return band
		case px <= n/3:
			return light
		}
		return wood
	}
	for r := range z {
		for c := range n {
			grid[y*z+r][x*2*z+c] = mcell{'▀', at(c, 2*r), at(c, 2*r+1), false}
		}
	}
}

// drawUnit: Lebensbalken am unteren Rand des Feldes, ganz groß dazu das
// Pixelbild. So sieht man Freund, Feind und Zustand auf dem Feld selbst.
func drawUnit(grid [][]mcell, g *game.Game, i, z int) {
	b := g.S.Battle
	u := b.Units[i]
	if !u.Alive() {
		return
	}
	hp, top := u.HP, game.EnemyOf(u).HP
	id, full := u.Enemy, hpEnemy
	if i == 0 {
		hp, top = g.S.Hero.HP, g.S.Hero.MaxHP()
		id, full = "k/"+g.S.Hero.Class, hpHero
	}
	x0, y0, w := u.X*2*z, u.Y*z, 2*z
	if z >= 4 {
		if px := smallSprite(id); px != nil {
			for r := range content.SpriteH / 4 {
				for c := range w {
					m := &grid[y0+r][x0+c]
					bg := m.bg
					*m = mcell{' ', bg, bg, false}
					t, u := px[r*2][c], px[r*2+1][c]
					switch {
					case t.ok && u.ok:
						*m = mcell{'▀', t.c, u.c, false}
					case t.ok:
						*m = mcell{'▀', t.c, bg, false}
					case u.ok:
						*m = mcell{'▄', u.c, bg, false}
					}
				}
			}
			if i > 0 { // Nummer für „Ziel r1“ oben rechts
				for k, l := range []rune(unitLabel(u)) {
					m := &grid[y0][x0+w-2+min(k, 1)]
					*m = mcell{l, heroFg, targetBg, true}
					if i != b.Target {
						m.fg, m.bg = enemyFg, enemyBg
					}
				}
			}
		}
	}
	n := 0
	if top > 0 {
		n = min(w, (hp*w+top-1)/top)
	}
	for c := range w {
		m := &grid[y0+z-1][x0+c]
		fg := hpEmpty
		if c < n {
			fg = full
		}
		*m = mcell{'▄', fg, m.bg, false}
	}
}

type spx struct {
	c  rgb
	ok bool
}

// smallSprite: Pixelbild auf halbe Größe (8×6 Punkte). Von je vier Punkten
// zählt der häufigste, bei Gleichstand der erste.
func smallSprite(id string) [][]spx {
	sp, ok := content.Get().Sprite(id)
	if !ok || len(sp.Px) < content.SpriteH {
		return nil
	}
	out := make([][]spx, content.SpriteH/2)
	for y := range out {
		out[y] = make([]spx, content.SpriteW/2)
		for x := range out[y] {
			var n [4]int
			var ch [4]byte
			best := -1
			for k := range 4 {
				if row := sp.Px[y*2+k/2]; x*2+k%2 < len(row) {
					ch[k] = row[x*2+k%2]
				}
				if _, solid := sp.Pal[string(ch[k])]; !solid {
					continue
				}
				for j := range k + 1 {
					if ch[j] == ch[k] {
						n[j]++
						if best < 0 || n[j] > n[best] {
							best = j
						}
						break
					}
				}
			}
			if best >= 0 {
				out[y][x] = spx{hexc(sp.Pal[string(ch[best])]), true}
			}
		}
	}
	return out
}

// fxNumbers: Schadenszahlen über den Getroffenen schweben lassen (eine
// Zeile darüber, ganz oben darunter); Fehlschläge als „·“.
func fxNumbers(grid [][]mcell, b *game.Battle, z int) {
	sum := map[int]int{}
	kind := map[int]string{}
	var order []int
	for _, f := range b.Fx {
		if _, ok := kind[f.Unit]; !ok {
			order = append(order, f.Unit)
		}
		if f.Kind == game.FxHeal && kind[f.Unit] != "" && kind[f.Unit] != game.FxHeal {
			continue // der Treffer geht vor
		}
		if f.Kind != game.FxHeal && kind[f.Unit] == game.FxHeal {
			sum[f.Unit], kind[f.Unit] = 0, ""
		}
		sum[f.Unit] += f.Dmg
		if f.Kind != game.FxMiss || kind[f.Unit] == "" {
			kind[f.Unit] = f.Kind
		}
	}
	for _, i := range order {
		if i < 0 || i >= len(b.Units) {
			continue
		}
		u := b.Units[i]
		text, fg := "−"+strconv.Itoa(sum[i]), dmgFg
		switch {
		case kind[i] == game.FxMiss:
			text, fg = i18n.T("daneben"), missFg
		case kind[i] == game.FxHeal:
			text, fg = "+"+strconv.Itoa(sum[i]), healFg
		case i == 0:
			fg = hurtFg
		}
		y := u.Y*z - 1
		if y < 0 {
			y = u.Y*z + z
		}
		if y >= len(grid) {
			continue
		}
		rs := []rune(text)
		x := min(max(0, u.X*2*z+z-len(rs)/2), len(grid[y])-len(rs))
		for k, r := range rs {
			if x+k >= 0 && x+k < len(grid[y]) {
				grid[y][x+k] = mcell{r, fg, grid[y][x+k].bg.scale(0.55), true}
			}
		}
	}
}

// battleSide: Held, Ziel mit Chance, Ansagen, Gelände, Tasten (n Zeilen).
func battleSide(g *game.Game, w, n int, st sty) (body, foot []string) {
	b := g.S.Battle
	h := &g.S.Hero
	t := func(s string) string { return ansi.Truncate(s, w, "…") }
	out := []string{st.gold.Render(t(h.Name))}
	if b.Ambush && b.Round <= 2 {
		// Hinterhalt: nicht zu übersehen, solange es zählt
		warn := i18n.T("! Hinterhalt: sie stehen schon nah")
		if lipgloss.Width(warn)+2 > w {
			warn = i18n.T("! Hinterhalt")
		}
		banner := lipgloss.NewStyle().Background(lipgloss.Color(flashBg.hex())).Foreground(lipgloss.Color("#ffffff")).Bold(true)
		out = append([]string{banner.Render(t(" " + warn + " "))}, out...)
	}
	out = append(out, bar(i18n.T("LP "), h.HP, h.MaxHP(), w, st.ok, st))
	if h.MaxMP() > 0 {
		out = append(out, bar(i18n.T("MA "), h.MP, h.MaxMP(), w, st.accent, st))
	}
	hu := b.Units[0]
	out = append(out, st.muted.Render(t(fmt.Sprintf(i18n.T("Rüstung %d · steht auf %s"), g.HeroAC(false), TerrainName(b.At(hu.X, hu.Y))))))
	if wh := game.WeatherHit(b.Weather); wh > 0 && !g.InCrypt() {
		out = append(out, st.muted.Render(t(fmt.Sprintf(i18n.T("%s: Fernkampf −%d"), WeatherName(b.Weather), wh))))
	} else if b.Weather == game.WRain && !g.InCrypt() {
		out = append(out, st.muted.Render(t(i18n.T("Regen: Gras brennt nicht"))))
	}
	out = append(out, palLines(g, w, st)...)
	top := len(out)
	out = append(out, "")
	if i := b.Target; i > 0 && i < len(b.Units) && b.Units[i].Alive() {
		from := len(out)
		tw := w
		sprite := enemySprite(g, b.Units[i].Enemy, st.base)
		// viel Platz: großes Bild über den Werten
		if big := bigEnemy(g, b.Units[i].Enemy, st.base, w, n-len(out)-22); len(big) > SpriteRows {
			out = append(out, centeredIn(big, w)...)
			from, sprite = len(out), nil
		} else if roomy := w >= SpriteCols+2+32; sprite != nil && w >= SpriteCols+2+22 && (roomy || n < game.ArenaH*3) {
			tw = w - SpriteCols - 2 // Bild links, Werte rechts daneben
			t = func(s string) string { return ansi.Truncate(s, tw, "…") }
		} else if n >= game.ArenaH*3 && sprite != nil {
			for _, l := range sprite { // schmal, aber hoch: Bild darüber
				if strings.TrimSpace(ansi.Strip(l)) != "" {
					out = append(out, l)
				}
			}
			from, sprite = len(out), nil
		} else {
			sprite = nil
		}
		u := b.Units[i]
		e := game.EnemyOf(u)
		dg := g.Danger(e.Level, e.Boss)
		for k, l := range wrap(fmt.Sprintf(i18n.T("Ziel %s · %s · Stufe %d"), unitLabel(u), UnitName(g, u), e.Level)+" · "+dangerName(dg), max(4, tw-2)) {
			if k > 0 {
				l = "  " + l
			}
			out = append(out, dangerStyle(dg).Render(t(l)))
		}
		pct, ranged := g.Chance(i)
		cl := h.Class
		c, _ := content.Get().Class(cl)
		d := game.Dist(game.Point{X: hu.X, Y: hu.Y}, game.Point{X: u.X, Y: u.Y})
		sp, caster := h.ActiveSpell()
		// Trefferschau: das helle Stück im Balken nimmt der nächste Treffer
		am, aimed := g.AimNow(i)
		aimed = aimed && canHit(g, i, d)
		loss := 0
		if aimed {
			loss = max(1, int(am.Avg+0.5))
		}
		out = append(out, barLoss(i18n.T("LP "), u.HP, loss, e.HP, tw, st.danger, st))
		switch {
		case !ranged:
			out = append(out, st.text.Render(t(fmt.Sprintf(i18n.T("Nahkampf: %d %% · %s"), am.Hit, dmgSpan(am)))))
		case caster:
			out = append(out, activeLine(g, sp, d, i, t, st))
		case d > g.RangedReach():
			out = append(out, st.muted.Render(t(fmt.Sprintf(i18n.T("f: zu weit (%d von %d Feldern)"), d, g.RangedReach()))))
		case !g.HeroSight(game.Point{X: hu.X, Y: hu.Y}, game.Point{X: u.X, Y: u.Y}):
			out = append(out, st.muted.Render(t(i18n.T("f: keine freie Sicht"))))
		default:
			out = append(out, st.keys(st.text, t(fmt.Sprintf(i18n.T("f %s: %d %% · %s%s"), rangedName(c.Attack.Ranged), pct, dmgSpan(am), costText(c.Attack.Ranged)))))
		}
		if aimed {
			out = append(out, aimLine(am, t, st))
		}
		if u.Frozen > 0 {
			out = append(out, st.accent.Render(t(i18n.T("festgefroren"))))
		}
		if c := condText(u); c != "" {
			for _, l := range wrap(c, tw) {
				out = append(out, st.accent.Render(l))
			}
		}
		if b.Guarded(i) {
			out = append(out, st.accent.Render(t(i18n.T("gedeckt: Rüstung +2"))))
		}
		out = append(out, traitLines(u.Traits, tw, st)...)
		out = append(out, phaseLines(u, tw, st)...)
		if n >= 26 {
			out = append(out, roleLines(e, tw, st)...)
		}
		var notes []string
		if len(e.Resist) > 0 {
			notes = append(notes, i18n.T("widersteht ")+elements(e.Resist))
		}
		if len(e.Vuln) > 0 {
			notes = append(notes, i18n.T("anfällig für ")+elements(e.Vuln))
		}
		for _, n := range notes {
			out = append(out, st.muted.Render(t(n)))
		}
		foe, _ := g.AimFoe(i)
		out = append(out, st.muted.Render(t(fmt.Sprintf(i18n.T("Gegen dich: %d %% · %s"), foe.Hit, dmgSpan(foe)))))
		up := game.Point{X: u.X, Y: u.Y}
		hp := game.Point{X: hu.X, Y: hu.Y}
		switch near := d <= 1 || d <= e.Range && b.Sight(up, hp); {
		case u.Wind || u.Frozen > 0 || u.Cond[game.CondStun] > 0:
		case near && foe.Kill > 0:
			out = append(out, st.danger.Render(t(fmt.Sprintf(i18n.T("kann dich töten! (%d %%)"), foe.Kill))))
		case near:
			out = append(out, st.danger.Render(t(i18n.T("kann dich jetzt treffen"))))
		default:
			out = append(out, st.muted.Render(t(i18n.T("kommt noch nicht an dich heran"))))
		}
		if sprite != nil {
			out = append(out[:from:from], joinH(sprite, out[from:], 2)...)
		}
		t = func(s string) string { return ansi.Truncate(s, w, "…") }
	}
	var warn []string
	for _, u := range b.Units[1:] {
		if u.Alive() && u.Wind {
			e, _ := content.Get().Enemy(u.Enemy)
			warn = append(warn, "", st.danger.Render(t(fmt.Sprintf(i18n.T("! %s holt aus: %s"), unitLabel(u), e.Telegraph.Name.S()))),
				st.text.Render(t(i18n.T("Gegenmittel: die Felder !! verlassen"))))
		}
	}
	if ShieldUp(g) {
		out = append(out, "", st.accent.Render(t(fmt.Sprintf(i18n.T("Schutz: Rüstung +%d, noch %d Runden"), b.Shield, b.ShieldT))))
	}
	if c := condText(hu); c != "" {
		for i, l := range wrap(i18n.T("Auf dir: ")+c, w) {
			if i == 0 && !ShieldUp(g) {
				out = append(out, "")
			}
			out = append(out, st.gold.Render(l))
		}
	}
	keys := i18n.T("f Fernangriff · Tab Ziel · . warten")
	if sp, ok := h.ActiveSpell(); ok {
		keys = fmt.Sprintf(i18n.T("f %s · w wechseln · z Buch · Tab Ziel"), SpellName(sp.ID))
	} else if len(h.Spells) > 0 {
		keys = i18n.T("f Fernangriff · z Kniffe · Tab Ziel · . warten")
	}
	foot = []string{""}
	kr := st.keyRows(st.muted, keys, w)
	if len(kr) == 1 { // schmal: hjkl steht ohnehin in der Fußleiste
		foot = append(foot, st.keyRows(st.muted, i18n.T("hjkl gehen · auf Gegner: angreifen"), w)...)
	}
	foot = append(foot, kr...)
	if p := g.PersuadeChance(); p > 0 {
		talk := fmt.Sprintf(i18n.T("a ansprechen: %d %%"), p)
		switch k, n := g.PersuadeGift(); k {
		case "fleisch":
			talk += i18n.T(" (kostet Fleisch)")
		case "salz":
			talk += fmt.Sprintf(i18n.T(" (kostet %d Salz)"), n)
		}
		if rows := st.keyRows(st.muted, talk, w); len(out)+len(warn)+len(foot)+1+len(rows) <= n {
			foot = append(foot, rows...)
		}
	}
	for _, l := range fleeLines(g, w) {
		foot = append(foot, st.press(st.muted.Render(t(l)), game.KeyFlee))
	}
	if len(out)+len(warn)+len(foot) <= n {
		out = append(out, warn...)
	} else { // eng: die Warnung geht vor
		out = append(append(out[:top:top], warn...), out[top:]...)
	}
	// Gelände auf diesem Feld erklären, wenn dafür Platz ist
	if lg := terrainLegend(b, w, st); len(out)+len(lg)+1+len(foot) <= n {
		out = append(append(out, ""), lg...)
	}
	return out, foot
}

// dmgSpan: Schaden eines Treffers, „5–12“.
func dmgSpan(a game.Aim) string {
	if a.Min == a.Max {
		return fmt.Sprint(a.Min)
	}
	return fmt.Sprintf("%d–%d", a.Min, a.Max)
}

// aimLine: tötet der nächste Angriff, oder wie viele braucht es noch?
func aimLine(a game.Aim, t func(string) string, st sty) string {
	switch {
	case a.Kill >= 100:
		return st.gold.Render(t(i18n.T("tötet sicher")))
	case a.Kill >= 10 || a.Turns <= 1:
		return st.gold.Render(t(fmt.Sprintf(i18n.T("tötet zu %d %%"), a.Kill)))
	}
	return st.muted.Render(t(fmt.Sprintf(i18n.T("noch etwa %d Angriffe"), a.Turns)))
}

// canHit: der Angriff der nächsten Taste erreicht das Ziel (Reichweite,
// Sicht, Kosten, Pause).
func canHit(g *game.Game, i, d int) bool {
	if d <= 1 {
		return true
	}
	b, h := g.S.Battle, &g.S.Hero
	a, z := game.Point{X: b.Units[0].X, Y: b.Units[0].Y}, game.Point{X: b.Units[i].X, Y: b.Units[i].Y}
	if sp, ok := h.ActiveSpell(); ok {
		return g.SpellCool(sp.ID) == 0 && h.MP >= sp.Cost && d <= h.SpellRange(sp) && b.SpellSight(a, z)
	}
	return d <= g.RangedReach() && g.HeroSight(a, z)
}

// terrainLegend: Zeichen und Wirkung des Geländes, das hier vorkommt.
func terrainLegend(b *game.Battle, w int, st sty) []string {
	var seen [game.NumTerrain]bool
	for y := range game.ArenaH {
		for x := range game.ArenaW {
			seen[b.At(x, y)] = true
		}
	}
	out := []string{st.accent.Render(i18n.T("Gelände"))}
	for t, ok := range seen {
		if !ok || t == int(game.TFloor) {
			continue
		}
		l := terrainLooks[t]
		var cw cellWriter
		cw.put(l.ch, l.fg, l.bg, true)
		cw.put(' ', l.fg, l.bg, true)
		out = append(out, cw.String()+" "+st.muted.Render(ansi.Truncate(TerrainName(game.Terrain(t)), max(1, w-3), "…")))
	}
	return out
}

func rangedName(r content.Ranged) string {
	switch r.Kind {
	case "bow":
		return i18n.T("Bogen")
	case "spell":
		return i18n.T("Zauber")
	}
	return i18n.T("Wurf")
}

func costText(r content.Ranged) string {
	if r.Cost > 0 {
		return fmt.Sprintf(i18n.T(" · %d MA"), r.Cost)
	}
	return ""
}

func elementName(e string) string {
	switch e {
	case "fire":
		return i18n.T("Feuer")
	case "cold":
		return i18n.T("Kälte")
	case "lightning":
		return i18n.T("Blitz")
	case "radiant":
		return i18n.T("Licht")
	case "sonic":
		return i18n.T("Schall")
	}
	return e
}

func elements(es []string) string {
	var n []string
	for _, e := range es {
		n = append(n, elementName(e))
	}
	return strings.Join(n, ", ")
}

// rollText: „Wurf/RK“ aus dem Protokoll.
func rollText(s string) string {
	r, ac, ok := strings.Cut(s, "/")
	if !ok {
		return s
	}
	return fmt.Sprintf(i18n.T("%s gegen Rüstung %s"), r, ac)
}

// battleEntry: Protokollzeilen des Kampfes ("" = keine Kampfzeile).
func battleEntry(e game.Entry) string {
	switch e.Kind {
	case game.EvEncounter:
		if e.Arg2 != "1" {
			return fmt.Sprintf(i18n.T("Begegnung: %s× %s!"), e.Arg2, EnemyName(e.Arg))
		}
		return fmt.Sprintf(i18n.T("Begegnung: %s!"), EnemyName(e.Arg))
	case game.EvGrit:
		return i18n.T("Mit letzter Kraft bleibst du stehen: 1 Lebenspunkt.")
	case game.EvAmbush:
		return i18n.T("Hinterhalt! Sie stehen schon dicht vor dir.")
	case game.EvHit:
		dmg, roll, _ := strings.Cut(e.Arg2, "|")
		return fmt.Sprintf(i18n.T("Treffer gegen %s: %s Schaden (%s)."), EnemyName(e.Arg), dmg, rollText(roll))
	case game.EvMiss:
		if e.Arg == "" {
			who, roll, _ := strings.Cut(e.Arg2, "|")
			return fmt.Sprintf(i18n.T("%s verfehlt dich (%s)."), EnemyName(who), rollText(roll))
		}
		return fmt.Sprintf(i18n.T("Daneben gegen %s (%s)."), EnemyName(e.Arg), rollText(e.Arg2))
	case game.EvHurt:
		return fmt.Sprintf(i18n.T("%s trifft dich: %s Schaden."), EnemyName(e.Arg), e.Arg2)
	case game.EvDodge:
		return fmt.Sprintf(i18n.T("Du weichst %s aus."), EnemyName(e.Arg))
	case game.EvKill:
		return fmt.Sprintf(i18n.T("%s ist besiegt."), EnemyName(e.Arg))
	case game.EvVictory:
		return fmt.Sprintf(i18n.T("Sieg! +%s Erfahrung, +%s Salz."), e.Arg, e.Arg2)
	case game.EvFlee:
		return i18n.T("Du fliehst aus dem Kampf.")
	case game.EvWindup:
		if en, ok := content.Get().Enemy(e.Arg); ok && en.Telegraph != nil {
			return fmt.Sprintf(i18n.T("%s holt aus: %s! Verlasse die Felder mit !!."), en.Name.S(), en.Telegraph.Name.S())
		}
	case game.EvPhase, game.EvPull, game.EvBlink, game.EvLeech:
		return phaseEntry(e)
	case game.EvSmash:
		if e.Arg2 == "0" {
			return fmt.Sprintf(i18n.T("Der große Angriff von %s geht ins Leere."), EnemyName(e.Arg))
		}
		return fmt.Sprintf(i18n.T("Der große Angriff von %s trifft: %s Schaden."), EnemyName(e.Arg), e.Arg2)
	case game.EvBurn:
		if e.Arg == "" {
			return fmt.Sprintf(i18n.T("Es brennt unter dir: %s Schaden."), e.Arg2)
		}
		return fmt.Sprintf(i18n.T("%s brennt: %s Schaden."), EnemyName(e.Arg), e.Arg2)
	case game.EvKegRoll:
		return i18n.T("Das Fass rollt los.")
	case game.EvKegHit:
		return fmt.Sprintf(i18n.T("Das Fass rammt %s: %s Schaden."), EnemyName(e.Arg), e.Arg2)
	case game.EvKegSpill:
		return i18n.T("Das Fass bricht, Öl läuft aus.")
	case game.EvKegBlast:
		if e.Arg == "0" {
			return i18n.T("Das Ölfass fliegt in die Luft.")
		}
		return fmt.Sprintf(i18n.T("Das Ölfass fliegt in die Luft und trifft %s."), hitCount(e.Arg))
	case game.EvSpore:
		if e.Arg == "" {
			return i18n.T("Du atmest Pilzsporen ein: vergiftet.")
		}
		return fmt.Sprintf(i18n.T("%s steht in Pilzsporen."), EnemyName(e.Arg))
	case game.EvIgnite:
		return i18n.T("Es fängt Feuer.")
	case game.EvFreeze:
		return fmt.Sprintf(i18n.T("Das Wasser gefriert (%s)."), fieldsS(e.Arg))
	case game.EvChain:
		return fmt.Sprintf(i18n.T("Der Blitz springt durchs Wasser: %s weitere getroffen."), e.Arg)
	case game.EvNoRange:
		return fmt.Sprintf(i18n.T("Zu weit: Reichweite %s."), fieldsS(e.Arg))
	case game.EvNoSight:
		return i18n.T("Keine freie Sicht auf das Ziel.")
	case game.EvNoMana:
		return fmt.Sprintf(i18n.T("Zu wenig Mana (braucht %s)."), e.Arg)
	case game.EvFrozenHit:
		return fmt.Sprintf(i18n.T("%s ist festgefroren."), EnemyName(e.Arg))
	case game.EvNoTarget:
		return i18n.T("Kein Ziel.")
	}
	return talentEntry(e)
}

// hitCount: „einen“, „3 Figuren“.
func hitCount(n string) string {
	if n == "1" {
		return i18n.T("eine Figur")
	}
	return fmt.Sprintf(i18n.T("%s Figuren"), n)
}
