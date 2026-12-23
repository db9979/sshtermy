package kube

import (
	"os"
	"strings"
	"testing"
	"time"
)

// testdata/cluster.txt ist die echte Ausgabe von Script gegen einen
// kube-apiserver 1.38 (envtest) mit erfundenen Objekten: zwei Deployments,
// ein DaemonSet, zwei Pods (einer in CrashLoopBackOff), drei Dienste, zwei
// Knoten (einer nicht bereit) und eine Warnung mit „|“ in der Meldung.
func fixture(t *testing.T) Cluster {
	t.Helper()
	b, err := os.ReadFile("testdata/cluster.txt")
	if err != nil {
		t.Fatal(err)
	}
	return Parse(string(b))
}

func TestParseCluster(t *testing.T) {
	c := fixture(t)
	if !c.Done || c.Tool != "kubectl" || c.Context != "prod" || len(c.Contexts) != 2 || len(c.Namespaces) != 5 {
		t.Fatalf("%+v", c)
	}
	if len(c.Workloads) != 3 || len(c.Pods) != 2 || len(c.Services) != 3 || len(c.Nodes) != 2 || len(c.Events) != 1 {
		t.Fatalf("Anzahl: %d %d %d %d %d", len(c.Workloads), len(c.Pods), len(c.Services), len(c.Nodes), len(c.Events))
	}
	api := c.Workloads[0]
	if api.Name != "api" || api.Desired != 2 || api.Ready != 1 || api.Healthy() || api.Selector["app"] != "api" || api.SelectorString() != "app=api" {
		t.Fatalf("api: %+v", api)
	}
	if ds := c.Workloads[2]; ds.Kind != "DaemonSet" || ds.NS != "kube-system" || !ds.Healthy() {
		t.Fatalf("ds: %+v", ds)
	}
	crash, web := c.Pods[0], c.Pods[1]
	if crash.Problem() != "CrashLoopBackOff" || crash.Status() != "CrashLoopBackOff" || crash.Restarts != 7 || crash.Ready != 0 || crash.Total != 1 {
		t.Fatalf("crash: %+v", crash)
	}
	if web.Problem() != "" || web.Ready != 2 || web.Total != 2 || web.Restarts != 1 || len(web.Containers) != 2 || web.Node != "node1" {
		t.Fatalf("web: %+v", web)
	}
	if k, n := web.Workload(); k != "Deployment" || n != "web" || !c.Workloads[1].Owns(web) || c.Workloads[0].Owns(web) {
		t.Fatalf("Besitzer: %s %s", k, n)
	}
	if s := c.Services[1]; s.Name != "api" || s.Type != "NodePort" || len(s.Ports) != 1 || s.Ports[0].String() != "8080:30080" {
		t.Fatalf("svc: %+v", s)
	}
	if n := c.Nodes[0]; !n.Ready || n.Roles != "control-plane" || n.IP != "10.1.0.11" || n.CPU != "8" || n.CPUPct != -1 {
		t.Fatalf("node1: %+v", n)
	}
	if n := c.Nodes[1]; n.Ready || n.Roles != "" {
		t.Fatalf("node2: %+v", n)
	}
	e := c.Events[0]
	if e.Count != 14 || e.Object != "Pod/api-5d4b8-xyz12" || !strings.HasSuffix(e.Message, "| with pipe") || e.At.IsZero() {
		t.Fatalf("event: %+v", e)
	}
	if p, n, w := c.Problems(); p != 1 || n != 1 || w != 1 {
		t.Fatalf("Probleme %d %d %d", p, n, w)
	}
}

func TestParseScopeTopAndErrors(t *testing.T) {
	out := "@tool sudo -n k3s kubectl\n@ctx default\n@scope team-a\n" +
		"P|team-a|job-1|Succeeded|false|0|n1||2026-12-23T10:00:00Z|Job|job||Completed||c|\n" +
		"P|team-a|evicted|Failed|||n1||2026-12-23T10:00:00Z|ReplicaSet|x-1|||Evicted|c|\n" +
		"P|team-a|gone|Running|true|0|n1||2026-12-23T10:00:00Z||||||c|2026-12-23T11:00:00Z\n" +
		"TP|team-a|job-1|3m|12Mi\n" +
		"TN|n1|250m|6%|2Gi|25%\nO|n1|True|true|v1|1.2.3.4|2|4Gi|2026-12-23T10:00:00Z|Debian\n" +
		"@err events|Error from server (Forbidden): events is forbidden\n@done\n"
	c := Parse(out)
	if c.Scope != "team-a" || c.Tool != "sudo -n k3s kubectl" || len(c.Errors) != 1 || !c.Metrics {
		t.Fatalf("%+v", c)
	}
	if c.Pods[0].Problem() != "" || !c.Pods[0].Done() || c.Pods[0].Status() != "Completed" || c.Pods[0].CPU != "3m" {
		t.Fatalf("job: %+v", c.Pods[0])
	}
	if c.Pods[1].Problem() != "Evicted" || c.Pods[2].Status() != "Terminating" {
		t.Fatalf("%q %q", c.Pods[1].Problem(), c.Pods[2].Status())
	}
	if n := c.Nodes[0]; n.CPUPct != 6 || n.MemPct != 25 || !n.Unschedulable {
		t.Fatalf("node: %+v", n)
	}
	if got := c.Cmd("prod"); got != "sudo k3s kubectl --context prod" {
		t.Fatal(got)
	}
	if got := CordonCmd("kubectl", c.Nodes[0]); got != "kubectl uncordon n1" {
		t.Fatal(got)
	}
}

func TestCommands(t *testing.T) {
	c := fixture(t)
	api, ds := c.Workloads[0], c.Workloads[2]
	web := c.Pods[1]
	for got, want := range map[string]string{
		ScaleCmd("kubectl", api):                          "kubectl scale -n shop deployment/api --replicas=2",
		RestartCmd("kubectl", ds):                         "kubectl rollout restart -n kube-system daemonset/agent",
		UndoCmd("kubectl", api):                           "kubectl rollout undo -n shop deployment/api",
		WorkloadLogsCmd("kubectl", api):                   "kubectl logs -f --tail 100 --all-containers --prefix --max-log-requests 20 -n shop -l app=api",
		LogsCmd("kubectl", web):                           "kubectl logs -f --tail 200 --all-containers --prefix -n shop web-7f9c6d-abcde",
		ExecCmd("kubectl", web, "sidecar"):                "kubectl exec -it -n shop web-7f9c6d-abcde -c sidecar -- sh -c 'command -v bash >/dev/null && exec bash || exec sh'",
		DeletePodCmd("kubectl", web):                      "kubectl delete pod -n shop web-7f9c6d-abcde",
		PortForwardCmd("kubectl", c.Services[2]):          "kubectl port-forward -n shop svc/web 8080:80",
		DrainCmd("kubectl", c.Nodes[1]):                   "kubectl drain node2 --ignore-daemonsets --delete-emptydir-data",
		EditCmd("kubectl", "Deployment", "shop", "api"):   "kubectl edit -n shop deployment/api",
		c.DescribeScript("staging", "pod", "shop", "x y"): "kubectl --context=staging --request-timeout=15s describe pod -n shop 'x y' 2>&1",
	} {
		if got != want {
			t.Errorf("\n got %s\nwant %s", got, want)
		}
	}
	if s := c.LogsScript("", c.Pods[0], 50); !strings.Contains(s, "--previous") || !strings.Contains(s, "describe pod") {
		t.Fatal(s)
	}
	if s := c.LogsScript("", web, 50); !strings.Contains(s, "--previous") {
		t.Fatal("web hat einen Neustart, --previous fehlt")
	}
}

func TestScriptContext(t *testing.T) {
	if !strings.HasPrefix(Script("prod-eu"), "C='--context=prod-eu'\n") {
		t.Fatal(Script("prod-eu")[:40])
	}
	// gefährliche Namen landen nie im Skript
	if s := Script("x'; rm -rf / #"); !strings.HasPrefix(s, "C=''\n") {
		t.Fatal(s[:40])
	}
	for _, bad := range []string{"delete", "apply", "scale", "rollout", "drain", "cordon", "edit", "exec", "port-forward", "patch"} {
		if strings.Contains(Script(""), " "+bad+" ") {
			t.Errorf("Skript enthält %q, soll nur lesen", bad)
		}
	}
}

func TestAge(t *testing.T) {
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	for d, want := range map[time.Duration]string{30 * time.Second: "30s", 5 * time.Minute: "5m", 30 * time.Hour: "30h", 72 * time.Hour: "3d", 800 * 24 * time.Hour: "2y"} {
		if got := Age(now.Add(-d), now); got != want {
			t.Errorf("%v: %s, want %s", d, got, want)
		}
	}
}
