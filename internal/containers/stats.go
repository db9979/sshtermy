package containers

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// StatsScript: misst alle laufenden Container der Laufzeit immer wieder
// (docker stats --no-stream braucht selbst etwa zwei Sekunden) und schreibt
// je Container „S|id|cpu%|mem|mem%|net|block|pids“, nach jeder Runde
// „@tick“. Läuft, bis die Sitzung endet.
func StatsScript(runtime string, sudo bool) string {
	b := runtime
	if sudo {
		b = "sudo -n " + runtime
	}
	pids := "{{.PIDs}}"
	if runtime == "podman" {
		pids = "{{.PIDS}}"
	}
	f := "{{.ID}}|{{.CPUPerc}}|{{.MemUsage}}|{{.MemPerc}}|{{.NetIO}}|{{.BlockIO}}|" + pids
	return `while :; do
  ` + b + ` stats --no-stream --format '` + f + `' 2>&1 | while IFS= read -r l; do printf 'S|%s\n' "$l"; done
  echo @tick
  sleep 1
done
`
}

// Stat: eine Messung eines Containers (Summen seit dem Start).
type Stat struct {
	ID             string
	CPU            float64 // Prozent (kann > 100 sein: mehrere Kerne)
	Mem, MemLimit  float64 // Bytes
	MemPct         float64
	NetRX, NetTX   float64 // Bytes gesamt
	BlockR, BlockW float64 // Bytes gesamt
	PIDs           int
}

// ParseStatLine liest eine „S|…“-Zeile; ok=false bei Fehlermeldungen.
func ParseStatLine(l string) (Stat, bool) {
	l = strings.TrimPrefix(strings.TrimSpace(l), "S|")
	f := strings.Split(l, "|")
	if len(f) < 7 {
		return Stat{}, false
	}
	var s Stat
	s.ID = strings.TrimSpace(f[0])
	if s.ID == "" || strings.Contains(s.ID, " ") || strings.HasPrefix(s.ID, "--") {
		return Stat{}, false
	}
	s.CPU = pct(f[1])
	s.Mem, s.MemLimit = pair(f[2])
	s.MemPct = pct(f[3])
	s.NetRX, s.NetTX = pair(f[4])
	s.BlockR, s.BlockW = pair(f[5])
	s.PIDs, _ = strconv.Atoi(strings.TrimSpace(f[6]))
	if s.MemPct == 0 && s.MemLimit > 0 {
		s.MemPct = s.Mem / s.MemLimit * 100
	}
	return s, true
}

func pct(s string) float64 {
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), "%"))
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) {
		return 0
	}
	return v
}

func pair(s string) (float64, float64) {
	a, b, _ := strings.Cut(s, "/")
	return ParseSize(a), ParseSize(b)
}

// ParseSize: „1.5GiB“, „12.3kB“, „800B“, „0B“ → Bytes. Docker schreibt
// Speicher binär (MiB), Netz und Platte dezimal (MB); beides geht.
func ParseSize(s string) float64 {
	s = strings.TrimSpace(s)
	if s == "" || s == "--" {
		return 0
	}
	i := 0
	for i < len(s) && (s[i] >= '0' && s[i] <= '9' || s[i] == '.') {
		i++
	}
	v, err := strconv.ParseFloat(s[:i], 64)
	if err != nil {
		return 0
	}
	unit := strings.ToLower(strings.TrimSpace(s[i:]))
	mul := map[string]float64{
		"": 1, "b": 1,
		"kb": 1e3, "mb": 1e6, "gb": 1e9, "tb": 1e12,
		"kib": 1 << 10, "mib": 1 << 20, "gib": 1 << 30, "tib": 1 << 40,
		"k": 1e3, "m": 1e6, "g": 1e9,
	}[unit]
	if mul == 0 {
		mul = 1
	}
	return v * mul
}

// Live: Messwerte eines Containers über die Zeit (für Raten und Kurven).
type Live struct {
	Last     Stat
	At       time.Time
	NetRate  [2]float64 // Bytes/s empfangen, gesendet
	DiskRate [2]float64 // Bytes/s lesen, schreiben
	CPUHist  []float64  // Prozent, älteste zuerst
	MemHist  []float64  // Prozent vom Limit
	Seen     int        // Runde, in der er zuletzt gemessen wurde
}

// HistLen: zwei Minuten bei etwa drei Sekunden je Runde.
const HistLen = 40

// Add nimmt eine neue Messung auf und rechnet die Raten aus.
func (l *Live) Add(s Stat, at time.Time, round int) {
	if !l.At.IsZero() {
		dt := at.Sub(l.At).Seconds()
		if dt > 0.2 {
			l.NetRate = [2]float64{rate(s.NetRX, l.Last.NetRX, dt), rate(s.NetTX, l.Last.NetTX, dt)}
			l.DiskRate = [2]float64{rate(s.BlockR, l.Last.BlockR, dt), rate(s.BlockW, l.Last.BlockW, dt)}
		}
	}
	l.Last, l.At, l.Seen = s, at, round
	l.CPUHist = appendCap(l.CPUHist, s.CPU)
	l.MemHist = appendCap(l.MemHist, s.MemPct)
}

func rate(cur, prev, dt float64) float64 {
	if cur < prev { // Neustart: Zähler fangen bei 0 an
		return 0
	}
	return (cur - prev) / dt
}

func appendCap(h []float64, v float64) []float64 {
	h = append(h, v)
	if len(h) > HistLen {
		h = h[len(h)-HistLen:]
	}
	return h
}

// Avg und Peak über den Verlauf.
func Avg(h []float64) float64 {
	if len(h) == 0 {
		return 0
	}
	s := 0.0
	for _, v := range h {
		s += v
	}
	return s / float64(len(h))
}

func Peak(h []float64) float64 {
	p := 0.0
	for _, v := range h {
		p = math.Max(p, v)
	}
	return p
}

// MatchID: docker stats liefert kurze IDs (12 Zeichen), ps auch; podman
// manchmal lange. Gleich, wenn eine der beiden mit der anderen beginnt.
func MatchID(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	if len(a) > len(b) {
		a, b = b, a
	}
	return strings.HasPrefix(b, a)
}
