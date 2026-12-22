package game

import (
	"slices"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/dice"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Ereignisse unterwegs: ab und zu geschieht auf dem Weg etwas, das keine
// Klinge braucht. Man wählt, manchmal entscheidet eine Probe, und einiges
// holt den Helden Tage später wieder ein. Tödlich ist nichts davon.

const (
	ScrWay     = "weg"      // Ereignis: wählen, danach was geschieht (Side 1)
	ScrWayEcho = "wegfolge" // eine Folge holt den Helden ein

	EvWay      = "way"       // Arg: Ereignis, Arg2: Nummer der Wahl und „+“ oder „-“
	EvWayLater = "way_later" // ebenso

	wayGap    = 70 // Schritte Ruhe zwischen zwei Ereignissen
	wayChance = 3  // Prozent je Schritt danach
	maxWays   = 60
)

// WayDone: ein erlebtes Ereignis.
type WayDone struct {
	ID   string `json:"id"`
	Opt  int    `json:"opt"`
	Good bool   `json:"good,omitempty"`
	Due  int    `json:"due,omitempty"`  // ab diesem Tag kommt die Folge, 0 = keine
	Item string `json:"item,omitempty"` // was dabei gefunden wurde (Item.Key)
}

// Data: Inhalt zum Ereignis und was geschah.
func (w WayDone) Data() (content.Way, content.WayOption, content.WayTurn, bool) {
	d, ok := content.Get().Way(w.ID)
	if !ok || w.Opt < 0 || w.Opt >= len(d.Opts) {
		return content.Way{}, content.WayOption{}, content.WayTurn{}, false
	}
	o := d.Opts[w.Opt]
	if !w.Good && o.Bad != nil {
		return d, o, *o.Bad, true
	}
	return d, o, o.Good, true
}

// WayXP: Erfahrung in Einheiten auf der Stufe des Helden; drei Einheiten
// sind weniger als ein ebenbürtiger Gegner.
func (g *Game) WayXP(units int) int {
	l := g.S.Hero.Level
	return units * (4 + l*(l+4))
}

// WayNow: das offene Ereignis.
func (g *Game) WayNow() (content.Way, bool) { return content.Get().Way(g.S.Way) }

// WayLast: das jüngste Ereignis mit seiner Wahl.
func (g *Game) WayLast() (WayDone, bool) {
	if len(g.S.Ways) == 0 {
		return WayDone{}, false
	}
	return g.S.Ways[len(g.S.Ways)-1], true
}

// WayOdds: Chance der Probe in Prozent (100: keine Probe).
func (g *Game) WayOdds(o content.WayOption) int {
	if o.Test == nil {
		return 100
	}
	return dice.Chance(g.wayBonus(o), o.Test.DC, dice.Plain)
}

func (g *Game) wayBonus(o content.WayOption) int {
	h := &g.S.Hero
	return h.mod(o.Test.Attr) + h.Effect("all_checks")
}

// WayAfford: reicht das Salz für diese Möglichkeit?
func (g *Game) WayAfford(o content.WayOption) bool { return g.S.Hero.Salt >= g.FateSalt(o.Cost) }

// wayStep: nach einem Schritt im Freien, vielleicht geschieht etwas.
func (g *Game) wayStep(b world.Biome) bool {
	if g.S.UI.Screen != "" || g.S.Battle != nil || g.Deep() || b == world.Water || g.HeroZone() > ZoneWild ||
		g.S.Calm > 2*calmAfter || g.S.UI.Tour > 0 && g.S.UI.Tour <= TourFight {
		return false
	}
	if g.wayEcho() {
		return true
	}
	at := g.S.Hero.Stats.Steps
	if g.S.WayAt > at { // neuer Held
		g.S.WayAt = 0
	}
	r := g.leadRng(0x3a71)
	if at < g.S.WayAt+wayGap || pick(r, 100) >= wayChance {
		return false
	}
	// zuerst, was dieser Held am längsten nicht erlebt hat
	var best []string
	low := maxWays + 1
	for _, w := range content.Get().Ways {
		if !w.Fits(wildKey(b), g.Night()) {
			continue
		}
		last := 0
		for i, d := range g.S.Ways {
			if d.ID == w.ID {
				last = i + 1
			}
		}
		if last < low {
			best, low = nil, last
		}
		if last == low {
			best = append(best, w.ID)
		}
	}
	if len(best) == 0 {
		return false
	}
	g.S.WayAt, g.S.Way = at, best[pick(r, len(best))]
	g.S.UI.Screen, g.S.UI.Sel, g.S.UI.Side = ScrWay, 0, 0
	return true
}

// wayChoose: Möglichkeit opt des offenen Ereignisses.
func (g *Game) wayChoose(opt int) bool {
	d, ok := g.WayNow()
	if !ok || opt < 0 || opt >= len(d.Opts) || !g.WayAfford(d.Opts[opt]) {
		return false
	}
	o := d.Opts[opt]
	g.S.Hero.Salt -= g.FateSalt(o.Cost)
	w := WayDone{ID: d.ID, Opt: opt, Good: true}
	if o.Test != nil {
		w.Good = g.check(g.wayBonus(o), o.Test.DC, dice.Plain).OK
	}
	if o.Later != nil && w.Good {
		w.Due = g.Day() + fateMin + pick(g.leadRng(0x3a72), fateSpan)
	}
	g.logWay(EvWay, w)
	_, _, turn, _ := w.Data()
	g.wayTurn(turn, &w)
	g.S.Way = ""
	g.S.Ways = append(g.S.Ways, w)
	if len(g.S.Ways) > maxWays {
		g.S.Ways = slices.Delete(g.S.Ways, 0, len(g.S.Ways)-maxWays)
	}
	g.S.UI.Side, g.S.UI.Sel = 1, 0
	g.pass(20)
	return true
}

func (g *Game) logWay(kind string, w WayDone) {
	sign := "-"
	if w.Good {
		sign = "+"
	}
	g.log(kind, w.ID, strconv.Itoa(w.Opt)+sign)
}

// wayTurn: Wirkung eintreten lassen (Kämpfe beginnen erst danach).
func (g *Game) wayTurn(o content.WayTurn, w *WayDone) {
	h := &g.S.Hero
	h.Salt = max(0, h.Salt+g.FateSalt(o.Salt))
	h.HP = min(max(1, h.HP+h.MaxHP()*o.HP/100), max(h.HP, h.MaxHP()))
	res, most := &h.MP, h.MaxMP()
	if most == 0 { // ohne Mana zählt die Ausdauer
		res, most = &h.SP, h.MaxSP()
	}
	*res = min(max(0, *res+most*o.MP/100), max(*res, most))
	for _, r := range o.Rep {
		g.addRep(r.F, r.N)
	}
	if o.Item > 0 {
		it := rollItem(g.leadRng(0x3a73), h.Level+1, content.RarUncommon+o.Item-1, content.RarSet)
		w.Item = it.Key()
		g.gain(it)
	}
	for range o.N {
		g.gain(newItem(o.Give, content.RarCommon, 1))
	}
	if o.Secret {
		g.tellPlace()
	}
	if o.XP > 0 {
		g.xp(int64(g.WayXP(o.XP)), EvWay)
	}
}

// wayEcho: höchstens eine fällige Folge.
func (g *Game) wayEcho() bool {
	h := &g.S.Hero
	for i, w := range g.S.Ways {
		_, o, _, ok := w.Data()
		if !ok || w.Due == 0 || g.Day() < w.Due || o.Later == nil {
			continue
		}
		if o.Later.Foes != "" && h.HP*3 < h.MaxHP()*2 {
			continue
		}
		w.Due, w.Item = 0, ""
		g.logWay(EvWayLater, w)
		g.wayTurn(*o.Later, &w)
		g.S.Ways = append(slices.Delete(g.S.Ways, i, i+1), w)
		g.S.UI.Screen, g.S.UI.Sel, g.S.UI.Side = ScrWayEcho, 0, 0
		return true
	}
	return false
}

func (g *Game) wayKey(k string) bool {
	ui := &g.S.UI
	d, open := g.WayNow()
	if ui.Screen == ScrWay && ui.Side == 0 && open {
		switch k {
		case "esc", "q": // weitergehen: es kommt nicht so bald wieder
			g.S.Way, ui.Screen, ui.Sel = "", "", 0
			return true
		case "up", "k":
			ui.Sel = max(0, ui.Sel-1)
			return true
		case "down", "j":
			ui.Sel = min(len(d.Opts)-1, ui.Sel+1)
			return true
		case "1", "2", "3":
			n := int(k[0] - '1')
			if n >= len(d.Opts) {
				return false
			}
			ui.Sel = n
			return true
		case "enter", "space":
			return g.wayChoose(min(max(ui.Sel, 0), len(d.Opts)-1))
		}
		return false
	}
	if k != "esc" && k != "enter" && k != "space" && k != "q" {
		return false
	}
	later := ui.Screen == ScrWayEcho
	ui.Screen, ui.Side = "", 0
	w, ok := g.WayLast()
	if !ok || g.S.Battle != nil {
		return true
	}
	_, o, turn, ok := w.Data()
	if later && o.Later != nil {
		turn = *o.Later
	}
	if ok && turn.Foes != "" {
		if cs := g.fateFoes(turn.Foes); len(cs) > 0 {
			g.wildBattle(wildKey(g.W.At(g.S.Pos.X, g.S.Pos.Y).Biome), cs[pick(g.rng, len(cs))], cs, false)
		}
	}
	return true
}

// sanitizeWays: nach dem Laden nur Bekanntes.
func (g *Game) sanitizeWays() {
	g.S.Ways = slices.DeleteFunc(g.S.Ways, func(w WayDone) bool { _, _, _, ok := w.Data(); return !ok })
	if len(g.S.Ways) > maxWays {
		g.S.Ways = g.S.Ways[len(g.S.Ways)-maxWays:]
	}
	if _, ok := g.WayNow(); !ok {
		g.S.Way = ""
	}
	if ui := &g.S.UI; ui.Screen == ScrWay && (ui.Side == 0) != (g.S.Way != "") || (ui.Screen == ScrWay && ui.Side == 1 || ui.Screen == ScrWayEcho) && len(g.S.Ways) == 0 {
		ui.Screen, ui.Side, g.S.Way = "", 0, ""
	}
}
