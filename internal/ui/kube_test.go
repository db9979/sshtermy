package ui

import (
	"context"
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/sshx"
)

// kbTestApp: Kubernetes-Ansicht mit der echten Skript-Ausgabe aus
// internal/kube/testdata (envtest-Cluster), ohne Server.
func kbTestApp(t *testing.T) (*App, *session, *syncBuf, *[]string) {
	t.Helper()
	fix, err := os.ReadFile("../kube/testdata/cluster.txt")
	if err != nil {
		t.Fatal(err)
	}
	a := dangerApp(t)
	a.w, a.h = 170, 40
	s, out := typedSession(domain.Connection{Alias: "k8s01"}, "$ ", "")
	s.client = &sshx.Client{}
	a.sessions = []*session{s}
	var scripts []string
	old := dkRun
	t.Cleanup(func() { dkRun = old })
	dkRun = func(_ *sshx.Client, _ context.Context, script string) (string, error) {
		scripts = append(scripts, script)
		if strings.Contains(script, " describe ") && !strings.Contains(script, "jsonpath") {
			return "Name: api-5d4b8-xyz12\nEvents:\n  Warning  BackOff  kubelet  Back-off restarting\n", nil
		}
		return string(fix), nil
	}
	cmd := a.openKube(s)
	if a.scr != scrKube || cmd == nil {
		t.Fatalf("nicht geöffnet: %v", a.scr)
	}
	a.kubeMsg(cmd())
	if !a.kb.loaded {
		t.Fatalf("nicht geladen: %q", a.kb.err)
	}
	return a, s, out, &scripts
}

func kbKey(a *App, key string) tea.Cmd {
	var k tea.KeyPressMsg
	switch key {
	case "enter":
		k = tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		k = tea.KeyPressMsg{Code: tea.KeyEscape}
	case "down":
		k = tea.KeyPressMsg{Code: tea.KeyDown}
	case "tab":
		k = tea.KeyPressMsg{Code: tea.KeyTab}
	default:
		r := []rune(key)[0]
		k = tea.KeyPressMsg{Code: r, Text: key}
	}
	return a.updateKube(k)
}

func TestKubeViewTabs(t *testing.T) {
	a, _, _, _ := kbTestApp(t)
	v := ansi.Strip(a.viewKube())
	for _, want := range []string{"Kubernetes", "prod", "1/2", "Workloads 3 · 1 ▲", "Pods 2 · 1 ▲", "Warnungen 1", "api", "web", "agent"} {
		if !strings.Contains(v, want) {
			t.Errorf("Workloads ohne %q:\n%s", want, v)
		}
	}
	// kaputtes Deployment steht oben
	if i := a.kbCur(); a.kb.cl.Workloads[i].Name != "api" {
		t.Fatalf("oben: %s", a.kb.cl.Workloads[i].Name)
	}
	kbKey(a, "2")
	v = ansi.Strip(a.viewKube())
	if !strings.Contains(v, "CrashLoopBackOff") || !strings.Contains(v, "node2") {
		t.Fatalf("Pods:\n%s", v)
	}
	kbKey(a, "4")
	if v = ansi.Strip(a.viewKube()); !strings.Contains(v, "nicht bereit") || !strings.Contains(v, "control-plane") || !strings.Contains(v, "31.3 Gi") {
		t.Fatalf("Knoten:\n%s", v)
	}
	kbKey(a, "5")
	if v = ansi.Strip(a.viewKube()); !strings.Contains(v, "BackOff") || !strings.Contains(v, "14×") {
		t.Fatalf("Warnungen:\n%s", v)
	}
	// f: nur Probleme, auf den Knoten bleibt node2
	kbKey(a, "4")
	kbKey(a, "f")
	if rows := a.kbRows(); len(rows) != 1 || a.kb.cl.Nodes[rows[0]].Name != "node2" {
		t.Fatalf("nur Probleme: %v", rows)
	}
	// Klein: 80 Spalten bricht nicht
	a.w = 80
	for tab := 0; tab < kbTabCount; tab++ {
		a.kbSetTab(tab)
		for _, l := range strings.Split(a.viewKube(), "\n") {
			if ansi.StringWidth(l) > 78 {
				t.Fatalf("Reiter %d zu breit: %q", tab, ansi.Strip(l))
			}
		}
	}
}

func TestKubeDrillDownAndActions(t *testing.T) {
	a, _, out, _ := kbTestApp(t)
	for r, i := range a.kbRows() {
		if a.kb.cl.Workloads[i].Name == "web" {
			a.kb.sel[kbWorkloads] = r
		}
	}
	kbKey(a, "enter")
	if a.kb.tab != kbPods || len(a.kbRows()) != 1 || !strings.Contains(ansi.Strip(a.viewKube()), "Pods von Deployment web") {
		t.Fatalf("Drill-down: tab %d rows %v", a.kb.tab, a.kbRows())
	}
	// ⏎ auf einem Pod mit zwei Containern fragt nach dem Container
	kbKey(a, "enter")
	if a.pick == nil || len(a.pick.items) != 2 {
		t.Fatal("keine Container-Auswahl")
	}
	a.pick = nil
	// Esc zeigt wieder alle Pods des Clusters … und dann die Workloads
	kbKey(a, "esc")
	if a.kb.tab != kbWorkloads || a.scr != scrKube {
		t.Fatalf("Esc: tab %d scr %v", a.kb.tab, a.scr)
	}
	// R fügt rollout restart ein, ohne es auszuführen
	a.kb.sel[kbWorkloads] = 0
	kbKey(a, "R")
	if !out.has("kubectl rollout restart -n shop deployment/api") || strings.Contains(out.String(), "\r") || a.scr != scrTerminal {
		t.Fatalf("eingefügt: %q (scr %v)", out.String(), a.scr)
	}
	// d liest describe über die eigene Exec-Sitzung
	a2, _, _, scripts2 := kbTestApp(t)
	kbKey(a2, "2")
	cmd := kbKey(a2, "d")
	a2.kubeMsg(cmd())
	if a2.modal == nil || !strings.Contains(strings.Join(a2.modal.lines, "\n"), "BackOff") {
		t.Fatalf("describe: %+v", a2.modal)
	}
	if last := (*scripts2)[len(*scripts2)-1]; !strings.Contains(last, "describe pod -n shop api-5d4b8-xyz12") {
		t.Fatal(last)
	}
}

func TestKubeContextSwitch(t *testing.T) {
	a, _, out, scripts := kbTestApp(t)
	kbKey(a, "c")
	if a.pick == nil || len(a.pick.items) != 2 {
		t.Fatal("keine Kontext-Auswahl")
	}
	cmd := a.pick.onPick(pickItem{value: "staging", label: "staging"})
	if cmd == nil || a.kb.ctx != "staging" || a.kb.loaded {
		t.Fatal("Kontext nicht gewechselt")
	}
	a.kubeMsg(cmd())
	if last := (*scripts)[len(*scripts)-1]; !strings.HasPrefix(last, "C='--context=staging'") {
		t.Fatal(last[:40])
	}
	if !strings.Contains(ansi.Strip(a.viewKube()), "Kontext staging") {
		t.Fatal(ansi.Strip(a.viewKube()))
	}
	// Befehle tragen den Kontext mit
	kbKey(a, "s")
	if !out.has("kubectl --context staging scale -n shop deployment/api --replicas=2") || strings.Contains(out.String(), "\r") {
		t.Fatalf("eingefügt: %q", out.String())
	}
}

func TestKubeNoKubectl(t *testing.T) {
	a := dangerApp(t)
	s, _ := typedSession(domain.Connection{Alias: "plain"}, "$ ", "")
	s.client = &sshx.Client{}
	a.sessions = []*session{s}
	old := dkRun
	t.Cleanup(func() { dkRun = old })
	dkRun = func(*sshx.Client, context.Context, string) (string, error) { return "@none\n@done\n", nil }
	a.kubeMsg(a.openKube(s)())
	if !strings.Contains(a.kb.err, "Kein kubectl") {
		t.Fatal(a.kb.err)
	}
	kbKey(a, "esc")
	if a.scr != scrTerminal {
		t.Fatal(a.scr)
	}
}
