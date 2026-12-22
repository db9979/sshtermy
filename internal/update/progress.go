package update

import (
	"context"
	"io"
	"sync/atomic"
	"time"
)

// Progress: Stand eines laufenden Updates für die Anzeige. Die Programmdatei
// bzw. Mac-App ist 60+ MB groß; auf einer langsamen Leitung dauert das
// Minuten, und ohne Zahlen sieht das Fenster aus, als hinge es.
// Alle Felder sind atomar: Apply schreibt, die Oberfläche liest.
type Progress struct {
	done    atomic.Int64
	total   atomic.Int64 // 0 = Größe unbekannt
	started atomic.Int64 // UnixNano, Beginn des aktuellen Versuchs
	phase   atomic.Int32
	tries   atomic.Int32
}

// Phasen eines Updates.
const (
	PhaseCheck    = iota // Prüfsummen und Signatur laden
	PhaseDownload        // Programmdatei/App laden
	PhaseInstall         // Prüfsumme stimmt: auspacken, Probestart, tauschen
)

// ProgressInfo: ein Schnappschuss von Progress.
type ProgressInfo struct {
	Phase   int
	Done    int64
	Total   int64         // 0 = unbekannt
	Rate    float64       // Bytes/s seit Beginn des Versuchs
	Left    time.Duration // 0 = unbekannt
	Attempt int           // 1 = erster Versuch
}

// Snapshot liest den Stand (nil-sicher).
func (p *Progress) Snapshot() ProgressInfo {
	if p == nil {
		return ProgressInfo{}
	}
	in := ProgressInfo{Phase: int(p.phase.Load()), Done: p.done.Load(), Total: p.total.Load(), Attempt: int(p.tries.Load())}
	if st := p.started.Load(); st != 0 && in.Done > 0 {
		if el := now().Sub(time.Unix(0, st)).Seconds(); el >= 1 {
			in.Rate = float64(in.Done) / el
		}
	}
	if in.Rate > 0 && in.Total > in.Done {
		in.Left = time.Duration(float64(in.Total-in.Done) / in.Rate * float64(time.Second))
	}
	return in
}

func (p *Progress) setPhase(ph int) {
	if p != nil {
		p.phase.Store(int32(ph))
	}
}

// begin: ein (neuer) Versuch für die große Datei beginnt.
func (p *Progress) begin(total int64) {
	p.phase.Store(PhaseDownload)
	p.done.Store(0)
	p.total.Store(max(total, 0))
	p.started.Store(now().UnixNano())
	p.tries.Add(1)
}

type progressKey struct{}

// WithProgress hängt p an ctx; Apply meldet darüber seinen Stand.
func WithProgress(ctx context.Context, p *Progress) context.Context {
	return context.WithValue(ctx, progressKey{}, p)
}

func progressFrom(ctx context.Context) *Progress {
	p, _ := ctx.Value(progressKey{}).(*Progress)
	return p
}

// countReader zählt gelesene Bytes in p.done.
type countReader struct {
	r io.Reader
	p *Progress
}

func (c countReader) Read(b []byte) (int, error) {
	n, err := c.r.Read(b)
	c.p.done.Add(int64(n))
	return n, err
}
