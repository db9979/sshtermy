package ui

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/containers"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/safe"
)

// Logs mehrerer Container in einem Strom (l in der Container-Zentrale,
// ⏎ auf einem Projekt). Jeder Container hat eine feste Farbe, stderr ist
// mit ┃ markiert, Fehler und Warnungen sind hervorgehoben (Klartext, JSON,
// logfmt, nginx). / filtert per regulärem Ausdruck, auch neue Zeilen.
// Projekt-Logs folgen neu erstellten Containern und setzen nach einem
// Abbruch beim letzten Zeitstempel fort.

const dkLogMax = 5000

type dkLogs struct {
	title   string
	project string // folgt den Containern dieses Projekts ("" = feste Liste)
	targets []containers.Container
	lines   []containers.LogLine
	last    map[string]containers.LogLine // je Container die letzte Zeile (Fortsetzen)
	colors  map[string]int
	follow  bool
	off     int // Zeilen vom Ende (beim Zurückblättern)
	wrap    bool
	ts      bool
	re      *regexp.Regexp
	reErr   string
	finding bool
	in      textinput.Model
	cancel  context.CancelFunc
	seq     int
	ended   string
}

type dkLogBatchMsg struct {
	seq   int
	lines []containers.LogLine
}

type dkLogEndMsg struct {
	seq int
	err error
}

// dkLogColors: feste Farben je Container (keine Warn-/Fehlerfarbe).
var dkLogColors = []string{"cyan", "purple", "blue", "orange", "green"}

func (a *App) dkOpenLogs(s *session, r dkRow) tea.Cmd {
	d := &a.dk
	targets, title := a.dkTargets(r)
	if len(targets) == 0 {
		return nil
	}
	in := newInput("", false)
	in.Placeholder = i18n.T("regulärer Ausdruck, z. B. (?i)error|warn")
	lg := &dkLogs{title: title, targets: targets, follow: true, colors: map[string]int{}, last: map[string]containers.LogLine{}, in: in}
	if r.proj >= 0 && len(d.marked) == 0 {
		lg.project = d.projs[r.proj].Runtime + "/" + d.projs[r.proj].Name
	}
	names := make([]string, 0, len(targets))
	for _, c := range targets {
		names = append(names, c.Name)
	}
	sort.Strings(names)
	for i, n := range names {
		lg.colors[n] = i % len(dkLogColors)
	}
	if d.logs != nil && d.logs.cancel != nil {
		d.logs.cancel()
	}
	d.logs, d.mode = lg, dmLogs
	return a.dkLogsStart(s, "")
}

// dkLogsStart: Strom (neu) starten; since setzt fort.
func (a *App) dkLogsStart(s *session, since string) tea.Cmd {
	lg := a.dk.logs
	if lg == nil {
		return nil
	}
	if lg.cancel != nil {
		lg.cancel()
	}
	lg.seq++
	lg.ended = ""
	ctx, cancel := context.WithCancel(context.Background())
	lg.cancel = cancel
	ev, seq, cl, stream := a.events, lg.seq, s.client, dkStream
	script := containers.FollowScript(lg.targets, 200, since)
	send := func(m tea.Msg) {
		select {
		case ev <- m:
		case <-ctx.Done():
		}
	}
	safe.Go("ui/docker_logs.go", func() {
		var mu sync.Mutex
		var batch []containers.LogLine
		done := make(chan struct{})
		go func() {
			defer safe.Recover("ui/docker_logs.go")
			t := time.NewTicker(150 * time.Millisecond)
			defer t.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-done:
					return
				case <-t.C:
					mu.Lock()
					b := batch
					batch = nil
					mu.Unlock()
					if len(b) > 0 {
						send(dkLogBatchMsg{seq: seq, lines: b})
					}
				}
			}
		}()
		err := stream(cl, ctx, script, func(l string) {
			if ll, ok := containers.ParseLogLine(l); ok {
				ll.Text = ansi.Strip(ll.Text)
				ll.Level = containers.LevelOf(ll.Text)
				mu.Lock()
				batch = append(batch, ll)
				mu.Unlock()
			}
		})
		close(done)
		mu.Lock()
		b := batch
		mu.Unlock()
		if len(b) > 0 {
			send(dkLogBatchMsg{seq: seq, lines: b})
		}
		if ctx.Err() == nil {
			send(dkLogEndMsg{seq: seq, err: err})
		}
	})
	return nil
}

// dkLogsFollowProject: neue Container des Projekts (neu erstellt,
// hochskaliert) in den Strom aufnehmen.
func (a *App) dkLogsFollowProject(s *session) tea.Cmd {
	d := &a.dk
	lg := d.logs
	if lg == nil || lg.project == "" {
		return nil
	}
	var now []containers.Container
	for _, p := range d.projs {
		if p.Runtime+"/"+p.Name == lg.project {
			for _, i := range p.Members {
				now = append(now, d.res.List[i])
			}
		}
	}
	if len(now) == 0 {
		return nil
	}
	have := map[string]bool{}
	for _, c := range lg.targets {
		have[c.ID] = true
	}
	changed := len(now) != len(lg.targets)
	for _, c := range now {
		if !have[c.ID] {
			changed = true
		}
		if _, ok := lg.colors[c.Name]; !ok {
			lg.colors[c.Name] = len(lg.colors) % len(dkLogColors)
		}
	}
	if !changed {
		return nil
	}
	lg.targets = now
	return a.dkLogsStart(s, a.dkLogsSince())
}

// dkLogsSince: jüngster Zeitstempel im Puffer (zum Fortsetzen).
func (a *App) dkLogsSince() string {
	lg := a.dk.logs
	var t time.Time
	raw := ""
	for _, l := range lg.last {
		if l.Time.After(t) {
			t, raw = l.Time, l.Raw
		}
	}
	return raw
}

func (a *App) dkLogsMsg(msg tea.Msg) (tea.Cmd, bool) {
	lg := a.dk.logs
	switch m := msg.(type) {
	case dkLogBatchMsg:
		if lg == nil || m.seq != lg.seq {
			return nil, true
		}
		for _, l := range m.lines {
			if prev, ok := lg.last[l.Name]; ok && !l.Time.IsZero() {
				// beim Fortsetzen kommt die letzte Zeile noch einmal
				if l.Time.Before(prev.Time) || (l.Time.Equal(prev.Time) && l.Text == prev.Text) {
					continue
				}
			}
			lg.last[l.Name] = l
			lg.lines = append(lg.lines, l)
			if !lg.follow && (lg.re == nil || lg.re.MatchString(l.Text)) {
				lg.off++ // Ansicht bleibt stehen, während unten Neues ankommt
			}
		}
		if len(lg.lines) > dkLogMax {
			lg.lines = append([]containers.LogLine(nil), lg.lines[len(lg.lines)-dkLogMax:]...)
		}
		return nil, true
	case dkLogEndMsg:
		if lg == nil || m.seq != lg.seq {
			return nil, true
		}
		lg.cancel = nil
		if m.err != nil && !errors.Is(m.err, context.Canceled) {
			lg.ended = m.err.Error()
		} else {
			lg.ended = i18n.T("Strom beendet (alle Container gestoppt?)")
		}
		return nil, true
	}
	return nil, false
}

func (a *App) dkLogsKeys() [][2]string {
	lg := a.dk.logs
	if lg != nil && lg.finding {
		return [][2]string{{"⏎", i18n.T("filtern")}, {"Esc", i18n.T("Filter aus")}}
	}
	k := [][2]string{{"/", i18n.T("filtern (Regex)")}, {"w", i18n.T("umbrechen")}, {"t", i18n.T("Zeitstempel")}, {"↑↓", i18n.T("blättern")}, {"Ende", i18n.T("live")}}
	if lg != nil && lg.ended != "" {
		k = append(k, [2]string{"r", i18n.T("neu starten")})
	}
	return append(k, [2]string{"k", i18n.T("KI wertet aus")}, [2]string{"c", i18n.T("kopieren")}, [2]string{"Esc", i18n.T("zurück")})
}

// dkLogsVisible: Zeilen nach Filter.
func (lg *dkLogs) visible() []containers.LogLine {
	if lg.re == nil {
		return lg.lines
	}
	var out []containers.LogLine
	for _, l := range lg.lines {
		if lg.re.MatchString(l.Text) || lg.re.MatchString(l.Name) {
			out = append(out, l)
		}
	}
	return out
}

func (a *App) updateDkLogs(msg tea.Msg) tea.Cmd {
	d := &a.dk
	lg := d.logs
	if lg == nil {
		d.mode = dmList
		return nil
	}
	if mw, ok := msg.(tea.MouseWheelMsg); ok {
		if mw.Button == tea.MouseWheelUp {
			a.dkLogsScroll(3)
		} else if mw.Button == tea.MouseWheelDown {
			a.dkLogsScroll(-3)
		}
		return nil
	}
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		if lg.finding {
			var cmd tea.Cmd
			lg.in, cmd = lg.in.Update(msg)
			return cmd
		}
		return nil
	}
	key := k.String()
	if lg.finding {
		switch key {
		case "esc":
			lg.finding, lg.re, lg.reErr = false, nil, ""
			lg.in.SetValue("")
			lg.in.Blur()
		case "enter":
			lg.finding = false
			lg.in.Blur()
		default:
			var cmd tea.Cmd
			lg.in, cmd = lg.in.Update(msg)
			a.dkLogsSetFilter(lg.in.Value())
			return cmd
		}
		return nil
	}
	s := a.byID(d.sid)
	switch key {
	case "esc", "q":
		if lg.re != nil {
			lg.re, lg.reErr = nil, ""
			lg.in.SetValue("")
			return nil
		}
		if lg.cancel != nil {
			lg.cancel()
		}
		d.logs, d.mode = nil, dmList
	case "/":
		lg.finding = true
		return lg.in.Focus()
	case "w":
		lg.wrap = !lg.wrap
	case "t":
		lg.ts = !lg.ts
	case "up":
		a.dkLogsScroll(1)
	case "down":
		a.dkLogsScroll(-1)
	case "pgup":
		a.dkLogsScroll(max(1, a.h-8))
	case "pgdown":
		a.dkLogsScroll(-max(1, a.h-8))
	case "home":
		a.dkLogsScroll(len(lg.lines))
	case "end", "f":
		lg.off, lg.follow = 0, true
	case "r":
		if s != nil && lg.cancel == nil {
			return a.dkLogsStart(s, a.dkLogsSince())
		}
	case "c":
		var b strings.Builder
		for _, l := range lg.visible() {
			b.WriteString(dkLogPlain(l, lg.ts) + "\n")
		}
		a.flash(i18n.T("Logs als Text kopiert"))
		return tea.SetClipboard(b.String())
	case "k":
		if s == nil {
			return nil
		}
		if !a.st.LLM().SendScreen {
			a.flash(i18n.T("Terminal-Inhalt an die KI ist in den KI-Einstellungen ausgeschaltet"))
			return nil
		}
		vis := lg.visible()
		if len(vis) == 0 {
			a.flash(i18n.T("Der Container hat keine Logs"))
			return nil
		}
		if len(vis) > diagnoseLines {
			vis = vis[len(vis)-diagnoseLines:]
		}
		var b strings.Builder
		for _, l := range vis {
			b.WriteString(dkLogPlain(l, true) + "\n")
		}
		title := lg.title
		if lg.cancel != nil {
			lg.cancel()
		}
		d.logs = nil
		a.leaveDocker()
		return a.diagnoseWith(s, b.String(), fmt.Sprintf(i18n.T("Logs von %s (%s)"), title, plural(len(vis), i18n.T("Zeile"), i18n.T("Zeilen"))))
	}
	return nil
}

func (a *App) dkLogsSetFilter(v string) {
	lg := a.dk.logs
	v = strings.TrimSpace(v)
	if v == "" {
		lg.re, lg.reErr = nil, ""
		return
	}
	re, err := regexp.Compile(v)
	if err != nil {
		lg.reErr = i18n.T("Ausdruck unvollständig: ") + err.Error()
		return
	}
	lg.re, lg.reErr, lg.off = re, "", 0
}

func (a *App) dkLogsScroll(n int) {
	lg := a.dk.logs
	lg.off = clamp(lg.off+n, 0, max(0, len(lg.visible())-1))
	lg.follow = lg.off == 0
}

func dkLogPlain(l containers.LogLine, ts bool) string {
	s := l.Name + " | "
	if ts && !l.Time.IsZero() {
		s = l.Time.Local().Format("15:04:05.000") + " " + s
	}
	return s + l.Text
}

func dkHash(s string) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(s))
	return int(h.Sum32() & 0x7fffffff)
}

func (a *App) dkLogStyle(l containers.LogLine) lipgloss.Style {
	st := a.s
	switch l.Level {
	case containers.LvlError:
		return st.Danger
	case containers.LvlWarn:
		return st.Warn
	case containers.LvlDebug:
		return st.Muted
	}
	return st.Text
}

// dkHighlight: Treffer des Filters markieren.
func (a *App) dkHighlight(text string, re *regexp.Regexp, base lipgloss.Style) string {
	if re == nil {
		return base.Render(text)
	}
	locs := re.FindAllStringIndex(text, -1)
	if len(locs) == 0 {
		return base.Render(text)
	}
	var b strings.Builder
	at := 0
	for _, l := range locs {
		if l[0] < at || l[1] <= l[0] {
			continue
		}
		b.WriteString(base.Render(text[at:l[0]]))
		b.WriteString(a.s.Selected.Render(text[l[0]:l[1]]))
		at = l[1]
	}
	b.WriteString(base.Render(text[at:]))
	return b.String()
}

func (a *App) viewDkLogs() string {
	st := a.s
	d := &a.dk
	lg := d.logs
	w := max(40, a.w-2)
	h := max(8, a.h-4)
	var b strings.Builder
	head := st.Accent.Render(i18n.T("Logs · ")+lg.title) + st.Muted.Render(" · "+d.host)
	state := st.OK.Render(" · ● " + i18n.T("live"))
	switch {
	case lg.ended != "":
		state = st.Warn.Render(" · " + lg.ended)
	case !lg.follow:
		state = st.Warn.Render(" · " + i18n.T("angehalten (Ende = live)"))
	}
	b.WriteString(ansi.Truncate(head+state, w, "…") + "\n")
	switch {
	case lg.finding || lg.re != nil || lg.reErr != "":
		lg.in.SetWidth(max(10, w-14))
		line := st.Muted.Render(i18n.T("Filter: ")) + lg.in.View()
		if lg.reErr != "" {
			line += " " + st.Danger.Render(trunc(lg.reErr, 40))
		}
		b.WriteString(line + "\n")
	default:
		var names []string
		for _, c := range lg.targets {
			names = append(names, c.Name)
		}
		sort.Strings(names)
		var parts []string
		for _, n := range names {
			parts = append(parts, a.dkNameStyle(n).Render(n))
		}
		b.WriteString(ansi.Truncate(strings.Join(parts, st.Muted.Render(" · ")), w, "…") + "\n")
	}
	vis := lg.visible()
	room := max(3, h-2)
	if len(vis) == 0 {
		msg := i18n.T("Warte auf Logzeilen …")
		if lg.re != nil {
			msg = i18n.T("Keine Zeile passt zum Filter.")
		}
		b.WriteString("\n" + st.Muted.Render(msg))
		return b.String()
	}
	nameW := 4
	for _, c := range lg.targets {
		nameW = max(nameW, min(18, len([]rune(c.Name))))
	}
	prefixW := nameW + 3
	if lg.ts {
		prefixW += 13
	}
	textW := max(10, w-prefixW)
	// von unten nach oben füllen, bis room voll ist
	end := len(vis) - lg.off
	var out []string
	for i := end - 1; i >= 0 && len(out) < room; i-- {
		l := vis[i]
		pre := ""
		if lg.ts {
			t := "            "
			if !l.Time.IsZero() {
				t = l.Time.Local().Format("15:04:05.000")
			}
			pre = st.Muted.Render(t) + " "
		}
		bar := st.Muted.Render(" │ ")
		if l.Stderr {
			bar = " " + st.Danger.Render("┃") + " "
		}
		pre += a.dkNameStyle(l.Name).Render(padRight(trunc(l.Name, nameW), nameW)) + bar
		base := a.dkLogStyle(l)
		var chunks []string
		if lg.wrap {
			chunks = wrapRunes(l.Text, textW)
		} else {
			chunks = []string{trunc(l.Text, textW)}
		}
		var block []string
		for j, ch := range chunks {
			p := pre
			if j > 0 {
				p = strings.Repeat(" ", prefixW)
			}
			block = append(block, p+a.dkHighlight(ch, lg.re, base))
		}
		for j := len(block) - 1; j >= 0 && len(out) < room; j-- {
			out = append(out, block[j])
		}
	}
	for i := len(out) - 1; i >= 0; i-- {
		b.WriteString(out[i] + "\n")
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func (a *App) dkNameStyle(name string) lipgloss.Style {
	lg := a.dk.logs
	i, ok := 0, false
	if lg != nil {
		i, ok = lg.colors[name]
	}
	if !ok {
		i = dkHash(name) % len(dkLogColors)
	}
	return lipgloss.NewStyle().Foreground(accentColor(a.s.T, dkLogColors[i]))
}

// wrapRunes: Text in Stücke zu höchstens w Zeichen.
func wrapRunes(s string, w int) []string {
	r := []rune(s)
	if w <= 0 || len(r) <= w {
		return []string{s}
	}
	var out []string
	for len(r) > w {
		out = append(out, string(r[:w]))
		r = r[w:]
	}
	if len(r) > 0 {
		out = append(out, string(r))
	}
	return out
}
