package scene

import (
	"image"
	"math"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/paint"
)

// Kampfvorschau eines Talents: der eigene Held steht einem Gegner gegenüber
// und führt in einer kurzen Schleife vor, was das Talent bewirkt.
//
// Kennung: probe/<Wirkung>/<Wert> oder probe/z/<Zauber>, Look ist der Held.

// beat: ein Augenblick der Schleife.
type beat struct {
	at    float64 // Beginn in Sekunden
	foe   bool    // der Gegner handelt, nicht der Held
	kind  string  // wie Act.Kind, dazu heal, shield, aura, bind, dodge
	style string
	text  string // über dem Ziel; # steht für den Wert
	color string // wie Hit.Kind
	both  bool   // trifft auch den zweiten Gegner
}

func hitWith(style, text string) []beat {
	return []beat{{at: 0.4, kind: "melee", style: style, text: text, color: "hit"}}
}

func parry(kind, style, how, guard string) []beat {
	return []beat{{at: 0.45, foe: true, kind: kind, style: style, text: "0", color: "miss"}, {at: 0.35, kind: how, style: guard}}
}

func boon(style, text string) []beat {
	return []beat{{at: 0.4, kind: "aura", style: style, text: text, color: "heal"}}
}

func shoot(text string) []beat {
	return []beat{{at: 0.4, kind: "shot", style: "stahl", text: text, color: "hit"}}
}

func cast(style, text string) []beat {
	return []beat{{at: 0.4, kind: "bolt", style: style, text: text, color: "hit"}}
}

// drills: Ablauf je Wirkung. Was im Kampf nichts zeigt, fehlt hier.
var drills = map[string][]beat{
	"dmg": hitWith("stahl", "+#"), "hit": hitWith("stahl", "+#"), "claws": hitWith("natur", "+#"),
	"crit": hitWith("stahl", "×2"), "smite_dmg": hitWith("licht", "+#"), "rage_dmg": hitWith("blut", "+#"),
	"sneak_dmg": hitWith("schatten", "+#"), "poison_hit": hitWith("gift", "+#"), "bleed": hitWith("blut", "+#"),
	"masterwork": hitWith("rune", "+#"), "craft": hitWith("stahl", "+#"), "initiative": hitWith("stahl", "1."),
	"cleave":       {{at: 0.4, kind: "melee", style: "stahl", text: "×2", color: "hit", both: true}},
	"extra_attack": {{at: 0.3, kind: "melee", style: "stahl", text: "1", color: "hit"}, {at: 1.0, kind: "melee", style: "stahl", text: "2", color: "hit"}},
	"reckless":     {{at: 0.3, kind: "melee", style: "blut", text: "+#", color: "hit"}, {at: 1.2, foe: true, kind: "melee", style: "stahl", text: "!", color: "hurt"}},
	"stun":         {{at: 0.3, kind: "melee", style: "stahl", text: "!", color: "hit"}, {at: 0.6, kind: "bind", style: "licht"}},
	"riposte":      {{at: 0.3, foe: true, kind: "melee", style: "stahl", text: "0", color: "miss"}, {at: 0.25, kind: "dodge"}, {at: 0.95, kind: "melee", style: "stahl", text: "!", color: "hit"}},
	"thorns":       {{at: 0.3, foe: true, kind: "melee", style: "stahl", text: "!", color: "hurt"}, {at: 0.75, kind: "bolt", style: "natur", text: "+#", color: "hit"}},
	"ac":           parry("melee", "stahl", "shield", "stahl"), "block": parry("melee", "stahl", "shield", "stahl"),
	"dmg_reduce": parry("melee", "stahl", "shield", "stahl"), "no_push": parry("push", "stahl", "shield", "natur"),
	"durability": parry("melee", "stahl", "shield", "stahl"), "ward": parry("bolt", "schatten", "shield", "rune"),
	"save": parry("bolt", "schatten", "shield", "licht"), "fear_immune": parry("bolt", "schatten", "shield", "licht"),
	"fire_res": parry("bolt", "feuer", "shield", "eis"), "ward_undead": parry("melee", "schatten", "shield", "licht"),
	"dodge": parry("melee", "stahl", "dodge", ""), "disengage": parry("melee", "stahl", "dodge", ""), "arrow_catch": parry("shot", "stahl", "dodge", ""),
	"lucky": parry("melee", "stahl", "dodge", ""),
	"hp":    boon("blut", "+#"), "mp": boon("rune", "+#"), "sp": boon("natur", "+#"),
	"heal":       {{at: 0.4, kind: "heal", style: "licht", text: "+#", color: "heal"}},
	"last_stand": {{at: 0.3, foe: true, kind: "melee", style: "stahl", text: "!", color: "hurt"}, {at: 0.9, kind: "heal", style: "licht", text: "+", color: "heal"}},
	"revive":     {{at: 0.3, foe: true, kind: "melee", style: "schatten", text: "0", color: "hurt"}, {at: 0.9, kind: "heal", style: "licht", text: "+", color: "heal"}},
	"martyr":     {{at: 0.3, foe: true, kind: "melee", style: "stahl", text: "!", color: "hurt"}, {at: 0.8, kind: "bolt", style: "licht", text: "+#", color: "hit"}},
	"hit_ranged": shoot("+#"), "range": shoot("+#"), "crit_ranged": shoot("×2"),
	"multishot":  {{at: 0.3, kind: "shot", style: "stahl", text: "1", color: "hit"}, {at: 0.5, kind: "shot", style: "stahl", text: "2", color: "hit", both: true}},
	"mark":       {{at: 0.3, kind: "bind", style: "licht"}, {at: 0.9, kind: "shot", style: "stahl", text: "+#", color: "hit"}},
	"spell_dmg":  cast("rune", "+#"),
	"spell_crit": cast("rune", "×2"), "radiant": cast("licht", "+#"), "blight": cast("schatten", "+#"),
	"blood_mana": {{at: 0.3, kind: "aura", style: "blut"}, {at: 1.0, kind: "bolt", style: "blut", text: "!", color: "hit"}},
	"debt":       {{at: 0.3, kind: "aura", style: "schatten"}, {at: 1.0, kind: "bolt", style: "schatten", text: "+", color: "hit"}},
	"surge":      {{at: 0.3, kind: "aura", style: "blitz"}, {at: 1.0, kind: "bolt", style: "blitz", text: "!", color: "hit"}},
	"twin":       {{at: 0.3, kind: "bolt", style: "rune", text: "1", color: "hit"}, {at: 0.75, kind: "bolt", style: "rune", text: "2", color: "hit"}},
	"chain":      {{at: 0.4, kind: "chain", style: "blitz", text: "×2", color: "hit", both: true}},
	"leech":      {{at: 0.4, kind: "drain", style: "blut", text: "!", color: "hit"}, {at: 1.1, kind: "heal", style: "blut", text: "+#", color: "heal"}},
	"fear":       {{at: 0.4, kind: "bind", style: "schatten", text: "!", color: "miss"}},
	"stealth":    {{at: 0.4, kind: "aura", style: "schatten"}, {at: 1.2, kind: "melee", style: "schatten", text: "!", color: "hit"}},
}

// drillOf: Ablauf zu einer Kennung, nil = nichts vorzuführen.
func drillOf(id string) []beat {
	part := strings.Split(id, "/")
	if len(part) != 3 || part[0] != "probe" {
		return nil
	}
	if part[1] != "z" {
		return drills[part[1]]
	}
	sp, ok := content.Get().Spell(part[2])
	if !ok {
		return nil
	}
	b := beat{at: 0.4, kind: sp.Kind, style: actStyle(game.Act{Kind: sp.Kind, Spell: sp.ID, El: sp.Element, Radius: sp.Radius}), text: "!", color: "hit"}
	switch sp.Kind {
	case "area", "rain", "nova", "wave", "blast", "wall", "chain":
		b.both = true
	case "bolt", "drain", "melee", "push", "leap", "shot", "throw":
	case "flurry":
		c := b
		b.kind, b.text, c.kind, c.text, c.at = "melee", "1", "melee", "2", 0.95
		return []beat{b, c}
	case "hold", "weaken", "curse", "counter", "reveal":
		b.kind = "bind"
	case "heal", "regen":
		b.kind, b.text, b.color = "heal", "+", "heal"
	case "shield", "ward":
		b.kind, b.text = "shield", ""
	default:
		b.kind, b.text = "aura", ""
	}
	return []beat{b}
}

// drillLoop: Länge der Schleife in Sekunden.
const drillLoop = 2.9

func (s *Still) drill(f *frame, now time.Time) {
	beats := drillOf(s.ID)
	part := strings.Split(s.ID, "/")
	s.scenery(f, now)
	m := min(f.H, f.W*0.62)
	f.fw, f.fh = m*0.50, m*0.50
	f.x, f.y = -f.W/2, -f.H*0.90
	f.Ambient = [3]float32{0.86, 0.86, 0.92}
	t := math.Mod(f.t, drillLoop)
	if f.motion == 0 { // Standbild: der erste Treffer
		t = beats[0].at + 0.30
	}
	hero, foe, mate := [2]float64{-0.95, 0}, [2]float64{0.95, 0}, [2]float64{1.55, -0.16}
	gh, gf, gm := rest, rest, rest
	two := false
	for _, b := range beats {
		two = two || b.both
	}
	type word struct {
		at   [2]float64
		q    float64
		text string
		kind string
	}
	var words []word
	type shown struct {
		b          beat
		a          Act
		fly, after float64
		sec        float64
		hits       [][2]float64
	}
	var acts []shown
	for _, b := range beats {
		from, to := hero, foe
		if b.foe {
			from, to = foe, hero
		}
		self := b.kind == "heal" || b.kind == "shield" || b.kind == "aura"
		if self {
			to = from
		}
		a := Act{Kind: b.kind, Style: b.style, Radius: 1, From: from, To: to}
		hit, end := timing(b.kind, 3)
		hs, es := hit.Seconds()*1.5, end.Seconds()*1.5
		q := t - b.at
		if q < 0 {
			continue
		}
		dir := 1.0
		if b.foe {
			dir = -1
		}
		switch {
		case b.kind == "dodge":
			k := math.Sin(min(q/0.7, 1) * math.Pi)
			gh = gh.add(gait{dx: -0.30 * k, rot: -0.20 * k, sx: 1, sy: 1})
			continue
		case !self && b.kind != "bind":
			g := strike(b.kind, q/es, hs/es, dir, 0)
			if b.kind == "melee" || b.kind == "push" || b.kind == "leap" {
				g.dx *= 1.9
			}
			if b.foe {
				gf = gf.add(g)
			} else {
				gh = gh.add(g)
			}
			if b.color != "miss" {
				r := reel(time.Duration((q-hs)*float64(time.Second)), dir, 0)
				if b.foe {
					gh = gh.add(gait{r.dx, r.dy, r.rot, r.sx, r.sy})
				} else {
					gf = gf.add(r)
					if b.both {
						gm = gm.add(r)
					}
				}
			}
		}
		var hits [][2]float64
		if b.both {
			hits = append(hits, mate)
		}
		acts = append(acts, shown{b, a, q / hs, (q - hs) / (es - hs), q, hits})
		if b.text != "" && q > hs {
			text := strings.ReplaceAll(b.text, "#", part[2])
			words = append(words, word{to, (q - hs) / 1.1, text, b.color})
			if b.both {
				words = append(words, word{mate, (q - hs) / 1.1, text, b.color})
			}
		}
	}
	draw := func(spec StillSpec, at [2]float64, g gait, high float64, flip bool, c col) {
		who := Still{StillSpec: spec, key: "probe:" + spec.Key(), lib: s.lib}
		p := who.stand(high*f.fh, now)
		if p == nil || p.img == nil {
			f.Next = 60 * time.Millisecond
			return
		}
		x, y := f.pos(at[0]+g.dx, at[1]+g.dy)
		f.base(f.st.soft, x, y, f.fw*0.9, f.fh*0.22, 0, col{0.02, 0.02, 0.05}, 0.8)
		op := f.foot(p, x, y, 1, flip, g.rot, 1, c)
		op.W *= g.sx
		op.H *= g.sy
		f.Base = append(f.Base, op)
	}
	if two {
		draw(StillSpec{ID: "skelett"}, mate, gm, 1.45, true, col{0.72, 0.72, 0.80})
	}
	draw(StillSpec{ID: "skelett"}, foe, gf, 1.5, true, col{0.95, 0.95, 0.95})
	draw(StillSpec{Look: s.Look}, hero, gh, 1.6, false, col{1, 1, 1})
	for i, x := range acts {
		px, py := f.pos(x.a.To[0], x.a.To[1])
		st, q := styleOf(x.b.style), x.sec/1.4
		if q >= 1 && x.b.kind != "chain" && x.after >= 1 {
			continue
		}
		q = min(q, 1)
		switch x.b.kind {
		case "heal":
			f.heal(st, px, py, q, i)
		case "shield":
			f.shield(st, px, py, q)
		case "aura":
			f.aura(x.b.style, st, px, py, q, i)
		case "bind":
			f.bind(x.b.style, st, px, py, q, i)
		default:
			f.act(&x.a, 11+i, x.fly, x.after, x.hits)
		}
	}
	f.Lights = f.lights
	for _, w := range words {
		if w.q >= 1 {
			continue
		}
		x, y := f.pos(w.at[0], w.at[1])
		f.Texts = append(f.Texts, gfx.SceneText{X: x, Y: max(y-f.fh*(1.35+0.4*w.q), f.fh*0.25), S: w.text, Size: 1.7 + 0.5*math.Max(0, 1-w.q*7), C: hitColor[w.kind], A: float32(min((1-w.q)*2.5, 1))})
	}
	if f.motion > 0 {
		f.Next = 33 * time.Millisecond
	}
}

// stand: die freigestellte Figur, high Bildpunkte hoch, Fuß unten in der Mitte.
func (s *Still) stand(high float64, now time.Time) *pic {
	h := max(int(high/4+0.5)*4, 8)
	name := cutout(&Actor{Fig: s.ID, Look: s.Look})
	return s.lib.get(stillKey{s.key, h * 2, h}, 0, now, func() (*image.NRGBA, float64, float64) {
		if name == "" {
			return paintPic(s.paint(high, high))
		}
		img := paint.Fit(name, h*3/2, h)
		b := img.Bounds()
		return img, float64(b.Dx()) / 2, float64(b.Dy()) * 0.97
	})
}
