package game

import (
	"maps"
	"slices"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Nach dem Kampf (Dominik 2026-12-22: „Kampf sollte nicht so abrupt enden.
// Loot aufnehmen und Statistik nochmal anschauen sollte möglich sein“): ein
// Bildschirm mit Beute, die man einzeln oder ganz aufnimmt, und den Zahlen
// des Kampfes. v zeigt den letzten Kampf später noch einmal.

// ScrAfter: Bildschirm nach dem Kampf.
const ScrAfter = "after"

// EvLeftLoot: Beute blieb liegen. Arg: Anzahl.
const EvLeftLoot = "left_loot"

// Tally: Zahlen eines Kampfes, laufend mitgezählt.
type Tally struct {
	Hits    int `json:"hits,omitempty"`     // Treffer des Helden
	Misses  int `json:"misses,omitempty"`   // Fehlschläge des Helden
	Crits   int `json:"crits,omitempty"`    // davon kritisch
	Dealt   int `json:"dealt,omitempty"`    // ausgeteilter Schaden
	Best    int `json:"best,omitempty"`     // stärkster Treffer
	Taken   int `json:"taken,omitempty"`    // eingesteckter Schaden
	Hurt    int `json:"hurt,omitempty"`     // Treffer am Helden
	Dodged  int `json:"dodged,omitempty"`   // Angriffe, die den Helden verfehlten
	StartHP int `json:"start_hp,omitempty"` // Werte zu Kampfbeginn
	StartMP int `json:"start_mp,omitempty"`
	StartSP int `json:"start_sp,omitempty"`
}

// HitPct: Trefferquote des Helden in Prozent (−1 ohne Angriff).
func (t Tally) HitPct() int {
	if t.Hits+t.Misses == 0 {
		return -1
	}
	return t.Hits * 100 / (t.Hits + t.Misses)
}

// Foe: eine Gegnerart dieses Kampfes.
type Foe struct {
	Enemy  string `json:"enemy"`
	N      int    `json:"n"`
	Killed int    `json:"killed,omitempty"`
	Guard  bool   `json:"guard,omitempty"`
	Lead   bool   `json:"lead,omitempty"` // Anführer
}

// Aftermath: der letzte Kampf mit Beute und Zahlen.
type Aftermath struct {
	Won    bool           `json:"won"`
	Open   bool           `json:"open,omitempty"` // noch nicht abgeschlossen
	Foes   []Foe          `json:"foes"`
	Rounds int            `json:"rounds"`
	Tally  Tally          `json:"tally"`
	Healed int            `json:"healed,omitempty"`
	MP     int            `json:"mp,omitempty"` // verbrauchtes Mana
	SP     int            `json:"sp,omitempty"` // verbrauchte Ausdauer
	XP     int64          `json:"xp,omitempty"`
	Salt   int            `json:"salt,omitempty"`
	Level  int            `json:"level,omitempty"` // neue Stufe, wenn aufgestiegen
	Learnt []string       `json:"learnt,omitempty"`
	Mats   map[string]int `json:"mats,omitempty"`
	Loot   []Item         `json:"loot,omitempty"`  // liegt noch da
	Taken  []Item         `json:"taken,omitempty"` // schon aufgenommen
	Last   []Entry        `json:"last,omitempty"`  // die letzten Züge
	Full   bool           `json:"full,omitempty"`  // das letzte Stück passte nicht
}

const lastMoves = 4

// count: sichtbaren Treffer mitzählen (aus fx).
func (t *Tally) count(unit, dmg int, kind string) {
	switch {
	case kind == FxHurt:
		t.Hurt++
		t.Taken += dmg
	case kind == FxMiss && unit == 0:
		t.Dodged++
	case kind == FxMiss:
		t.Misses++
	case kind == FxHit:
		t.Hits++
		t.Dealt += dmg
		t.Best = max(t.Best, dmg)
	}
}

// aftermath: Zahlen des Kampfes b festhalten, bevor Erfahrung und Beute
// verteilt werden.
func (g *Game) aftermath(b *Battle, won bool) *Aftermath {
	h := &g.S.Hero
	a := &Aftermath{Won: won, Rounds: max(1, b.Round), Tally: b.Tally}
	if b.Tally.StartHP > 0 { // Kämpfe aus älteren Ständen kennen den Anfang nicht
		a.Healed = max(0, h.HP-b.Tally.StartHP+b.Tally.Taken)
		a.MP = max(0, b.Tally.StartMP-h.MP)
		a.SP = max(0, b.Tally.StartSP-h.SP)
	}
	for _, u := range b.Units[1:] {
		k := slices.IndexFunc(a.Foes, func(f Foe) bool { return f.Enemy == u.Enemy && f.Guard == u.Guard && f.Lead == (len(u.Traits) > 0) })
		if k < 0 {
			a.Foes = append(a.Foes, Foe{Enemy: u.Enemy, Guard: u.Guard, Lead: len(u.Traits) > 0})
			k = len(a.Foes) - 1
		}
		a.Foes[k].N++
		if !u.Alive() && !u.Gone {
			a.Foes[k].Killed++
		}
	}
	for i := len(g.S.Log) - 1; i >= 0 && len(a.Last) < lastMoves; i-- {
		switch e := g.S.Log[i]; e.Kind {
		case EvEncounter:
			i = 0
		case EvHit, EvMiss, EvKill, EvHurt, EvBurn, EvDodge, EvSmash, EvCast, EvChain, EvFlee, EvGrit:
			a.Last = append(a.Last, e)
		}
	}
	slices.Reverse(a.Last)
	return a
}

// showAfter: Bildschirm öffnen.
func (g *Game) showAfter(a *Aftermath) {
	a.Open = true
	g.S.After = a
	g.S.UI.Screen, g.S.UI.Sel, g.S.UI.Confirm = ScrAfter, 0, ""
}

// Take: Beutestück i aufnehmen; false, wenn es nicht passt.
func (g *Game) Take(i int) bool {
	a := g.S.After
	if a == nil || i < 0 || i >= len(a.Loot) {
		return false
	}
	it := a.Loot[i]
	if !g.S.Hero.addItem(it) {
		a.Full = true
		return false
	}
	a.Full = false
	g.log(EvLoot, it.Key(), "")
	a.Taken = append(a.Taken, it)
	a.Loot = slices.Delete(a.Loot, i, i+1)
	return true
}

// TakeAll: alles, was passt.
func (g *Game) TakeAll() {
	a := g.S.After
	full := false
	for i := 0; i < len(a.Loot); {
		if !g.Take(i) {
			full = true
			i++
		}
	}
	a.Full = full
}

// closeAfter: weitergehen; was noch daliegt, ist verloren.
func (g *Game) closeAfter() {
	a := g.S.After
	if n := len(a.Loot); n > 0 {
		g.log(EvLeftLoot, strconv.Itoa(n), "")
	}
	a.Open, a.Loot, a.Full = false, nil, false
	g.S.UI.Screen, g.S.UI.Sel = "", 0
}

// afterKey: Tasten nach dem Kampf.
func (g *Game) afterKey(k, confirm string) bool {
	a, ui := g.S.After, &g.S.UI
	if a == nil {
		ui.Screen = ""
		return true
	}
	n := len(a.Loot)
	switch k {
	case "up", "k":
		ui.Sel, a.Full = max(0, ui.Sel-1), false
	case "down", "j":
		ui.Sel, a.Full = min(max(0, n+len(a.Taken)-1), ui.Sel+1), false
	case "enter", "space":
		if n == 0 {
			g.closeAfter()
			return true
		}
		if ui.Sel >= n {
			ui.Sel = 0 // schon aufgenommen: zurück zu dem, was noch liegt
			return true
		}
		if g.Take(ui.Sel) {
			ui.Sel = min(ui.Sel, max(0, len(a.Loot)-1))
		}
	case "a":
		if n == 0 {
			return false
		}
		g.TakeAll()
		ui.Sel = 0
	case "i":
		if !a.Open {
			return false
		}
		ui.Screen, ui.Sel, ui.Filter = ScrInv, 0, 0 // Platz schaffen, Esc führt zurück
		return true
	case "esc", "q", "v":
		if n > 0 && confirm != ScrAfter {
			ui.Confirm = ScrAfter
			return true
		}
		g.closeAfter()
		return true
	default:
		return false
	}
	return true
}

// Rows: erst, was noch daliegt, dann das Aufgenommene.
func (a *Aftermath) Rows() []Item { return slices.Concat(a.Loot, a.Taken) }

// resumeAfter: aus dem Inventar zurück zur Beute, solange sie offen ist.
func (g *Game) resumeAfter() {
	if a := g.S.After; a != nil && a.Open && g.S.UI.Screen == "" && g.S.Battle == nil {
		g.S.UI.Screen, g.S.UI.Sel = ScrAfter, 0
	}
}

// sanitizeAfter: nach dem Laden.
func (g *Game) sanitizeAfter() {
	a := g.S.After
	if a != nil {
		ok := len(a.Foes) > 0
		for _, f := range a.Foes {
			_, known := content.Get().Enemy(f.Enemy)
			ok = ok && known
		}
		if !ok || g.NeedsHero() {
			g.S.After, a = nil, nil
		}
	}
	if a == nil {
		if g.S.UI.Screen == ScrAfter {
			g.S.UI.Screen = ""
		}
		return
	}
	bad := func(it Item) bool { return !it.valid() }
	a.Loot = slices.DeleteFunc(a.Loot, bad)
	a.Taken = slices.DeleteFunc(a.Taken, bad)
	a.Learnt = slices.DeleteFunc(a.Learnt, func(id string) bool { _, ok := spellOf(id); return !ok })
	maps.DeleteFunc(a.Mats, func(id string, n int) bool { return !content.Get().Pouch(id) || n <= 0 })
	g.resumeAfter()
}
