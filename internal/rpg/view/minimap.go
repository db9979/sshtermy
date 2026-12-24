package view

import (
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Minikarte der Gruft: die ganze Ebene, soweit bekannt, in der oberen
// rechten Ecke der Karte. Ein Zeichen sind 1×2 Felder, bei wenig Platz 2×4.
// Steht der Held darunter, rückt sie in die untere Ecke.

// PlaneMini: die Minikarte für Mausklicks (Scale: Felder je Zeichen quer).
const PlaneMini = "gruftkarte"

var (
	cMiniWall = hexc("#5a5470")
	cMiniLit  = hexc("#d8c8a0")
	cMiniSeen = hexc("#8a7c66")
	cMiniFoe  = hexc("#f05a5a")
	cMiniUp   = hexc("#8ab8ff")
	cMiniMe   = hexc("#ffffff")
)

// miniMark: Zeichen, Farbe und Vorrang eines Feldes (Vorrang 0: nichts).
func miniMark(g *game.Game, x, y int) (ch rune, fg rgb, rank int) {
	c := g.S.Crypt
	if c.Pos.X == x && c.Pos.Y == y {
		return '@', cMiniMe, 9
	}
	if !g.CryptSeen(x, y) {
		return 0, rgb{}, 0
	}
	if i := g.MobAt(x, y); i >= 0 && g.CryptVisible(x, y) {
		if c.Mobs[i].Boss {
			return '♦', cBossFg, 8
		}
		return '●', cMiniFoe, 7
	}
	switch t := g.CryptAt(x, y); t {
	case game.CUp:
		return '<', cMiniUp, 6
	case game.CWall, game.CFloor, game.CBones:
	case game.CShrine, game.CRiddle, game.CForge, game.CPlinth:
		ch, fg, _, _ = cryptCell(t)
		if t == game.CShrine && g.ShrineUsed() || t == game.CRiddle && g.RiddleDone() || t == game.CForge && g.ForgeUsed() || t == game.CPlinth && g.HoardDone() {
			return 0, rgb{}, 0
		}
		return ch, fg, 4
	default:
		ch, fg, _, _ = cryptCell(t)
		return ch, fg, 5
	}
	return 0, rgb{}, 0
}

// miniCrypt: die Ebene mit k Feldern je Zeichen quer und 2k hoch.
func miniCrypt(g *game.Game, k int, base rgb) []string {
	dark := base.scale(0.55)
	wall, seen, light := cMiniWall, cMiniSeen, cMiniLit
	if Board() {
		wall, seen, light = inkFaint, hexc("#4c8f8a"), hexc("#b0c8c0")
	}
	ground := func(x0, y0 int) rgb { // k×k Felder
		col, rank := dark, 0
		for y := y0; y < y0+k; y++ {
			for x := x0; x < x0+k; x++ {
				switch {
				case !g.CryptSeen(x, y):
				case g.CryptAt(x, y) == game.CWall:
					if rank < 1 {
						col, rank = dark.mix(wall, 0.6), 1
					}
				case g.CryptVisible(x, y):
					col, rank = light, 3
				case rank < 2:
					col, rank = seen, 2
				}
			}
		}
		return col
	}
	h := (game.CryptH + 2*k - 1) / (2 * k)
	out := make([]string, h)
	for r := range h {
		var w cellWriter
		for c := range game.CryptW / k {
			top, low := ground(c*k, r*2*k), ground(c*k, r*2*k+k)
			ch, fg, best := '▀', top, 0
			for y := r * 2 * k; y < (r+1)*2*k; y++ {
				for x := c * k; x < (c+1)*k; x++ {
					if q, f, rank := miniMark(g, x, y); rank > best {
						ch, fg, best = q, f, rank
					}
				}
			}
			if best > 0 {
				w.put(ch, fg, base.scale(0.8), true)
				continue
			}
			w.put(ch, fg, low, false)
		}
		out[r] = w.String()
	}
	return out
}

// withMini legt die Minikarte über die Karte rows (iw Zeichen breit) und
// macht beides anklickbar.
func withMini(g *game.Game, rows []string, iw int, gr Grid, st sty, o Options) []string {
	k := 1
	switch ih := len(rows); {
	case g.S.UI.NoMini || iw < 60 || ih < 16:
		return o.cells(rows, gr)
	case iw < 110 || ih < 28:
		k = 2
	}
	mini := miniCrypt(g, k, st.base)
	for r := range mini {
		mini[r] = o.cell(mini[r], Grid{Plane: PlaneMini, CW: 1, CH: 1, Scale: float64(k)}, r)
	}
	if k == 1 {
		mini = append(mini, st.muted.Render(ansi.Truncate(i18n.T("@ Du  < zurück  > weiter  □ Truhe  ● Feind"), game.CryptW, "")))
	}
	box := tightFrame(mini, game.CryptW/k, i18n.T("Karte · o"), st, o)
	wide := game.CryptW/k + 2
	x, y := iw-wide-1, 0
	at := g.S.Crypt.Pos
	if hx, hy := (at.X-gr.X0+1)*gr.CW, (at.Y-gr.Y0-1)*gr.CH; hx > x-2 && hy < len(box)+1 {
		y = len(rows) - len(box)
	}
	for r := range rows {
		if r < y || r >= y+len(box) {
			rows[r] = o.cell(rows[r], gr, r)
			continue
		}
		left, right := ansi.Cut(rows[r], 0, x), ansi.Cut(rows[r], x+wide, iw)
		rows[r] = o.cell(left, gr, r) + "\x1b[0m" + box[r-y] + "\x1b[0m" + right
	}
	return rows
}

// MiniAt: bekanntes begehbares Feld unter Spalte dx, Zeile r der Minikarte.
func MiniAt(g *game.Game, gr Grid, dx, r int) (game.Point, bool) {
	k := max(1, int(gr.Scale))
	want := game.Point{X: dx*k + k/2, Y: r*2*k + k}
	best, bd := game.Point{}, 4*k
	for y := range game.CryptH {
		for x := range game.CryptW {
			p := game.Point{X: x, Y: y}
			if d := game.Dist(p, want); d < bd && g.CryptSeen(x, y) && g.CryptAt(x, y) != game.CWall {
				best, bd = p, d
			}
		}
	}
	return best, bd < 4*k
}

// VaultName: Name einer Art Gewölbe.
func VaultName(kind string) string {
	switch kind {
	case game.VaultCave:
		return i18n.T("Tropfsteinhöhle")
	case game.VaultMine:
		return i18n.T("Alter Stollen")
	case game.VaultCellar:
		return i18n.T("Kellergewölbe")
	case game.VaultIce:
		return i18n.T("Eisgruft")
	case game.VaultEmber:
		return i18n.T("Glutgrube")
	case game.VaultDwarf:
		return i18n.T("Zwergenhalle")
	case game.VaultBog:
		return i18n.T("Versunkene Gruft")
	case game.VaultBones:
		return i18n.T("Beinhaus")
	}
	return i18n.T("Alte Gruft")
}

// vaultNote: ein Satz dazu.
func vaultNote(kind string) string {
	switch kind {
	case game.VaultCave:
		return i18n.T("Wasser tropft, Pilze leuchten.")
	case game.VaultMine:
		return i18n.T("Balken ächzen über leeren Loren.")
	case game.VaultCellar:
		return i18n.T("Backstein, Fässer und faules Wasser.")
	case game.VaultIce:
		return i18n.T("Unter dem Eis liegt jemand.")
	case game.VaultEmber:
		return i18n.T("Der Fels glüht noch immer.")
	case game.VaultDwarf:
		return i18n.T("Säulen aus einer besseren Zeit.")
	case game.VaultBog:
		return i18n.T("Das Moor holt sich die Kammern.")
	case game.VaultBones:
		return i18n.T("Die Wände haben Gesichter.")
	}
	return i18n.T("Kalter Stein, alte Namen.")
}
