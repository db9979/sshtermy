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
	"math/rand/v2"
	"strconv"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/dice"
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
	EvStart     = "start"    // Arg: Startort
	EvArrive    = "arrive"   // Arg: Ort, Arg2: Art
	EvDiscover  = "discover" // Arg: Ort, Arg2: Art
	EvBlocked   = "blocked"  // Arg: Gelände
	EvEdge      = "edge"
	EvWait      = "wait"
	EvDusk      = "dusk"
	EvDawn      = "dawn"
	EvLevel     = "level"      // Arg: neue Stufe
	EvXP        = "xp"         // Arg: Erfahrung, Arg2: Grund (Art des Ortes)
	EvClimbOK   = "climb_ok"   // Arg: Wurf, Arg2: Chance
	EvClimbBad  = "climb_fail" // Arg: Wurf, Arg2: Schaden
	EvHero      = "hero"       // Arg: Name
	EvDeath     = "death"      // Arg: Ursache, Arg2: Gelände
	EvWake      = "wake"       // Arg: Siedlung
	EvRunEnd    = "run_end"    // Arg: Name, Arg2: Ende (Chronik)
	EvGrave     = "grave"      // Arg: Name im Grab (leer)
	EvGraveSalt = "grave_salt" // Arg: Name, Arg2: Salz
	EvRetire    = "retire"     // Arg: Name
	EvRetireNo  = "retire_no"  // nicht in einer Siedlung
	EvRewind    = "rewind"     // Arg: Tag
	EvClimbWarn = "climb_warn" // Arg: Lebenspunkte
	EvSynced    = "synced"     // Arg: Rechner
	// Beute (Arg: Gegenstand als Item.Key)
	EvLoot       = "loot"
	EvLootLost   = "loot_lost" // kein Platz, liegen gelassen
	EvChest      = "chest"     // Arg: Ort
	EvIdent      = "ident"
	EvBroken     = "broken"
	EvDrop       = "drop"
	EvEquip      = "equip"
	EvUnequip    = "unequip"
	EvInvFull    = "inv_full"
	EvUse        = "use"    // Arg2: Menge
	EvUseNo      = "use_no" // Arg: Grundgegenstand, Arg2: full, nothing, battle
	EvThrow      = "throw"
	EvNoShop     = "no_shop"
	EvNoSalt     = "no_salt"     // Arg: Preis
	EvBuy        = "buy"         // Arg2: Preis
	EvSell       = "sell"        // Arg2: Preis
	EvRepair     = "repair"      // Arg: Salz
	EvHaggle     = "haggle"      // Arg: ok, fail, again; Arg2: Wurf
	EvGraveItems = "grave_items" // Arg: Name, Arg2: Zahl
	EvOverload   = "overload"
	// Fraktionen und Aufträge (Arg: Auftrags-ID)
	EvRitual     = "ritual"    // Arg: Fraktion, Arg2: Salz
	EvRitualNo   = "ritual_no" // Arg: place, week
	EvSecret     = "secret"    // Arg: Ort, Arg2: Richtung|Felder
	EvQuestTake  = "quest_take"
	EvQuestStep  = "quest_step" // Arg2: n/N
	EvQuestReady = "quest_ready"
	EvQuestDone  = "quest_done" // Arg2: EP|Salz
	EvQuestDrop  = "quest_drop"
	EvQuestFull  = "quest_full"
	EvRelic      = "relic" // Arg2: Ort
	EvShunned    = "shunned"
	EvNoRest     = "no_rest"
	// Meilenstein 8: Grüfte und Bosse
	EvCryptIn     = "crypt_in"     // Arg: Ort, Arg2: Ebenen
	EvCryptOut    = "crypt_out"    // Arg: Ort
	EvCryptNo     = "crypt_no"     // hier gibt es keine Gruft
	EvCryptFloor  = "crypt_floor"  // Arg: Ebene, Arg2: Ebenen
	EvCryptWoke   = "crypt_woke"   // beim Rasten geweckt
	EvCryptStairs = "crypt_stairs" // hier ist keine Treppe
	EvCryptChest  = "crypt_chest"  // Arg: Salz
	EvBossSeen    = "boss_seen"    // Arg: Gegner
	EvGuardDown   = "guard_down"   // Arg: Gegner, Arg2: Ort
	EvBossFight   = "boss_fight"   // Arg: Gegner
	EvBossDown    = "boss_down"    // Arg: Gegner, Arg2: Ort bzw. Held (Chronik)
	EvSummon      = "summon"       // Arg: Boss, Arg2: Zahl
	EvVictoryRun  = "victory_run"  // Arg: Held, Arg2: Endgegner
)

// Ansichten im Spiel (UIState.Screen).
const (
	ScrMap     = "map"
	ScrSheet   = "sheet"
	ScrVault   = "vault"
	ScrTrophy  = "trophies"
	ScrTalents = "talents"
	ScrDeath   = "death"  // Todesbericht bzw. Ruhestand
	ScrInv     = "inv"    // Inventar (i)
	ScrShop    = "shop"   // Händler (e in der Siedlung)
	ScrQuests  = "quests" // Aufträge (q)
	ScrRep     = "rep"    // Ruf bei den Fraktionen (r)
	ScrSpells  = "spells" // Zauberbuch (z)
	ScrStory   = "story"  // Hauptgeschichte (g)
)

// UIState: Ansicht beim Parken, damit Fortsetzen genau dort weitermacht.
type UIState struct {
	Help      bool   `json:"help,omitempty"`
	Screen    string `json:"screen,omitempty"` // "" Gegend, sonst ScrMap/ScrSheet/ScrTalents
	LogScroll int    `json:"log_scroll,omitempty"`
	Sel       int    `json:"sel,omitempty"`     // Zeile im Heldenbogen bzw. Talentstufe
	Cols      int    `json:"-"`                 // so viele Bilder nebeneinander zeigt die Ansicht gerade, 0 = Liste
	Tree      int    `json:"tree,omitempty"`    // Talentbaum 0/1
	Confirm   string `json:"confirm,omitempty"` // wartet auf Bestätigung (gefährlicher Aufstieg, Ruhestand)
	Side      int    `json:"side,omitempty"`    // Händler: 0 Ware, 1 Gepäck
	Filter    int    `json:"filter,omitempty"`  // Inventar-Filter
	Pick      int    `json:"pick,omitempty"`    // Werkbank: gewählter Stein
	Legend    int    `json:"legend,omitempty"`  // Zeichenerklärung: 0 von selbst, 1 an, 2 aus
	Zoom      int    `json:"zoom,omitempty"`    // Karte: 0 klein, 1 mittel, 2 groß (+ und -)
	Tour      int    `json:"tour,omitempty"`    // Rundgang „Erste Schritte“: Karte 1…TourCards, 0 aus
	NoMini    bool   `json:"noMini,omitempty"`  // Minikarte der Gruft zugeklappt (o)
	TourAt    int64  `json:"tourAt,omitempty"`  // Schritte, bei denen diese Karte begann
}

// ZoomMax: größte Zoomstufe der Karte.
const ZoomMax = 2

// LegendAuto: so lange zeigt die Gegend die Zeichenerklärung von selbst.
const LegendAuto = 3600

// LegendShown: Zeichenerklärung in der Gegend zeigen? In der ersten
// Spielstunde von selbst, danach eingeklappt; o schaltet um.
func (g *Game) LegendShown() bool {
	switch g.S.UI.Legend {
	case 1:
		return true
	case 2:
		return false
	}
	return g.S.PlaySeconds < LegendAuto
}

// WorldState: die Welt im Spielstand.
type WorldState struct {
	Size     world.Size     `json:"size"`
	Start    Point          `json:"start"`
	Places   []world.Place  `json:"places,omitempty"`
	Patch    []byte         `json:"patch,omitempty"`   // übermaltes Gelände (eigenes Abenteuer)
	Seen     []byte         `json:"seen,omitempty"`    // erkundete Felder, ein Bit je Feld
	Found    []int          `json:"found,omitempty"`   // entdeckte Orte (Index in Places)
	Visited  []int          `json:"visited,omitempty"` // betretene Orte
	Graves   []Grave        `json:"graves,omitempty"`
	Rep      map[string]int `json:"rep,omitempty"`       // Ruf je Fraktion (bleibt über Läufe, halbiert)
	Rituals  map[string]int `json:"rituals,omitempty"`   // Siedlung → Woche des letzten Salzteilens
	Bosses   []int          `json:"bosses,omitempty"`    // Orte, deren Herr besiegt ist
	BossSeen []int          `json:"boss_seen,omitempty"` // Orte, deren Herr man gesehen hat
	Guards   []int          `json:"guards,omitempty"`    // Orte, deren Wächter besiegt ist
	Talked   map[string]int `json:"talked,omitempty"`    // Gespräche: Person bzw. Chronik → Tag bzw. Woche
	Nemesis  *Nemesis       `json:"nemesis,omitempty"`   // Erzfeind mit Gedächtnis
	Power    map[string]int `json:"power,omitempty"`     // Macht der Fraktionen (Kriege)
	WarWeek  int            `json:"war_week,omitempty"`  // zuletzt nachgerechnete Woche
	Chests   []string       `json:"chests,omitempty"`    // geöffnete Gruft-Truhen (Ort:Ebene)
	Shrines  []string       `json:"shrines,omitempty"`   // benutzte Schreine (Ort:Ebene)
	Riddles  []string       `json:"riddles,omitempty"`   // gelöste oder verschlossene Pforten (Ort:Ebene)
	Hoards   []Hoard        `json:"hoards,omitempty"`    // entdeckte Schatzkammern
	Story    StoryState     `json:"story,omitempty"`     // Hauptgeschichte
	Pins     []Pin          `json:"pins,omitempty"`      // Wegmarken (n)
	Heirs    []Heir         `json:"heirs,omitempty"`     // Erbtruhe, bleibt über alle Helden
	Given    []string       `json:"given,omitempty"`     // eigene Gegenstände, die es schon gab (module.go)

	Abyss     *Abyss `json:"abyss,omitempty"`      // Abgrund, nach dem Sieg dieses Helden
	AbyssBest int    `json:"abyss_best,omitempty"` // tiefste Ebene aller Helden dieser Welt
}

// State: alles, was gespeichert wird.
type State struct {
	Generator   int             `json:"generator_version"`
	ID          string          `json:"id"` // Welt-Kennung (Sync)
	Seed        seed.Seed       `json:"seed"`
	Mode        Mode            `json:"mode"`
	Turn        uint64          `json:"turn"`
	Minute      int64           `json:"minute"` // Weltzeit seit Tag 1, 0 Uhr
	PlaySeconds int64           `json:"play_seconds"`
	Created     time.Time       `json:"created"`
	Pos         Point           `json:"pos"`
	Home        Point           `json:"home"` // letzte Siedlung (Erwachen nach dem Tod)
	World       WorldState      `json:"world"`
	Hero        Hero            `json:"hero"`
	RNG         []byte          `json:"rng,omitempty"` // Zustand des Würfels (PCG)
	Log         []Entry         `json:"log,omitempty"`
	Chronicle   []Entry         `json:"chronicle,omitempty"` // bleibt über Läufe
	Death       *Report         `json:"death,omitempty"`     // Bericht, der gerade gezeigt wird
	HallPending []Report        `json:"hall_pending,omitempty"`
	Finds       map[string]Find `json:"finds,omitempty"`  // Fundbuch, bleibt über alle Helden
	Daily       string          `json:"daily,omitempty"`  // Tageslauf (Datum), sonst leer
	Module      *Module         `json:"module,omitempty"` // eigenes Abenteuer (adventure.go)
	Hard        int             `json:"hard,omitempty"`   // Schwierigkeit (HardTale … HardMax)
	Snap        bool            `json:"snap,omitempty"`   // Rückblick-Stand fällig
	Battle      *Battle         `json:"battle,omitempty"`
	After       *Aftermath      `json:"after,omitempty"` // letzter Kampf: Beute und Zahlen
	Rise        *Rise           `json:"rise,omitempty"`  // Aufstieg, noch nicht angesehen
	Calm        int             `json:"calm,omitempty"`  // Schritte ohne Begegnung
	Roam        []Roamer        `json:"roam,omitempty"`  // Wesen auf der Karte in der Nähe
	Shop        *Shop           `json:"shop,omitempty"`
	Sold        []Sold          `json:"sold,omitempty"`  // zum Rückkauf (buyback.go)
	Crypt       *Crypt          `json:"crypt,omitempty"` // Held in einer Gruft
	Light       int             `json:"light,omitempty"` // Züge mit Fackellicht
	Quests      []Quest         `json:"quests,omitempty"`
	QuestsDone  []Quest         `json:"quests_done,omitempty"` // zuletzt erledigt oder aufgegeben
	Board       *Board          `json:"board,omitempty"`
	StoryDone   []string        `json:"story_done,omitempty"` // erzählte Aufträge dieser Welt
	Met         []string        `json:"met,omitempty"`        // besuchte Spuren der Mitspieler
	Picks       []string        `json:"picks,omitempty"`      // offene Entscheidungen (Auftrag)
	Fates       []Fate          `json:"fates,omitempty"`      // getroffene Entscheidungen
	Way         string          `json:"way,omitempty"`        // offenes Ereignis unterwegs
	Ways        []WayDone       `json:"ways,omitempty"`       // erlebte Ereignisse, das jüngste zuletzt
	WayAt       int64           `json:"way_at,omitempty"`     // Schritte beim letzten Ereignis
	UI          UIState         `json:"ui"`
	Town        *TownVisit      `json:"town,omitempty"` // im Ortsplan einer Siedlung
	// Desecrated: Datei wurde einmal von außen verändert. Bleibt für immer.
	Desecrated bool `json:"desecrated,omitempty"`
}

// Game: laufendes Spiel.
type Game struct {
	S   State
	W   *world.World
	rng *rand.PCG

	lastRoll, lastAC int               // letzter Treffer am Helden (für den Todesbericht)
	spots            []Spot            // Stellen in der Wildnis, aus dem Seed
	plans            map[int]*TownPlan // Ortspläne (aus Seed, nie gespeichert)
	leaping          bool              // Kraft „sprung“ wirkt gerade (kein Sprung vom Sprung)
	Voice            Voice             // freies Gespräch (voice.go)
	traces           []Trace           // Spuren der Mitspieler (traces.go)
	fresh            []string          // gerade geschaffte Erfolge (Meldung)
	palNext          bool              // der Gefährte kämpft mit (Herren werden zäher)
	mateNext         string            // Begleiter mit anderer Rolle im nächsten Kampf
	stormNext        int               // nächster Kampf ist ein Sturm auf eine Siedlung (Stufe)
	warList          []int             // umkämpfte Siedlungen (WarPlaces, nie gespeichert)
	echoNext         int               // nächster Kampf ist ein Zweikampf mit dem Wiedergänger
	leadNext         []string          // nächster Kampf: Eigenschaften des Anführers
	ambushNext       bool              // nächster Kampf beginnt als Hinterhalt
	looting          *Aftermath        // Kampfende: Beute wird gesammelt statt eingesteckt
	wildNext         int               // nächster Kampf: Gegner mindestens auf dieser Stufe (Zone)
	surpriseNext     bool              // nächster Kampf: der Held überrascht den Gegner
	zones            []uint8           // Gefahrenzone je Feld + 1 (0 = noch nicht berechnet)
	surprised        bool              // Eintrag dazu steht noch aus
	vaults           []string          // Art der Gruft je Ort (vaults.go, nie gespeichert)
	lords            []int             // Orte der Herren (lordPlaces, nie gespeichert)
}

// ErrState: gespeicherter Zustand ist unbrauchbar.
var ErrState = errors.New("Spielzustand unbrauchbar")

// New: neue Welt aus dem Seed. Große Welten brauchen einen Moment.
func New(ctx context.Context, s seed.Seed, mode Mode, size world.Size, now time.Time) (*Game, error) {
	w, err := world.Generate(ctx, s.Value(), size)
	if err != nil {
		return nil, err
	}
	return begin(w, s, mode, now), nil
}

// begin: erster Zug in einer Welt.
func begin(w *world.World, s seed.Seed, mode Mode, now time.Time) *Game {
	g := &Game{W: w, S: State{Generator: w.Gen, Seed: s, Mode: mode, Created: now.UTC(), Minute: startMinute}}
	g.S.World = WorldState{Size: w.Size, Start: w.Start, Places: w.Places, Patch: w.Patch()}
	g.S.Pos, g.S.Home = w.Start, w.Start
	g.S.ID = worldID(s, g.S.Created)
	g.S.World.Seen = make([]byte, (w.W*w.H+7)/8)
	g.rng = rand.NewPCG(s.Value(), 0xd1ce)
	g.look()
	name := ""
	if i := w.PlaceAt(w.Start.X, w.Start.Y); i >= 0 {
		name = w.Places[i].Name
	}
	g.log(EvStart, name, "")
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
	if len(s.World.Places) == 0 || !world.ValidSize(s.World.Size) {
		// Spielstand aus dem Gerüst (Meilenstein 1): Welt aus demselben Seed anlegen
		ng, err := New(context.Background(), s.Seed, s.Mode, world.Medium, s.Created)
		if err != nil {
			return nil, ErrState
		}
		ng.S.Turn, ng.S.PlaySeconds, ng.S.Desecrated = s.Turn, s.PlaySeconds, s.Desecrated
		g = ng
		s.RNG = nil
	} else {
		w, err := world.Restore(s.Seed.Value(), s.Generator, s.World.Size, s.World.Places, s.World.Start)
		if err != nil {
			return nil, ErrState
		}
		if w.SetPatch(s.World.Patch) != nil {
			return nil, ErrState
		}
		g.W, g.vaults = w, nil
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
		visited := g.S.World.Visited[:0:0]
		for _, i := range g.S.World.Visited {
			if i >= 0 && i < len(w.Places) && !contains(visited, i) {
				visited = append(visited, i)
			}
		}
		g.S.World.Visited = visited
		if !w.In(s.Pos.X, s.Pos.Y) || !world.Passable(w.At(s.Pos.X, s.Pos.Y).Biome) && w.At(s.Pos.X, s.Pos.Y).Biome != world.Water {
			g.S.Pos = w.Start
		}
	}
	if g.S.ID == "" {
		g.S.ID = worldID(g.S.Seed, g.S.Created)
	}
	if !g.W.In(g.S.Home.X, g.S.Home.Y) || !world.Passable(g.W.At(g.S.Home.X, g.S.Home.Y).Biome) || (g.S.Home == Point{}) {
		g.S.Home = g.W.Start
	}
	g.sanitizeModule()
	g.sanitizeChest()
	graves := g.S.World.Graves[:0:0]
	for _, gr := range g.S.World.Graves {
		if g.W.In(gr.X, gr.Y) && len(graves) < 1000 {
			gr.Salt = max(gr.Salt, 0)
			items := gr.Items[:0:0]
			for _, it := range gr.Items {
				if it.valid() && len(items) < MaxInv+NumEquip {
					items = append(items, it)
				}
			}
			gr.Items = items
			graves = append(graves, gr)
		}
	}
	g.S.World.Graves = graves
	if len(g.S.Chronicle) > maxChronicle {
		g.S.Chronicle = g.S.Chronicle[len(g.S.Chronicle)-maxChronicle:]
	}
	if g.S.Death != nil && g.S.UI.Screen != ScrDeath {
		g.S.Death = nil
	}
	if g.S.Death == nil && g.S.UI.Screen == ScrDeath {
		g.S.UI.Screen = ""
	}
	g.rng = rand.NewPCG(g.S.Seed.Value(), 0xd1ce)
	if len(s.RNG) > 0 && g.rng.UnmarshalBinary(s.RNG) != nil {
		g.rng = rand.NewPCG(g.S.Seed.Value()^g.S.Turn, 0xd1ce)
	}
	if g.S.Hero.Valid() {
		g.S.Hero.sanitize()
		g.S.Hero.giveKit() // Held aus einem Stand vor der Beute
	} else {
		g.S.Hero = Hero{} // Spielstand ohne Held: die Oberfläche bietet die Erschaffung an
	}
	switch g.S.UI.Screen {
	case "", ScrMap, ScrSheet, ScrTalents, ScrDeath, ScrInv, ScrShop, ScrQuests, ScrRep, ScrSpells, ScrStory, ScrCraft, ScrAfter, ScrVault, ScrChest, ScrRise, ScrShrine, ScrGamble, ScrBeasts, ScrLife, ScrMut, ScrCook, ScrSecrets, ScrPal, ScrRiddle, ScrFate, ScrEcho, ScrWay, ScrWayEcho, ScrTrek, ScrTrophy, ScrHoard:
	default:
		g.S.UI.Screen = ""
	}
	if s := g.S.Shop; s != nil && (s.Place < 0 || s.Place >= len(g.W.Places)) {
		g.S.Shop = nil
	}
	if s := g.S.Shop; s != nil {
		stock := s.Stock[:0:0]
		for _, it := range s.Stock {
			if it.valid() {
				stock = append(stock, it)
			}
		}
		s.Stock = stock
	}
	g.sanitizeQuests()
	g.sanitizeAbyss()
	g.sanitizeCrypt()
	g.sanitizeShrine()
	g.sanitizeRiddles()
	g.sanitizeHoards()
	g.sanitizeFates()
	g.sanitizeWays()
	g.sanitizeTrek()
	g.sanitizeMutations()
	g.sanitizeFood()
	g.sanitizeSecrets()
	g.sanitizePal()
	g.S.Hero.sanitizeVial()
	g.sanitizeStory()
	g.sanitizeTown()
	g.sanitizeLively()
	g.sanitizeRoam()
	g.S.UI.Filter = min(max(g.S.UI.Filter, 0), NumFilters-1)
	g.S.UI.Side = min(max(g.S.UI.Side, 0), 2)
	g.pruneSold()
	if b := g.S.Battle; b != nil && !b.valid() {
		g.S.Battle = nil
	}
	if g.NeedsHero() {
		g.S.Battle = nil
	}
	g.sanitizeAfter()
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

// Marshal: Zustand zum Speichern.
func (g *Game) Marshal() ([]byte, error) {
	if b, err := g.rng.MarshalBinary(); err == nil {
		g.S.RNG = b
	}
	return json.Marshal(g.S)
}

// NeedsHero: Welt ohne Held (neu oder aus einem älteren Spielstand).
func (g *Game) NeedsHero() bool { return !g.S.Hero.Valid() }

// SetHero: Held und Todesmodus festlegen (nur einmal je Lauf).
func (g *Game) SetHero(h Hero, mode Mode) bool {
	if !g.NeedsHero() || !h.Valid() {
		return false
	}
	switch mode {
	case Lenient, Normal, Iron:
	default:
		return false
	}
	g.S.Hero, g.S.Mode = h, mode
	g.S.Hero.Run = g.runID()
	g.S.Hero.giveKit()
	g.S.Death, g.S.Snap, g.S.Battle, g.S.After, g.S.Calm = nil, true, nil, nil, 2*calmAfter
	g.S.Roam = nil
	g.S.Rise = nil
	if g.S.UI.Screen == ScrDeath {
		g.S.UI.Screen = ""
	}
	g.log(EvHero, h.Name, "")
	g.chronicle(EvHero, h.Name, h.Class)
	g.look() // Sicht des Volkes
	// Neue Herren hüten die Siegel: jeder Held erlebt die Geschichte von
	// vorn. Gefundene Chronikseiten bleiben der Welt erhalten.
	g.S.World.Bosses, g.S.World.BossSeen, g.S.World.Guards, g.S.World.Chests, g.S.StoryDone = nil, nil, nil, nil, nil
	g.S.World.Riddles, g.S.World.Hoards = nil, nil
	g.S.Picks, g.S.Fates = nil, nil
	g.S.Way, g.S.Ways, g.S.WayAt = "", nil, 0
	g.S.World.Abyss = nil
	g.lords = nil
	g.beginTale()
	g.storyCheck()
	if g.S.Turn == 0 {
		g.S.UI.Tour = 1 // erster Held dieser Welt: Rundgang
	}
	return true
}

func (g *Game) log(kind, arg, arg2 string) {
	e := Entry{Turn: g.S.Turn, Minute: g.S.Minute, Kind: kind, Arg: arg, Arg2: arg2}
	g.remember(e)
	if kind == EvFirst {
		return // steht schon als Ankunft im Protokoll
	}
	g.S.Log = append(g.S.Log, e)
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
	r := world.Sight(g.W.At(g.S.Pos.X, g.S.Pos.Y).Biome) + g.S.Hero.Effect("sight")
	if g.Season() == Summer {
		r++
	}
	if g.Weather() == WFog {
		r = max(2, r-2)
	}
	if g.Night() {
		r = max(2, r-max(0, 3-g.S.Hero.Effect("night_sight")))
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
		if !contains(g.S.World.Found, i) && g.Visible(pl.X, pl.Y) && (!g.Deep() || i == g.Camp()) {
			g.S.World.Found = append(g.S.World.Found, i)
			if !g.NeedsHero() {
				g.S.Hero.Stats.Found++
			}
			if pl.X != p.X || pl.Y != p.Y {
				g.log(EvDiscover, pl.Name, string(pl.Kind))
			}
			g.xp(20, string(pl.Kind))
		}
	}
	g.lookSpots()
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
	defer g.dailyCheck()
	defer g.keepsakes()
	defer g.showRise()
	defer g.resumeAfter()
	defer func() {
		if before := g.S.UI.Tour; before > 0 {
			g.tourCheck(k)
			changed = changed || g.S.UI.Tour != before
		}
	}()
	if g.S.UI.Help {
		switch k {
		case "esc", "f1", "?", "q":
			g.S.UI.Help = false
			return true
		}
		return false
	}
	switch k {
	case "f1", "?":
		g.S.UI.Help = true
		return true
	}
	if g.S.UI.Screen != "" {
		return g.screenKey(k)
	}
	if g.NeedsHero() {
		return false
	}
	if g.S.Battle != nil {
		return g.battleKey(k)
	}
	if g.InCrypt() {
		if ok, changed := g.cryptKey(k); ok {
			return changed
		}
		switch k {
		case "e", "s":
			return false
		}
	}
	confirm := g.S.UI.Confirm
	g.S.UI.Confirm = ""
	if g.S.Town != nil {
		if ok, changed := g.townKey(k); ok {
			return changed
		}
	}
	if d, ok := dirs[k]; ok {
		return g.step(d, confirm != "" && confirm == keyOf(d))
	}
	switch k {
	case ".", "5", "space":
		g.S.Turn++
		g.tick()
		g.pass(10)
		if last := len(g.S.Log) - 1; last >= 0 && g.S.Log[last].Kind == EvWait {
			g.S.Log = g.S.Log[:last] // langes Rasten: eine Zeile, nicht hundert
		}
		g.log(EvWait, "", "")
		g.gather()
		g.forage()
		g.roam(true)
		h := &g.S.Hero
		h.HP, h.MP, h.SP = min(h.HP+1, h.MaxHP()), min(h.MP+1, h.MaxMP()), min(h.SP+2, h.MaxSP())
		return true
	case "v":
		if g.S.After == nil {
			return false
		}
		g.S.UI.Screen, g.S.UI.Sel = ScrAfter, 0
		return true
	case "m":
		g.S.UI.Screen, g.S.UI.Sel = ScrMap, 0
		return true
	case "c":
		g.S.UI.Screen, g.S.UI.Sel = ScrSheet, 0
		return true
	case "t":
		g.S.UI.Screen, g.S.UI.Sel, g.S.UI.Tree = ScrTalents, 0, 0
		return true
	case "i":
		g.S.UI.Screen, g.S.UI.Sel = ScrInv, 0
		return true
	case "e":
		return g.openShop()
	case "q":
		if g.openFate() {
			return true // erst die offene Entscheidung
		}
		g.S.UI.Screen, g.S.UI.Sel, g.S.UI.Side = ScrQuests, 0, 0
		if g.CurrentBoard() != nil && len(g.S.Quests) == 0 {
			g.S.UI.Side = 1 // in der Siedlung ohne Aufträge gleich den Anschlag
		}
		return true
	case "r":
		g.S.UI.Screen, g.S.UI.Sel = ScrRep, 0
		return true
	case "z":
		g.S.UI.Screen, g.S.UI.Sel = ScrSpells, g.activeIndex()
		return true
	case "g":
		g.S.UI.Screen, g.S.UI.Sel = ScrStory, 0
		return true
	case "w":
		g.S.UI.Screen, g.S.UI.Sel, g.S.UI.Side, g.S.UI.Pick = ScrCraft, 0, 0, 0
		return true
	case "F":
		g.S.UI.Screen, g.S.UI.Sel = ScrVault, 0
		return true
	case "M":
		if len(g.S.Hero.MutOffer) == 0 {
			return confirm != ""
		}
		g.S.UI.Screen, g.S.UI.Sel = ScrMut, 0
		return true
	case "Z":
		if g.InCrypt() {
			return false
		}
		g.S.UI.Screen, g.S.UI.Sel, g.S.UI.Side = ScrTrek, 0, 0
		return true
	case "C":
		g.S.UI.Screen, g.S.UI.Sel = ScrPal, 0
		return true
	case "G":
		g.S.UI.Screen, g.S.UI.Sel = ScrSecrets, 0
		return true
	case "a":
		return g.speak()
	case "K":
		g.openStation(StFire)
		return true
	case "B":
		g.S.UI.Screen, g.S.UI.Sel = ScrBeasts, 0
		return true
	case "E":
		g.S.UI.Screen, g.S.UI.Sel = ScrTrophy, 0
		return true
	case "L":
		g.S.UI.Screen, g.S.UI.Sel = ScrLife, max(0, len(g.S.Hero.Life)-1)
		return true
	case "T":
		g.S.UI.Screen, g.S.UI.Sel, g.S.UI.Side = ScrChest, 0, 0
		return true
	case "s":
		return g.shareSalt()
	case "p":
		return g.TogglePin()
	case "+", "=":
		if g.S.UI.Zoom < ZoomMax {
			g.S.UI.Zoom++
			return true
		}
	case "-":
		if g.S.UI.Zoom > 0 {
			g.S.UI.Zoom--
			return true
		}
	case "esc":
		if g.S.UI.Tour > 0 {
			g.S.UI.Tour = 0 // Rundgang beenden
			return true
		}
	case "o":
		if g.LegendShown() {
			g.S.UI.Legend = 2
		} else {
			g.S.UI.Legend = 1
		}
		return true
	case ">", "enter":
		if k == "enter" && (g.sleepCamp() || g.openSpot()) {
			return true
		}
		if k == "enter" && (g.Deep() || g.CryptDepth(g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y)) == 0) {
			return g.enterTown() || confirm != ""
		}
		return g.enterCrypt()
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
	return confirm != ""
}

// tick: nach jedem Zug (Rückblick-Stand unterwegs).
func (g *Game) tick() {
	if g.S.Turn%snapEvery == 0 {
		g.S.Snap = true
	}
}

// pass: Zeit vergeht; Dämmerung und Morgen kommen ins Protokoll.
func (g *Game) pass(minutes int) {
	before := g.Night()
	from := g.S.Minute
	g.S.Minute += int64(minutes)
	g.warTick()
	g.storyPass(from)
	g.palPass(minutes)
	g.mountPass()
	g.seasonPass(from)
	switch after := g.Night(); {
	case after && !before:
		g.log(EvDusk, "", "")
	case before && !after:
		g.log(EvDawn, "", "")
	}
}

func (g *Game) step(d Point, confirmed bool) bool {
	n := Point{X: g.S.Pos.X + d.X, Y: g.S.Pos.Y + d.Y}
	if !g.W.In(n.X, n.Y) {
		g.log(EvEdge, "", "")
		return true
	}
	if g.Deep() && !g.inCamp(n) {
		g.log(EvMist, "", "")
		return true
	}
	c := g.W.At(n.X, n.Y)
	if !g.canStep(n) {
		if c.Biome == world.Water && g.S.Hero.Boat && !g.Deep() {
			g.log(EvStorm, "", "")
			return true
		}
		if last := len(g.S.Log) - 1; last < 0 || g.S.Log[last].Kind != EvBlocked || g.S.Log[last].Arg != biomeKey(c.Biome) {
			g.log(EvBlocked, biomeKey(c.Biome), "")
		}
		return true
	}
	if c.Biome == world.Mount && g.W.At(g.S.Pos.X, g.S.Pos.Y).Biome != world.Mount {
		// Aufstieg ins Gebirge: Kletterprobe (Stärke), Chance vorher bekannt
		bonus, dc := g.ClimbBonus(), ClimbDC
		h := &g.S.Hero
		if h.HP <= ClimbMaxDamage && !confirmed {
			// Schutz vor dummen Toden: ein Sturz könnte tödlich sein
			g.S.UI.Confirm = keyOf(d)
			g.log(EvClimbWarn, strconv.Itoa(h.HP), strconv.Itoa(dice.Chance(bonus, dc, dice.Plain)))
			return true
		}
		r := g.check(bonus, dc, dice.Plain)
		g.S.Turn++
		g.tick()
		if !r.OK {
			dmg := dice.D(g.rng, ClimbMaxDamage)
			h.HP -= dmg
			g.pass(30)
			g.log(EvClimbBad, strconv.Itoa(r.Total()), strconv.Itoa(dmg))
			if h.HP <= 0 {
				g.die(CauseFall, biomeKey(c.Biome), r.Total(), dc)
			}
			return true
		}
		h.Stats.Climbs++
		g.log(EvClimbOK, strconv.Itoa(r.Total()), strconv.Itoa(dice.Chance(bonus, dc, dice.Plain)))
	}
	from := g.S.Pos
	g.S.Pos = n
	g.S.Turn++
	g.tick()
	g.S.Hero.Stats.Steps++
	cost := g.StepCost(c.Biome)
	if g.Frozen(n.X, n.Y) {
		cost += cost / 2 // tiefer Schnee
	}
	g.pass(cost)
	g.look()
	g.takeGrave()
	g.dig()
	if h := &g.S.Hero; h.Overloaded() && h.Stats.Steps%20 == 1 {
		g.log(EvOverload, "", "")
	}
	g.zoneStep(from)
	if g.W.PlaceAt(n.X, n.Y) < 0 {
		if g.echo() || g.traceStep() || g.wayStep(c.Biome) {
			return true
		}
		if i := g.RoamAt(n.X, n.Y); i >= 0 {
			g.roamMeet(i, false)
			return true
		}
		if g.roam(false); g.S.Battle == nil {
			g.maybeEncounter(c.Biome)
		}
		return true
	}
	if i := g.W.PlaceAt(n.X, n.Y); i >= 0 {
		pl := g.W.Places[i]
		g.log(EvArrive, pl.Name, string(pl.Kind))
		if !contains(g.S.World.Visited, i) {
			g.S.World.Visited = append(g.S.World.Visited, i)
			g.S.Hero.Stats.Visited++
			g.log(EvFirst, pl.Name, string(pl.Kind))
			xp := int64(15)
			if pl.Kind == world.Town {
				xp = 30
			}
			g.xp(xp, string(pl.Kind))
			g.chest(pl)
		}
		g.questArrive(i)
		if pl.Kind == world.Village || pl.Kind == world.Town {
			g.S.Snap = true
			g.S.Calm = calmAfter
			if g.silent(i) {
				// eingefroren: niemand macht auf
			} else if g.Shunned(i) {
				g.log(EvNoRest, g.PlaceFaction(i), "")
			} else {
				g.S.Hero.Restore() // Herberge: ausgeruht weiter
				g.S.Home = n
			}
		}
	}
	return true
}

// ClimbDC: Schwierigkeit des Aufstiegs ins Gebirge; ein Sturz kostet
// bis zu ClimbMaxDamage Lebenspunkte.
const (
	ClimbDC        = 12
	ClimbMaxDamage = 4
)

// keyOf: Taste einer Richtung (für die Bestätigung).
func keyOf(d Point) string {
	for _, k := range []string{"h", "j", "k", "l", "y", "u", "b", "n"} {
		if dirs[k] == d {
			return k
		}
	}
	return ""
}

// ClimbBonus: Bonus der Kletterprobe.
func (g *Game) ClimbBonus() int {
	return g.S.Hero.mod("str") + g.S.Hero.Effect("climb") + g.S.Hero.Effect("all_checks")
}

// StepCost: Minuten für einen Schritt, mit Volk, Hintergrund und Talenten.
func (g *Game) StepCost(b world.Biome) int {
	if b == world.Water {
		return g.waterCost()
	}
	cost := g.seasonCost(b, world.Cost(b))
	h := &g.S.Hero
	switch {
	case b == world.Swamp && h.Effect("swamp_walk") > 0, b == world.Forest && h.Effect("forest_walk") > 0:
		cost = world.Cost(world.Plain)
	}
	cost = max(1, cost*(100-min(min(h.Effect("travel"), 50)+g.mountSpeed(b), travelCap))/100)
	if h.Overloaded() {
		cost *= 2
	}
	return cost
}

// xp: Erfahrung mit Eintrag im Protokoll.
func (g *Game) xp(n int64, why string) {
	if g.NeedsHero() {
		return
	}
	n = g.loreXP(n)
	g.log(EvXP, strconv.FormatInt(n, 10), why)
	g.climbLevels(n)
}

// Talent: Kennung des Talents unter der Auswahl im Talentbildschirm.
func (g *Game) SelTalent() (content.Talent, bool) {
	cl, ok := content.Get().Class(g.S.Hero.Class)
	if !ok || g.S.UI.Tree < 0 || g.S.UI.Tree >= len(cl.Trees) {
		return content.Talent{}, false
	}
	ts := content.Get().TreeTalents(cl.Trees[g.S.UI.Tree])
	if g.S.UI.Sel < 0 || g.S.UI.Sel >= len(ts) {
		return content.Talent{}, false
	}
	return ts[g.S.UI.Sel], true
}

// screenKey: Tasten in Übersicht, Heldenbogen und Talenten.
func (g *Game) screenKey(k string) bool {
	ui := &g.S.UI
	if ui.Screen == ScrDeath {
		switch k {
		case "enter", "esc", "space", "q":
			// Bericht gelesen; nach einem Eisen-Tod folgt die Erschaffung
			g.S.Death, ui.Screen = nil, ""
			return true
		}
		return false
	}
	confirm := ui.Confirm
	ui.Confirm = ""
	if g.NeedsHero() {
		return false
	}
	switch ui.Screen {
	case ScrAfter:
		return g.afterKey(k, confirm)
	case ScrInv:
		ui.Confirm = confirm
		return g.invKey(k)
	case ScrShop:
		return g.shopKey(k)
	case ScrQuests:
		ui.Confirm = confirm
		return g.questKey(k)
	case ScrSpells:
		return g.bookKey(k)
	case ScrStory:
		ui.Confirm = confirm
		return g.storyKey(k)
	case ScrCraft:
		return g.craftKey(k, confirm)
	case ScrMap:
		ts := g.TravelTargets()
		switch k {
		case "tab", "down", "j":
			if len(ts) > 0 {
				ui.Sel = (ui.Sel + 1) % len(ts)
			}
			return true
		case "shift+tab", "up", "k":
			if len(ts) > 0 {
				ui.Sel = (ui.Sel + len(ts) - 1) % len(ts)
			}
			return true
		case "enter":
			if ui.Sel < len(ts) {
				return g.Travel(ts[ui.Sel])
			}
			return false
		}
	case ScrVault:
		return g.vaultKey(k)
	case ScrChest:
		return g.chestKey(k)
	case ScrBeasts:
		return g.beastKey(k)
	case ScrTrace:
		return g.traceKey(k)
	case ScrTrophy:
		return g.trophyKey(k)
	case ScrMut:
		ui.Confirm = confirm
		return g.mutKey(k)
	case ScrSecrets:
		return g.secretKey(k)
	case ScrCook:
		return g.cookKey(k)
	case ScrTrek:
		return g.trekKey(k, confirm)
	case ScrPal:
		return g.palKey(k, confirm)
	case ScrLife:
		return g.listKey(k, "L", len(g.S.Hero.Life))
	case ScrRise:
		return g.riseKey(k)
	case ScrGamble:
		return g.gambleKey(k)
	case ScrRiddle:
		return g.riddleKey(k)
	case ScrShrine:
		return g.shrineKey(k)
	case ScrHoard:
		return g.hoardKey(k)
	case ScrWay, ScrWayEcho:
		return g.wayKey(k)
	case ScrFate:
		return g.fateKey(k)
	case ScrEcho:
		return g.echoKey(k)
	case ScrRep:
		switch k {
		case "esc", "q", "r":
			ui.Screen = ""
			return true
		case "up", "k":
			ui.Sel = max(0, ui.Sel-1)
			return true
		case "down", "j":
			ui.Sel = min(len(content.Get().Quests.Factions)-1, ui.Sel+1)
			return true
		}
		return false
	}
	switch k {
	case "esc", "q":
		ui.Screen = ""
		return true
	case "m", "c", "t":
		want := map[string]string{"m": ScrMap, "c": ScrSheet, "t": ScrTalents}[k]
		if ui.Screen == want {
			ui.Screen = ""
		} else {
			ui.Screen, ui.Sel, ui.Tree = want, 0, 0
		}
		return true
	}
	switch ui.Screen {
	case ScrSheet:
		switch k {
		case "up", "k":
			ui.Sel = (ui.Sel + 5) % 6
		case "down", "j":
			ui.Sel = (ui.Sel + 1) % 6
		case "enter", "+", "space":
			if g.S.Hero.SpendAttr(ui.Sel) {
				return true
			}
			return confirm != ""
		case "R":
			ui.Confirm = confirm
			return g.retire()
		default:
			return confirm != ""
		}
		return true
	case ScrTalents:
		switch k {
		case "up", "k":
			ui.Sel = max(0, ui.Sel-1)
		case "down", "j":
			ui.Sel = min(5, ui.Sel+1)
		case "left", "h", "right", "l", "tab":
			ui.Tree = 1 - ui.Tree
		case "enter", "space":
			if t, ok := g.SelTalent(); ok && g.S.Hero.Learn(t.ID) {
				if t.Effects["fame"] > 0 {
					g.famous()
				}
				if sp, ok := spellOf(t.Spell); ok {
					g.log(EvLearn, sp.ID, "talent")
				}
				return true
			}
			return false
		default:
			return false
		}
		return true
	}
	return false
}

// biomeKey: Gelände als festes Wort fürs Protokoll.
func biomeKey(b world.Biome) string {
	return b.Key()
}

// Scenery: Landschaft, in der der Held steht (Bilder grund/<name>).
func (g *Game) Scenery() string {
	if g.InCrypt() {
		return g.VaultHere()
	}
	if g.InTown() {
		return "dorf"
	}
	switch g.W.At(g.S.Pos.X, g.S.Pos.Y).Biome {
	case world.Snow:
		return "schnee"
	case world.Forest:
		return "wald"
	case world.Swamp:
		return "moor"
	case world.Sand, world.Water, world.Deep:
		return "kueste"
	case world.Hill, world.Mount:
		return "berge"
	}
	return "heide"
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
