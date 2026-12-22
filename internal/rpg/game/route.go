package game

import "github.com/db9979/sshtermy/internal/rpg/world"

// Wege für die Maus: ein Klick auf ein Feld läuft dorthin.

// stepKeys: Richtung → Taste (wie hjkl yubn).
var stepKeys = map[Point]string{
	{X: -1}: "h", {X: 1}: "l", {Y: -1}: "k", {Y: 1}: "j",
	{X: -1, Y: -1}: "y", {X: 1, Y: -1}: "u", {X: -1, Y: 1}: "b", {X: 1, Y: 1}: "n",
}

// stepOrder: gerade Schritte zuerst, dann schräge (ruhigere Wege).
var stepOrder = []Point{{X: -1}, {X: 1}, {Y: -1}, {Y: 1}, {X: -1, Y: -1}, {X: 1, Y: -1}, {X: -1, Y: 1}, {X: 1, Y: 1}}

// RouteMax: längster Weg, den ein Klick plant.
const RouteMax = 400

// Plane: Ebene, auf der der Held gerade steht.
func (g *Game) Plane() string {
	switch {
	case g.S.Battle != nil:
		return "kampf"
	case g.InCrypt():
		return "gruft"
	case g.S.Town != nil:
		return "ort"
	}
	return "welt"
}

// Route: Weg zum Feld to auf der aktuellen Ebene als Richtungstasten.
// Nur bekannte, begehbare Felder; das Ziel selbst darf besetzt sein
// (Gegner, Person: der letzte Schritt greift an bzw. spricht an).
// Ins Gebirge führt ein Weg nur, wenn es das Ziel ist (Kletterprobe).
// nil: kein Weg oder schon da.
func (g *Game) Route(to Point) []string { return g.route(g.doorOf(to), RouteMax) }

func (g *Game) route(to Point, most int) []string {
	from, pass := g.routeRules(to)
	if pass == nil || from == to || !pass(to) {
		return nil
	}
	prev := map[Point]Point{from: from}
	queue := []Point{from}
	for len(queue) > 0 && len(prev) < 1<<18 {
		cur := queue[0]
		queue = queue[1:]
		if cur == to {
			break
		}
		for _, d := range stepOrder {
			n := Point{X: cur.X + d.X, Y: cur.Y + d.Y}
			if _, seen := prev[n]; seen || !pass(n) {
				continue
			}
			prev[n] = cur
			queue = append(queue, n)
		}
	}
	if _, ok := prev[to]; !ok {
		return nil
	}
	var keys []string
	for p := to; p != from; p = prev[p] {
		q := prev[p]
		keys = append(keys, stepKeys[Point{X: p.X - q.X, Y: p.Y - q.Y}])
	}
	if len(keys) > most {
		return nil
	}
	for i, j := 0, len(keys)-1; i < j; i, j = i+1, j-1 {
		keys[i], keys[j] = keys[j], keys[i]
	}
	return keys
}

// routeRules: Start und Begehbarkeit je Ebene.
func (g *Game) routeRules(to Point) (Point, func(Point) bool) {
	switch g.Plane() {
	case "kampf":
		b := g.S.Battle
		from := b.Units[0].pos()
		return from, func(p Point) bool {
			if p.X < 0 || p.Y < 0 || p.X >= ArenaW || p.Y >= ArenaH {
				return false
			}
			if i := b.UnitAt(p.X, p.Y); i >= 0 {
				return p == to && i > 0
			}
			t := b.At(p.X, p.Y)
			return Passable(t) && t != TOil && t != TSpore && (t != TFire || p == to) || p == to && (t == TKeg || t == TOil || t == TSpore)
		}
	case "gruft":
		c := g.S.Crypt
		return c.Pos, func(p Point) bool {
			if p.X < 0 || p.Y < 0 || p.X >= CryptW || p.Y >= CryptH || !g.CryptSeen(p.X, p.Y) {
				return false
			}
			if g.mobAt(p) >= 0 {
				return p == to
			}
			return g.CryptAt(p.X, p.Y) != CWall
		}
	case "ort":
		t := g.S.Town
		pl := g.TownPlanNow()
		if pl == nil {
			return Point{}, nil
		}
		return Point{X: t.X, Y: t.Y}, func(p Point) bool {
			if p.X < 0 || p.Y < 0 || p.X >= pl.W || p.Y >= pl.H {
				return false
			}
			if g.NPCAt(pl, p.X, p.Y) >= 0 {
				return p == to
			}
			switch t := pl.At(p.X, p.Y); {
			case t == OBoard, t == ODoor:
				return p == to // sonst ginge Fenster oder Tür unterwegs auf
			case walkable(t):
				return true
			case p == to: // Möbel ansehen
				_, ok := lookNotes[t]
				return ok || t == IChest
			}
			return false
		}
	}
	return g.S.Pos, func(p Point) bool {
		if !g.W.In(p.X, p.Y) || !g.Seen(p.X, p.Y) {
			return false
		}
		b := g.W.At(p.X, p.Y).Biome
		return g.canStep(p) && (b != world.Mount || p == to)
	}
}
