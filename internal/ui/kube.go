package ui

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/kube"
)

// Kubernetes-Ansicht (F6 K, K in der Container-Zentrale, Palette „kubernetes“)
//
// Liest über eine eigene, nur lesende Exec-Sitzung, was kubectl auf dem
// Server sieht: Workloads (Deployments, StatefulSets, DaemonSets), Pods mit
// Zustand, Neustarts und Live-Werten aus kubectl top, Dienste, Knoten und die
// Warnungen des Clusters. Reiter wechseln mit Tab oder 1–5, n wählt den
// Namespace, c den Kontext (nur für sshTermy, die kubeconfig bleibt, wie sie
// ist). Was etwas verändert (skalieren, neu starten, zurückrollen, Pod
// löschen, Knoten sperren/leeren, Port weiterleiten), wird nur am Prompt
// eingefügt: erst ⏎ im Terminal führt es aus.

const (
	kbWorkloads = iota
	kbPods
	kbServices
	kbNodes
	kbEvents
	kbTabCount
)

func kbTabName(t int) string {
	return [...]string{i18n.T("Workloads"), "Pods", i18n.T("Dienste"), i18n.T("Knoten"), i18n.T("Warnungen")}[t]
}

type kubeState struct {
	sid     int
	host    string
	back    screen
	seq     int
	cl      kube.Cluster
	loaded  bool
	loading bool
	err     string
	at      time.Time

	ctx      string // gewählter Kontext ("" = aktueller der kubeconfig)
	tab      int
	sel, top [kbTabCount]int
	ns       string // "" = alle
	problems bool   // nur, was nicht in Ordnung ist

	// Pods eingeschränkt auf einen Workload oder Knoten (⏎ dort)
	onlyWL   *kube.Workload
	onlyNode string

	finding bool
	find    textinput.Model
	query   string
}

type kbListMsg struct {
	seq   int
	quiet bool
	cl    kube.Cluster
	err   error
}

type kbRefreshMsg struct{ seq int }

type kbDescribeMsg struct {
	seq   int
	title string
	text  string
	err   error
}

type kbAskMsg struct {
	sid  int
	name string
	text string
	err  error
}

// openKube: Kubernetes-Ansicht für den Tab öffnen.
func (a *App) openKube(s *session) tea.Cmd {
	if !a.containersOK(s) {
		a.flash(i18n.T("Kubernetes gibt es nur auf verbundenen Linux-Servern (SSH)"))
		return nil
	}
	d := &a.kb
	back := a.scr
	switch back {
	case scrKube:
		back = d.back
	case scrDocker: // aus der Container-Zentrale: Esc führt dorthin zurück, wo sie herkam
		back = a.dk.back
	}
	if d.sid != s.id {
		d.seq++
		find := newInput("", false)
		find.Placeholder = i18n.T("Name, Namespace, Image, Knoten")
		*d = kubeState{sid: s.id, seq: d.seq, find: find}
	}
	d.host, d.back = s.tabName(), back
	a.scr = scrKube
	return a.loadKube(s, false)
}

func (a *App) loadKube(s *session, quiet bool) tea.Cmd {
	d := &a.kb
	if d.loading {
		return nil
	}
	d.loading = true
	if !quiet {
		d.err = ""
	}
	seq, cl, run, script := d.seq, s.client, dkRun, kube.Script(d.ctx)
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		out, err := run(cl, ctx, script)
		return kbListMsg{seq: seq, quiet: quiet, cl: kube.Parse(out), err: err}
	}
}

func (a *App) leaveKube() {
	a.kb.seq++
	a.kb.loading = false
	a.scr = a.kb.back
	if a.scr == scrKube || a.scr == scrUnlock {
		a.scr = scrTerminal
	}
}

func (a *App) kbScheduleRefresh() tea.Cmd {
	seq := a.kb.seq
	return tea.Tick(15*time.Second, func(time.Time) tea.Msg { return kbRefreshMsg{seq: seq} })
}

func (a *App) kubeMsg(msg tea.Msg) (tea.Cmd, bool) {
	d := &a.kb
	switch m := msg.(type) {
	case kbListMsg:
		if m.seq != d.seq {
			return nil, true
		}
		d.loading = false
		if a.scr != scrKube || a.byID(d.sid) == nil {
			return nil, true
		}
		if m.err != nil && !m.cl.Done && len(m.cl.Pods) == 0 {
			if !m.quiet || !d.loaded {
				d.err = i18n.T("Kubernetes: ") + humanErr(m.err)
			}
			return a.kbScheduleRefresh(), true
		}
		d.err = ""
		d.cl, d.loaded, d.at = m.cl, true, time.Now()
		switch {
		case m.cl.None:
			d.err = i18n.T("Kein kubectl auf ") + d.host + i18n.T(" (gesucht: kubectl, k3s, microk8s, oc)")
		case len(m.cl.Errors) > 0 && len(m.cl.Pods) == 0 && len(m.cl.Workloads) == 0:
			d.err = strings.Join(m.cl.Errors, " · ") + kubeHint(m.cl.Errors)
		}
		if d.ns != "" && !containsStr(m.cl.Namespaces, d.ns) && m.cl.Scope == "" && len(m.cl.Namespaces) > 0 {
			d.ns = ""
		}
		return a.kbScheduleRefresh(), true
	case kbRefreshMsg:
		if m.seq != d.seq || a.scr != scrKube {
			return nil, true
		}
		if s := a.byID(d.sid); s != nil && s.state == stConnected {
			return a.loadKube(s, true), true
		}
		return nil, true
	case kbDescribeMsg:
		if m.seq != d.seq {
			return nil, true
		}
		if m.err != nil && strings.TrimSpace(m.text) == "" {
			a.flashErr(i18n.T("Beschreibung: ") + humanErr(m.err))
			return nil, true
		}
		a.modal = textModal(m.title, strings.Split(strings.TrimRight(m.text, "\n"), "\n"))
		return nil, true
	case kbAskMsg:
		s := a.byID(m.sid)
		if s == nil {
			return nil, true
		}
		if m.err != nil && strings.TrimSpace(m.text) == "" {
			a.flashErr("Kubernetes: " + humanErr(m.err))
			return nil, true
		}
		return a.diagnoseWith(s, m.text, fmt.Sprintf(i18n.T("Pod %s (Beschreibung und Logs)"), m.name)), true
	}
	return nil, false
}

// kubeHint: Tipp zu typischen Fehlern.
func kubeHint(errs []string) string {
	all := strings.ToLower(strings.Join(errs, " "))
	switch {
	case strings.Contains(all, "permission denied"):
		return i18n.T(" · Tipp: kubeconfig ist nicht lesbar; sudo ohne Passwort erlauben oder k3s mit --write-kubeconfig-mode 644")
	case strings.Contains(all, "connection refused"), strings.Contains(all, "localhost:8080"):
		return i18n.T(" · Tipp: keine kubeconfig gefunden; ~/.kube/config anlegen (KUBECONFIG aus .bashrc gilt hier nicht)")
	case strings.Contains(all, "forbidden"):
		return i18n.T(" · Tipp: dem Benutzer fehlen Rechte (RBAC)")
	}
	return ""
}

func containsStr(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------- Zeilen

func (a *App) kbMatch(parts ...string) bool {
	q := strings.ToLower(strings.TrimSpace(a.kb.query))
	if q == "" {
		return true
	}
	return strings.Contains(strings.ToLower(strings.Join(parts, " ")), q)
}

func (a *App) kbNSok(ns string) bool { return a.kb.ns == "" || ns == "" || ns == a.kb.ns }

// kbRows: Indizes der Einträge, die der Reiter gerade zeigt.
func (a *App) kbRows() []int {
	d := &a.kb
	c := &d.cl
	var out []int
	switch d.tab {
	case kbWorkloads:
		for i, w := range c.Workloads {
			if a.kbNSok(w.NS) && (!d.problems || !w.Healthy()) && a.kbMatch(w.Name, w.NS, w.Kind, strings.Join(w.Images, " ")) {
				out = append(out, i)
			}
		}
		sort.SliceStable(out, func(x, y int) bool {
			p, q := c.Workloads[out[x]], c.Workloads[out[y]]
			if p.Healthy() != q.Healthy() {
				return !p.Healthy()
			}
			if p.NS != q.NS {
				return p.NS < q.NS
			}
			return p.Name < q.Name
		})
	case kbPods:
		for i, p := range c.Pods {
			if !a.kbNSok(p.NS) || (d.problems && p.Problem() == "") {
				continue
			}
			if d.onlyWL != nil && !d.onlyWL.Owns(p) {
				continue
			}
			if d.onlyNode != "" && p.Node != d.onlyNode {
				continue
			}
			if a.kbMatch(p.Name, p.NS, p.Node, p.Status(), p.IP) {
				out = append(out, i)
			}
		}
		sort.SliceStable(out, func(x, y int) bool {
			p, q := c.Pods[out[x]], c.Pods[out[y]]
			pp, qp := p.Problem() != "", q.Problem() != ""
			if pp != qp {
				return pp
			}
			if p.Done() != q.Done() {
				return q.Done()
			}
			if p.NS != q.NS {
				return p.NS < q.NS
			}
			return p.Name < q.Name
		})
	case kbServices:
		for i, s := range c.Services {
			if a.kbNSok(s.NS) && !d.problems && a.kbMatch(s.Name, s.NS, s.Type, s.ClusterIP, s.External) {
				out = append(out, i)
			}
		}
	case kbNodes:
		for i, n := range c.Nodes {
			if (!d.problems || !n.Ready || n.Unschedulable) && a.kbMatch(n.Name, n.Roles, n.IP, n.Version) {
				out = append(out, i)
			}
		}
	case kbEvents:
		for i, e := range c.Events {
			if a.kbNSok(e.NS) && a.kbMatch(e.NS, e.Reason, e.Object, e.Message) {
				out = append(out, i)
			}
		}
	}
	return out
}

// kbCur: gewählter Eintrag im Reiter (-1 = keiner).
func (a *App) kbCur() int {
	rows := a.kbRows()
	d := &a.kb
	if len(rows) == 0 {
		return -1
	}
	d.sel[d.tab] = clamp(d.sel[d.tab], 0, len(rows)-1)
	return rows[d.sel[d.tab]]
}

func (a *App) kbMove(n int) {
	d := &a.kb
	d.sel[d.tab] = clamp(d.sel[d.tab]+n, 0, max(0, len(a.kbRows())-1))
}

func (a *App) kbSetTab(t int) {
	d := &a.kb
	d.tab = (t + kbTabCount) % kbTabCount
	if d.tab != kbPods {
		d.onlyWL, d.onlyNode = nil, ""
	}
}

func (a *App) kbBase() string { return a.kb.cl.Cmd(a.kb.ctx) }

// ---------------------------------------------------------------- Tasten

func (a *App) updateKube(msg tea.Msg) tea.Cmd {
	d := &a.kb
	if mw, ok := msg.(tea.MouseWheelMsg); ok {
		if mw.Button == tea.MouseWheelUp {
			a.kbMove(-3)
		} else if mw.Button == tea.MouseWheelDown {
			a.kbMove(3)
		}
		return nil
	}
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		if d.finding {
			var cmd tea.Cmd
			d.find, cmd = d.find.Update(msg)
			return cmd
		}
		return nil
	}
	key := k.String()
	if d.finding {
		switch key {
		case "esc":
			d.finding, d.query = false, ""
			d.find.SetValue("")
			d.find.Blur()
		case "enter", "down", "up":
			d.finding = false
			d.find.Blur()
		default:
			var cmd tea.Cmd
			d.find, cmd = d.find.Update(msg)
			d.query, d.sel[d.tab] = d.find.Value(), 0
			return cmd
		}
		return nil
	}
	s := a.byID(d.sid)
	if s == nil || s.state != stConnected {
		if key == "esc" || key == "q" {
			a.leaveKube()
			return nil
		}
		d.err = i18n.T("Der Tab ist geschlossen")
		return nil
	}
	switch key {
	case "esc", "q":
		switch {
		case d.query != "":
			d.query = ""
			d.find.SetValue("")
		case d.onlyWL != nil || d.onlyNode != "":
			from := kbWorkloads
			if d.onlyNode != "" {
				from = kbNodes
			}
			a.kbSetTab(from)
		default:
			a.leaveKube()
		}
		return nil
	case "/":
		d.finding = true
		return d.find.Focus()
	case "tab", "right":
		a.kbSetTab(d.tab + 1)
		return nil
	case "shift+tab", "left":
		a.kbSetTab(d.tab - 1)
		return nil
	case "1", "2", "3", "4", "5":
		a.kbSetTab(int(key[0] - '1'))
		return nil
	case "up":
		a.kbMove(-1)
	case "down":
		a.kbMove(1)
	case "pgup":
		a.kbMove(-10)
	case "pgdown":
		a.kbMove(10)
	case "home":
		d.sel[d.tab] = 0
	case "end":
		d.sel[d.tab] = max(0, len(a.kbRows())-1)
	case "ctrl+u":
		return a.loadKube(s, false)
	case "f":
		d.problems = !d.problems
		d.sel[d.tab] = 0
		if d.problems {
			a.flash(i18n.T("Nur Probleme"))
		}
	case "n":
		return a.kbPickNamespace()
	case "c":
		return a.kbPickContext(s)
	}
	if !d.loaded {
		return nil
	}
	i := a.kbCur()
	if i < 0 {
		return nil
	}
	switch d.tab {
	case kbWorkloads:
		return a.kbWorkloadKey(s, d.cl.Workloads[i], key)
	case kbPods:
		return a.kbPodKey(s, d.cl.Pods[i], key)
	case kbServices:
		return a.kbServiceKey(s, d.cl.Services[i], key)
	case kbNodes:
		return a.kbNodeKey(s, d.cl.Nodes[i], key)
	case kbEvents:
		return a.kbEventKey(s, d.cl.Events[i], key)
	}
	return nil
}

// kbInsert: Befehl am Prompt einfügen (nicht ausführen) und zum Terminal.
func (a *App) kbInsert(s *session, cmd string) tea.Cmd {
	a.leaveKube()
	return a.insertCommand(s, cmd)
}

// kbRunVisible: lesenden Befehl sichtbar im Terminal ausführen (Shell, Logs).
func (a *App) kbRunVisible(s *session, cmd string) tea.Cmd {
	a.leaveKube()
	s.panelFocus = false
	return a.sendCommand(s, cmd)
}

func (a *App) kbWorkloadKey(s *session, w kube.Workload, key string) tea.Cmd {
	d := &a.kb
	base := a.kbBase()
	switch key {
	case "enter":
		wl := w
		d.tab, d.onlyWL, d.onlyNode, d.sel[kbPods] = kbPods, &wl, "", 0
	case "l":
		a.flash(i18n.T("Logs laufen · Strg+C beendet"))
		return a.kbRunVisible(s, kube.WorkloadLogsCmd(base, w))
	case "w":
		return a.kbRunVisible(s, kube.StatusCmd(base, w))
	case "d":
		return a.kbDescribe(s, w.Kind, w.NS, w.Name)
	case "s":
		if w.Kind == "DaemonSet" {
			a.flash(i18n.T("Ein DaemonSet läuft auf jedem passenden Knoten, skalieren geht nicht"))
			return nil
		}
		return a.kbInsert(s, kube.ScaleCmd(base, w))
	case "R", "ctrl+r":
		return a.kbInsert(s, kube.RestartCmd(base, w))
	case "U":
		return a.kbInsert(s, kube.UndoCmd(base, w))
	case "e":
		return a.kbInsert(s, kube.EditCmd(base, w.Kind, w.NS, w.Name))
	}
	return nil
}

func (a *App) kbPodKey(s *session, p kube.Pod, key string) tea.Cmd {
	base := a.kbBase()
	switch key {
	case "enter":
		if p.Phase != "Running" {
			a.flash(i18n.T("Der Pod läuft nicht · d zeigt warum, k fragt die KI"))
			return nil
		}
		if len(p.Containers) > 1 {
			return a.kbPickContainer(s, p)
		}
		return a.kbRunVisible(s, kube.ExecCmd(base, p, ""))
	case "l":
		a.flash(i18n.T("Logs laufen · Strg+C beendet"))
		return a.kbRunVisible(s, kube.LogsCmd(base, p))
	case "d":
		return a.kbDescribe(s, "pod", p.NS, p.Name)
	case "k", "ctrl+k":
		return a.kbAsk(s, p)
	case "R", "ctrl+r":
		return a.kbInsert(s, kube.DeletePodCmd(base, p))
	case "p":
		return a.kbInsert(s, kube.PodPortForwardCmd(base, p))
	case "e":
		return a.kbInsert(s, kube.EditCmd(base, "pod", p.NS, p.Name))
	}
	return nil
}

func (a *App) kbServiceKey(s *session, sv kube.Service, key string) tea.Cmd {
	base := a.kbBase()
	switch key {
	case "enter", "p":
		a.flash(i18n.T("Der Port öffnet sich auf dem Server · F4 holt ihn per Tunnel auf diesen Rechner"))
		return a.kbInsert(s, kube.PortForwardCmd(base, sv))
	case "d":
		return a.kbDescribe(s, "service", sv.NS, sv.Name)
	case "e":
		return a.kbInsert(s, kube.EditCmd(base, "service", sv.NS, sv.Name))
	}
	return nil
}

func (a *App) kbNodeKey(s *session, n kube.Node, key string) tea.Cmd {
	d := &a.kb
	base := a.kbBase()
	switch key {
	case "enter":
		d.tab, d.onlyWL, d.onlyNode, d.sel[kbPods] = kbPods, nil, n.Name, 0
	case "d":
		return a.kbDescribe(s, "node", "", n.Name)
	case "o":
		return a.kbInsert(s, kube.CordonCmd(base, n))
	case "D":
		return a.kbInsert(s, kube.DrainCmd(base, n))
	}
	return nil
}

func (a *App) kbEventKey(s *session, e kube.Event, key string) tea.Cmd {
	d := &a.kb
	kind, name, _ := strings.Cut(e.Object, "/")
	switch key {
	case "enter":
		if strings.EqualFold(kind, "Pod") {
			d.query = name
			d.find.SetValue(name)
			d.tab, d.onlyWL, d.onlyNode, d.sel[kbPods] = kbPods, nil, "", 0
			return nil
		}
		return a.kbDescribe(s, kind, e.NS, name)
	case "d":
		return a.kbDescribe(s, kind, e.NS, name)
	}
	return nil
}

// kbDescribe: kubectl describe über die Exec-Sitzung, Ergebnis im Textfenster.
func (a *App) kbDescribe(s *session, kind, ns, name string) tea.Cmd {
	d := &a.kb
	if strings.EqualFold(kind, "secret") {
		a.flash(i18n.T("Secrets zeigt sshTermy nicht"))
		return nil
	}
	seq, cl, run := d.seq, s.client, dkRun
	script := d.cl.DescribeScript(d.ctx, kind, ns, name)
	title := "describe " + strings.ToLower(kind) + " " + name
	if ns != "" {
		title += " · " + ns
	}
	a.flash(i18n.T("Lese Beschreibung …"))
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		out, err := run(cl, ctx, script)
		return kbDescribeMsg{seq: seq, title: title, text: out, err: err}
	}
}

// kbAsk: Beschreibung und Logs eines Pods an die KI.
func (a *App) kbAsk(s *session, p kube.Pod) tea.Cmd {
	if !a.st.LLM().SendScreen {
		a.flash(i18n.T("Terminal-Inhalt an die KI ist in den KI-Einstellungen ausgeschaltet"))
		return nil
	}
	d := &a.kb
	a.flash(fmt.Sprintf(i18n.T("Hole Beschreibung und Logs von %s …"), p.Name))
	sid, cl, run, script := s.id, s.client, dkRun, d.cl.LogsScript(d.ctx, p, 150)
	a.leaveKube()
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		defer cancel()
		out, err := run(cl, ctx, script)
		return kbAskMsg{sid: sid, name: p.Name, text: out, err: err}
	}
}

// ---------------------------------------------------------------- Auswahl

func (a *App) kbPickNamespace() tea.Cmd {
	d := &a.kb
	if d.cl.Scope != "" {
		a.flash(fmt.Sprintf(i18n.T("Lesbar ist nur der Namespace %s"), d.cl.Scope))
		return nil
	}
	count := map[string]int{}
	bad := map[string]int{}
	for _, p := range d.cl.Pods {
		count[p.NS]++
		if p.Problem() != "" {
			bad[p.NS]++
		}
	}
	items := []pickItem{{value: "", label: i18n.T("Alle Namespaces"), hint: plural(len(d.cl.Pods), "Pod", "Pods")}}
	for _, ns := range d.cl.Namespaces {
		h := plural(count[ns], "Pod", "Pods")
		if bad[ns] > 0 {
			h += fmt.Sprintf(i18n.T(" · %d mit Problem"), bad[ns])
		}
		items = append(items, pickItem{value: ns, label: ns, hint: h})
	}
	return a.openPicker(newPicker(i18n.T("Namespace"), i18n.T("Namespace suchen …"), items, d.ns, func(it pickItem) tea.Cmd {
		d.ns = it.value
		d.sel = [kbTabCount]int{}
		return nil
	}))
}

func (a *App) kbPickContext(s *session) tea.Cmd {
	d := &a.kb
	if len(d.cl.Contexts) < 2 {
		a.flash(i18n.T("Die kubeconfig auf dem Server kennt nur einen Kontext"))
		return nil
	}
	var items []pickItem
	cur := d.ctx
	if cur == "" {
		cur = d.cl.Context
	}
	for _, c := range d.cl.Contexts {
		it := pickItem{value: c, label: c}
		if !kube.ValidContext(c) {
			it.disabled = i18n.T("Name mit Sonderzeichen")
		}
		items = append(items, it)
	}
	return a.openPicker(newPicker(i18n.T("Kontext (nur für sshTermy, die kubeconfig bleibt)"), i18n.T("Kontext suchen …"), items, cur, func(it pickItem) tea.Cmd {
		if it.value == cur {
			return nil
		}
		d.ctx, d.ns, d.sel, d.onlyWL, d.onlyNode = it.value, "", [kbTabCount]int{}, nil, ""
		d.seq++
		d.loading, d.loaded = false, false
		d.cl = kube.Cluster{}
		return a.loadKube(s, false)
	}))
}

func (a *App) kbPickContainer(s *session, p kube.Pod) tea.Cmd {
	var items []pickItem
	for _, c := range p.Containers {
		items = append(items, pickItem{value: c, label: c})
	}
	base := a.kbBase()
	return a.openPicker(newPicker(fmt.Sprintf(i18n.T("Shell in %s: welcher Container?"), p.Name), "", items, "", func(it pickItem) tea.Cmd {
		return a.kbRunVisible(s, kube.ExecCmd(base, p, it.value))
	}))
}
