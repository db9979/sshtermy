package game

import (
	"hash/fnv"
	"math/rand/v2"
	"slices"
	"strconv"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Spuren der Mitspieler (Runde): Gräber ihrer gefallenen Helden, an denen
// ihr Geist wacht, und Nachrichten auf Steinen. Die Oberfläche reicht sie
// herein (SetTraces), gespeichert wird nur, welche in dieser Welt schon
// besucht sind. Der Platz folgt aus Kennung und Welt, er bleibt also gleich.

const (
	ScrTrace = "trace"

	EvShadeWatch = "shade_watch" // Arg: Held, Arg2: Mitspieler
	EvShadeWon   = "shade_won"   // Arg: Held, Arg2: Mitspieler
	EvStone      = "stone_note"  // Arg: Mitspieler
	EvParcel     = "parcel"      // Arg: Gegenstand, Arg2: Mitspieler
	EvParcelOut  = "parcel_out"  // Arg: Gegenstand, Arg2: Mitspieler

	// MaxTraces: so viele Gräber und so viele Steine stehen gleichzeitig.
	MaxTraces = 3
	maxMet    = 300
)

// Shade: gefallener oder verabschiedeter Held eines Mitspielers.
type Shade struct {
	ID       string    `json:"id"`
	Player   string    `json:"player,omitempty"` // setzt der Empfänger
	Name     string    `json:"name"`
	Race     string    `json:"race"`
	Class    string    `json:"class"`
	Level    int       `json:"level"`
	End      string    `json:"end,omitempty"`
	Cause    string    `json:"cause,omitempty"`
	CauseArg string    `json:"cause_arg,omitempty"`
	Place    string    `json:"place,omitempty"`
	Day      int       `json:"day,omitempty"`
	Epitaph  int       `json:"epitaph,omitempty"`
	Saga     string    `json:"saga,omitempty"`
	At       time.Time `json:"at"`
}

// Report: als Bericht, damit die Texte dieselben sind.
func (s Shade) Report() Report {
	return Report{Name: s.Name, Race: s.Race, Class: s.Class, Level: s.Level, End: s.End, Cause: s.Cause, CauseArg: s.CauseArg, Place: s.Place, Day: s.Day, Epitaph: s.Epitaph, Saga: s.Saga, At: s.At}
}

// Valid: Volk, Klasse und Stufe sind bekannt.
func (s Shade) Valid() bool {
	_, race := content.Get().Race(s.Race)
	_, class := content.Get().Class(s.Class)
	return race && class && s.ID != "" && s.Name != "" && s.Level >= 1 && s.Level <= MaxLevel && s.Epitaph >= 0 && s.Epitaph < Epitaphs
}

// ShadeOf: Spur eines Berichts.
func ShadeOf(r Report) Shade {
	return Shade{ID: r.Run + "/" + strconv.FormatUint(r.Turn, 36), Name: r.Name, Race: r.Race, Class: r.Class, Level: r.Level, End: r.End,
		Cause: r.Cause, CauseArg: r.CauseArg, Place: r.Place, Day: r.Day, Epitaph: r.Epitaph, Saga: r.Saga, At: r.At}
}

// Note: Nachricht auf einem Stein.
type Note struct {
	ID     string    `json:"id"`
	Player string    `json:"player,omitempty"`
	Hero   string    `json:"hero,omitempty"`
	Text   string    `json:"text"`
	At     time.Time `json:"at"`
}

// Trace: eine Spur auf der Karte (Grab oder Stein).
type Trace struct {
	Shade *Shade
	Note  *Note
	P     Point
}

// ID: Kennung der Spur.
func (t Trace) ID() string {
	if t.Shade != nil {
		return t.Shade.ID
	}
	return t.Note.ID
}

// SetTraces: Spuren der Runde einsetzen, die neuesten noch nicht besuchten.
func (g *Game) SetTraces(shades []Shade, notes []Note) {
	g.traces = nil
	if g.S.Daily != "" || g.Deep() || g.NeedsHero() {
		return // Tageslauf: für alle gleich; Hinab: es gibt kein Land
	}
	n := 0
	for i := range shades {
		if s := shades[i]; n < MaxTraces && s.Valid() && !contains(g.S.Met, s.ID) {
			if p, ok := g.traceSpot(s.ID); ok {
				g.traces = append(g.traces, Trace{Shade: &s, P: p})
				n++
			}
		}
	}
	n = 0
	for i := range notes {
		if x := notes[i]; n < MaxTraces && x.ID != "" && x.Text != "" && !contains(g.S.Met, x.ID) {
			if p, ok := g.traceSpot(x.ID); ok {
				g.traces = append(g.traces, Trace{Note: &x, P: p})
				n++
			}
		}
	}
}

// Traces: Spuren in dieser Welt.
func (g *Game) Traces() []Trace { return g.traces }

// traceSpot: begehbares Feld nahe einer der Siedlungen um den Start.
func (g *Game) traceSpot(id string) (Point, bool) {
	f := fnv.New64a()
	f.Write([]byte(id))
	r := rand.New(rand.NewPCG(g.S.Seed.Value(), f.Sum64()))
	at := func(n int) int { return int(r.Uint64() % uint64(n)) }
	near := g.settlements()
	d := func(i int) int { return Dist(g.W.Start, Point{X: g.W.Places[i].X, Y: g.W.Places[i].Y}) }
	slices.SortStableFunc(near, func(a, b int) int { return d(a) - d(b) })
	if near = near[:min(8, len(near))]; len(near) == 0 {
		return Point{}, false
	}
	for range 80 {
		pl := g.W.Places[near[at(len(near))]]
		p := Point{X: pl.X + at(21) - 10, Y: pl.Y + at(13) - 6}
		if !g.W.In(p.X, p.Y) || Dist(p, Point{X: pl.X, Y: pl.Y}) < 3 || g.W.PlaceAt(p.X, p.Y) >= 0 || g.GraveAt(p.X, p.Y) >= 0 || g.TraceAt(p) >= 0 {
			continue
		}
		if b := g.W.At(p.X, p.Y).Biome; world.Passable(b) && b != world.Mount && g.Zone(p.X, p.Y) < 2 {
			return p, true
		}
	}
	return Point{}, false
}

// TraceAt: Spur auf dem Feld (-1: keine).
func (g *Game) TraceAt(p Point) int {
	return slices.IndexFunc(g.traces, func(t Trace) bool { return t.P == p })
}

// TraceHere: Spur unter dem Helden.
func (g *Game) TraceHere() (Trace, bool) {
	if i := g.TraceAt(g.S.Pos); i >= 0 {
		return g.traces[i], true
	}
	return Trace{}, false
}

// traceStep: der Held betritt das Feld einer Spur.
func (g *Game) traceStep() bool {
	t, ok := g.TraceHere()
	if !ok {
		return false
	}
	g.S.UI.Screen, g.S.UI.Sel = ScrTrace, 0
	if t.Note != nil { // Lesen macht Mut: ein Fünftel zurück
		h := &g.S.Hero
		h.HP, h.MP, h.SP = min(h.MaxHP(), h.HP+h.MaxHP()/5), min(h.MaxMP(), h.MP+h.MaxMP()/5), min(h.MaxSP(), h.SP+h.MaxSP()/5)
		g.log(EvStone, t.Note.Player, "")
		if !contains(g.S.Met, t.Note.ID) {
			g.met(t.Note.ID)
			g.xp(int64(3*h.Level), EvStone)
		}
	}
	return true
}

func (g *Game) met(id string) {
	g.S.Met = append(g.S.Met, id)
	if len(g.S.Met) > maxMet {
		g.S.Met = g.S.Met[len(g.S.Met)-maxMet:]
	}
	// ein geehrtes Grab verschwindet, ein Stein bleibt bis zum nächsten Laden
	g.traces = slices.DeleteFunc(g.traces, func(t Trace) bool { return t.Shade != nil && t.Shade.ID == id })
}

// Möglichkeiten am Grab eines Mitspielers.
const (
	TraceWatch = 0 // Totenwache: Salz und Zeit gegen Kraft und Erfahrung
	TraceDuel  = 1 // den Geist fordern
	TraceLeave = 2
)

// WatchPrice: Salz, das die Totenwache kostet.
func (g *Game) WatchPrice() int { return 5 + 3*g.S.Hero.Level }

// WatchXP: Erfahrung einer Totenwache.
func (g *Game) WatchXP() int { return 10 * g.S.Hero.Level }

// ShadeWaits: heute hat der Held schon einen Geist geehrt oder gefordert.
func (g *Game) ShadeWaits() bool { return g.S.Hero.Shaded == g.Day() }

// ShadeLevel: Stufe, auf der der Geist für diesen Helden kämpft.
func (g *Game) ShadeLevel() int { return DuelLevel(g.shadeTier()) }

// shadeTier: Vorlage aus dem Zweikampf. Dazwischen gleicht shadePct die
// Lebenspunkte aus, damit jede Stufe etwa gleich schwer ist (TestShadeBalance).
func (g *Game) shadeTier() int {
	switch l := g.S.Hero.Level; {
	case l <= 6:
		return 1
	case l <= 8:
		return 2
	}
	return Duels
}

func (g *Game) shadePct() int {
	switch l := g.S.Hero.Level; {
	case l <= 6:
		return -25 + 30*(max(l, 3)-3)
	case l <= 8:
		return -30 + 25*(l-7)
	default:
		return min(20*max(l-11, 0), 200)
	}
}

func (g *Game) traceKey(k string) bool {
	ui := &g.S.UI
	t, ok := g.TraceHere()
	if !ok || t.Note != nil {
		if k == "esc" || k == "q" || k == "enter" || k == "space" {
			ui.Screen = ""
			return true
		}
		return false
	}
	switch k {
	case "esc", "q":
		ui.Screen = ""
	case "up", "k":
		ui.Sel = max(0, ui.Sel-1)
	case "down", "j":
		ui.Sel = min(TraceLeave, ui.Sel+1)
	case "1", "2", "3":
		ui.Sel = int(k[0] - '1')
		return g.traceChoose(*t.Shade)
	case "enter", "space":
		return g.traceChoose(*t.Shade)
	default:
		return false
	}
	return true
}

func (g *Game) traceChoose(s Shade) bool {
	h, ui := &g.S.Hero, &g.S.UI
	if ui.Sel != TraceLeave && g.ShadeWaits() {
		return false
	}
	switch ui.Sel {
	case TraceWatch:
		if h.Salt < g.WatchPrice() {
			return false
		}
		h.Salt -= g.WatchPrice()
		h.Shaded = g.Day()
		g.met(s.ID)
		g.pass(120)
		h.Restore()
		g.log(EvShadeWatch, s.Name, s.Player)
		g.xp(int64(g.WatchXP()), EvShadeWatch)
		ui.Screen = ""
	case TraceDuel:
		e, ok := content.Get().Enemy(echoKind(s.Class))
		if !ok {
			return false
		}
		h.Shaded = g.Day()
		ui.Screen = ""
		g.echoNext = g.shadeTier()
		if !g.battleWith(wildKey(g.W.At(g.S.Pos.X, g.S.Pos.Y).Biome), e, 1) {
			g.echoNext = 0
			return false
		}
		g.S.Battle.Shade = &s
		u := &g.S.Battle.Units[1]
		u.Pct = g.shadePct()
		u.HP = max(1, u.HP*(100+u.Pct)/100)
	default:
		ui.Screen = ""
	}
	return true
}

// shadeWon: der Geist gibt Ruhe und lässt ein gutes Stück zurück.
func (g *Game) shadeWon(s *Shade) {
	g.met(s.ID)
	g.log(EvShadeWon, s.Name, s.Player)
	g.gain(rollItem(g.rng, g.S.Hero.Level, content.RarUncommon, content.RarRare))
}

// CanParcel: hier fliegen die Raben, und dieses Stück darf mit.
func (g *Game) CanParcel(i int) bool {
	h := &g.S.Hero
	return g.CanCollect() && i >= 0 && i < len(h.Inv) && !h.Inv[i].Mythic() && !content.IsOwn(h.Inv[i].Uniq) && h.Inv[i].Need <= h.Level
}

// CanCollect: Pakete gibt es nur in Siedlungen und nie im Tageslauf.
func (g *Game) CanCollect() bool {
	return !g.NeedsHero() && g.S.Daily == "" && g.InSettlement() && g.S.Battle == nil
}

// SendParcel: Stück i verlässt das Gepäck Richtung Mitspieler to.
func (g *Game) SendParcel(i int, to string) (Item, bool) {
	if !g.CanParcel(i) {
		return Item{}, false
	}
	it := g.S.Hero.takeOne(i)
	g.log(EvParcelOut, it.Key(), to)
	return it, true
}

// Collect: Paket öffnen. Wie ein Erbstück trägt es nur, wer stark genug ist.
func (g *Game) Collect(it Item, from string) bool {
	it = inherited(it)
	if !g.CanCollect() || !it.valid() || it.Mythic() {
		return false
	}
	if !g.S.Hero.addItem(it) {
		g.log(EvInvFull, "", "")
		return false
	}
	g.log(EvParcel, it.Key(), from)
	return true
}

// CleanItem: Gegenstand aus einem Paket prüfen (fremde Daten).
func CleanItem(it Item) (Item, bool) {
	if !it.valid() || it.Mythic() || content.IsOwn(it.Uniq) || it.Lvl < 0 || it.Lvl > MaxLevel || len(it.Aff) > content.Get().Rarity(it.Rar).Affixes+1 {
		return Item{}, false
	}
	return it, true
}

// NearPlace: Name des nächsten entdeckten Ortes (für die Mitspieler).
func (g *Game) NearPlace() string {
	best, name := 1<<30, ""
	for i, p := range g.W.Places {
		if d := Dist(g.S.Pos, Point{X: p.X, Y: p.Y}); g.Found(i) && d < best {
			best, name = d, p.Name
		}
	}
	return name
}
