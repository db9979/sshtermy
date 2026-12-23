package game

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strconv"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Tod und Vermächtnis (Meilenstein 4).
//
//   - nachsichtig: zurück in die letzte Siedlung, ein Fünftel Salz und
//     Erfahrung der laufenden Stufe sind weg.
//   - normal: zurück in die letzte Siedlung, das Salz bleibt am Grab und
//     kann dort wieder geholt werden.
//   - eisen: der Lauf ist zu Ende. Die Welt bleibt mit dem Grab bestehen, ein
//     neuer Held kann in ihr anfangen. Der Bericht kommt in die Hallen.
//
// Jeder beendete Lauf (Eisen-Tod, Ruhestand, später Sieg) landet als Report
// in HallPending; die Oberfläche schreibt ihn in die Hallen-Datei und leert
// die Liste. Stirbt das Programm dazwischen, steht er noch im Spielstand.

// Enden eines Laufs.
const (
	EndDeath   = "tod"
	EndRetire  = "ruhestand"
	EndVictory = "sieg"
)

// Todesursachen (Report.Cause).
const (
	CauseFall = "sturz" // CauseArg: Gelände
)

// Epitaphs: Zahl der Grabsprüche (Texte in view).
const Epitaphs = 12

// lastLines: Protokollzeilen im Bericht.
const lastLines = 12

// Deed: eine Tat im Bericht.
type Deed struct {
	Kind string `json:"kind"`
	N    int64  `json:"n"`
}

// Taten (Deed.Kind).
const (
	DeedLevel   = "level"
	DeedVisited = "visited"
	DeedFound   = "found"
	DeedClimbs  = "climbs"
	DeedSteps   = "steps"
	DeedDays    = "days"
	DeedGraves  = "graves"
	DeedScars   = "scars"
	DeedKills   = "kills"
	DeedBosses  = "bosses"
)

// Report: Todesbericht bzw. Abschluss eines Laufs; so steht er auch in den
// Hallen. Texte entstehen erst beim Zeichnen (Sprache wechselbar).
type Report struct {
	Run        string    `json:"run"`
	World      string    `json:"world"`
	Seed       seed.Seed `json:"seed"`
	Name       string    `json:"name"`
	Race       string    `json:"race"`
	Class      string    `json:"class"`
	Background string    `json:"background"`
	Level      int       `json:"level"`
	Mode       Mode      `json:"mode"`
	End        string    `json:"end"`
	Cause      string    `json:"cause,omitempty"`
	CauseArg   string    `json:"cause_arg,omitempty"`
	Roll       int       `json:"roll,omitempty"`
	DC         int       `json:"dc,omitempty"`
	Day        int       `json:"day"`
	Minute     int64     `json:"minute"`
	Turn       uint64    `json:"turn"`
	Place      string    `json:"place,omitempty"` // nächster bekannter Ort
	Home       string    `json:"home,omitempty"`  // hier erwacht (nicht Eisen)
	Deeds      []Deed    `json:"deeds,omitempty"`
	Epitaph    int       `json:"epitaph"`
	Last       []Entry   `json:"last,omitempty"`
	LostSalt   int       `json:"lost_salt,omitempty"`
	LostXP     int64     `json:"lost_xp,omitempty"`
	LostItems  int       `json:"lost_items,omitempty"` // Gegenstände im Grab
	Tale       string    `json:"tale,omitempty"`       // Geschichte ("" = Salz)
	Own        *OwnEnd   `json:"own,omitempty"`        // Ende einer eigenen Geschichte
	Module     string    `json:"module,omitempty"`     // eigenes Abenteuer, zählt nicht in den Hallen
	Hard       int       `json:"hard,omitempty"`
	Daily      string    `json:"daily,omitempty"` // Tageslauf dieses Datums
	Score      int       `json:"score,omitempty"`
	Player     string    `json:"player,omitempty"` // Mitspieler der Runde (leer: ich)
	Saga       string    `json:"saga,omitempty"`   // Heldengeschichte (KI-Text)
	Device     string    `json:"device,omitempty"` // Rechner (setzt die Oberfläche)
	At         time.Time `json:"at"`
}

// Grave: Grab in der Welt; Salz darin kann jeder Held holen.
type Grave struct {
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Name string `json:"name"`
	Run  string `json:"run"`
	Day  int    `json:"day"`
	Salt int    `json:"salt,omitempty"`
	// Items: Ausrüstung und Gepäck des Toten (normal und Eisen). Jeder
	// Held darf sie bergen; sie rosten mit jedem Tag im Grab.
	Items []Item `json:"items,omitempty"`
	Floor int    `json:"floor,omitempty"` // Hinab: Ebene im Schacht (ab 1)
}

// worldID: Kennung einer Welt (Seed und Anlegezeit), gleich auf allen Rechnern.
func worldID(s seed.Seed, created time.Time) string {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], splitmix(s.Value()^uint64(created.UnixNano())))
	return hex.EncodeToString(b[:])
}

// runID: Kennung eines Laufs in dieser Welt.
func (g *Game) runID() string {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], splitmix(g.rng.Uint64()^g.S.Turn))
	return g.S.ID + "-" + hex.EncodeToString(b[:4])
}

func splitmix(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}

// GraveAt: Grab auf dem Feld (−1: keins).
func (g *Game) GraveAt(x, y int) int {
	for i, gr := range g.S.World.Graves {
		if gr.X == x && gr.Y == y {
			return i
		}
	}
	return -1
}

// placeName: Name des nächsten bekannten Ortes (für Bericht und Protokoll).
func (g *Game) placeName(p Point) string {
	best, bd := "", 1<<30
	for _, i := range g.S.World.Found {
		pl := g.W.Places[i]
		if d := (pl.X-p.X)*(pl.X-p.X) + (pl.Y-p.Y)*(pl.Y-p.Y); d < bd {
			best, bd = pl.Name, d
		}
	}
	return best
}

// report: Bericht über den laufenden Helden.
func (g *Game) report(end, cause, arg string, roll, dc int) Report {
	h := &g.S.Hero
	r := Report{
		Run: h.Run, World: g.S.ID, Seed: g.S.Seed, Name: h.Name, Race: h.Race, Class: h.Class,
		Background: h.Background, Level: h.Level, Mode: g.S.Mode, End: end, Cause: cause, CauseArg: arg,
		Roll: roll, DC: dc, Day: g.Day(), Minute: g.S.Minute, Turn: g.S.Turn, Place: g.placeName(g.S.Pos),
		Tale: g.S.World.Story.ID, Hard: g.S.Hard,
		Epitaph: int(g.rng.Uint64() % Epitaphs),
	}
	// Taten: die drei bemerkenswertesten, die es gibt
	cand := []Deed{
		{DeedLevel, int64(h.Level)}, {DeedVisited, int64(h.Stats.Visited)}, {DeedFound, int64(h.Stats.Found)},
		{DeedClimbs, int64(h.Stats.Climbs)}, {DeedGraves, int64(h.Stats.Graves)}, {DeedScars, int64(h.Scars)},
		{DeedSteps, h.Stats.Steps}, {DeedDays, int64(g.Day())}, {DeedKills, int64(h.Stats.Kills)},
		{DeedBosses, int64(h.Stats.Bosses)},
	}
	if g.Won() {
		cand = append(cand, Deed{DeedAbyss, int64(g.S.World.Abyss.Best)})
	}
	weight := map[string]int64{DeedLevel: 40, DeedVisited: 12, DeedFound: 8, DeedClimbs: 10, DeedGraves: 25, DeedScars: 15, DeedSteps: 0, DeedDays: 3, DeedKills: 6, DeedBosses: 60, DeedAbyss: 80}
	score := func(d Deed) int64 {
		if d.Kind == DeedLevel && d.N <= 1 {
			return 0
		}
		if d.Kind == DeedSteps {
			return d.N / 25
		}
		return d.N * weight[d.Kind]
	}
	sort.SliceStable(cand, func(i, j int) bool { return score(cand[i]) > score(cand[j]) })
	for _, d := range cand {
		if len(r.Deeds) < 3 && d.N > 0 && (score(d) > 0 || d.Kind == DeedDays) {
			r.Deeds = append(r.Deeds, d)
		}
	}
	n := min(lastLines, len(g.S.Log))
	r.Last = append([]Entry(nil), g.S.Log[len(g.S.Log)-n:]...)
	return r
}

// die: der Held stirbt. Was folgt, hängt vom Modus ab.
func (g *Game) die(cause, arg string, roll, dc int) {
	h := &g.S.Hero
	h.HP = 0
	g.log(EvDeath, cause, arg)
	r := g.report(EndDeath, cause, arg, roll, dc)
	floor := 0
	if (g.Deep() || g.InAbyss()) && g.InCrypt() {
		floor = g.S.Crypt.Floor + 1 // das Grab bleibt unten
	}
	g.S.Crypt = nil // man erwacht draußen bzw. die Gruft bleibt ohne einen
	g.chronicle(EvDeath, h.Name, cause)
	switch g.S.Mode {
	case Lenient:
		r.LostSalt, r.LostXP = h.Salt/5, h.XP/5
		h.Salt -= r.LostSalt
		h.XP -= r.LostXP
		g.respawn(&r)
	case Normal:
		items := h.stripGear()
		g.S.World.Graves = append(g.S.World.Graves, Grave{X: g.S.Pos.X, Y: g.S.Pos.Y, Name: h.Name, Run: h.Run, Day: g.Day(), Salt: h.Salt, Items: items, Floor: floor})
		r.LostSalt, r.LostItems, h.Salt = h.Salt, len(items), 0
		g.respawn(&r)
	default: // Eisen
		items := h.stripGear()
		g.S.World.Graves = append(g.S.World.Graves, Grave{X: g.S.Pos.X, Y: g.S.Pos.Y, Name: h.Name, Run: h.Run, Day: g.Day(), Salt: h.Salt, Items: items, Floor: floor})
		r.LostItems = len(items)
		g.dailyScored(&r)
		g.endRun(r)
	}
	g.S.Death = &r
	g.S.UI.Screen, g.S.UI.Help, g.S.UI.Confirm = ScrDeath, false, ""
}

// respawn: Erwachen in der letzten Siedlung (nicht Eisen).
func (g *Game) respawn(r *Report) {
	h := &g.S.Hero
	h.Scars++
	h.Restore()
	g.S.Pos = g.S.Home
	if !g.W.In(g.S.Pos.X, g.S.Pos.Y) || !world.Passable(g.W.At(g.S.Pos.X, g.S.Pos.Y).Biome) {
		g.S.Pos = g.W.Start
	}
	if i := g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y); i >= 0 {
		r.Home = g.W.Places[i].Name
	}
	g.pass(8 * 60) // bis man wieder auf den Beinen ist
	g.look()
	g.log(EvWake, r.Home, "")
}

// endRun: Lauf zu Ende (Eisen-Tod, Ruhestand). Die Welt bleibt, Erkundetes
// gehört dem Helden und geht mit ihm.
func (g *Game) endRun(r Report) {
	g.toHalls(r)
	g.leaveWorld(r)
}

// leaveWorld: der Held verlässt die Welt. Alles, was nur ihm gehörte, geht mit
// (Kampf, Gruft, Aufträge, Karte, Wegmarken).
func (g *Game) leaveWorld(r Report) {
	g.chronicle(EvRunEnd, r.Name, r.End)
	g.S.Hero = Hero{}
	g.S.World.Abyss = nil
	g.S.Pos, g.S.Home = g.W.Start, g.W.Start
	clear(g.S.World.Seen)
	g.S.World.Found, g.S.World.Visited, g.S.World.Pins = nil, nil, nil
	g.S.Snap, g.S.Battle, g.S.Crypt, g.S.Town = false, nil, nil, nil
	// Die Welt erinnert sich, aber nur halb; Aufträge gehen mit dem Helden
	g.S.Quests, g.S.Board, g.S.Shop, g.S.Sold = nil, nil, nil, nil
	for f, v := range g.S.World.Rep {
		g.S.World.Rep[f] = v / 2
	}
}

// chronicle: dauerhafter Eintrag (bleibt über Läufe hinweg).
func (g *Game) chronicle(kind, arg, arg2 string) {
	g.S.Chronicle = append(g.S.Chronicle, Entry{Turn: g.S.Turn, Minute: g.S.Minute, Kind: kind, Arg: arg, Arg2: arg2})
	if len(g.S.Chronicle) > maxChronicle {
		g.S.Chronicle = g.S.Chronicle[len(g.S.Chronicle)-maxChronicle:]
	}
}

const maxChronicle = 500

// TakeHalls: beendete Läufe für die Hallen (danach leer; speichern!).
func (g *Game) TakeHalls() []Report {
	out := g.S.HallPending
	g.S.HallPending = nil
	return out
}

// Ended: Lauf zu Ende, der Bericht wird noch gezeigt oder ein neuer Held fehlt.
func (g *Game) Ended() bool { return g.NeedsHero() }

// InSettlement: Held steht in Dorf oder Stadt.
func (g *Game) InSettlement() bool {
	i := g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y)
	return i >= 0 && (g.W.Places[i].Kind == world.Village || g.W.Places[i].Kind == world.Town)
}

// retire: Ruhestand (nur in einer Siedlung, zweimal R).
func (g *Game) retire() bool {
	if !g.InSettlement() {
		g.log(EvRetireNo, "", "")
		g.S.UI.Confirm = ""
		return true
	}
	if g.S.UI.Confirm != confirmRetire {
		g.S.UI.Confirm = confirmRetire
		return true
	}
	h := &g.S.Hero
	g.log(EvRetire, h.Name, "")
	r := g.report(EndRetire, "", "", 0, 0)
	g.dailyScored(&r)
	g.endRun(r)
	g.S.Death = &r
	g.S.UI.Screen, g.S.UI.Confirm = ScrDeath, ""
	return true
}

const confirmRetire = "retire"

// takeGrave: Salz aus einem Grab auf dem Feld holen.
func (g *Game) takeGrave() {
	for i, gr := range g.S.World.Graves {
		if gr.X == g.S.Pos.X && gr.Y == g.S.Pos.Y && (gr.Floor == 0 || !g.Deep() && gr.Floor <= AbyssBase) {
			g.emptyGrave(i)
			return
		}
	}
}

// deepGraves: Gräber auf dieser Ebene des Schachts.
func (g *Game) deepGraves() {
	for i, gr := range g.S.World.Graves {
		if (g.Deep() || g.InAbyss()) && gr.Floor == g.S.Crypt.Floor+1 && (gr.Salt > 0 || len(gr.Items) > 0) {
			g.emptyGrave(i)
		}
	}
}

func (g *Game) emptyGrave(i int) {
	gr := &g.S.World.Graves[i]
	if gr.Salt <= 0 && len(gr.Items) == 0 {
		g.log(EvGrave, gr.Name, "")
		return
	}
	if gr.Salt > 0 {
		g.S.Hero.Salt += gr.Salt
		g.S.Hero.Stats.Graves++
		g.log(EvGraveSalt, gr.Name, strconv.Itoa(gr.Salt))
		gr.Salt = 0
	}
	// Rost: jeder Tag im Grab kostet zwei Punkte Haltbarkeit (nie ganz kaputt)
	rust := 2 * max(0, g.Day()-gr.Day)
	left := gr.Items[:0:0]
	took := 0
	for _, it := range gr.Items {
		if it.MaxDur > 0 {
			it.Dur = max(1, it.Dur-rust)
		}
		if g.S.Hero.addItem(it) {
			took++
			continue
		}
		left = append(left, it)
	}
	gr.Items, gr.Day = left, g.Day()
	if took > 0 {
		g.log(EvGraveItems, gr.Name, strconv.Itoa(took))
	}
	if len(left) > 0 {
		g.log(EvInvFull, "", "")
	}
}

// stripGear: Ausrüstung und Gepäck abnehmen (für das Grab).
func (h *Hero) stripGear() []Item {
	var out []Item
	for s, it := range h.Equip {
		if it != nil {
			out = append(out, *it)
			h.Equip[s] = nil
		}
	}
	out = append(out, h.Inv...)
	h.Inv = nil
	h.HP, h.MP, h.SP = min(h.HP, h.MaxHP()), min(h.MP, h.MaxMP()), min(h.SP, h.MaxSP())
	return out
}

// Meta: Kopfdaten eines Spielstands, ohne die Welt zu erzeugen (Sync,
// Rückblick).
type Meta struct {
	ID      string    `json:"id"`
	Turn    uint64    `json:"turn"`
	Mode    Mode      `json:"mode"`
	Minute  int64     `json:"minute"`
	Name    string    `json:"name"`
	Level   int       `json:"level"`
	Run     string    `json:"run"`
	Seed    seed.Seed `json:"seed"`
	Created time.Time `json:"created"`
	Place   string    `json:"place"`
	Race    string    `json:"race,omitempty"`
	Class   string    `json:"class,omitempty"`
	Tale    string    `json:"tale,omitempty"` // Geschichte ("" = Salz)
	Hard    int       `json:"hard,omitempty"`
	Daily   string    `json:"daily,omitempty"`
	Scars   int       `json:"scars,omitempty"`
}

// Day: Spieltag des Stands.
func (m Meta) Day() int { return int(m.Minute/(24*60)) + 1 }

// Peek liest die Kopfdaten eines gespeicherten Zustands.
func Peek(data []byte) (Meta, error) {
	var s State
	if err := json.Unmarshal(data, &s); err != nil || !s.Seed.Valid() {
		return Meta{}, ErrState
	}
	if s.ID == "" {
		s.ID = worldID(s.Seed, s.Created)
	}
	m := Meta{ID: s.ID, Turn: s.Turn, Mode: s.Mode, Minute: s.Minute, Seed: s.Seed, Created: s.Created, Tale: s.World.Story.ID, Hard: s.Hard, Daily: s.Daily}
	if s.Hero.Valid() {
		m.Name, m.Level, m.Run = s.Hero.Name, s.Hero.Level, s.Hero.Run
		m.Race, m.Class, m.Scars = s.Hero.Race, s.Hero.Class, s.Hero.Scars
	}
	best := 1 << 30
	for _, pl := range s.World.Places {
		if d := (pl.X-s.Pos.X)*(pl.X-s.Pos.X) + (pl.Y-s.Pos.Y)*(pl.Y-s.Pos.Y); d < best {
			m.Place, best = pl.Name, d
		}
	}
	return m, nil
}

// SnapWanted: jetzt einen Rückblick-Stand ablegen? (nie in Eisen)
func (g *Game) SnapWanted() bool {
	w := g.S.Snap && g.S.Mode != Iron && !g.NeedsHero()
	g.S.Snap = false
	return w
}

// snapEvery: so viele Züge zwischen zwei Rückblick-Ständen unterwegs.
const snapEvery = 100

// ErrRewind: Rückblick hier nicht erlaubt (Eisen, andere Welt).
var ErrRewind = errorString("Zurückspulen ist hier nicht möglich")

type errorString string

func (e errorString) Error() string { return string(e) }

// Rewind: zu einem früheren Stand dieser Welt zurück. Der Zugzähler läuft
// weiter (nie rückwärts, wichtig für den Sync); die Chronik bleibt.
func Rewind(cur *Game, snap []byte) (*Game, error) {
	if cur.S.Mode == Iron {
		return nil, ErrRewind
	}
	ng, err := Load(snap, false)
	if err != nil {
		return nil, err
	}
	if ng.S.Mode == Iron || ng.S.ID != cur.S.ID || ng.NeedsHero() || ng.S.Hero.Run != cur.S.Hero.Run {
		return nil, ErrRewind
	}
	ng.S.Turn = max(cur.S.Turn, ng.S.Turn) + 1
	ng.S.PlaySeconds = cur.S.PlaySeconds
	ng.S.Chronicle = cur.S.Chronicle
	ng.S.HallPending = cur.S.HallPending
	ng.KeepFinds(cur.S.Finds)
	ng.S.Desecrated = ng.S.Desecrated || cur.S.Desecrated
	ng.S.Death = nil
	ng.S.UI = UIState{}
	ng.chronicle(EvRewind, ng.S.Hero.Name, strconv.Itoa(ng.Day()))
	ng.log(EvRewind, strconv.Itoa(ng.Day()), "")
	return ng, nil
}

// Synced: Stand kam eben von einem anderen Rechner (Protokoll).
func (g *Game) Synced(device string) { g.log(EvSynced, device, "") }

// EndFromHall: dieser Lauf ist auf einem anderen Rechner zu Ende gegangen
// (Eisen-Tod gilt überall). Der Held verlässt auch diesen Stand.
func (g *Game) EndFromHall(r Report) bool {
	if g.NeedsHero() || g.S.Hero.Run == "" || g.S.Hero.Run != r.Run || r.End == EndVictory {
		return false
	}
	if r.End == EndDeath && r.Mode == Iron && g.GraveAt(g.S.Pos.X, g.S.Pos.Y) < 0 {
		g.S.World.Graves = append(g.S.World.Graves, Grave{X: g.S.Pos.X, Y: g.S.Pos.Y, Name: r.Name, Run: r.Run, Day: r.Day})
	}
	g.leaveWorld(r)
	rr := r
	g.S.Death = &rr
	g.S.UI.Screen, g.S.UI.Confirm = ScrDeath, ""
	return true
}

// MergeHalls: beide Hallen vereinigt, neueste zuerst. changed: a hat sich geändert.
func MergeHalls(a, b []Report) (out []Report, changed bool) {
	seen := map[string]int{}
	for _, r := range a {
		seen[hallKey(r)] = len(out)
		out = append(out, r)
	}
	for _, r := range b {
		k := hallKey(r)
		i, ok := seen[k]
		switch {
		case !ok:
			seen[k] = len(out)
			out = append(out, r)
			changed = true
		case out[i].Saga == "" && r.Saga != "": // auf dem anderen Rechner erzählt
			out[i].Saga = r.Saga
			changed = true
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	if len(out) > maxHalls {
		out = out[:maxHalls]
	}
	return out, changed
}

const maxHalls = 500

func hallKey(r Report) string { return r.Run + "/" + r.End }
