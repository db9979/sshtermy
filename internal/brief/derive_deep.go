package brief

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/i18n"
)

// nameAddr: „klebdc01 (172.31.1.17)“, wenn die Adresse eine gespeicherte
// Verbindung ist; „172.31.1.17:445“ → „klebdc01 (172.31.1.17:445)“.
func (b *Brief) nameAddr(t string) string {
	if len(b.Names) == 0 || t == "" {
		return t
	}
	h, _ := splitTarget(t)
	if n := b.Names[strings.ToLower(h)]; n != "" && !strings.EqualFold(n, h) {
		return n + " (" + t + ")"
	}
	return t
}

// deepDeps: Abhängigkeiten aus Konfigdateien und KI, Namen statt Adressen.
func (b *Brief) deepDeps() {
	have := map[string]bool{}
	for _, d := range b.Deps {
		h, _ := splitTarget(d.Target)
		have[strings.ToLower(h)+"|"+d.Role] = true
	}
	add := func(role, target, detail string) {
		h, _ := splitTarget(target)
		if have[strings.ToLower(h)+"|"+role] {
			return
		}
		have[strings.ToLower(h)+"|"+role] = true
		b.Deps = append(b.Deps, Dep{Role: role, Target: target, Detail: detail})
	}
	for _, c := range b.CfgDeps {
		add(i18n.T(c.Role), c.Target, i18n.T("aus ")+c.Source)
	}
	if b.Deep != nil {
		for _, c := range b.Deep.Deps {
			add(c.Role, c.Target, i18n.T("KI-Tiefenanalyse, unbestätigt"))
		}
	}
	for i := range b.Deps {
		for _, t := range strings.Split(b.Deps[i].Target, ", ") {
			if n := b.nameAddr(t); n != t {
				b.Deps[i].Target = strings.Replace(b.Deps[i].Target, t, n, 1)
			}
		}
	}
}

// Users: wer die Maschine nutzt (eingehende Verbindungen, auch aus früheren
// Läufen der letzten 30 Tage).
func (b *Brief) Users() []Dep {
	type agg struct {
		ports []string
		count int
		seen  time.Time
	}
	by := map[string]*agg{}
	var order []string
	for _, p := range b.Inbound {
		a := by[p.Addr]
		if a == nil {
			a = &agg{}
			by[p.Addr] = a
			order = append(order, p.Addr)
		}
		n := portNames[p.Port]
		if n == "" {
			n = strconv.Itoa(p.Port)
		} else {
			n += " " + strconv.Itoa(p.Port)
		}
		a.ports = addUniq(a.ports, n)
		a.count += p.Count
		if p.Seen.After(a.seen) {
			a.seen = p.Seen
		}
	}
	sort.SliceStable(order, func(i, j int) bool { return by[order[i]].count > by[order[j]].count })
	var out []Dep
	for _, addr := range order {
		a := by[addr]
		d := Dep{Role: strings.Join(a.ports, ", "), Target: b.nameAddr(addr)}
		if !a.seen.IsZero() && b.At.Sub(a.seen) > 12*time.Hour {
			d.Detail = i18n.T("zuletzt ") + dateDE(a.seen)
		}
		out = append(out, d)
	}
	return out
}

// ---------------------------------------------------------------- Risiken

func (b *Brief) deepRisks(now time.Time) {
	if b.Kind == KindLinux && b.Priv == "user" {
		b.add("priv", LvNote, false, i18n.T("Ohne root erfasst: Prozesse hinter manchen Ports, fremde Crontabs und Datenbanken fehlen (s = mit sudo neu erfassen)."))
	}
	osOK := false
	if s := SupportFor(b.OSID, b.OSVer); s.Known && (!now.After(s.End) || b.Pro == "true" && s.ExtEnd.After(now)) {
		osOK = true
	}
	for _, v := range b.Versions {
		if v.End == "" || !v.Running {
			continue
		}
		end, err := time.Parse("2006-01-02", v.End)
		if err != nil {
			continue
		}
		distro := v.Pkg == "dpkg" || v.Pkg == "rpm"
		name := appName(v.Name) + " " + v.Branch
		where := ""
		if strings.HasPrefix(v.Pkg, "ct:") {
			where = " (" + i18n.T("Container ") + strings.TrimPrefix(v.Pkg, "ct:") + ")"
		}
		switch {
		case now.After(end) && distro && osOK:
			// die Distribution pflegt weiter
		case now.After(end):
			b.add("ver:"+v.Name+":"+v.Branch, LvWarn, false, fmt.Sprintf(i18n.T("%s ohne Support seit %s%s."), name, monthYear(end), where))
		case end.Sub(now) < 180*24*time.Hour && !(distro && osOK):
			b.add("ver:"+v.Name+":"+v.Branch, LvNote, false, fmt.Sprintf(i18n.T("%s: Support endet %s%s."), name, monthYear(end), where))
		}
	}
	if b.Kind == KindLinux && b.Priv != "" {
		switch {
		case len(b.Backups) == 0 && (b.Virt == "" || b.Virt == "none"):
			b.add("nobackup", LvWarn, true, i18n.T("Keine Sicherung auf der Maschine erkennbar (unbestätigt, vielleicht von außen)."))
		case len(b.Backups) == 0:
			b.add("nobackup", LvNote, true, i18n.T("Keine Sicherung auf der Maschine erkennbar, vielleicht über den Hypervisor (unbestätigt)."))
		}
		for _, x := range b.Backups {
			if !x.Last.IsZero() && now.Sub(x.Last) > 7*24*time.Hour {
				b.add("backup:"+x.Tool, LvWarn, false, fmt.Sprintf(i18n.T("Letzte Sicherung (%s) vor %d Tagen."), x.Tool, int(now.Sub(x.Last).Hours()/24)))
			}
		}
	}
	var noRestart, oldImg []string
	for _, c := range b.Containers {
		if c.State != "running" {
			continue
		}
		label := orStr(c.Service, c.Name)
		if c.Health == "unhealthy" {
			b.add("unhealthy:"+c.Name, LvWarn, false, fmt.Sprintf(i18n.T("Container %s meldet „unhealthy“."), label))
		}
		if c.Restart == "no" {
			noRestart = append(noRestart, label)
		}
		if !c.ImageAt.IsZero() && b.At.Sub(c.ImageAt) > 365*24*time.Hour {
			oldImg = append(oldImg, fmt.Sprintf("%s (%d)", label, c.ImageAt.Year()))
		}
	}
	if len(noRestart) > 0 {
		b.add("norestart", LvNote, false, fmt.Sprintf(i18n.T("%d Container starten nach einem Neustart nicht von selbst (restart: no): %s."), len(noRestart), strings.Join(firstN(noRestart, 5), ", ")))
	}
	if len(oldImg) > 0 {
		b.add("oldimg", LvNote, false, fmt.Sprintf(i18n.T("%d Container mit Image älter als ein Jahr: %s."), len(oldImg), strings.Join(firstN(oldImg, 5), ", ")))
	}
	for _, s := range b.StorageBad {
		b.add("storage:"+s, LvHigh, false, s+".")
	}
	for _, n := range b.NICs {
		if n.State == "up" && n.Mbit > 0 && n.Mbit < 1000 {
			b.add("nic:"+n.Name, LvNote, false, fmt.Sprintf(i18n.T("Netzwerkkarte %s läuft nur mit %d Mbit/s."), n.Name, n.Mbit))
		}
	}
	if b.Deep != nil {
		for _, n := range b.Deep.Notes {
			b.add("deep:"+shortKey(n), LvNote, true, n+" "+i18n.T("(KI, unbestätigt)"))
		}
	}
}

func (b *Brief) deepOpen(f map[string]string) {
	if b.Kind == KindLinux && b.Priv != "" && f["backup"] == "" {
		var tools []string
		for _, x := range b.Backups {
			tools = addUniq(tools, x.Tool)
		}
		b.Open = append(b.Open, Open{Key: "backup", Text: i18n.T("Wie wird die Maschine gesichert?"), Guess: strings.Join(tools, ", ")})
	}
}

func appName(n string) string {
	switch n {
	case "postgresql":
		return "PostgreSQL"
	case "mysql":
		return "MySQL"
	case "mariadb":
		return "MariaDB"
	case "php":
		return "PHP"
	case "nodejs":
		return "Node.js"
	case "python":
		return "Python"
	case "redis":
		return "Redis"
	case "mongodb":
		return "MongoDB"
	case "elasticsearch":
		return "Elasticsearch"
	case "tomcat":
		return "Tomcat"
	case "java":
		return "Java"
	case "apache":
		return "Apache"
	case "haproxy":
		return "HAProxy"
	case "caddy":
		return "Caddy"
	case "mssql":
		return "SQL Server"
	}
	return n
}

// ---------------------------------------------------------------- Dokument

// deepDocument: Abschnitte der tieferen Inventur.
func (b *Brief) deepDocument(d *Doc, now time.Time) {
	if us := b.Users(); len(us) > 0 {
		var items []string
		for _, u := range us {
			t := u.Target + " → " + u.Role
			if u.Detail != "" {
				t += " (" + u.Detail + ")"
			}
			items = append(items, t)
		}
		d.add(Block{Kind: BHead, Text: i18n.T("Wer nutzt die Maschine (eingehend)")})
		d.add(Block{Kind: BList, Items: firstN(items, 20)})
	}
	if len(b.Sites) > 0 {
		d.add(Block{Kind: BHead, Text: i18n.T("IIS-Seiten")})
		d.add(Block{Kind: BList, Items: firstN(b.Sites, 20)})
	}
	if len(b.SvcAcct) > 0 {
		d.add(Block{Kind: BPara, Text: i18n.T("Dienste unter eigenen Konten: ") + strings.Join(firstN(b.SvcAcct, 12), ", ") + "."})
	}
	if len(b.ComposeDeps) > 0 {
		d.add(Block{Kind: BPara, Text: i18n.T("Container untereinander: ") + strings.Join(b.ComposeDeps, ", ") + "."})
	}
	if len(b.Versions) > 0 {
		rows := [][]string{{i18n.T("Software"), i18n.T("Version"), i18n.T("Support bis"), i18n.T("Herkunft")}}
		for _, v := range b.Versions {
			if !v.Running && v.Name == "python" {
				continue // System-Python
			}
			end := "–"
			if t, err := time.Parse("2006-01-02", v.End); err == nil {
				end = monthYear(t)
				if now.After(t) {
					end = i18n.T("beendet ") + end
				}
			}
			src := i18n.T("von Hand")
			if b.Kind == KindWindows {
				src = i18n.T("installiert")
			}
			switch {
			case v.Pkg == "dpkg" || v.Pkg == "rpm":
				src = i18n.T("Paket der Distribution")
			case strings.HasPrefix(v.Pkg, "ct:"):
				src = i18n.T("Container ") + strings.TrimPrefix(v.Pkg, "ct:")
			}
			if !v.Running {
				src += ", " + i18n.T("läuft nicht")
			}
			rows = append(rows, []string{appName(v.Name), v.Version, end, src})
		}
		if len(rows) > 1 {
			d.add(Block{Kind: BHead, Text: i18n.T("Software-Versionen")})
			d.add(Block{Kind: BTable, Rows: rows})
		}
	}
	if len(b.Data) > 0 || len(b.DBs) > 0 || len(b.Volumes) > 0 || len(b.Backups) > 0 || b.Kind == KindLinux && b.Priv != "" {
		var items []string
		if len(b.Data) > 0 {
			var xs []string
			for _, x := range firstData(b.Data, 6) {
				xs = append(xs, x.Path+" "+gb(x.KB))
			}
			items = append(items, i18n.T("Größte Ordner: ")+strings.Join(xs, ", "))
		}
		if len(b.DBs) > 0 {
			var xs []string
			for _, x := range b.DBs {
				xs = append(xs, fmt.Sprintf("%s/%s %s", x.Engine, x.Name, gb(x.Bytes/1024)))
			}
			items = append(items, i18n.T("Datenbanken: ")+strings.Join(firstN(xs, 10), ", "))
		}
		if len(b.Volumes) > 0 {
			var xs []string
			for _, x := range firstData(b.Volumes, 6) {
				xs = append(xs, x.Path+" "+gb(x.KB))
			}
			items = append(items, i18n.T("Docker-Volumes: ")+strings.Join(xs, ", "))
		}
		if len(b.Backups) > 0 {
			var xs []string
			for _, x := range b.Backups {
				t := x.Tool + " (" + i18n.T(x.How)
				if !x.Last.IsZero() {
					t += ", " + i18n.T("zuletzt ") + dateDE(x.Last)
				}
				xs = append(xs, t+")")
			}
			items = append(items, i18n.T("Sicherung: ")+strings.Join(xs, ", "))
		} else if b.Kind == KindLinux {
			items = append(items, i18n.T("Sicherung: auf der Maschine nichts erkennbar"))
		}
		d.add(Block{Kind: BHead, Text: i18n.T("Daten und Sicherung")})
		d.add(Block{Kind: BList, Items: items})
	}
	if cs := b.containerRows(); len(cs) > 1 {
		d.add(Block{Kind: BHead, Text: i18n.T("Container")})
		d.add(Block{Kind: BTable, Rows: cs})
	}
	if len(b.HostsFile) > 0 {
		d.add(Block{Kind: BPara, Text: i18n.T("Feste Namen in /etc/hosts: ") + strings.Join(firstN(b.HostsFile, 12), ", ") + "."})
	}
	if b.Deep != nil && b.Deep.Flow != "" {
		d.add(Block{Kind: BHead, Text: i18n.T("Datenfluss (KI-Tiefenanalyse, unbestätigt)")})
		d.add(Block{Kind: BPara, Text: b.Deep.Flow})
		if len(b.Deep.Commands) > 0 {
			d.add(Block{Kind: BPara, Text: i18n.T("Zusätzlich gelesen: ") + strings.Join(firstN(b.Deep.Commands, 12), "; ")})
		}
	}
}

func firstData(xs []DataDir, n int) []DataDir {
	ys := append([]DataDir(nil), xs...)
	sort.SliceStable(ys, func(i, j int) bool { return ys[i].KB > ys[j].KB })
	if len(ys) > n {
		ys = ys[:n]
	}
	return ys
}

// containerRows: laufende Container mit Netz, Volumes, Zustand.
func (b *Brief) containerRows() [][]string {
	rows := [][]string{{i18n.T("Container"), i18n.T("Netze"), i18n.T("Daten"), i18n.T("Zustand")}}
	for _, c := range b.Containers {
		if c.State != "running" || c.Restart == "" && c.Health == "" && len(c.Networks) == 0 && len(c.Mounts) == 0 {
			continue
		}
		var ms []string
		for _, m := range c.Mounts {
			t, rest, _ := strings.Cut(m, ":")
			src, dst, _ := strings.Cut(rest, ">")
			if t == "volume" {
				if i := strings.Index(src, "/volumes/"); i >= 0 {
					src = strings.TrimSuffix(src[i+9:], "/_data")
				}
			}
			ms = append(ms, src+" → "+dst)
		}
		st := []string{}
		if c.Health != "" {
			st = append(st, c.Health)
		}
		if c.Restart != "" {
			st = append(st, "restart: "+c.Restart)
		}
		if !c.ImageAt.IsZero() {
			st = append(st, i18n.T("Image von ")+dateDE(c.ImageAt))
		}
		if len(c.Env) > 0 {
			st = append(st, i18n.T("Variablen: ")+strings.Join(firstN(c.Env, 6), " "))
		}
		rows = append(rows, []string{orStr(c.Service, c.Name), strings.Join(c.Networks, ", "), strings.Join(firstN(ms, 4), "\n"), strings.Join(st, "\n")})
	}
	return rows
}

// hardwareRows: GPU, Netzwerkkarten, Speicher, BIOS für die Steckbrief-Tabelle.
func (b *Brief) hardwareRows(row func(k, v string)) {
	var gs []string
	for _, g := range b.GPUs {
		t := g.Name
		if g.MemMB > 0 {
			t += fmt.Sprintf(", %s", gb(uint64(g.MemMB)*1024))
		}
		if g.Driver != "" {
			t += ", " + i18n.T("Treiber ") + g.Driver
		}
		gs = append(gs, t)
	}
	row("GPU", strings.Join(gs, "; "))
	var ns []string
	for _, n := range b.NICs {
		t := n.Name
		if n.Mbit > 0 {
			t += fmt.Sprintf(" %d Mbit/s", n.Mbit)
		}
		if n.State != "" && n.State != "up" {
			t += " (" + n.State + ")"
		}
		ns = append(ns, t)
	}
	row(i18n.T("Netzwerk"), strings.Join(firstN(ns, 6), ", "))
	row(i18n.T("Speicher"), strings.Join(firstN(b.Storage, 6), ", "))
	bios := b.BIOS
	if b.Board != "" {
		bios = strings.TrimSpace(b.Board + " · BIOS " + bios)
	}
	row("BIOS", bios)
	row(i18n.T("Seriennummer"), b.Serial)
}

// GPUShort: „NVIDIA GB10“ für die Manager-Spalte.
func (b *Brief) GPUShort() string {
	var gs []string
	for _, g := range b.GPUs {
		gs = append(gs, g.Name)
	}
	return strings.Join(gs, ", ")
}
