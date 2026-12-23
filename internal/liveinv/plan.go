package liveinv

import (
	"os"
	"os/user"
	"runtime"
	"sort"
	"strings"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
)

// Op: was ein Abgleich mit einem Server vorschlägt.
type Op int

const (
	OpAdd    Op = iota // neu in der Quelle
	OpUpdate           // Name oder Adresse in der Quelle geändert
	OpGone             // nicht mehr in der Quelle (gelöscht oder ausgeschaltet)
	OpSame             // unverändert bzw. schon vorhanden
)

// Change: Vorschlag für einen Server.
type Change struct {
	Op   Op
	Item Item
	// Conn: neue bzw. geänderte Verbindung (OpAdd, OpUpdate); bei OpGone
	// und OpSame die vorhandene.
	Conn domain.Connection
	Why  string // OpUpdate: „Adresse 10.0.0.5 → 10.0.0.9“
	// Adopt: OpSame für eine Verbindung, die es schon gab (gleicher Name
	// oder gleiche Adresse), die aber noch nicht mit der Quelle verknüpft war.
	Adopt bool
	// Ignored: OpAdd für einen Server, den der Nutzer schon einmal abgewählt
	// oder dessen Verbindung er gelöscht hat: abgewählt, Automatik legt ihn
	// nicht wieder an.
	Ignored bool
}

// Conn: neue Verbindung für einen Server der Quelle.
func (s *Source) Conn(it Item) domain.Connection {
	c := domain.Connection{Alias: it.Name, Host: it.Host, Port: 22, Auth: domain.AuthAgent, Username: strings.TrimSpace(s.User)}
	g := s.FolderName()
	if it.Sub != "" {
		g += " / " + it.Sub
	}
	c.Group = domain.NormPath(strings.ReplaceAll(g, `\`, "/"))
	c.Tags = append([]string{string(s.Kind)}, it.Tags...)
	switch {
	case it.Windows:
		// Windows ohne Angabe: PowerShell über WinRM (wie der Netzwerk-Scan)
		c.Protocol, c.Port, c.Auth = domain.ProtoWinRM, 5985, domain.AuthPassword
		if c.Username == "" {
			c.Username = "Administrator"
		}
	case it.Network:
		c.Device = domain.DeviceNetwork
	}
	if c.Username == "" {
		c.Username = defaultUser(s.Kind, it)
	}
	return c
}

// defaultUser: übliche Anmeldenamen je Quelle, sonst der eigene.
func defaultUser(k Kind, it Item) string {
	switch k {
	case Proxmox, Hetzner:
		return "root"
	case AWS:
		os := strings.ToLower(it.OS)
		switch {
		case strings.Contains(os, "ubuntu"):
			return "ubuntu"
		case strings.Contains(os, "debian"):
			return "admin"
		}
		return "ec2-user"
	}
	return localUser()
}

func localUser() string {
	if u, err := user.Current(); err == nil {
		n := u.Username
		if runtime.GOOS == "windows" {
			if i := strings.LastIndex(n, `\`); i >= 0 {
				n = n[i+1:]
			}
		}
		return n
	}
	if n := os.Getenv("USER"); n != "" {
		return n
	}
	return os.Getenv("USERNAME")
}

// Plan vergleicht den Abruf mit den Verbindungen. Reihenfolge: neu,
// geändert, weg, unverändert; darin nach Name.
func Plan(s *Source, r Result, existing []domain.Connection) []Change {
	byID := map[string]domain.Connection{}
	for _, c := range existing {
		byID[c.ID] = c
	}
	seen := map[string]bool{}
	for _, it := range r.NoAddr {
		seen[it.Key] = true // ohne Adresse, aber noch da: nicht „weg“
	}
	used := map[string]bool{} // jede Verbindung höchstens einem Server zuordnen
	for _, l := range s.Links {
		used[l.ConnID] = true
	}
	var out []Change
	for _, it := range r.Items {
		seen[it.Key] = true
		l, linked := s.Links[it.Key]
		if linked {
			if c, ok := byID[l.ConnID]; ok {
				ch := Change{Op: OpSame, Item: it, Conn: c}
				var why []string
				if it.Host != l.Host && c.Host == l.Host && it.Host != "" {
					why = append(why, i18n.T("Adresse ")+c.Host+" → "+it.Host)
					ch.Conn.Host = it.Host
				}
				if it.Name != l.Name && c.Alias == l.Name && it.Name != "" {
					why = append(why, i18n.T("Name ")+c.Alias+" → "+it.Name)
					ch.Conn.Alias = it.Name
				}
				if len(why) > 0 {
					ch.Op, ch.Why = OpUpdate, strings.Join(why, " · ")
				}
				out = append(out, ch)
				continue
			}
		}
		if c, ok := match(it, existing, used); ok {
			used[c.ID] = true
			out = append(out, Change{Op: OpSame, Item: it, Conn: c, Adopt: true})
			continue
		}
		out = append(out, Change{Op: OpAdd, Item: it, Conn: s.Conn(it), Ignored: linked})
	}
	for key, l := range s.Links {
		if seen[key] {
			continue
		}
		if c, ok := byID[l.ConnID]; ok {
			out = append(out, Change{Op: OpGone, Item: Item{Key: key, Name: l.Name, Host: l.Host}, Conn: c})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Op != out[j].Op {
			return out[i].Op < out[j].Op
		}
		return strings.ToLower(out[i].Item.Name) < strings.ToLower(out[j].Item.Name)
	})
	return out
}

// match: vorhandene Verbindung mit gleichem Namen oder gleicher Adresse,
// die noch keiner Quelle gehört.
func match(it Item, existing []domain.Connection, used map[string]bool) (domain.Connection, bool) {
	for _, c := range existing {
		if !used[c.ID] && it.Host != "" && strings.EqualFold(c.Host, it.Host) {
			return c, true
		}
	}
	for _, c := range existing {
		if !used[c.ID] && strings.EqualFold(c.Alias, it.Name) {
			return c, true
		}
	}
	return domain.Connection{}, false
}

// Link merkt eine übernommene oder vorhandene Verbindung zu einem Server.
func (s *Source) Link(it Item, connID string) {
	if s.Links == nil {
		s.Links = map[string]Link{}
	}
	s.Links[it.Key] = Link{ConnID: connID, Name: it.Name, Host: it.Host}
}

// Unlink vergisst einen Server (nach dem Löschen der Verbindung).
func (s *Source) Unlink(key string) { delete(s.Links, key) }

// Ignore merkt einen abgewählten Server: er wird weiter gezeigt, aber
// nicht mehr vorausgewählt oder automatisch angelegt.
func (s *Source) Ignore(it Item) {
	if s.Links == nil {
		s.Links = map[string]Link{}
	}
	s.Links[it.Key] = Link{Name: it.Name, Host: it.Host}
}

// Forget: Server, die nicht mehr in der Quelle stehen und keine
// Verbindung haben, aus der Liste der Verknüpfungen streichen.
func (s *Source) Forget(r Result, existing []domain.Connection) {
	ids := map[string]bool{}
	for _, c := range existing {
		ids[c.ID] = true
	}
	seen := map[string]bool{}
	for _, it := range append(append([]Item(nil), r.Items...), r.NoAddr...) {
		seen[it.Key] = true
	}
	for k, l := range s.Links {
		if !seen[k] && !ids[l.ConnID] {
			delete(s.Links, k)
		}
	}
}

// Counts: neu, geändert, weg.
func Counts(ch []Change) (add, upd, gone int) {
	for _, c := range ch {
		switch c.Op {
		case OpAdd:
			add++
		case OpUpdate:
			upd++
		case OpGone:
			gone++
		}
	}
	return
}
