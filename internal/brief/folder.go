package brief

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/i18n"
)

// Overview: Übersicht über viele Steckbriefe (Ordner-Inventur) mit der
// Frage „wer hängt von wem ab“. failed: Hosts ohne Steckbrief → Grund.
func Overview(title string, briefs []*Brief, failed map[string]string, now time.Time) Doc {
	d := Doc{Title: title}
	d.add(Block{Kind: BTitle, Text: fmt.Sprintf(i18n.T("Maschinen: %s"), title)})
	d.add(Block{Kind: BSub, Text: fmt.Sprintf(i18n.T("Stand: %s · %d Steckbriefe (nur lesend)"), dateDE(now), len(briefs))})
	rows := [][]string{{"Host", i18n.T("Zweck"), "OS", "Support", i18n.T("Risiken")}}
	sorted := append([]*Brief(nil), briefs...)
	sort.SliceStable(sorted, func(i, j int) bool {
		hi, wi := sorted[i].RiskCount()
		hj, wj := sorted[j].RiskCount()
		if hi != hj {
			return hi > hj
		}
		if wi != wj {
			return wi > wj
		}
		return strings.ToLower(sorted[i].Alias) < strings.ToLower(sorted[j].Alias)
	})
	for _, b := range sorted {
		h, w := b.RiskCount()
		risk := "–"
		switch {
		case h > 0 && w > 0:
			risk = fmt.Sprintf(i18n.T("%d hoch, %d mittel"), h, w)
		case h > 0:
			risk = fmt.Sprintf(i18n.T("%d hoch"), h)
		case w > 0:
			risk = fmt.Sprintf(i18n.T("%d mittel"), w)
		}
		if h > 0 || w > 0 {
			for _, r := range b.Risks {
				if r.Level >= LvWarn {
					risk += ": " + r.Text
					break
				}
			}
		}
		sup := ""
		if s := SupportFor(b.OSID, b.OSVer); s.Known {
			sup = monthYear(s.End)
			if now.After(s.End) {
				sup = i18n.T("abgelaufen ") + sup
			}
		}
		osl := b.OS
		if b.Kind == KindSwitch {
			osl = strings.TrimSpace(b.Model + " " + b.Firmware)
		}
		p := b.Purpose
		if p != "" && b.PurpSrc != SrcFact {
			p += " (?)"
		}
		rows = append(rows, []string{b.Alias, p, osl, sup, risk})
	}
	d.add(Block{Kind: BHead, Text: i18n.T("Übersicht")})
	d.add(Block{Kind: BTable, Rows: rows})

	// Abhängigkeiten über alle Maschinen
	type use struct {
		roles map[string]bool
		hosts []string
	}
	targets := map[string]*use{}
	var order []string
	own := map[string]string{} // IP → Alias der Maschine selbst
	for _, b := range briefs {
		if b.IP != "" {
			own[b.IP] = b.Alias
		}
	}
	for _, b := range briefs {
		for _, dp := range b.Deps {
			for _, t := range strings.Split(dp.Target, ", ") {
				t = strings.TrimSpace(t)
				if t == "" || t == "?" {
					continue
				}
				host := t
				if i := strings.LastIndexByte(t, ':'); i > 0 && strings.Count(t, ":") == 1 {
					host = t[:i]
				}
				u := targets[host]
				if u == nil {
					u = &use{roles: map[string]bool{}}
					targets[host] = u
					order = append(order, host)
				}
				u.roles[dp.Role] = true
				u.hosts = addUniq(u.hosts, b.Alias)
			}
		}
	}
	sort.SliceStable(order, func(i, j int) bool { return len(targets[order[i]].hosts) > len(targets[order[j]].hosts) })
	var items []string
	for _, t := range order {
		u := targets[t]
		if len(u.hosts) < 2 {
			continue
		}
		var roles []string
		for r := range u.roles {
			roles = append(roles, r)
		}
		sort.Strings(roles)
		name := t
		if a := own[t]; a != "" {
			name += " (" + a + ")"
		}
		items = append(items, fmt.Sprintf(i18n.T("%s (%s) – von %d Maschinen genutzt: %s"), name, strings.Join(roles, ", "), len(u.hosts), strings.Join(firstN(u.hosts, 8), ", ")))
		if len(items) >= 25 {
			break
		}
	}
	if len(items) > 0 {
		d.add(Block{Kind: BHead, Text: i18n.T("Wer hängt von wem ab")})
		d.add(Block{Kind: BList, Items: items})
	}
	if len(failed) > 0 {
		var names []string
		for n := range failed {
			names = append(names, n)
		}
		sort.Strings(names)
		var fl []string
		for _, n := range names {
			fl = append(fl, n+": "+failed[n])
		}
		d.add(Block{Kind: BHead, Text: i18n.T("Ohne Steckbrief")})
		d.add(Block{Kind: BList, Items: fl})
	}
	return d
}
