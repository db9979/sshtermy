// Package game: Spielzustand und Regeln von Deimelis, ohne Bildschirm.
//
// Es gibt genau einen Helden je Spielstand; eine Gruppe ist im Datenmodell
// nicht vorgesehen. Die Welt entsteht aus dem Seed (internal/rpg/world);
// gespeichert werden nur, was sich ändert (Position, Erkundetes, Zeit) und
// die beim Anlegen einmal berechneten Orte.
package game

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Generator: Fassung des Weltgenerators neuer Welten. Jede Welt merkt sich
// ihre Fassung; alte Fassungen bleiben im Code.
const Generator = world.Gen

// Mode: Todesmodus, beim Anlegen gewählt und danach nie mehr änderbar.
type Mode string

const (
	Lenient Mode = "nachsichtig"
	Normal  Mode = "normal"
	Iron    Mode = "eisen" // Permadeath
)

const maxLog = 200

// Spielzeit: Start am ersten Tag um 8 Uhr.
const startMinute = 8 * 60

// Point: Feld der Welt.
type Point = world.Point

// Entry: Zeile im Ereignisprotokoll. Gespeichert wird die Art und ein
// Name, nicht der Text: so passt das Protokoll nach einem Sprachwechsel.
type Entry struct {
	Turn   uint64 `json:"turn"`
	Minute int64  `json:"min,omitempty"`
	Kind   string `json:"kind"`
	Arg    string `json:"arg,omitempty"`
	Arg2   string `json:"arg2,omitempty"`
}

// Arten im Protokoll.
const (
	EvStart    = "start"    // Arg: Startort
	EvArrive   = "arrive"   // Arg: Ort, Arg2: Art
	EvDiscover = "discover" // Arg: Ort, Arg2: Art
	EvBlocked  = "blocked"  // Arg: Gelände
	EvEdge     = "edge"
	EvWait     = "wait"
	EvDusk     = "dusk"
	EvDawn     = "dawn"
)

// UIState: Ansicht beim Parken, damit Fortsetzen genau dort weitermacht.
type UIState struct {
	Help      bool `json:"help,omitempty"`
	Map       bool `json:"map,omitempty"` // Übersicht (m)
	LogScroll int  `json:"log_scroll,omitempty"`
}

// WorldState: die Welt im Spielstand.
type WorldState struct {
	Size   world.Size    `json:"size"`
	Start  Point         `json:"start"`
	Places []world.Place `json:"places,omitempty"`
	Seen   []byte        `json:"seen,omitempty"`  // erkundete Felder, ein Bit je Feld
	Found  []int         `json:"found,omitempty"` // entdeckte Orte (Index in Places)
}

// State: alles, was gespeichert wird.
type State struct {
	Generator   int        `json:"generator_version"`
	Seed        seed.Seed  `json:"seed"`
	Mode        Mode       `json:"mode"`
	Turn        uint64     `json:"turn"`
	Minute      int64      `json:"minute"` // Weltzeit seit Tag 1, 0 Uhr
	PlaySeconds int64      `json:"play_seconds"`
	Created     time.Time  `json:"created"`
	Pos         Point      `json:"pos"`
	World       WorldState `json:"world"`
	Log         []Entry    `json:"log,omitempty"`
	UI          UIState    `json:"ui"`
	// Desecrated: Datei wurde einmal von außen verändert. Bleibt für immer.
	Desecrated bool `json:"desecrated,omitempty"`
}

// Game: laufendes Spiel.
type Game struct {
	S State
	W *world.World
}

// ErrState: gespeicherter Zustand ist unbrauchbar.
var ErrState = errors.New("Spielzustand unbrauchbar")

// New: neue Welt aus dem Seed. Große Welten brauchen einen Moment.
func New(ctx context.Context, s seed.Seed, mode Mode, size world.Size, now time.Time) (*Game, error) {
	w, err := world.Generate(ctx, s.Value(), size)
	if err != nil {
		return nil, err
	}
	g := &Game{W: w, S: State{Generator: w.Gen, Seed: s, Mode: mode, Created: now.UTC(), Minute: startMinute}}
	g.S.World = WorldState{Size: w.Size, Start: w.Start, Places: w.Places}
	g.S.Pos = w.Start
	g.S.World.Seen = make([]byte, (w.W*w.H+7)/8)
	g.look()
	name := ""
	if i := w.PlaceAt(w.Start.X, w.Start.Y); i >= 0 {
		name = w.Places[i].Name
	}
	g.log(EvStart, name, "")
	return g, nil
}

// Load: Spiel aus gespeichertem Zustand. tampered aus save.Decode: die Welt
// bleibt spielbar, verliert aber dauerhaft ihren Rang.
func Load(data []byte, tampered bool) (*Game, error) {
	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, ErrState
	}
	if !s.Seed.Valid() || s.Generator < 1 || s.Generator > Generator {
		return nil, ErrState
	}
	switch s.Mode {
	case Lenient, Normal, Iron:
	default:
		return nil, ErrState
	}
	g := &Game{S: s}
	if len(s.World.Places) == 0 || !world.ValidSize(s.World.Size) {
		// Spielstand aus dem Gerüst (Meilenstein 1): Welt aus demselben Seed anlegen
		ng, err := New(context.Background(), s.Seed, s.Mode, world.Medium, s.Created)
		if err != nil {
			return nil, ErrState
		}
		ng.S.Turn, ng.S.PlaySeconds, ng.S.Desecrated = s.Turn, s.PlaySeconds, s.Desecrated
		g = ng
	} else {
		w, err := world.Restore(s.Seed.Value(), s.Generator, s.World.Size, s.World.Places, s.World.Start)
		if err != nil {
			return nil, ErrState
		}
		g.W = w
		if len(g.S.World.Seen) != (w.W*w.H+7)/8 {
			g.S.World.Seen = make([]byte, (w.W*w.H+7)/8)
		}
		found := g.S.World.Found[:0:0]
		for _, i := range g.S.World.Found {
			if i >= 0 && i < len(w.Places) && !contains(found, i) {
				found = append(found, i)
			}
		}
		g.S.World.Found = found
		if !w.In(s.Pos.X, s.Pos.Y) || !world.Passable(w.At(s.Pos.X, s.Pos.Y).Biome) {
			g.S.Pos = w.Start
		}
	}
	g.S.Desecrated = g.S.Desecrated || tampered
	if len(g.S.Log) > maxLog {
		g.S.Log = g.S.Log[len(g.S.Log)-maxLog:]
	}
	g.S.UI.LogScroll = min(max(0, g.S.UI.LogScroll), len(g.S.Log))
	g.S.PlaySeconds = max(0, g.S.PlaySeconds)
	g.S.Minute = max(0, g.S.Minute)
	g.look()
	return g, nil
}

func contains(xs []int, v int) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

// Marshal: Zustand zum Speichern.
func (g *Game) Marshal() ([]byte, error) { return json.Marshal(g.S) }

func (g *Game) log(kind, arg, arg2 string) {
	g.S.Log = append(g.S.Log, Entry{Turn: g.S.Turn, Minute: g.S.Minute, Kind: kind, Arg: arg, Arg2: arg2})
	if len(g.S.Log) > maxLog {
		g.S.Log = g.S.Log[len(g.S.Log)-maxLog:]
	}
	g.S.UI.LogScroll = 0
}

// Seen: Feld schon erkundet?
func (g *Game) Seen(x, y int) bool {
	if !g.W.In(x, y) {
		return false
	}
	i := y*g.W.W + x
	return g.S.World.Seen[i/8]&(1<<(i%8)) != 0
}

func (g *Game) see(x, y int) {
	if g.W.In(x, y) {
		i := y*g.W.W + x
		g.S.World.Seen[i/8] |= 1 << (i % 8)
	}
}

// Hour: Stunde der Weltzeit (0 … 23).
func (g *Game) Hour() int { return int(g.S.Minute / 60 % 24) }

// Day: Tag der Weltzeit (ab 1).
func (g *Game) Day() int { return int(g.S.Minute/(24*60)) + 1 }

// Night: zwischen 21 und 5 Uhr.
func (g *Game) Night() bool { h := g.Hour(); return h >= 21 || h < 5 }

// SightRange: Sichtweite hier und jetzt (Felder in der Breite; die Höhe
// zählt doppelt, weil Zeichen doppelt so hoch wie breit sind).
func (g *Game) SightRange() int {
	r := world.Sight(g.W.At(g.S.Pos.X, g.S.Pos.Y).Biome)
	if g.Night() {
		r = max(2, r-3)
	}
	return r
}

// Visible: liegt das Feld in der aktuellen Sicht?
func (g *Game) Visible(x, y int) bool {
	r := g.SightRange()
	dx, dy := x-g.S.Pos.X, (y-g.S.Pos.Y)*2
	return dx*dx+dy*dy <= r*r*4
}

// look: Felder in Sicht als erkundet merken, Orte entdecken.
func (g *Game) look() {
	r := g.SightRange()
	p := g.S.Pos
	for y := p.Y - r; y <= p.Y+r; y++ {
		for x := p.X - 2*r; x <= p.X+2*r; x++ {
			if g.Visible(x, y) {
				g.see(x, y)
			}
		}
	}
	for i, pl := range g.W.Places {
		if !contains(g.S.World.Found, i) && g.Visible(pl.X, pl.Y) {
			g.S.World.Found = append(g.S.World.Found, i)
			if pl.X != p.X || pl.Y != p.Y {
				g.log(EvDiscover, pl.Name, string(pl.Kind))
			}
		}
	}
}

// Found: Ort schon entdeckt?
func (g *Game) Found(i int) bool { return contains(g.S.World.Found, i) }

// dirs: Bewegung mit hjkl + yubn (Diagonalen), Pfeilen und Ziffernblock.
var dirs = map[string]Point{
	"h": {X: -1}, "left": {X: -1}, "4": {X: -1},
	"l": {X: 1}, "right": {X: 1}, "6": {X: 1},
	"k": {Y: -1}, "up": {Y: -1}, "8": {Y: -1},
	"j": {Y: 1}, "down": {Y: 1}, "2": {Y: 1},
	"y": {X: -1, Y: -1}, "7": {X: -1, Y: -1}, "home": {X: -1, Y: -1},
	"u": {X: 1, Y: -1}, "9": {X: 1, Y: -1}, "pgup": {X: 1, Y: -1},
	"b": {X: -1, Y: 1}, "1": {X: -1, Y: 1}, "end": {X: -1, Y: 1},
	"n": {X: 1, Y: 1}, "3": {X: 1, Y: 1}, "pgdown": {X: 1, Y: 1},
}

// Key verarbeitet eine Taste (bubbletea-Tastenname). changed: Zustand
// geändert, also speichern.
func (g *Game) Key(k string) (changed bool) {
	if g.S.UI.Help {
		switch k {
		case "esc", "f1", "?", "q":
			g.S.UI.Help = false
			return true
		}
		return false
	}
	if g.S.UI.Map {
		switch k {
		case "esc", "m", "q":
			g.S.UI.Map = false
			return true
		case "f1", "?":
			g.S.UI.Help = true
			return true
		}
		return false
	}
	if d, ok := dirs[k]; ok {
		return g.step(d)
	}
	switch k {
	case ".", "5", "space":
		g.S.Turn++
		g.pass(10)
		if last := len(g.S.Log) - 1; last >= 0 && g.S.Log[last].Kind == EvWait {
			g.S.Log = g.S.Log[:last] // langes Rasten: eine Zeile, nicht hundert
		}
		g.log(EvWait, "", "")
		return true
	case "m":
		g.S.UI.Map = true
		return true
	case "f1", "?":
		g.S.UI.Help = true
		return true
	case "[":
		if g.S.UI.LogScroll < len(g.S.Log)-1 {
			g.S.UI.LogScroll++
			return true
		}
	case "]":
		if g.S.UI.LogScroll > 0 {
			g.S.UI.LogScroll--
			return true
		}
	}
	return false
}

// pass: Zeit vergeht; Dämmerung und Morgen kommen ins Protokoll.
func (g *Game) pass(minutes int) {
	before := g.Night()
	g.S.Minute += int64(minutes)
	switch after := g.Night(); {
	case after && !before:
		g.log(EvDusk, "", "")
	case before && !after:
		g.log(EvDawn, "", "")
	}
}

func (g *Game) step(d Point) bool {
	n := Point{X: g.S.Pos.X + d.X, Y: g.S.Pos.Y + d.Y}
	if !g.W.In(n.X, n.Y) {
		g.log(EvEdge, "", "")
		return true
	}
	c := g.W.At(n.X, n.Y)
	if !world.Passable(c.Biome) {
		if last := len(g.S.Log) - 1; last < 0 || g.S.Log[last].Kind != EvBlocked || g.S.Log[last].Arg != biomeKey(c.Biome) {
			g.log(EvBlocked, biomeKey(c.Biome), "")
		}
		return true
	}
	g.S.Pos = n
	g.S.Turn++
	g.pass(world.Cost(c.Biome))
	g.look()
	if i := g.W.PlaceAt(n.X, n.Y); i >= 0 {
		g.log(EvArrive, g.W.Places[i].Name, string(g.W.Places[i].Kind))
	}
	return true
}

// biomeKey: Gelände als festes Wort fürs Protokoll.
func biomeKey(b world.Biome) string {
	return [...]string{"tief", "wasser", "sand", "wiese", "heide", "wald", "moor", "huegel", "fels", "schnee"}[b]
}

// BiomeOfKey: Gegenstück zu biomeKey (fürs Protokoll).
func BiomeOfKey(k string) (world.Biome, bool) {
	for b := range world.NumBiomes {
		if biomeKey(b) == k {
			return b, true
		}
	}
	return 0, false
}

// AddPlay: gespielte Zeit (nur solange das Spiel offen ist).
func (g *Game) AddPlay(d time.Duration) {
	if d > 0 {
		g.S.PlaySeconds += int64(d / time.Second)
	}
}
