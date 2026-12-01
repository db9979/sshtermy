package containers

import (
	"sort"
	"strings"
)

// PruneScript listet, was Aufräumen entfernen würde (nur lesend).
func PruneScript(runtime string, sudo bool) string {
	b := runtime
	if sudo {
		b = "sudo -n " + runtime
	}
	return `B="` + b + `"
echo @containers; $B ps -a --filter status=exited --filter status=created --filter status=dead --format '{{.ID}}|{{.Names}}|{{.Image}}|{{.Status}}' 2>&1
echo @images; $B images --format '{{.ID}}|{{.Repository}}:{{.Tag}}|{{.Size}}|{{.CreatedSince}}' 2>&1
echo @dangling; $B images -q --filter dangling=true 2>/dev/null
echo @used; ids=$($B ps -aq 2>/dev/null); [ -n "$ids" ] && $B inspect -f '{{.Image}}|{{range $k, $v := .NetworkSettings.Networks}}{{$k}} {{end}}' $ids 2>/dev/null
echo @volumes; $B volume ls -q --filter dangling=true 2>/dev/null
echo @networks; $B network ls --format '{{.ID}}|{{.Name}}|{{.Driver}}' 2>/dev/null
echo @df; $B system df --format '{{.Type}}|{{.Size}}|{{.Reclaimable}}' 2>/dev/null
echo @done
`
}

// PruneItem: ein Ding, das weg könnte.
type PruneItem struct {
	ID, Name, Info string
	Named          bool // Volume mit eigenem Namen (nicht anonym)
}

// PruneKind: was aufgeräumt wird.
type PruneKind int

const (
	PruneContainers PruneKind = iota // gestoppte Container
	PruneDangling                    // Images ohne Namen
	PruneImages                      // alle ungenutzten Images (wie -a)
	PruneVolumes                     // ungenutzte Volumes (Daten weg!)
	PruneNetworks                    // ungenutzte eigene Netze
	PruneBuild                       // Build-Cache
	PruneAll                         // wie system prune -a: 0, 2, 4, 5
)

// PrunePlan: Ergebnis von PruneScript.
type PrunePlan struct {
	Runtime     string
	Sudo        bool
	Containers  []PruneItem
	Dangling    []PruneItem
	Unused      []PruneItem
	Volumes     []PruneItem
	Networks    []PruneItem
	BuildCache  string // Größe laut system df ("" = unbekannt/keiner)
	Reclaimable map[string]string
	Errors      []string
	Done        bool
}

// ParsePrune liest die Ausgabe von PruneScript.
func ParsePrune(out, runtime string, sudo bool) PrunePlan {
	p := PrunePlan{Runtime: runtime, Sudo: sudo, Reclaimable: map[string]string{}}
	sec := ""
	var images []PruneItem
	dangling := map[string]bool{}
	usedImg := map[string]bool{}
	usedNet := map[string]bool{}
	for _, l := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		if strings.HasPrefix(l, "@") && !strings.Contains(l, "|") {
			sec = l[1:]
			if sec == "done" {
				p.Done = true
			}
			continue
		}
		f := strings.Split(l, "|")
		switch sec {
		case "containers":
			if len(f) < 4 {
				p.Errors = append(p.Errors, l)
				continue
			}
			p.Containers = append(p.Containers, PruneItem{ID: f[0], Name: f[1], Info: f[2] + " · " + f[3]})
		case "images":
			if len(f) < 4 {
				p.Errors = append(p.Errors, l)
				continue
			}
			images = append(images, PruneItem{ID: f[0], Name: f[1], Info: f[2] + " · " + f[3]})
		case "dangling":
			dangling[l] = true
		case "used":
			usedImg[shortID(f[0])] = true
			if len(f) > 1 {
				for _, n := range strings.Fields(f[1]) {
					usedNet[n] = true
				}
			}
		case "volumes":
			p.Volumes = append(p.Volumes, PruneItem{ID: l, Name: l, Named: !anonVolume(l)})
		case "networks":
			if len(f) < 3 {
				continue
			}
			switch f[1] {
			case "bridge", "host", "none", "podman":
				continue
			}
			if f[2] == "null" || f[2] == "host" || usedNet[f[1]] {
				continue
			}
			p.Networks = append(p.Networks, PruneItem{ID: f[0], Name: f[1], Info: f[2]})
		case "df":
			if len(f) >= 3 {
				p.Reclaimable[f[0]] = f[2]
				if strings.HasPrefix(strings.ToLower(f[0]), "build") && ParseSize(f[1]) > 0 {
					p.BuildCache = f[1]
				}
			}
		}
	}
	for _, im := range images {
		if usedImg[shortID(im.ID)] || usedByPrefix(usedImg, im.ID) {
			continue
		}
		if dangling[im.ID] {
			p.Dangling = append(p.Dangling, im)
		}
		p.Unused = append(p.Unused, im)
	}
	sort.SliceStable(p.Volumes, func(i, j int) bool { return !p.Volumes[i].Named && p.Volumes[j].Named })
	return p
}

func usedByPrefix(used map[string]bool, id string) bool {
	for u := range used {
		if MatchID(u, id) {
			return true
		}
	}
	return false
}

// anonVolume: anonyme Volumes heißen wie eine 64-stellige Hex-ID.
func anonVolume(n string) bool {
	if len(n) != 64 {
		return false
	}
	for _, r := range n {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f') {
			return false
		}
	}
	return true
}

// Items: was die Art entfernt.
func (p PrunePlan) Items(k PruneKind) []PruneItem {
	switch k {
	case PruneContainers:
		return p.Containers
	case PruneDangling:
		return p.Dangling
	case PruneImages:
		return p.Unused
	case PruneVolumes:
		return p.Volumes
	case PruneNetworks:
		return p.Networks
	case PruneAll:
		var out []PruneItem
		out = append(out, p.Containers...)
		out = append(out, p.Unused...)
		out = append(out, p.Networks...)
		return out
	}
	return nil
}

// Command: Befehl, der genau diese Dinge entfernt ("" = nichts zu tun).
// Gestoppte Container zuerst, sonst hängen Images und Netze noch an ihnen.
func (p PrunePlan) Command(k PruneKind) string {
	b := p.Runtime
	if p.Sudo {
		b = "sudo " + b
	}
	ids := func(l []PruneItem, name bool) string {
		var out []string
		for _, it := range l {
			v := it.ID
			if name {
				v = it.Name
			}
			out = append(out, q(v))
		}
		return strings.Join(out, " ")
	}
	var parts []string
	addC := func() {
		if len(p.Containers) > 0 {
			parts = append(parts, b+" rm "+ids(p.Containers, false))
		}
	}
	addI := func(l []PruneItem) {
		if len(l) > 0 {
			parts = append(parts, b+" rmi "+ids(l, false))
		}
	}
	addN := func() {
		if len(p.Networks) > 0 {
			parts = append(parts, b+" network rm "+ids(p.Networks, true))
		}
	}
	addB := func() {
		if p.BuildCache != "" && p.Runtime == "docker" {
			parts = append(parts, b+" builder prune -f")
		}
	}
	switch k {
	case PruneContainers:
		addC()
	case PruneDangling:
		addI(p.Dangling)
	case PruneImages:
		addI(p.Unused)
	case PruneVolumes:
		if len(p.Volumes) > 0 {
			parts = append(parts, b+" volume rm "+ids(p.Volumes, true))
		}
	case PruneNetworks:
		addN()
	case PruneBuild:
		addB()
	case PruneAll:
		addC()
		addI(p.Unused)
		addN()
		addB()
	}
	return strings.Join(parts, "; ")
}
