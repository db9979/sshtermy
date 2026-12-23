package ui

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/agent"
	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/runbook"
	"github.com/db9979/sshtermy/internal/sshx"
)

// maxGoalSteps: harte Obergrenze pro Ziel (Ziel- und Agent-Modus). So hoch,
// dass man sie beim normalen Arbeiten nicht erreicht; an die KI gehen ohnehin
// nur die letzten Schritte (agent.histLines).
const maxGoalSteps = 500

// ---------------------------------------------------------------- Zustände

// goalState: Ziel-Modus. Das Modell schlägt immer genau EINEN Befehl vor;
// ausgeführt wird erst nach Bestätigung (⏎), rote Befehle nach zweitem ⏎.
type goalState struct {
	input, edit, answer aiInput
	inited              bool
	goal                string
	active, done        bool
	doneReason, err     string
	steps               []agent.DoneStep
	plan                []string
	cur                 *agent.Step
	armed, editing      bool
	origCmd             string      // KI-Vorschlag vor dem Bearbeiten (e)
	origStep            *agent.Step // zu welchem Vorschlag origCmd gehört
	waiting             bool        // Befehl läuft, wir warten auf den Prompt
	waitSince           time.Time
	stepAt              []time.Time // wann jeder Schritt fertig war (timeline.go)
	manualPending       bool        // "i": eingefügt, wartet auf Enter des Nutzers
	busy                bool
	seq                 int
	cancelFn            context.CancelFunc
	answers             []string
	times               []time.Time
	recipe              []string // Vorlage aus einem Runbook
	runbookID           string
	rbSel               int // gewähltes Runbook in der Liste (-1 = keins)
	optSel              int // gewählter Antwortvorschlag zur Rückfrage (-1 = keiner)

	// Agent-Modus (agentmode.go)
	auto, paused     bool
	level            int
	pauseWhy         string
	started          time.Time
	deadline         time.Time
	maxSteps, fails  int
	needStep         bool // Schritt fertig, wartet wegen Pause auf den nächsten
	planOK           bool // erster Plan bestätigt
	writing, cleaned bool
	rateUntil        time.Time // Ratenlimit: nächster Schritt erst dann
	runID            string
	files            []agent.FileAction

	// Plan-Modus (planmode.go)
	planFirst, planning bool            // „Erst planen“ gewählt / erkundet gerade
	approved            bool            // Lauf führt einen freigegebenen Plan aus
	fp, fpPrev          *agent.FullPlan // Plan zur Freigabe / beim Überarbeiten
	planSel, explored   int
	planOff             []bool
	recipeFiles         []agent.FileAction

	// Bedienung im Einsatz (goalux.go)
	prior     []agent.DoneStep // Schritte früherer Ziele (Folgeziel, f)
	priorGoal string           // das Ziel davor (Anzeige)
	inputWait agent.InputKind  // laufender Befehl wartet auf eine Eingabe
	inputLine string
	lost      bool // Verbindung war weg: wartet auf ⏎ zum Fortsetzen
	manualNew bool // du hast nach dem Vorschlag selbst etwas ausgeführt
	backups   []fileBackup
	task      *goalTask    // Ziel kam aus einer Aufgabe (tasks.go)
	verify    *verifyState // Gegenprüfung nach dem Ziel (goalverify.go)
	backingUp bool
	undoing   bool // stellt gerade die Sicherungen wieder her
	undoBack  bool // nach Abbruch zurück zu „Ziel erreicht“
	attnKey   string
	attnDesk  time.Time
	doneSeen  bool
	recorded  bool
	goalAt    time.Time
}

func (g *goalState) cancel() {
	if g.cancelFn != nil {
		g.cancelFn()
		g.cancelFn = nil
	}
}

func (g *goalState) startWait() { g.waiting, g.waitSince = true, time.Now() }

type askState struct {
	input     aiInput
	inited    bool
	question  string
	answer    strings.Builder
	busy      bool
	seq       int
	cancelFn  context.CancelFunc
	err       string
	sel       int  // gewählte Befehlskarte (aicards.go)
	armed     int  // Karte, deren gefährlicher Befehl auf den zweiten Druck wartet (-1 = keine)
	collapsed bool // Erklärung eingeklappt
	shown     int  // so viele Zeichen der Antwort sind schon „getippt“ (motion2.go)

	history []agent.Turn // frühere Runden dieser Unterhaltung (Folgefragen)
	follow  bool         // die Eingabe ist eine Folgefrage (sonst neue Frage)
	stopped bool         // Antwort von dir abgebrochen (Esc/Strg+C)

	// Karten nach Fehlern (cardfix.go): geänderter Befehl je Karte und der
	// Zustand nach einem Fehlschlag. Gelten nur für diese Antwort.
	codes map[int]string
	fixes map[int]*cardFix
	// Prüfung vorab (cmdcheck.go): Einwände und Reparaturen je Karte.
	checks map[int]*cardCheck
}

func (q *askState) cancel() {
	if q.cancelFn != nil {
		q.cancelFn()
		q.cancelFn = nil
	}
}

// begin startet eine neue Anfrage im Frage-Panel: alte abbrechen, Antwort
// leeren, Zähler weiter (späte Brocken der alten Anfrage fallen weg).
func (q *askState) begin(question string) (context.Context, context.CancelFunc) {
	q.cancel()
	q.question = strings.TrimSpace(question)
	q.answer.Reset()
	q.shown = 0
	q.err, q.busy, q.stopped, q.follow = "", true, false, false
	q.sel, q.armed = 0, -1
	q.codes, q.fixes, q.checks = nil, nil, nil
	q.seq++
	q.input.Blur()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	q.cancelFn = cancel
	return ctx, cancel
}

// stop bricht die laufende Antwort ab. Was schon da ist, bleibt stehen.
func (q *askState) stop() {
	q.cancel()
	q.busy, q.stopped = false, true
	q.seq++ // Rest der Antwort ignorieren
	q.shown = utf8.RuneCountInString(q.answer.String())
}

// compose öffnet die Eingabe für eine neue Frage oder eine Folgefrage.
func (q *askState) compose(follow bool) tea.Cmd {
	q.follow = follow && q.question != "" && strings.TrimSpace(agent.VisibleAnswer(q.answer.String())) != ""
	q.input.SetValue("")
	return q.input.Focus()
}

// Nachrichten
type goalStepMsg struct {
	sid, seq int
	step     agent.Step
	err      error
}
type goalRetryMsg struct{ sid, seq int }
type askDeltaMsg struct {
	sid, seq int
	text     string
}
type askDoneMsg struct {
	sid, seq int
	err      error
}

func (a *App) panelOpened(s *session) tea.Cmd {
	switch s.panel {
	case panelGoal:
		if !s.goal.inited {
			s.goal.input = newAIInput(i18n.T("z. B. Installiere Docker und richte Nginx als Reverse Proxy ein"))
			s.goal.edit, s.goal.answer = newCommandInput(), newAIInput("")
			s.goal.inited, s.goal.rbSel = true, -1
			s.goal.level = lvlCareful // Standard seit 2026-11-10: nur Lesendes läuft allein
		}
		if !s.goal.active {
			return s.goal.input.Focus()
		}
	case panelHost:
		return a.hostOpened(s)
	case panelAsk:
		if !s.ask.inited {
			s.ask.input = newAIInput(i18n.T("Frage, z. B. Warum startet nginx nicht?"))
			s.ask.inited = true
		}
		return s.ask.input.Focus()
	}
	return nil
}

// sessionMsg verteilt asynchrone Ergebnisse an ihre Sitzung.
func (a *App) sessionMsg(msg tea.Msg) (tea.Cmd, bool) {
	switch m := msg.(type) {
	case histGhostTickMsg:
		if s := a.byID(m.sid); s != nil {
			a.fireHistGhost(s, m.seq)
		}
		return nil, true
	case ghostTickMsg:
		if s := a.byID(m.sid); s != nil {
			return a.fireGhost(s, m.seq), true
		}
		return nil, true
	case ghostMsg:
		if s := a.byID(m.sid); s != nil {
			if m.ok {
				s.ghostRemember(m.typed, m.rest, time.Now())
			}
			if m.seq == s.ghostSeq && (m.rest != "" || !s.ghostHist || a.visibleGhost(s) == "") {
				s.ghost, s.ghostFor, s.ghostHist = m.rest, m.typed, false
			}
		}
		return nil, true
	case followMsg:
		if s := a.byID(m.sid); s != nil && m.seq == s.chipSeq && !s.compChips {
			s.chips, s.chipArmed, s.chipReplace = m.chips, -1, false
			for i, c := range s.chips { // was der Admin hier korrigiert hat, gleich richtig
				if fix, ok := s.learnedFix(c.Command); ok {
					fresh := agent.ParseStepCommand(fix, a.safetyKind(s))
					s.chips[i].Command, s.chips[i].Danger, s.chips[i].Elevated = fix, fresh.Danger, fresh.Elevated
				}
			}
		}
		return nil, true
	case goalStepMsg:
		s := a.byID(m.sid)
		if s == nil || m.seq != s.goal.seq {
			return nil, true
		}
		g := &s.goal
		g.busy = false
		if m.err != nil {
			g.err = m.err.Error()
			if g.auto && !g.planning {
				a.agentPause(s, i18n.T("KI-Fehler, ⏎ versucht es erneut"))
			}
			return nil, true
		}
		g.err = ""
		if g.planning && m.step.Question == "" {
			return a.planStepMsg(s, m.step), true
		}
		switch {
		case m.step.Done:
			g.done, g.active, g.doneReason, g.cur = true, false, m.step.Reason, nil
			g.doneSeen = a.sessionVisible(s) && !a.blurred && s.panel == panelGoal
			a.recordGoal(s, "done")
			if g.auto {
				a.agentFinished(s)
				a.flash(i18n.T("Agent: Ziel erreicht"))
			}
			g.verify = nil
			if a.verifyOn() {
				return a.startVerify(s), true // Gegenprüfung (goalverify.go)
			}
		case m.step.Question != "":
			st := m.step
			g.cur, g.optSel = &st, -1
			g.answer.SetValue("")
			return g.answer.Focus(), true
		default:
			st := m.step
			if fix, ok := s.learnedFix(st.Command); ok && st.File == nil {
				fresh := agent.ParseStepCommand(fix, a.safetyKind(s))
				st.Command, st.Danger, st.Elevated = fix, fresh.Danger, fresh.Elevated
				st.Reason = strings.TrimSpace(st.Reason + i18n.T(" (so hast du es hier korrigiert)"))
			}
			g.cur, g.armed = &st, false
			if len(st.Plan) > 0 {
				g.plan = st.Plan
			}
			if g.auto {
				return a.agentAfterStep(s), true
			}
		}
		return nil, true
	case goalRetryMsg:
		if s := a.byID(m.sid); s != nil && m.seq == s.goal.seq && s.goal.agentRunning() && !s.goal.busy {
			return a.requestStep(s), true
		}
		return nil, true
	case agentFileMsg:
		return a.agentFileDone(m), true
	case goalBackupMsg:
		return a.goalBackupDone(m), true
	case verifyMsg:
		a.verifyDone(m)
		return nil, true
	case goalDiffMsg:
		a.goalDiffDone(m)
		return nil, true
	case goalUndoMsg:
		return a.goalUndoDone(m), true
	case agentCleanMsg:
		a.agentCleanDone(m)
		return nil, true
	case askDeltaMsg:
		if s := a.byID(m.sid); s != nil && m.seq == s.ask.seq {
			s.ask.answer.WriteString(m.text)
		}
		return nil, true
	case cardFixMsg:
		a.cardFixDone(m)
		return nil, true
	case askDoneMsg:
		if s := a.byID(m.sid); s != nil && m.seq == s.ask.seq {
			s.ask.busy = false
			if m.err != nil {
				s.ask.err = m.err.Error()
				return nil, true
			}
			return a.startCardChecks(s), true
		}
		return nil, true
	}
	return nil, false
}

// ---------------------------------------------------------------- Ziel-Modus

// answerQuestion gibt die Antwort auf die Rückfrage ans Modell und holt den
// nächsten Schritt.
func (a *App) answerQuestion(s *session, ans string) tea.Cmd {
	g := &s.goal
	ans = strings.TrimSpace(ans)
	if g.cur == nil || g.cur.Question == "" || ans == "" {
		return nil
	}
	g.answers = append(g.answers, g.cur.Question+" → "+ans)
	g.answer.SetValue("")
	g.answer.Blur()
	return a.requestStep(s)
}

func (a *App) requestStep(s *session) tea.Cmd {
	g := &s.goal
	cfg := a.st.LLM()
	limit := cfg.GoalStepsMin
	if limit <= 0 {
		limit = 6
	}
	now := time.Now()
	var recent []time.Time
	for _, t := range g.times {
		if now.Sub(t) < time.Minute {
			recent = append(recent, t)
		}
	}
	g.times = recent
	if g.auto || g.planning {
		limit *= 2 // der Agent macht viele kurze, lesende Schritte
	}
	if len(recent) >= limit && (g.auto || g.planning) && len(recent) > 0 {
		// Agent: kurz warten statt anhalten
		wait := time.Minute - now.Sub(recent[0]) + 100*time.Millisecond
		g.rateUntil = now.Add(wait)
		sid, seq := s.id, g.seq
		return tea.Tick(wait, func(time.Time) tea.Msg { return goalRetryMsg{sid, seq} })
	}
	if len(recent) >= limit {
		g.err = fmt.Sprintf(i18n.T("Ratenlimit: höchstens %d Schritte pro Minute. r = erneut versuchen"), limit)
		return nil
	}
	if len(g.steps) >= maxGoalSteps {
		g.err = fmt.Sprintf(i18n.T("Maximal %d Schritte pro Ziel. Ziel neu setzen (x)."), maxGoalSteps)
		return nil
	}
	ag, err := a.agentClientFor(s.conn)
	if err != nil {
		g.err = err.Error()
		return nil
	}
	g.times = append(g.times, now)
	g.rateUntil = time.Time{}
	g.cancel()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	g.cancelFn = cancel
	g.seq++
	g.busy, g.cur, g.err = true, nil, ""
	sid, seq := s.id, g.seq
	g.manualNew = false
	goal, hist, ans := g.goal, append(append([]agent.DoneStep(nil), g.prior...), g.steps...), append([]string(nil), g.answers...)
	recipe := g.recipe
	c := a.agentContext(s, true)
	if g.planning {
		info := agent.AutoInfo{}
		if a.agentFilesOK(s) {
			info.Dir = g.agentDir()
		}
		prev, must := g.fpPrev, g.explored >= agent.MaxExplore
		return func() tea.Msg {
			defer cancel()
			st, err := ag.PlanNext(ctx, goal, hist, ans, prev, must, info, c)
			return goalStepMsg{sid, seq, st, err}
		}
	}
	if g.auto {
		info := agent.AutoInfo{Files: g.recipeFiles, Approved: g.approved}
		if a.agentFilesOK(s) {
			info.Dir = g.agentDir()
		}
		return func() tea.Msg {
			defer cancel()
			st, err := ag.AutoStep(ctx, goal, recipe, hist, ans, info, c)
			return goalStepMsg{sid, seq, st, err}
		}
	}
	dir := ""
	if a.agentFilesOK(s) {
		dir = g.agentDir() // mehrzeilige Inhalte als Datei statt Heredoc
	}
	return func() tea.Msg {
		defer cancel()
		st, err := ag.NextStep(ctx, goal, recipe, hist, ans, dir, c)
		return goalStepMsg{sid, seq, st, err}
	}
}

// goalTick: läuft ein bestätigter Befehl, wird der nächste Schritt erst
// angefragt, wenn die Ausgabe ruht und wieder ein Prompt steht.
func (a *App) goalTick(s *session) tea.Cmd {
	g := &s.goal
	a.goalNotifyTick(s) // wartet das Ziel auf dich? (goalux.go)
	if !g.active || !g.waiting || s.term == nil {
		return nil
	}
	quiet := time.Since(s.lastOutput) > 1500*time.Millisecond && time.Since(g.waitSince) > time.Second
	a.inputWaitTick(s, quiet) // [Y/n], Pager, „Press any key“ (goalux.go)
	if quiet && s.run != nil && (s.run.contWhy != "" || (s.run.sent && a.atContinuation(s))) {
		return nil // hängt am „>“: commandTick bricht ab, dann geht es mit dem Fehler weiter (contprompt.go)
	}
	if quiet && s.term.AtIdlePrompt() {
		g.waiting = false
		g.inputWait = ""
		if g.undoing {
			a.undoFinished(s)
			return nil
		}
		if g.planning {
			return a.requestStep(s)
		}
		if g.auto {
			return a.agentStepFinished(s)
		}
		return a.requestStep(s)
	}
	if g.auto {
		a.agentTick(s)
	}
	return nil
}

func (a *App) runProposal(s *session, cmd string, insertOnly bool) {
	g := &s.goal
	orig := cmd // was die KI vorgeschlagen hat
	if g.cur != nil && g.origStep == g.cur && g.origCmd != "" {
		orig = g.origCmd
	}
	g.origCmd, g.origStep = "", nil
	g.steps = append(g.steps, agent.DoneStep{Command: cmd})
	s.history = append(s.history, cmd)
	g.cur, g.armed, g.editing = nil, false, false
	if insertOnly {
		s.term.SendText(cmd) // Dry-Run: steht in der Zeile, Nutzer drückt selbst Enter
		s.noteAI(orig, true)
		g.manualPending = true
		s.panelFocus = false
		return
	}
	a.beginCommand(s, cmd)
	if orig != cmd && s.run != nil && similarCmd(orig, cmd) {
		s.run.learnFrom = orig // im Ziel-Modus bearbeitet (e)
	}
	if g.auto && s.run != nil {
		s.run.agent = true
	}
	a.sendLine(s, cmd)
	s.noteAI(cmd, false)
	a.profileCommand(s, cmd)
	g.startWait()
}

// ---------------------------------------------------------------- Tasten im Panel

func (a *App) panelMsg(s *session, msg tea.Msg) tea.Cmd {
	k, isKey := msg.(tea.KeyPressMsg)
	if isKey {
		s.psel = nil // Tippen hebt die Markierung auf
	}
	if isKey && k.String() == "esc" && s.panel == panelGoal && s.goal.agentRunning() {
		a.agentPause(s, i18n.T("von dir angehalten (Esc)"))
		return nil
	}
	if isKey && s.panel == panelAsk {
		q := &s.ask
		switch {
		case (k.String() == "esc" || k.String() == "ctrl+c") && q.busy:
			q.stop()
			return nil
		case k.String() == "esc" && q.input.Focused() && q.question != "":
			q.input.Blur() // zurück zur Antwort
			q.follow = false
			return nil
		}
	}
	if isKey && (k.String() == "pgup" || k.String() == "pgdown") && s.panelPage(k.String() == "pgdown") {
		return nil
	}
	if isKey && k.String() == "esc" {
		s.panelFocus = false
		if s.panel == panelTunnels || s.panel == panelHost || (s.panel == panelAsk && !s.ask.busy && s.ask.answer.Len() == 0) {
			s.panel = panelNone
			a.resize(s)
		}
		return nil
	}
	switch s.panel {
	case panelGoal:
		return a.goalKey(s, msg)
	case panelAsk:
		return a.askKey(s, msg)
	case panelTunnels:
		if isKey {
			return a.tunnelKey(s, k)
		}
	case panelHost:
		if isKey {
			return a.hostKey(s, k)
		}
	case panelCompanion:
		if isKey {
			return a.companionKey(s, k.String())
		}
	}
	return nil
}

func (a *App) goalKey(s *session, msg tea.Msg) tea.Cmd {
	g := &s.goal
	k, isKey := msg.(tea.KeyPressMsg)
	key := ""
	if isKey {
		key = k.String()
	}
	if key == "ctrl+s" {
		a.saveRunbook(s)
		return nil
	}
	// Bedienung im Einsatz (goalux.go): Verbindung weg, Zurückholen,
	// Befehl wartet auf Eingabe, Sicherung läuft
	if g.lost && isKey && g.active {
		switch key {
		case "enter":
			return a.resumeLost(s)
		case "x":
		default:
			return nil
		}
	}
	if g.undoing && isKey {
		return a.undoKey(s, key)
	}
	if g.inputWait != "" && g.waiting && isKey {
		if cmd, ok := a.inputWaitKey(s, key); ok {
			return cmd
		}
	}
	if g.backingUp && isKey {
		return nil
	}
	if g.planReview() && isKey {
		return a.planKey(s, key)
	}
	if cmd, ok := a.agentKey(s, key); ok {
		return cmd
	}
	if key == "tab" && !g.active && !g.done {
		g.cycleMode()
		return nil
	}
	// 1) noch kein Ziel: Eingabe, darunter die gespeicherten Runbooks
	if !g.active && g.done {
		switch key {
		case "c":
			return a.copyDone(s)
		case "l":
			a.readDone(s)
			return nil
		case "r":
			return a.agentCleanup(s)
		case "f":
			return a.startFollowGoal(s)
		case "u":
			return a.startUndo(s)
		case "d":
			return a.showGoalDiff(s)
		case "g":
			return a.startVerify(s)
		}
		if key == "enter" || key == "x" {
			g.done, g.rbSel, g.runbookID, g.recipe = false, -1, "", nil
			g.input.SetValue("")
			return g.input.Focus()
		}
		return nil
	}
	if !g.active {
		rbs, hist := a.goalPickCount(s)
		switch key {
		case "up", "down":
			n := len(rbs) + len(hist)
			if n == 0 {
				return nil
			}
			if key == "down" {
				a.goalPickSet(s, min(n-1, g.rbSel+1))
			} else {
				a.goalPickSet(s, max(-1, g.rbSel-1))
			}
			return nil
		case "ctrl+r":
			if len(g.backups) > 0 {
				return a.startUndo(s)
			}
			return nil
		case "ctrl+d":
			if i := g.rbSel - len(rbs); i >= 0 && i < len(hist) {
				a.deleteGoalRun(s, hist[i])
				return nil
			}
			if g.rbSel >= 0 && g.rbSel < len(rbs) {
				rb := rbs[g.rbSel]
				tr, err := a.st.DeleteRunbookTrash(rb.ID)
				if err != nil {
					a.flashErr(humanErr(err))
					return nil
				}
				g.rbSel = -1
				g.input.SetValue("")
				a.offerUndo(i18n.T("Runbook „")+rb.Name+i18n.T("“ gelöscht"), tr, nil, nil) // Klick auf den Hinweis (Strg+Z gehört hier der Shell)
			}
			return nil
		case "enter":
			text := strings.TrimSpace(g.input.Value())
			if text == "" {
				return nil
			}
			if g.rbSel >= 0 && g.rbSel < len(rbs) && rbs[g.rbSel].Goal == text {
				return a.startRunbook(s, rbs[g.rbSel])
			}
			if i := g.rbSel - len(rbs); i >= 0 && i < len(hist) && hist[i].Goal == text {
				return a.startGoalRun(s, hist[i])
			}
			return a.startGoal(s, text)
		}
		var cmd tea.Cmd
		g.input, cmd = g.input.Update(msg)
		return cmd
	}
	// 2) Rückfrage des Modells beantworten
	if g.cur != nil && g.cur.Question != "" {
		if key == "enter" && strings.TrimSpace(g.answer.Value()) != "" {
			return a.answerQuestion(s, g.answer.Value())
		}
		if opts := g.cur.Options; len(opts) > 0 && (key == "up" || key == "down") {
			if key == "down" {
				g.optSel = min(len(opts)-1, g.optSel+1)
			} else {
				g.optSel = max(-1, g.optSel-1)
			}
			if g.optSel >= 0 {
				g.answer.SetValue(opts[g.optSel])
				g.answer.CursorEnd()
			} else {
				g.answer.SetValue("")
			}
			return nil
		}
		if key == "x" && g.answer.Value() == "" {
			a.recordGoal(s, "stopped")
			g.active, g.lost = false, false
			return nil
		}
		var cmd tea.Cmd
		g.answer, cmd = g.answer.Update(msg)
		return cmd
	}
	// 3) Befehl bearbeiten
	if g.editing {
		switch key {
		case "enter":
			cmd := strings.TrimSpace(g.edit.Value())
			if cmd != "" {
				if g.origStep != g.cur {
					g.origCmd, g.origStep = g.cur.Command, g.cur
				}
				st := *g.cur
				st.Command = cmd
				st.Reason = i18n.T("von dir bearbeitet")
				*g.cur = st
				fresh := agent.ParseStepCommand(cmd, a.safetyKind(s))
				g.cur.Danger, g.cur.Elevated = fresh.Danger, fresh.Elevated
			}
			g.editing = false
			return nil
		}
		var cmd tea.Cmd
		g.edit, cmd = g.edit.Update(msg)
		return cmd
	}
	switch key {
	case "x":
		g.cancel()
		state := "stopped"
		if g.lost {
			state = "lost"
		}
		a.recordGoal(s, state)
		g.active, g.busy, g.cur, g.rbSel, g.lost = false, false, nil, -1, false
		g.waiting, g.inputWait, g.manualPending = false, "", false
		g.input.SetValue("")
		return g.input.Focus()
	case "r":
		return a.requestStep(s)
	case "?":
		if !g.auto {
			return a.goalInstruct(s)
		}
	}
	if g.cur == nil || g.busy {
		return nil
	}
	if g.cur.File != nil { // Datei anlegen: ⏎, ansehen (v), weglassen (s)
		switch key {
		case "enter":
			if len(g.cur.Danger) > 0 && !g.armed {
				g.armed = true
				return nil
			}
			return a.writeAgentFile(s)
		case "v":
			a.agentView(s)
		case "s":
			g.steps = append(g.steps, agent.DoneStep{Command: g.cur.CommandOrFile(), Skipped: true})
			return a.requestStep(s)
		case "S":
			return a.goalSkipWhy(s)
		}
		return nil
	}
	switch key {
	case "enter":
		if len(g.cur.Danger) > 0 && !g.armed {
			g.armed = true // erster Druck: nur scharf schalten
			return nil
		}
		return a.execProposal(s, g.cur.Command, false) // ändert er Dateien, erst sichern (goalux.go)
	case "i":
		return a.execProposal(s, g.cur.Command, true)
	case "s":
		g.steps = append(g.steps, agent.DoneStep{Command: g.cur.Command, Skipped: true})
		return a.requestStep(s)
	case "S":
		return a.goalSkipWhy(s)
	case "e":
		g.editing = true
		g.edit.SetValue(g.cur.Command)
		g.edit.CursorEnd()
		return g.edit.Focus()
	}
	return nil
}

func (a *App) askKey(s *session, msg tea.Msg) tea.Cmd {
	q := &s.ask
	k, isKey := msg.(tea.KeyPressMsg)
	if isKey && !q.input.Focused() {
		key := k.String()
		if cmd, ok := a.askCardKey(s, key); ok {
			return cmd
		}
		switch key {
		case "n", "enter":
			return q.compose(false)
		case "f":
			return q.compose(true)
		}
		return nil
	}
	if isKey && k.String() == "enter" && strings.TrimSpace(q.input.Value()) != "" {
		return a.startAskWith(s, q.input.Value(), q.follow)
	}
	var cmd tea.Cmd
	q.input, cmd = q.input.Update(msg)
	return cmd
}

func (a *App) tunnelKey(s *session, k tea.KeyPressMsg) tea.Cmd {
	list := a.st.Tunnels(s.conn.ID)
	switch k.String() {
	case "l":
		return a.openListening(s) // lauschende Dienste (localtunnel.go)
	case "up", "k":
		s.tunSel = max(0, s.tunSel-1)
	case "down", "j":
		s.tunSel = min(len(list)-1, s.tunSel+1)
	case "enter", "space":
		if s.tunSel < len(list) {
			a.toggleTunnel(s, list[s.tunSel])
		}
	case "a":
		if s.tunSel < len(list) {
			a.toggleTunnelAuto(list[s.tunSel])
		}
	case "o":
		if s.tunSel < len(list) && s.tunnels != nil {
			if at := s.tunnels.Get(list[s.tunSel].ID); at != nil && at.URL() != "" {
				_ = sshx.OpenBrowser(at.URL())
			}
		}
	case "n":
		a.returnToTerminal = true
		return a.openTunnelForm(domain.Tunnel{ConnectionID: s.conn.ID, Kind: domain.TunnelLocal, TargetHost: "127.0.0.1"})
	case "e":
		if s.tunSel < len(list) {
			a.returnToTerminal = true
			return a.openTunnelForm(list[s.tunSel])
		}
	case "d":
		if s.tunSel < len(list) {
			t := list[s.tunSel]
			a.modal = confirmModal(i18n.T("Tunnel löschen"), "„"+t.Name+i18n.T("“ löschen?"), func() tea.Cmd {
				if s.tunnels != nil {
					s.tunnels.Stop(t.ID)
				}
				_ = a.st.DeleteTunnel(t.ID)
				return nil
			})
		}
	}
	return nil
}

// toggleTunnel schaltet einen gespeicherten Tunnel an oder aus. Er läuft über
// die SSH-Verbindung der Sitzung, also auch über deren Jump-Host-Kette.
func (a *App) toggleTunnel(s *session, t domain.Tunnel) {
	if s.tunnels == nil {
		a.flash(i18n.T("Tunnel brauchen eine bestehende Verbindung"))
		return
	}
	if s.tunnels.Get(t.ID) != nil {
		s.tunnels.Stop(t.ID)
		a.flash(i18n.T("Tunnel gestoppt: ") + t.Name)
	} else if at, err := s.tunnels.Start(t); err != nil {
		a.flashErr(i18n.T("Tunnel: ") + humanErr(err))
	} else if at.URL() != "" {
		a.flash(i18n.T("Web-Service bereit: ") + at.URL())
	} else {
		a.flash(i18n.T("Tunnel läuft: ") + t.Name + " · " + at.Addr)
	}
}

// toggleTunnelAuto: Tunnel mit der Verbindung automatisch starten, oder nicht.
func (a *App) toggleTunnelAuto(t domain.Tunnel) {
	t.AutoStart = !t.AutoStart
	if _, err := a.st.UpsertTunnel(t); err != nil {
		a.flashErr(i18n.T("Tunnel: ") + humanErr(err))
		return
	}
	if t.AutoStart {
		a.flash(i18n.T("Startet ab jetzt mit der Verbindung: ") + t.Name)
	} else {
		a.flash(i18n.T("Startet nicht mehr automatisch: ") + t.Name)
	}
}

func (a *App) panelKeys(s *session) [][2]string {
	switch s.panel {
	case panelGoal:
		if k := a.goalUXKeys(s); k != nil {
			return k
		}
		if k := a.planPanelKeys(s); k != nil {
			return k
		}
		if k := a.agentPanelKeys(s); k != nil {
			return k
		}
		g := s.goal
		if !g.active {
			if g.done {
				k := [][2]string{{"c", i18n.T("kopieren")}, {"l", i18n.T("ganz lesen")}, {"Strg+S", i18n.T("als Runbook merken")}, {"f", i18n.T("Folgeziel")}}
				if len(g.backups) > 0 {
					k = append(k, [2]string{"d", i18n.T("Änderungen")}, [2]string{"u", i18n.T("zurückholen")})
				}
				return append(k, [2]string{"⏎", i18n.T("neues Ziel")}, [2]string{"Esc", "Terminal"}, [2]string{a.keys.label(actGoal), i18n.T("schließen")})
			}
			if len(a.st.Runbooks(s.conn.ID)) == 0 {
				return [][2]string{{"⏎", i18n.T("Ziel starten")}, {"Esc", "Terminal"}, {a.keys.label(actGoal), i18n.T("schließen")}}
			}
			return [][2]string{{"⏎", i18n.T("Ziel starten")}, {"↑↓", "Runbook"}, {"Strg+D", i18n.T("Runbook löschen")}, {"Esc", "Terminal"}, {a.keys.label(actGoal), i18n.T("schließen")}}
		}
		if g.cur != nil && g.cur.Question != "" {
			if len(g.cur.Options) > 0 {
				return [][2]string{{"⏎", i18n.T("antworten")}, {"↑↓", i18n.T("Vorschlag")}, {"Esc", "Terminal"}}
			}
			return [][2]string{{"⏎", i18n.T("antworten")}, {"Esc", "Terminal"}}
		}
		if g.editing {
			return [][2]string{{"⏎", i18n.T("übernehmen")}, {"Esc", "Terminal"}}
		}
		if g.cur != nil && g.cur.File != nil {
			return [][2]string{{"⏎", i18n.T("Datei anlegen")}, {"v", i18n.T("ansehen")}, {"s", i18n.T("überspringen")},
				{"r", i18n.T("neu")}, {"x", i18n.T("Ziel beenden")}, {"Esc", "Terminal"}}
		}
		return [][2]string{{"⏎", i18n.T("ausführen")}, {"i", i18n.T("nur einfügen")}, {"e", i18n.T("bearbeiten")}, {"s", i18n.T("überspringen")},
			{"?", i18n.T("anweisen")}, {"r", i18n.T("neu")}, {"x", i18n.T("Ziel beenden")}, {"Strg+S", "Runbook"}, {"Esc", "Terminal"}}
	case panelAsk:
		q := &s.ask
		switch {
		case q.busy && q.input.Focused():
			return [][2]string{{"⏎", i18n.T("fragen")}, {"Esc", i18n.T("Antwort abbrechen")}, {a.keys.label(actAsk), i18n.T("schließen")}}
		case q.busy:
			return [][2]string{{"Esc", i18n.T("Antwort abbrechen")}, {"n", i18n.T("neue Frage")}, {a.keys.label(actAsk), i18n.T("schließen")}}
		case q.question == "":
			return [][2]string{{"⏎", i18n.T("fragen")}, {"Esc", "Terminal"}, {a.keys.label(actAsk), i18n.T("schließen")}}
		case q.input.Focused():
			return [][2]string{{"⏎", i18n.T("fragen")}, {"Esc", i18n.T("zurück")}, {a.keys.label(actAsk), i18n.T("schließen")}}
		}
		k := [][2]string{}
		if cards := answerCards(agent.VisibleAnswer(q.answer.String())); len(cards) > 0 {
			if cards[clamp(q.sel, 0, len(cards)-1)].runnable() {
				k = append(k, [2]string{"⏎", i18n.T("einfügen")}, [2]string{"a", i18n.T("ausführen")})
			}
			k = append(k, [2]string{"c", i18n.T("kopieren")})
			if len(cards) > 1 {
				k = append(k, [2]string{"↑↓", i18n.T("Befehl wählen")})
			}
			k = append(k, [2]string{"z", i18n.T("Erklärung")})
		}
		k = append(k, [2]string{"n", i18n.T("neue Frage")})
		if q.canFollow() {
			k = append(k, [2]string{"f", i18n.T("Folgefrage")})
		}
		return append(k, [2]string{"Esc", "Terminal"}, [2]string{a.keys.label(actAsk), i18n.T("schließen")})
	case panelTunnels:
		list := a.st.Tunnels(s.conn.ID)
		if len(list) == 0 {
			return [][2]string{{"n", i18n.T("neuer Tunnel")}, {"l", i18n.T("Dienste am Server")}, {"Esc", i18n.T("zurück")}}
		}
		k := [][2]string{{"⏎", i18n.T("an/aus")}, {"a", i18n.T("automatisch")}}
		if s.tunSel < len(list) && s.tunnels != nil {
			if at := s.tunnels.Get(list[s.tunSel].ID); at != nil && at.URL() != "" {
				k = append(k, [2]string{"o", "Browser"})
			}
		}
		return append(k, [2]string{"n", i18n.T("neu")}, [2]string{"e", i18n.T("bearbeiten")}, [2]string{"d", i18n.T("löschen")}, [2]string{"l", i18n.T("Dienste")}, [2]string{"Esc", i18n.T("zurück")})
	case panelHost:
		return a.hostPanelKeys(s)
	case panelCompanion:
		return a.companionPanelKeys(s)
	}
	return nil
}

// ---------------------------------------------------------------- Ansicht

func (a *App) viewPanel(s *session, w, h int) string {
	st := a.s
	if s.panel != s.panelSeen {
		s.panelSeen, s.panelAt = s.panel, time.Now()
		s.pscroll = panelScroll{}
		s.psel = nil
	}
	inner := w - 4
	var b strings.Builder
	s.pscroll.mark = -1
	switch s.panel {
	case panelGoal:
		a.viewGoal(&b, s, inner)
	case panelAsk:
		a.viewAsk(&b, s, inner)
	case panelTunnels:
		a.viewTunnels(&b, s, inner)
	case panelHost:
		a.viewHost(&b, s, inner)
	case panelCompanion:
		a.viewCompanion(&b, s, inner)
	}
	// Rahmen und Umbruch kosten bei jedem Bild; meist ändert sich der Inhalt
	// nur einmal je Sekunde (Live-Werte), also das Ergebnis merken.
	raw := b.String()
	top := (s.panel == panelGoal && s.goal.planReview()) || (s.panel == panelHost && (s.host.live.wide || !s.netDevice())) // Server: Übersicht von oben
	m := &s.panelMemo
	ps := &s.pscroll
	if ps.mark != ps.markSeen { // neue Zusammenfassung: dort anfangen
		ps.markSeen, ps.pinned = ps.mark, false
	}
	var out string
	var sel panelSel
	if s.psel != nil {
		sel = *s.psel
	}
	if m.ok && m.raw == raw && m.w == w && m.h == h && m.focus == s.panelFocus && m.style == a.styleGen && m.kind == s.panel && m.top == top &&
		m.pinned == ps.pinned && m.start == ps.start && m.sel == sel {
		out = m.out
	} else {
		style := st.Panel
		if s.panelFocus {
			style = st.PanelFocus
		}
		content := lipgloss.NewStyle().Width(inner).Render(raw)
		all := strings.Split(content, "\n")
		s.pplain = s.pplain[:0]
		for _, l := range all {
			s.pplain = append(s.pplain, ansi.Strip(l))
		}
		lines := a.scrollPanelLines(s, all, h-2, top, inner)
		if selectablePanel(s.panel) {
			a.highlightPanelSel(s, lines, ps.start, inner)
		}
		out = style.Width(w).Height(h).MaxHeight(h).Render(strings.Join(lines, "\n"))
		*m = panelMemo{raw: raw, w: w, h: h, focus: s.panelFocus, style: a.styleGen, kind: s.panel, top: top, out: out, ok: true,
			pinned: ps.pinned, start: ps.start, sel: sel}
	}
	if d := time.Since(s.panelAt); motionLevel() > 0 && d < fadeInDur*2 {
		out = fadeANSI(out, st.T, easeOut(float64(d)/float64(fadeInDur*2))) // Panel blendet ein
	}
	return out
}

// panelMemo: zuletzt gezeichnete Seitenleiste einer Sitzung (viewPanel).
type panelMemo struct {
	raw   string
	w, h  int
	focus bool
	style int
	kind  panelKind
	top   bool
	out   string
	ok    bool
	// Blättern (panelscroll.go)
	pinned bool
	start  int
	sel    panelSel // Markierung (panelsel.go)
}

func wrap(s string, w int) string { return lipgloss.NewStyle().Width(w).Render(s) }

// wrapIndent bricht s auf w Zellen um und rückt jede Zeile um ind ein, auch
// die umbrochenen (sonst begänne die zweite Zeile am Rand).
func wrapIndent(s string, w int, ind string) string {
	lines := strings.Split(wrap(s, max(1, w-lipgloss.Width(ind))), "\n")
	for i, l := range lines {
		lines[i] = ind + l
	}
	return strings.Join(lines, "\n")
}

func (a *App) viewGoal(b *strings.Builder, s *session, w int) {
	st := a.s
	g := &s.goal
	if g.planFirst && (!g.active || g.planning || g.fp != nil) && !g.done {
		b.WriteString(st.PanelTitle.Foreground(st.T.AI).Render(titled(i18n.T("◇ Plan-Modus"))) + st.Muted.Render(i18n.T("  erst planen, dann ausführen")) + "\n\n")
	} else if g.auto {
		b.WriteString(st.PanelTitle.Foreground(st.T.AI).Render(titled(i18n.T("◆ Agent-Modus"))) + st.Muted.Render(i18n.T("  arbeitet selbstständig")) + "\n\n")
	} else {
		b.WriteString(st.PanelTitle.Render(titled(i18n.T("◎ Ziel-Modus"))) + st.Muted.Render(i18n.T("  KI-Agent")) + "\n\n")
	}
	if !g.active && !g.done {
		b.WriteString(st.Text.Render(i18n.T("Was willst du auf ")+s.conn.Alias+i18n.T(" erreichen?")) + "\n\n")
		g.input.SetWidth(w - 2)
		b.WriteString(promptBlock(st.Accent.Render("› "), g.input.View()) + "\n\n")
		a.viewModeChoice(b, s, w)
		if rbs := a.st.Runbooks(s.conn.ID); len(rbs) > 0 {
			b.WriteString("\n\n" + st.Muted.Render(i18n.T("RUNBOOKS")+"  ") + a.hintsIn(s, st.Muted, [2]string{"↑↓", i18n.T("wählen")}, [2]string{"⏎", i18n.T("starten")}) + "\n")
			for i, rb := range rbs {
				if i >= 8 {
					b.WriteString(keyText(st.Muted, fmt.Sprintf(i18n.T("  … %d weitere (Strg+Leertaste sucht)"), len(rbs)-8)) + "\n")
					break
				}
				meta := plural(len(rb.Steps), i18n.T("Schritt"), i18n.T("Schritte"))
				line := "▶ " + trunc(rb.Name, w-lipgloss.Width(meta)-4)
				gap := max(1, w-lipgloss.Width(line)-lipgloss.Width(meta))
				row := st.AI.Render("▶ ") + st.Text.Render(line[len("▶ "):]) + strings.Repeat(" ", gap) + st.Muted.Render(meta)
				if i == g.rbSel {
					row = st.Selected.Width(w).Render(line + strings.Repeat(" ", gap) + meta)
				}
				i, rb := i, rb
				b.WriteString(a.z.Click(row, func(_ tea.Mouse, double bool) tea.Cmd {
					s.panelFocus = true
					g.rbSel = i
					g.input.SetValue(rb.Goal)
					g.input.CursorEnd()
					if double {
						return a.startRunbook(s, rb)
					}
					return g.input.Focus()
				}) + "\n")
			}
		}
		a.viewGoalHist(b, s, w, len(a.st.Runbooks(s.conn.ID))) // Zielverlauf (goalhistory.go)
		a.viewBackups(b, s, w, "Strg+R")
		return
	}
	if g.priorGoal != "" {
		b.WriteString(st.Muted.Render(i18n.T("→ Folgeziel nach: ")+trunc(g.priorGoal, max(8, w-20))) + "\n")
	}
	switch {
	case len(g.recipe) > 0:
		b.WriteString(st.Badge.Foreground(st.T.AI).Render(i18n.T("▶ Runbook")) + " " + st.Muted.Render(plural(len(g.recipe), i18n.T("Schritt"), i18n.T("Schritte"))+i18n.T(" als Vorlage")) + "\n")
	case g.runbookID != "":
		b.WriteString(st.Badge.Foreground(st.T.AI).Render(i18n.T("▶ als Runbook gespeichert")) + "\n")
	}
	if g.planReview() {
		a.viewPlan(b, s, w)
		return
	}
	if g.planning {
		a.viewPlanning(b, s, w)
	} else if g.auto {
		a.viewAgentStatus(b, s, w)
	}
	b.WriteString(st.Muted.Render(i18n.T("Ziel")) + "\n" + wrap(st.Text.Bold(true).Render(g.goal), w) + "\n\n")
	a.viewTimeline(b, s, w) // Fortschritt als Zeitleiste (timeline.go)
	b.WriteString("\n")
	switch {
	case g.lost && g.active:
		a.viewLost(b, s, w)
	case g.inputWait != "" && g.waiting:
		a.viewInputWait(b, s, w)
	case g.backingUp:
		b.WriteString(st.AI.Render(i18n.T("▪ sichert die Dateien, die der Schritt ändert …")))
	case g.done && g.auto:
		markPanel(s, b.String()) // Zusammenfassung oben anfangen, Rest per Blättern
		a.viewAgentDone(b, s, w)
		if s.panelFocus {
			g.active = false
		}
	case g.done:
		markPanel(s, b.String())
		hk := [][2]string{{"c", i18n.T("kopieren")}, {"l", i18n.T("ganz lesen")}, {"Strg+S", i18n.T("als Runbook merken")}, {"f", i18n.T("Folgeziel")}, {"⏎", i18n.T("neues Ziel")}, {a.keys.label(actGoal), i18n.T("schließen")}}
		if len(g.files) > 0 && !g.cleaned {
			hk = append(hk[:3:3], append([][2]string{{"r", i18n.T("Arbeitsordner löschen")}}, hk[3:]...)...)
		}
		b.WriteString(st.OK.Render(i18n.T("✓ Ziel erreicht")) + "\n" + wrap(st.Text.Render(g.doneReason), w) + "\n\n" + a.hintsIn(s, st.Muted, hk...))
		a.viewVerify(b, s, w) // Gegenprüfung (goalverify.go)
		a.viewBackups(b, s, w, "u")
		if s.panelFocus && g.done {
			g.active = false
		}
	case g.writing:
		b.WriteString(st.AI.Render(i18n.T("▪ legt Datei an …")))
	case g.auto && time.Now().Before(g.rateUntil):
		b.WriteString(st.Muted.Render(fmt.Sprintf(i18n.T("◌ kurze Pause (Ratenlimit), weiter in %ds"), int(time.Until(g.rateUntil).Seconds())+1)))
	case g.busy:
		b.WriteString(st.AI.Render(i18n.T("◆ denkt über den nächsten Schritt nach …")))
	case g.err != "":
		b.WriteString(wrap(st.Danger.Render("× "+g.err), w))
	case g.cur != nil && g.cur.Question != "":
		b.WriteString(st.AI.Render(i18n.T("◆ Rückfrage")) + "\n" + wrap(st.Text.Render(g.cur.Question), w) + "\n\n")
		for i, o := range g.cur.Options {
			mark, style := "○ ", st.Text
			if i == g.optSel {
				mark, style = "● ", st.Accent
			}
			line := st.Muted.Render(mark) + style.Render(trunc(o, w-3))
			b.WriteString(a.z.Click(line, func(tea.Mouse, bool) tea.Cmd {
				s.panelFocus = true
				return a.answerQuestion(s, o)
			}) + "\n")
		}
		if len(g.cur.Options) > 0 {
			b.WriteString(keyText(st.Muted, i18n.T("Antwort anklicken, mit ↑↓ wählen oder frei schreiben")) + "\n\n")
		}
		g.answer.SetWidth(w - 2)
		b.WriteString(promptBlock(st.Accent.Render("› "), g.answer.View()))
	case g.cur != nil && g.cur.File != nil:
		a.viewAgentFile(b, s, w)
	case g.cur != nil:
		c := g.cur
		head := st.AI.Render(i18n.T("◆ Nächster Schritt"))
		if g.undoing {
			head = st.Warn.Render(i18n.T("← Änderungen des Ziels zurückholen"))
		}
		box := st.Panel
		if len(c.Danger) > 0 {
			head = st.Danger.Render(i18n.T("▲ Vorsicht: ") + c.Danger[0].Reason)
			box = st.DangerBox
		}
		cmdLine := c.Command
		if g.editing {
			g.edit.SetWidth(w - 6)
			cmdLine = g.edit.View()
		} else {
			cmdLine = st.Muted.Render("$ ") + highlightShell(cmdLine, st)
		}
		b.WriteString(head + "\n")
		b.WriteString(box.Width(w).Render(wrap(cmdLine, w-4)) + "\n")
		if c.Reason != "" {
			b.WriteString(wrap(st.Muted.Render(c.Reason), w) + "\n")
		}
		if c.Elevated {
			b.WriteString(st.Warn.Render(i18n.T("↑ läuft mit erhöhten Rechten (sudo)")) + "\n")
		}
		if g.manualNew {
			b.WriteString(keyText(st.Warn, i18n.T("• Du hast inzwischen selbst etwas ausgeführt, r holt einen neuen Vorschlag")) + "\n")
		}
		if g.armed {
			b.WriteString("\n" + keyText(st.Danger, i18n.T("Nochmal ⏎ zum Ausführen. Esc/s zum Abbrechen.")) + "\n")
		}
		if g.auto && g.paused {
			a.viewAgentPauseKeys(b, s, w)
		}
	}
}

func (a *App) viewAsk(b *strings.Builder, s *session, w int) {
	st := a.s
	q := &s.ask
	b.WriteString(st.PanelTitle.Render(titled(i18n.T("◆ KI fragen"))) + st.Muted.Render(i18n.T("  mit Terminal-Kontext")) + "\n\n")
	q.input.SetWidth(w - 2)
	input := func() {
		label := i18n.T("Neue Frage")
		if q.follow {
			label = i18n.T("Folgefrage")
		}
		if q.question != "" {
			b.WriteString(st.Muted.Render(label) + "\n")
		}
		b.WriteString(promptBlock(st.Accent.Render("› "), q.input.View()) + "\n\n")
	}
	// Neue Frage (nicht Folgefrage): alte Antwort ausblenden, nur die Eingabe.
	// Bei einer Folgefrage steht die Eingabe unten, unter der Antwort; das
	// Panel zeigt bei langen Antworten das Ende, so bleibt sie sichtbar.
	if q.question == "" || (q.input.Focused() && !q.follow) {
		input()
		return
	}
	if n := len(q.history); n > 0 {
		b.WriteString(st.Muted.Render(fmt.Sprintf(i18n.T("└ Folgefrage (%d) zu: "), n)+trunc(oneLine(q.history[0].Q), max(10, w-24))) + "\n")
	}
	b.WriteString(st.Muted.Render(i18n.T("Frage")) + "\n" + wrap(st.Text.Bold(true).Render(q.question), w) + "\n\n")
	ans := q.visibleAsk() // Schreibmaschine (motion2.go)
	now := time.Now()
	if ans == "" && q.busy {
		b.WriteString(a.shimmer(i18n.T("denkt nach …"), st.T.Muted, st.T.AI, now) + "\n")
	}
	if ans != "" {
		a.viewAnswer(b, s, ans, w) // Erklärung + Befehlskarten (aicards.go)
	}
	if q.busy || q.typing() {
		cur := st.T.AI
		if motionLevel() == 2 {
			cur = mixColor(st.T.Surface, st.T.AI, 0.35+0.65*pulse(now, 900*time.Millisecond))
		}
		b.WriteString(glyph("▍", cur, nil))
	}
	if q.err != "" {
		b.WriteString("\n" + wrap(st.Danger.Render("× "+q.err), w))
	}
	switch {
	case q.busy:
		// sichtbarer Abbrechen-Knopf, auch mit der Maus
		b.WriteString("\n\n" + a.hintsIn(s, st.Muted, [2]string{"Esc", i18n.T("Antwort abbrechen")}))
	case q.input.Focused(): // Folgefrage tippen
		b.WriteString("\n\n")
		input()
	default:
		if q.stopped {
			b.WriteString("\n" + st.Warn.Render(i18n.T("■ abgebrochen")))
		}
		items := [][2]string{{"n", i18n.T("neue Frage")}}
		if q.canFollow() {
			items = append(items, [2]string{"f", i18n.T("Folgefrage")})
		}
		b.WriteString("\n\n" + a.hintsIn(s, st.Muted, items...))
	}
}

func (a *App) viewTunnels(b *strings.Builder, s *session, w int) {
	st := a.s
	b.WriteString(st.PanelTitle.Foreground(st.T.Accent).Render(titled(i18n.T("↔ Tunnel & Web-Services"))) + "\n\n")
	a.viewQuickTunnels(b, s, w) // Schnelltunnel aus localhost-Links (localtunnel.go)
	list := a.st.Tunnels(s.conn.ID)
	if len(list) == 0 {
		b.WriteString(keyText(st.Muted, i18n.T("Noch keine Tunnel für diese Verbindung.\nn = neuer Tunnel (z. B. -L 3000:localhost:3000)\nl = Dienste, die am Server lauschen\nStrg+Klick auf http://localhost:… im Terminal öffnet die Seite über einen Schnelltunnel.")))
		return
	}
	via := ""
	if s.conn.JumpHostID != "" {
		if j, ok := a.st.Connection(s.conn.JumpHostID); ok {
			via = i18n.T(" · über ") + j.Alias
		}
	}
	for i, t := range list {
		var at *sshx.ActiveTunnel
		if s.tunnels != nil {
			at = s.tunnels.Get(t.ID)
		}
		// Schalter: ein Klick schaltet an/aus
		sw := st.Muted.Render("○ " + i18n.T("aus"))
		if at != nil {
			sw = st.OK.Render("● " + i18n.T("an") + " ")
		}
		i, t := i, t
		sw = a.z.Click(sw, func(tea.Mouse, bool) tea.Cmd {
			s.panelFocus, s.tunSel = true, i
			a.toggleTunnel(s, t)
			return nil
		})
		auto := ""
		if t.AutoStart {
			auto = st.Muted.Render(" ◌")
		}
		name := trunc(t.Name, max(4, w-8-lipgloss.Width(auto)))
		if i == s.tunSel {
			name = st.Selected.Render(name)
		}
		b.WriteString(sw + " " + a.z.Click(name+auto, func(_ tea.Mouse, double bool) tea.Cmd {
			s.panelFocus, s.tunSel = true, i
			if double {
				a.toggleTunnel(s, t)
			}
			return nil
		}) + "\n")
		b.WriteString("  " + st.Muted.Render(trunc(t.Spec()+via, w-2)) + "\n")
		if at != nil {
			if u := at.URL(); u != "" {
				b.WriteString("  " + a.z.Click(st.Accent.Underline(true).Render(u)+keyText(st.Muted, i18n.T("  o öffnen")),
					func(tea.Mouse, bool) tea.Cmd { _ = sshx.OpenBrowser(u); return nil }) + "\n")
			} else {
				b.WriteString("  " + st.Text.Render(i18n.T("lauscht auf ")+at.Addr) + "\n")
			}
			b.WriteString("  " + st.Muted.Render(fmt.Sprintf(i18n.T("%d offen · %d gesamt · ↓%s ↑%s"), at.Conns.Load(), at.Total.Load(),
				human(at.BytesIn.Load()), human(at.BytesOut.Load()))) + "\n")
			if e, _ := at.LastError.Load().(string); e != "" {
				b.WriteString("  " + st.Danger.Render(trunc(e, w-4)) + "\n")
			}
		}
		b.WriteString("\n")
	}
	b.WriteString(keyText(st.Muted, i18n.T("Klick auf an/aus schaltet um.\n◌ = startet mit der Verbindung (a).\nl = Dienste, die am Server lauschen.")))
}

func human(n int64) string {
	switch {
	case n > 1<<30:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n > 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n > 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}

// startGoal setzt ein neues Ziel und fragt den ersten Schritt an (Panel und Palette).
func (a *App) startGoal(s *session, text string) tea.Cmd { return a.startGoalWith(s, text, nil) }

// startRunbook startet ein gespeichertes Ziel; die damals ausgeführten
// Befehle gehen dem Agenten als Vorlage mit.
//
// Variablen ({{name}}) fragt sshTermy vorher einzeln ab, {{host}} usw.
// kommen aus der Verbindung. Ein ausgefülltes Runbook überschreibt beim
// Speichern (Strg+S) nicht die Vorlage.
func (a *App) startRunbook(s *session, rb domain.Runbook) tea.Cmd {
	tmpl := append([]string{rb.Goal}, rb.Steps...)
	vars := runbook.Vars(tmpl)
	if len(vars) == 0 && !runbook.HasBuiltins(tmpl) {
		a.st.UseRunbook(rb.ID)
		return a.startGoalWith(s, rb.Goal, &rb)
	}
	if a.rbVals == nil {
		a.rbVals = map[string]map[string]string{}
	}
	vals := a.rbVals[rb.ID]
	if vals == nil {
		vals = map[string]string{}
		a.rbVals[rb.ID] = vals
	}
	var ask func(i int) tea.Cmd
	ask = func(i int) tea.Cmd {
		if i == len(vars) {
			all := runbook.Fill(tmpl, vals, s.conn)
			filled := rb
			filled.Goal, filled.Steps = all[0], all[1:]
			a.st.UseRunbook(rb.ID)
			cmd := a.startGoalWith(s, filled.Goal, &filled)
			s.goal.runbookID = ""
			return cmd
		}
		v := vars[i]
		prev := vals[v.Name]
		if prev == "" {
			prev = v.Default
		}
		body := fmt.Sprintf(i18n.T("Wert für {{%s}} (%d von %d)"), v.Name, i+1, len(vars))
		a.modal = inputModal("▶ "+trunc(rb.Name, 40), body, prev, func(x string) tea.Cmd {
			if x == "" {
				x = v.Default
			}
			if x == "" {
				a.flash(i18n.T("Wert fehlt: ") + v.Name)
				return ask(i)
			}
			vals[v.Name] = x
			return ask(i + 1)
		})
		a.modal.in.Placeholder = v.Name
		return nil
	}
	return ask(0)
}

func (a *App) startGoalWith(s *session, text string, rb *domain.Runbook) tea.Cmd {
	return a.startGoalCarry(s, text, rb, nil)
}

// startGoalCarry: wie startGoalWith; carry (Folgeziel) bringt die Schritte
// und Sicherungen des Ziels davor mit (goalux.go).
func (a *App) startGoalCarry(s *session, text string, rb *domain.Runbook, carry *goalCarry) tea.Cmd {
	a.panelOpened(withPanel(s, panelGoal))
	g := &s.goal
	g.cancel()
	if g.active {
		a.recordGoal(s, "stopped") // ein laufendes Ziel wird ersetzt
	}
	auto, level, pf := g.auto, g.level, g.planFirst
	*g = goalState{input: g.input, edit: g.edit, answer: g.answer, inited: true,
		goal: strings.TrimSpace(text), active: true, rbSel: -1, auto: auto, level: level, planFirst: pf,
		goalAt: time.Now(), seq: g.seq + 1}
	if carry != nil {
		g.prior, g.priorGoal = carry.prior, carry.priorGoal
		g.answers = append(g.answers, carry.notes...)
		g.backups = carry.backups
	}
	fromPlan := rb != nil && rb.ID == planRunbookID
	if rb != nil {
		g.recipe, g.runbookID = append([]string(nil), rb.Steps...), rb.ID
	}
	if fromPlan {
		g.runbookID, g.approved = "", true
	}
	g.planning = pf && rb == nil
	if g.auto || g.planning || fromPlan {
		a.agentInit(s, rb)
	} else {
		g.runID = newRunID() // Arbeitsordner für Dateien des Ziel-Modus
		for i := range g.recipe {
			g.recipe[i] = strings.ReplaceAll(g.recipe[i], domain.AgentDirToken, g.agentDir())
		}
	}
	if fromPlan {
		g.planOK = true // der Plan ist schon freigegeben
	}
	g.input.SetValue(g.goal)
	g.input.Blur()
	a.resize(s)
	return a.requestStep(s)
}

// startAsk stellt eine neue Frage mit Terminal-Kontext (Panel und Palette).
func (a *App) startAsk(s *session, text string) tea.Cmd { return a.startAskWith(s, text, false) }

// startAskWith: follow = Folgefrage, die bisherige Unterhaltung geht mit.
func (a *App) startAskWith(s *session, text string, follow bool) tea.Cmd {
	a.panelOpened(withPanel(s, panelAsk))
	a.resize(s)
	q := &s.ask
	if a.aiTier(s) == tierSmall {
		return a.startSmallAsk(s, text) // kleine Offline-KI: ein Befehl zur Frage (aitier.go)
	}
	ag, err := a.agentClientFor(s.conn)
	if err != nil {
		q.err = err.Error()
		return nil
	}
	var prev []agent.Turn
	if follow && q.canFollow() {
		prev = append(append(prev, q.history...), agent.Turn{Q: q.question, A: agent.VisibleAnswer(q.answer.String())})
		if len(prev) > 4 {
			prev = prev[len(prev)-4:]
		}
	}
	ctx, cancel := q.begin(text)
	q.history = prev
	q.input.SetValue(q.question)
	sid, seq, ev := s.id, q.seq, a.events
	c := a.agentContext(s, true)
	question := q.question
	return func() tea.Msg {
		defer cancel()
		err := ag.Ask(ctx, question, c, prev, func(d string) {
			if d != "" {
				ev <- askDeltaMsg{sid, seq, d}
			}
		})
		return askDoneMsg{sid, seq, err}
	}
}

// canFollow: gibt es eine Antwort, an die eine Folgefrage anknüpfen kann?
func (q *askState) canFollow() bool {
	return !q.busy && q.question != "" && strings.TrimSpace(agent.VisibleAnswer(q.answer.String())) != ""
}

func withPanel(s *session, k panelKind) *session {
	s.panel, s.panelFocus = k, true
	return s
}

// saveRunbook merkt sich das aktuelle (oder gerade erreichte) Ziel samt den
// ausgeführten Befehlen. Kam das Ziel aus einem Runbook, wird dieses
// aktualisiert statt dupliziert.
func (a *App) saveRunbook(s *session) {
	g := &s.goal
	if g.planReview() {
		a.savePlanRunbook(s)
		return
	}
	running := g.active || g.done
	goal := strings.TrimSpace(g.input.Value())
	if running {
		goal = strings.TrimSpace(g.goal)
	}
	if goal == "" {
		a.flash(i18n.T("Kein Ziel zum Speichern"))
		return
	}
	var steps []string
	for _, d := range g.steps {
		if !running {
			break
		}
		if !d.Skipped && d.File == "" {
			cmd := d.Command
			if g.runID != "" {
				cmd = strings.ReplaceAll(cmd, g.agentDir(), domain.AgentDirToken)
			}
			steps = append(steps, cmd)
		}
	}
	rb := domain.Runbook{Name: goal, Goal: goal, Steps: steps}
	if running {
		for _, f := range g.files {
			rb.Files = append(rb.Files, domain.RunbookFile{Name: f.Name, Content: f.Content})
		}
	}
	if s.client != nil {
		rb.OS = s.client.Remote.OS
	}
	for _, x := range a.st.Runbooks("") {
		if (running && x.ID == g.runbookID) || x.Goal == goal {
			rb.ID, rb.CreatedAt, rb.Uses, rb.LastUsed, rb.ConnectionID = x.ID, x.CreatedAt, x.Uses, x.LastUsed, x.ConnectionID
			if x.Goal == goal {
				rb.Name = x.Name
			}
			if len(steps) == 0 {
				rb.Steps = x.Steps
			}
			if len(rb.Files) == 0 {
				rb.Files = x.Files
			}
			break
		}
	}
	saved, err := a.st.UpsertRunbook(rb)
	if err != nil {
		a.flashErr(i18n.T("Runbook: ") + humanErr(err))
		return
	}
	if running {
		g.runbookID = saved.ID
	}
	a.flash(i18n.T("Runbook gespeichert: ") + trunc(saved.Name, 40) + " (" + plural(len(saved.Steps), i18n.T("Schritt"), i18n.T("Schritte")) + ")")
}
