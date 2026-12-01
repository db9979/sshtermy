package containers

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/i18n"
)

// InspectCmd: Rohdaten für die Detailansicht (nur lesend).
func (c Container) InspectCmd() string {
	b := c.Runtime
	if c.Sudo {
		b = "sudo -n " + c.Runtime
	}
	return b + " inspect " + q(c.ID) + " 2>&1"
}

// inspectData: der Teil von docker/podman inspect, den die Ansicht braucht.
type inspectData struct {
	ID      string `json:"Id"`
	Name    string
	Created string
	Path    string
	Args    []string
	Image   string
	State   struct {
		Status     string
		Running    bool
		Restarting bool
		OOMKilled  bool
		Pid        int
		ExitCode   int
		Error      string
		StartedAt  string
		FinishedAt string
		Health     *struct {
			Status        string
			FailingStreak int
			Log           []struct {
				End      string
				ExitCode int
				Output   string
			}
		}
	}
	RestartCount int
	Config       struct {
		Hostname    string
		User        string
		Env         []string
		Cmd         []string
		Entrypoint  []string
		Image       string
		WorkingDir  string
		Labels      map[string]string
		Healthcheck *struct{ Test []string }
	}
	HostConfig struct {
		RestartPolicy struct {
			Name              string
			MaximumRetryCount int
		}
		Memory   int64
		NanoCpus int64
	}
	NetworkSettings struct {
		Ports    map[string][]struct{ HostIp, HostPort string }
		Networks map[string]struct {
			IPAddress  string
			Gateway    string
			MacAddress string
			Aliases    []string
			DNSNames   []string
		}
	}
	Mounts []struct {
		Type, Name, Source, Destination, Mode string
		RW                                    bool
	}
}

// Section: Abschnitt der Detailansicht, Zeilen als Name/Wert.
type Section struct {
	Title string
	Rows  [][2]string
	// Secret[i]: Wert von Rows[i] ist ein Geheimnis (verdeckt, bis s).
	Secret []bool
}

// Details: aufbereitete inspect-Ausgabe.
type Details struct {
	Name     string
	Sections []Section
	Networks []NetInfo
}

// NetInfo: ein Netz des Containers (auch für die Proxy-Karte).
type NetInfo struct {
	Name    string
	IP      string
	Aliases []string // Aliase + DNS-Namen
}

var secretKey = regexp.MustCompile(`(?i)pass|secret|token|key|pwd|credential|auth|private|cookie|salt|session|dsn|api_?key`)

// SecretName: verrät der Name einer Variablen ein Geheimnis?
func SecretName(k string) bool { return secretKey.MatchString(k) }

// urlCreds: „postgres://user:pass@host“ – Passwort in der URL.
var urlCreds = regexp.MustCompile(`://[^/\s:@]+:[^@\s/]+@`)

// ParseInspect liest die JSON-Ausgabe von docker/podman inspect.
func ParseInspect(out string, now time.Time) (Details, error) {
	out = strings.TrimSpace(out)
	if i := strings.Index(out, "["); i > 0 {
		out = out[i:]
	}
	var list []inspectData
	if err := json.Unmarshal([]byte(out), &list); err != nil || len(list) == 0 {
		msg := strings.TrimSpace(strings.SplitN(out, "\n", 2)[0])
		if msg == "" || err == nil {
			msg = i18n.T("inspect: leer")
		}
		return Details{}, errors.New(msg)
	}
	d := list[0]
	det := Details{Name: strings.TrimPrefix(d.Name, "/")}

	st := Section{Title: "Zustand"}
	add := func(s *Section, k, v string) {
		if strings.TrimSpace(v) != "" {
			s.Rows = append(s.Rows, [2]string{k, v})
			s.Secret = append(s.Secret, false)
		}
	}
	add(&st, "Status", d.State.Status)
	if t, err := time.Parse(time.RFC3339Nano, d.State.StartedAt); err == nil && t.Year() > 1 && d.State.Running {
		add(&st, "Gestartet", t.Local().Format("02.01.2006 15:04")+" ("+since(now.Sub(t))+")")
	}
	if !d.State.Running {
		if t, err := time.Parse(time.RFC3339Nano, d.State.FinishedAt); err == nil && t.Year() > 1 {
			add(&st, "Beendet", t.Local().Format("02.01.2006 15:04"))
		}
		add(&st, "Exit-Code", fmt.Sprint(d.State.ExitCode))
	}
	if d.State.OOMKilled {
		add(&st, "Speicher", i18n.T("OOM: wegen Speichermangel beendet"))
	}
	if d.State.Error != "" {
		add(&st, "Fehler", d.State.Error)
	}
	add(&st, "Neustarts", fmt.Sprint(d.RestartCount))
	pol := d.HostConfig.RestartPolicy.Name
	if pol == "" {
		pol = "no"
	}
	add(&st, "Neustart-Regel", pol)
	add(&st, "Image", d.Config.Image)
	cmd := strings.TrimSpace(strings.Join(append(append([]string{}, d.Config.Entrypoint...), d.Config.Cmd...), " "))
	add(&st, "Befehl", cmd)
	add(&st, "Arbeitsordner", d.Config.WorkingDir)
	add(&st, "Benutzer", d.Config.User)
	if d.HostConfig.Memory > 0 {
		add(&st, "Speicher-Limit", fmt.Sprintf("%.0f MiB", float64(d.HostConfig.Memory)/(1<<20)))
	}
	if d.HostConfig.NanoCpus > 0 {
		add(&st, "CPU-Limit", fmt.Sprintf("%.2f", float64(d.HostConfig.NanoCpus)/1e9))
	}
	add(&st, "ID", shortID(d.ID))
	det.Sections = append(det.Sections, st)

	if h := d.State.Health; h != nil {
		hs := Section{Title: "Health"}
		add(&hs, "Status", h.Status)
		if h.FailingStreak > 0 {
			add(&hs, "Fehlschläge", fmt.Sprint(h.FailingStreak))
		}
		if hc := d.Config.Healthcheck; hc != nil && len(hc.Test) > 0 {
			add(&hs, "Prüfung", strings.Join(hc.Test, " "))
		}
		if n := len(h.Log); n > 0 {
			l := h.Log[n-1]
			add(&hs, "Letzte", fmt.Sprintf("Exit %d · %s", l.ExitCode, oneLine(l.Output, 160)))
		}
		det.Sections = append(det.Sections, hs)
	}

	lb := d.Config.Labels
	if lb["com.docker.compose.project"] != "" {
		cs := Section{Title: "Compose"}
		add(&cs, "Projekt", lb["com.docker.compose.project"])
		add(&cs, "Dienst", lb["com.docker.compose.service"])
		add(&cs, "Dateien", lb["com.docker.compose.project.config_files"])
		add(&cs, "Ordner", lb["com.docker.compose.project.working_dir"])
		det.Sections = append(det.Sections, cs)
	}

	ns := Section{Title: "Netze"}
	var netNames []string
	for n := range d.NetworkSettings.Networks {
		netNames = append(netNames, n)
	}
	sort.Strings(netNames)
	for _, n := range netNames {
		v := d.NetworkSettings.Networks[n]
		names := uniq(append(append([]string{}, v.Aliases...), v.DNSNames...))
		det.Networks = append(det.Networks, NetInfo{Name: n, IP: v.IPAddress, Aliases: names})
		val := orDash(v.IPAddress)
		if len(names) > 0 {
			val += " · DNS " + strings.Join(names, ", ")
		}
		add(&ns, n, val)
	}
	if d.Config.Hostname != "" {
		add(&ns, "Hostname", d.Config.Hostname)
	}
	if len(ns.Rows) > 0 {
		det.Sections = append(det.Sections, ns)
	}

	ps := Section{Title: "Ports"}
	var ports []string
	for p := range d.NetworkSettings.Ports {
		ports = append(ports, p)
	}
	sort.Strings(ports)
	for _, p := range ports {
		var hs []string
		for _, h := range d.NetworkSettings.Ports[p] {
			hs = append(hs, orDefault(h.HostIp, "0.0.0.0")+":"+h.HostPort)
		}
		if len(hs) == 0 {
			add(&ps, p, i18n.T("nur intern"))
		} else {
			add(&ps, p, strings.Join(uniq(hs), ", "))
		}
	}
	if len(ps.Rows) > 0 {
		det.Sections = append(det.Sections, ps)
	}

	ms := Section{Title: "Mounts"}
	for _, m := range d.Mounts {
		src := m.Source
		if m.Type == "volume" && m.Name != "" {
			src = "Volume " + m.Name
		}
		mode := "rw"
		if !m.RW {
			mode = "ro"
		}
		add(&ms, m.Destination, src+" ("+mode+")")
	}
	if len(ms.Rows) > 0 {
		det.Sections = append(det.Sections, ms)
	}

	es := Section{Title: "Umgebung"}
	env := append([]string{}, d.Config.Env...)
	sort.Strings(env)
	for _, e := range env {
		k, v, _ := strings.Cut(e, "=")
		es.Rows = append(es.Rows, [2]string{k, v})
		es.Secret = append(es.Secret, SecretName(k) || urlCreds.MatchString(v))
	}
	if len(es.Rows) > 0 {
		det.Sections = append(det.Sections, es)
	}

	ls := Section{Title: "Labels"}
	var lk []string
	for k := range lb {
		lk = append(lk, k)
	}
	sort.Strings(lk)
	for _, k := range lk {
		ls.Rows = append(ls.Rows, [2]string{k, lb[k]})
		ls.Secret = append(ls.Secret, SecretName(strings.TrimPrefix(k, "com.docker.compose.")) && !strings.HasPrefix(k, "com.docker.") && !strings.HasPrefix(k, "org.opencontainers."))
	}
	if len(ls.Rows) > 0 {
		det.Sections = append(det.Sections, ls)
	}
	return det, nil
}

// Mask: verdeckter Wert (Länge bleibt geheim).
func Mask(v string) string {
	if v == "" {
		return ""
	}
	return "••••••"
}

func shortID(id string) string {
	id = strings.TrimPrefix(id, "sha256:")
	if len(id) > 12 {
		return id[:12]
	}
	return id
}

func since(d time.Duration) string {
	switch {
	case d < time.Minute:
		return i18n.T("gerade")
	case d < time.Hour:
		return fmt.Sprintf("%d min", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%d h", int(d.Hours()))
	}
	return fmt.Sprintf("%d d", int(d.Hours()/24))
}

func oneLine(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

func uniq(l []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, s := range l {
		if s = strings.TrimSpace(s); s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func orDash(s string) string { return orDefault(s, "–") }

func orDefault(s, d string) string {
	if strings.TrimSpace(s) == "" {
		return d
	}
	return s
}
