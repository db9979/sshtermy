package tunnels

import (
	"sort"
	"strings"
)

// HostRated: Ergebnis eines Hosts für Übersicht und Karte.
type HostRated struct {
	Name  string
	Rated []Rated
}

// Edge: ein Ziel außerhalb und wer dorthin tunnelt.
type Edge struct {
	Target string   // Ziel (Vermittler, Cloudflare, host:port, VPN)
	Tool   string   // Werkzeug(e)
	Level  Level    // schlechteste Einordnung
	Hosts  []string // Hosts, die dorthin gehen
}

// Edges: Tunnel aller Hosts nach Ziel zusammengefasst, Rote zuerst.
func Edges(hosts []HostRated) []Edge {
	idx := map[string]int{}
	var out []Edge
	for _, h := range hosts {
		for _, r := range h.Rated {
			tgt := edgeTarget(r)
			k := strings.ToLower(tgt)
			i, ok := idx[k]
			if !ok {
				i = len(out)
				idx[k] = i
				out = append(out, Edge{Target: tgt, Tool: r.Tool, Level: r.Level})
			}
			e := &out[i]
			if !strings.Contains(e.Tool, r.Tool) {
				e.Tool += ", " + r.Tool
			}
			if r.Level > e.Level {
				e.Level = r.Level
			}
			e.Hosts = addUniq(e.Hosts, h.Name)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Level != out[j].Level {
			return out[i].Level > out[j].Level
		}
		return len(out[i].Hosts) > len(out[j].Hosts)
	})
	return out
}

func edgeTarget(r Rated) string {
	switch {
	case r.Toward != "":
		return r.Toward
	case r.Kind == KindVPN:
		return r.Tool
	case r.Kind == KindInbound:
		return "ssh -R " + r.Target
	case r.Target != "":
		return r.Target
	case len(r.Remotes) > 0:
		return r.Remotes[0]
	}
	return r.Tool
}

// MapLines: Karte als Text. mark liefert das Ampelzeichen einer Stufe.
//
//	web01 ─┐
//	db02  ─┼──▶ ngrok  (ngrok)
//	app03 ─┘
func MapLines(edges []Edge, mark func(Level) string) []string {
	w := 0
	for _, e := range edges {
		for _, h := range e.Hosts {
			w = max(w, len([]rune(h)))
		}
	}
	w = min(w, 24)
	var out []string
	for i, e := range edges {
		if i > 0 {
			out = append(out, "")
		}
		n := len(e.Hosts)
		mid := (n - 1) / 2
		for j, h := range e.Hosts {
			name := []rune(h)
			if len(name) > w {
				name = append(name[:w-1], '…')
			}
			pad := string(name) + strings.Repeat(" ", w-len(name))
			var join string
			switch {
			case n == 1:
				join = " ────"
			case j == mid && j == 0:
				join = " ─┬─"
			case j == mid:
				join = " ─┼─"
			case j == 0:
				join = " ─┐ "
			case j == n-1:
				join = " ─┘ "
			default:
				join = " ─┤ "
			}
			line := "  " + pad + join
			if j == mid {
				line += "─▶ " + mark(e.Level) + " " + e.Target
				if !strings.EqualFold(e.Tool, e.Target) {
					line += "  (" + e.Tool + ")"
				}
			}
			out = append(out, strings.TrimRight(line, " "))
		}
	}
	return out
}
