package ui

// Freigabe vom Handy (Stufe 2 der Handy-Meldungen, Idee aus opencode-manager)
//
// Wartet ein Agent oder der Ziel-Modus auf deine Freigabe, während du nicht
// am Rechner bist, bekommt die ntfy-Meldung zwei Knöpfe: „Einmal erlauben“
// und „Ablehnen“. Der Knopf schickt „<Marke> ok“ bzw. „<Marke> nein“ an das
// Antwort-Thema (…/thema-antwort); sshTermy fragt es ab, solange eine
// Freigabe offen ist. Die Marke gilt nur für genau diesen Schritt: ist er am
// Rechner schon erledigt oder kam ein anderer, bewirkt die Antwort nichts.
//
// Nie vom Handy: Gefahrenbefehle (auch eine Zeile im Skript), Befehle, die
// Geheimnisse lesen, Rückfragen der KI und der Start eines Plans. Bei
// gesperrtem sshTermy steht kein Befehl in der Meldung, also auch keine Knöpfe.

import (
	"context"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/agent"
	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/push"
	"github.com/db9979/sshtermy/internal/safety"
	"github.com/db9979/sshtermy/internal/sessionlog"
)

const (
	phoneAskTTL  = 30 * time.Minute // so lange gilt ein Knopf
	phonePollGap = 4 * time.Second  // so oft fragt sshTermy das Antwort-Thema ab
)

// phoneAsk: eine offene Freigabe auf dem Handy.
type phoneAsk struct {
	mark string
	sid  int
	seq  int
	step *agent.Step
	cmd  string
	at   time.Time
}

type phonePollMsg struct {
	replies []push.Reply
	last    string
	err     error
}

// phonePollFn: in Tests austauschbar.
var phonePollFn = push.Poll

// phoneApproveOn: Knöpfe eingeschaltet und möglich (ntfy)?
func (a *App) phoneApproveOn() bool {
	p := a.st.Settings().Push
	return a.pushOn() && p.Approve && p.Kind == push.Ntfy
}

// phoneApprovable: darf der wartende Schritt vom Handy freigegeben werden?
func (a *App) phoneApprovable(s *session) bool {
	g := &s.goal
	if !a.phoneApproveOn() || a.lock != nil || !g.active || g.cur == nil || g.cur.Question != "" {
		return false
	}
	if g.busy || g.waiting || g.writing || g.backingUp || g.undoing || g.editing || g.planning || g.planReview() || g.manualPending {
		return false
	}
	if len(g.cur.Danger) > 0 || (g.cur.File == nil && safety.Sensitive(g.cur.Command) != "") {
		return false
	}
	if g.auto {
		return g.paused && g.planOK
	}
	return true
}

// phoneActions: Knöpfe für den wartenden Schritt (merkt sich die Marke).
func (a *App) phoneActions(s *session) []push.Action {
	g := &s.goal
	now := time.Now()
	for _, x := range a.phoneAsks {
		if x.sid == s.id && x.step == g.cur && x.seq == g.seq {
			return phoneButtons(x.mark) // derselbe Schritt: dieselbe Marke
		}
	}
	mark := push.NewMark()
	if len(a.phoneAsks) == 0 && a.phoneSince == "" {
		a.phoneSince = strconv.FormatInt(now.Add(-5*time.Second).Unix(), 10)
	}
	a.phoneAsks = append(a.phoneAsks, phoneAsk{mark: mark, sid: s.id, seq: g.seq, step: g.cur, cmd: g.cur.CommandOrFile(), at: now})
	return phoneButtons(mark)
}

func phoneButtons(mark string) []push.Action {
	return []push.Action{
		{Label: i18n.T("Einmal erlauben"), Body: mark + " ok"},
		{Label: i18n.T("Ablehnen"), Body: mark + " nein"},
	}
}

// phoneBody: Text der Meldung mit dem Befehl, damit man weiß, was man freigibt.
func phoneBody(s *session, why string) string {
	g := &s.goal
	what := g.cur.CommandOrFile()
	if g.cur.File != nil {
		what = i18n.T("Datei ") + g.cur.File.Name
	}
	return why + "\n$ " + trunc(what, 240)
}

// phoneTick (jede Sekunde): abgelaufene Freigaben weg, Antwort-Thema abfragen.
func (a *App) phoneTick(now time.Time) tea.Cmd {
	keep := a.phoneAsks[:0]
	for _, x := range a.phoneAsks {
		s := a.byID(x.sid)
		if now.Sub(x.at) > phoneAskTTL || s == nil || s.goal.cur != x.step || s.goal.seq != x.seq {
			continue // abgelaufen oder am Rechner schon entschieden
		}
		keep = append(keep, x)
	}
	a.phoneAsks = keep
	if len(a.phoneAsks) == 0 {
		a.phoneSince = ""
		return nil
	}
	if a.phonePolling || now.Sub(a.phonePollAt) < phonePollGap {
		return nil
	}
	a.phonePolling, a.phonePollAt = true, now
	cfg, since := a.pushCfg(), a.phoneSince
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		rs, last, err := phonePollFn(ctx, cfg, since)
		return phonePollMsg{replies: rs, last: last, err: err}
	}
}

// phoneReplies: Antworten vom Handy auswerten.
func (a *App) phoneReplies(m phonePollMsg) tea.Cmd {
	a.phonePolling = false
	if m.err != nil {
		a.pushErr(m.err)
		return nil
	}
	if m.last != "" && len(a.phoneAsks) > 0 {
		a.phoneSince = m.last
	}
	var cmds []tea.Cmd
	for _, r := range m.replies {
		f := strings.Fields(r.Text)
		if len(f) != 2 {
			continue
		}
		for i, x := range a.phoneAsks {
			if x.mark != f[0] {
				continue
			}
			a.phoneAsks = append(a.phoneAsks[:i:i], a.phoneAsks[i+1:]...)
			cmds = append(cmds, a.phoneDecide(x, f[1] == "ok"))
			break
		}
	}
	return tea.Batch(cmds...)
}

// phoneDecide: Antwort für genau den Schritt, zu dem der Knopf gehörte.
func (a *App) phoneDecide(x phoneAsk, ok bool) tea.Cmd {
	s := a.byID(x.sid)
	if s == nil || s.goal.cur != x.step || s.goal.seq != x.seq || !a.phoneStillOK(s) {
		a.pushToast(toastWarn, i18n.T("Antwort vom Handy kam zu spät, der Schritt ist schon entschieden: ")+trunc(x.cmd, 60))
		return nil
	}
	g := &s.goal
	if !ok {
		a.pushToast(toastInfo, "▣ "+s.tabName()+": "+i18n.T("vom Handy abgelehnt: ")+trunc(x.cmd, 60))
		g.steps = append(g.steps, agent.DoneStep{Command: g.cur.CommandOrFile(), Skipped: true})
		g.cur, g.armed = nil, false
		g.answers = append(g.answers, i18n.T("Anweisung: ")+i18n.T("Den letzten Vorschlag hat der Mensch abgelehnt. Schlag etwas anderes vor."))
		if g.auto {
			g.paused, g.pauseWhy, g.planOK = false, "", true
			return a.agentNext(s)
		}
		return a.requestStep(s)
	}
	a.pushToast(toastInfo, "▣ "+s.tabName()+": "+i18n.T("vom Handy freigegeben: ")+trunc(x.cmd, 60))
	a.logPhone(s, x.cmd)
	if g.auto {
		return a.agentResume(s)
	}
	if g.cur.File != nil {
		return a.writeAgentFile(s)
	}
	return a.execProposal(s, g.cur.Command, false)
}

// phoneStillOK: gilt noch alles wie beim Senden? Wer die Knöpfe am Rechner
// abschaltet oder sshTermy sperrt, nimmt offene Antworten nicht mehr an.
func (a *App) phoneStillOK(s *session) bool { return a.phoneApprovable(s) }

// logPhone: im Sitzungsprotokoll festhalten, dass die Freigabe vom Handy kam.
func (a *App) logPhone(s *session, cmd string) {
	if s.log == nil {
		return
	}
	s.log.Add(sessionlog.Entry{At: time.Now(), Command: i18n.T("# Freigabe vom Handy: ") + cmd, Agent: true})
	a.saveLog(s)
}

// togglePhoneApprove: Knöpfe in der ntfy-Meldung an/aus.
func (a *App) togglePhoneApprove() tea.Cmd {
	p := a.st.Settings().Push
	if p.Kind != push.Ntfy {
		a.flash(i18n.T("Freigabe vom Handy geht nur mit ntfy"))
		return nil
	}
	on := !p.Approve
	_ = a.st.UpdateSettings(func(s *domain.Settings) { s.Push.Approve = on })
	if on {
		a.flashOK(i18n.T("Freigabe vom Handy an: Agent und Ziel-Modus schicken Knöpfe mit (Gefahrenbefehle nie)"))
	} else {
		a.flash(i18n.T("Freigabe vom Handy aus"))
	}
	return nil
}
