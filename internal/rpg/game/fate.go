package game

import (
	"slices"
	"strconv"
	"strings"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Aufträge mit Folgen: am Ende mancher erzählter Aufträge steht eine
// Entscheidung. Was sie sofort bringt, steht dabei; was daraus wird, zeigt
// sich erst Tage später unterwegs: ein Geschenk, ein schlechter Ruf, ein
// Hinterhalt oder ein neuer Auftrag.

const (
	ScrFate = "fate" // Entscheidung, danach was gleich geschieht
	ScrEcho = "echo" // eine Folge holt den Helden ein

	EvFate      = "fate"       // Arg: Auftrag, Arg2: Nummer der Wahl
	EvFateLater = "fate_later" // Arg: Auftrag, Arg2: Nummer der Wahl

	fateMin  = 3 // Tage bis zur Folge: 3 bis 6
	fateSpan = 4
	maxFates = 40
)

// Fate: getroffene Entscheidung.
type Fate struct {
	Story string `json:"story"`
	Opt   int    `json:"opt"`
	Day   int    `json:"day"`            // Tag der Entscheidung
	Due   int    `json:"due"`            // ab diesem Tag kommt die Folge
	Told  bool   `json:"told,omitempty"` // Folge ist eingetreten
	Item  string `json:"item,omitempty"` // was dabei gefunden wurde (Item.Key)
}

// Data: Inhalt zur Entscheidung.
func (f Fate) Data() (content.Fate, content.FateOption, bool) {
	d, ok := content.Get().Fate(f.Story)
	if !ok || f.Opt < 0 || f.Opt >= len(d.Opts) {
		return content.Fate{}, content.FateOption{}, false
	}
	return d, d.Opts[f.Opt], true
}

// FateSalt: Salz in Einheiten auf der Stufe des Helden.
func (g *Game) FateSalt(units int) int { return units * (2 + g.S.Hero.Level) }

// PendingFate: offene Entscheidung.
func (g *Game) PendingFate() (content.Fate, bool) {
	if len(g.S.Picks) == 0 {
		return content.Fate{}, false
	}
	return content.Get().Fate(g.S.Picks[0])
}

// offerFate: nach dem Auftrag story, falls er eine Entscheidung hat.
func (g *Game) offerFate(story string) {
	if _, ok := content.Get().Fate(story); !ok || slices.Contains(g.S.Picks, story) ||
		slices.ContainsFunc(g.S.Fates, func(f Fate) bool { return f.Story == story }) {
		return
	}
	g.S.Picks = append(g.S.Picks, story)
	g.openFate()
}

func (g *Game) openFate() bool {
	if len(g.S.Picks) == 0 {
		return false
	}
	g.S.UI.Screen, g.S.UI.Sel, g.S.UI.Side = ScrFate, 0, 0
	return true
}

// chosen: hat der Held diese Wahl getroffen und die Folge schon erlebt?
// need: „Auftrag:Wahl“, leer: immer.
func (g *Game) chosen(need string) bool {
	if need == "" {
		return true
	}
	story, opt, _ := strings.Cut(need, ":")
	return slices.ContainsFunc(g.S.Fates, func(f Fate) bool {
		_, o, ok := f.Data()
		return ok && f.Told && f.Story == story && o.ID == opt
	})
}

// choose: Entscheidung treffen, für immer.
func (g *Game) choose(opt int) bool {
	d, ok := g.PendingFate()
	if !ok || opt < 0 || opt >= len(d.Opts) {
		return false
	}
	g.S.Picks = slices.Delete(g.S.Picks, 0, 1)
	f := Fate{Story: d.Story, Opt: opt, Day: g.Day(), Due: g.Day() + fateMin + pick(g.leadRng(0xfa7e), fateSpan)}
	g.log(EvFate, d.Story, strconv.Itoa(opt))
	g.outcome(d.Opts[opt].Now, &f)
	f.Item = ""
	g.S.Fates = append(g.S.Fates, f)
	if len(g.S.Fates) > maxFates {
		g.S.Fates = slices.Delete(g.S.Fates, 0, len(g.S.Fates)-maxFates)
	}
	g.S.UI.Side, g.S.UI.Sel = 1, 0 // zeigen, was gleich geschieht
	return true
}

// outcome: Wirkung eintreten lassen (Hinterhalte beginnen erst danach).
func (g *Game) outcome(o content.Outcome, f *Fate) {
	h := &g.S.Hero
	h.Salt = max(0, h.Salt+g.FateSalt(o.Salt))
	for _, r := range o.Rep {
		g.addRep(r.F, r.N)
	}
	if o.Item > 0 {
		it := rollItem(g.leadRng(0xfa7f), h.Level+1, content.RarUncommon+o.Item-1, content.RarSet)
		f.Item = it.Key()
		g.gain(it)
	}
	if o.Secret {
		g.tellPlace()
	}
}

// echo: beim Gehen im Freien holt den Helden höchstens eine Folge ein.
func (g *Game) echo() bool {
	if g.S.UI.Screen != "" || g.S.Battle != nil || g.HeroZone() > ZoneWild || g.W.At(g.S.Pos.X, g.S.Pos.Y).Biome == world.Water {
		return false
	}
	h := &g.S.Hero
	for i := range g.S.Fates {
		f := &g.S.Fates[i]
		_, o, ok := f.Data()
		if !ok || f.Told || g.Day() < f.Due {
			continue
		}
		if o.Later.Foes != "" && h.HP*3 < h.MaxHP()*2 {
			continue // Verletzte lässt das Spiel erst einmal in Ruhe
		}
		f.Told = true
		g.log(EvFateLater, f.Story, strconv.Itoa(f.Opt))
		g.outcome(o.Later, f)
		// die gerade eingetretene Folge steht hinten: Anzeige und Liste
		// zeigen sie zuletzt
		x := *f
		g.S.Fates = append(slices.Delete(g.S.Fates, i, i+1), x)
		g.S.UI.Screen, g.S.UI.Sel, g.S.UI.Side = ScrEcho, 0, 0
		return true
	}
	return false
}

// LastFate: jüngste Entscheidung oder Folge.
func (g *Game) LastFate() (Fate, bool) {
	if len(g.S.Fates) == 0 {
		return Fate{}, false
	}
	return g.S.Fates[len(g.S.Fates)-1], true
}

// fateFoes: Gegner einer Fraktion, die dem Helden gewachsen sind.
func (g *Game) fateFoes(faction string) []content.Enemy {
	lvl := g.S.Hero.Level
	var out, night []content.Enemy
	low := 0
	for _, e := range content.Get().Enemies {
		if e.Boss || len(e.Biomes) == 0 || e.Level > lvl || content.Get().EnemyFaction(e.ID) != faction {
			continue
		}
		if e.Night && !g.Night() {
			night = append(night, e)
			continue
		}
		out = append(out, e)
		low = max(low, e.Level-4)
	}
	if len(out) == 0 {
		return night // Irrlichter kommen für dich auch am Tag
	}
	return slices.DeleteFunc(out, func(e content.Enemy) bool { return e.Level < low })
}

func (g *Game) fateKey(k string) bool {
	ui := &g.S.UI
	if ui.Side == 1 { // schon gewählt: nur noch lesen
		if k != "esc" && k != "enter" && k != "space" && k != "q" {
			return false
		}
		ui.Screen, ui.Side = "", 0
		g.openFate() // die nächste, falls zwei offen sind
		return true
	}
	d, ok := g.PendingFate()
	if !ok {
		ui.Screen = ""
		return true
	}
	switch k {
	case "esc", "q":
		ui.Screen, ui.Sel = "", 0 // bleibt offen, q bringt sie zurück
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
		return g.choose(min(max(ui.Sel, 0), len(d.Opts)-1))
	}
	return false
}

func (g *Game) echoKey(k string) bool {
	if k != "esc" && k != "enter" && k != "space" && k != "q" {
		return false
	}
	g.S.UI.Screen = ""
	f, ok := g.LastFate()
	if !ok || !f.Told {
		return true
	}
	if _, o, ok := f.Data(); ok && o.Later.Foes != "" && g.S.Battle == nil {
		bk := wildKey(g.W.At(g.S.Pos.X, g.S.Pos.Y).Biome)
		if cs := g.fateFoes(o.Later.Foes); len(cs) > 0 {
			g.wildBattle(bk, cs[pick(g.rng, len(cs))], cs, false)
		}
	}
	return true
}

// sanitizeFates: nach dem Laden nur Bekanntes.
func (g *Game) sanitizeFates() {
	g.S.Picks = slices.DeleteFunc(g.S.Picks, func(s string) bool { _, ok := content.Get().Fate(s); return !ok })
	g.S.Fates = slices.DeleteFunc(g.S.Fates, func(f Fate) bool { _, _, ok := f.Data(); return !ok || f.Due > f.Day+fateMin+fateSpan })
	if len(g.S.Fates) > maxFates {
		g.S.Fates = g.S.Fates[len(g.S.Fates)-maxFates:]
	}
	if ui := &g.S.UI; ui.Screen == ScrFate && (ui.Side == 0 && len(g.S.Picks) == 0 || ui.Side == 1 && len(g.S.Fates) == 0) || ui.Screen == ScrEcho && len(g.S.Fates) == 0 {
		ui.Screen, ui.Side = "", 0
	}
}
