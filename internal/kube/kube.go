// Package kube liest den Zustand eines Kubernetes-Clusters über kubectl auf
// einem Server und baut die Befehle, mit denen man dort etwas tut.
//
// Abgefragt wird mit einem nur lesenden sh-Skript über eine eigene
// Exec-Sitzung (kubectl get, top, config). Gefunden wird kubectl, k3s
// kubectl, microk8s kubectl oder oc. Kann der Benutzer die kubeconfig nicht
// lesen (k3s: /etc/rancher/k3s/k3s.yaml gehört root) und darf er sudo ohne
// Passwort, nimmt das Skript sudo -n. Darf der Benutzer keine Namespaces
// auflisten, liest es nur den Namespace des Kontexts.
//
// Was etwas verändert (scale, rollout restart, delete, cordon, drain …),
// baut dieses Paket nur als Befehlstext: die Oberfläche fügt ihn am Prompt
// ein, erst ⏎ im Terminal führt ihn aus.
package kube

import (
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Zeilen des Skripts (Felder mit | getrennt):
//
//	@tool <befehl>            gefundenes kubectl (mit sudo -n davor)
//	@ctx <name>               aktueller Kontext
//	@scope <namespace>        nur dieser Namespace lesbar
//	@none                     kein kubectl gefunden
//	@err <teil>|<meldung>     ein Teil ließ sich nicht lesen
//	X|kontext
//	N|name|phase
//	W|art|ns|name|soll|bereit|aktuell|verfügbar|images|erstellt|selector
//	D|ns|name|soll|bereit|aktuell|verfügbar|images|erstellt|selector (DaemonSet)
//	P|ns|name|phase|bereit…|neustarts…|knoten|ip|erstellt|besitzerart|besitzer|wartet|beendet|grund|container|löschen
//	S|ns|name|typ|cluster-ip|ports|extern
//	O|name|ready|unschedulable|version|ip|cpu|ram|erstellt|os
//	R|name|rollen
//	TN|name|cpu|cpu%|ram|ram%
//	TP|ns|name|cpu|ram
//	E|ns|grund|art/name|zuletzt|eventTime|anzahl|meldung
const scriptBody = `
K=""
for t in kubectl k3s microk8s oc; do
  command -v $t >/dev/null 2>&1 || continue
  case $t in k3s|microk8s) K="$t kubectl";; *) K=$t;; esac
  break
done
if [ -z "$K" ]; then echo "@none"; echo "@done"; exit 0; fi
SUDO=""
k() { $SUDO $K $C --request-timeout=10s "$@"; }
probe='{range .items[*]}N|{.metadata.name}|{.status.phase}{"\n"}{end}'
out=$(k get ns -o jsonpath="$probe" 2>&1); rc=$?
if [ $rc -ne 0 ] && ! printf '%s' "$out" | grep -qi forbidden && command -v sudo >/dev/null 2>&1 && sudo -n true 2>/dev/null; then
  out2=$(sudo -n $K $C --request-timeout=10s get ns -o jsonpath="$probe" 2>&1) && { out=$out2; rc=0; SUDO="sudo -n"; }
fi
echo "@tool $SUDO $K"
$SUDO $K config get-contexts -o name 2>/dev/null | awk 'NF { print "X|" $0 }'
echo "@ctx $($SUDO $K $C config current-context 2>/dev/null)"
A="-A"
if [ $rc -eq 0 ]; then
  printf '%s\n' "$out"
elif printf '%s' "$out" | grep -qi forbidden; then
  ns=$($SUDO $K $C config view --minify -o 'jsonpath={..namespace}' 2>/dev/null)
  [ -n "$ns" ] || ns=default
  A="-n $ns"
  echo "@scope $ns"
else
  echo "@err cluster|$(printf '%s' "$out" | tail -n 1)"
  echo "@done"
  exit 0
fi
sec() {
  tag=$1; shift
  o=$(k "$@" 2>&1)
  if [ $? -eq 0 ]; then printf '%s\n' "$o"; else echo "@err $tag|$(printf '%s' "$o" | tail -n 1)"; fi
}
sec workloads get deployments,statefulsets $A -o jsonpath='{range .items[*]}W|{.kind}|{.metadata.namespace}|{.metadata.name}|{.spec.replicas}|{.status.readyReplicas}|{.status.updatedReplicas}|{.status.availableReplicas}|{.spec.template.spec.containers[*].image}|{.metadata.creationTimestamp}|{.spec.selector.matchLabels}{"\n"}{end}'
sec daemonsets get daemonsets $A -o jsonpath='{range .items[*]}D|{.metadata.namespace}|{.metadata.name}|{.status.desiredNumberScheduled}|{.status.numberReady}|{.status.updatedNumberScheduled}|{.status.numberAvailable}|{.spec.template.spec.containers[*].image}|{.metadata.creationTimestamp}|{.spec.selector.matchLabels}{"\n"}{end}'
sec pods get pods $A -o jsonpath='{range .items[*]}P|{.metadata.namespace}|{.metadata.name}|{.status.phase}|{.status.containerStatuses[*].ready}|{.status.containerStatuses[*].restartCount}|{.spec.nodeName}|{.status.podIP}|{.metadata.creationTimestamp}|{.metadata.ownerReferences[0].kind}|{.metadata.ownerReferences[0].name}|{.status.containerStatuses[*].state.waiting.reason}|{.status.containerStatuses[*].state.terminated.reason}|{.status.reason}|{.spec.containers[*].name}|{.metadata.deletionTimestamp}{"\n"}{end}'
sec services get services $A -o jsonpath='{range .items[*]}S|{.metadata.namespace}|{.metadata.name}|{.spec.type}|{.spec.clusterIP}|{range .spec.ports[*]}{.port}:{.nodePort}/{.protocol} {end}|{.status.loadBalancer.ingress[*].ip}{.status.loadBalancer.ingress[*].hostname}{"\n"}{end}'
if [ "$A" = "-A" ]; then
  sec nodes get nodes -o jsonpath='{range .items[*]}O|{.metadata.name}|{.status.conditions[?(@.type=="Ready")].status}|{.spec.unschedulable}|{.status.nodeInfo.kubeletVersion}|{.status.addresses[?(@.type=="InternalIP")].address}|{.status.capacity.cpu}|{.status.capacity.memory}|{.metadata.creationTimestamp}|{.status.nodeInfo.osImage}{"\n"}{end}'
  k get nodes --no-headers 2>/dev/null | awk 'NF { print "R|" $1 "|" $3 }'
  k top nodes --no-headers 2>/dev/null | awk 'NF { print "TN|" $1 "|" $2 "|" $3 "|" $4 "|" $5 }'
  k top pods -A --no-headers 2>/dev/null | awk 'NF { print "TP|" $1 "|" $2 "|" $3 "|" $4 }'
else
  k top pods $A --no-headers 2>/dev/null | awk -v ns="${A#-n }" 'NF { print "TP|" ns "|" $1 "|" $2 "|" $3 }'
fi
sec events get events $A --field-selector type=Warning -o jsonpath='{range .items[*]}E|{.metadata.namespace}|{.reason}|{.involvedObject.kind}/{.involvedObject.name}|{.lastTimestamp}|{.eventTime}|{.count}|{.message}{"\n"}{end}'
echo "@done"
`

var safeCtx = regexp.MustCompile(`^[A-Za-z0-9_.:@/-]{1,200}$`)

// ValidContext: darf der Name als --context in ein Skript?
func ValidContext(name string) bool { return safeCtx.MatchString(name) }

// Script: Abfrage für den Kontext ctx ("" = aktueller Kontext der kubeconfig).
func Script(ctx string) string {
	c := ""
	if ctx != "" && ValidContext(ctx) {
		c = "--context=" + ctx
	}
	return "C='" + c + "'\n" + scriptBody
}

// Workload: Deployment, StatefulSet oder DaemonSet.
type Workload struct {
	Kind, NS, Name                     string
	Desired, Ready, Updated, Available int
	Images                             []string
	Created                            time.Time
	Selector                           map[string]string
}

// Pod: ein Pod mit seinen Containern.
type Pod struct {
	NS, Name, Phase      string
	Ready, Total         int
	Restarts             int
	Node, IP             string
	Created              time.Time
	OwnerKind, OwnerName string
	Waiting, Terminated  []string // Gründe je Container (CrashLoopBackOff, OOMKilled …)
	Reason               string   // Evicted …
	Containers           []string
	Deleting             bool
	CPU, Mem             string // aus kubectl top ("" = unbekannt)
}

// Service: ein Dienst.
type Service struct {
	NS, Name, Type, ClusterIP string
	Ports                     []Port
	External                  string
}

// Port eines Dienstes.
type Port struct {
	Port, NodePort int
	Proto          string
}

func (p Port) String() string {
	s := strconv.Itoa(p.Port)
	if p.NodePort > 0 {
		s += ":" + strconv.Itoa(p.NodePort)
	}
	if p.Proto != "" && p.Proto != "TCP" {
		s += "/" + p.Proto
	}
	return s
}

// Node: ein Knoten.
type Node struct {
	Name          string
	Ready         bool
	Unschedulable bool
	Roles         string
	Version, IP   string
	CPU, Mem      string // Kapazität
	Created       time.Time
	OS            string
	UseCPU        string // aus kubectl top: „250m“
	CPUPct        int    // -1 = unbekannt
	UseMem        string
	MemPct        int
}

// Event: eine Warnung des Clusters.
type Event struct {
	NS, Reason, Object, Message string
	At                          time.Time
	Count                       int
}

// Cluster: alles, was das Skript gemeldet hat.
type Cluster struct {
	Tool       string // „kubectl“, „sudo -n k3s kubectl“ …
	None       bool   // kein kubectl auf dem Server
	Context    string
	Contexts   []string
	Scope      string // nur dieser Namespace lesbar ("" = alle)
	Namespaces []string
	Workloads  []Workload
	Pods       []Pod
	Services   []Service
	Nodes      []Node
	Events     []Event
	Errors     []string
	Metrics    bool // kubectl top lieferte Werte
	Done       bool
}

func atoi(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

func when(s string) time.Time {
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(s))
	if err != nil {
		return time.Time{}
	}
	return t
}

func words(s string) []string { return strings.Fields(s) }

func selector(s string) map[string]string {
	s = strings.TrimSpace(s)
	if s == "" || s[0] != '{' {
		return nil
	}
	m := map[string]string{}
	if json.Unmarshal([]byte(s), &m) != nil {
		return nil
	}
	return m
}

func ports(s string) []Port {
	var out []Port
	for _, f := range strings.Fields(s) {
		// „80:30080/TCP“ oder „80:/TCP“
		pp, proto, _ := strings.Cut(f, "/")
		port, node, _ := strings.Cut(pp, ":")
		p := Port{Port: atoi(port), NodePort: atoi(node), Proto: proto}
		if p.Port > 0 {
			out = append(out, p)
		}
	}
	return out
}

// Parse liest die Ausgabe von Script.
func Parse(out string) Cluster {
	var c Cluster
	roles := map[string]string{}
	type top struct {
		cpu, cpuPct, mem, memPct string
	}
	ntop := map[string]top{}
	ptop := map[string][2]string{}
	for _, l := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
		l = strings.TrimRight(l, " \t")
		switch {
		case strings.TrimSpace(l) == "":
			continue
		case l == "@done":
			c.Done = true
			continue
		case l == "@none":
			c.None = true
			continue
		case strings.HasPrefix(l, "@tool "):
			c.Tool = strings.TrimSpace(l[6:])
			continue
		case strings.HasPrefix(l, "@ctx"):
			c.Context = strings.TrimSpace(strings.TrimPrefix(l, "@ctx"))
			continue
		case strings.HasPrefix(l, "@scope "):
			c.Scope = strings.TrimSpace(l[7:])
			continue
		case strings.HasPrefix(l, "@err "):
			part, msg, _ := strings.Cut(l[5:], "|")
			c.Errors = append(c.Errors, part+": "+strings.TrimSpace(msg))
			continue
		}
		f := strings.Split(l, "|")
		switch f[0] {
		case "X":
			if len(f) >= 2 && strings.TrimSpace(f[1]) != "" {
				c.Contexts = append(c.Contexts, strings.TrimSpace(f[1]))
			}
		case "N":
			if len(f) >= 2 && f[1] != "" {
				c.Namespaces = append(c.Namespaces, f[1])
			}
		case "W":
			if len(f) < 11 {
				continue
			}
			c.Workloads = append(c.Workloads, Workload{Kind: f[1], NS: f[2], Name: f[3], Desired: atoi(f[4]), Ready: atoi(f[5]),
				Updated: atoi(f[6]), Available: atoi(f[7]), Images: words(f[8]), Created: when(f[9]), Selector: selector(strings.Join(f[10:], "|"))})
		case "D":
			if len(f) < 10 {
				continue
			}
			c.Workloads = append(c.Workloads, Workload{Kind: "DaemonSet", NS: f[1], Name: f[2], Desired: atoi(f[3]), Ready: atoi(f[4]),
				Updated: atoi(f[5]), Available: atoi(f[6]), Images: words(f[7]), Created: when(f[8]), Selector: selector(strings.Join(f[9:], "|"))})
		case "P":
			if len(f) < 16 {
				continue
			}
			p := Pod{NS: f[1], Name: f[2], Phase: f[3], Node: f[6], IP: f[7], Created: when(f[8]), OwnerKind: f[9], OwnerName: f[10],
				Waiting: words(f[11]), Terminated: words(f[12]), Reason: strings.TrimSpace(f[13]), Containers: words(f[14]), Deleting: strings.TrimSpace(f[15]) != ""}
			for _, r := range words(f[4]) {
				p.Total++
				if r == "true" {
					p.Ready++
				}
			}
			if n := len(p.Containers); n > p.Total {
				p.Total = n
			}
			for _, r := range words(f[5]) {
				p.Restarts += atoi(r)
			}
			c.Pods = append(c.Pods, p)
		case "S":
			if len(f) < 7 {
				continue
			}
			c.Services = append(c.Services, Service{NS: f[1], Name: f[2], Type: f[3], ClusterIP: f[4], Ports: ports(f[5]), External: strings.TrimSpace(f[6])})
		case "O":
			if len(f) < 10 {
				continue
			}
			c.Nodes = append(c.Nodes, Node{Name: f[1], Ready: f[2] == "True", Unschedulable: f[3] == "true", Version: f[4], IP: f[5],
				CPU: f[6], Mem: f[7], Created: when(f[8]), OS: strings.Join(f[9:], "|"), CPUPct: -1, MemPct: -1})
		case "R":
			if len(f) >= 3 {
				roles[f[1]] = f[2]
			}
		case "TN":
			if len(f) >= 6 {
				ntop[f[1]] = top{f[2], f[3], f[4], f[5]}
			}
		case "TP":
			if len(f) >= 5 {
				ptop[f[1]+"/"+f[2]] = [2]string{f[3], f[4]}
			}
		case "E":
			if len(f) < 8 {
				continue
			}
			e := Event{NS: f[1], Reason: f[2], Object: f[3], At: when(f[4]), Count: max(1, atoi(f[6])), Message: strings.TrimSpace(strings.Join(f[7:], "|"))}
			if e.At.IsZero() {
				e.At = whenMicro(f[5])
			}
			c.Events = append(c.Events, e)
		}
	}
	for i := range c.Nodes {
		n := &c.Nodes[i]
		if r := roles[n.Name]; r != "" && r != "<none>" {
			n.Roles = r
		}
		if t, ok := ntop[n.Name]; ok {
			c.Metrics = true
			n.UseCPU, n.UseMem = t.cpu, t.mem
			n.CPUPct, n.MemPct = pct(t.cpuPct), pct(t.memPct)
		}
	}
	for i := range c.Pods {
		p := &c.Pods[i]
		if t, ok := ptop[p.NS+"/"+p.Name]; ok {
			c.Metrics = true
			p.CPU, p.Mem = t[0], t[1]
		}
	}
	sort.SliceStable(c.Events, func(i, j int) bool { return c.Events[i].At.After(c.Events[j].At) })
	return c
}

// whenMicro: eventTime hat Mikrosekunden („2026-12-23T10:00:00.123456Z“).
func whenMicro(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(s))
	if err != nil {
		return time.Time{}
	}
	return t
}

func pct(s string) int {
	s = strings.TrimSuffix(strings.TrimSpace(s), "%")
	n, err := strconv.Atoi(s)
	if err != nil {
		return -1
	}
	return n
}

// ---------------------------------------------------------------- Zustand

// Problem: kurzer Grund, warum der Pod nicht gesund ist ("" = in Ordnung).
func (p Pod) Problem() string {
	for _, w := range p.Waiting {
		if w != "ContainerCreating" && w != "PodInitializing" {
			return w
		}
	}
	switch {
	case p.Reason != "":
		return p.Reason
	case p.Phase == "Failed":
		for _, t := range p.Terminated {
			if t != "Completed" {
				return t
			}
		}
		return "Failed"
	case p.Phase == "Pending":
		if len(p.Waiting) > 0 {
			return ""
		}
		return "Pending"
	case p.Phase == "Unknown":
		return "Unknown"
	case p.Phase == "Running" && p.Total > 0 && p.Ready < p.Total:
		for _, t := range p.Terminated {
			if t != "Completed" {
				return t
			}
		}
		return "NotReady"
	}
	return ""
}

// Done: Pod eines Jobs, der fertig ist.
func (p Pod) Done() bool { return p.Phase == "Succeeded" }

// Status: was in der Liste steht („Running“, „CrashLoopBackOff“, „Terminating“ …).
func (p Pod) Status() string {
	if p.Deleting {
		return "Terminating"
	}
	if pr := p.Problem(); pr != "" && pr != "NotReady" {
		return pr
	}
	for _, w := range p.Waiting {
		return w
	}
	if p.Phase == "Succeeded" {
		return "Completed"
	}
	return p.Phase
}

// Workload eines Pods: Deployment (über das ReplicaSet), StatefulSet,
// DaemonSet, Job … ("" wenn keiner).
func (p Pod) Workload() (kind, name string) {
	switch p.OwnerKind {
	case "ReplicaSet":
		if i := strings.LastIndex(p.OwnerName, "-"); i > 0 {
			return "Deployment", p.OwnerName[:i]
		}
		return "ReplicaSet", p.OwnerName
	case "":
		return "", ""
	}
	return p.OwnerKind, p.OwnerName
}

// Healthy: alle gewünschten Pods bereit und aktuell?
func (w Workload) Healthy() bool { return w.Ready >= w.Desired && w.Updated >= w.Desired }

// Rolling: läuft gerade ein Rollout (noch nicht alle aktualisiert)?
func (w Workload) Rolling() bool { return w.Updated < w.Desired && w.Ready > 0 }

// Owns: gehört der Pod zu diesem Workload?
func (w Workload) Owns(p Pod) bool {
	if p.NS != w.NS {
		return false
	}
	k, n := p.Workload()
	return k == w.Kind && n == w.Name
}

// Problems: Pods mit Problem, Knoten nicht bereit, Workloads nicht vollständig.
func (c Cluster) Problems() (pods, nodes, workloads int) {
	for _, p := range c.Pods {
		if p.Problem() != "" {
			pods++
		}
	}
	for _, n := range c.Nodes {
		if !n.Ready {
			nodes++
		}
	}
	for _, w := range c.Workloads {
		if !w.Healthy() {
			workloads++
		}
	}
	return
}

// ---------------------------------------------------------------- Befehle

var safeName = regexp.MustCompile(`^[A-Za-z0-9_.:/=-]+$`)

// Q: Wert für die Shell (nur quoten, wenn nötig).
func Q(s string) string {
	if safeName.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// Cmd: Befehlsanfang für das Terminal: kubectl (mit sudo/k3s) und Kontext.
func (c Cluster) Cmd(ctx string) string {
	t := c.Tool
	if t == "" {
		t = "kubectl"
	}
	if strings.HasPrefix(t, "sudo -n ") {
		t = "sudo " + strings.TrimPrefix(t, "sudo -n ") // am Prompt darf sudo fragen
	}
	if ctx != "" && ValidContext(ctx) {
		t += " --context " + ctx
	}
	return t
}

// ExecCmd: Fernsteuerungs-Befehle für das Terminal mit dem Anfang base.
func ExecCmd(base string, p Pod, container string) string {
	c := ""
	if container != "" && len(p.Containers) > 1 {
		c = " -c " + Q(container)
	}
	return base + " exec -it -n " + Q(p.NS) + " " + Q(p.Name) + c + " -- sh -c 'command -v bash >/dev/null && exec bash || exec sh'"
}

// LogsCmd: Logs eines Pods live (alle Container, mit Präfix bei mehreren).
func LogsCmd(base string, p Pod) string {
	extra := ""
	if len(p.Containers) > 1 {
		extra = " --all-containers --prefix"
	}
	return base + " logs -f --tail 200" + extra + " -n " + Q(p.NS) + " " + Q(p.Name)
}

// WorkloadLogsCmd: Logs aller Pods eines Workloads (über den Selector).
func WorkloadLogsCmd(base string, w Workload) string {
	sel := w.SelectorString()
	if sel == "" {
		return base + " logs -f --tail 200 --all-containers --prefix -n " + Q(w.NS) + " " + Q(strings.ToLower(w.Kind)+"/"+w.Name)
	}
	return base + " logs -f --tail 100 --all-containers --prefix --max-log-requests 20 -n " + Q(w.NS) + " -l " + Q(sel)
}

// SelectorString: „app=web,tier=front“ (sortiert).
func (w Workload) SelectorString() string {
	var parts []string
	for k, v := range w.Selector {
		parts = append(parts, k+"="+v)
	}
	sort.Strings(parts)
	return strings.Join(parts, ",")
}

// Ref: „deployment/web“.
func (w Workload) Ref() string { return strings.ToLower(w.Kind) + "/" + w.Name }

// DescribeArgs: lesender describe-Befehl für die eigene Exec-Sitzung.
func (c Cluster) DescribeScript(ctx, kind, ns, name string) string {
	t := c.Tool
	if t == "" {
		t = "kubectl"
	}
	if ctx != "" && ValidContext(ctx) {
		t += " --context=" + ctx
	}
	n := ""
	if ns != "" {
		n = " -n " + Q(ns)
	}
	return t + " --request-timeout=15s describe " + Q(strings.ToLower(kind)) + n + " " + Q(name) + " 2>&1"
}

// LogsScript: letzte Log-Zeilen eines Pods für die KI (mit der vorigen
// Instanz, wenn der Container neu gestartet ist).
func (c Cluster) LogsScript(ctx string, p Pod, lines int) string {
	t := c.Tool
	if t == "" {
		t = "kubectl"
	}
	if ctx != "" && ValidContext(ctx) {
		t += " --context=" + ctx
	}
	n := strconv.Itoa(lines)
	base := t + " --request-timeout=15s logs --all-containers --prefix --tail " + n + " -n " + Q(p.NS) + " " + Q(p.Name)
	s := "echo '### describe'\n" + c.DescribeScript(ctx, "pod", p.NS, p.Name) + " | tail -n 60\n"
	if p.Restarts > 0 {
		s += "echo '### logs --previous'\n" + base + " --previous 2>&1\n"
	}
	return s + "echo '### logs'\n" + base + " 2>&1\n"
}

// ScaleCmd: Anzahl ändern (Vorschlag: aktuelle Zahl, der Mensch ändert sie).
func ScaleCmd(base string, w Workload) string {
	return base + " scale -n " + Q(w.NS) + " " + Q(w.Ref()) + " --replicas=" + strconv.Itoa(w.Desired)
}

// RestartCmd: alle Pods des Workloads nacheinander neu.
func RestartCmd(base string, w Workload) string {
	return base + " rollout restart -n " + Q(w.NS) + " " + Q(w.Ref())
}

// UndoCmd: auf die vorige Fassung zurück.
func UndoCmd(base string, w Workload) string {
	return base + " rollout undo -n " + Q(w.NS) + " " + Q(w.Ref())
}

// StatusCmd: Rollout verfolgen (lesend).
func StatusCmd(base string, w Workload) string {
	return base + " rollout status -n " + Q(w.NS) + " " + Q(w.Ref())
}

// EditCmd: Objekt im Editor des Servers bearbeiten.
func EditCmd(base, kind, ns, name string) string {
	n := ""
	if ns != "" {
		n = " -n " + Q(ns)
	}
	return base + " edit" + n + " " + Q(strings.ToLower(kind)+"/"+name)
}

// DeletePodCmd: Pod löschen (der Controller legt ihn neu an).
func DeletePodCmd(base string, p Pod) string {
	return base + " delete pod -n " + Q(p.NS) + " " + Q(p.Name)
}

// PortForwardCmd: Port eines Dienstes auf dem Server erreichbar machen.
func PortForwardCmd(base string, s Service) string {
	port := 80
	if len(s.Ports) > 0 {
		port = s.Ports[0].Port
	}
	local := port
	if local < 1024 {
		local += 8000
	}
	return base + " port-forward -n " + Q(s.NS) + " " + Q("svc/"+s.Name) + " " + strconv.Itoa(local) + ":" + strconv.Itoa(port)
}

// PodPortForwardCmd: Port eines Pods (Vorschlag 8080:80, der Mensch passt an).
func PodPortForwardCmd(base string, p Pod) string {
	return base + " port-forward -n " + Q(p.NS) + " " + Q("pod/"+p.Name) + " 8080:80"
}

// CordonCmd: Knoten sperren bzw. wieder freigeben.
func CordonCmd(base string, n Node) string {
	if n.Unschedulable {
		return base + " uncordon " + Q(n.Name)
	}
	return base + " cordon " + Q(n.Name)
}

// DrainCmd: Knoten leeren (für Wartung).
func DrainCmd(base string, n Node) string {
	return base + " drain " + Q(n.Name) + " --ignore-daemonsets --delete-emptydir-data"
}

// Age: „5d“, „3h“, „12m“, „40s“ wie kubectl.
func Age(t time.Time, now time.Time) string {
	if t.IsZero() {
		return "?"
	}
	d := now.Sub(t)
	switch {
	case d < 0:
		return "0s"
	case d < time.Minute:
		return strconv.Itoa(int(d.Seconds())) + "s"
	case d < time.Hour:
		return strconv.Itoa(int(d.Minutes())) + "m"
	case d < 48*time.Hour:
		return strconv.Itoa(int(d.Hours())) + "h"
	case d < 730*24*time.Hour:
		return strconv.Itoa(int(d.Hours()/24)) + "d"
	}
	return strconv.Itoa(int(d.Hours()/24/365)) + "y"
}
