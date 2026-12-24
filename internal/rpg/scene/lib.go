package scene

import (
	"image"
	"runtime"
	"sync"
	"time"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/rpg/figure"
	"github.com/db9979/sshtermy/internal/rpg/paint"
	"github.com/db9979/sshtermy/internal/safe"
)

// lib: gemalte Bilder. Malen dauert, deshalb geschieht es nebenher; bis ein
// Bild fertig ist, fehlt es kurz (der Boden zeigt solange das alte).
type lib struct {
	mu    sync.Mutex
	pics  map[any]*pic
	jobs  []job
	busy  int
	inner bool // sofort malen (Tests, Standbilder)
	rev   uint64
}

type pic struct {
	img   *image.NRGBA
	x, y  float64 // Fußpunkt im Bild
	px    float64 // Bildpunkte je Feld, für die es gemalt ist
	ready bool
	born  time.Time
	used  time.Time
	lamps sync.Once
	hot   []ember // leuchtende Stellen (mood.go)
	under sync.Once
	shade *shade // Schatten am Boden (standing.go)
}

// glowing: leuchtende Stellen, beim ersten Mal gesucht.
func (p *pic) glowing() []ember {
	p.lamps.Do(func() { p.hot = embers(p.img) })
	return p.hot
}

// ground: Schatten am Boden, beim ersten Mal gemalt.
func (p *pic) ground() *shade {
	p.under.Do(func() { p.shade = groundShade(p.img) })
	return p.shade
}

type job struct {
	p    *pic
	rank int
	fn   func() (*image.NRGBA, float64, float64)
}

const (
	libMax  = 900
	libIdle = 40 * time.Second
)

func newLib() *lib { return &lib{pics: map[any]*pic{}} }

// get: Bild zu k; fehlt es, wird es mit Rang rank bestellt (klein zuerst).
func (l *lib) get(k any, rank int, now time.Time, fn func() (*image.NRGBA, float64, float64)) *pic {
	l.mu.Lock()
	if r := paint.Rev(); r != l.rev { // ein Bild wurde ausgetauscht
		l.pics, l.rev = map[any]*pic{}, r
	}
	p := l.pics[k]
	if p != nil {
		p.used = now
		ok := p.ready
		l.mu.Unlock()
		if ok {
			return p
		}
		return nil
	}
	p = &pic{used: now}
	l.pics[k] = p
	if len(l.pics) > libMax {
		for q, v := range l.pics {
			if v.ready && now.Sub(v.used) > libIdle {
				delete(l.pics, q)
			}
		}
	}
	if l.inner {
		l.mu.Unlock()
		p.img, p.x, p.y = fn()
		p.ready = true
		return p
	}
	l.jobs = append(l.jobs, job{p, rank, fn})
	if l.busy < max(1, runtime.GOMAXPROCS(0)*3/4) {
		l.busy++
		safe.Go("rpg/scene/lib.go", l.work)
	}
	l.mu.Unlock()
	return nil
}

// waiting: Bilder sind noch in Arbeit.
func (l *lib) waiting() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.busy > 0 || len(l.jobs) > 0
}

func (l *lib) work() {
	done := false
	defer func() {
		if !done { // Malen abgestürzt: Platz wieder freigeben
			l.mu.Lock()
			l.busy--
			l.mu.Unlock()
		}
	}()
	for {
		l.mu.Lock()
		if len(l.jobs) == 0 {
			l.busy--
			done = true
			l.mu.Unlock()
			return
		}
		b := 0
		for i := range l.jobs {
			if l.jobs[i].rank < l.jobs[b].rank {
				b = i
			}
		}
		j := l.jobs[b]
		l.jobs = append(l.jobs[:b], l.jobs[b+1:]...)
		l.mu.Unlock()
		img, x, y := j.fn()
		l.mu.Lock()
		j.p.img, j.p.x, j.p.y, j.p.ready, j.p.born = img, x, y, true, time.Now()
		l.mu.Unlock()
		gfx.Touch()
	}
}

func paintPic(p figure.Pic) (*image.NRGBA, float64, float64) { return p.Img, p.X, p.Y }
