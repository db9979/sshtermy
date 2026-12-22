package view

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Heldenfigur: groß im Heldenbogen, im Inventar und beim Erschaffen, als
// Gesicht im Rundgang. Rundherum stehen die neun Plätze der Ausrüstung.

// FigureCols, FigureRows: Größe der Figur in Zeichen.
const (
	FigureCols = content.FigureW
	FigureRows = content.FigureH / 2
)

// heroPic: Kennung für das Gesicht des eigenen Helden (kein Bild in bilder.json).
const heroPic = "held"

// kitLook: Figur mit der Startausrüstung der Klasse.
func kitLook(race string, cl content.Class) content.Look {
	l := content.Look{Race: race, Class: cl.ID}
	for _, id := range cl.Kit {
		b, _ := content.Get().Base(id)
		switch b.Slot {
		case content.SlotWeapon:
			l.Weapon = id
		case content.SlotOffhand:
			l.Offhand = id
		case content.SlotHead:
			l.Head = id
		case content.SlotBody:
			l.Body = id
		case content.SlotHands:
			l.Hands = id
		case content.SlotFeet:
			l.Feet = id
		}
	}
	l.Worn = true
	return l
}

// pixelRows: Ausschnitt einer Farbtafel als Halbblöcke.
func pixelRows(px [][]string, x0, y0, w, h int, base rgb) []string {
	col := func(x, y int) (rgb, bool) {
		if s := px[y][x]; s != "" {
			return hexc(s), true
		}
		return base, false
	}
	out := make([]string, 0, h/2)
	for y := y0; y < y0+h; y += 2 {
		var cw cellWriter
		for x := x0; x < x0+w; x++ {
			tc, tok := col(x, y)
			bc, bok := col(x, y+1)
			switch {
			case !tok && !bok:
				cw.put(' ', base, base, false)
			case !tok:
				cw.put('▄', bc, base, false)
			default:
				cw.put('▀', tc, bc, false)
			}
		}
		out = append(out, cw.String())
	}
	return out
}

// figureLines: ganze Figur.
func figureLines(l content.Look, base rgb) []string {
	if p := (Art{Look: &l, Cols: FigureCols, Rows: FigureRows}).lines(base); p != nil {
		return p
	}
	return pixelRows(content.Get().Figure(l), 0, 0, content.FigureW, content.FigureH, base)
}

// faceLines: Kopf und Schultern in der Größe der übrigen Pixelbilder.
func faceLines(l content.Look, base rgb) []string {
	if p := (Art{Look: &l, Face: true, Cols: SpriteCols, Rows: SpriteRows}).lines(base); p != nil {
		return p
	}
	return faceRows(content.Get().Figure(l), base)
}

// ghostLines: Gesicht eines Wiedergängers.
func ghostLines(l content.Look, base rgb) []string {
	if p := (Art{Look: &l, Face: true, Ghost: true, Cols: SpriteCols, Rows: SpriteRows}).lines(base); p != nil {
		return p
	}
	return faceRows(ghostly(l), base)
}

func faceRows(px [][]string, base rgb) []string {
	y0 := 2
	for y := range px { // kleine Völker stehen tiefer
		if strings.Join(px[y], "") != "" {
			y0 = max(y0, y)
			break
		}
	}
	return pixelRows(px, 6, y0, content.SpriteW, content.SpriteH, base)
}

// slotW: Breite eines Platzes im Diagramm, dollW: das ganze Diagramm.
const (
	slotW = 18
	dollW = 2*slotW + FigureCols
)

// dollSlots: Plätze links und rechts der Figur, von oben nach unten.
var dollSlots = [2][]int{
	{game.EqHead, game.EqBody, game.EqHands, game.EqWeapon, game.EqRing1},
	{game.EqNeck, game.EqOffhand, game.EqFeet, game.EqRing2},
}

// slotBox: ein Platz als Kästchen, Name des Platzes im Rahmen, darin das
// Stück in der Farbe seiner Seltenheit. Leere Plätze sind gestrichelt.
func slotBox(g *game.Game, slot int, on bool, st sty, o Options) []string {
	tl, tr, bl, br, hz, vt := corners(o)
	it := g.S.Hero.Equip[slot]
	line, body := st.muted, st.muted.Render(i18n.T("leer"))
	switch {
	case it != nil:
		line = rarityStyle(it.Rar, st)
		body = itemStyled(*it, shortName(*it, slotW-4), st)
	case slot == game.EqOffhand && g.S.Hero.TwoHanded():
		body = st.muted.Render(i18n.T("beide Hände"))
	case !o.Plain:
		hz, vt = "·", "┆"
	}
	name := SlotName(slot)
	if on {
		line, name = st.accent, "▶ "+name
	}
	fill := strings.Repeat(hz, max(0, slotW-4-lipgloss.Width(name)))
	head := line.Render(tl+hz) + line.Render(name) + line.Render(fill+hz+tr)
	return []string{head,
		line.Render(vt) + " " + body + strings.Repeat(" ", max(0, slotW-3-lipgloss.Width(body))) + line.Render(vt),
		line.Render(bl + strings.Repeat(hz, slotW-2) + br)}
}

// shortName: Name, der in n Zeichen passt; lange Namen nur mit dem
// Grundgegenstand (der volle Name steht in der Liste daneben).
func shortName(it game.Item, n int) string {
	if s := ItemName(it); lipgloss.Width(s) <= n {
		return s
	}
	return ansi.Truncate(it.BaseOf().Name.S(), n, "…")
}

// dollLines: Figur mit allen Plätzen; slot ist hervorgehoben (-1: keiner).
func dollLines(g *game.Game, slot int, st sty, o Options) []string {
	var cols [2][]string
	for i, slots := range dollSlots {
		for _, s := range slots {
			for _, l := range slotBox(g, s, s == slot, st, o) {
				cols[i] = append(cols[i], o.pick(l, game.PickSlot, s))
			}
		}
	}
	return joinH(joinH(cols[0], figureLines(g.S.Hero.Look(), st.base), 0), cols[1], 0)
}
