package gui

// Bewegung im eigenen Fenster (gfx, Stufe aus Einstellungen › Bewegung):
//
//   - Popups (Palette, Dialoge, Auswahl) gleiten beim Öffnen ein Stück nach
//     oben und blenden weich ein, beim Schließen wieder aus. Der abgedunkelte
//     Hintergrund blendet mit.
//   - Mausrad im Verlauf: Das Fenster erkennt, dass sich die Ausgabe um ein
//     paar Zeilen verschoben hat, und schiebt sie pixelweise statt in einem
//     Sprung.
//   - Farbschema-Wechsel blendet über.
//
// Das Terminal-Programm zeichnet weiter Zeichen für Zeichen; das Fenster
// hebt sich nur das letzte Bild auf und blendet zwischen beiden über. Die
// Zellen-Überblendung der Oberfläche (ui/dialog.go) entfällt dann.

import (
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	uv "github.com/charmbracelet/ultraviolet"

	"github.com/db9979/sshtermy/internal/gfx"
)

type animKind int

const (
	animNone   animKind = iota
	animPop             // Popup ein- oder ausblenden (mit Gleiten)
	animFade            // ganzes Bild überblenden (Popup-Wechsel, Farbschema)
	animScroll          // Verlauf weich schieben
)

// motionAnim: eine laufende Bewegung. Bilder: from = Stand davor, cur = jetzt.
type motionAnim struct {
	kind   animKind
	start  time.Time
	dur    time.Duration
	appear bool     // animPop: true = geht auf, false = geht zu
	pop    gfx.Rect // animPop: Zellen des Popups
	slide  float64  // animPop: Gleitweg in Pixeln
	area   gfx.Rect // animScroll: verschobene Fläche (Zellen)
	rows   int      // animScroll: Zeilen, um die der Inhalt nach unten wanderte (< 0 = nach oben)
}

// progress: 0 … 1 (weich auslaufend) und ob noch etwas läuft.
func (m *motionAnim) progress(now time.Time) (float64, bool) {
	if m.kind == animNone {
		return 1, false
	}
	t := float64(now.Sub(m.start)) / float64(m.dur)
	if t >= 1 {
		return 1, false
	}
	return ease(math.Max(0, t)), true
}

// ease: kubisch auslaufen (schnell los, sanft am Ende).
func ease(t float64) float64 {
	u := 1 - t
	return 1 - u*u*u
}

// slowMotion: SSHTERMY_MOTION_SLOW=20 dehnt alle Bewegungen (Bildschirmfotos
// unter langsamen Testumgebungen, zum Ansehen einzelner Zwischenbilder).
var slowMotion = func() float64 {
	if f, err := strconv.ParseFloat(os.Getenv("SSHTERMY_MOTION_SLOW"), 64); err == nil && f > 0 {
		return f
	}
	return 1
}()

func slowed(d time.Duration) time.Duration { return time.Duration(float64(d) * slowMotion) }

// Dauer je Stufe (1 = dezent, 2 = voll).
func popDur(level int) time.Duration {
	if level >= 2 {
		return slowed(170 * time.Millisecond)
	}
	return slowed(110 * time.Millisecond)
}

func scrollDur(level int) time.Duration {
	if level >= 2 {
		return slowed(130 * time.Millisecond)
	}
	return slowed(90 * time.Millisecond)
}

func fadeDur() time.Duration { return slowed(220 * time.Millisecond) } // Farbschema-Wechsel

// scrollShift: Um wie viele Zeilen ist der Inhalt der Fläche r gewandert?
// > 0 = nach unten (Mausrad hoch, ältere Zeilen kommen oben dazu), < 0 =
// nach oben, 0 = keine eindeutige Verschiebung. Leere Zeilen zählen nicht.
func scrollShift(prev, cur []uv.Cell, cw, ch int, r gfx.Rect) int {
	if len(prev) != len(cur) || len(cur) != cw*ch || r.W <= 0 || r.H < 4 {
		return 0
	}
	// letzte Spalte nicht vergleichen: dort steht oft die Bildlaufleiste
	x0, x1 := max(0, r.X), min(cw, r.X+r.W-1)
	y0, y1 := max(0, r.Y), min(ch, r.Y+r.H)
	if x1 <= x0 || y1-y0 < 4 {
		return 0
	}
	row := func(cells []uv.Cell, y int) string {
		var b strings.Builder
		for x := x0; x < x1; x++ {
			b.WriteString(cells[y*cw+x].Content)
			b.WriteByte(0)
		}
		return b.String()
	}
	blank := func(s string) bool { return strings.Trim(s, " \x00") == "" }
	n := y1 - y0
	pr, cr := make([]string, n), make([]string, n)
	same := true
	for i := 0; i < n; i++ {
		pr[i], cr[i] = row(prev, y0+i), row(cur, y0+i)
		same = same && pr[i] == cr[i]
	}
	if same {
		return 0
	}
	best, bestHit := 0, 0
	for _, k := range []int{1, -1, 2, -2, 3, -3, 4, -4, 5, -5, 6, -6, 8, -8, 10, -10} {
		if abs(k)*2 > n {
			continue
		}
		hit, cnt := 0, 0
		for i := 0; i < n; i++ {
			j := i - k
			if j < 0 || j >= n || blank(cr[i]) {
				continue
			}
			cnt++
			if cr[i] == pr[j] {
				hit++
			}
		}
		// fast alles passt, und genug Zeilen mit Inhalt
		if hit >= 3 && hit*10 >= cnt*7 && hit > bestHit {
			best, bestHit = k, hit
		}
	}
	return best
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
