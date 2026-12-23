package ui

// Übersicht „Wartet / Läuft / Zuletzt“ (Alt+B, Idee aus opencode-manager)
//
// Ein Fenster über alle Tabs: was wartet auf dich (Freigabe, Rückfrage,
// Eingabe, KI-Coding-Agent), was läuft gerade (Agent, Ziel, lange Befehle,
// Zeitpläne, KI-Coding-Agenten) und was ist zuletzt fertig geworden (lange
// Befehle, Ziele, Zeitplan-Läufe der letzten 24 Stunden). ⏎ springt hin.

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/codeagent"
	"github.com/db9979/sshtermy/internal/i18n"
)

const (
	recentMax   = 40             // so viele Einträge merkt sich „Zuletzt“
	recentShown = 24 * time.Hour // so weit zurück zeigt die Übersicht
)

// recentItem: etwas, das fertig geworden ist (nur im Speicher).
type recentItem struct {
	at   time.Time
	sid  int
	text string
	fail bool
}

// noteRecent: für „Zuletzt“ merken.
func (a *App) noteRecent(s *session, text string, fail bool) {
	it := recentItem{at: time.Now(), text: text, fail: fail}
	if s != nil {
		it.sid = s.id
		it.text = s.tabName() + ": " + text
	}
	a.recent = append(a.recent, it)
	if len(a.recent) > recentMax {
		a.recent = a.recent[len(a.recent)-recentMax:]
	}
}

type ovItem struct {
	pick pickItem
	at   time.Time
}

// overviewItems: die drei Abschnitte, jeweils mit Überschrift.
func (a *App) overviewItems() []pickItem {
	var wait, run, done []ovItem
	now := time.Now()
	for _, s := range a.sessions {
		sv := "s:" + strconv.Itoa(s.id)
		g := &s.goal
		key, why := a.goalAttention(s)
		switch {
		case key != "" && g.done && !g.active:
			done = append(done, ovItem{pickItem{value: sv, label: "✓ " + s.tabName(), detail: trunc(g.goal, 50), hint: i18n.T("Ziel erreicht")}, now})
		case key != "":
			wait = append(wait, ovItem{pickItem{value: sv, label: "▲ " + s.tabName(), detail: trunc(g.goal, 50), hint: why}, now})
		case g.active:
			mode := i18n.T("Ziel")
			if g.auto {
				mode = "Agent"
			}
			run = append(run, ovItem{pickItem{value: sv, label: "◆ " + s.tabName(), detail: mode + ": " + trunc(g.goal, 50),
				hint: fmt.Sprintf(i18n.T("Schritt %d"), len(g.steps))}, now})
		}
		if w := s.agentW; w.name != "" {
			switch w.state {
			case codeagent.Blocked:
				wait = append(wait, ovItem{pickItem{value: sv, label: "◆ " + s.tabName(), detail: w.name, hint: i18n.T("wartet auf Freigabe")}, w.since})
			case codeagent.Working:
				run = append(run, ovItem{pickItem{value: sv, label: "◆ " + s.tabName(), detail: w.name, hint: i18n.T("arbeitet seit ") + fmtDur(now.Sub(w.since))}, w.since})
			}
		} else if s.wait.kind != "" {
			wait = append(wait, ovItem{pickItem{value: sv, label: "? " + s.tabName(), hint: waitLabel(s.wait.kind)}, now})
		}
		if r := s.run; r != nil && !r.agent && now.Sub(r.at) >= notifyAfter && s.wait.kind == "" && s.agentW.name == "" {
			run = append(run, ovItem{pickItem{value: sv, label: "▶ " + s.tabName(), detail: trunc(r.cmd, 50), hint: i18n.T("läuft seit ") + fmtDur(now.Sub(r.at))}, r.at})
		}
	}
	for id := range a.schedRun {
		if sc, ok := a.scheduleByID(id); ok {
			run = append(run, ovItem{pickItem{value: "z:" + id, label: "◷ " + sc.Name, detail: a.schedTargetText(sc), hint: i18n.T("Zeitplan läuft")}, now})
		}
	}
	for _, r := range a.recent {
		if now.Sub(r.at) > recentShown {
			continue
		}
		mark := "✓ "
		if r.fail {
			mark = "× "
		}
		v := "s:" + strconv.Itoa(r.sid)
		if r.sid == 0 {
			v = ""
		}
		done = append(done, ovItem{pickItem{value: v, label: mark + trunc(r.text, 60), hint: ago(r.at)}, r.at})
	}
	for _, r := range a.st.SchedRuns("") {
		if now.Sub(r.At) > recentShown {
			continue
		}
		mark := "✓ "
		if r.Fail > 0 {
			mark = "× "
		}
		name := r.Name
		if sc, ok := a.scheduleByID(r.SchedID); ok {
			name = sc.Name
		}
		done = append(done, ovItem{pickItem{value: "r:" + r.ID, label: mark + "◷ " + name,
			detail: fmt.Sprintf(i18n.T("%d ok, %d Fehler"), r.OK, r.Fail), hint: ago(r.At)}, r.At})
	}
	sort.SliceStable(done, func(i, j int) bool { return done[i].at.After(done[j].at) })
	var out []pickItem
	section := func(title string, xs []ovItem, empty string) {
		out = append(out, pickItem{value: "\x00" + title, label: title, disabled: "-"})
		if len(xs) == 0 {
			out = append(out, pickItem{value: "\x00e" + title, label: "  " + empty, disabled: "-", indent: 1})
		}
		for _, x := range xs {
			x.pick.indent = 1
			out = append(out, x.pick)
		}
	}
	section(i18n.T("WARTET AUF DICH"), wait, i18n.T("nichts"))
	section(i18n.T("LÄUFT"), run, i18n.T("nichts"))
	section(i18n.T("ZULETZT (24 h)"), done, i18n.T("noch nichts"))
	return out
}

// openOverview (Alt+B): Übersicht über alle Tabs.
func (a *App) openOverview() tea.Cmd {
	p := newPicker(i18n.T("Übersicht: wartet · läuft · zuletzt"), i18n.T("Tab, Befehl oder Zeitplan"), a.overviewItems(), "\x00", func(it pickItem) tea.Cmd {
		return a.overviewJump(it.value)
	})
	p.help = i18n.T("Alles, was auf dich wartet, gerade läuft oder fertig wurde, über alle Tabs. ⏎ springt hin.")
	p.reload = a.overviewItems
	p.keys = [][2]string{{"⏎", i18n.T("hinspringen")}, {a.keys.label(actNextNotice), i18n.T("nächster wartender Tab")}, {"Esc", i18n.T("zurück")}}
	for i, it := range p.visible() {
		if it.disabled == "" {
			p.sel = i
			break
		}
	}
	return a.openPicker(p)
}

func (a *App) overviewJump(v string) tea.Cmd {
	kind, id, _ := strings.Cut(v, ":")
	switch kind {
	case "s":
		n, _ := strconv.Atoi(id)
		if s := a.byID(n); s != nil {
			a.focusSession(a.indexOf(s))
			a.scr = scrTerminal
			if s.goal.active || s.goal.done {
				withPanel(s, panelGoal)
				a.resize(s)
			}
		} else {
			a.flash(i18n.T("Tab ist schon geschlossen"))
		}
	case "z":
		return a.openSchedules()
	case "r":
		return a.showSchedRun(id)
	}
	return nil
}
