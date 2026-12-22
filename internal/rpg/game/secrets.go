package game

import (
	"math/rand/v2"
	"slices"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Geheimnisse als Ware (G): selbst nutzen oder verkaufen, nicht beides.
//   schwaeche  Lücke in der Deckung eines Herrn: seine Rüstung zählt 1 weniger
//   versteck   vergrabenes Salz irgendwo in der Gegend
//   klatsch    etwas Peinliches über eine Fraktion: ihren Feinden viel wert,
//              ihr selbst einen Gefallen

const (
	ScrSecrets  = "secrets"
	EvSecLearn  = "sec_learn"  // Arg: Art, Arg2: Ort oder Fraktion
	EvSold      = "sold"       // Arg: Art, Arg2: Salz
	EvHush      = "hush"       // Arg: Fraktion
	EvDig       = "dig"        // Arg: Salz
	EvSecretPin = "secret_pin" // Arg: Nummer der Wegmarke

	MaxSecrets = 6

	SecWeak   = "schwaeche"
	SecStash  = "versteck"
	SecGossip = "klatsch"
)

// Secret: ein Geheimnis im Kopf des Helden.
type Secret struct {
	Kind    string `json:"kind"`
	Place   int    `json:"place,omitempty"`   // Herr dieses Orts (schwaeche)
	X       int    `json:"x,omitempty"`       // vergraben (versteck)
	Y       int    `json:"y,omitempty"`       //
	Faction string `json:"faction,omitempty"` // über wen (klatsch)
}

// learnSecret: ein neues Geheimnis, falls noch Platz im Kopf ist.
func (g *Game) learnSecret(r *rand.PCG) bool {
	h := &g.S.Hero
	if len(h.Secrets) >= MaxSecrets {
		return false
	}
	var pool []Secret
	for i := range g.W.Places {
		if e, ok := g.BossOf(i); ok && e.Boss && !g.BossDown(i) && !slices.ContainsFunc(h.Secrets, func(s Secret) bool { return s.Kind == SecWeak && s.Place == i }) {
			pool = append(pool, Secret{Kind: SecWeak, Place: i})
		}
	}
	var out []Secret
	if len(pool) > 0 {
		out = append(out, pool[pick(r, len(pool))])
	}
	if !g.Deep() {
		for range 40 {
			p := Point{X: g.S.Pos.X + pick(r, 31) - 15, Y: g.S.Pos.Y + pick(r, 31) - 15}
			if g.W.In(p.X, p.Y) && Dist(p, g.S.Pos) > 5 && g.W.PlaceAt(p.X, p.Y) < 0 {
				if b := g.W.At(p.X, p.Y).Biome; world.Passable(b) && b != world.Mount {
					out = append(out, Secret{Kind: SecStash, X: p.X, Y: p.Y})
					break
				}
			}
		}
	}
	var fs []string
	for _, f := range content.Get().Quests.Factions {
		if f.Settled && !slices.ContainsFunc(h.Secrets, func(s Secret) bool { return s.Faction == f.ID }) {
			fs = append(fs, f.ID)
		}
	}
	if len(fs) > 0 {
		out = append(out, Secret{Kind: SecGossip, Faction: fs[pick(r, len(fs))]})
	}
	if len(out) == 0 {
		return false
	}
	s := out[pick(r, len(out))]
	h.Secrets = append(h.Secrets, s)
	about := s.Faction
	if s.Kind == SecWeak {
		e, _ := g.BossOf(s.Place)
		about = e.ID
	}
	g.log(EvSecLearn, s.Kind, about)
	return true
}

// SecretFor: steht der Held bei jemandem, der Geheimnisse kauft? Rolle.
func (g *Game) SecretBuyer() string {
	p, t := g.TownPlanNow(), g.S.Town
	if p == nil || t == nil || t.NPC < 0 {
		return ""
	}
	if r := p.NPCs[t.NPC].Role; r == "barde" || r == "hehler" {
		return r
	}
	return ""
}

// SecretValue: Preis beim Gegenüber, sonst der übliche. Der Hehler zahlt
// mehr, Klatsch ist den Feinden der Betroffenen die Hälfte mehr wert.
func (g *Game) SecretValue(s Secret) int {
	l := g.S.Hero.Level
	v := 12 + 4*l
	switch s.Kind {
	case SecWeak:
		v = 25 + 8*l
	case SecStash:
		v = 18 + 5*l
	}
	if g.SecretBuyer() == "hehler" {
		v = v * 5 / 4
	}
	if s.Kind == SecGossip && g.S.Town != nil && g.foes(g.PlaceFaction(g.S.Town.Place), s.Faction) {
		v = v * 3 / 2
	}
	return v
}

func (g *Game) foes(a, b string) bool {
	for _, f := range content.Get().Quests.Factions {
		if f.ID == a && slices.Contains(f.Foes, b) || f.ID == b && slices.Contains(f.Foes, a) {
			return true
		}
	}
	return false
}

// SecretHush: das Geheimnis betrifft die Leute dieses Orts; statt Salz gibt
// es Ruf fürs Schweigen.
func (g *Game) SecretHush(s Secret) bool {
	return s.Kind == SecGossip && g.S.Town != nil && g.PlaceFaction(g.S.Town.Place) == s.Faction
}

// StashSalt: was im Versteck liegt.
func (g *Game) StashSalt() int { return 35 + 9*g.S.Hero.Level }

// HearCost: ein Geheimnis vom Barden.
func (g *Game) HearCost() int { return 30 + 10*g.S.Hero.Level }

// buySecret: der Barde weiß jede Woche eines.
func (g *Game) buySecret(t *TownVisit, pay func(int) bool) {
	key, week := "g:"+strconv.Itoa(t.Place), (g.Day()-1)/7
	if w, ok := g.S.World.Talked[key]; ok && w == week {
		g.say("week")
		return
	}
	if len(g.S.Hero.Secrets) >= MaxSecrets {
		g.say("headfull")
		return
	}
	if !pay(g.HearCost()) {
		return
	}
	g.talked(key, week)
	if g.learnSecret(g.talkRng(0x5ec)) {
		g.say("secret")
	} else {
		g.S.Hero.Salt += g.HearCost()
		g.say("none")
	}
}

func (g *Game) secretKey(k string) bool {
	h, ui := &g.S.Hero, &g.S.UI
	n := len(h.Secrets)
	if (k == "enter" || k == "space") && n > 0 {
		i := min(max(ui.Sel, 0), n-1)
		s := h.Secrets[i]
		if g.SecretBuyer() == "" {
			if s.Kind != SecStash {
				return false
			}
			g.pinSecret(s)
			return true
		}
		g.S.Turn++
		if g.SecretHush(s) {
			g.addRep(s.Faction, 6)
			g.log(EvHush, s.Faction, "")
		} else {
			v := g.SecretValue(s)
			h.Salt += v
			if s.Kind == SecGossip {
				g.addRep(s.Faction, -3)
			}
			g.log(EvSold, s.Kind, strconv.Itoa(v))
		}
		h.Secrets = slices.Delete(h.Secrets, i, i+1)
		ui.Sel = max(0, min(i, n-2))
		return true
	}
	return g.listKey(k, "G", max(1, n))
}

// pinSecret: Wegmarke auf das Versteck, dann führt die Schnellreise hin.
func (g *Game) pinSecret(s Secret) {
	w := &g.S.World
	if slices.ContainsFunc(w.Pins, func(p Pin) bool { return p.X == s.X && p.Y == s.Y }) {
		return
	}
	if len(w.Pins) >= MaxPins {
		g.log(EvPinFull, strconv.Itoa(MaxPins), "")
		return
	}
	n := 1
	for slices.ContainsFunc(w.Pins, func(p Pin) bool { return p.N == n }) {
		n++
	}
	w.Pins = append(w.Pins, Pin{X: s.X, Y: s.Y, N: n, Day: g.Day()})
	g.log(EvSecretPin, strconv.Itoa(n), "")
}

// dig: der Held steht auf einem Versteck.
func (g *Game) dig() {
	h := &g.S.Hero
	for i, s := range h.Secrets {
		if s.Kind != SecStash || s.X != g.S.Pos.X || s.Y != g.S.Pos.Y {
			continue
		}
		v := g.StashSalt()
		h.Salt += v
		h.Secrets = slices.Delete(h.Secrets, i, i+1)
		g.S.World.Pins = slices.DeleteFunc(g.S.World.Pins, func(p Pin) bool { return p.X == s.X && p.Y == s.Y })
		g.log(EvDig, strconv.Itoa(v), "")
		g.gain(rollItem(g.leadRng(0xd16), h.Level, content.RarUncommon, content.RarRare))
		return
	}
}

// knowsWeak: der Held kennt die Schwäche dieses Herrn.
func (g *Game) knowsWeak(enemy string) bool {
	return slices.ContainsFunc(g.S.Hero.Secrets, func(s Secret) bool {
		e, ok := g.BossOf(s.Place)
		return s.Kind == SecWeak && ok && e.ID == enemy
	})
}

func (g *Game) sanitizeSecrets() {
	h := &g.S.Hero
	h.Secrets = slices.DeleteFunc(h.Secrets, func(s Secret) bool {
		switch s.Kind {
		case SecWeak: // auch hinfällig, sobald der Herr tot ist
			return s.Place < 0 || s.Place >= len(g.W.Places) || g.BossDown(s.Place)
		case SecStash:
			return !g.W.In(s.X, s.Y)
		case SecGossip:
			return !slices.ContainsFunc(content.Get().Quests.Factions, func(f content.Faction) bool { return f.ID == s.Faction })
		}
		return true
	})
	h.Secrets = h.Secrets[:min(len(h.Secrets), MaxSecrets)]
}
