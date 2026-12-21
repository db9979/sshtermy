// Package game: Spielzustand und Regeln von Deimelis, ohne Bildschirm.
//
// Meilenstein 1 (Gerüst): ein Feld zum Umhergehen, damit Parken, Speichern
// und Fortsetzen mit echtem Zustand geprüft werden. Welt, Held und Kampf
// folgen in den nächsten Meilensteinen. Es gibt genau einen Helden je
// Spielstand; eine Gruppe ist im Datenmodell nicht vorgesehen.
package game

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/seed"
)

// Generator: Fassung des Weltgenerators. Jede Welt merkt sich ihre Fassung;
// ändert sich der Generator, bleibt der alte für bestehende Welten im Code.
const Generator = 1

// Mode: Todesmodus, beim Anlegen gewählt und danach nie mehr änderbar.
type Mode string

const (
	Lenient Mode = "nachsichtig"
	Normal  Mode = "normal"
	Iron    Mode = "eisen" // Permadeath
)

// Feldgröße des Gerüsts.
const (
	FieldW = 40
	FieldH = 14
	maxLog = 200
)

// Point: Feld auf der Karte.
type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// Entry: Zeile im Ereignisprotokoll. Gespeichert wird die Art, nicht der
// Text: so passt das Protokoll nach einem Sprachwechsel.
type Entry struct {
	Turn uint64 `json:"turn"`
	Kind string `json:"kind"`
}

// Arten im Protokoll.
const (
	EvStart = "start"
	EvBump  = "bump"
	EvWait  = "wait"
	EvEdge  = "edge"
)

// UIState: Ansicht beim Parken, damit Fortsetzen genau dort weitermacht.
type UIState struct {
	Help      bool `json:"help,omitempty"`
	LogScroll int  `json:"log_scroll,omitempty"`
}

// State: alles, was gespeichert wird.
type State struct {
	Generator   int       `json:"generator_version"`
	Seed        seed.Seed `json:"seed"`
	Mode        Mode      `json:"mode"`
	Turn        uint64    `json:"turn"`
	PlaySeconds int64     `json:"play_seconds"`
	Created     time.Time `json:"created"`
	Pos         Point     `json:"pos"`
	Log         []Entry   `json:"log,omitempty"`
	UI          UIState   `json:"ui"`
	// Desecrated: Datei wurde einmal von außen verändert. Bleibt für immer.
	Desecrated bool `json:"desecrated,omitempty"`
}

// Game: laufendes Spiel.
type Game struct {
	S     State
	stone [FieldH][FieldW]bool
}

// ErrState: gespeicherter Zustand ist unbrauchbar.
var ErrState = errors.New("Spielzustand unbrauchbar")

// New: neue Welt aus dem Seed.
func New(s seed.Seed, mode Mode, now time.Time) *Game {
	g := &Game{S: State{Generator: Generator, Seed: s, Mode: mode, Created: now.UTC(), Pos: Point{FieldW / 2, FieldH / 2}}}
	g.build()
	g.S.Pos = g.free(g.S.Pos)
	g.log(EvStart)
	return g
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
	g.S.Desecrated = g.S.Desecrated || tampered
	if len(g.S.Log) > maxLog {
		g.S.Log = g.S.Log[len(g.S.Log)-maxLog:]
	}
	g.S.UI.LogScroll = min(max(0, g.S.UI.LogScroll), len(g.S.Log))
	g.S.PlaySeconds = max(0, g.S.PlaySeconds)
	g.build()
	g.S.Pos = g.free(Point{min(max(0, s.Pos.X), FieldW-1), min(max(0, s.Pos.Y), FieldH-1)})
	return g, nil
}

// Marshal: Zustand zum Speichern.
func (g *Game) Marshal() ([]byte, error) { return json.Marshal(g.S) }

// build: Steine aus dem Seed (bitgenau gleich für gleichen Seed und Generator).
func (g *Game) build() {
	// Nur PCG.Uint64 (festgelegter Algorithmus), keine Hilfen wie IntN,
	// deren Ausgabe sich mit einer Go-Version ändern dürfte.
	r := rand.NewPCG(g.S.Seed.Value(), uint64(g.S.Generator))
	for y := range FieldH {
		for x := range FieldW {
			g.stone[y][x] = r.Uint64()%9 == 0
		}
	}
}

// Stone: liegt auf dem Feld ein Stein?
func (g *Game) Stone(x, y int) bool {
	return x >= 0 && y >= 0 && x < FieldW && y < FieldH && g.stone[y][x]
}

// free: nächstes freies Feld (spiralförmig gesucht).
func (g *Game) free(p Point) Point {
	for r := 0; r < FieldW; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				q := Point{p.X + dx, p.Y + dy}
				if q.X >= 0 && q.Y >= 0 && q.X < FieldW && q.Y < FieldH && !g.stone[q.Y][q.X] {
					return q
				}
			}
		}
	}
	return p
}

func (g *Game) log(kind string) {
	g.S.Log = append(g.S.Log, Entry{Turn: g.S.Turn, Kind: kind})
	if len(g.S.Log) > maxLog {
		g.S.Log = g.S.Log[len(g.S.Log)-maxLog:]
	}
	g.S.UI.LogScroll = 0
}

// dirs: Bewegung mit hjkl + yubn (Diagonalen), Pfeilen und Ziffernblock.
var dirs = map[string]Point{
	"h": {-1, 0}, "left": {-1, 0}, "4": {-1, 0},
	"l": {1, 0}, "right": {1, 0}, "6": {1, 0},
	"k": {0, -1}, "up": {0, -1}, "8": {0, -1},
	"j": {0, 1}, "down": {0, 1}, "2": {0, 1},
	"y": {-1, -1}, "7": {-1, -1}, "home": {-1, -1},
	"u": {1, -1}, "9": {1, -1}, "pgup": {1, -1},
	"b": {-1, 1}, "1": {-1, 1}, "end": {-1, 1},
	"n": {1, 1}, "3": {1, 1}, "pgdown": {1, 1},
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
	if d, ok := dirs[k]; ok {
		return g.step(d)
	}
	switch k {
	case ".", "5", "space":
		g.S.Turn++
		g.log(EvWait)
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

func (g *Game) step(d Point) bool {
	n := Point{g.S.Pos.X + d.X, g.S.Pos.Y + d.Y}
	switch {
	case n.X < 0 || n.Y < 0 || n.X >= FieldW || n.Y >= FieldH:
		g.log(EvEdge)
	case g.stone[n.Y][n.X]:
		g.log(EvBump)
	default:
		g.S.Pos = n
		g.S.Turn++
		return true
	}
	return true
}

// AddPlay: gespielte Zeit (nur solange das Spiel offen ist).
func (g *Game) AddPlay(d time.Duration) {
	if d > 0 {
		g.S.PlaySeconds += int64(d / time.Second)
	}
}
