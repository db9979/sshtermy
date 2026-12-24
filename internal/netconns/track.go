package netconns

import (
	"sort"
	"time"
)

// Wie lange eine verschwundene Verbindung noch grau stehen bleibt und wie
// lange der Verlauf beendete Verbindungen aufhebt.
const (
	FadeFor     = 30 * time.Second
	HistoryFor  = 5 * time.Minute
	historyMax  = 400
	counterSpan = 60 * time.Second
)

// Row: eine Verbindung, wie die Ansicht sie zeigt.
type Row struct {
	Conn
	In, Out float64   // Bytes pro Sekunde (nur Linux)
	First   time.Time // zuerst gesehen
	Gone    time.Time // verschwunden (sonst Null)
}

// Alive: noch offen.
func (r Row) Alive() bool { return r.Gone.IsZero() }

// Left: Restzeit, bis eine verschwundene Zeile ausgeblendet wird.
func (r Row) Left(now time.Time) time.Duration {
	if r.Alive() {
		return 0
	}
	return max(0, FadeFor-now.Sub(r.Gone))
}

type sample struct {
	at       time.Time
	counters map[string]int64
	ifaces   map[string]Iface
}

// Tracker verbindet die Abfragen: Raten, Alter, verschwundene Verbindungen,
// Zähler über die letzte Minute.
type Tracker struct {
	Last    Snapshot
	rows    map[string]*Row
	hist    []Row
	samples []sample
	Rounds  int
}

// NewTracker: leer.
func NewTracker() *Tracker { return &Tracker{rows: map[string]*Row{}} }

// Update: neue Abfrage einrechnen.
func (t *Tracker) Update(s Snapshot) {
	now := s.At
	if now.IsZero() {
		now = time.Now()
	}
	dt := now.Sub(t.Last.At).Seconds()
	seen := make(map[string]bool, len(s.Conns))
	for _, c := range s.Conns {
		k := c.Key()
		if seen[k] {
			continue // gleicher Socket in mehreren Prozessen (fork): erster zählt
		}
		seen[k] = true
		r := t.rows[k]
		if r == nil || !r.Alive() {
			t.rows[k] = &Row{Conn: c, First: now}
			continue
		}
		if dt > 0 && t.Rounds > 0 {
			if d := c.BytesRecv - r.BytesRecv; d >= 0 {
				r.In = float64(d) / dt
			}
			if d := c.BytesAcked - r.BytesAcked; d >= 0 {
				r.Out = float64(d) / dt
			}
		}
		first, in, out := r.First, r.In, r.Out
		*r = Row{Conn: c, First: first, In: in, Out: out}
	}
	for k, r := range t.rows {
		if seen[k] {
			continue
		}
		if r.Alive() {
			r.Gone, r.In, r.Out = now, 0, 0
			if !r.Listening() {
				t.hist = append(t.hist, *r)
			}
			continue
		}
		if now.Sub(r.Gone) > FadeFor {
			delete(t.rows, k)
		}
	}
	cut := 0
	for cut < len(t.hist) && (now.Sub(t.hist[cut].Gone) > HistoryFor || len(t.hist)-cut > historyMax) {
		cut++
	}
	t.hist = t.hist[cut:]

	sm := sample{at: now, counters: s.Counters, ifaces: map[string]Iface{}}
	for _, f := range s.Ifaces {
		sm.ifaces[f.Name] = f
	}
	t.samples = append(t.samples, sm)
	for len(t.samples) > 2 && now.Sub(t.samples[1].at) >= counterSpan {
		t.samples = t.samples[1:]
	}
	t.Last = s
	t.Rounds++
}

// Rows: offene Verbindungen und die eben verschwundenen (grau mit Restzeit).
func (t *Tracker) Rows() []Row {
	out := make([]Row, 0, len(t.rows))
	for _, r := range t.rows {
		out = append(out, *r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key() < out[j].Key() })
	return out
}

// History: beendete Verbindungen der letzten fünf Minuten, neueste zuerst.
func (t *Tracker) History() []Row {
	out := make([]Row, len(t.hist))
	for i, r := range t.hist {
		out[len(t.hist)-1-i] = r
	}
	return out
}

// Delta: Zuwachs eines Zählers über die letzte Minute (ok = genug Messpunkte).
func (t *Tracker) Delta(name string) (int64, bool) {
	if len(t.samples) < 2 {
		return 0, false
	}
	a, b := t.samples[0].counters, t.samples[len(t.samples)-1].counters
	x, ok1 := a[name]
	y, ok2 := b[name]
	if !ok1 || !ok2 || y < x {
		return 0, false
	}
	return y - x, true
}

// IfaceDelta: Zuwachs der Fehler- und Drop-Zähler je Karte über die letzte Minute.
func (t *Tracker) IfaceDelta() []Iface {
	if len(t.samples) < 2 {
		return nil
	}
	a, b := t.samples[0], t.samples[len(t.samples)-1]
	var out []Iface
	for name, y := range b.ifaces {
		x, ok := a.ifaces[name]
		if !ok {
			continue
		}
		d := Iface{Name: name, RxBytes: y.RxBytes - x.RxBytes, TxBytes: y.TxBytes - x.TxBytes,
			RxErr: y.RxErr - x.RxErr, RxDrop: y.RxDrop - x.RxDrop, TxErr: y.TxErr - x.TxErr, TxDrop: y.TxDrop - x.TxDrop}
		if d.RxErr < 0 || d.RxDrop < 0 || d.TxErr < 0 || d.TxDrop < 0 {
			continue // Zähler zurückgesetzt
		}
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Span: wie viel Zeit die Zähler abdecken.
func (t *Tracker) Span() time.Duration {
	if len(t.samples) < 2 {
		return 0
	}
	return t.samples[len(t.samples)-1].at.Sub(t.samples[0].at)
}

// ListenPorts: lokale Ports, auf denen etwas lauscht (für die Richtung).
func (t *Tracker) ListenPorts() map[string]bool {
	m := map[string]bool{}
	for _, r := range t.rows {
		if r.Alive() && r.Listening() {
			m[r.Proto+"/"+itoa(r.LocalPort)] = true
		}
	}
	return m
}

// Clone: unabhängige Kopie (Pause friert den Stand ein).
func (t *Tracker) Clone() *Tracker {
	c := &Tracker{Last: t.Last, rows: make(map[string]*Row, len(t.rows)), Rounds: t.Rounds}
	for k, r := range t.rows {
		x := *r
		c.rows[k] = &x
	}
	c.hist = append([]Row(nil), t.hist...)
	c.samples = append([]sample(nil), t.samples...)
	return c
}
