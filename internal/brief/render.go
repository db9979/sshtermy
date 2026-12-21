package brief

import (
	"fmt"
	"html"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/i18n"
)

// Bausteine eines Dokuments: daraus entstehen Terminalansicht, Markdown,
// HTML und PDF.
const (
	BTitle = iota // Überschrift 1
	BSub          // kleine Zeile unter dem Titel
	BLead         // Zweck, hervorgehoben
	BHead         // Überschrift 2
	BTable        // Rows[0] = Kopf (leer = Schlüssel/Wert ohne Kopf)
	BList
	BPara
	BBreak // Seitenumbruch (PDF), sonst Trennlinie
	BCode  // Text als Codeblock (Mermaid), nur Markdown und HTML
)

// Block: ein Baustein.
type Block struct {
	Kind  int
	Text  string
	Rows  [][]string
	Items []string
	Marks []int // BList: Stufe je Punkt (Risiken), -1 = keine
}

// Doc: ein Dokument.
type Doc struct {
	Title  string
	Blocks []Block
}

func (d *Doc) add(b Block) { d.Blocks = append(d.Blocks, b) }

// Platform: „Nutanix-VM, 1 vCPU, 1,8 GB RAM, 40 GB Disk (44 %)“.
func (b *Brief) Platform() string {
	p := []string{b.PlatformShort()}
	if p[0] == "" {
		p = nil
	}
	for i, d := range b.Disks {
		if i >= 3 {
			break
		}
		t := gb(d.TotalKB) + " Disk"
		if d.Mount != "/" && d.Mount != "C:" {
			t += " " + d.Mount
		}
		p = append(p, fmt.Sprintf("%s (%d %%)", t, d.Pct()))
	}
	return strings.Join(p, ", ")
}

// PlatformShort: Plattform, Kerne und RAM ohne Platten (Manager).
func (b *Brief) PlatformShort() string {
	var p []string
	if v := b.platformName(); v != "" {
		p = append(p, v)
	}
	if b.CPUs > 0 {
		p = append(p, fmt.Sprintf("%d vCPU", b.CPUs))
		if b.Virt == "none" || b.Virt == "" && b.Kind == KindWindows {
			p[len(p)-1] = fmt.Sprintf(i18n.T("%d Kerne"), b.CPUs)
		}
	}
	if b.MemKB > 0 {
		p = append(p, gb(b.MemKB)+" RAM")
	}
	return strings.Join(p, ", ")
}

// hardwareName: „Dell Inc.“ + „Dell Pro Max …“ → „Dell Pro Max …“.
func (b *Brief) hardwareName() string {
	v := strings.Join(strings.Fields(b.Vendor), " ")
	p := strings.Join(strings.Fields(b.Product), " ")
	if f := strings.Fields(v); len(f) > 0 && strings.HasPrefix(strings.ToLower(p), strings.ToLower(f[0])) {
		return p
	}
	return strings.TrimSpace(v + " " + p)
}

// UptimeText: „3 Std. (seit 07:12)“, „12 Tage (seit 09.12.2026)“.
func (b *Brief) UptimeText(now time.Time) string {
	if b.Boot.IsZero() {
		return ""
	}
	d := now.Sub(b.Boot)
	since := dateDE(b.Boot)
	if b.Boot.Local().YearDay() == now.Local().YearDay() && b.Boot.Local().Year() == now.Local().Year() {
		since = b.Boot.Local().Format("15:04")
	}
	var n string
	switch {
	case d < time.Hour:
		n = fmt.Sprintf(i18n.T("%d Min."), int(d.Minutes()))
	case d < 48*time.Hour:
		n = fmt.Sprintf(i18n.T("%d Std."), int(d.Hours()))
	default:
		n = fmt.Sprintf(i18n.T("%d Tage"), int(d.Hours()/24))
	}
	return n + " (" + i18n.T("seit ") + since + ")"
}

func (b *Brief) platformName() string {
	v, p := strings.ToLower(b.Vendor), strings.ToLower(b.Product)
	switch {
	case strings.Contains(v, "nutanix") || strings.Contains(p, "ahv"):
		return i18n.T("Nutanix-VM")
	case b.Virt == "vmware" || strings.Contains(v, "vmware"):
		return i18n.T("VMware-VM")
	case strings.Contains(v, "amazon") || strings.Contains(p, "ec2"):
		return "AWS EC2"
	case strings.Contains(v, "google"):
		return "Google Cloud"
	case b.Virt == "microsoft" && strings.Contains(p, "virtual machine"):
		return i18n.T("Hyper-V-VM")
	case b.Virt == "kvm" || b.Virt == "qemu":
		if strings.Contains(p, "proxmox") || strings.Contains(v, "proxmox") {
			return i18n.T("Proxmox-VM")
		}
		return i18n.T("KVM-VM")
	case b.Virt == "xen":
		return i18n.T("Xen-VM")
	case b.Virt == "lxc" || b.Virt == "lxc-libvirt":
		return i18n.T("LXC-Container")
	case b.Virt == "openvz":
		return i18n.T("OpenVZ-Container")
	case b.Virt == "wsl":
		return "WSL"
	case b.Virt == "docker" || b.Virt == "podman":
		return i18n.T("Container (Docker/Podman)")
	case b.Virt == "oracle":
		return i18n.T("VirtualBox-VM")
	case b.Virt == "none" && (b.Vendor != "" || b.Product != ""):
		return i18n.T("Hardware: ") + b.hardwareName()
	case b.Virt == "none":
		return i18n.T("Hardware")
	case b.Virt != "":
		return b.Virt
	}
	if b.Vendor != "" || b.Product != "" {
		return b.hardwareName()
	}
	return ""
}

func gb(kb uint64) string {
	g := float64(kb) / 1024 / 1024
	switch {
	case g >= 10:
		return fmt.Sprintf("%.0f GB", g)
	case g >= 1:
		s := fmt.Sprintf("%.1f GB", g)
		if !i18n.English() {
			s = strings.Replace(s, ".", ",", 1)
		}
		return s
	}
	return fmt.Sprintf("%.0f MB", float64(kb)/1024)
}

func dateDE(t time.Time) string {
	if i18n.English() {
		return t.Local().Format("2006-01-02")
	}
	return t.Local().Format("02.01.2006")
}

func purposeSuffix(src string) string {
	switch src {
	case SrcAI:
		return " " + i18n.T("(Vermutung der KI, unbestätigt)")
	case SrcRule:
		return " " + i18n.T("(abgeleitet, unbestätigt)")
	}
	return ""
}

// Document: der Steckbrief als Dokument. notes: bestätigte Antworten.
func (b *Brief) Document(now time.Time, notes []string) Doc {
	d := Doc{Title: orStr(b.Alias, b.Hostname)}
	d.add(Block{Kind: BTitle, Text: d.Title})
	src := i18n.T("Inventur per Skript, nur lesend")
	switch b.Priv {
	case "root", "sudo":
		src = i18n.T("Inventur per Skript, nur lesend, mit root-Rechten")
	case "user":
		src = i18n.T("Inventur per Skript, nur lesend, ohne root")
	}
	if b.Kind == KindSwitch {
		src = i18n.T("aus Übersicht und gesicherter Konfiguration, nur lesend")
	}
	d.add(Block{Kind: BSub, Text: fmt.Sprintf(i18n.T("Stand: %s (%s)"), dateDE(b.At), src)})
	if b.Purpose != "" {
		d.add(Block{Kind: BLead, Text: b.Purpose + purposeSuffix(b.PurpSrc)})
	}

	// Steckbrief
	var kv [][]string
	row := func(k, v string) {
		if strings.TrimSpace(v) != "" {
			kv = append(kv, []string{k, v})
		}
	}
	ip := b.IP
	if ip != "" {
		switch {
		case b.DNSName != "":
			ip += " (" + b.DNSName + ")"
		case b.DNSChecked:
			ip += " " + i18n.T("(kein DNS-Eintrag)")
		}
	}
	if len(b.IPs) > 0 {
		ip += ", " + strings.Join(firstN(b.IPs, 4), ", ")
	}
	row("IP", ip)
	if b.Hostname != "" && !strings.EqualFold(b.Hostname, b.Alias) {
		row(i18n.T("Name"), b.Hostname)
	}
	if b.Kind == KindSwitch {
		row(i18n.T("Modell"), b.Model)
		fw := b.Firmware
		if fw != "" {
			fw += " " + i18n.T("(Firmware-Hinweise: F6 › s)")
		}
		row("Firmware", fw)
		if b.PortsAll > 0 {
			row("Ports", fmt.Sprintf(i18n.T("%d von %d aktiv"), b.PortsUp, b.PortsAll))
		}
		if len(b.VLANs) > 0 {
			row("VLANs", strings.Join(firstN(b.VLANs, 20), ", "))
		}
		if len(b.Uplinks) > 0 {
			row("Uplinks", strings.Join(b.Uplinks, "; "))
		}
		if !b.LastBackup.IsZero() {
			row(i18n.T("Sicherung"), dateDE(b.LastBackup))
		}
		row("Uptime", b.Uptime)
	} else {
		row(i18n.T("Plattform"), b.Platform())
		osl := b.OS
		if b.Kernel != "" && b.Kind == KindLinux {
			osl += ", Kernel " + kernelShort(b.Kernel)
		}
		if t := b.SupportText(now); t != "" {
			osl += " – " + t
		}
		row("OS", osl)
		if !b.Boot.IsZero() {
			row("Uptime", b.UptimeText(now))
		}
		row(i18n.T("Verwaltung"), strings.Join(b.Manage, ", "))
		b.hardwareRows(row)
		if b.Packages > 0 {
			row(i18n.T("Paketanzahl"), fmt.Sprint(b.Packages))
		}
	}
	d.add(Block{Kind: BHead, Text: i18n.T("Steckbrief")})
	d.add(Block{Kind: BTable, Rows: append([][]string{nil}, kv...)})

	// Dienste
	if len(b.Services) > 0 {
		rows := [][]string{{i18n.T("Dienst"), i18n.T("Zweck"), "Port"}}
		for _, s := range b.Services {
			name := s.Name
			if s.Detail != "" {
				name += "\n" + s.Detail
			}
			p := s.Purpose
			if s.Guess && p != "" {
				p += " " + i18n.T("(unbestätigt)")
			}
			if p == "" {
				p = "?"
			}
			rows = append(rows, []string{name, p, strings.Join(s.Ports, ", ")})
		}
		d.add(Block{Kind: BHead, Text: i18n.T("Dienste und Ports")})
		d.add(Block{Kind: BTable, Rows: rows})
	}
	var more []string
	if len(b.Cron) > 0 {
		var cr []string
		for _, c := range b.Cron {
			cr = append(cr, cronShort(c))
		}
		more = append(more, "Cron: "+strings.Join(firstN(cr, 8), "; ")+".")
	}
	if len(b.Tasks) > 0 {
		more = append(more, i18n.T("Aufgabenplanung: ")+strings.Join(firstN(b.Tasks, 8), "; ")+".")
	}
	if len(b.Exports) > 0 {
		more = append(more, i18n.T("NFS-Freigaben: ")+strings.Join(b.Exports, ", ")+".")
	}
	if rest := b.otherRunning(); len(rest) > 0 {
		more = append(more, i18n.T("Weitere Dienste: ")+strings.Join(firstN(rest, 14), ", ")+".")
	}
	for _, m := range more {
		d.add(Block{Kind: BPara, Text: m})
	}

	if len(b.Deps) > 0 {
		var items []string
		for _, x := range b.Deps {
			t := x.Role + " " + x.Target
			if x.Detail != "" {
				t += " (" + x.Detail + ")"
			}
			items = append(items, t)
		}
		d.add(Block{Kind: BHead, Text: i18n.T("Abhängigkeiten")})
		d.add(Block{Kind: BList, Items: items})
	}
	b.deepDocument(&d, now)
	if len(b.Risks) > 0 {
		var items []string
		var marks []int
		for _, r := range b.Risks {
			items = append(items, r.Text)
			marks = append(marks, r.Level)
		}
		d.add(Block{Kind: BHead, Text: i18n.T("Risiken / Besonderheiten")})
		d.add(Block{Kind: BList, Items: items, Marks: marks})
	}
	if len(notes) > 0 {
		d.add(Block{Kind: BHead, Text: i18n.T("Bestätigt")})
		d.add(Block{Kind: BList, Items: notes})
	}
	if len(b.Open) > 0 {
		var items []string
		for _, o := range b.Open {
			t := o.Text
			if o.Guess != "" && o.Key != "purpose" {
				t += " – " + i18n.T("Vermutung: ") + o.Guess
			}
			items = append(items, t)
		}
		d.add(Block{Kind: BHead, Text: i18n.T("Offene Punkte")})
		d.add(Block{Kind: BList, Items: items})
	}
	if b.HasChanges() {
		d.add(Block{Kind: BHead, Text: fmt.Sprintf(i18n.T("Änderungen seit %s"), dateDE(b.PrevAt))})
		d.add(Block{Kind: BList, Items: b.ChangeLines()})
	}
	return d
}

// otherRunning: laufende Dienste, die nicht in der Tabelle stehen und
// nicht zur Grundausstattung gehören.
func (b *Brief) otherRunning() []string {
	var out []string
	for _, r := range b.Running {
		if systemUnit(r) {
			continue
		}
		in := false
		for _, s := range b.Services {
			for _, n := range strings.Split(s.Name, " / ") {
				if strings.EqualFold(n, r) {
					in = true
				}
			}
		}
		if p, ok := lookup(r); ok && (p.Infra || in) {
			continue
		}
		if !in {
			out = append(out, r)
		}
	}
	return out
}

var sysUnits = []string{"systemd-", "getty", "serial-getty", "dbus", "cron", "crond", "rsyslog", "snapd", "multipathd", "polkit", "udisks",
	"networkd-dispatcher", "unattended-upgrades", "irqbalance", "accounts-daemon", "apparmor", "ufw", "lvm2", "iscsid", "ModemManager",
	"atd", "user@", "cloud-", "fwupd", "thermald", "plymouth", "rc-local", "NetworkManager", "wpa_supplicant", "avahi", "upower",
	"packagekit", "lxd", "auditd", "firewalld", "tuned", "kdump", "smartd", "rngd", "gssproxy", "rpcbind", "nscd", "nslcd",
	"blk-availability", "console-", "kmod", "setvbuf", "finalrd", "e2scrub", "open-iscsi", "mdmonitor", "lm-sensors", "acpid",
	"bluetooth", "colord", "gdm", "lightdm", "rtkit", "switcheroo", "power-profiles", "uuidd", "haveged", "chrony", "ntp",
	"qemu-guest-agent", "open-vm-tools", "vgauth", "containerd", "docker", "ssh", "sshd", "networking", "ifup", "resolvconf",
	"postfix@-", "sysstat", "ksmtuned", "mcelog", "hv-", "hyperv", "walinuxagent", "google-", "amazon-ssm", "ec2-", "landscape",
	"ubuntu-advantage", "esm-cache", "apport", "pollinate", "secureboot", "grub", "motd", "dm-event", "lvm2-", "mdadm", "zfs",
	// Windows-Grundausstattung
	"AppHostSvc", "AudioEndpointBuilder", "Audiosrv", "BFE", "BrokerInfrastructure", "CDPSvc", "CertPropSvc", "CoreMessagingRegistrar",
	"CryptSvc", "DcomLaunch", "Dhcp", "DiagTrack", "DPS", "DsmSvc", "EventLog", "EventSystem", "FontCache", "gpsvc", "iphlpsvc",
	"LanmanServer", "LanmanWorkstation", "lmhosts", "LSM", "mpssvc", "MSDTC", "NcbService", "Netlogon", "netprofm", "NlaSvc", "nsi",
	"PcaSvc", "PlugPlay", "Power", "ProfSvc", "RpcEptMapper", "RpcSs", "SamSs", "Schedule", "SENS", "SessionEnv", "ShellHWDetection",
	"Spooler", "SstpSvc", "StateRepository", "SysMain", "SystemEventsBroker", "TermService", "Themes", "TimeBrokerSvc", "TrkWks",
	"UALSVC", "UmRdpService", "UserManager", "UsoSvc", "VaultSvc", "W32Time", "Wcmsvc", "WinDefend", "WinHttpAutoProxySvc",
	"Winmgmt", "WinRM", "WpnService", "wuauserv", "WdNisSvc", "Sense", "vmicheartbeat", "vmickvpexchange", "vmicshutdown",
	"vmictimesync", "vmicvss", "VMTools", "VGAuthService", "TabletInputService", "TokenBroker", "KeyIso", "DispBrokerDesktopSvc",
	"camsvc", "cbdhsvc", "CDPUserSvc", "WpnUserService", "OneSyncSvc", "PimIndexMaintenanceSvc", "UnistoreSvc", "UserDataSvc",
	"LicenseManager", "ClipSVC", "InstallService", "DoSvc", "WaaSMedicSvc", "seclogon", "wlidsvc", "RemoteRegistry", "sshd",
}

func systemUnit(u string) bool {
	for _, p := range sysUnits {
		if u == p || strings.HasSuffix(p, "-") && strings.HasPrefix(u, p) || strings.HasSuffix(p, "@") && strings.HasPrefix(u, p) ||
			strings.HasPrefix(u, p) && len(u) > len(p) && (u[len(p)] == '-' || u[len(p)] == '@' || u[len(p)] == '.') {
			return true
		}
	}
	return false
}

func kernelShort(k string) string {
	p := strings.SplitN(k, ".", 3)
	if len(p) >= 2 {
		return p[0] + "." + p[1]
	}
	return k
}

// cronShort: „/var/spool/cron/crontabs/root: 0 0 * * * /home/x/y.sh“ → „00:00 /home/x/y.sh (root)“.
func cronShort(c string) string {
	file, line, ok := strings.Cut(c, ": ")
	if !ok {
		return c
	}
	user := ""
	if i := strings.LastIndexByte(file, '/'); i >= 0 && strings.Contains(file, "/spool/cron") {
		user = file[i+1:]
	}
	f := strings.Fields(line)
	if len(f) < 6 {
		return line
	}
	when := strings.Join(f[:5], " ")
	cmd := f[5:]
	if f[0] != "*" && f[1] != "*" && f[2] == "*" && f[3] == "*" && f[4] == "*" && isNum(f[0]) && isNum(f[1]) {
		when = fmt.Sprintf("%02s:%02s", f[1], f[0])
		when = strings.ReplaceAll(when, " ", "0")
	}
	if user == "" && strings.HasPrefix(file, "/etc/") && len(cmd) > 1 { // /etc/crontab, cron.d: Benutzerspalte
		user, cmd = cmd[0], cmd[1:]
	}
	s := when + " " + strings.Join(cmd, " ")
	if user != "" {
		s += " (" + user + ")"
	}
	if len(s) > 140 {
		s = s[:137] + "…"
	}
	return s
}

func isNum(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

// Markdown: Dokument als Markdown.
func (d Doc) Markdown() string {
	var w strings.Builder
	for _, b := range d.Blocks {
		switch b.Kind {
		case BTitle:
			fmt.Fprintf(&w, "# %s\n\n", b.Text)
		case BSub:
			fmt.Fprintf(&w, "_%s_\n\n", b.Text)
		case BLead:
			fmt.Fprintf(&w, "**%s**\n\n", b.Text)
		case BHead:
			fmt.Fprintf(&w, "## %s\n\n", b.Text)
		case BPara:
			fmt.Fprintf(&w, "%s\n\n", b.Text)
		case BBreak:
			w.WriteString("\n---\n\n")
		case BCode:
			fmt.Fprintf(&w, "```mermaid\n%s\n```\n\n", b.Text)
		case BList:
			for i, it := range b.Items {
				mark := ""
				if i < len(b.Marks) {
					mark = [...]string{"", "⚠ ", "‼ "}[max(0, min(2, b.Marks[i]))]
				}
				fmt.Fprintf(&w, "- %s%s\n", mark, it)
			}
			w.WriteString("\n")
		case BTable:
			if len(b.Rows) == 0 {
				continue
			}
			head := b.Rows[0]
			cols := 0
			for _, r := range b.Rows {
				cols = max(cols, len(r))
			}
			if head == nil {
				head = make([]string, cols)
			}
			cell := func(s string) string {
				return strings.ReplaceAll(strings.ReplaceAll(s, "|", "\\|"), "\n", "<br>")
			}
			w.WriteString("|")
			for i := 0; i < cols; i++ {
				h := ""
				if i < len(head) {
					h = head[i]
				}
				w.WriteString(" " + cell(h) + " |")
			}
			w.WriteString("\n|" + strings.Repeat("---|", cols) + "\n")
			for _, r := range b.Rows[1:] {
				w.WriteString("|")
				for i := 0; i < cols; i++ {
					v := ""
					if i < len(r) {
						v = r[i]
					}
					if i == 0 && b.Rows[0] == nil {
						v = "**" + v + "**"
					}
					w.WriteString(" " + cell(v) + " |")
				}
				w.WriteString("\n")
			}
			w.WriteString("\n")
		}
	}
	return w.String()
}

// HTML: eigenständige, druckfreundliche Seite (weißer Hintergrund).
func HTML(title string, docs ...Doc) string {
	var w strings.Builder
	w.WriteString(`<!DOCTYPE html><html lang="` + i18n.Lang() + `"><head><meta charset="utf-8"><title>` + html.EscapeString(title) + `</title>
<style>
body{font:14px/1.45 -apple-system,"Segoe UI",Helvetica,Arial,sans-serif;color:#1a1a1a;background:#fff;max-width:960px;margin:32px auto;padding:0 24px}
h1{font-size:26px;margin:0 0 4px}h2{font-size:17px;margin:26px 0 8px;padding-bottom:4px;border-bottom:1px solid #ddd}
.sub{color:#666;margin:0 0 14px}.lead{font-size:16px;font-weight:600;margin:0 0 10px}
table{border-collapse:collapse;width:100%;margin:6px 0 10px}th,td{text-align:left;vertical-align:top;padding:5px 8px;border-bottom:1px solid #e5e5e5}
th{background:#f3f3f3;font-weight:600}td.k{font-weight:600;width:130px;white-space:nowrap}
ul{margin:6px 0 10px;padding-left:20px}li{margin:3px 0}.r2{color:#b00020;font-weight:600}.r1{color:#8a5a00}
hr{border:0;border-top:2px solid #ccc;margin:36px 0;page-break-after:always}
footer{color:#999;font-size:12px;margin-top:30px}
@media print{body{margin:0;max-width:none}h2{page-break-after:avoid}tr{page-break-inside:avoid}}
</style></head><body>
`)
	esc := func(s string) string { return strings.ReplaceAll(html.EscapeString(s), "\n", "<br>") }
	for di, d := range docs {
		if di > 0 {
			w.WriteString("<hr>\n")
		}
		for _, b := range d.Blocks {
			switch b.Kind {
			case BTitle:
				w.WriteString("<h1>" + esc(b.Text) + "</h1>\n")
			case BSub:
				w.WriteString(`<p class="sub">` + esc(b.Text) + "</p>\n")
			case BLead:
				w.WriteString(`<p class="lead">` + esc(b.Text) + "</p>\n")
			case BHead:
				w.WriteString("<h2>" + esc(b.Text) + "</h2>\n")
			case BPara:
				w.WriteString("<p>" + esc(b.Text) + "</p>\n")
			case BBreak:
				w.WriteString("<hr>\n")
			case BCode:
				w.WriteString(`<pre class="mermaid">` + esc(b.Text) + "</pre>\n")
			case BList:
				w.WriteString("<ul>")
				for i, it := range b.Items {
					cls := ""
					if i < len(b.Marks) && b.Marks[i] > 0 {
						cls = fmt.Sprintf(` class="r%d"`, b.Marks[i])
					}
					w.WriteString("<li" + cls + ">" + esc(it) + "</li>")
				}
				w.WriteString("</ul>\n")
			case BTable:
				w.WriteString("<table>")
				kv := len(b.Rows) > 0 && b.Rows[0] == nil
				for i, r := range b.Rows {
					if i == 0 && kv {
						continue
					}
					w.WriteString("<tr>")
					for j, c := range r {
						switch {
						case i == 0:
							w.WriteString("<th>" + esc(c) + "</th>")
						case kv && j == 0:
							w.WriteString(`<td class="k">` + esc(c) + "</td>")
						default:
							w.WriteString("<td>" + esc(c) + "</td>")
						}
					}
					w.WriteString("</tr>")
				}
				w.WriteString("</table>\n")
			}
		}
	}
	w.WriteString(`<footer>sshTermy · ` + html.EscapeString(i18n.T("Steckbrief")) + "</footer>\n</body></html>\n")
	return w.String()
}
