package nettools

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Cron: eine crontab-Zeile (5 Felder, wie crontab(5)), für die Vorschau der
// nächsten Läufe. Namen (jan, mon), Bereiche, Schritte, Listen und die
// Kürzel @hourly … @yearly gehen; Sekunden und Quartz-Syntax nicht.
type Cron struct {
	Expr                   string // die 5 Felder
	Command                string // Rest der Zeile
	min, hr, dom, mon, dow [64]bool
	domStar, dowStar       bool
	Reboot                 bool
}

var cronAlias = map[string]string{
	"@yearly": "0 0 1 1 *", "@annually": "0 0 1 1 *", "@monthly": "0 0 1 * *",
	"@weekly": "0 0 * * 0", "@daily": "0 0 * * *", "@midnight": "0 0 * * *", "@hourly": "0 * * * *",
}

var monNames = []string{"jan", "feb", "mar", "apr", "may", "jun", "jul", "aug", "sep", "oct", "nov", "dec"}
var dowNames = []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}

// ParseCron liest eine Zeile (mit oder ohne Befehl dahinter; eine Zeile aus
// /etc/crontab mit Benutzerspalte geht auch, der Benutzer landet im Befehl).
func ParseCron(line string) (Cron, error) {
	f := strings.Fields(strings.TrimSpace(line))
	if len(f) == 0 {
		return Cron{}, errors.New("empty")
	}
	var c Cron
	if strings.HasPrefix(f[0], "@") {
		if f[0] == "@reboot" {
			c.Reboot, c.Expr, c.Command = true, "@reboot", strings.Join(f[1:], " ")
			return c, nil
		}
		e, ok := cronAlias[strings.ToLower(f[0])]
		if !ok {
			return Cron{}, fmt.Errorf("unknown %s", f[0])
		}
		f = append(strings.Fields(e), f[1:]...)
	}
	if len(f) < 5 {
		return Cron{}, errors.New("need 5 fields: minute hour day month weekday")
	}
	c.Expr, c.Command = strings.Join(f[:5], " "), strings.Join(f[5:], " ")
	var err error
	if _, err = field(f[0], 0, 59, nil, &c.min); err != nil {
		return Cron{}, fmt.Errorf("minute: %w", err)
	}
	if _, err = field(f[1], 0, 23, nil, &c.hr); err != nil {
		return Cron{}, fmt.Errorf("hour: %w", err)
	}
	if c.domStar, err = field(f[2], 1, 31, nil, &c.dom); err != nil {
		return Cron{}, fmt.Errorf("day of month: %w", err)
	}
	if _, err = field(f[3], 1, 12, monNames, &c.mon); err != nil {
		return Cron{}, fmt.Errorf("month: %w", err)
	}
	if c.dowStar, err = field(f[4], 0, 7, dowNames, &c.dow); err != nil {
		return Cron{}, fmt.Errorf("day of week: %w", err)
	}
	if c.dow[7] {
		c.dow[0] = true // 7 = Sonntag
	}
	return c, nil
}

// field füllt set; star = Feld beginnt mit „*“ (für die Tag-Regel).
func field(s string, lo, hi int, names []string, set *[64]bool) (bool, error) {
	star := strings.HasPrefix(s, "*")
	for _, part := range strings.Split(s, ",") {
		step := 1
		if i := strings.Index(part, "/"); i >= 0 {
			n, err := strconv.Atoi(part[i+1:])
			if err != nil || n <= 0 {
				return star, fmt.Errorf("bad step %q", part)
			}
			step, part = n, part[:i]
		}
		a, b := lo, hi
		switch {
		case part == "*":
		case strings.Contains(part, "-"):
			x, y, _ := strings.Cut(part, "-")
			var err error
			if a, err = num(x, lo, names); err != nil {
				return star, err
			}
			if b, err = num(y, lo, names); err != nil {
				return star, err
			}
		default:
			n, err := num(part, lo, names)
			if err != nil {
				return star, err
			}
			a, b = n, n
			if strings.Contains(s, "/") && step > 1 {
				b = hi // „5/15“ = ab 5 alle 15
			}
		}
		if a < lo || b > hi || a > b {
			return star, fmt.Errorf("out of range %q (%d-%d)", part, lo, hi)
		}
		for v := a; v <= b; v += step {
			set[v] = true
		}
	}
	return star, nil
}

func num(s string, lo int, names []string) (int, error) {
	if n, err := strconv.Atoi(s); err == nil {
		return n, nil
	}
	for i, n := range names {
		if strings.EqualFold(s, n) {
			return i + lo, nil
		}
	}
	return 0, fmt.Errorf("bad value %q", s)
}

func (c Cron) dayOK(t time.Time) bool {
	d, w := c.dom[t.Day()], c.dow[int(t.Weekday())]
	switch {
	case c.domStar && c.dowStar:
		return true
	case c.domStar:
		return w
	case c.dowStar:
		return d
	}
	return d || w // beide eingeschränkt: einer reicht (crontab(5))
}

// Next: die nächsten n Läufe nach from (Ortszeit von from), höchstens
// vier Jahre voraus.
func (c Cron) Next(from time.Time, n int) []time.Time {
	if c.Reboot {
		return nil
	}
	var out []time.Time
	t := from.Truncate(time.Minute).Add(time.Minute)
	end := from.AddDate(4, 0, 0)
	for len(out) < n && t.Before(end) {
		switch {
		case !c.mon[int(t.Month())]:
			t = time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, t.Location())
		case !c.dayOK(t):
			t = time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, t.Location())
		case !c.hr[t.Hour()]:
			t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour()+1, 0, 0, 0, t.Location())
		case !c.min[t.Minute()]:
			t = t.Add(time.Minute)
		default:
			out = append(out, t)
			t = t.Add(time.Minute)
		}
	}
	return out
}
