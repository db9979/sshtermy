package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/agent"
	"github.com/db9979/sshtermy/internal/brief"
	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/safe"
	"github.com/db9979/sshtermy/internal/sshx"
)

// Steckbrief, tiefere Inventur: mit sudo erfassen (s), Namen statt Adressen,
// Windows-Zusatzskript und die KI-Tiefenanalyse (t).

// sudoCache: eingegebene sudo-Passwörter, nur im Speicher (nie gespeichert).
type sudoCache struct {
	mu sync.Mutex
	m  map[string]string
}

func (s *sudoCache) get(id string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.m[id]
}

func (s *sudoCache) set(id, pw string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if pw == "" {
		delete(s.m, id)
		return
	}
	s.m[id] = pw
}

var briefSudoPW = &sudoCache{m: map[string]string{}}

// stdinRunner: Befehl mit stdin (sshx.Client, broadcast-SSH).
type stdinRunner interface {
	ExecInput(ctx context.Context, cmd string, in []byte) (sshx.RunResult, error)
}

// briefLinux: Inventur auf Linux, wenn möglich mit root-Rechten über sudo.
// Das Skript liest nur. Passwörter gehen über stdin (sudo -S), nie in die
// Befehlszeile. Ohne passendes Passwort läuft es mit den eigenen Rechten.
func briefLinux(ctx context.Context, r stdinRunner, c domain.Connection) (string, error) {
	res, _, err := privLinux(ctx, r, c, brief.LinuxScript())
	if errors.Is(err, errSudoTyped) {
		return string(res.Output), err
	}
	if err != nil && len(res.Output) == 0 {
		return "", err
	}
	return string(res.Output), nil
}

// errSudoTyped: das im Steckbrief getippte sudo-Passwort passt nicht.
var errSudoTyped error = sudoTypedErr{}

type sudoTypedErr struct{}

func (sudoTypedErr) Error() string {
	return i18n.T("sudo-Passwort passt nicht, ohne root-Rechte erfasst")
}

// privLinux: sh-Skript auf Linux, wenn möglich als root (root-Anmeldung,
// sudo ohne Passwort, getipptes oder gespeichertes Passwort über stdin),
// sonst mit den eigenen Rechten. root sagt, wie es lief.
func privLinux(ctx context.Context, r stdinRunner, c domain.Connection, script string) (res sshx.RunResult, root bool, err error) {
	plain := "sh -c " + sshx.Quote(script)
	if c.Username == "root" {
		res, err = r.ExecInput(ctx, plain, nil)
		return res, true, err
	}
	if res, err := r.ExecInput(ctx, "LC_ALL=C sudo -n true", nil); err == nil && res.Exit == 0 {
		res, err = r.ExecInput(ctx, "LC_ALL=C sudo -n sh -c "+sshx.Quote(script), nil)
		return res, true, err
	}
	typed := briefSudoPW.get(c.ID)
	seen := map[string]bool{}
	for _, cand := range []string{typed, c.Password.Reveal(), keychainIf(c, sshx.SecretSudo), keychainIf(c, sshx.SecretPassword)} {
		if cand == "" || seen[cand] {
			continue
		}
		seen[cand] = true
		if res, err := r.ExecInput(ctx, "LC_ALL=C sudo -S -p '' true", []byte(cand+"\n")); err == nil && res.Exit == 0 {
			res, err = r.ExecInput(ctx, "LC_ALL=C sudo -S -p '' sh -c "+sshx.Quote(script), []byte(cand+"\n"))
			return res, true, err
		}
	}
	res, err = r.ExecInput(ctx, plain, nil)
	if typed != "" && err == nil {
		briefSudoPW.set(c.ID, "")
		err = errSudoTyped
	}
	return res, false, err
}

// briefWindows: Grund- und Zusatzskript nacheinander, Ausgaben zusammen.
func briefWindows(run func(script string) (string, error)) (string, error) {
	out, err := run(brief.WindowsScript)
	if err != nil && strings.TrimSpace(out) == "" {
		return "", err
	}
	if deep, _ := run(brief.WindowsDeepScript); deep != "" {
		out += "\n" + deep
	}
	return out, nil
}

// briefNames: Adresse/Hostname (klein) → Alias, aus Verbindungen und Steckbriefen.
func (a *App) briefNames() map[string]string {
	v := &a.brf
	if v.names != nil && v.namesVer == v.ver {
		return v.names
	}
	m := map[string]string{}
	for _, c := range a.st.Connections() {
		add := func(k string) {
			k = strings.ToLower(strings.TrimSpace(k))
			if k != "" && m[k] == "" {
				m[k] = c.Alias
			}
		}
		add(c.Host)
		if !briefable(c) {
			continue
		}
		raw := a.st.Brief(c.ID)
		if len(raw) == 0 {
			continue
		}
		var r struct {
			Brief struct {
				Hostname string   `json:"hostname"`
				IP       string   `json:"ip"`
				IPs      []string `json:"ips"`
				DNSName  string   `json:"dns"`
			} `json:"brief"`
		}
		if json.Unmarshal(raw, &r) != nil {
			continue
		}
		add(r.Brief.IP)
		add(r.Brief.Hostname)
		add(r.Brief.DNSName)
		for _, ip := range r.Brief.IPs {
			add(ip)
		}
	}
	v.names, v.namesVer = m, v.ver
	return m
}

// briefLinuxSingle: Steckbrief eines einzelnen Linux-Hosts in der Ansicht?
func (a *App) briefLinuxSingle() (*briefHost, bool) {
	v := &a.brf
	if !v.single || len(v.hosts) != 1 {
		return nil, false
	}
	x := &v.hosts[0]
	c := x.conn
	if isNetConn(c) || connWindows(c) || c.Protocol != domain.ProtoSSH {
		return x, false
	}
	return x, x.b == nil || x.b.Kind == brief.KindLinux
}

// askBriefSudo: s im Steckbrief – sudo-Passwort einmal eingeben, neu erfassen.
func (a *App) askBriefSudo() tea.Cmd {
	x, ok := a.briefLinuxSingle()
	if !ok {
		a.flash(i18n.T("Mit sudo erfassen geht bei Linux-Servern über SSH"))
		return nil
	}
	if a.brf.busy {
		return nil
	}
	c := x.conn
	m := inputModal(i18n.T("Steckbrief mit sudo: ")+c.Alias,
		i18n.T("Mit root-Rechten sieht der Steckbrief alle Prozesse, Ports, Konfigdateien, Datenbanken und Sicherungen. Das Skript liest nur. Das Passwort bleibt bis zum Beenden im Speicher und wird nicht gespeichert."),
		"", func(pw string) tea.Cmd {
			briefSudoPW.set(c.ID, pw)
			cmd, _ := a.briefKey("r")
			return cmd
		})
	m.in.EchoMode = textinput.EchoPassword
	m.in.Placeholder = i18n.T("sudo-Passwort")
	a.modal = m
	return m.in.Focus()
}

// ---------------------------------------------------------------- KI-Tiefenanalyse

type briefDeepMsg struct {
	connID string
	note   string // Fortschritt
	deep   *brief.DeepAI
	err    error
	done   bool
}

// deepExecFn: Ausführer für die Tiefenanalyse (Befehl → Ausgabe), dazu Schließen.
type deepExecFn func(ctx context.Context, cmd string) (string, error)

// briefDeepExec: lesende Befehle auf dem Host (in Tests austauschbar). Läuft
// im UI-Faden, das Ergebnis verbindet erst im Hintergrund.
var briefDeepExec = func(a *App, c domain.Connection) func() (deepExecFn, func(), error) {
	for _, s := range a.sessions {
		if s.conn.ID == c.ID && s.client != nil {
			cl := s.client
			return func() (deepExecFn, func(), error) {
				return func(ctx context.Context, cmd string) (string, error) {
					res, err := cl.Exec(ctx, cmd)
					return string(res.Output), err
				}, func() {}, nil
			}
		}
	}
	dial := a.quietDialer()
	return func() (deepExecFn, func(), error) {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		ex, err := dial(ctx, c)
		if err != nil {
			return nil, nil, err
		}
		return func(ctx context.Context, cmd string) (string, error) {
			res, err := ex.Exec(ctx, cmd)
			return string(res.Output), err
		}, func() { ex.Close() }, nil
	}
}

// briefDeep: t im Steckbrief. Die KI schlägt lesende Befehle vor (geprüft
// wie im Plan-Modus: nur Lesendes, nichts Geheimes, kein sudo), sshTermy
// führt sie aus, nach höchstens drei Runden erklärt sie den Datenfluss.
func (a *App) briefDeep() tea.Cmd {
	x, ok := a.briefLinuxSingle()
	if !ok || x.b == nil {
		a.flash(i18n.T("KI-Tiefenanalyse geht bei Linux-Servern mit fertigem Steckbrief"))
		return nil
	}
	if x.deepBusy {
		return nil
	}
	ag, err := a.agentClientFor(x.conn)
	if err != nil {
		a.flash(i18n.T("KI-Tiefenanalyse: ") + err.Error())
		return nil
	}
	c, material, ev := x.conn, x.b.Material(), a.events
	connect := briefDeepExec(a, c)
	actx := agent.Context{Host: c.Alias, OS: x.b.OS, Now: time.Now()}
	x.deepBusy, x.deepNote = true, i18n.T("KI-Tiefenanalyse startet …")
	a.showBrief()
	go func() {
		defer safe.Recover("ui/brief_deep.go")
		send := func(m briefDeepMsg) { m.connID = c.ID; ev <- m }
		exec, closeFn, err := connect()
		if err != nil {
			send(briefDeepMsg{err: err, done: true})
			return
		}
		defer closeFn()
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
		defer cancel()
		var runs []agent.DeepRun
		final := false
		for round := 1; ; round++ {
			if round > agent.DeepRounds {
				final = true
			}
			send(briefDeepMsg{note: fmt.Sprintf(i18n.T("KI-Tiefenanalyse: Runde %d, %d Befehle gelesen …"), min(round, agent.DeepRounds), len(runs))})
			step, err := ag.BriefDeepNext(ctx, material, runs, actx, final)
			if err != nil {
				send(briefDeepMsg{err: err, done: true})
				return
			}
			if step.Done {
				if step.Flow == "" && !final {
					final = true
					continue
				}
				d := &brief.DeepAI{At: time.Now(), Flow: step.Flow, Notes: step.Notes}
				for _, r := range runs {
					d.Commands = append(d.Commands, r.Cmd)
				}
				for _, p := range step.Deps {
					d.Deps = append(d.Deps, brief.CfgDep{Role: p[0], Target: p[1], Source: "KI"})
				}
				send(briefDeepMsg{deep: d, done: true})
				return
			}
			for _, cmd := range step.Commands {
				rctx, rc := context.WithTimeout(ctx, 30*time.Second)
				out, err := exec(rctx, cmd)
				rc()
				if err != nil && strings.TrimSpace(out) == "" {
					out = i18n.T("Fehler: ") + err.Error()
				}
				runs = append(runs, agent.DeepRun{Cmd: cmd, Out: out})
			}
		}
	}()
	return nil
}

func (a *App) briefDeepMsg(m briefDeepMsg) {
	v := &a.brf
	var x *briefHost
	for i := range v.hosts {
		if v.hosts[i].conn.ID == m.connID {
			x = &v.hosts[i]
		}
	}
	if !m.done {
		if x != nil && x.deepBusy {
			x.deepNote = m.note
			a.refreshBrief()
		}
		return
	}
	if x != nil {
		x.deepBusy, x.deepNote = false, ""
	}
	if m.err != nil {
		if x != nil {
			x.deepNote = i18n.T("KI-Tiefenanalyse: ") + m.err.Error()
		}
		a.refreshBrief()
		return
	}
	switch {
	case x != nil && x.b != nil:
		x.b.Deep = m.deep
		a.saveBrief(m.connID, x.b, x.ai)
	default:
		if rec := a.briefRecord(m.connID); rec != nil {
			b := rec.Brief
			b.Deep = m.deep
			a.saveBrief(m.connID, &b, rec.AI)
		}
	}
	a.flashOK(i18n.T("KI-Tiefenanalyse fertig: Datenfluss im Steckbrief"))
	a.refreshBrief()
}
