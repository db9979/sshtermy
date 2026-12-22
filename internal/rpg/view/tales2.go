package view

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// „Das eigene Blut“ mit dem Bild des Wiedergängers und seinen Erinnerungen,
// „Hinab“ mit dem Schnitt durch den Schacht und den Zetteln.

// mistColor: Nebel um das Lager, in Schwaden und nach außen dunkler.
func mistColor(g *game.Game, x, y int, base rgb) rgb {
	d := game.Dist(game.Point{X: x, Y: y}, g.W.Start)
	wave := math.Sin(float64(x)*0.55+float64(y)*1.3) + math.Sin(float64(x)*0.23-float64(y)*0.9)
	return base.mix(hexc("#8a94a8"), max(0.06, 0.6-0.05*float64(d)+0.06*wave))
}

// ghostly: Farben eines Toten.
func ghostly(l content.Look) [][]string {
	px := content.Get().Figure(l)
	out := make([][]string, len(px))
	for y, row := range px {
		out[y] = make([]string, len(row))
		for x, c := range row {
			if c != "" {
				g := hexc(c)
				v := uint8((int(g.r)*3 + int(g.g)*5 + int(g.b)*2) / 10)
				out[y][x] = rgb{v, v, v}.mix(hexc("#7fb0e0"), 0.38).hex()
			}
		}
	}
	return out
}

// enemySprite: Bild eines Gegners. Der Wiedergänger trägt das Gesicht des
// Helden, der er einmal war.
func enemySprite(g *game.Game, id string, base rgb) []string {
	if b := g.S.Battle; b != nil && b.Shade != nil && strings.HasPrefix(id, "blut_") {
		return faceRows(ghostly(content.Look{Race: b.Shade.Race, Class: b.Shade.Class}), base)
	}
	if b := g.Echo(); b != nil && strings.HasPrefix(id, "blut_") {
		return faceRows(ghostly(content.Look{Race: b.Race, Class: b.Class}), base)
	}
	return spriteLines(id, base)
}

// RaceName, ClassName: Volk und Klasse in der Sprache.
func RaceName(id string) string {
	r, _ := content.Get().Race(id)
	return r.Name.S()
}

func ClassName(id string) string {
	c, _ := content.Get().Class(id)
	return c.Name.S()
}

// echoName: „Name (Wiedergänger)“.
func echoName(g *game.Game) string {
	if b := g.Echo(); b != nil {
		return fmt.Sprintf(i18n.T("%s, wiedergekehrt"), b.Name)
	}
	return ""
}

// pageLines: Erinnerungen oder Zettel. Alle, wenn der Platz reicht, sonst
// die gewählte im Wortlaut und die übrigen als Zeile.
func pageLines(g *game.Game, title, none, missing string, w, h int, st sty) []string {
	t, _ := content.Get().Tale(g.Tale())
	n := len(g.S.World.Story.Pages)
	out := []string{st.accent.Render(ansi.Truncate(fmt.Sprintf(title, n, content.StoryPages), w, "…"))}
	if n == 0 {
		for _, l := range wrap(none, w) {
			out = append(out, st.muted.Render(l))
		}
		return out
	}
	text := func(i int) []string { return wrap(taleFill(g, t.Pages[i].S()), w-2) }
	sel := min(max(g.S.UI.Sel, 0), n-1)
	all := len(out)
	for i := range min(n, len(t.Pages)) {
		all += len(text(i))
	}
	for i := range min(n, len(t.Pages)) {
		mark := "  "
		if i == sel {
			mark = "▶ "
		}
		ls := text(i)
		if all > h && i != sel {
			ls = []string{ansi.Truncate(strings.Join(ls, " "), max(1, w-2), "…")}
		}
		for k, l := range ls {
			if k > 0 {
				mark = "  "
			}
			out = append(out, st.pick(i == sel, mark+st.text.Render(l), w, NoTab, i))
		}
	}
	if left := content.StoryPages - n; left > 0 && len(out) < h {
		out = append(out, st.muted.Render(ansi.Truncate(fmt.Sprintf(missing, left), w, "…")))
	}
	return out
}

// bloodScreen: wer umgeht, wo, wie stark und woran er sich erinnert.
func bloodScreen(g *game.Game, w, h int, st sty, o Options) []string {
	b := g.Echo()
	if b == nil {
		return nil
	}
	body := func(w, h int) []string {
		var fig []string
		iw := w
		if w >= FigureCols+30 && h >= content.FigureH/2+8 {
			fig = pixelRows(ghostly(content.Look{Race: b.Race, Class: b.Class}), 0, 0, content.FigureW, content.FigureH, st.base)
			iw = w - FigureCols - 2
		}
		var info []string
		add := func(s lipgloss.Style, x string) {
			for _, l := range wrap(x, iw) {
				info = append(info, st.keys(s, l))
			}
		}
		full, empty := "◆", "◇"
		if o.Plain {
			full, empty = "#", "-"
		}
		add(st.gold, b.Name)
		add(st.muted, RaceName(b.Race)+" · "+ClassName(b.Class))
		if b.Level > 1 {
			add(st.muted, fmt.Sprintf(i18n.T("einst dein Held, Stufe %d"), b.Level))
		}
		info = append(info, "")
		add(st.text, fmt.Sprintf(i18n.T("Zweikämpfe %s"), strings.Repeat(full, b.Won)+strings.Repeat(empty, game.Duels-b.Won)))
		switch p := g.EchoPct(); {
		case p > 0:
			add(st.danger, fmt.Sprintf(i18n.T("Im Turm: %d %% mehr Leben"), p))
		case p < 0:
			add(st.ok, fmt.Sprintf(i18n.T("Im Turm: %d %% weniger Leben"), -p))
		default:
			add(st.muted, i18n.T("Im Turm: bei voller Kraft"))
		}
		if b.Taken > 0 {
			add(st.danger, fmt.Sprintf(i18n.T("Heimgesuchte Orte: %d"), b.Taken))
		}
		if b.Won < game.Duels {
			info = append(info, "")
			d := g.Danger(game.DuelLevel(b.Won+1), true)
			add(dangerStyle(d), fmt.Sprintf(i18n.T("Zweikampf %d: Stufe %d, %s"), b.Won+1, game.DuelLevel(b.Won+1), dangerName(d)))
			add(st.text, g.W.Places[b.At].Name+": "+wayTo(g, b.At))
			add(st.muted, fmt.Sprintf(i18n.T("Zieht weiter: %s"), daysText(b.Until-g.Day())))
			if g.CanDuel() {
				add(st.gold, i18n.T("Enter fordert zum Zweikampf"))
			}
		}
		out := info
		if fig != nil {
			out = joinH(fig, info, 2)
		}
		out = append(out, "")
		return append(out, pageLines(g, i18n.T("Erinnerungen %d von %d"), i18n.T("Noch keine. Jeder Zweikampf lässt eine zurück, weitere liegen in Truhen, bei Herren und Chronisten."), i18n.T("Noch %d verloren"), w, h-len(out), st)...)
	}
	keys := i18n.T("↑↓ Erinnerungen · Esc zurück")
	if g.CanDuel() {
		keys = i18n.T("Enter Zweikampf · ↑↓ Erinnerungen · Esc zurück")
	}
	return taleScreen(g, w, h, 62, st, o, body, keys)
}

// shaftLines: Schnitt durch den Schacht, eine Zeile je Ebene.
func shaftLines(g *game.Game, w int, st sty, o Options) []string {
	best, at := g.S.World.Story.Best, -1
	if g.InCrypt() {
		at = g.S.Crypt.Floor
	}
	wall, open, dark := "▓", "░", " "
	if o.Plain {
		wall, open, dark = "#", ".", " "
	}
	t := func(s string) string { return ansi.Truncate(s, w, "…") }
	out := []string{st.gold.Render(t("    " + i18n.T("Lager")))}
	for f := range game.ShaftDepth {
		seen := f <= best
		in := strings.Repeat(dark, 5)
		if seen {
			in = strings.Repeat(open, 5)
		}
		style := st.muted
		var note string
		noteS := st.muted
		if e, ok := g.DeepLord(f); ok {
			switch {
			case g.DeepLordDown(f):
				note, noteS = fmt.Sprintf(i18n.T("%s besiegt"), e.Name.S()), st.ok
			case seen:
				note, noteS = fmt.Sprintf(i18n.T("%s, Stufe %d"), e.Name.S(), e.Level), dangerStyle(g.Danger(e.Level, true))
			default:
				note = i18n.T("ein Herr versperrt die Treppe")
			}
		}
		if f+1 == game.ShaftDepth {
			note, noteS = i18n.T("der Schlund"), st.danger
		}
		if f > 0 && f%game.RopeEvery == 0 && g.DeepLordDown(f-1) {
			note, noteS = i18n.T("Seil ins Lager"), st.gold
		}
		if seen {
			style = st.text
		}
		if f == at {
			in = "  @  "
			style = st.gold
			note, noteS = strings.TrimSuffix(i18n.T("du bist hier")+" · "+note, " · "), st.gold
		}
		out = append(out, style.Render(fmt.Sprintf("%2d ", f+1))+st.border.Render(wall)+style.Render(in)+st.border.Render(wall)+noteS.Render(ansi.Truncate("  "+note, max(0, w-10), "…")))
	}
	return out
}

func deepScreen(g *game.Game, w, h int, st sty, o Options) []string {
	body := func(w, h int) []string {
		out := shaftLines(g, w, st, o)
		if h < len(out)+6 { // eng: nur die Ebenen um die tiefste herum
			from := min(max(0, g.S.World.Story.Best-1), game.ShaftDepth-4)
			out = out[1+from : 1+from+4]
		}
		out = append(out, "")
		return append(out, pageLines(g, i18n.T("Zettel %d von %d"), i18n.T("Noch keiner. Sie liegen in den Truhen im Schacht und bei den Herren, manchmal weiß auch jemand im Lager etwas."), i18n.T("Noch %d verschollen"), w, h-len(out), st)...)
	}
	return taleScreen(g, w, h, 62, st, o, body, i18n.T("↑↓ Zettel · Esc zurück"))
}

// tale2Entry: Protokolltexte der beiden Geschichten.
func tale2Entry(e game.Entry) string {
	n, _ := strconv.Atoi(e.Arg)
	switch e.Kind {
	case game.EvHaunt:
		return fmt.Sprintf(i18n.T("%s hat %s heimgesucht und zieht weiter, stärker als zuvor."), e.Arg, e.Arg2)
	case game.EvDuel:
		return fmt.Sprintf(i18n.T("%s hat auf dich gewartet. Zweikampf %s!"), e.Arg, e.Arg2)
	case game.EvDuelWon:
		if e.Arg2 == strconv.Itoa(game.Duels) {
			return fmt.Sprintf(i18n.T("%s zerfällt zum dritten Mal. Im Turm geht ein Licht an."), e.Arg)
		}
		return fmt.Sprintf(i18n.T("%s zerfällt zu Salz. Morgen wird es woanders wieder aufstehen."), e.Arg)
	case game.EvMemory:
		return fmt.Sprintf(i18n.T("Eine Erinnerung, die nicht deine ist (%d von %d, g)."), n+1, content.StoryPages)
	case game.EvGateBlood:
		return fmt.Sprintf(i18n.T("Das Tor gibt nicht nach. %s ist noch da draußen, dreimal musst du den Zweikampf gewinnen."), e.Arg)
	case game.EvMist:
		return i18n.T("Du gehst in den Nebel und stehst wieder am Lager. Es gibt nur den Schacht.")
	case game.EvDeepLord:
		return fmt.Sprintf(i18n.T("%s ist gefallen, Ebene %s ist frei. Dahinter hängt ab jetzt ein Seil ins Lager."), EnemyName(e.Arg), e.Arg2)
	case game.EvNote:
		return fmt.Sprintf(i18n.T("Ein Zettel von jemandem, der vor dir hier war (%d von %d, g)."), n+1, content.StoryPages)
	}
	return ""
}
