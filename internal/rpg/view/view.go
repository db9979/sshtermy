// Package view zeichnet Deimelis fürs Terminal. Kein Zustand, keine Eingabe:
// Render bekommt das Spiel und die Größe und liefert genau h Zeilen mit je
// höchstens w Zellen. Information steht nie nur in der Farbe (Zeichen und
// Text tragen sie mit), und ohne Rahmenzeichen (Plain) gibt es ASCII.
package view

import (
	"fmt"
	"image/color"
	"math"
	"regexp"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/keytext"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/dice"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Palette: Farben aus dem Theme von sshTermy.
type Palette struct {
	Bg, Surface, Text, Muted, Accent, Gold, Danger, OK, Border color.Color
}

// Options: Darstellung.
type Options struct {
	Plain   bool // ASCII-Rahmen für Terminals ohne Rahmenzeichen
	Square  bool // eckige statt runde Ecken (Rahmenstil von sshTermy)
	English bool // Seed in englischen Wörtern
	// Cell: Kartenzeile r klickbar machen (sshTermy: Klick läuft hin);
	// nil = keine Maus
	Cell func(row string, gr Grid, r int) string
	// Scene: iw × ih Platzhalter für den Ausschnitt gr; das eigene Fenster
	// malt dort eine Szene (rpg/scene). nil = Zeichen wie im Terminal
	Scene func(gr Grid, iw, ih int) []string
	// Press: Text anklickbar machen, ein Klick drückt key; nil = keine Maus
	Press func(s, key string) string
	// Pick: Zeile i einer Liste (auf Reiter tab) anklickbar machen; nil =
	// keine Maus
	Pick func(s string, tab, i int) string
	// Pulse: zweite Phase des Pulsierens (freie Punkte), wechselt im Takt
	Pulse bool
	// Flash: Getroffene blitzen auf (kurz nach einem Zug)
	Flash bool
	// Alert: ein Tab von sshTermy wartet oder ist fertig (nil = nichts)
	Alert *Alert
}

// Alert: Rabenpost aus sshTermy.
type Alert struct {
	Key  string // Taste, die hinführt
	Tab  string // Name des Tabs
	Text string
	More string // „+2“: weitere Tabs
	Wait bool   // wartet auf eine Eingabe (dringend)
}

func toRGB(c color.Color) rgb {
	if c == nil {
		return rgb{26, 27, 38}
	}
	r, g, b, _ := c.RGBA()
	return rgb{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)}
}

// Render: ganzes Spielbild.
func Render(g *game.Game, w, h int, p Palette, o Options) string {
	if w < 20 || h < 6 {
		return fit([]string{i18n.T("Fenster zu klein für Deimelis")}, w, h)
	}
	st := styles(p)
	st.o, st.extra = o, dlgH(h-1)-34
	lines := []string{statusLine(g, w, st, o)}
	full := h
	if !g.S.UI.Help {
		strip := tourStrip(g, w, h, st, o)
		lines = append(lines, strip...)
		h -= len(strip)
	}
	switch {
	case g.S.UI.Help:
		lines = append(lines, place(helpBox(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrDeath && g.S.Death != nil:
		lines = append(lines, deathScreen(g, w, h-1, st, o)...)
	case g.S.UI.Screen == game.ScrAfter && g.S.After != nil && !g.NeedsHero():
		lines = append(lines, place(afterScreen(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.Battle != nil && g.S.UI.Screen == "":
		lines = append(lines, battle(g, w, h-1, st, o)...)
	case g.InTown() && !g.NeedsHero():
		lines = append(lines, place(townScreen(g, w, townH(h-1, o), st, o), w, h-1)...)
	case g.InCrypt() && g.S.UI.Screen == "":
		lines = append(lines, cryptView(g, w, h-1, st, o)...)
	case g.S.UI.Screen == game.ScrMap:
		lines = append(lines, overview(g, w, h-1, p, st, o)...)
	case g.S.UI.Screen == game.ScrSheet:
		lines = append(lines, place(sheet(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrTalents:
		lines = append(lines, place(talents(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrInv && !g.NeedsHero():
		lines = append(lines, place(inventory(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrShop && g.S.Shop != nil:
		lines = append(lines, place(shop(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrQuests && !g.NeedsHero():
		lines = append(lines, place(quests(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrRep:
		lines = append(lines, place(repScreen(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrStory && !g.NeedsHero():
		lines = append(lines, place(storyScreen(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrCraft && !g.NeedsHero():
		lines = append(lines, place(craftScreen(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrVault && !g.NeedsHero():
		lines = append(lines, place(vaultScreen(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrTrace && !g.NeedsHero() && traceReady(g):
		lines = append(lines, place(traceScreen(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrTrophy && !g.NeedsHero():
		lines = append(lines, place(trophyScreen(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrPal && !g.NeedsHero():
		lines = append(lines, place(palScreen(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrSecrets && !g.NeedsHero():
		lines = append(lines, place(secretScreen(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrCook && !g.NeedsHero():
		lines = append(lines, place(cookScreen(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrMut && len(g.S.Hero.MutOffer) > 0:
		lines = append(lines, place(mutScreen(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrBeasts && !g.NeedsHero():
		lines = append(lines, place(beastScreen(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrLife && !g.NeedsHero():
		lines = append(lines, place(lifeScreen(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrRise && !g.NeedsHero():
		lines = append(lines, place(riseScreen(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrGamble && g.S.Shop != nil:
		lines = append(lines, place(gambleScreen(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrRiddle && !g.NeedsHero():
		lines = append(lines, place(riddleScreen(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrTrek && !g.NeedsHero():
		lines = append(lines, place(trekScreen(g, w, dlgH(h-1), st, o), w, h-1)...)
	case (g.S.UI.Screen == game.ScrFate || g.S.UI.Screen == game.ScrEcho) && !g.NeedsHero():
		lines = append(lines, place(fateScreen(g, w, dlgH(h-1), st, o), w, h-1)...)
	case (g.S.UI.Screen == game.ScrWay || g.S.UI.Screen == game.ScrWayEcho) && !g.NeedsHero():
		lines = append(lines, place(wayScreen(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrHoard && !g.NeedsHero():
		lines = append(lines, place(hoardScreen(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrShrine && !g.NeedsHero():
		lines = append(lines, place(shrineScreen(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrChest && !g.NeedsHero():
		lines = append(lines, place(chestScreen(g, w, dlgH(h-1), st, o), w, h-1)...)
	case g.S.UI.Screen == game.ScrSpells && !g.NeedsHero():
		lines = append(lines, place(book(g, w, dlgH(h-1), st, o), w, h-1)...)
	default:
		lines = append(lines, region(g, w, h-1, p, st, o)...)
	}
	return fit(lines, w, full)
}

type sty struct {
	fill                                               int  // Zeilen für Bild und Angaben (fillPic)
	extra                                              int  // Zeilen, um die Fenster auf großen Bildschirmen höher sind
	low                                                bool // Aktionen stehen unten neben dem Protokoll
	text, muted, accent, gold, danger, ok, border, bar lipgloss.Style
	base                                               rgb            // Grund für Pixelbilder
	key                                                lipgloss.Style // Tasten im Text (keytext)
	row                                                lipgloss.Style // Balken unter der gewählten Zeile
	pts, pts2                                          lipgloss.Style // freie Punkte, zwei Phasen
	o                                                  Options        // Maus und Takt (nur Render)
}

// pick: Zeile einer Liste. Die gewählte liegt über die ganze Breite w auf
// einem Balken, damit man rechts (Preis, Urteil) nicht in der Zeile verrutscht.
// Ein Klick wählt sie (tab: Seite bzw. Reiter, NoTab = bleibt; i: Zeile), ein
// Klick auf die gewählte wirkt wie Enter.
func (st sty) pick(on bool, line string, w, tab, i int) string {
	line = ansi.Truncate(line, w, "…")
	line += strings.Repeat(" ", max(0, w-lipgloss.Width(line)))
	if on {
		line = st.lit(line)
	}
	return st.o.pick(line, tab, i)
}

// lit: Balken unter der gewählten Zeile.
func (st sty) lit(line string) string {
	bg, reset, ok := strings.Cut(st.row.Render("x"), "x")
	if !ok || bg == "" {
		return line
	}
	// jede Farbe in der Zeile endet mit einem Rücksetzen: danach geht der Balken weiter
	for _, r := range []string{"\x1b[m", "\x1b[0m"} {
		line = strings.ReplaceAll(line, r, r+bg)
	}
	return bg + line + reset
}

// press: Text anklickbar, ein Klick drückt key (ohne Maus unverändert).
func (st sty) press(s, key string) string {
	return st.o.press(s, key)
}

// pointsLine: freie Punkte als pulsierender Knopf, ein Klick öffnet den
// Bildschirm zum Ausgeben.
func (st sty) pointsLine(text, key string, w int) []string {
	s := st.pts
	if st.o.Pulse {
		s = st.pts2
	}
	chip := " " + st.key.Render(key)
	room := max(1, w-lipgloss.Width(chip))
	if lipgloss.Width(" ▲ "+text+" ") <= room {
		return []string{st.press(s.Render(" ▲ "+text+" ")+chip, key)}
	}
	// schmal: „frei“ weglassen, der pulsierende Knopf sagt es schon
	for _, free := range []string{" frei", " free"} {
		if short := strings.TrimSuffix(text, free); short != text && lipgloss.Width(" ▲ "+short+" ") <= room {
			return []string{st.press(s.Render(" ▲ "+short+" ")+chip, key)}
		}
	}
	// zu schmal: umbrechen, der Knopf steht hinter der letzten Zeile
	ls := wrap("▲ "+text, max(4, room-2))
	out := make([]string, len(ls))
	for i, l := range ls {
		l = s.Render(ansi.Truncate(" "+l+" ", room, "…"))
		if i == len(ls)-1 {
			l += chip
		}
		out[i] = st.press(l, key)
	}
	return out
}

// keys: Text mit Tasten als Knöpfe (wie in sshTermy). Tastenzeilen
// („↑↓ wählen · Tab Seite · H Hallen“) kennt die allgemeine Erkennung nur
// zum Teil: dort ist jeder Abschnitt nach „ · “, der mit einer Taste
// beginnt, ein Knopf, auch Tab, Enter, Großbuchstaben, hjkl und „d d“.
func (st sty) keys(base lipgloss.Style, s string) string {
	if !strings.Contains(s, " · ") {
		return keytext.Render(base, st.key, s)
	}
	return st.keyList(base, s)
}

// keyList: Tastenliste, auch mit nur einem Eintrag („Tab Ziel“).
func (st sty) keyList(base lipgloss.Style, s string) string {
	parts := strings.Split(s, " · ")
	for i, p := range parts {
		lead := len(p) - len(strings.TrimLeft(p, " "))
		body := p[lead:]
		k, rest := listKey(body)
		if k == "" {
			parts[i] = keytext.Render(base, st.key, p)
			continue
		}
		parts[i] = base.Render(p[:lead]) + st.key.Render(k) + keytext.Render(base, st.key, rest)
	}
	return strings.Join(parts, base.Render(" · "))
}

// listKeyRe: Taste am Anfang eines Abschnitts einer Tastenzeile.
var listKeyRe = regexp.MustCompile(`^(d d|F10 F10|hjkl yubn|hjkl|Tab|Enter|Esc|Leertaste|Space|Strg\+\S+|Alt\+\S+|F\d{1,2}|↑↓|←→|[A-Za-z.+\-\[\]])( |$)`)

// wrapKeys: Text umbrechen und Tasten als Knöpfe zeigen; gemessen wird
// mit Knöpfen (die sind breiter als ihr Buchstabe).
func (st sty) wrapKeys(base lipgloss.Style, s string, w int) []string {
	var out []string
	line := ""
	for _, word := range strings.Fields(s) {
		next := word
		if line != "" {
			next = line + " " + word
		}
		if line != "" && lipgloss.Width(st.keys(base, next)) > w {
			out = append(out, st.keys(base, line))
			next = word
		}
		line = next
	}
	if line != "" {
		out = append(out, st.keys(base, line))
	}
	return out
}

// keyRows: Tastenliste „a x · b y“ auf Zeilen der Breite w verteilen,
// ohne einen Eintrag zu zerschneiden.
func (st sty) keyRows(base lipgloss.Style, s string, w int) []string {
	var rows []string
	cur := ""
	for _, seg := range strings.Split(s, " · ") {
		next := seg
		if cur != "" {
			next = cur + " · " + seg
		}
		if cur != "" && lipgloss.Width(st.keyList(base, next)) > w {
			rows = append(rows, st.keyList(base, cur))
			next = seg
		}
		cur = next
	}
	if cur != "" {
		rows = append(rows, ansi.Truncate(st.keyList(base, cur), w, "…"))
	}
	return rows
}

// listKey: Taste und Rest eines Abschnitts („Tab Seite“ → „Tab“, „ Seite“).
func listKey(s string) (string, string) {
	m := listKeyRe.FindStringSubmatch(s)
	if m == nil {
		return "", s
	}
	return m[1], s[len(m[1]):]
}

// keyCell: Tastenspalte der Hilfe, jede Taste ein Knopf („/“ bleibt Text),
// auf width Zellen aufgefüllt.
func (st sty) keyCell(keys string, width int) string {
	var parts []string
	for _, k := range strings.Fields(keys) {
		if k == "/" {
			parts = append(parts, st.muted.Render("/"))
		} else {
			parts = append(parts, st.key.Render(k))
		}
	}
	c := strings.Join(parts, " ")
	return c + strings.Repeat(" ", max(1, width-lipgloss.Width(c)))
}

func styles(p Palette) sty {
	n := lipgloss.NewStyle()
	return sty{
		text: n.Foreground(p.Text), muted: n.Foreground(p.Muted), accent: n.Foreground(p.Accent).Bold(true),
		gold: n.Foreground(p.Gold).Bold(true), danger: n.Foreground(p.Danger).Bold(true), ok: n.Foreground(p.OK),
		border: n.Foreground(p.Border), bar: n.Background(p.Surface).Foreground(p.Text),
		base: toRGB(p.Bg),
		key:  n.Background(p.Surface).Foreground(p.Accent).Bold(true).Padding(0, 1),
		row:  n.Background(lipgloss.Color(toRGB(p.Bg).mix(toRGB(p.Accent), 0.18).hex())),
		pts:  n.Background(p.Gold).Foreground(p.Bg).Bold(true),
		pts2: n.Background(lipgloss.Color(toRGB(p.Gold).mix(rgb{255, 255, 255}, 0.35).hex())).Foreground(p.Bg).Bold(true),
	}
}

func modeLabel(m game.Mode) string {
	switch m {
	case game.Lenient:
		return i18n.T("◎ Nachsichtig")
	case game.Iron:
		return i18n.T("■ EISEN")
	}
	return i18n.T("◉ Normal")
}

func playTime(sec int64) string {
	return fmt.Sprintf("%d:%02d", sec/3600, sec/60%60)
}

// clock: „Tag 3 · 14:20“.
func clock(g *game.Game) string {
	if g.S.Daily != "" {
		return fmt.Sprintf(i18n.T("Tageslauf %d/%d · %02d:%02d"), min(g.Day(), game.DailyDays), game.DailyDays, g.Hour(), g.S.Minute%60)
	}
	return fmt.Sprintf(i18n.T("Tag %d · %02d:%02d"), g.Day(), g.Hour(), g.S.Minute%60)
}

func statusLine(g *game.Game, w int, st sty, o Options) string {
	bar := st.bar
	left := bar.Inherit(st.gold).Render(" DEIMELIS ") + bar.Render(" ")
	mode := bar.Inherit(st.ok).Render(modeLabel(g.S.Mode))
	if g.S.Mode == game.Iron {
		mode = bar.Inherit(st.danger).Render(modeLabel(g.S.Mode))
	}
	left += mode
	if g.S.Desecrated {
		left += bar.Render(" ") + bar.Inherit(st.muted).Render(i18n.T("× entweiht"))
	}
	night := ""
	if g.Night() {
		night = i18n.T(" · Nacht")
	}
	if wt := g.Weather(); wt != game.WClear && !g.InCrypt() {
		night += " · " + WeatherName(wt)
	}
	season := ""
	if !g.Deep() {
		season = " · " + SeasonName(g.Season())
	}
	opts := []string{
		fmt.Sprintf(i18n.T("%s%s · Zug %d · Spielzeit %s · Seed %s "), clock(g), season+night, g.S.Turn, playTime(g.S.PlaySeconds), g.S.Seed.Text(o.English)),
		fmt.Sprintf(i18n.T("%s%s · Zug %d · %s "), clock(g), season+night, g.S.Turn, playTime(g.S.PlaySeconds)),
		clock(g) + night + " ",
	}
	right := opts[len(opts)-1]
	if o.Alert != nil {
		opts = nil
	}
	for _, r := range opts {
		if lipgloss.Width(left)+lipgloss.Width(r)+1 <= w {
			right = r
			break
		}
	}
	if al := o.Alert; al != nil {
		// Rabenpost geht vor Uhr und Seed; die Uhr bleibt, wenn sie passt
		tone := st.ok
		if al.Wait {
			tone = st.gold
		}
		more := ""
		if al.More != "" {
			more = " (" + al.More + ")"
		}
		key := bar.Render(" ") + st.key.Render(al.Key)
		room := w - lipgloss.Width(left) - lipgloss.Width(key) - 4
		left += bar.Render("  ") + bar.Inherit(tone).Render(ansi.Truncate("◆ "+al.Tab+": "+al.Text+more, max(1, room), "…")) + key
		if lipgloss.Width(left)+lipgloss.Width(right)+1 > w {
			right = ""
		}
	}
	gap := max(1, w-lipgloss.Width(left)-lipgloss.Width(right))
	return ansi.Truncate(left+bar.Render(strings.Repeat(" ", gap))+bar.Inherit(st.muted).Render(right), w, "")
}

// BiomeName: Gelände mit Namen.
func BiomeName(b world.Biome) string {
	return [...]string{
		i18n.T("tiefes Wasser"), i18n.T("Wasser"), i18n.T("Küste"), i18n.T("Wiese"), i18n.T("Heide"),
		i18n.T("Wald"), i18n.T("Moor"), i18n.T("Hügel"), i18n.T("Gebirge"), i18n.T("Schnee"),
	}[b]
}

// KindName: Art eines Ortes.
func KindName(k world.PlaceKind) string {
	switch k {
	case world.Town:
		return i18n.T("Stadt")
	case world.Ruin:
		return i18n.T("Ruine")
	case world.Tower:
		return i18n.T("Turm")
	case world.Shrine:
		return i18n.T("Schrein")
	}
	return i18n.T("Dorf")
}

func sizeName(s world.Size) string {
	switch s {
	case world.Small:
		return i18n.T("Klein")
	case world.Large:
		return i18n.T("Groß")
	case world.Epic:
		return i18n.T("Episch")
	case world.Huge:
		return i18n.T("Riesig")
	}
	return i18n.T("Mittel")
}

// SizeName: Weltgröße mit Namen.
func SizeName(s world.Size) string { return sizeName(s) }

// ---------------------------------------------------------------- Gegend

type mcell struct {
	ch     rune
	fg, bg rgb
	bold   bool
}

func region(g *game.Game, w, h int, p Palette, st sty, o Options) []string {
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
		mapW-- // Lücke
	}
	iw, ih := max(1, mapW-2), max(1, mapH-2)
	title := i18n.T("Gegend")
	if i, d := g.W.Nearest(g.S.Pos.X, g.S.Pos.Y); i >= 0 && g.Found(i) && d < 40 {
		title += " · " + g.W.Places[i].Name
	}
	from := ih
	var rows []string
	var gr Grid
	if card := tourLines(g, min(iw, 88), st, o); len(card) > 0 && len(card) < ih/2-1 { // der Held (Mitte) bleibt frei
		// Rundgang: Karte unten links über der Landschaft
		from = ih - len(card)
		cw := ansi.StringWidth(card[0])
		rows, gr = o.mapRows(g, iw, ih, from, toRGB(p.Bg))
		for k, l := range card {
			rows[from+k] = l + ansi.Cut(rows[from+k], cw, iw)
		}
	}
	if rows == nil {
		rows, gr = o.mapRows(g, iw, ih, ih, toRGB(p.Bg))
	}
	for r := range from {
		rows[r] = o.cell(rows[r], gr, r)
	}
	box := tightFrame(rows, iw, title, st, o)
	if side > 0 {
		// beide Kästen mit fester Höhe: „Hier“ reicht immer bis zum
		// Kartenrand, der Held hat Platz für alle Zeilen, die kommen können
		var col []string
		if !g.NeedsHero() {
			hl := heroLines(g, side-4, st)
			if heroH := min(14, (mapH-4)/2); heroH > 0 {
				hl = steady(hl, nil, heroH)
			}
			col = frame(hl, side-4, i18n.T("Held · c"), st, o)
		}
		hereH := max(1, mapH-2-len(col))
		col = append(col, frame(steady(hereLines(g, side-4, hereH, st), nil, hereH), side-4, i18n.T("Hier"), st, o)...)
		box = joinH(box, col, 1)
	}
	if logH > 0 {
		box = append(box, logRow(g, w, logH, st, o)...)
	}
	return box
}

// view0: linke bzw. obere Kante des Ausschnitts um den Helden.
func view0(pos, n, total int) int {
	if total <= n {
		return -(n - total) / 2
	}
	return min(max(pos-n/2, 0), total-n)
}

// zoomSteps: Zeichen je Feld (Breite, Höhe) der Zoomstufen; Felder sind
// doppelt so hoch wie breit, ab Stufe 1 also annähernd quadratisch.
var zoomSteps = [][2]int{{1, 1}, {2, 1}, {4, 2}}

// mapZoom: Zeichen je Feld für Zoomstufe z.
func mapZoom(z int) (int, int) {
	z = min(max(z, 0), len(zoomSteps)-1)
	return zoomSteps[z][0], zoomSteps[z][1]
}

// fitZoom: größte Zoomstufe, in der w×h Felder ganz in iw×ih passen.
func fitZoom(w, h, iw, ih int) (int, int) {
	for z := len(zoomSteps) - 1; z > 0; z-- {
		if cw, ch := mapZoom(z); w*cw <= iw && h*ch <= ih {
			return cw, ch
		}
	}
	return 1, 1
}

// zoomed: Feldraster auf Zeichen vergrößern. Gelände wiederholt sein
// Zeichen versetzt (wie Bewuchs), Marken (fett) stehen nur einmal.
func zoomed(wg [][]mcell, cw, ch, iw, ih int, base rgb) [][]mcell {
	grid := make([][]mcell, ih)
	for r := range grid {
		grid[r] = make([]mcell, iw)
		for c := range grid[r] {
			grid[r][c] = mcell{' ', base, base, false}
		}
	}
	for r, row := range wg {
		for c, m := range row {
			for dy := range ch {
				for dx := range cw {
					sx, sy := c*cw+dx, r*ch+dy
					if sx >= iw || sy >= ih {
						continue
					}
					n := m
					if (dx > 0 || dy > 0) && !strings.ContainsRune("▓█▒░≈~", m.ch) {
						if m.bold || (dx+dy)%2 == 1 {
							n.ch = ' '
						}
					}
					grid[sy][sx] = n
				}
			}
		}
	}
	return grid
}

// mapRows: Kartenzeilen als Zeichen oder als Szene.
func (o Options) mapRows(g *game.Game, iw, ih, free int, base rgb) ([]string, Grid) {
	if o.Scene != nil {
		return sceneMap(g, iw, ih, o)
	}
	return mapRowsRaw(g, iw, ih, free, base)
}

// mapRowsRaw: Kartenzeilen ohne Mausmarken, dazu der Ausschnitt. Unter den
// ersten free Zeilen liegt eine Karte des Rundgangs, Wegweiser bleiben darüber.
func mapRowsRaw(g *game.Game, iw, ih, free int, base rgb) ([]string, Grid) {
	cw, ch := mapZoom(g.S.UI.Zoom)
	if g.Deep() { // das Lager füllt das Fenster
		if fw, fh := fitZoom(26, 9, iw, ih); fw > cw {
			cw, ch = fw, fh
		}
	}
	vw, vh := max(1, iw/cw), max(1, ih/ch)
	x0, y0 := view0(g.S.Pos.X, vw, g.W.W), view0(g.S.Pos.Y, vh, g.W.H)
	wg := make([][]mcell, vh)
	night, frost, season := g.Night(), g.FrostMap(), g.Season()
	for r := range vh {
		wg[r] = make([]mcell, vw)
		for c := range vw {
			x, y := x0+c, y0+r
			if g.Mist(x, y) {
				m := mistColor(g, x, y, base)
				wg[r][c] = mcell{' ', m, m, false}
				continue
			}
			if !g.W.In(x, y) || !g.Seen(x, y) {
				wg[r][c] = mcell{' ', base, base, false}
				continue
			}
			bg, gl, fg := cellColors(g.W.At(x, y))
			bg, fg = seasonTint(g.W.At(x, y).Biome, season, season == game.Winter, bg, fg)
			if z := g.Zone(x, y); z >= game.ZoneBad {
				bg, fg = zoneTint(bg, z), zoneTint(fg, z)
			}
			if frost(x, y) {
				bg, fg = frostTint(bg), frostTint(fg).mix(hexc("#3a6a90"), 0.45)
			}
			switch {
			case !g.Visible(x, y):
				bg, fg = fogTint(bg, base), fogTint(fg, base)
			case night:
				bg, fg = nightTint(bg), nightTint(fg)
			}
			wg[r][c] = mcell{gl, fg, bg, false}
			// frische Gegnerspuren in Sichtweite
			if g.Visible(x, y) && g.Track(x, y) {
				wg[r][c] = mcell{'×', dangerColor(trackDanger(g, x, y)), bg, true}
			}
		}
	}
	in := func(x, y int) (int, int, bool) {
		c, r := x-x0, y-y0
		return c, r, c >= 0 && r >= 0 && c < vw && r < vh
	}
	for i, pl := range g.W.Places {
		if c, r, ok := in(pl.X, pl.Y); ok && g.Found(i) {
			wg[r][c] = mcell{placeGlyph(pl.Kind), placeFg(g, i), wg[r][c].bg, true}
		}
	}
	for _, s := range g.Spots() {
		if c, r, ok := in(s.P.X, s.P.Y); ok && g.Seen(s.P.X, s.P.Y) {
			gl, fg := spotGlyph(s)
			wg[r][c] = mcell{gl, fg, wg[r][c].bg, true}
		}
	}
	for _, gr := range g.S.World.Graves {
		if c, r, ok := in(gr.X, gr.Y); ok && g.Seen(gr.X, gr.Y) {
			wg[r][c] = mcell{'†', graveFg, wg[r][c].bg, true}
		}
	}
	for _, t := range g.Traces() {
		if c, r, ok := in(t.P.X, t.P.Y); ok && g.Seen(t.P.X, t.P.Y) {
			if gl := '†'; t.Note != nil {
				wg[r][c] = mcell{'■', stoneFg, wg[r][c].bg, true}
			} else {
				wg[r][c] = mcell{gl, shadeFg, wg[r][c].bg, true}
			}
		}
	}
	for _, m := range g.S.Roam {
		if c, r, ok := in(m.X, m.Y); ok && g.Visible(m.X, m.Y) {
			wg[r][c] = roamCell(g, m, wg[r][c].bg)
		}
	}
	if c := g.S.Hero.Camp; c != nil {
		if c, r, ok := in(c.X, c.Y); ok {
			wg[r][c] = mcell{'⌂', campFg, wg[r][c].bg, true}
		}
	}
	for _, pn := range g.S.World.Pins {
		if c, r, ok := in(pn.X, pn.Y); ok && g.W.PlaceAt(pn.X, pn.Y) < 0 {
			wg[r][c] = mcell{'◆', pinFg, wg[r][c].bg, true}
		}
	}
	if c, r, ok := in(g.S.Pos.X, g.S.Pos.Y); ok {
		wg[r][c] = mcell{'@', heroFg, heroBg, true}
	}
	grid := zoomed(wg, cw, ch, iw, ih, base)
	if c, r, ok := in(g.S.Pos.X, g.S.Pos.Y); ok {
		// der Held füllt sein ganzes Feld
		for dy := range ch {
			for dx := range cw {
				if sx, sy := c*cw+dx, r*ch+dy; sx < iw && sy < ih && (dx > 0 || dy > 0) {
					grid[sy][sx] = mcell{' ', heroFg, heroBg, false}
				}
			}
		}
	}
	// Schilder, Auftragsziele und Hauptziel in Zeichen, nicht in Feldern
	for i, pl := range g.W.Places {
		c, r, ok := in(pl.X, pl.Y)
		if !ok || !g.Found(i) {
			continue
		}
		sc, sr := c*cw+cw, r*ch
		label := []rune(" " + pl.Name + " ")
		if sc+len(label) <= iw {
			for k, l := range label {
				grid[sr][sc+k] = mcell{l, placeFg(g, i), labelBg, true}
			}
		}
	}
	for _, q := range g.S.Quests {
		p := q.QuestGoal()
		if p < 0 || p >= len(g.W.Places) || !g.Found(p) {
			continue
		}
		if c, r, ok := in(g.W.Places[p].X, g.W.Places[p].Y); ok && c*cw > 0 {
			sc, sr := c*cw-1, r*ch
			grid[sr][sc] = mcell{'!', questFg, grid[sr][sc].bg, true}
		}
	}
	// Hauptziel: am Ort selbst, außerhalb des Ausschnitts als Wegweiser am
	// Rand mit Pfeil und Entfernung; ebenso angenommene Aufträge
	mark := func(place int, sign rune, col rgb) {
		pl := g.W.Places[place]
		if c, r, ok := in(pl.X, pl.Y); ok {
			if sign == '◎' && c*cw+cw < iw {
				m := &grid[r*ch][c*cw+cw]
				if !g.Found(place) {
					m = &grid[r*ch][c*cw]
				}
				*m = mcell{sign, col, m.bg, true}
			}
			return
		}
		signpost(grid, min(ih, free), iw, float64((pl.X-x0)*cw), float64((pl.Y-y0)*ch), sign, col, game.Dist(g.S.Pos, game.Point{X: pl.X, Y: pl.Y}))
	}
	if !g.NeedsHero() {
		for _, q := range g.S.Quests {
			if p := q.QuestGoal(); p >= 0 && p < len(g.W.Places) {
				mark(p, '!', questFg)
			}
		}
		if p := g.StoryGoal(); p >= 0 {
			mark(p, '◎', storyFg)
		}
	}
	out := make([]string, ih)
	for r, row := range grid {
		var w cellWriter
		for _, m := range row {
			w.field(m.ch, m.fg, m.bg, m.bold)
		}
		out[r] = w.String()
	}
	return out, Grid{Plane: "welt", X0: x0, Y0: y0, CW: cw, CH: ch}
}

// signpost: Wegweiser am Kartenrand zu einem Ziel bei Zeichen tx/ty
// außerhalb: „◎ ↓ 51“. Er steht dort, wo die Linie von der Mitte zum Ziel den
// Rand schneidet.
func signpost(grid [][]mcell, h, w int, tx, ty float64, sign rune, col rgb, dist int) {
	if h < 5 || w < 20 {
		return
	}
	mx, my := float64(w)/2, float64(h)/2
	dx, dy := tx-mx, ty-my
	f := 1.0
	if dx != 0 {
		f = min(f, mx/math.Abs(dx))
	}
	if dy != 0 {
		f = min(f, my/math.Abs(dy))
	}
	arrow := '→'
	switch {
	case math.Abs(dy)/float64(h) >= math.Abs(dx)/float64(w) && dy < 0:
		arrow = '↑'
	case math.Abs(dy)/float64(h) >= math.Abs(dx)/float64(w):
		arrow = '↓'
	case dx < 0:
		arrow = '←'
	}
	text := []rune(fmt.Sprintf(" %c %c %d ", sign, arrow, dist))
	x := min(max(0, int(mx+dx*f)-len(text)/2), w-len(text))
	y := min(max(0, int(my+dy*f)), h-1)
	for k := range text { // zwei Wegweiser an derselben Stelle: nur der erste
		if grid[y][x+k].bold && grid[y][x+k].bg == labelBg {
			if y += 1; y >= h {
				y -= 2
			}
			break
		}
	}
	for k, r := range text {
		grid[y][x+k] = mcell{r, col, labelBg, true}
	}
}

// hereParts: Inhalt des Kastens „Hier“ nach Wichtigkeit: Ort und Ziele
// (immer), Zeit und Welt, Zeichenerklärung, Aktionen (immer ganz).
func hereParts(g *game.Game, w int, st sty) (core, info, legend, acts []string) {
	c := g.W.At(g.S.Pos.X, g.S.Pos.Y)
	t := func(s string) string { return ansi.Truncate(s, w, "…") }
	// wr: umbrechen statt abschneiden, Folgezeilen eingerückt
	wr := func(style lipgloss.Style, s string) []string {
		if lipgloss.Width(s) <= w {
			return []string{style.Render(s)}
		}
		ls := wrap(s, max(4, w-2))
		for i, l := range ls {
			if i > 0 {
				l = "  " + l
			}
			ls[i] = style.Render(t(l))
		}
		return ls
	}
	out := []string{st.accent.Render(t(BiomeName(c.Biome)))}
	if i := g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y); i >= 0 {
		pl := g.W.Places[i]
		if lipgloss.Width(pl.Name+" · "+KindName(pl.Kind)) <= w {
			out[0] = st.gold.Render(pl.Name) + st.muted.Render(" · "+KindName(pl.Kind))
		} else {
			out = append(wr(st.gold, pl.Name), st.muted.Render(t(KindName(pl.Kind))))
		}
		out = append(out, st.text.Render(t(BiomeName(c.Biome))))
	} else if i, d := g.W.Nearest(g.S.Pos.X, g.S.Pos.Y); i >= 0 && g.Found(i) {
		out = append(out, wr(st.muted, fmt.Sprintf(i18n.T("%s bis %s"), fields(d), g.W.Places[i].Name))...)
	}
	if !g.NeedsHero() {
		gold := storyFg.fg().UnsetBackground()
		for i, l := range wrap(StoryGoalText(g), w-2) {
			pre := "  "
			if i == 0 {
				pre = gold.Render("◎ ")
			}
			out = append(out, pre+st.keys(st.muted, l))
		}
	}
	if !g.NeedsHero() && c.Biome != world.Mount {
		for _, d := range [8][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			if g.W.At(g.S.Pos.X+d[0], g.S.Pos.Y+d[1]).Biome == world.Mount {
				out = append(out, wr(st.gold, fmt.Sprintf(i18n.T("Gebirge daneben: Aufstieg %d %%"), dice.Chance(g.ClimbBonus(), game.ClimbDC, dice.Plain)))...)
				if g.S.Hero.HP <= game.ClimbMaxDamage {
					out = append(out, wr(st.danger, i18n.T("Ein Sturz könnte tödlich sein"))...)
				}
				break
			}
		}
	}
	if g.Frozen(g.S.Pos.X, g.S.Pos.Y) {
		s := i18n.T("Im Frost: du kommst langsamer voran")
		if g.S.Light <= 0 {
			s = i18n.T("Im Frost: langsam, und ohne Fackel zehrt die Kälte")
		}
		out = append(out, wr(lipgloss.NewStyle().Foreground(lipgloss.Color(frostFg.hex())), s)...)
	}
	if z := g.HeroZone(); !g.NeedsHero() && !g.Deep() {
		if s := ZoneName(z) + " · " + zoneNote(z); z == game.ZoneWild || z == game.ZoneSafe {
			out = append(out, wr(st.muted, s)...)
		} else {
			out = append(out, wr(dangerStyle(z), s)...)
		}
	}
	if l, d := roamLine(g); l != "" {
		out = append(out, wr(dangerStyle(d), l)...)
	}
	if l, d := trackLine(g); l != "" {
		out = append(out, wr(dangerStyle(d), l)...)
	}
	if l := graveLine(g); l != "" {
		out = append(out, wr(st.muted, l)...)
	}
	if i := g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y); !g.NeedsHero() && g.CryptDepth(i) > 0 {
		if g.AbyssHere(i) {
			out = append(out, wr(st.gold, fmt.Sprintf(i18n.T("> Hinab in den Abgrund, ab Ebene %d"), g.S.World.Abyss.Rope+1))...)
			if w >= SpriteCols {
				out = append(out, spriteLines("x/abgrund", st.base)...)
			}
		} else if g.Deep() {
			out = append(out, wr(st.gold, fmt.Sprintf(i18n.T("> Hinab in den Schacht, ab Ebene %d"), g.Anchor()+1))...)
		} else {
			out = append(out, wr(st.gold, fmt.Sprintf(i18n.T("> Gewölbe betreten (%d Ebenen)"), g.CryptDepth(i)))...)
		}
		if b, ok := g.BossOf(i); ok && g.BossDown(i) {
			out = append(out, wr(st.ok, fmt.Sprintf(i18n.T("%s ist besiegt"), b.Name.S()))...)
		} else if ok && containsInt(g.S.World.BossSeen, i) {
			d := g.Danger(b.Level, true)
			out = append(out, wr(dangerStyle(d), bossLine(b)+" · "+dangerName(d))...)
		}
	}
	if i := g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y); !g.NeedsHero() && g.PlaceFaction(i) != "" {
		f := g.PlaceFaction(i)
		tier := game.RepTier(g.Rep(f))
		if lipgloss.Width(FactionName(f)+" · "+TierName(tier)) <= w {
			out = append(out, st.muted.Render(FactionName(f)+" · ")+tierStyle(tier, st).Render(TierName(tier)))
		} else {
			out = append(out, wr(st.muted, FactionName(f))...)
			out = append(out, tierStyle(tier, st).Render(t("  "+TierName(tier))))
		}
		out = append(out, taleHere(g, i, w, st)...)
		if g.FrozenPlace(i) {
			out = append(out, wr(frostFg.fg().UnsetBackground(), i18n.T("Alles unter Eis, niemand macht auf"))...)
		} else if g.Shunned(i) {
			out = append(out, wr(st.danger, i18n.T("Hier bist du nicht willkommen"))...)
		} else {
			if g.Deep() {
				out = append(out, st.keyRows(st.gold, i18n.T("e Händler"), w)...)
			} else {
				out = append(out, st.keyRows(st.gold, i18n.T("e Händler · q Aufträge"), w)...)
			}
			if !g.RitualDone(i) {
				out = append(out, st.keyRows(st.gold, fmt.Sprintf(i18n.T("s Salz teilen (%d)"), g.RitualCost()), w)...)
			}
		}
	}
	if g.AtCamp() {
		out = append(out, wr(st.gold, i18n.T("Dein Lager"))...)
		if n := g.GardenReady(); n > 0 {
			out = append(out, wr(st.ok, fmt.Sprintf(i18n.T("Reife Ernten: %d"), n))...)
		}
		out = append(out, st.keyRows(st.gold, i18n.T("Enter schlafen · Z Lager"), w)...)
	}
	if !g.AtCamp() {
		out = append(out, spotHere(g, w, st)...)
	}
	if _, open := g.PendingFate(); open {
		out = append(out, st.keyRows(st.gold, i18n.T("q Entscheidung offen"), w)...)
	}
	if !g.NeedsHero() && len(g.S.Quests) > 0 {
		q := g.S.Quests[0]
		out = append(out, wr(st.accent, "! "+QuestName(g, q))...)
		for _, l := range wrap(questState(g, q), max(4, w-2)) {
			out = append(out, st.muted.Render("  "+l))
		}
	}
	core = out
	info = append(info, "")
	info = append(info, wr(st.text, clock(g))...)
	if !g.NeedsHero() {
		info = append(info, dayStrip(g, w))
		info = append(info, wr(st.muted, dayLeft(g))...)
	}
	info = append(info, wr(st.muted, fmt.Sprintf(i18n.T("Schritt %d Min. · Sicht %d"), g.StepCost(c.Biome), g.SightRange()))...)
	info = append(info, wr(st.muted, fmt.Sprintf(i18n.T("Orte entdeckt: %d von %d"), len(g.S.World.Found), len(g.W.Places)))...)
	info = append(info, wr(st.muted, fmt.Sprintf(i18n.T("Welt: %s"), sizeName(g.W.Size)))...)
	if g.Night() {
		info = append(info, wr(st.danger, i18n.T("Nacht: Sicht kürzer"))...)
	}
	if g.LegendShown() {
		// Zeichen in denselben Farben wie auf der Karte
		row := func(glyph, text string) {
			for i, l := range wrap(text, max(4, w-2)) {
				pre := "  "
				if i == 0 {
					pre = glyph + " "
				}
				legend = append(legend, pre+st.text.Render(t(l)))
			}
		}
		legend = []string{"", st.accent.Render(t(i18n.T("Zeichen"))) + st.keys(st.muted, i18n.T("  o einklappen"))}
		row(lipgloss.NewStyle().Foreground(lipgloss.Color(heroFg.hex())).Background(lipgloss.Color(heroBg.hex())).Bold(true).Render("@"), i18n.T("du"))
		for _, k := range []world.PlaceKind{world.Village, world.Town, world.Ruin, world.Tower, world.Shrine} {
			row(placeColor(k).fg().Render(string(placeGlyph(k))), KindName(k))
		}
		row(trackFg.fg().Bold(true).Render("×"), i18n.T("Spuren: hier lauert etwas"))
		row(huntBg.mix(dangerFgs[3], 0.9).fg().Render("W"), i18n.T("Wesen: rot hinterlegt jagt es dich"))
		row(gameFg.fg().Render("Y•"), i18n.T("Reh, Hase: Wildfleisch"))
		row(looks[world.Plain].hi.mix(deadTint, 0.62).fg().Render("█"), i18n.T("Totenland, rötlich: Unland"))
		row(spotFg.fg().Bold(true).Render("▲"), i18n.T("Feuerstelle: hier kannst du kochen"))
		row(grandFg[game.StFire].fg().Bold(true).Render("◉"), i18n.T("besondere Stelle"))
		if g.S.Hero.Camp != nil {
			row(campFg.fg().Render("⌂"), i18n.T("dein Lager"))
		}
		if len(g.S.World.Pins) > 0 {
			row(pinFg.fg().Bold(true).Render("◆"), i18n.T("Wegmarke"))
		}
		if len(g.S.World.Graves) > 0 {
			row(graveFg.fg().Render("†"), i18n.T("Grab"))
		}
		if len(g.S.Quests) > 0 {
			row(st.gold.Render("!"), i18n.T("Ziel eines Auftrags"))
		}
	}
	return core, info, legend, actionLines(g, w, st)
}

// hereLines: Kasten „Hier“ mit h Zeilen. Die Aktionen stehen immer ganz
// unten und vollständig; fehlt Platz, fällt zuerst die Zeichenerklärung
// weg, dann Zeit und Welt (stehen auch oben), dann rücken die Aktionen
// in Zeilen zusammen.
func hereLines(g *game.Game, w, h int, st sty) []string {
	core, info, legend, acts := hereParts(g, w, st)
	if st.low {
		acts = nil
	}
	// Himmelsband mit Restzeit: bleibt, solange irgend Platz ist
	day := []string{"", dayStrip(g, w), st.muted.Render(ansi.Truncate(dayLeft(g), w, "…"))}
	need := func() int { return len(core) + len(info) + len(legend) + 1 + len(acts) }
	if need() > h {
		// lieber die Zeichen als Zeit und Welt (stehen auch oben)
		if len(core)+len(legend)+1+len(acts) <= h {
			info = nil
		} else {
			legend = nil
		}
	}
	if need() > h {
		info = nil
	}
	if rows := len(st.actionRows(g, w)); !st.low && len(core)+1+rows <= h && len(core)+len(legend)+1+rows > h {
		legend = nil // Namen der Aktionen sind wichtiger
	}
	if n := len(core) + len(legend); info == nil && !g.NeedsHero() {
		switch free := h - n - 1 - len(st.fitActions(g, n, w, h)); {
		case free >= len(day):
			info = day
		case free > 0:
			info = day[1:2] // nur das Band
		}
	}
	top := append(append(slices.Clone(core), info...), legend...)
	// Bild des nächsten Wesens oder der üblen Gegend unter dem Text; dafür
	// weichen die Angaben zu Schritt und Welt, das Himmelsband bleibt
	if pic := roamSprite(g, st.o.Alert != nil); pic != "" && !g.NeedsHero() && w >= SpriteCols && g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y) < 0 {
		for _, t := range [][]string{top, append(append(slices.Clone(core), day...), legend...)} {
			acts := len(st.fitActions(g, len(t), w, h))
			if rows := len(st.actionRows(g, w)); !st.low && acts < rows && len(core)+1+rows <= h {
				continue // das Bild darf die Namen der Aktionen nicht verdrängen
			}
			if acts > 0 {
				acts++ // Leerzeile davor
			}
			if h-len(t)-acts > SpriteRows {
				top = append(append(t, ""), spriteLines(pic, st.base)...)
				break
			}
		}
	}
	return st.withActions(g, top, w, h)
}

// actsLow: In breiten, nicht sehr hohen Fenstern reicht die Seitenleiste nicht
// für alle Namen; dann stehen die Aktionen unten rechts neben dem Protokoll.
// Hängt nur von der Größe ab, damit nichts springt.
func actsLow(w, h int) bool { return w >= 120 && h >= 30 && h < 53 }

// logRow: Protokoll, bei st.low mit den Aktionen daneben.
func logRow(g *game.Game, w, h int, st sty, o Options) []string {
	title := i18n.T("Protokoll · [ ] blättern")
	if !st.low {
		return frame(logLines(g, w-4, h, st), w-4, title, st, o)
	}
	const cw = 15
	acts := worldActions(g)
	cols := max(4, (len(acts)+h-1)/h)
	aw := cols*(cw+1) - 1
	rows := make([]string, h)
	for i, a := range acts {
		r, c := i%h, i/h // spaltenweise, so bleiben verwandte Tasten beisammen
		k := st.key.Render(a[0])
		cell := st.press(k+" "+st.text.Render(ansi.Truncate(a[1], max(1, cw-lipgloss.Width(k)-1), "…")), a[0])
		if c > 0 {
			rows[r] += strings.Repeat(" ", max(0, c*(cw+1)-lipgloss.Width(rows[r])))
		}
		rows[r] += cell
	}
	lw := w - aw - 4 - 1 - 4
	return joinH(frame(logLines(g, lw, h, st), lw, title, st, o), frame(rows, aw, i18n.T("Aktionen"), st, o), 1)
}

// fitActions: die ausführlichste Form der Aktionen, die unter n Zeilen passt.
func (st sty) fitActions(g *game.Game, n, w, h int) []string {
	if st.low {
		return nil
	}
	acts := actionLines(g, w, st)
	if n+1+len(acts) > h {
		acts = st.actionRows(g, w)
	}
	if n+1+len(acts) > h {
		acts = st.chipRows(g, w) // nur Knöpfe, Bedeutung in der Hilfe
	}
	return acts
}

// withActions: Inhalt oben, alle Aktionen unten verankert und vollständig.
// Wird es eng, rücken die Aktionen in Zeilen zusammen, dann bleiben nur
// die Knöpfe, zuletzt wird der Inhalt oben gekürzt.
func (st sty) withActions(g *game.Game, top []string, w, h int) []string {
	acts := st.fitActions(g, len(top), w, h)
	gap := 1
	if len(top)+1+len(acts) > h {
		gap = 0
		top = top[:min(len(top), max(0, h-len(acts)))]
	}
	out := top
	if free := h - len(out) - gap - len(acts); free > 0 {
		out = append(out, make([]string, free)...)
	}
	if gap > 0 {
		out = append(out, "")
	}
	return append(out, acts...)
}

// worldActions: alle Tasten der Gegend mit Bezeichnung, in Lesereihenfolge.
// Als ganze Liste übersetzt, damit kurze Wörter nicht mit anderen Stellen
// kollidieren.
func worldActions(g *game.Game) [][2]string {
	list := i18n.T("c Held · t Talente · i Inventar · z Zauberbuch · q Aufträge · r Ruf · g Geschichte · w Werkbank · K Kochen · G Geheimnisse · C Gefährte · Z Lager · a Ansprechen · F Fundbuch · B Bestiarium · L Lebenslauf · E Erfolge · T Erbtruhe · H Hallen · D Tageslauf · N Runde · I KI-Texte · V Ansicht · b Bilder · W Welten · m Übersicht · . Rasten · p Wegmarke · + Näher · - Weiter · o Legende · F1 Hilfe")
	if g.InCrypt() {
		// Gruft: Zoom passt sich selbst an, o klappt die Minikarte
		list = i18n.T("c Held · t Talente · i Inventar · z Zauberbuch · q Aufträge · r Ruf · g Geschichte · w Werkbank · K Kochen · G Geheimnisse · C Gefährte · a Ansprechen · F Fundbuch · B Bestiarium · L Lebenslauf · E Erfolge · T Erbtruhe · H Hallen · D Tageslauf · N Runde · I KI-Texte · V Ansicht · b Bilder · W Welten · m Übersicht · o Karte · . Rasten · F1 Hilfe")
	}
	if len(g.S.Hero.MutOffer) > 0 {
		list = i18n.T("M Mutation") + " · " + list
	}
	if g.S.After != nil {
		list = strings.Replace(list, " · F1 ", " · "+i18n.T("v Letzter Kampf")+" · F1 ", 1)
	}
	if g.S.UI.Tour > 0 {
		list += " · " + i18n.T("Esc Tipps aus")
	}
	var acts [][2]string
	for _, seg := range strings.Split(list, " · ") {
		k, rest, _ := strings.Cut(seg, " ")
		acts = append(acts, [2]string{k, rest})
	}
	return acts
}

// actionRows: Aktionen in Zeilen hintereinander (wenig Platz). Passt eine noch
// in eine der letzten Zeilen, rückt sie dort hinein.
func (st sty) actionRows(g *game.Game, w int) []string {
	var rows []string
	sep := st.muted.Render(" · ")
next:
	for _, a := range worldActions(g) {
		c := st.press(st.key.Render(a[0])+" "+st.muted.Render(a[1]), a[0])
		for i := max(0, len(rows)-6); i < len(rows); i++ {
			if lipgloss.Width(rows[i]+sep+c) <= w {
				rows[i] += sep + c
				continue next
			}
		}
		rows = append(rows, c)
	}
	return rows
}

// chipRows: alle Aktionen nur als Knöpfe, so dicht wie möglich.
func (st sty) chipRows(g *game.Game, w int) []string {
	var rows []string
	cur := ""
	for _, a := range worldActions(g) {
		c := st.key.Render(a[0])
		if cur != "" && lipgloss.Width(cur)+1+lipgloss.Width(c) > w {
			rows = append(rows, cur)
			cur = ""
		}
		if cur != "" {
			cur += " "
		}
		cur += c
	}
	return append(rows, cur)
}

// actionLines: Überschrift und alle Aktionen als Knöpfe in Spalten.
func actionLines(g *game.Game, w int, st sty) []string {
	acts := worldActions(g)
	cols := 1
	if w >= 28 {
		cols = 2
	}
	cw := (w - (cols - 1)) / cols
	out := []string{st.accent.Render(i18n.T("Aktionen"))}
	cell := func(a [2]string, cw int) string {
		k := st.key.Render(a[0])
		rest := max(1, cw-lipgloss.Width(k)-1)
		return st.press(k+" "+st.text.Render(ansi.Truncate(a[1], rest, "…")), a[0])
	}
	for i := 0; i < len(acts); i += cols {
		row := ""
		for j := range cols {
			if i+j >= len(acts) {
				break
			}
			c := cell(acts[i+j], cw)
			if j == 0 && i+1 >= len(acts) {
				c = cell(acts[i], w) // allein in der Zeile: volle Breite
			}
			if j < cols-1 && i+j+1 < len(acts) {
				c += strings.Repeat(" ", max(0, cw-lipgloss.Width(c)+1))
			}
			row += c
		}
		out = append(out, row)
	}
	return out
}

// ---------------------------------------------------------------- Übersicht

// knownArea: Ausschnitt der Welt mit allem, was der Held gesehen hat, und dem
// Hauptziel, mit etwas Rand (linke obere Ecke, Breite, Höhe).
func knownArea(g *game.Game) (x0, y0, w, h int) {
	x0, y0 = g.S.Pos.X, g.S.Pos.Y
	x1, y1 := x0, y0
	add := func(x, y int) {
		x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
	}
	for y := range g.W.H {
		for x := range g.W.W {
			if g.Seen(x, y) {
				add(x, y)
			}
		}
	}
	if p := g.StoryGoal(); !g.NeedsHero() && p >= 0 {
		add(g.W.Places[p].X, g.W.Places[p].Y)
	}
	const pad = 4
	x0, y0 = max(0, x0-pad), max(0, y0-pad)
	return x0, y0, min(g.W.W-1, x1+pad) - x0 + 1, min(g.W.H-1, y1+pad) - y0 + 1
}

func overview(g *game.Game, w, h int, p Palette, st sty, o Options) []string {
	side := 0
	if w >= 96 {
		side = min(36, w/4)
		w -= side + 1
	}
	ts := g.TravelTargets()
	iw, ih := max(1, w-2), max(1, h-3) // letzte Innenzeile: Legende
	if side == 0 {
		ih = max(1, ih-1) // schmal: das gewählte Ziel in einer Zeile
	}
	base := toRGB(p.Bg)
	// Maßstab: ganze Welt passt hinein, Halbblöcke = zwei Pixel je Zeichen
	// Gezeigt wird, was der Held kennt (dazu das Hauptziel), damit ein kleiner
	// bekannter Fleck nicht in einer leeren Karte verschwindet.
	x0, y0, kw, kh := knownArea(g)
	sx := float64(kw) / float64(iw)
	sy := float64(kh) / float64(ih*2)
	s := max(sx, sy, 0.5)
	pw, ph := int(float64(kw)/s), int(float64(kh)/s)
	ox, oy := (iw-pw)/2, (ih*2-ph)/2
	land := landColor(g, base)
	px := func(c, sub int) rgb {
		x, y := x0+int(math.Floor(float64(c-ox)*s)), y0+int(math.Floor(float64(sub-oy)*s))
		if !g.W.In(x, y) {
			return base
		}
		if !g.Seen(x, y) {
			return base.mix(rgb{0, 0, 0}, 0.25)
		}
		return land(x, y)
	}
	grid := make([][]mcell, ih)
	for r := range ih {
		grid[r] = make([]mcell, iw)
		for c := range iw {
			grid[r][c] = mcell{'▀', px(c, r*2), px(c, r*2+1), false}
		}
	}
	at := func(x, y int) (int, int) { return ox + int(float64(x-x0)/s), (oy + int(float64(y-y0)/s)) / 2 }
	for i, pl := range g.W.Places {
		if !g.Found(i) {
			continue
		}
		c, r := at(pl.X, pl.Y)
		if c < 0 || r < 0 || c >= iw || r >= ih {
			continue
		}
		grid[r][c] = mcell{placeGlyph(pl.Kind), placeFg(g, i), labelBg, true}
		label := []rune(" " + pl.Name + " ")
		if pl.Kind == world.Village && s > 2.5 {
			continue // Dörfer ohne Schild, sonst wird die Karte unlesbar
		}
		if c+1+len(label) <= iw {
			free := true
			for k := range label {
				if grid[r][c+1+k].ch != '▀' {
					free = false
				}
			}
			if free {
				for k, ch := range label {
					grid[r][c+1+k] = mcell{ch, placeFg(g, i), labelBg, true}
				}
			}
		}
	}
	for _, pn := range g.S.World.Pins {
		if c, r := at(pn.X, pn.Y); c >= 0 && r >= 0 && c < iw && r < ih && g.W.PlaceAt(pn.X, pn.Y) < 0 {
			grid[r][c] = mcell{'◆', pinFg, labelBg, true}
		}
	}
	if p := g.StoryGoal(); !g.NeedsHero() && p >= 0 {
		pl := g.W.Places[p]
		if c, r := at(pl.X, pl.Y); r >= 0 && r < ih && c > 0 && c < iw {
			if g.Found(p) {
				c--
			}
			grid[r][c] = mcell{'◎', storyFg, labelBg, true}
		}
	}
	if len(ts) > 0 { // gewähltes Ziel hervorheben
		t := ts[min(g.S.UI.Sel, len(ts)-1)]
		if c, r := at(t.P.X, t.P.Y); c >= 0 && r >= 0 && c < iw && r < ih {
			ch := '◆'
			if t.Place >= 0 {
				ch = placeGlyph(g.W.Places[t.Place].Kind)
			}
			grid[r][c] = mcell{ch, heroFg, targetBg, true}
			if c > 0 {
				grid[r][c-1] = mcell{'▸', heroFg, targetBg, true}
			}
		}
	}
	if c, r := at(g.S.Pos.X, g.S.Pos.Y); c >= 0 && r >= 0 && c < iw && r < ih {
		grid[r][c] = mcell{'@', heroFg, heroBg, true}
	}
	gr := Grid{Plane: "uebersicht", X0: x0, Y0: y0, CW: 1, CH: 1, Scale: s, OX: ox, OY: oy}
	rows := make([]string, 0, ih+1)
	if o.Scene != nil { // gemalte Karte, sie füllt auch den Rand
		if c := chartOf(g, float64(x0)-float64(ox)*s, float64(y0)-float64(oy)*s, s, iw, ih, base); c != nil {
			if plate := (Art{Chart: c, Cols: iw, Rows: ih}).lines(base); len(plate) == ih {
				rows = o.cells(charted(plate, grid), gr)
			}
		}
	}
	for r := len(rows); r < ih; r++ {
		var cw cellWriter
		for c, m := range grid[r] {
			if x, y := x0+int(math.Floor(float64(c-ox)*s)), y0+int(math.Floor(float64(2*r+1-oy)*s)); m.ch == '▀' && Board() {
				ch, fg := ' ', rgb{}
				if g.W.In(x, y) && g.Seen(x, y) {
					_, ch, fg = cellColors(g.W.At(x, y))
				}
				cw.field(ch, fg, m.fg, false)
				continue
			}
			cw.put(m.ch, m.fg, m.bg, m.bold)
		}
		rows = append(rows, o.cell(cw.String(), gr, r))
	}
	// Legende: Farbfeld + Name, Farbe nie allein
	var lg cellWriter
	if !g.NeedsHero() && g.StoryGoal() >= 0 {
		lg.text("◎", storyFg, base, true)
		lg.text(" "+i18n.T("Hauptziel")+"  ", toRGB(p.Muted), base, false)
	}
	if g.Tale() == game.TaleWinter {
		lg.text("█", frostTint(looks[world.Plain].hi), base, false)
		lg.text(" "+i18n.T("Frost")+"  ", toRGB(p.Muted), base, false)
	}
	for _, z := range []int{game.ZoneBad, game.ZoneDead} {
		if !g.NeedsHero() && !g.Deep() {
			lg.text("█", legendInk(zoneTint(looks[world.Plain].hi, z), -1-z), base, false)
			lg.text(" "+ZoneName(z)+"  ", toRGB(p.Muted), base, false)
		}
	}
	for _, b := range []world.Biome{world.Forest, world.Plain, world.Steppe, world.Swamp, world.Hill, world.Mount, world.Snow, world.Sand, world.Water} {
		if lg.n+3+len([]rune(BiomeName(b))) > iw {
			break
		}
		hue := legendInk(looks[b].hi, int(b))
		if b == world.Forest && Board() && o.Scene != nil && g.Season() == game.Autumn {
			hue = hexc("#f06828")
		}
		lg.text("█", hue, base, false)
		lg.text(" "+BiomeName(b)+"  ", toRGB(p.Muted), base, false)
	}
	rows = append(rows, lg.String())
	title := fmt.Sprintf(i18n.T("Übersicht · %s · m oder Esc zurück"), sizeName(g.W.Size))
	if side == 0 {
		line := i18n.T("Noch kein Ziel entdeckt.")
		if len(ts) > 0 {
			t := ts[min(g.S.UI.Sel, len(ts)-1)]
			info, _ := travelInfo(g, t)
			line = targetName(g, t) + ": " + info + " · " + i18n.T("↑↓ Ziel · Enter reisen")
		}
		rows = append(rows, ansi.Truncate(st.keys(st.text, line), iw, "…"))
		return tightFrame(rows, iw, title, st, o)
	}
	return joinH(tightFrame(rows, iw, title, st, o), frame(travelLines(g, side-4, h-2, st, o), side-4, i18n.T("Reiseziele"), st, o), 1)
}

// ---------------------------------------------------------------- Protokoll

func kindArg(e game.Entry) string { return KindName(world.PlaceKind(e.Arg2)) }

func entryText(e game.Entry) string {
	switch e.Kind {
	case game.EvStart:
		if e.Arg == "" {
			return i18n.T("Die Welt erwacht. Irgendwo hier beginnt eine Geschichte.")
		}
		return fmt.Sprintf(i18n.T("Die Welt erwacht. Dein Weg beginnt in %s."), e.Arg)
	case game.EvArrive:
		return fmt.Sprintf(i18n.T("Du erreichst %s (%s)."), e.Arg, kindArg(e))
	case game.EvDiscover:
		return fmt.Sprintf(i18n.T("In der Ferne: %s (%s)."), e.Arg, kindArg(e))
	case game.EvTravel:
		return fmt.Sprintf(i18n.T("Du reist los: %s (%s)."), travelArg(e.Arg), fieldsS(e.Arg2))
	case game.EvTravelNo:
		return fmt.Sprintf(i18n.T("Kein bekannter Weg: %s."), travelArg(e.Arg))
	case game.EvPin:
		return fmt.Sprintf(i18n.T("Wegmarke %s gesetzt."), e.Arg)
	case game.EvUnpin:
		return fmt.Sprintf(i18n.T("Wegmarke %s entfernt."), e.Arg)
	case game.EvPinFull:
		return fmt.Sprintf(i18n.T("Mehr als %s Wegmarken merkst du dir nicht."), e.Arg)
	case game.EvBlocked:
		if b, ok := game.BiomeOfKey(e.Arg); ok {
			return fmt.Sprintf(i18n.T("%s: hier geht es nicht weiter."), BiomeName(b))
		}
	case game.EvEdge:
		return i18n.T("Hier endet die Welt.")
	case game.EvWait:
		return i18n.T("Du rastest eine Weile.")
	case game.EvDusk:
		return i18n.T("Es dämmert. Die Sicht wird kürzer.")
	case game.EvDawn:
		return i18n.T("Der Morgen graut.")
	case game.EvHero:
		return fmt.Sprintf(i18n.T("%s bricht auf."), e.Arg)
	case game.EvXP:
		if e.Arg2 == "riddle" {
			return fmt.Sprintf(i18n.T("+%s Erfahrung (%s)."), e.Arg, i18n.T("Rätsel"))
		}
		if e.Arg2 == game.EvWay {
			return fmt.Sprintf(i18n.T("+%s Erfahrung (%s)."), e.Arg, i18n.T("unterwegs"))
		}
		return fmt.Sprintf(i18n.T("+%s Erfahrung (%s)."), e.Arg, KindName(world.PlaceKind(e.Arg2)))
	case game.EvLevel:
		return fmt.Sprintf(i18n.T("Stufe %s erreicht! Lebenspunkte voll, vielleicht ein neuer Punkt (c, t)."), e.Arg)
	case game.EvClimbOK:
		return fmt.Sprintf(i18n.T("Aufstieg ins Gebirge geschafft (Wurf %s, Chance %s %%)."), e.Arg, e.Arg2)
	case game.EvClimbBad:
		return fmt.Sprintf(i18n.T("Abgerutscht (Wurf %s): %s Schaden und eine halbe Stunde verloren."), e.Arg, e.Arg2)
	case game.EvClimbWarn:
		return fmt.Sprintf(i18n.T("Nur noch %s Lebenspunkte: ein Sturz kann tödlich sein (Chance %s %%). Noch einmal in die Richtung, um es zu wagen."), e.Arg, e.Arg2)
	case game.EvDeath:
		return i18n.T("Du stirbst.")
	case game.EvWake:
		if e.Arg == "" {
			return i18n.T("Du kommst wieder zu dir.")
		}
		return fmt.Sprintf(i18n.T("Du kommst in %s wieder zu dir."), e.Arg)
	case game.EvGrave:
		return fmt.Sprintf(i18n.T("Das Grab von %s. Es ist leer."), e.Arg)
	case game.EvGraveSalt:
		return fmt.Sprintf(i18n.T("Am Grab von %s: %s Salz an dich genommen."), e.Arg, e.Arg2)
	case game.EvRetire:
		return fmt.Sprintf(i18n.T("%s setzt sich zur Ruhe."), e.Arg)
	case game.EvRetireNo:
		return i18n.T("Zur Ruhe setzen geht nur in einem Dorf oder einer Stadt.")
	case game.EvRewind:
		return fmt.Sprintf(i18n.T("Zurückgespult zu Tag %s."), e.Arg)
	case game.EvSynced:
		return fmt.Sprintf(i18n.T("Spielstand von %s übernommen."), e.Arg)
	}
	if e.Kind == game.EvTrophy {
		return fmt.Sprintf(i18n.T("Erfolg: %s (E)."), trophyName(e.Arg))
	}
	if e.Kind == game.EvMaster {
		return fmt.Sprintf(i18n.T("Du kennst jetzt jede Schwäche: %s (B)."), EnemyName(e.Arg))
	}
	if s := battleEntry(e); s != "" {
		return s
	}
	if s := lootEntry(e); s != "" {
		return s
	}
	if s := questEntry(e); s != "" {
		return s
	}
	if e.Kind == game.EvGamble {
		return fmt.Sprintf(i18n.T("Der Händler deckt auf: %s (%s Salz)."), itemArg(e.Arg), e.Arg2)
	}
	if s := parleyEntry(e); s != "" {
		return s
	}
	if s := cookEntry(e); s != "" {
		return s
	}
	if s := mutEntry(e); s != "" {
		return s
	}
	if s := hoardEntry(e); s != "" {
		return s
	}
	if s := shrineEntry(e); s != "" {
		return s
	}
	if s := abyssEntry(e); s != "" {
		return s
	}
	if s := palEntry(e); s != "" {
		return s
	}
	if s := riddleEntry(e); s != "" {
		return s
	}
	if s := voiceEntry(e); s != "" {
		return s
	}
	if s := traceEntry(e); s != "" {
		return s
	}
	if s := trekEntry(e); s != "" {
		return s
	}
	if s := wayEntry(e); s != "" {
		return s
	}
	if s := fateEntry(e); s != "" {
		return s
	}
	if s := stationEntry(e); s != "" {
		return s
	}
	if s := roamEntry(e); s != "" {
		return s
	}
	if s := roleEntry(e); s != "" {
		return s
	}
	if s := cryptEntry(e); s != "" {
		return s
	}
	if s := spellEntry(e); s != "" {
		return s
	}
	if s := storyEntry(e); s != "" {
		return s
	}
	if s := craftEntry(e); s != "" {
		return s
	}
	if s := townEntry(e); s != "" {
		return s
	}
	if s := livelyEntry(e); s != "" {
		return s
	}
	return "…"
}

func logLines(g *game.Game, w, h int, st sty) []string {
	n := len(g.S.Log)
	end := max(0, n-g.S.UI.LogScroll)
	from := max(0, end-h)
	var out []string
	for i := from; i < end; i++ {
		e := g.S.Log[i]
		stamp := fmt.Sprintf("%3d %02d:%02d ", e.Minute/(24*60)+1, e.Minute/60%24, e.Minute%60)
		// lange Meldungen umbrechen statt abschneiden
		for k, l := range wrap(entryText(e), max(1, w-len(stamp))) {
			pre := st.muted.Render(stamp)
			if k > 0 {
				pre = strings.Repeat(" ", len(stamp))
			}
			if e.Kind == game.EvMythic {
				out = append(out, pre+rainbow(l, st.base))
				continue
			}
			out = append(out, pre+st.keys(st.text, l))
		}
	}
	out = out[max(0, len(out)-h):]
	for len(out) < h {
		out = append(out, "")
	}
	return out
}

func helpBox(g *game.Game, w, h int, st sty, o Options) []string {
	rows := [][2]string{
		{"hjkl yubn", i18n.T("gehen (auch Pfeile, Ziffernblock)")},
		{". / 5", i18n.T("rasten (10 Minuten)")},
		{"m", i18n.T("Übersicht der ganzen Welt, dort ein Ziel wählen und mit Enter hinreisen")},
		{"p", i18n.T("Wegmarke auf dieses Feld setzen oder entfernen (auch ein Reiseziel)")},
		{"c", i18n.T("Heldenbogen, Attributpunkte ausgeben")},
		{"t", i18n.T("Talente lernen")},
		{"i", i18n.T("Inventar: anlegen, vergleichen, Tränke (auch im Kampf)")},
		{"e", i18n.T("in Dorf oder Stadt: Händler (kaufen, verkaufen, feilschen, reparieren)")},
		{"q", i18n.T("Aufträge: angenommene und, in einer Siedlung, der Anschlag")},
		{"r", i18n.T("Ruf bei den Fraktionen")},
		{"s", i18n.T("in einer Siedlung: Salz teilen (Ruf und ein Geheimnis, einmal je Woche)")},
		{"> <", i18n.T("an Ruine oder Turm: Gewölbe betreten, Treppen hinab und hinauf")},
		{"H", i18n.T("Hallen der Gefallenen: beendete Läufe")},
		{"z", i18n.T("Zauberbuch bzw. Kniffe: alle Zauber mit Reichweite, Kosten und Wirkung")},
		{"g", i18n.T("Geschichte: Akt, Hauptziel und alles, was du dafür tun kannst")},
		{"Enter", i18n.T("in Dorf oder Stadt: hineingehen, Leute ansprechen (Gerüchte, Dienste, die Geschichte)")},
		{"w", i18n.T("Werkbank: Rezepte, Sockel, Beutel, Runenworte; r geht zum nächsten Amboss oder Kessel")},
		{"f / Tab", i18n.T("im Kampf: Fernangriff oder Zauber auf das Ziel, Ziel wechseln")},
		{"w", i18n.T("im Kampf: nächsten Zauber auf f legen")},
		{"a", i18n.T("ansprechen: im Kampf zum Abzug überreden, sonst mit fast allem reden")},
		{"G", i18n.T("Geheimnisse: selbst nutzen oder an Barden und Hehler verkaufen")},
		{"C", i18n.T("Gefährte: Werte, Befehl, entlassen; anwerben beim Wirt. Im Kampf: Befehl wechseln")},
		{"Z", i18n.T("Reise und Lager: Reittier, Faltboot, eigenes Lager, Jahreszeit")},
		{"K", i18n.T("Kochen: am Feuer hält es vier Kämpfe, kalt nur zwei; r geht zum nächsten Feuer")},
		{"F", i18n.T("Fundbuch: Vitrine mit allen besonderen Stücken, über alle Helden hinweg")},
		{"B", i18n.T("Bestiarium: alle Wesen mit Bild, Schwächen und Werten; wer eine Art oft besiegt, wird zum Kenner")},
		{"L", i18n.T("Lebenslauf: die großen Augenblicke deines Helden als Zeitleiste")},
		{"E", i18n.T("Erfolge: Abzeichen über alle Helden hinweg, mit Fortschritt")},
		{"D", i18n.T("Tageslauf: jeden Tag dieselbe Welt und derselbe Held für alle, fünf Tage Zeit, Bestenliste")},
		{"N", i18n.T("Runde: mit Freunden spielen (gemeinsamer Ordner oder Flaschenpost), Geister, Steine und Pakete")},
		{"V", i18n.T("Ansicht: Zeichen in wenigen Farben oder gemalte Bilder")},
		{"b/Strg+B", i18n.T("Malstube: Bilder ansehen und von der eigenen Bild-KI neu malen lassen")},
		{"I", i18n.T("KI-Texte: freie Gespräche, Saga, Gefährte und Erzfeind (anfangs aus)")},
		{"T", i18n.T("Erbtruhe: Startstück wählen, in Siedlungen Stücke für den nächsten Helden hinterlegen")},
		{"v", i18n.T("letzter Kampf: Zahlen und Beute noch einmal ansehen")},
		{"R R", i18n.T("im Heldenbogen, in einer Siedlung: zur Ruhe setzen")},
		{"[ ]", i18n.T("im Protokoll blättern")},
		{"+ -", i18n.T("Karte größer, kleiner (auch Mausrad über der Karte)")},
		{"o", i18n.T("Zeichenerklärung ein- oder ausklappen (in der ersten Spielstunde von selbst offen)")},
		{"W", i18n.T("Welten: zwischen deinen Welten wechseln, jede bleibt gespeichert")},
		{"Strg+N", i18n.T("neue Welt (die jetzige bleibt unter W erhalten)")},
		{"F1 / ?", i18n.T("diese Hilfe")},
		{"Esc", i18n.T("eine Ebene zurück, nie ins Terminal")},
		{"F10", i18n.T("parken: sofort zurück ins Terminal, alles gespeichert")},
		{"F10 F10", i18n.T("zweimal schnell: Spiel schließen und Speicher freigeben")},
		{"Alt+R", i18n.T("Deimelis öffnen oder fortsetzen")},
	}
	notes := []string{
		i18n.T("Maus: ein Klick auf die Karte läuft dorthin (jede Taste hält an), Knöpfe im Bild drücken ihre Taste. Im Kampf zielt ein Klick auf einen Gegner, ein zweiter schießt oder zaubert, daneben schlägt er zu."),
		i18n.T("In Fenstern wählt ein Klick eine Zeile, ein Klick auf die gewählte wirkt wie Enter. Das Mausrad blättert, ein Rechtsklick geht zurück. Klick auf dich selbst: eintreten, Treppe nehmen oder warten."),
		i18n.T("Spuren (×): hier lauert etwas, im Kasten „Hier“ steht, wer. Auf Spuren kommt es dreimal so oft zum Kampf, und zwar mit ihm; wer sie meidet, kommt ruhiger durch. Sie sind jeden Tag frisch."),
		i18n.T("Gefahr: Farbe und Wort zeigen, wie stark ein Gegner für deine Stufe ist: grün leicht, gelb ebenbürtig, orange gefährlich, rot tödlich. Das gilt für Spuren, Gegner in Gewölben und das Ziel im Kampf."),
		i18n.T("Reisen: in der Übersicht ein entdecktes Ziel wählen (Tasten oder Klick, ein zweiter Klick reist). Die Reise dauert so lange wie das Gehen und hält an, sobald etwas passiert."),
		i18n.T("Wasser, tiefes Wasser und Schnee sind nicht begehbar. Wald und Moor kosten Zeit, Hügel und Gebirge zeigen weit."),
		i18n.T("Proben: W20 plus Bonus gegen eine Schwierigkeit. Die Chance steht vorher da, eine 20 gelingt immer, eine 1 nie."),
		i18n.T("Dörfer und Städte: ausruhen, Lebenspunkte voll. Neue Orte bringen Erfahrung."),
		i18n.T("Kampf: auf einen Gegner gehen greift an, über den Rand fliehen. Feuer entzündet Gras, Wasser trägt nur Schwimmer, Kälte friert es zu Eis, das alle trägt, Blitze springen durchs Wasser. Angesagte Angriffe (!!) treffen nur, wer stehen bleibt. Ein einzelner Treffer tötet nie aus mehr als halbem Leben."),
		i18n.T("Beute: Farbe, Zeichen und Wort zeigen die Seltenheit (· gewöhnlich ○ ungewöhnlich ◇ selten ◆ episch ♦ legendär ◉ einzigartig ◈ Set ◎ mythisch, in Regenbogenschrift). Ab episch ist ein Fund unbekannt, bis du ihn erkennst; Mythisches erkennt man sofort. Stärkere Gegner lassen Besseres fallen. ▲ und ▼ mit Prozent zeigen, ob sich das Anlegen lohnt."),
		i18n.T("Fraktionen: jede Siedlung gehört einer. Aufträge und geteiltes Salz bringen Ruf, erschlagene Mitglieder kosten ihn. Guter Ruf senkt die Preise, ab feindselig bleiben Laden und Herberge zu."),
		taleHelp(g),
		i18n.T("Gewölbe: Ruinen und Türme haben Ebenen mit Truhen und ganz unten einen Herrn, der Hilfe ruft, wenn es eng wird. Gegner sieht man nur im Fackelschein. Solange keiner im Licht steht, kommen beim Rasten (.) Leben und Kraft zurück, aber manchmal hört dich jemand. Wer den Endgegner der Geschichte besiegt, gewinnt den Lauf."),
		i18n.T("Siedlungen: Enter führt hinein. Wer Leute anspricht, hört Gerüchte über unbekannte Orte und Gewölbe (Probe auf Charisma, einmal am Tag je Person), erfährt etwas über die Geschichte und bekommt ihre Dienste: Zimmer und Würfeln beim Wirt, Amboss beim Schmied, Fibeln bei der Zauberlehrerin, Rat beim Gelehrten. Nachts sind nur Wache, Wirt, Barde und Hehler draußen."),
		i18n.T("Lebendige Welt: wer einen Helden erschlägt, bekommt einen Namen, wird stärker und taucht wieder auf; besiegt lässt er reiche Beute. Das Wetter wechselt alle sechs Stunden: Nebel kürzt die Sicht, Sturm und Nebel stören Fernangriffe, im Regen brennt kein Gras. Jede Woche ringen verfeindete Fraktionen miteinander; die Stärkeren haben bessere Preise. Nachts, im Nebel und in Wald und Moor gibt es öfter Hinterhalte: dann stehen die Gegner schon nah."),
		i18n.T("Handwerk: x im Inventar zerlegt in Werkstoffe und lehrt manchmal ein Rezept. Beim Rasten im Grünen findest du Heilkraut, Gegner lassen Werkstoffe, Herren Seelensplitter und Steine. Drei gleiche Steine ergeben die nächste Güte. Verbände, Wurfwaffen und Wetzsteine machst du überall."),
		i18n.T("Stellen: Ausrüstung, Sockel und Steine brauchen einen Amboss (Schmied), Heil- und Manatränke einen Kessel (Tempel), warmes Essen ein Feuer (Taverne, Lager, Feuerstellen ▲). Amboss und Kessel lassen sich im Lager bauen (Z). Besondere Stellen (◉) machen einmal je Woche etwas Besseres. In manchen Gewölben steht eine verlassene Schmiede: ein Werk, dann weckt der Lärm die Ebene."),
		i18n.T("Zauber: neue kommen mit dem Stufenaufstieg, aus Zauberrollen (Probe, eigene Schule; fremde Rollen wirken einmal) und Zauberfibeln (sicher). Kämpfer lernen statt Zaubern Kniffe, die Ausdauer kosten."),
		i18n.T("Tod: Nachsichtig und Normal wachen in der letzten Siedlung auf (Normal: Salz und Ausrüstung bleiben am Grab). Eisen beendet den Lauf."),
		i18n.T("Gespeichert wird nach jedem Zug. Die Prüfsumme bemerkt Bearbeiten der Datei, ist aber kein Kopierschutz."),
	}
	// Breite und Spalten nach Platz: breit = Tasten links, Erklärungen
	// rechts; schmal = untereinander. Text wird umbrochen, nie abgeschnitten.
	iw := max(10, min(w-4, 150))
	keyCol := func(width int) []string {
		var out []string
		for _, r := range rows {
			for k, l := range wrap(r[1], max(4, width-17)) {
				key := ""
				if k == 0 {
					key = r[0]
				}
				out = append(out, st.keyCell(key, 16)+st.keys(st.text, l))
			}
		}
		return out
	}
	noteCol := func(width int) []string {
		var out []string
		for i, n := range notes {
			if i > 0 {
				out = append(out, "")
			}
			for _, l := range wrap(n, width) {
				out = append(out, st.keys(st.muted, l))
			}
		}
		return out
	}
	var lines []string
	if iw >= 120 {
		left := (iw - 3) / 2
		lines = joinH(keyCol(left), noteCol(iw-left-3), 3)
	} else {
		lines = append(keyCol(iw), "")
		lines = append(lines, noteCol(iw)...)
		if len(lines) > h-2 { // eng: ohne Leerzeilen zwischen den Absätzen
			lines = slices.DeleteFunc(lines[:len(lines):len(lines)], func(l string) bool { return l == "" })
		}
	}
	// fester Inhalt: so hoch wie nötig, mehr nicht
	return frame(lines[:min(len(lines), max(0, h-2))], iw, i18n.T("Hilfe · Deimelis"), st, o)
}

// ---------------------------------------------------------------- Rahmen

func corners(o Options) (tl, tr, bl, br, hz, vt string) {
	tl, tr, bl, br, hz, vt = "╭", "╮", "╰", "╯", "─", "│"
	switch {
	case o.Plain:
		tl, tr, bl, br, hz, vt = "+", "+", "+", "+", "-", "|"
	case o.Square:
		tl, tr, bl, br = "┌", "┐", "└", "┘"
	}
	return
}

// frame: Rahmen mit Titel um Zeilen der Innenbreite iw (mit Innenabstand).
func frame(lines []string, iw int, title string, st sty, o Options) []string {
	tl, tr, bl, br, hz, vt := corners(o)
	t := ansi.Truncate(st.keys(st.accent, " "+title+" "), max(0, iw-1), "…")
	out := []string{st.border.Render(tl+hz) + t + st.border.Render(strings.Repeat(hz, max(0, iw+1-lipgloss.Width(t)))+tr)}
	for _, l := range lines {
		l = ansi.Truncate(l, iw, "")
		out = append(out, st.border.Render(vt+" ")+l+strings.Repeat(" ", max(0, iw-lipgloss.Width(l)))+st.border.Render(" "+vt))
	}
	return append(out, st.border.Render(bl+strings.Repeat(hz, iw+2)+br))
}

// tightFrame: Rahmen ohne Innenabstand (Karten bis an den Rand).
func tightFrame(lines []string, iw int, title string, st sty, o Options) []string {
	tl, tr, bl, br, hz, vt := corners(o)
	t := ansi.Truncate(st.keys(st.accent, " "+title+" "), max(0, iw-2), "…")
	out := []string{st.border.Render(tl+hz) + t + st.border.Render(strings.Repeat(hz, max(0, iw-1-lipgloss.Width(t)))+tr)}
	for _, l := range lines {
		l = ansi.Truncate(l, iw, "")
		out = append(out, st.border.Render(vt)+l+strings.Repeat(" ", max(0, iw-lipgloss.Width(l)))+st.border.Render(vt))
	}
	return append(out, st.border.Render(bl+strings.Repeat(hz, iw)+br))
}

func joinH(a, b []string, gap int) []string {
	wa := 0
	for _, l := range a {
		wa = max(wa, lipgloss.Width(l))
	}
	n := max(len(a), len(b))
	out := make([]string, n)
	for i := range n {
		var l, r string
		if i < len(a) {
			l = a[i]
		}
		if i < len(b) {
			r = b[i]
		}
		out[i] = l + strings.Repeat(" ", wa-lipgloss.Width(l)+gap) + r
	}
	return out
}

// dlgH: Außenhöhe der Spielfenster (Inventar, Händler, Hilfe …). Hängt nur
// von der Fenstergröße ab; auf großen Bildschirmen höchstens 46
// Zeilen, damit das Fenster nicht leer wirkt.
func dlgH(h int) int { return max(3, min(h, 34+min(12, max(0, h-40)/2))) }

// roomW: Innenbreite eines Fensters, das base Zeichen braucht. Auf großen
// Bildschirmen wächst es mit, der Rand mit der Karte dahinter bleibt.
func roomW(w, base int) int { return min(w-4, base+min(28, max(0, w-4-base-20)/3)) }

// place: Kasten mittig in w×h (waagrecht und senkrecht).
func place(box []string, w, h int) []string {
	bw := 0
	for _, l := range box {
		bw = max(bw, lipgloss.Width(l))
	}
	pad := strings.Repeat(" ", max(0, (w-bw)/2))
	out := make([]string, 0, h)
	for range max(0, (h-len(box))/2) {
		out = append(out, "")
	}
	for _, l := range box {
		out = append(out, pad+l)
	}
	return out
}

// steady: Inhalt auf genau n Zeilen, die Fußzeilen stehen unten. So bleibt
// ein Spielfenster gleich groß und an derselben Stelle, egal was gerade
// gewählt ist (wie Palette und F1 im Hauptprogramm). Zu langer Inhalt wird
// unten gekürzt, die Fußzeilen bleiben sichtbar.
func steady(body, foot []string, n int) []string {
	if n <= len(foot) {
		return append(body[:0:0], foot[max(0, len(foot)-max(n, 0)):]...)
	}
	room := n - len(foot)
	out := make([]string, 0, n)
	out = append(out, body[:min(len(body), room)]...)
	for len(out) < room {
		out = append(out, "")
	}
	return append(out, foot...)
}

// fit: genau h Zeilen, keine breiter als w.
func fit(lines []string, w, h int) string {
	out := make([]string, h)
	for i := range h {
		if i < len(lines) {
			out[i] = ansi.Truncate(lines[i], w, "")
		}
	}
	return strings.Join(out, "\n")
}

// trackLine: Spuren auf dem Feld oder daneben (Kasten „Hier“).
func trackLine(g *game.Game) (string, int) {
	if g.NeedsHero() {
		return "", 0
	}
	for _, d := range [9][2]int{{0, 0}, {1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
		if id := g.TrackEnemy(g.S.Pos.X+d[0], g.S.Pos.Y+d[1]); id != "" {
			e, _ := content.Get().Enemy(id)
			dg := g.Danger(e.Level, false)
			return fmt.Sprintf(i18n.T("× Spuren: %s"), e.Name.S()) + " · " + dangerName(dg), dg
		}
	}
	return "", 0
}
