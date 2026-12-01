package containers

import (
	"sort"
	"strings"
)

// Project: ein Compose-Projekt mit seinen Containern (Reihenfolge wie in
// der Liste). Container ohne Projekt landen in keinem.
type Project struct {
	Name    string
	Runtime string
	Sudo    bool
	Files   []string // Compose-Dateien (absolute Pfade auf dem Server)
	WorkDir string
	Members []int // Indizes in Result.List
}

// Projects gruppiert die Liste nach Compose-Projekt (sortiert nach Name).
func Projects(list []Container) []Project {
	idx := map[string]int{}
	var out []Project
	for i, c := range list {
		if c.Project == "" || c.Runtime == "k8s" {
			continue
		}
		k := c.Runtime + "/" + c.Project
		j, ok := idx[k]
		if !ok {
			j = len(out)
			idx[k] = j
			out = append(out, Project{Name: c.Project, Runtime: c.Runtime, Sudo: c.Sudo, WorkDir: c.WorkDir})
		}
		p := &out[j]
		p.Members = append(p.Members, i)
		for _, f := range strings.Split(c.ConfigFiles, ",") {
			if f = strings.TrimSpace(f); f != "" && !contains(p.Files, f) {
				p.Files = append(p.Files, f)
			}
		}
		if p.WorkDir == "" {
			p.WorkDir = c.WorkDir
		}
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].Name < out[b].Name })
	return out
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// Counts: laufend, gesamt, ungesund.
func (p Project) Counts(list []Container) (running, total, unhealthy int) {
	for _, i := range p.Members {
		if i < 0 || i >= len(list) {
			continue
		}
		total++
		if list[i].Running() {
			running++
		}
		if list[i].Health() == "unhealthy" {
			unhealthy++
		}
	}
	return
}

// base: „docker compose -p name -f datei …“.
func (p Project) base(withFiles bool) string {
	b := p.Runtime
	if p.Sudo {
		b = "sudo " + b
	}
	b += " compose -p " + q(p.Name)
	if withFiles {
		for _, f := range p.Files {
			b += " -f " + q(f)
		}
	}
	return b
}

// CanBuild: sind die Compose-Dateien bekannt (für pull/up/config)?
func (p Project) CanBuild() bool { return len(p.Files) > 0 }

// UpdateCmd: neue Images holen und neu erstellen, was sich geändert hat.
func (p Project) UpdateCmd() string {
	if !p.CanBuild() {
		return ""
	}
	b := p.base(true)
	return b + " pull && " + b + " up -d"
}

// RestartCmd: alle Dienste neu starten.
func (p Project) RestartCmd() string { return p.base(false) + " restart" }

// StartStopCmd: läuft etwas, wird gestoppt, sonst gestartet.
func (p Project) StartStopCmd(list []Container) string {
	if r, _, _ := p.Counts(list); r > 0 {
		return p.base(false) + " stop"
	}
	return p.base(false) + " start"
}

// ConfigCheck: Skript, das die Compose-Dateien mit neuem Inhalt für file
// (über stdin) prüft. Ausgabe „@ok“ oder die Fehlermeldung.
func (p Project) ConfigCheck(file string) string {
	b := p.Runtime
	if p.Sudo {
		b = "sudo -n " + b
	}
	b += " compose -p " + q(p.Name)
	if p.WorkDir != "" {
		b += " --project-directory " + q(p.WorkDir)
	}
	for _, f := range p.Files {
		if f == file {
			b += " -f -"
		} else {
			b += " -f " + q(f)
		}
	}
	return b + " config -q 2>&1 && echo @ok"
}

// ImageChange: ein Dienst bekommt ein anderes Image.
type ImageChange struct{ Service, From, To string }

// ImageChanges vergleicht die image:-Zeilen zweier Compose-Dateien (je Dienst,
// ohne YAML-Bibliothek: Dienst = letzter Schlüssel mit zwei Leerzeichen
// Einzug unter services:).
func ImageChanges(old, cur string) []ImageChange {
	a, b := composeImages(old), composeImages(cur)
	var out []ImageChange
	seen := map[string]bool{}
	for _, svc := range append(keys(a), keys(b)...) {
		if seen[svc] {
			continue
		}
		seen[svc] = true
		if a[svc] != b[svc] {
			out = append(out, ImageChange{Service: svc, From: a[svc], To: b[svc]})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Service < out[j].Service })
	return out
}

func keys(m map[string]string) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

func composeImages(s string) map[string]string {
	out := map[string]string{}
	inServices, svc, svcIndent := false, "", -1
	for _, raw := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		line := strings.TrimRight(raw, " \t")
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		ind := len(line) - len(strings.TrimLeft(line, " "))
		if ind == 0 {
			inServices = strings.HasPrefix(t, "services:")
			svc, svcIndent = "", -1
			continue
		}
		if !inServices {
			continue
		}
		if svcIndent < 0 || ind <= svcIndent {
			if strings.HasSuffix(t, ":") && !strings.Contains(t, " ") {
				svc, svcIndent = strings.TrimSuffix(t, ":"), ind
			}
			continue
		}
		if svc != "" && strings.HasPrefix(t, "image:") {
			v := strings.TrimSpace(strings.TrimPrefix(t, "image:"))
			if i := strings.Index(v, " #"); i >= 0 {
				v = strings.TrimSpace(v[:i])
			}
			out[svc] = strings.Trim(v, `"'`)
		}
	}
	return out
}
