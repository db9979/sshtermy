package view

import (
	"strings"

	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Im eigenen Fenster malt eine Szene Karte, Gruft, Ort und Kampf (rpg/scene).
// Die Ansicht legt dafür nur Platzhalter in die Zellen (Options.Scene) und
// rechnet mit größeren Feldern; Rahmen, Seitenleiste und Klicks bleiben.

// sceneField: Zeichen je Feld für eine Fläche von iw×ih Zeichen, so dass
// etwa rows Felder übereinander passen. zoom 0 … 2 wie auf der Karte.
func sceneField(ih, rows, zoom int) (cw, ch int) {
	if Board() { // Zeichen brauchen zwei Zeilen, sonst erkennt man sie nicht
		ch = min(max((ih+rows/2)/rows-1, 2)+min(max(zoom, 0), 2), 6)
		if rows < 13 { // Gruft und Ort: etwas näher
			ch = min(max((ih+rows/2)/rows, 2), 4)
		}
		return fieldW(ch), ch
	}
	ch = min(max((ih+rows/2)/rows, 2), 4)
	switch {
	case zoom <= 0:
		ch = max(1, ch/2)
	case zoom >= 2:
		ch += max(1, ch/2)
	}
	return fieldW(ch), ch
}

// fieldW: Breite eines ch Zeilen hohen Feldes. Zeichen sind höher als breit
// (16 × 24 Punkte), gemalte Felder quadratisch.
func fieldW(ch int) int {
	if Board() {
		return max((ch*4+1)/3, 1)
	}
	return 2 * ch
}

// sceneMap: die Gegend als Szene.
func sceneMap(g *game.Game, iw, ih int, o Options) ([]string, Grid) {
	cw, ch := sceneField(ih, 13, g.S.UI.Zoom)
	if g.Deep() { // das Lager füllt das Fenster
		ch = max(ch, min(ih/9, iw/52))
		cw = fieldW(ch)
	}
	gr := Grid{Plane: "welt", X0: view0(g.S.Pos.X, max(1, iw/cw), g.W.W), Y0: view0(g.S.Pos.Y, max(1, ih/ch), g.W.H), CW: cw, CH: ch}
	return o.Scene(gr, iw, ih), gr
}

// sceneCrypt: die Gruft als Szene.
func sceneCrypt(g *game.Game, iw, ih int, o Options) ([]string, Grid) {
	cw, ch := sceneField(ih, 11, 1)
	p := g.S.Crypt.Pos
	gr := Grid{Plane: "gruft", X0: view0(p.X, max(1, iw/cw), game.CryptW), Y0: view0(p.Y, max(1, ih/ch), game.CryptH), CW: cw, CH: ch}
	return o.Scene(gr, iw, ih), gr
}

// sceneTown: der Ort als Szene, der Blick folgt dem Helden.
func sceneTown(g *game.Game, p *game.TownPlan, iw, ih int, o Options) []string {
	cw, ch := sceneField(ih, 11, 1)
	if p.House > 0 { // eine Stube füllt das Fenster
		ch = min(max(min(ih/p.H, iw/(2*p.W)), 2), 6)
		cw = fieldW(ch)
	}
	t, pad := g.S.Town, 0
	if n := iw / cw; p.House > 0 && n > p.W { // gerade Zahl leerer Felder, damit die Stube mittig steht
		full := iw
		iw = (n - (n-p.W)%2) * cw
		pad = (full - iw) / 2
	}
	gr := Grid{Plane: "ort", X0: view0(t.X, max(1, iw/cw), p.W), Y0: view0(t.Y, max(1, ih/ch), p.H), CW: cw, CH: ch}
	if p.House == 0 {
		gr.Y0 = townView(t.Y, max(1, ih/ch), p.H)
	}
	rows := o.cells(o.Scene(gr, iw, ih), gr)
	if pad > 0 {
		for i := range rows {
			rows[i] = strings.Repeat(" ", pad) + rows[i] + strings.Repeat(" ", pad)
		}
	}
	return rows
}

// roofRoom: so viele Felder über dem Rand bleiben zu sehen, damit die Dächer
// der obersten Häuser ganz im Bild sind.
const roofRoom = 3

// townView: oberste Zeile des Ausschnitts. Häuser ragen nach oben über
// ihren Grundriss hinaus, darum steht der Held etwas unter der Mitte.
func townView(y, n, total int) int {
	if total+roofRoom <= n {
		return -(n - total + roofRoom) / 2
	}
	return min(max(y-n*6/10, -roofRoom), total-n)
}

// sceneArena: das Kampffeld als Szene.
func sceneArena(o Options, z int) []string {
	gr := Grid{Plane: "kampf", CW: 2 * z, CH: z}
	return o.cells(o.Scene(gr, game.ArenaW*2*z, game.ArenaH*z), gr)
}

// BackGrid: Ausschnitt für die Szene hinter einem Fenster, so groß wie das
// ganze Bild (w × h Zeichen).
func BackGrid(g *game.Game, w, h int) Grid {
	var gr Grid
	o := Options{Scene: func(at Grid, _, _ int) []string { gr = at; return nil }}
	switch p := g.TownPlanNow(); {
	case g.S.Battle != nil:
		z := max(1, min(w/(2*game.ArenaW), h/game.ArenaH))
		gr = Grid{Plane: "kampf", CW: 2 * z, CH: z}
	case p != nil:
		sceneTown(g, p, w, h, o)
	case g.InCrypt():
		sceneCrypt(g, w, h, o)
	default:
		sceneMap(g, w, h, o)
	}
	return gr
}
