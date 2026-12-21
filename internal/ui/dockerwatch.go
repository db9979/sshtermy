package ui

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/containers"
	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/safe"
	"github.com/db9979/sshtermy/internal/sshx"
)

// Container-Meldungen: auf jedem verbundenen Linux-Server mit Docker oder
// Podman läuft unsichtbar „docker events“ (nur lesend). Stürzt ein
// Container mehrmals kurz hintereinander ab, wird er „unhealthy“ oder wegen
// Speichermangel beendet, kommt eine Meldung (wie die Logwache, auch auf
// den Desktop und ans Handy, wenn man weg ist). Die Ereignisse stehen
// außerdem in der Zeitleiste der Container-Zentrale (E). Abschaltbar in den
// Einstellungen unter Protokolle & Logs.

const dkEventMax = 500

type dkWatch struct {
	cancel context.CancelFunc
	client *sshx.Client
	none   bool // kein docker/podman oder keine Rechte: nicht wieder versuchen
	ended  time.Time
	det    containers.Detector
	events []containers.Event
}

type dkWatchState struct {
	streams map[int]*dkWatch
}

type dkEventMsg struct {
	sid    int
	client *sshx.Client
	ev     containers.Event
}

type dkWatchEndMsg struct {
	sid    int
	client *sshx.Client
	none   bool
}

// dkWatchStart: in Tests austauschbar.
var dkWatchStart = func(a *App, s *session) *dkWatch { return a.startDockerWatch(s) }

func (a *App) ctrWatchOn() bool { return a.st == nil || !a.st.Settings().NoContainerWatch }

func (a *App) toggleCtrWatch() tea.Cmd {
	on := !a.ctrWatchOn()
	if err := a.st.UpdateSettings(func(s *domain.Settings) { s.NoContainerWatch = !on }); err != nil {
		a.flashErr(humanErr(err))
		return nil
	}
	if on {
		a.flash(i18n.T("Container-Meldungen an"))
	} else {
		a.flash(i18n.T("Container-Meldungen aus"))
	}
	a.dockerWatchTick()
	return nil
}

// dockerWatchTick: Ströme starten und beenden (aus dem Sekundentakt).
func (a *App) dockerWatchTick() {
	w := &a.dwatch
	if w.streams == nil {
		w.streams = map[int]*dkWatch{}
	}
	on := a.ctrWatchOn()
	alive := map[int]bool{}
	for _, s := range a.sessions {
		alive[s.id] = true
		st := w.streams[s.id]
		want := on && s.state == stConnected && a.hostServerOK(s) && !s.isWinRM()
		switch {
		case !want && st != nil:
			if st.cancel != nil {
				st.cancel()
			}
			delete(w.streams, s.id)
		case want && st != nil && st.client != s.client:
			if st.cancel != nil {
				st.cancel()
			}
			w.streams[s.id] = dkWatchStart(a, s)
		case want && st != nil && st.none:
			// nichts zu beobachten
		case want && st != nil && !st.ended.IsZero() && time.Since(st.ended) > watchRetry:
			nw := dkWatchStart(a, s)
			nw.events, nw.det = st.events, st.det
			w.streams[s.id] = nw
		case want && st == nil:
			w.streams[s.id] = dkWatchStart(a, s)
		}
	}
	for id, st := range w.streams {
		if !alive[id] {
			if st.cancel != nil {
				st.cancel()
			}
			delete(w.streams, id)
		}
	}
}

func (a *App) startDockerWatch(s *session) *dkWatch {
	ctx, cancel := context.WithCancel(context.Background())
	wt := &dkWatch{cancel: cancel, client: s.client}
	ev, sid, cl := a.events, s.id, s.client
	send := func(m tea.Msg) {
		select {
		case ev <- m:
		case <-ctx.Done():
		}
	}
	safe.Go("ui/dockerwatch.go", func() {
		none := false
		err := cl.StreamScript(ctx, containers.EventsScript("", ""), func(l string) {
			if strings.TrimSpace(l) == "@none" {
				none = true
				return
			}
			if e, ok := containers.ParseEvent(l); ok {
				send(dkEventMsg{sid: sid, client: cl, ev: e})
			}
		})
		_ = err
		if ctx.Err() == nil {
			send(dkWatchEndMsg{sid: sid, client: cl, none: none})
		}
	})
	return wt
}

func (a *App) dkWatchMsg(msg tea.Msg) (tea.Cmd, bool) {
	switch m := msg.(type) {
	case dkEventMsg:
		wt := a.dwatch.streams[m.sid]
		if wt == nil || wt.client != m.client {
			return nil, true
		}
		wt.events = append(wt.events, m.ev)
		if len(wt.events) > dkEventMax {
			wt.events = append([]containers.Event(nil), wt.events[len(wt.events)-dkEventMax:]...)
		}
		if al := wt.det.Feed(m.ev); al.Kind != containers.AlertNone {
			a.announceDocker(m.sid, al)
		}
		if a.scr == scrDocker && a.dk.sid == m.sid && a.dk.ev != nil {
			a.dk.ev.addLive(m.ev)
		}
		return nil, true
	case dkWatchEndMsg:
		wt := a.dwatch.streams[m.sid]
		if wt == nil || wt.client != m.client {
			return nil, true
		}
		wt.cancel, wt.none, wt.ended = nil, m.none, time.Now()
		return nil, true
	}
	return nil, false
}

func dkAlertText(al containers.Alert) string {
	switch al.Kind {
	case containers.AlertCrashLoop:
		return fmt.Sprintf(i18n.T("%s stürzt immer wieder ab (%d× in 10 min, Exit %d)"), al.Name, al.Count, al.Exit)
	case containers.AlertUnhealthy:
		return fmt.Sprintf(i18n.T("%s ist unhealthy (Healthcheck schlägt fehl)"), al.Name)
	case containers.AlertOOM:
		return fmt.Sprintf(i18n.T("%s wurde wegen Speichermangel beendet (OOM)"), al.Name)
	}
	return ""
}

func (a *App) announceDocker(sid int, al containers.Alert) {
	s := a.byID(sid)
	host := ""
	if s != nil {
		host = s.tabName()
	}
	text := dkAlertText(al)
	a.pushToast(toastErr, fmt.Sprintf(i18n.T("▲ Container auf %s: %s"), host, text))
	if s != nil && !a.sessionVisible(s) {
		s.notice = noticeLog
	}
	if a.notifyAway() {
		if s != nil {
			a.sendDesktopFor(s, "sshTermy · "+host, text)
		} else {
			a.sendDesktop("sshTermy", text)
		}
	}
}

// Zeitleiste (E in der Container-Zentrale)

type dkEventsView struct {
	busy   bool
	err    string
	list   []containers.Event // älteste zuerst
	top    int
	seq    int
	filter string
}

type dkEventsMsg struct {
	seq  int
	list []containers.Event
	err  error
}

func (v *dkEventsView) addLive(e containers.Event) {
	v.list = append(v.list, e)
	if len(v.list) > dkEventMax {
		v.list = v.list[len(v.list)-dkEventMax:]
	}
}

func (a *App) dkOpenEvents(s *session) tea.Cmd {
	d := &a.dk
	seq, cl, stream := d.seq, s.client, dkStream
	d.ev = &dkEventsView{busy: true, seq: seq}
	d.mode = dmEvents
	until := time.Now().UTC().Format(time.RFC3339)
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		var list []containers.Event
		none := false
		err := stream(cl, ctx, containers.EventsScript("24h", until), func(l string) {
			if strings.TrimSpace(l) == "@none" {
				none = true
			}
			if e, ok := containers.ParseEvent(l); ok {
				list = append(list, e)
			}
		})
		if none {
			return dkEventsMsg{seq: seq, err: fmt.Errorf("%s", i18n.T("Kein docker oder podman lesbar"))}
		}
		if err != nil && len(list) == 0 && ctx.Err() == nil {
			return dkEventsMsg{seq: seq, err: err}
		}
		return dkEventsMsg{seq: seq, list: list}
	}
}

func (a *App) dkEventsMsg(m dkEventsMsg) tea.Cmd {
	v := a.dk.ev
	if v == nil || m.seq != v.seq {
		return nil
	}
	v.busy = false
	if m.err != nil {
		v.err = m.err.Error()
	}
	// Abruf + was die Wache schon gesammelt hat + was seitdem kam, ohne Doppelte
	all := append([]containers.Event{}, m.list...)
	if wt := a.dwatch.streams[a.dk.sid]; wt != nil {
		all = append(all, wt.events...)
	}
	all = append(all, v.list...)
	seen := map[string]bool{}
	v.list = v.list[:0:0]
	for _, e := range all {
		k := fmt.Sprintf("%d|%s|%s|%s", e.Time.Unix(), e.Name, e.Action, e.Health)
		if !seen[k] {
			seen[k] = true
			v.list = append(v.list, e)
		}
	}
	sort.SliceStable(v.list, func(i, j int) bool { return v.list[i].Time.Before(v.list[j].Time) })
	if len(v.list) > dkEventMax {
		v.list = v.list[len(v.list)-dkEventMax:]
	}
	return nil
}

func (a *App) dkEventsKeys() [][2]string {
	return [][2]string{{"↑↓", i18n.T("blättern")}, {"f", i18n.T("nur Probleme")}, {"Esc", i18n.T("zurück")}}
}

func dkProblem(e containers.Event) bool {
	return e.Action == "oom" || (e.Action == "die" && e.Exit != 0) || (e.Action == "health" && e.Health == "unhealthy")
}

func (v *dkEventsView) visible() []containers.Event {
	var out []containers.Event
	for i := len(v.list) - 1; i >= 0; i-- { // neueste oben
		e := v.list[i]
		if v.filter == "problems" && !dkProblem(e) {
			continue
		}
		out = append(out, e)
	}
	return out
}

func (a *App) dkEventLine(e containers.Event, w int) string {
	st := a.s
	act := e.Action
	style := st.Muted
	switch e.Action {
	case "start", "unpause":
		style = st.OK
	case "stop", "kill", "pause":
		style = st.Warn
	case "oom":
		style = st.Danger
	case "die":
		act = fmt.Sprintf("die (Exit %d)", e.Exit)
		if e.Exit != 0 {
			style = st.Danger
		}
	case "health":
		act = "health: " + e.Health
		switch e.Health {
		case "unhealthy":
			style = st.Danger
		case "healthy":
			style = st.OK
		}
	}
	name := e.Name
	if e.Project != "" && !strings.HasPrefix(name, e.Project) {
		name = e.Project + "/" + name
	}
	line := st.Muted.Render(e.Time.Local().Format("02.01. 15:04:05")) + "  " + style.Render(padRight(act, 22)) + " " + st.Text.Render(name)
	if e.Image != "" {
		line += st.Muted.Render("  " + e.Image)
	}
	return ansi.Truncate(line, w, "…")
}

func (a *App) viewDkEvents() string {
	st := a.s
	d := &a.dk
	v := d.ev
	w := max(40, a.w-2)
	h := max(8, a.h-4)
	var b strings.Builder
	title := i18n.T("Ereignisse · ") + d.host
	if v.filter == "problems" {
		title += i18n.T(" · nur Probleme")
	}
	b.WriteString(st.Accent.Render(title) + "\n")
	sub := i18n.T("Letzte 24 Stunden und live: Start, Stopp, Absturz, Health, OOM.")
	if !a.ctrWatchOn() {
		sub += i18n.T(" Container-Meldungen sind aus (Einstellungen → Protokolle & Logs).")
	}
	b.WriteString(st.Muted.Render(trunc(sub, w)) + "\n")
	if v.busy {
		b.WriteString(st.AI.Render(spinGlyph(time.Now()) + " " + i18n.T("Lese Ereignisse …")))
		return b.String()
	}
	if v.err != "" {
		b.WriteString(st.Danger.Render(trunc("× "+v.err, w)) + "\n")
	}
	vis := v.visible()
	if len(vis) == 0 {
		b.WriteString("\n" + st.Muted.Render(i18n.T("Keine Ereignisse.")))
		return b.String()
	}
	room := max(3, h-3)
	v.top = clamp(v.top, 0, max(0, len(vis)-room))
	for _, e := range vis[v.top:min(len(vis), v.top+room)] {
		b.WriteString("\n" + a.dkEventLine(e, w))
	}
	return b.String()
}

func (a *App) updateDkEvents(msg tea.Msg) tea.Cmd {
	d := &a.dk
	v := d.ev
	if mw, ok := msg.(tea.MouseWheelMsg); ok {
		if mw.Button == tea.MouseWheelUp {
			v.top = max(0, v.top-3)
		} else if mw.Button == tea.MouseWheelDown {
			v.top += 3
		}
		return nil
	}
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	switch k.String() {
	case "esc", "q":
		d.ev, d.mode = nil, dmList
	case "up":
		v.top = max(0, v.top-1)
	case "down":
		v.top++
	case "pgup":
		v.top = max(0, v.top-(a.h-8))
	case "pgdown":
		v.top += a.h - 8
	case "home":
		v.top = 0
	case "f":
		if v.filter == "" {
			v.filter = "problems"
		} else {
			v.filter = ""
		}
		v.top = 0
	}
	return nil
}
