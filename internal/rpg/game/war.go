package game

import (
	"math/rand/v2"
	"slices"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/dice"
)

// „Krieg der drei Banner“: zwölf Siedlungen, drei Fraktionen. Man wählt ein
// Banner und nimmt den anderen Ort um Ort ab, im Kampf gegen die Besatzung
// oder mit Worten. Alle paar Tage schlagen die anderen zurück; eine
// befestigte Siedlung hält einen Angriff aus. Bei acht Bannern öffnet sich
// der Turm des Kriegstreibers, der an allen dreien verdient.

const (
	EvBanner    = "banner"    // Arg: Fraktion
	EvTaken     = "taken"     // Arg: Siedlung, Arg2: won bzw. talked
	EvParleyNo  = "parley_no" // Arg: Siedlung, heute kein Wort mehr
	EvLost      = "lost_town" // Arg: Siedlung, Arg2: Fraktion
	EvWallHeld  = "held_town" // Arg: Siedlung, Arg2: Fraktion (die Mauer hielt)
	EvFort      = "fort"      // Arg: Siedlung
	EvRaid      = "raid"      // Arg: Siedlung, Arg2: Fraktion (unter den anderen)
	EvWarOpen   = "war_open"  // der Turm ist offen
	EvGateWar   = "gate_war"  // Arg: Banner, Arg2: nötig
	EvSiege     = "siege"     // Arg: Siedlung
	WarNeed     = 8           // so viele Siedlungen öffnen den Turm
	warPlaces   = 12          // umkämpfte Siedlungen
	warTop      = 10          // Stufe der stärksten Besatzung
	warEvery    = 4           // Tage zwischen zwei Gegenschlägen
	WarAshes    = 14          // so viele Schlachten, und das Land ist Asche
	garrisonMax = 3           // Zahl der Verteidiger
)

// Banners: die drei Fraktionen im Krieg.
var Banners = []string{"salzgilde", "grauer_orden", "haintreue"}

var garrisons = map[string]string{"salzgilde": "gildensoeldner", "grauer_orden": "ordenswache", "haintreue": "hainwaechter"}

// War: Stand des Krieges.
type War struct {
	Own     []string `json:"own"`               // Besitzer je Siedlung (Reihenfolge von WarPlaces)
	Forts   []bool   `json:"forts"`             // befestigt
	Next    int      `json:"next,omitempty"`    // Tag des nächsten Gegenschlags
	Moves   int      `json:"moves,omitempty"`   // Gegenschläge bisher
	Talks   int      `json:"talks,omitempty"`   // mit Worten gewonnen
	Battles int      `json:"battles,omitempty"` // Schlachten um Siedlungen, eigene und fremde
	Open    bool     `json:"open,omitempty"`    // Turm offen
}

// War: der Krieg dieses Laufs (nil: andere Geschichte).
func (g *Game) War() *War {
	if g.Tale() != TaleWar {
		return nil
	}
	return g.S.World.Story.War
}

// WarPlaces: die umkämpften Siedlungen, die nächste zum Start zuerst.
func (g *Game) WarPlaces() []int {
	if g.warList == nil {
		ss := g.settlements()
		slices.SortStableFunc(ss, func(a, b int) int { return g.startDist(a) - g.startDist(b) })
		g.warList = ss[:min(warPlaces, len(ss))]
	}
	return g.warList
}

// WarGoal: so viele Banner braucht es (in kleinen Welten zwei Drittel).
func (g *Game) WarGoal() int { return min(WarNeed, (len(g.WarPlaces())*2+2)/3) }

func (g *Game) beginWar() {
	st := &g.S.World.Story
	ps := g.WarPlaces()
	w := &War{Own: make([]string, len(ps)), Forts: make([]bool, len(ps))}
	// reihum verteilt, damit jedes Banner nahe und ferne Orte hat
	off := int(st.Roll % 3)
	for k := range ps {
		w.Own[k] = Banners[(k+off+k/3)%3]
	}
	st.War = w
	for _, i := range ps { // Heerkarte: alle umkämpften Orte sind bekannt
		if !g.Found(i) {
			g.S.World.Found = append(g.S.World.Found, i)
		}
	}
}

// Banner: Fraktion des Helden ("" vor der Wahl).
func (g *Game) Banner() string {
	if g.War() == nil {
		return ""
	}
	return g.S.World.Story.Side
}

// WarIndex: Platz der Siedlung in WarPlaces (−1: nicht umkämpft).
func (g *Game) WarIndex(place int) int {
	if g.War() == nil {
		return -1
	}
	return slices.Index(g.WarPlaces(), place)
}

// Held: Siedlungen unter dem Banner f.
func (g *Game) Held(f string) int {
	n := 0
	if w := g.War(); w != nil {
		for _, o := range w.Own {
			if o == f {
				n++
			}
		}
	}
	return n
}

// GarrisonLevel: Stufe der Besatzung an Platz k, von nah nach fern. Wer
// führt, dem stellen sie bessere Leute entgegen: jede Siedlung über dem
// eigenen Drittel zwei Stufen. Sonst stünde der Turm schon auf Stufe 5 offen
// und bis zu seinem Herrn (Stufe 11) fehlte jedes Ziel.
func (g *Game) GarrisonLevel(k int) int {
	n := len(g.WarPlaces())
	lead := g.Held(g.Banner()) - n/3
	return min(warTop, max(2+k*(warTop-2)/max(1, n-1), 2+2*lead))
}

// garrisonN: Zahl der Verteidiger, mit Befestigung einer mehr.
func (g *Game) garrisonN(k int) int {
	n := 1
	if g.GarrisonLevel(k) >= 4 {
		n = 2
	}
	if g.War().Forts[k] {
		n++
	}
	return min(n, garrisonMax)
}

// GarrisonN: Zahl der Verteidiger an Platz k (für die Anzeige).
func (g *Game) GarrisonN(k int) int { return g.garrisonN(k) }

// levelled: Werte einer Besatzung auf Stufe l.
func levelled(e content.Enemy, l int) content.Enemy {
	if l <= 0 {
		return e
	}
	e.Level = l
	e.HP = e.HP * (3 + 4*l) / 23 // Grundwerte gelten für Stufe 5
	e.Hit += (l - 5) / 2
	e.AC += (l - 5) / 3
	e.Dmg.Bonus += (l - 5) / 2
	if l >= 8 {
		e.Dmg.N++
		e.Dmg.Bonus -= 2
	}
	e.XP = int64(20 + 8*l*l)
	e.Salt = 4 + 2*l
	return e
}

// ChooseBanner: für ein Banner entscheiden, für immer.
func (g *Game) ChooseBanner(f string) bool {
	w := g.War()
	if w == nil || g.Banner() != "" || !slices.Contains(Banners, f) {
		return false
	}
	g.S.World.Story.Side = f
	w.Next = g.Day() + warEvery
	g.addRep(f, 25)
	for _, o := range Banners {
		if o != f {
			g.addRep(o, -5)
		}
	}
	g.log(EvBanner, f, "")
	g.chronicle(EvBanner, f, g.S.Hero.Name)
	g.storyCheck()
	return true
}

// WarHere: Platz der umkämpften Siedlung, in der der Held steht (−1: keine).
func (g *Game) WarHere() int {
	if g.Banner() == "" || g.InBattle() {
		return -1
	}
	if i := g.settlementHere(); i >= 0 {
		return g.WarIndex(i)
	}
	return -1
}

// Storm: die Besatzung der Siedlung angreifen, in der man steht.
func (g *Game) Storm() bool {
	k := g.WarHere()
	if k < 0 || g.War().Own[k] == g.Banner() {
		return false
	}
	e, ok := content.Get().Enemy(garrisons[g.War().Own[k]])
	if !ok {
		return false
	}
	g.S.Town, g.S.UI.Screen = nil, ""
	g.log(EvSiege, g.W.Places[g.WarPlaces()[k]].Name, "")
	g.stormNext = g.GarrisonLevel(k)
	return g.battleWith("wiese", e, g.garrisonN(k))
}

// ParleyCost: Salz für eine Verhandlung.
func (g *Game) ParleyCost() int { return 12 + 5*g.S.Hero.Level }

// ParleyState: kann man hier verhandeln? Leer, wenn ja, sonst der Grund:
// "own", "salt", "today", "foe" (zu verhasst).
func (g *Game) ParleyState(k int) string {
	w := g.War()
	switch {
	case w.Own[k] == g.Banner():
		return "own"
	case RepTier(g.Rep(w.Own[k])) <= RepHostile:
		return "foe"
	case g.S.World.Talked["b"+strconv.Itoa(k)] == g.Day():
		return "today"
	case g.S.Hero.Salt < g.ParleyCost():
		return "salt"
	}
	return ""
}

// parleyDC: Schwelle der Verhandlung, bei guten Freunden niedriger.
func (g *Game) parleyDC(k int) int {
	return max(5, 11+g.GarrisonLevel(k)/2-g.Rep(g.War().Own[k])/8)
}

// ParleyChance: Aussicht in Prozent.
func (g *Game) ParleyChance(k int) int {
	return dice.Chance(g.S.Hero.talk(), g.parleyDC(k), dice.Plain)
}

// Parley: die Siedlung mit Worten und Salz gewinnen, einmal am Tag.
func (g *Game) Parley() bool {
	k := g.WarHere()
	if k < 0 || g.ParleyState(k) != "" {
		return false
	}
	g.talked("b"+strconv.Itoa(k), g.Day())
	g.S.Turn++
	g.pass(60)
	if dice.D(g.talkRng(0xba9+uint64(k)), 20)+g.S.Hero.talk() < g.parleyDC(k) {
		g.log(EvParleyNo, g.W.Places[g.WarPlaces()[k]].Name, "")
		return true
	}
	g.S.Hero.Salt -= g.ParleyCost()
	g.War().Talks++
	g.xp(int64(20+8*g.GarrisonLevel(k)*g.GarrisonLevel(k)), "parley")
	g.take(k, "talked")
	return true
}

// take: Siedlung k trägt jetzt das Banner des Helden.
func (g *Game) take(k int, how string) {
	w := g.War()
	if how == "won" {
		g.addRep(w.Own[k], -6)
	}
	w.Own[k], w.Forts[k] = g.Banner(), false
	name := g.W.Places[g.WarPlaces()[k]].Name
	g.log(EvTaken, name, how)
	g.chronicle(EvTaken, name, g.S.Hero.Name)
	g.S.Board, g.S.Shop = nil, nil
	g.S.Hero.Restore()
	if !w.Open && g.Held(g.Banner()) >= g.WarGoal() {
		w.Open = true
		g.log(EvWarOpen, "", "")
	}
	g.storyCheck()
}

// stormWon: die Besatzung ist geschlagen.
func (g *Game) stormWon() {
	if k := g.WarHere(); k >= 0 {
		g.War().Battles++
		g.take(k, "won")
	}
}

// FortCost: Salz für Palisaden.
func (g *Game) FortCost() int { return 15 + 6*g.S.Hero.Level }

// CanFort: eigene, noch offene Siedlung und genug Salz?
func (g *Game) CanFort() bool {
	k := g.WarHere()
	return k >= 0 && g.War().Own[k] == g.Banner() && !g.War().Forts[k] && g.S.Hero.Salt >= g.FortCost()
}

// Fortify: Palisaden, die einen Angriff aushalten.
func (g *Game) Fortify() bool {
	if !g.CanFort() {
		return false
	}
	k := g.WarHere()
	g.S.Hero.Salt -= g.FortCost()
	g.War().Forts[k] = true
	g.S.Turn++
	g.pass(120)
	g.log(EvFort, g.W.Places[g.WarPlaces()[k]].Name, "")
	return true
}

// warPass: alle paar Tage schlägt eine der anderen Fraktionen zu.
func (g *Game) warPass() {
	w := g.War()
	if w == nil || g.Banner() == "" || g.S.Battle != nil {
		return
	}
	for g.Day() >= w.Next {
		w.Next += warEvery
		g.warMove()
		w.Moves++
	}
	g.storyCheck()
}

func (g *Game) warMove() {
	w, ps := g.War(), g.WarPlaces()
	r := rand.NewPCG(g.S.World.Story.Roll^uint64(w.Moves)<<24, 0x3a9)
	var foes []string
	for _, f := range Banners {
		if f != g.Banner() && g.Held(f) > 0 {
			foes = append(foes, f)
		}
	}
	if len(foes) == 0 {
		return
	}
	f := foes[pick(r, len(foes))]
	// das nächste fremde Ziel; wer führt, zieht die Angriffe auf sich
	best, bd := -1, 1<<30
	lead := g.Held(g.Banner()) > len(ps)/3
	here := g.WarHere()
	for k, i := range ps {
		if w.Own[k] == f || k == here {
			continue // wo der Held steht, wagt es niemand
		}
		d := pick(r, 12)
		if (w.Own[k] == g.Banner()) != lead {
			d += 40
		}
		near := 1 << 20
		for j, o := range w.Own {
			if o == f {
				a, b := g.W.Places[i], g.W.Places[ps[j]]
				near = min(near, Dist(Point{X: a.X, Y: a.Y}, Point{X: b.X, Y: b.Y}))
			}
		}
		if d += near; d < bd {
			best, bd = k, d
		}
	}
	if best < 0 {
		return
	}
	name := g.W.Places[ps[best]].Name
	w.Battles++
	mine := w.Own[best] == g.Banner()
	switch {
	case w.Forts[best]:
		w.Forts[best] = false
		if mine {
			g.log(EvWallHeld, name, f)
		}
		return
	case mine:
		g.log(EvLost, name, f)
	default:
		g.log(EvRaid, name, f)
	}
	w.Own[best] = f
	g.S.Board, g.S.Shop = nil, nil
}

// MongerPct: Lebenspunkte des Kriegstreibers in Prozent mehr oder weniger:
// jede Schlacht füllt seine Kasse, jeder besiegte Herr kostet ihn Leute.
func (g *Game) MongerPct() int {
	w := g.War()
	if w == nil {
		return 0
	}
	return min(24, 2*max(0, w.Battles-4)) - min(24, 6*g.Seals())
}

func (g *Game) warAct() string {
	w := g.War()
	switch {
	case w == nil || g.Banner() == "":
		return "n_ruf"
	case g.BossDown(g.FinalTower()):
		return "n_ende"
	case w.Open:
		return "n_turm"
	}
	return "n_krieg"
}

// warGoal: nächstes Ziel: die schwächste fremde Siedlung, dann der Turm.
func (g *Game) warGoal() int {
	switch g.warAct() {
	case "n_turm":
		return g.FinalTower()
	case "n_krieg":
		for k, o := range g.War().Own { // von schwach nach stark geordnet
			if o != g.Banner() {
				return g.WarPlaces()[k]
			}
		}
	}
	return -1
}

func (g *Game) warEnding() string {
	w := g.War()
	switch {
	case w.Talks >= 4:
		return "n_tisch"
	case w.Battles >= WarAshes:
		return "n_asche"
	}
	return "n_banner"
}

// warKey: Tasten der Geschichte: vor der Wahl Enter (zweimal), danach Enter
// stürmen bzw. befestigen und v verhandeln.
func (g *Game) warKey(k, confirm string) bool {
	ui := &g.S.UI
	enter := k == "enter" || k == "space"
	if g.Banner() == "" {
		if !enter || ui.Sel < 0 || ui.Sel >= len(Banners) {
			return confirm != ""
		}
		if want := "banner" + strconv.Itoa(ui.Sel); confirm != want {
			ui.Confirm = want
			return true
		}
		if g.ChooseBanner(Banners[ui.Sel]) {
			ui.Sel = 0
			return true
		}
		return false
	}
	switch {
	case enter:
		return g.Storm() || g.Fortify()
	case k == "v":
		return g.Parley()
	}
	return confirm != ""
}

// sanitizeWar: nach dem Laden.
func (g *Game) sanitizeWar() {
	st := &g.S.World.Story
	if g.Tale() != TaleWar {
		st.War = nil
		return
	}
	if g.NeedsHero() {
		return
	}
	n := len(g.WarPlaces())
	w := st.War
	if w == nil || len(w.Own) != n || len(w.Forts) != n || slices.ContainsFunc(w.Own, func(f string) bool { return !slices.Contains(Banners, f) }) {
		g.beginWar()
		return
	}
	w.Next = min(max(w.Next, g.Day()-3*warEvery), g.Day()+warEvery)
	w.Moves, w.Talks, w.Battles = max(w.Moves, 0), max(w.Talks, 0), max(w.Battles, 0)
}
