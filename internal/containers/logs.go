package containers

import (
	"regexp"
	"strings"
	"time"
)

// FollowScript verfolgt die Logs mehrerer Container in einem Strom. Jede
// Zeile kommt als „name|1|text“ (stdout) oder „name|2|text“ (stderr), mit
// Zeitstempel vorne im Text (docker logs -t). since (RFC 3339) setzt nach
// einem Neustart des Stroms fort, sonst die letzten tail Zeilen.
func FollowScript(list []Container, tail int, since string) string {
	var b strings.Builder
	b.WriteString(`f() { n=$1; shift
  ( ( "$@" 2>&3 | while IFS= read -r l; do printf '%s|1|%s\n' "$n" "$l"; done ) 3>&1 1>&4 | while IFS= read -r l; do printf '%s|2|%s\n' "$n" "$l"; done ) 4>&1
}
`)
	for _, c := range list {
		b.WriteString("f " + q(c.Name) + " " + c.followCmd(tail, since) + " &\n")
	}
	b.WriteString("wait\n")
	return b.String()
}

func (c Container) followCmd(tail int, since string) string {
	opt := " -f --timestamps"
	if since != "" {
		opt += " --since " + q(since)
	} else {
		opt += " --tail " + itoa(tail)
	}
	if c.Runtime == "k8s" {
		return "kubectl logs" + opt + " " + c.ns() + q(c.Name)
	}
	b := c.Runtime
	if c.Sudo {
		b = "sudo -n " + c.Runtime
	}
	return b + " logs" + opt + " " + q(c.Name)
}

// LogLine: eine Zeile aus FollowScript.
type LogLine struct {
	Name   string
	Stderr bool
	Time   time.Time
	Raw    string // Zeitstempel so, wie er kam (für --since)
	Text   string
	Level  Level
}

// ParseLogLine liest „name|1|2026-…Z text“.
func ParseLogLine(l string) (LogLine, bool) {
	name, rest, ok := strings.Cut(l, "|")
	if !ok {
		return LogLine{}, false
	}
	fd, text, ok := strings.Cut(rest, "|")
	if !ok || (fd != "1" && fd != "2") {
		return LogLine{}, false
	}
	ll := LogLine{Name: name, Stderr: fd == "2", Text: text}
	if ts, msg, ok := strings.Cut(text, " "); ok && len(ts) >= 20 && ts[4] == '-' && ts[10] == 'T' {
		if t, err := time.Parse(time.RFC3339Nano, ts); err == nil {
			ll.Time, ll.Raw, ll.Text = t, ts, msg
		}
	}
	ll.Text = strings.TrimRight(ll.Text, "\r")
	ll.Level = LevelOf(ll.Text)
	return ll, true
}

// Level: Stufe einer Logzeile.
type Level int

const (
	LvlNone Level = iota
	LvlDebug
	LvlInfo
	LvlWarn
	LvlError
)

var (
	// JSON („"level":"error"“), logfmt („level=warn“) und Klartext.
	lvlField = regexp.MustCompile(`(?i)"?(?:level|lvl|severity|loglevel)"?\s*[:=]\s*"?([a-z]+)`)
	lvlErr   = regexp.MustCompile(`(?i)\b(error|err|fatal|panic|crit|critical|emerg|alert|exception|traceback)\b|\[(error|crit|alert|emerg)\]`)
	lvlWarn  = regexp.MustCompile(`(?i)\b(warn|warning)\b|\[warn\]`)
	lvlDebug = regexp.MustCompile(`(?i)\b(debug|trace)\b`)
	lvlInfo  = regexp.MustCompile(`(?i)\b(info|notice)\b`)
	// nginx/Apache-Zugriffslog: „"GET / HTTP/1.1" 502 …“
	httpStatus = regexp.MustCompile(`" ([1-5])\d\d `)
)

// LevelOf schätzt die Stufe einer Zeile.
func LevelOf(text string) Level {
	if m := lvlField.FindStringSubmatch(text); m != nil {
		if l := levelWord(m[1]); l != LvlNone {
			return l
		}
	}
	if m := httpStatus.FindStringSubmatch(text); m != nil {
		switch m[1] {
		case "5":
			return LvlError
		case "4":
			return LvlWarn
		}
		return LvlInfo
	}
	switch {
	case lvlErr.MatchString(text):
		return LvlError
	case lvlWarn.MatchString(text):
		return LvlWarn
	case lvlDebug.MatchString(text):
		return LvlDebug
	case lvlInfo.MatchString(text):
		return LvlInfo
	}
	return LvlNone
}

func levelWord(w string) Level {
	switch strings.ToLower(w) {
	case "error", "err", "fatal", "panic", "crit", "critical", "emerg", "alert", "e", "f":
		return LvlError
	case "warn", "warning", "w":
		return LvlWarn
	case "debug", "trace", "d", "t":
		return LvlDebug
	case "info", "notice", "i", "information":
		return LvlInfo
	}
	return LvlNone
}
