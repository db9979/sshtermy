package brief

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/i18n"
)

// Change: eine Änderung seit dem letzten Steckbrief, ohne Sprache
// gespeichert (Text erst beim Anzeigen, Text()), damit nach einem
// Sprachwechsel nicht die alte Sprache stehen bleibt.
type Change struct {
	Kind  string `json:"k"`           // chOS, chKernel … (siehe unten)
	Label string `json:"l,omitempty"` // bei chAdd/chDel: Art (deutscher Quelltext, z. B. „Dienst“)
	Name  string `json:"n,omitempty"` // Container-Name (chImage)
	From  string `json:"f,omitempty"`
	To    string `json:"t,omitempty"`
}

// Arten von Änderungen (gespeichert, nicht umbenennen).
const (
	chOS     = "os"
	chKernel = "kernel"
	chFW     = "fw"
	chIP     = "ip"
	chRAM    = "ram" // From/To in kB
	chCPUs   = "cpus"
	chBoot   = "boot" // To: RFC 3339
	chAdd    = "add"
	chDel    = "del"
	chImage  = "image"
	chPkgs   = "pkgs"
	chNote   = "note" // To: Befund wie erfasst (Speicher-Warnung)
)

// Text: die Änderung in der aktuellen Sprache.
func (c Change) Text() string {
	switch c.Kind {
	case chOS:
		return fmt.Sprintf(i18n.T("System: %s → %s"), c.From, c.To)
	case chKernel:
		return fmt.Sprintf(i18n.T("Kernel: %s → %s"), c.From, c.To)
	case chFW:
		return fmt.Sprintf(i18n.T("Firmware: %s → %s"), c.From, c.To)
	case chIP:
		return fmt.Sprintf(i18n.T("IP: %s → %s"), c.From, c.To)
	case chRAM:
		f, _ := strconv.ParseUint(c.From, 10, 64)
		t, _ := strconv.ParseUint(c.To, 10, 64)
		return fmt.Sprintf(i18n.T("RAM: %s → %s"), gb(f), gb(t))
	case chCPUs:
		f, _ := strconv.Atoi(c.From)
		t, _ := strconv.Atoi(c.To)
		return fmt.Sprintf(i18n.T("CPUs: %d → %d"), f, t)
	case chBoot:
		t, _ := time.Parse(time.RFC3339, c.To)
		return fmt.Sprintf(i18n.T("Neu gestartet am %s"), dateDE(t))
	case chAdd:
		return "+ " + i18n.T(c.Label) + " " + c.To
	case chDel:
		return "− " + i18n.T(c.Label) + " " + c.From
	case chNote:
		return "+ " + c.To
	case chImage:
		return fmt.Sprintf(i18n.T("Container %s: %s → %s"), c.Name, c.From, c.To)
	case chPkgs:
		f, _ := strconv.Atoi(c.From)
		t, _ := strconv.Atoi(c.To)
		return fmt.Sprintf(i18n.T("Pakete: %d → %d"), f, t)
	}
	return strings.TrimSpace(c.From + " → " + c.To)
}

// ChangeLines: Änderungen als Text in der aktuellen Sprache. Ältere
// Steckbriefe haben nur fertige Sätze (Changes) in der Sprache von damals.
func (b *Brief) ChangeLines() []string {
	if len(b.Delta) == 0 {
		return b.Changes
	}
	out := make([]string, len(b.Delta))
	for i, c := range b.Delta {
		out[i] = c.Text()
	}
	return out
}

// HasChanges: gibt es Änderungen seit PrevAt (neu oder alt gespeichert)?
func (b *Brief) HasChanges() bool { return len(b.Delta) > 0 || len(b.Changes) > 0 }

// Diff: was sich seit dem letzten Steckbrief geändert hat (Rohdaten, nicht
// die Texte). Paket-Updates zählen nur als Anzahl.
func Diff(prev, cur *Brief) []Change {
	if prev == nil || prev.At.IsZero() {
		return nil
	}
	var out []Change
	ch := func(kind, from, to string) { out = append(out, Change{Kind: kind, From: from, To: to}) }
	if prev.OS != cur.OS && prev.OS != "" && cur.OS != "" {
		ch(chOS, prev.OS, cur.OS)
	}
	if prev.Kernel != cur.Kernel && prev.Kernel != "" && cur.Kernel != "" && cur.Kind == KindLinux {
		ch(chKernel, prev.Kernel, cur.Kernel)
	}
	if prev.Firmware != cur.Firmware && prev.Firmware != "" && cur.Firmware != "" {
		ch(chFW, prev.Firmware, cur.Firmware)
	}
	if prev.IP != cur.IP && prev.IP != "" && cur.IP != "" {
		ch(chIP, prev.IP, cur.IP)
	}
	if prev.MemKB > 0 && cur.MemKB > 0 && gb(prev.MemKB) != gb(cur.MemKB) {
		ch(chRAM, strconv.FormatUint(prev.MemKB, 10), strconv.FormatUint(cur.MemKB, 10))
	}
	if prev.CPUs > 0 && cur.CPUs > 0 && prev.CPUs != cur.CPUs {
		ch(chCPUs, strconv.Itoa(prev.CPUs), strconv.Itoa(cur.CPUs))
	}
	if !prev.Boot.IsZero() && !cur.Boot.IsZero() && cur.Boot.Sub(prev.Boot) > 60e9 {
		ch(chBoot, "", cur.Boot.UTC().Format(time.RFC3339))
	}
	// label: deutscher Quelltext, übersetzt wird erst in Text()
	setDiff := func(label string, a, b []string) {
		add, del := delta(a, b)
		for _, x := range add {
			out = append(out, Change{Kind: chAdd, Label: label, To: x})
		}
		for _, x := range del {
			out = append(out, Change{Kind: chDel, Label: label, From: x})
		}
	}
	setDiff("Dienst", prev.Running, cur.Running)
	setDiff("Port", portKeys(prev), portKeys(cur))
	setDiff("Container", ctKeys(prev), ctKeys(cur))
	setDiff("Freigabe", shareKeys(prev), shareKeys(cur))
	setDiff("Netzlaufwerk", prev.Mounts, cur.Mounts)
	setDiff("Cron", prev.Cron, cur.Cron)
	setDiff("Aufgabe", prev.Tasks, cur.Tasks)
	setDiff("Admin", prev.Admins, cur.Admins)
	setDiff("VLAN", prev.VLANs, cur.VLANs)
	setDiff("Zugangsdaten in", credKeys(prev), credKeys(cur))
	if prev.Priv != "" && cur.Priv != "" { // ältere Steckbriefe kennen das nicht
		setDiff("Software", verKeys(prev), verKeys(cur))
		setDiff("Abhängigkeit", cfgKeys(prev), cfgKeys(cur))
		setDiff("Sicherung", backupKeys(prev), backupKeys(cur))
		setDiff("Datenbank", dbKeys(prev), dbKeys(cur))
	}
	if prev.Priv == cur.Priv {
		for _, s := range cur.StorageBad {
			if !contains(prev.StorageBad, s) {
				out = append(out, Change{Kind: chNote, To: s})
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
			out = append(out, Change{Kind: chImage, Name: c.Name, From: old, To: c.Image})
		}
	}
	if d := cur.Packages - prev.Packages; prev.Packages > 0 && d != 0 {
		ch(chPkgs, strconv.Itoa(prev.Packages), strconv.Itoa(cur.Packages))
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
