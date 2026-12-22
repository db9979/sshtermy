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
	"github.com/db9979/sshtermy/internal/rpg/dice"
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
)

// TerrainName: Gelände im Kampf mit Namen.
func TerrainName(t game.Terrain) string {
	return [...]string{
		i18n.T("Boden"), i18n.T("Gras"), i18n.T("Baum (Deckung)"), i18n.T("Fels"), i18n.T("Wasser (leitet Blitze)"),
		i18n.T("Schlamm (−2 Rüstung)"), i18n.T("Feuer"), i18n.T("Eis (−2 Rüstung)"), i18n.T("Sand"), i18n.T("Asche"),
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
	// großes Fenster: Kampffeld doppelt so groß (je Feld 4×2 Zeichen)
	z := 1
	if w-(game.ArenaW*4+2)-1 >= 48 && h-1-2-5 >= game.ArenaH*2 {
		z = 2
	}
	arena := tightFrame(arenaRows(g, o, z), game.ArenaW*2*z, fmt.Sprintf(i18n.T("Kampf · Runde %d"), b.Round), st, o)
	side := w - (game.ArenaW*2*z + 2) - 1
	if side >= 24 {
		// feste Höhe: das Protokoll darunter springt nicht, wenn das Ziel
		// wechselt oder ein Gegner ausholt
		n := max(game.ArenaH*z, min(16, h-1-2-5))
		body, foot := battleSide(g, side-4, st)
		col := frame(steady(body, foot, n), side-4, i18n.T("Ziel und Lage"), st, o)
		arena = joinH(steady(arena, nil, n+2), col, 1)
	}
	out = append(out, arena...)
	if rest := h - len(out) - 2; rest >= 1 {
		out = append(out, frame(logLines(g, w-4, rest, st), w-4, i18n.T("Protokoll"), st, o)...)
	}
	return out
}

// initiative: Reihenfolge, wer dran ist, steht vorn.
func initiative(g *game.Game, w int, st sty) string {
	b := g.S.Battle
	parts := []string{st.muted.Render(i18n.T("Reihenfolge "))}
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
	return ansi.Truncate(strings.Join(parts, st.muted.Render(" · ")), w, "…")
}

// arenaRows: das Kampffeld, je Feld zwei Zeichen.
func arenaRows(g *game.Game, o Options, z int) []string {
	b := g.S.Battle
	hero := game.Point{X: b.Units[0].X, Y: b.Units[0].Y}
	reach := g.RangedReach()
	var tgt game.Point
	var line []game.Point
	if b.Target > 0 && b.Target < len(b.Units) && b.Units[b.Target].Alive() {
		tgt = game.Point{X: b.Units[b.Target].X, Y: b.Units[b.Target].Y}
		line = game.Line(hero, tgt)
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
				a, c, fg, bold = '·', ' ', shotFg, true
			}
			if slices.Contains(danger, p) {
				bg, fg, a, c, bold = dangerBg, dangerFg, '!', '!', true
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
					case u.Frozen > 0:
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
	if z == 2 {
		grid = arenaZoom(grid)
	}
	fxNumbers(grid, b, z)
	rows := make([]string, len(grid))
	for y, row := range grid {
		var cw cellWriter
		for _, m := range row {
			cw.put(m.ch, m.fg, m.bg, m.bold)
		}
		rows[y] = cw.String()
	}
	return o.cells(rows, Grid{Plane: "kampf", CW: 2 * z, CH: z})
}

// arenaZoom: jedes Feld (zwei Zeichen) auf 4×2 Zeichen. Gelände wiederholt
// sein Muster versetzt, Figuren und Marken stehen einmal oben links.
func arenaZoom(grid [][]mcell) [][]mcell {
	out := make([][]mcell, 0, len(grid)*2)
	for _, row := range grid {
		top := make([]mcell, 0, len(row)*2)
		bot := make([]mcell, 0, len(row)*2)
		for x := 0; x+1 < len(row); x += 2 {
			a, c := row[x], row[x+1]
			if a.bold {
				sp := mcell{' ', a.fg, a.bg, false}
				top = append(top, a, c, sp, sp)
				bot = append(bot, sp, sp, sp, sp)
				continue
			}
			top = append(top, a, c, a, c)
			bot = append(bot, c, a, c, a)
		}
		out = append(out, top, bot)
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

// battleSide: Held, Ziel mit Chance, Ansagen, Gelände, Tasten.
func battleSide(g *game.Game, w int, st sty) (body, foot []string) {
	b := g.S.Battle
	h := &g.S.Hero
	t := func(s string) string { return ansi.Truncate(s, w, "…") }
	out := []string{st.gold.Render(t(h.Name))}
	if b.Ambush && b.Round <= 2 {
		// Hinterhalt: nicht zu übersehen, solange es zählt
		banner := lipgloss.NewStyle().Background(lipgloss.Color(flashBg.hex())).Foreground(lipgloss.Color("#ffffff")).Bold(true)
		out = append([]string{banner.Render(t(" " + i18n.T("! Hinterhalt: sie stehen schon nah") + " "))}, out...)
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
	out = append(out, "")
	if i := b.Target; i > 0 && i < len(b.Units) && b.Units[i].Alive() {
		from := len(out)
		tw := w
		sprite := spriteLines(b.Units[i].Enemy, st.base)
		if sprite != nil && w >= SpriteCols+2+22 {
			tw = w - SpriteCols - 2 // Bild links, Werte rechts daneben
			t = func(s string) string { return ansi.Truncate(s, tw, "…") }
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
		out = append(out, bar(i18n.T("LP "), u.HP, e.HP, tw, st.danger, st))
		pct, ranged := g.Chance(i)
		cl := h.Class
		c, _ := content.Get().Class(cl)
		d := game.Dist(game.Point{X: hu.X, Y: hu.Y}, game.Point{X: u.X, Y: u.Y})
		sp, caster := h.ActiveSpell()
		switch {
		case !ranged:
			out = append(out, st.text.Render(t(fmt.Sprintf(i18n.T("Nahkampf: %d %% · W%d"), pct, c.Attack.Melee.Die))))
		case caster:
			out = append(out, activeLine(g, sp, d, i, t, st))
		case d > g.RangedReach():
			out = append(out, st.muted.Render(t(fmt.Sprintf(i18n.T("f: zu weit (%d von %d Feldern)"), d, g.RangedReach()))))
		case !g.HeroSight(game.Point{X: hu.X, Y: hu.Y}, game.Point{X: u.X, Y: u.Y}):
			out = append(out, st.muted.Render(t(i18n.T("f: keine freie Sicht"))))
		default:
			out = append(out, st.keys(st.text, t(fmt.Sprintf(i18n.T("f %s: %d %% · W%d%s"), rangedName(c.Attack.Ranged), pct, c.Attack.Ranged.Die, costText(c.Attack.Ranged)))))
		}
		if u.Frozen > 0 {
			out = append(out, st.accent.Render(t(i18n.T("festgefroren"))))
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
		out = append(out, st.muted.Render(t(fmt.Sprintf(i18n.T("Treffer gegen dich: %d %%"), dice.Chance(e.Hit, g.HeroAC(e.Range > 1 && d > 1), dice.Plain)))))
		if sprite != nil {
			out = append(out[:from:from], joinH(sprite, out[from:], 2)...)
		}
		t = func(s string) string { return ansi.Truncate(s, w, "…") }
	}
	for _, u := range b.Units[1:] {
		if u.Alive() && u.Wind {
			e, _ := content.Get().Enemy(u.Enemy)
			out = append(out, "", st.danger.Render(t(fmt.Sprintf(i18n.T("! %s holt aus: %s"), unitLabel(u), e.Telegraph.Name.S()))),
				st.text.Render(t(i18n.T("Gegenmittel: die Felder !! verlassen"))))
		}
	}
	if ShieldUp(g) {
		out = append(out, "", st.accent.Render(t(fmt.Sprintf(i18n.T("Schutz: Rüstung +%d, noch %d Runden"), b.Shield, b.ShieldT))))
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
	return out, append(foot, st.muted.Render(t(i18n.T("über den Rand: fliehen"))))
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
	return ""
}
