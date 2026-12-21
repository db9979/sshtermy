package brief

import (
	"fmt"
	"sort"
	"strings"

	"github.com/db9979/sshtermy/internal/i18n"
)

// Diff: was sich seit dem letzten Steckbrief geändert hat (Rohdaten, nicht
// die Texte). Paket-Updates zählen nur als Anzahl.
func Diff(prev, cur *Brief) []string {
	if prev == nil || prev.At.IsZero() {
		return nil
	}
	var out []string
	if prev.OS != cur.OS && prev.OS != "" && cur.OS != "" {
		out = append(out, fmt.Sprintf(i18n.T("System: %s → %s"), prev.OS, cur.OS))
	}
	if prev.Kernel != cur.Kernel && prev.Kernel != "" && cur.Kernel != "" && cur.Kind == KindLinux {
		out = append(out, fmt.Sprintf(i18n.T("Kernel: %s → %s"), prev.Kernel, cur.Kernel))
	}
	if prev.Firmware != cur.Firmware && prev.Firmware != "" && cur.Firmware != "" {
		out = append(out, fmt.Sprintf(i18n.T("Firmware: %s → %s"), prev.Firmware, cur.Firmware))
	}
	if prev.IP != cur.IP && prev.IP != "" && cur.IP != "" {
		out = append(out, fmt.Sprintf(i18n.T("IP: %s → %s"), prev.IP, cur.IP))
	}
	if prev.MemKB > 0 && cur.MemKB > 0 && gb(prev.MemKB) != gb(cur.MemKB) {
		out = append(out, fmt.Sprintf(i18n.T("RAM: %s → %s"), gb(prev.MemKB), gb(cur.MemKB)))
	}
	if prev.CPUs > 0 && cur.CPUs > 0 && prev.CPUs != cur.CPUs {
		out = append(out, fmt.Sprintf(i18n.T("CPUs: %d → %d"), prev.CPUs, cur.CPUs))
	}
	if !prev.Boot.IsZero() && !cur.Boot.IsZero() && cur.Boot.Sub(prev.Boot) > 60e9 {
		out = append(out, fmt.Sprintf(i18n.T("Neu gestartet am %s"), dateDE(cur.Boot)))
	}
	setDiff := func(label string, a, b []string) {
		add, del := delta(a, b)
		for _, x := range add {
			out = append(out, "+ "+label+" "+x)
		}
		for _, x := range del {
			out = append(out, "− "+label+" "+x)
		}
	}
	setDiff(i18n.T("Dienst"), prev.Running, cur.Running)
	setDiff("Port", portKeys(prev), portKeys(cur))
	setDiff(i18n.T("Container"), ctKeys(prev), ctKeys(cur))
	setDiff(i18n.T("Freigabe"), shareKeys(prev), shareKeys(cur))
	setDiff(i18n.T("Netzlaufwerk"), prev.Mounts, cur.Mounts)
	setDiff("Cron", prev.Cron, cur.Cron)
	setDiff(i18n.T("Aufgabe"), prev.Tasks, cur.Tasks)
	setDiff(i18n.T("Admin"), prev.Admins, cur.Admins)
	setDiff("VLAN", prev.VLANs, cur.VLANs)
	setDiff(i18n.T("Zugangsdaten in"), credKeys(prev), credKeys(cur))
	if prev.Priv != "" && cur.Priv != "" { // ältere Steckbriefe kennen das nicht
		setDiff("Software", verKeys(prev), verKeys(cur))
		setDiff(i18n.T("Abhängigkeit"), cfgKeys(prev), cfgKeys(cur))
		setDiff(i18n.T("Sicherung"), backupKeys(prev), backupKeys(cur))
		setDiff(i18n.T("Datenbank"), dbKeys(prev), dbKeys(cur))
	}
	if prev.Priv == cur.Priv {
		for _, s := range cur.StorageBad {
			if !contains(prev.StorageBad, s) {
				out = append(out, "+ "+s)
			}
		}
	}
	// Images: gleicher Container, neue Version
	pi := map[string]string{}
	for _, c := range prev.Containers {
		pi[c.Name] = c.Image
	}
	for _, c := range cur.Containers {
		if old, ok := pi[c.Name]; ok && old != c.Image {
			out = append(out, fmt.Sprintf(i18n.T("Container %s: %s → %s"), c.Name, old, c.Image))
		}
	}
	if d := cur.Packages - prev.Packages; prev.Packages > 0 && d != 0 {
		out = append(out, fmt.Sprintf(i18n.T("Pakete: %d → %d"), prev.Packages, cur.Packages))
	}
	return out
}

func delta(a, b []string) (add, del []string) {
	in := func(xs []string, v string) bool {
		for _, x := range xs {
			if x == v {
				return true
			}
		}
		return false
	}
	for _, x := range b {
		if !in(a, x) {
			add = append(add, x)
		}
	}
	for _, x := range a {
		if !in(b, x) {
			del = append(del, x)
		}
	}
	sort.Strings(add)
	sort.Strings(del)
	return
}

func portKeys(b *Brief) []string {
	var out []string
	for _, lp := range b.listenPorts() {
		out = addUniq(out, strings.TrimSpace(fmt.Sprintf("%s %s", lp.text, lp.proc)))
	}
	return out
}

func ctKeys(b *Brief) []string {
	var out []string
	for _, c := range b.Containers {
		if c.State == "running" || c.State == "restarting" {
			out = append(out, c.Name)
		}
	}
	return out
}

func shareKeys(b *Brief) []string {
	var out []string
	for _, s := range b.Shares {
		out = append(out, s.Name+" ("+s.Path+")")
	}
	return out
}

func credKeys(b *Brief) []string {
	var out []string
	for _, c := range b.Creds {
		out = addUniq(out, c.File)
	}
	return out
}

func verKeys(b *Brief) []string {
	var out []string
	for _, v := range b.Versions {
		out = append(out, appName(v.Name)+" "+v.Version)
	}
	return out
}

func cfgKeys(b *Brief) []string {
	var out []string
	for _, c := range b.CfgDeps {
		out = append(out, c.Role+" "+c.Target)
	}
	return out
}

func backupKeys(b *Brief) []string {
	var out []string
	for _, x := range b.Backups {
		out = append(out, x.Tool)
	}
	return out
}

func dbKeys(b *Brief) []string {
	var out []string
	for _, x := range b.DBs {
		out = append(out, x.Engine+"/"+x.Name)
	}
	return out
}
