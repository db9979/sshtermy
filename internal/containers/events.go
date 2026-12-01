package containers

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// EventsScript verfolgt Container-Ereignisse (Start, Stopp, Absturz,
// Health, OOM). Ohne docker/podman oder ohne Rechte: „@none“ und Ende.
// since (z. B. „1h“) holt zusätzlich die Vergangenheit; until beendet den
// Strom (für die Zeitleiste), sonst läuft er weiter.
func EventsScript(since, until string) string {
	opt := ""
	if since != "" {
		opt += " --since " + q(since)
	}
	if until != "" {
		opt += " --until " + q(until)
	}
	return `B=
for rt in docker podman; do command -v $rt >/dev/null 2>&1 && { B=$rt; break; }; done
[ -z "$B" ] && { echo @none; exit 0; }
if ! $B info >/dev/null 2>&1; then
  if command -v sudo >/dev/null 2>&1 && sudo -n true 2>/dev/null && sudo -n $B info >/dev/null 2>&1; then B="sudo -n $B"; else echo @none; exit 0; fi
fi
echo "@ok $B"
exec $B events --filter type=container --format '{{json .}}'` + opt + "\n"
}

// Event: ein Container-Ereignis.
type Event struct {
	Time    time.Time
	Name    string
	Project string
	Action  string // start, stop, die, kill, restart, oom, health, pause, unpause, create, destroy
	Health  string // bei Action "health": healthy, unhealthy, starting
	Exit    int    // bei die
	Image   string
}

// ParseEvent liest eine JSON-Zeile von docker events oder podman events.
// ok=false für exec_*-Ereignisse (Healthchecks erzeugen sie ständig) und
// alles Unlesbare.
func ParseEvent(line string) (Event, bool) {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "{") {
		return Event{}, false
	}
	var raw struct {
		// docker
		Status   string `json:"status"`
		Action   string
		TimeNano int64 `json:"timeNano"`
		Time     json.RawMessage
		From     string `json:"from"`
		Actor    struct {
			Attributes map[string]string
		}
		// podman
		Name              string
		Image             string
		Status2           string `json:"Status"`
		ContainerExitCode int
		HealthStatus      string
		Attributes        map[string]string
	}
	if err := json.Unmarshal([]byte(line), &raw); err != nil {
		return Event{}, false
	}
	ev := Event{}
	act := raw.Action
	if act == "" {
		act = raw.Status
	}
	if act == "" {
		act = raw.Status2
	}
	attrs := raw.Actor.Attributes
	if attrs == nil {
		attrs = raw.Attributes
	}
	ev.Name = attrs["name"]
	if ev.Name == "" {
		ev.Name = raw.Name
	}
	ev.Image = raw.From
	if ev.Image == "" {
		ev.Image = raw.Image
	}
	ev.Project = attrs["com.docker.compose.project"]
	act = strings.ToLower(strings.TrimSpace(act))
	switch {
	case strings.HasPrefix(act, "exec_"), strings.HasPrefix(act, "exec "), act == "exec", act == "exec_died", act == "attach", act == "cleanup", act == "sync", act == "mount", act == "unmount", act == "checkpoint", act == "init":
		return Event{}, false
	case strings.HasPrefix(act, "health_status"):
		ev.Action = "health"
		_, h, _ := strings.Cut(act, ":")
		ev.Health = strings.TrimSpace(h)
	case act == "health_status" || act == "healthstatus":
		ev.Action = "health"
	case act == "died":
		ev.Action = "die"
	default:
		ev.Action = act
	}
	if ev.Action == "health" && ev.Health == "" {
		ev.Health = strings.ToLower(raw.HealthStatus)
	}
	if ev.Action == "die" {
		if v, err := strconv.Atoi(attrs["exitCode"]); err == nil {
			ev.Exit = v
		} else {
			ev.Exit = raw.ContainerExitCode
		}
	}
	switch {
	case raw.TimeNano > 0:
		ev.Time = time.Unix(0, raw.TimeNano)
	case len(raw.Time) > 0:
		s := strings.Trim(string(raw.Time), `"`)
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			ev.Time = time.Unix(n, 0)
		} else if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
			ev.Time = t
		}
	}
	if ev.Time.IsZero() {
		ev.Time = time.Now()
	}
	if ev.Name == "" || ev.Action == "" {
		return Event{}, false
	}
	return ev, true
}

// AlertKind: was gemeldet wird.
type AlertKind int

const (
	AlertNone      AlertKind = iota
	AlertCrashLoop           // mehrmals kurz hintereinander abgestürzt
	AlertUnhealthy           // Healthcheck schlägt fehl
	AlertOOM                 // wegen Speichermangel beendet
)

// Alert: eine Meldung zu einem Container.
type Alert struct {
	Kind  AlertKind
	Name  string
	Count int // Abstürze im Fenster
	Exit  int
}

// Detector erkennt Absturz-Schleifen, „unhealthy“ und OOM. Jede Art meldet
// sich je Container höchstens einmal in Quiet.
type Detector struct {
	Window time.Duration // Zeitraum für die Schleife (Standard 10 min)
	Need   int           // so viele Abstürze (Standard 3)
	Quiet  time.Duration // Ruhe nach einer Meldung (Standard 30 min)
	dies   map[string][]time.Time
	health map[string]string
	last   map[string]time.Time
	stop   map[string]time.Time // gewollt gestoppt (stop/kill kurz vor die)
}

// Feed nimmt ein Ereignis auf und liefert eine Meldung oder AlertNone.
func (d *Detector) Feed(ev Event) Alert {
	if d.dies == nil {
		d.dies, d.health, d.last, d.stop = map[string][]time.Time{}, map[string]string{}, map[string]time.Time{}, map[string]time.Time{}
	}
	win, need, quiet := d.Window, d.Need, d.Quiet
	if win == 0 {
		win = 10 * time.Minute
	}
	if need == 0 {
		need = 3
	}
	if quiet == 0 {
		quiet = 30 * time.Minute
	}
	fire := func(k AlertKind, a Alert) Alert {
		key := ev.Name + "|" + strconv.Itoa(int(k))
		if t, ok := d.last[key]; ok && ev.Time.Sub(t) < quiet {
			return Alert{}
		}
		d.last[key] = ev.Time
		a.Kind, a.Name = k, ev.Name
		return a
	}
	switch ev.Action {
	case "oom":
		return fire(AlertOOM, Alert{})
	case "health":
		prev := d.health[ev.Name]
		d.health[ev.Name] = ev.Health
		if ev.Health == "unhealthy" && prev != "unhealthy" {
			return fire(AlertUnhealthy, Alert{})
		}
	case "stop", "kill":
		d.stop[ev.Name] = ev.Time
	case "destroy":
		delete(d.dies, ev.Name)
		delete(d.health, ev.Name)
	case "die":
		if t, ok := d.stop[ev.Name]; ok && ev.Time.Sub(t) < 30*time.Second {
			return Alert{} // jemand hat ihn gestoppt, kein Absturz
		}
		l := d.dies[ev.Name]
		keep := l[:0]
		for _, t := range l {
			if ev.Time.Sub(t) < win {
				keep = append(keep, t)
			}
		}
		keep = append(keep, ev.Time)
		d.dies[ev.Name] = keep
		if len(keep) >= need {
			return fire(AlertCrashLoop, Alert{Count: len(keep), Exit: ev.Exit})
		}
	}
	return Alert{}
}
