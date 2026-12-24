package scene

import (
	"fmt"
	"image"
	"math"
	"sort"
	"sync"
	"time"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/rpg/figure"
)

// Stage: die Bühne. Sie bekommt nach jedem Zug den neuen Stand (Set) und
// liefert dem Fenster Bild für Bild den Weg dorthin (Compose): Figuren und
// Blick gleiten, Treffer und Zauber laufen nacheinander ab, Feuer und Wasser
// bewegen sich. Ohne Bewegung (Einstellung) steht sofort der Endstand da.
type Stage struct {
	board bool // Zeichenansicht (board.go)
	mu    sync.Mutex
	lib   *lib
	m     *Model
	now   time.Time
	x, y  float64 // Blick, links oben
	jump  bool
	cast  map[string]*player
	vis   map[[2]int]float32
	last  map[chunkAt]*pic // zuletzt gezeigte Bodenkachel je Stelle
	seq   uint64
	acts  []playing
	hits  []hitting
	n     int // laufende Nummer für Figuren ohne Kennung
	t0    time.Time

	banner              Banner // läuft gerade oder zuletzt (banner.go)
	shown               string
	bannerAt, bannerEnd time.Time
	bannerLate          time.Duration // Warten auf das Bild
}

// player: eine Figur auf der Bühne.
type player struct {
	Actor
	x, y   float64
	hp     float64
	walk   float64
	born   time.Time
	gone   time.Time // Beginn des Verschwindens
	keep   time.Time // solange noch stehen lassen (Treffer kommt erst noch)
	struck time.Time
	kx, ky float64 // Richtung des letzten Treffers
	flip   bool
}

type playing struct {
	Act
	at  time.Time
	hit time.Time
	end time.Time
}

type hitting struct {
	Hit
	at time.Time
}

// NewStage: leere Bühne.
func NewStage() *Stage {
	return &Stage{lib: newLib(), cast: map[string]*player{}, vis: map[[2]int]float32{}, last: map[chunkAt]*pic{}}
}

// Set: neuer Stand.
func (s *Stage) Set(m *Model, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	old := s.m
	s.m = m
	if old == nil || old.Key != m.Key {
		s.jump, s.acts, s.hits, s.seq = true, nil, nil, m.Seq
		s.cast, s.vis, s.last = map[string]*player{}, map[[2]int]float32{}, map[chunkAt]*pic{}
		s.t0 = now
	} else if old.CW != m.CW || old.CH != m.CH || math.Hypot(m.X0-s.x, m.Y0-s.y) > 8 {
		s.jump = true
	}
	s.assign(now)
	s.raise(m, m.Seq != s.seq, now)
	if m.Seq != s.seq {
		s.seq = m.Seq
		if gfx.Motion() > 0 {
			s.play(now)
		}
	}
	gfx.Touch()
}

// assign ordnet die Figuren des neuen Standes denen auf der Bühne zu.
func (s *Stage) assign(now time.Time) {
	seen := map[string]bool{}
	for _, a := range s.m.Actors {
		id := a.ID
		if id == "" { // gleiche Art in der Nähe ist dieselbe Figur
			best := 2.6
			for k, p := range s.cast {
				if p.ID == "" && !seen[k] && p.gone.IsZero() && p.Fig == a.Fig {
					if d := math.Hypot(p.X-a.X, p.Y-a.Y); d < best || d == best && k < id {
						best, id = d, k
					}
				}
			}
			if id == "" {
				s.n++
				id = fmt.Sprintf("~%d", s.n)
			}
		}
		seen[id] = true
		p := s.cast[id]
		if p == nil { // Actor gleich setzen, sonst sähe jeder Neue nach rechts
			p = &player{x: a.X, y: a.Y, hp: a.HP, born: now, flip: a.Left, Actor: a}
			s.cast[id] = p
			if a.Dead { // lag schon da
				p.gone = now.Add(-time.Hour)
			}
		}
		if a.X != p.X {
			p.flip = a.X < p.X
		} else if a.Left != p.Left {
			p.flip = a.Left
		}
		if a.Dead && !p.Dead {
			p.gone = now
		} else if !a.Dead {
			p.gone = time.Time{}
		}
		p.Actor = a
	}
	for id, p := range s.cast {
		if !seen[id] && p.gone.IsZero() {
			p.gone = now
		}
	}
}

// play: Ablauf eines Kampfzuges festlegen.
func (s *Stage) play(now time.Time) {
	s.acts, s.hits = nil, nil
	at := now
	var total time.Duration
	for _, a := range s.m.Acts {
		d := math.Hypot(a.To[0]-a.From[0], a.To[1]-a.From[1])
		hit, end := timing(a.Kind, d)
		if q := s.m.Slow; q > 1 {
			hit, end = time.Duration(float64(hit)*q), time.Duration(float64(end)*q)
		}
		s.acts = append(s.acts, playing{Act: a, at: at.Add(total), hit: at.Add(total + hit), end: at.Add(total + end)})
		total += hit + 90*time.Millisecond
	}
	if limit := time.Duration(1500*max(s.m.Slow, 1)) * time.Millisecond; total > limit { // viele Gegner: raffen
		f := float64(limit) / float64(total)
		sq := func(t time.Time) time.Time { return now.Add(time.Duration(float64(t.Sub(now)) * f)) }
		for i := range s.acts {
			a := &s.acts[i]
			long := a.end.Sub(a.hit)
			a.at, a.hit = sq(a.at), sq(a.hit)
			a.end = a.hit.Add(long)
		}
	}
	n := map[string]int{}
	for _, h := range s.m.Hits {
		t := now
		if h.Act >= 0 && h.Act < len(s.acts) {
			t = s.acts[h.Act].hit
		}
		t = t.Add(time.Duration(n[h.Who]) * 70 * time.Millisecond)
		n[h.Who]++
		s.hits = append(s.hits, hitting{h, t})
		if p := s.cast[h.Who]; p != nil {
			p.keep = t
			if h.Kind == "hit" || h.Kind == "hurt" {
				p.struck = t
				if h.Act >= 0 && h.Act < len(s.acts) {
					a := s.acts[h.Act]
					if d := math.Hypot(p.X-a.From[0], p.Y-a.From[1]); d > 0.01 {
						p.kx, p.ky = (p.X-a.From[0])/d, (p.Y-a.From[1])/d
					}
				}
			}
		}
	}
}

// timing: wann eine Aktion trifft und wann sie vorbei ist.
func timing(kind string, d float64) (hit, end time.Duration) {
	ms := func(f float64) time.Duration { return time.Duration(f * float64(time.Millisecond)) }
	switch kind {
	case "melee", "push", "leap":
		return ms(190), ms(430)
	case "shot", "throw", "bolt", "drain":
		f := min(90+45*d, 420)
		return ms(f), ms(f + 420)
	case "chain":
		return ms(90), ms(620)
	case "area", "rain":
		f := min(140+35*d, 420)
		return ms(f), ms(f + 750)
	case "nova", "wave", "blast", "wall":
		return ms(140), ms(850)
	}
	return ms(180), ms(1000)
}

const (
	fadeIn  = 260 * time.Millisecond
	fadeOut = 420 * time.Millisecond
)

// step: Zeit dt vergeht; true, wenn noch etwas unterwegs ist.
func (s *Stage) step(now time.Time, motion int) bool {
	dt := min(max(now.Sub(s.now).Seconds(), 0), 0.1)
	s.now = now
	f := 1 - math.Exp(-dt/0.055)
	if motion == 0 || s.jump {
		f = 1
	}
	live := false
	move := func(v *float64, to float64) {
		*v += (to - *v) * f
		if math.Abs(*v-to) < 0.004 {
			*v = to
		} else {
			live = true
		}
	}
	move(&s.x, s.m.X0)
	move(&s.y, s.m.Y0)
	s.jump = false
	for id, p := range s.cast {
		if d := math.Hypot(p.X-p.x, p.Y-p.y); d > 6 {
			p.x, p.y = p.X, p.Y
		}
		ox, oy := p.x, p.y
		move(&p.x, p.X)
		move(&p.y, p.Y)
		if now.After(p.keep) {
			move(&p.hp, p.HP)
		}
		if d := math.Hypot(p.x-ox, p.y-oy); d > 0.002 && motion > 0 {
			p.walk = math.Mod(p.walk+d*0.55, 1)
		} else {
			p.walk = 0
		}
		if !p.gone.IsZero() {
			from := p.gone
			if p.keep.After(from) {
				from = p.keep
			}
			switch {
			case motion > 0 && now.Sub(from) <= p.fade():
				live = true
			case !p.Dead:
				delete(s.cast, id)
			}
		}
		if now.Sub(p.born) < fadeIn || now.Before(p.struck.Add(reelTime)) {
			live = live || motion > 0
		}
	}
	keep := s.acts[:0]
	for _, a := range s.acts {
		if now.Before(a.end) {
			keep = append(keep, a)
		}
	}
	s.acts = keep
	kh := s.hits[:0]
	for _, h := range s.hits {
		if now.Before(h.at.Add(hitTime)) {
			kh = append(kh, h)
		}
	}
	s.hits = kh
	return live || len(s.acts)+len(s.hits) > 0
}

const hitTime = 1000 * time.Millisecond

// fallAt: Beginn des Umfallens, nach dem letzten Treffer.
func (p *player) fallAt() time.Time {
	if p.keep.After(p.gone) {
		return p.keep
	}
	return p.gone
}

// fade: Zeit vom Tod bis zum Verschwinden.
func (p *player) fade() time.Duration {
	if p.Dead {
		return fallTime + 420*time.Millisecond + fadeOut
	}
	return fadeOut
}

// alpha: Deckkraft beim Erscheinen und Verschwinden.
func (p *player) alpha(now time.Time, motion int) float32 {
	if !p.gone.IsZero() {
		from := p.gone
		if p.keep.After(from) {
			from = p.keep
		}
		if motion == 0 {
			return 0
		}
		if p.Dead { // erst liegen, dann vergehen
			from = from.Add(p.fade() - fadeOut)
		}
		return float32(min(max(1-now.Sub(from).Seconds()/fadeOut.Seconds(), 0), 1))
	}
	if motion == 0 || p.born.IsZero() {
		return 1
	}
	return float32(min(now.Sub(p.born).Seconds()/fadeIn.Seconds(), 1))
}

type figKey struct {
	fig, look  string
	v, px, pos int
}

const strikePose = 100

// figure: Bild einer Figur in Haltung pose (0 steht, 1 … 6 Schritte).
func (s *Stage) figure(a *Actor, px float64, pose, rank int, now time.Time) *pic {
	q := max(8, int(px/2+0.5)*2)
	k := figKey{fig: a.Fig, px: q, pos: pose}
	if a.Look != nil {
		k.look = fmt.Sprint(*a.Look)
	}
	po := figure.Pose{}
	switch {
	case pose == strikePose:
		po.Strike = 1
	case pose > 0:
		po.Walk = float64(pose) / walkPoses
	}
	fig, look := a.Fig, a.Look
	name := cutout(a)
	if name != "" {
		k.fig = "bild:" + name
		k.look = ""
	}
	p := s.lib.get(k, rank, now, func() (*image.NRGBA, float64, float64) {
		if name != "" {
			return paintedFigure(name, fig, look, float64(q))
		}
		if look != nil {
			return paintPic(figure.Hero(*look, float64(q), false, po))
		}
		p, ok := figure.Enemy(fig, float64(q), false, po)
		if !ok {
			p, _ = figure.Enemy("schatten", float64(q), false, po)
		}
		return paintPic(p)
	})
	if p != nil {
		p.px = float64(q)
	}
	return p
}

const walkPoses = 6

// sorted: Figuren in fester Reihenfolge.
func (s *Stage) sorted() []string {
	ids := make([]string, 0, len(s.cast))
	for id := range s.cast {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
