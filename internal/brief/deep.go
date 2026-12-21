package brief

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Tiefere Inventur: Rechte, Abhängigkeiten aus Konfigdateien, eingehende
// Verbindungen, Software-Versionen, Daten und Sicherung, Container- und
// Hardware-Details. Alles nur lesend; aus Konfigdateien kommen nur Rechner
// und Ports, nie Benutzer oder Passwörter.

// CfgDep: Abhängigkeit, die in einer Konfigurationsdatei steht.
type CfgDep struct {
	Role   string `json:"role"`   // „PostgreSQL“, „Weiterleitung“, „rsync“ …
	Target string `json:"target"` // host:port oder host
	Source string `json:"source"` // Datei oder Dienst
}

// AppVer: Version einer Anwendung (Paket, Container oder von Hand).
type AppVer struct {
	Name    string `json:"name"`              // wie erkannt: nginx, postgresql …
	Version string `json:"version"`           // 1.24.0
	Pkg     string `json:"pkg,omitempty"`     // dpkg, rpm, "" = von Hand, "ct:<name>" = Container
	Product string `json:"product,omitempty"` // Schlüssel in appEOL
	Branch  string `json:"branch,omitempty"`
	End     string `json:"end,omitempty"` // 2026-11-12
	Running bool   `json:"running,omitempty"`
}

// DataDir: Ordner oder Volume mit Größe.
type DataDir struct {
	Path string `json:"path"`
	KB   uint64 `json:"kb"`
}

// DB: Datenbank mit Größe.
type DB struct {
	Engine string `json:"engine"`
	Name   string `json:"name"`
	Bytes  uint64 `json:"bytes"`
}

// Backup: Hinweis auf eine Sicherung.
type Backup struct {
	Tool string    `json:"tool"`           // restic, borg, veeam, Timer-Name …
	How  string    `json:"how,omitempty"`  // „installiert“, „Timer“, „Cron“
	Last time.Time `json:"last,omitempty"` // letzter Lauf, falls bekannt
}

// GPU: Grafikkarte (nvidia-smi).
type GPU struct {
	Name    string `json:"name"`
	MemMB   int    `json:"mem_mb,omitempty"`
	UsedMB  int    `json:"used_mb,omitempty"`
	UtilPct int    `json:"util,omitempty"`
	Driver  string `json:"driver,omitempty"`
}

// NIC: Netzwerkkarte.
type NIC struct {
	Name  string `json:"name"`
	Mbit  int    `json:"mbit,omitempty"`
	State string `json:"state,omitempty"`
}

// DeepAI: Ergebnis der KI-Tiefenanalyse (weitere lesende Befehle).
type DeepAI struct {
	At       time.Time `json:"at"`
	Flow     string    `json:"flow,omitempty"`  // Datenfluss in Sätzen
	Deps     []CfgDep  `json:"deps,omitempty"`  // gefundene Abhängigkeiten
	Notes    []string  `json:"notes,omitempty"` // Auffälligkeiten
	Commands []string  `json:"commands,omitempty"`
}

// linuxDeep: tiefere Inventur, hängt an linuxExtra (vor exit 0).
const linuxDeep = `TL=""; command -v timeout >/dev/null 2>&1 && TL="timeout 25"
echo "priv=$( [ "$(id -u)" = 0 ] && echo root || { [ -n "$P" ] && echo sudo || echo user; })"
[ -n "$SUDO_USER" ] && echo "sudouser=$SUDO_USER"
for d in /etc/nginx /etc/apache2 /etc/httpd /etc/haproxy; do
  [ -d "$d" ] && $P grep -rhoE '^[[:space:]]*(proxy_pass|grpc_pass|uwsgi_pass)[[:space:]]+[^;]+|^[[:space:]]*server[[:space:]]+[^ ;]+:[0-9]+|^[[:space:]]*server[[:space:]]+[^ ]+[[:space:]]+[^ ]+:[0-9]+|^[[:space:]]*ProxyPass(Reverse)?[[:space:]]+[^ ]+[[:space:]]+[^ ]+' "$d" 2>/dev/null | head -n 60 | sed "s|^[[:space:]]*|cfg=${d##*/}\||"
done
[ -r /etc/fstab ] && awk '$1 !~ /^#/ && $3 ~ /^(nfs|nfs4|cifs|smb3|fuse\.sshfs|glusterfs|ceph)$/ {print "fstab="$3"|"$1"|"$2}' /etc/fstab
[ -r /etc/hosts ] && awk '$1 !~ /^(#|127\.|::1|ff0|fe00|0\.0\.0\.0)/ && NF>=2 {print "hostsent="$1"|"$2}' /etc/hosts | head -n 30
if command -v ss >/dev/null 2>&1; then for i in 1 2 3 4; do ss -tnH state established 2>/dev/null | head -n 400 | awk '{print "est="$3"|"$4}'; [ $i -lt 4 ] && sleep 3; done; fi
bv(){ n=$1; shift; command -v "$1" >/dev/null 2>&1 || return 0; o=$($T "$@" 2>&1 | grep -v '^Picked up' | head -n 3); v=$(echo "$o" | grep -oE '[0-9]+\.[0-9]+(\.[0-9]+)?' | head -n 1); [ -n "$v" ] || return 0
  echo "$o" | grep -qi mariadb && n=mariadb; f=$(readlink -f "$(command -v "$1")"); k=""
  command -v dpkg >/dev/null 2>&1 && dpkg -S "$f" >/dev/null 2>&1 && k=dpkg; [ -z "$k" ] && command -v rpm >/dev/null 2>&1 && rpm -qf "$f" >/dev/null 2>&1 && k=rpm; echo "ver=$n|$v|$k"; }
bv nginx nginx -v; bv apache apache2 -v; bv apache httpd -v; bv mysql mysqld --version; bv mariadb mariadbd --version; bv php php -v; bv nodejs node -v
bv python python3 --version; bv java java -version; bv redis redis-server -v; bv mongodb mongod --version; bv haproxy haproxy -v; bv caddy caddy version; bv tomcat catalina.sh version
for d in /usr/lib/postgresql/*/bin; do [ -x "$d/postgres" ] && v=$("$d/postgres" --version 2>/dev/null | grep -oE '[0-9]+(\.[0-9]+)?' | head -n 1) && echo "ver=postgresql|$v|dpkg"; done
command -v postgres >/dev/null 2>&1 && echo "ver=postgresql|$(postgres --version 2>/dev/null | grep -oE '[0-9]+(\.[0-9]+)?' | head -n 1)|"
$TL $P du -xsk /var/lib/* /srv/* /opt/* /home/* 2>/dev/null | sort -rn | head -n 8 | awk '{print "data="$2"|"$1}'
if command -v psql >/dev/null 2>&1; then Q="select datname||'|'||pg_database_size(datname) from pg_database where not datistemplate"
  if [ "$(id -u)" = 0 ]; then $T runuser -u postgres -- psql -Atc "$Q" 2>/dev/null; elif [ -n "$P" ]; then $T sudo -n -u postgres psql -Atc "$Q" 2>/dev/null; fi | sed 's/^/db=postgresql|/'; fi
if command -v mysql >/dev/null 2>&1 && { [ "$(id -u)" = 0 ] || [ -n "$P" ]; }; then $T $P mysql -NBe "select table_schema, sum(data_length+index_length) from information_schema.tables where table_schema not in ('mysql','sys','performance_schema','information_schema') group by 1" 2>/dev/null | awk '{print "db=mysql|"$1"|"$2}'; fi
[ -d /var/lib/docker/volumes ] && $TL $P du -sk /var/lib/docker/volumes/*/_data 2>/dev/null | sort -rn | head -n 8 | awk '{print "vol="$2"|"$1}'
for b in restic borg borgmatic duplicity duplicati rclone rsnapshot timeshift veeamconfig proxmox-backup-client urbackupclientctl bacula-fd bareos-fd burp kopia; do command -v $b >/dev/null 2>&1 && echo "bk=$b"; done
[ -d /opt/veeam ] && echo "bk=veeam"
command -v veeamconfig >/dev/null 2>&1 && $T $P veeamconfig session list 2>/dev/null | grep -E '[0-9]{4}-[0-9]{2}-[0-9]{2}' | tail -n 1 | sed 's/^/bkv=/'
if command -v systemctl >/dev/null 2>&1; then for u in $(systemctl list-timers --all --no-legend 2>/dev/null | grep -oE '[A-Za-z0-9@._-]+\.timer' | grep -iE 'backup|borg|restic|snap|dump|sicher|veeam|rclone|kopia'); do echo "bkt=$u|$(systemctl show "$u" -p LastTriggerUSec --value 2>/dev/null)"; done; fi
for f in /etc/crontab /etc/cron.d/* /var/spool/cron/crontabs/* /var/spool/cron/*; do [ -f "$f" ] && $P cat "$f" 2>/dev/null | grep -vE '^\s*#'; done | grep -ioE '(borgmatic|borg|restic|rclone|duplicity|rsnapshot|mysqldump|pg_dumpall|pg_dump|kopia|backup[A-Za-z0-9._-]*)' | sort -u | head -n 8 | sed 's/^/bkc=/'
if [ -n "$D" ]; then
  I=$($T $DK ps -aq 2>/dev/null | head -n 80)
  [ -n "$I" ] && $T $DK inspect --format '{{.Name}}|{{.HostConfig.RestartPolicy.Name}}|{{if .State.Health}}{{.State.Health.Status}}{{end}}|{{range $k, $v := .NetworkSettings.Networks}}{{$k}} {{end}}|{{range .Mounts}}{{.Type}}:{{.Source}}>{{.Destination}};{{end}}' $I 2>/dev/null | sed 's/^/cx=/'
  [ -n "$I" ] && $T $DK inspect --format '{{.Name}}|{{range .Config.Env}}{{index (split . "=") 0}} {{end}}' $I 2>/dev/null | sed 's/^/cenv=/'
  M=$($T $DK ps -a --format '{{.Image}}' 2>/dev/null | sort -u | head -n 40)
  [ -n "$M" ] && $T $DK image inspect --format '{{.Id}}|{{.Created}}' $M 2>/dev/null | sed 's/^/img=/'
fi
command -v nvidia-smi >/dev/null 2>&1 && $T nvidia-smi --query-gpu=name,memory.total,memory.used,utilization.gpu,driver_version --format=csv,noheader,nounits 2>/dev/null | head -n 8 | sed 's/^/gpu=/'
for f in bios_version bios_date board_name; do [ -r /sys/class/dmi/id/$f ] && echo "dmi_$f=$(cat /sys/class/dmi/id/$f 2>/dev/null)"; done
[ -e /sys/class/dmi/id/product_serial ] && echo "dmi_serial=$($P cat /sys/class/dmi/id/product_serial 2>/dev/null)"
[ -r /proc/mdstat ] && awk '/^md/{n=$1; s=$3} /\[[U_]+\]/{print "md="n"|"s"|"$NF}' /proc/mdstat
command -v zpool >/dev/null 2>&1 && $T zpool list -H -o name,health 2>/dev/null | awk '{print "zpool="$1"|"$2}'
command -v smartctl >/dev/null 2>&1 && for d in $($T $P smartctl --scan 2>/dev/null | awk '{print $1}' | head -n 8); do echo "smart=$d|$($T $P smartctl -H "$d" 2>/dev/null | grep -oiE 'PASSED|FAILED|: OK' | head -n 1)"; done
for n in /sys/class/net/*; do i=${n##*/}; case $i in lo|docker*|br-*|veth*|virbr*|tailscale*|wg*|tun*|cni*|flannel*|cali*|vxlan*|lxcbr*|lxdbr*|podman*|ifb*|dummy*|sit*|ip6tnl*|gre*|erspan*) continue;; esac
  echo "nic=$i|$(cat $n/speed 2>/dev/null)|$(cat $n/operstate 2>/dev/null)"; done
`

// parseDeep: Zeilen der tieferen Inventur. false = nicht zuständig.
func (b *Brief) parseDeep(k, v string, imgs map[string]time.Time) bool {
	switch k {
	case "priv":
		b.Priv = strings.TrimSpace(v)
	case "sudouser":
		b.User = strings.TrimSpace(v)
	case "cfg":
		src, line, ok := strings.Cut(v, "|")
		if ok {
			b.cfgLine(src, line)
		}
	case "fstab":
		p := strings.SplitN(v, "|", 3)
		if len(p) == 3 {
			b.addCfg(Dep{Role: netMountRole(p[0]), Target: p[1], Detail: "/etc/fstab → " + p[2]})
		}
	case "hostsent":
		if ip, name, ok := strings.Cut(v, "|"); ok {
			b.HostsFile = addUniq(b.HostsFile, name+" → "+ip)
		}
	case "ver":
		p := strings.SplitN(v, "|", 3)
		if len(p) == 3 && p[1] != "" {
			b.addVersion(AppVer{Name: p[0], Version: p[1], Pkg: p[2]})
		}
	case "data":
		if p, kb, ok := strings.Cut(v, "|"); ok && num(kb) > 0 {
			b.Data = append(b.Data, DataDir{Path: p, KB: num(kb)})
		}
	case "vol":
		if p, kb, ok := strings.Cut(v, "|"); ok && num(kb) > 0 {
			p = strings.TrimSuffix(strings.TrimPrefix(p, "/var/lib/docker/volumes/"), "/_data")
			b.Volumes = append(b.Volumes, DataDir{Path: p, KB: num(kb)})
		}
	case "db":
		p := strings.SplitN(v, "|", 3)
		if len(p) == 3 && p[1] != "" {
			b.DBs = append(b.DBs, DB{Engine: p[0], Name: p[1], Bytes: num(p[2])})
		}
	case "bk":
		b.addBackup(Backup{Tool: v, How: "installiert"})
	case "bkv":
		b.addBackup(Backup{Tool: "veeam", How: "Veeam-Agent", Last: findDate(v)})
	case "bkt":
		u, last, _ := strings.Cut(v, "|")
		b.addBackup(Backup{Tool: strings.TrimSuffix(u, ".timer"), How: "Timer", Last: findDate(last)})
	case "bkc":
		b.addBackup(Backup{Tool: strings.ToLower(v), How: "Cron"})
	case "cx":
		p := strings.SplitN(v, "|", 5)
		if len(p) == 5 {
			if c := b.container(strings.TrimPrefix(p[0], "/")); c != nil {
				c.Restart, c.Health = p[1], p[2]
				c.Networks = strings.Fields(p[3])
				for _, m := range strings.Split(p[4], ";") {
					if m = strings.TrimSpace(m); m != "" {
						c.Mounts = append(c.Mounts, m)
					}
				}
			}
		}
	case "cenv":
		if n, env, ok := strings.Cut(v, "|"); ok {
			if c := b.container(strings.TrimPrefix(n, "/")); c != nil {
				for _, e := range strings.Fields(env) {
					if !commonEnv[e] {
						c.Env = append(c.Env, e)
					}
				}
			}
		}
	case "img":
		if id, t, ok := strings.Cut(v, "|"); ok {
			id = strings.TrimPrefix(id, "sha256:")
			if len(id) > 12 {
				id = id[:12]
			}
			imgs[id] = parseTime(t)
		}
	case "gpu":
		f := strings.Split(v, ",")
		if len(f) >= 1 && strings.TrimSpace(f[0]) != "" {
			g := GPU{Name: strings.TrimSpace(f[0])}
			if len(f) >= 5 {
				g.MemMB, _ = strconv.Atoi(strings.TrimSpace(f[1]))
				g.UsedMB, _ = strconv.Atoi(strings.TrimSpace(f[2]))
				g.UtilPct, _ = strconv.Atoi(strings.TrimSpace(f[3]))
				g.Driver = strings.TrimSpace(f[4])
			}
			b.GPUs = append(b.GPUs, g)
		}
	case "dmi_bios_version":
		b.BIOS = strings.TrimSpace(v + " " + b.BIOS)
	case "dmi_bios_date":
		b.BIOS = strings.TrimSpace(b.BIOS + " (" + strings.TrimSpace(v) + ")")
	case "dmi_board_name":
		b.Board = strings.TrimSpace(v)
	case "dmi_serial":
		if s := strings.TrimSpace(v); s != "" && !strings.Contains(strings.ToLower(s), "to be filled") && s != "0" && s != "None" {
			b.Serial = s
		}
	case "md":
		p := strings.SplitN(v, "|", 3)
		if len(p) == 3 {
			st := p[0] + " " + p[1] + " " + p[2]
			b.Storage = addUniq(b.Storage, st)
			if strings.Contains(p[2], "_") {
				b.StorageBad = addUniq(b.StorageBad, fmt.Sprintf("RAID %s beeinträchtigt %s", p[0], p[2]))
			}
		}
	case "zpool":
		if n, h, ok := strings.Cut(v, "|"); ok {
			b.Storage = addUniq(b.Storage, "ZFS "+n+" "+h)
			if h != "ONLINE" {
				b.StorageBad = addUniq(b.StorageBad, "ZFS-Pool "+n+" "+h)
			}
		}
	case "smart":
		if d, h, ok := strings.Cut(v, "|"); ok && h != "" {
			h = strings.TrimSpace(strings.TrimPrefix(h, ": "))
			b.Storage = addUniq(b.Storage, d+" SMART "+h)
			if strings.EqualFold(h, "FAILED") {
				b.StorageBad = addUniq(b.StorageBad, "SMART "+d+" FAILED")
			}
		}
	case "nic":
		p := strings.SplitN(v, "|", 3)
		if len(p) == 3 {
			n := NIC{Name: p[0], State: p[2]}
			n.Mbit, _ = strconv.Atoi(strings.TrimSpace(p[1]))
			if n.Mbit < 0 {
				n.Mbit = 0
			}
			b.NICs = append(b.NICs, n)
		}
	default:
		return false
	}
	return true
}

// commonEnv: Umgebungsvariablen, die in fast jedem Image stehen.
var commonEnv = map[string]bool{"PATH": true, "HOME": true, "HOSTNAME": true, "LANG": true, "LC_ALL": true, "TERM": true,
	"GPG_KEY": true, "PYTHON_VERSION": true, "PYTHON_SHA256": true, "NODE_VERSION": true, "YARN_VERSION": true, "JAVA_HOME": true,
	"JAVA_VERSION": true, "LANGUAGE": true, "PIP_VERSION": true, "container": true, "DEBIAN_FRONTEND": true, "TZ": true}

func (b *Brief) container(name string) *Container {
	for i := range b.Containers {
		if b.Containers[i].Name == name {
			return &b.Containers[i]
		}
	}
	return nil
}

func netMountRole(fs string) string {
	switch {
	case strings.HasPrefix(fs, "nfs"):
		return "NFS"
	case fs == "cifs" || strings.HasPrefix(fs, "smb"):
		return "SMB"
	case strings.Contains(fs, "sshfs"):
		return "SSHFS"
	}
	return fs
}

func (b *Brief) addCfg(d Dep) {
	if d.Target == "" {
		return
	}
	for _, x := range b.CfgDeps {
		if x.Role == d.Role && x.Target == d.Target {
			return
		}
	}
	b.CfgDeps = append(b.CfgDeps, CfgDep{Role: d.Role, Target: d.Target, Source: d.Detail})
}

func (b *Brief) addVersion(v AppVer) {
	for _, x := range b.Versions {
		if x.Name == v.Name && x.Version == v.Version {
			return
		}
	}
	b.Versions = append(b.Versions, v)
}

func (b *Brief) addBackup(x Backup) {
	x.Tool = strings.TrimSpace(x.Tool)
	if x.Tool == "" {
		return
	}
	for i := range b.Backups {
		if b.Backups[i].Tool == x.Tool {
			if x.Last.After(b.Backups[i].Last) {
				b.Backups[i].Last = x.Last
			}
			if b.Backups[i].How == "installiert" {
				b.Backups[i].How = x.How
			}
			return
		}
	}
	b.Backups = append(b.Backups, x)
}

var dateRe = regexp.MustCompile(`(\d{4})-(\d{2})-(\d{2})[ T](\d{2}):(\d{2})`)

func findDate(s string) time.Time {
	m := dateRe.FindStringSubmatch(s)
	if m == nil {
		return time.Time{}
	}
	t, err := time.ParseInLocation("2006-01-02 15:04", m[1]+"-"+m[2]+"-"+m[3]+" "+m[4]+":"+m[5], time.Local)
	if err != nil {
		return time.Time{}
	}
	return t
}

// ---------------------------------------------------------------- Konfigdateien

var (
	urlRe      = regexp.MustCompile(`\b([a-zA-Z][a-zA-Z0-9+.-]{1,15})://(?:[^@/\s'"]+@)?(\[[0-9a-fA-F:]+\]|[A-Za-z0-9._-]+)(?::(\d{1,5}))?`)
	hostKeyRe  = regexp.MustCompile(`(?i)^\s*(?:export\s+)?["']?([A-Z0-9_]*(?:HOST|SERVER|ADDR|ADDRESS|ENDPOINT)[A-Z0-9_]*)["']?\s*[=:]\s*["']?([A-Za-z0-9._-]+)(?::(\d{1,5}))?["']?\s*,?\s*$`)
	connStrRe  = regexp.MustCompile(`(?i)(?:^|[;"'\s])(?:Server|Data Source|Host)\s*=\s*(?:tcp:)?([A-Za-z0-9._-]+)(?:[,:](\d{1,5}))?`)
	remoteRe   = regexp.MustCompile(`(?:[A-Za-z0-9._-]+@)?([A-Za-z0-9._-]+\.[A-Za-z0-9._-]+|\d+\.\d+\.\d+\.\d+):[/~]`)
	dumpHostRe = regexp.MustCompile(`(?:-h\s*|--host[= ])([A-Za-z0-9._-]+)`)
)

var schemeRole = map[string]string{"postgres": "PostgreSQL", "postgresql": "PostgreSQL", "mysql": "MySQL", "mariadb": "MySQL",
	"mongodb": "MongoDB", "mongodb+srv": "MongoDB", "redis": "Redis", "rediss": "Redis", "amqp": "AMQP", "amqps": "AMQP",
	"http": "HTTP", "https": "HTTPS", "ldap": "LDAP", "ldaps": "LDAPS", "smtp": "SMTP", "smtps": "SMTP", "ftp": "FTP",
	"sftp": "SFTP", "s3": "S3", "smb": "SMB", "nfs": "NFS", "kafka": "Kafka", "nats": "NATS", "mqtt": "MQTT", "ws": "HTTP", "wss": "HTTPS"}

// cfgLine: Zeile aus der Webserver-/Proxy-Konfiguration.
func (b *Brief) cfgLine(src, line string) {
	f := strings.Fields(strings.TrimSuffix(strings.TrimSpace(line), ";"))
	if len(f) < 2 {
		return
	}
	var target string
	switch strings.ToLower(f[0]) {
	case "proxy_pass", "grpc_pass", "uwsgi_pass":
		target = f[1]
	case "server":
		if len(f) >= 3 && strings.Contains(f[2], ":") { // haproxy: server name host:port
			target = f[2]
		} else {
			target = f[1]
		}
	case "proxypass", "proxypassreverse":
		if len(f) < 3 {
			return
		}
		target = f[2]
	}
	host, port := splitTarget(target)
	if !usefulHost(host) {
		return
	}
	b.addCfg(Dep{Role: "Weiterleitung", Target: joinHP(host, port), Detail: src})
}

// splitTarget: „http://10.0.0.5:8080/x“, „10.0.0.5:8080“ → Rechner, Port.
func splitTarget(t string) (string, string) {
	if m := urlRe.FindStringSubmatch(t); m != nil {
		return strings.Trim(m[2], "[]"), m[3]
	}
	t = strings.TrimSpace(t)
	if strings.HasPrefix(t, "unix:") || strings.HasPrefix(t, "$") {
		return "", ""
	}
	if i := strings.LastIndexByte(t, ':'); i > 0 && !strings.Contains(t[:i], ":") {
		return t[:i], t[i+1:]
	}
	return t, ""
}

func joinHP(h, p string) string {
	if p == "" {
		return h
	}
	if strings.Contains(h, ":") {
		return "[" + h + "]:" + p
	}
	return h + ":" + p
}

// usefulHost: echte Rechner, keine Platzhalter oder lokalen Adressen.
func usefulHost(h string) bool {
	h = strings.ToLower(strings.TrimSpace(h))
	switch {
	case h == "", h == "localhost", h == "0.0.0.0", h == "::", h == "::1", strings.HasPrefix(h, "127."),
		strings.ContainsAny(h, "${}<>*%"), strings.HasSuffix(h, "example.com"), strings.HasSuffix(h, "example.org"),
		h == "host", h == "hostname", h == "server", h == "true", h == "false", h == "none", h == "null":
		return false
	}
	return true
}

// excerptDeps: Abhängigkeiten aus gelesenen Dateien (.env, Compose, Skripte).
func (b *Brief) excerptDeps() {
	files := make([]string, 0, len(b.Excerpts))
	for f := range b.Excerpts {
		files = append(files, f)
	}
	sort.Strings(files)
	compose := map[string]bool{}
	for _, c := range b.Containers {
		if c.Service != "" {
			compose[strings.ToLower(c.Service)] = true
		}
	}
	for _, f := range files {
		txt := b.Excerpts[f]
		short := f
		if i := strings.LastIndexByte(f, '/'); i >= 0 && len(f) > 40 {
			short = "…" + f[i:]
		}
		isCompose := strings.Contains(f, "compose")
		if isCompose {
			b.composeDeps(f, txt)
		}
		for _, ln := range strings.Split(txt, "\n") {
			l := strings.TrimSpace(ln)
			if l == "" || strings.HasPrefix(l, "#") || strings.HasPrefix(l, "//") || strings.HasPrefix(l, ";") {
				continue
			}
			for _, m := range urlRe.FindAllStringSubmatch(l, -1) {
				role := schemeRole[strings.ToLower(m[1])]
				h := strings.Trim(m[2], "[]")
				if role == "" || !usefulHost(h) || compose[strings.ToLower(h)] {
					continue
				}
				b.addCfg(Dep{Role: role, Target: joinHP(h, m[3]), Detail: short})
			}
			if m := hostKeyRe.FindStringSubmatch(l); m != nil && usefulHost(m[2]) && !compose[strings.ToLower(m[2])] && hostish(m[2]) {
				b.addCfg(Dep{Role: keyRole(m[1]), Target: joinHP(m[2], m[3]), Detail: short})
			}
			if m := connStrRe.FindStringSubmatch(l); m != nil && usefulHost(m[1]) && hostish(m[1]) && m[1] != "." {
				b.addCfg(Dep{Role: "Datenbank", Target: joinHP(m[1], m[2]), Detail: short})
			}
			low := strings.ToLower(l)
			for _, tool := range []string{"rsync", "scp", "sftp", "ssh "} {
				if strings.Contains(low, tool) {
					for _, m := range remoteRe.FindAllStringSubmatch(l, -1) {
						if usefulHost(m[1]) {
							b.addCfg(Dep{Role: strings.TrimSpace(tool), Target: m[1], Detail: short})
						}
					}
				}
			}
			for _, tool := range []string{"mysqldump", "pg_dump", "pg_dumpall", "mysql ", "psql "} {
				if strings.Contains(low, tool) {
					if m := dumpHostRe.FindStringSubmatch(l); m != nil && usefulHost(m[1]) {
						b.addCfg(Dep{Role: strings.TrimSpace(tool), Target: m[1], Detail: short})
					}
				}
			}
		}
	}
}

// hostish: sieht nach Rechner aus (Punkt, IP), nicht nach Wort.
func hostish(h string) bool {
	return strings.Contains(h, ".") || strings.Contains(h, ":")
}

func keyRole(k string) string {
	k = strings.ToUpper(k)
	for _, x := range []struct{ pre, role string }{
		{"PG", "PostgreSQL"}, {"POSTGRES", "PostgreSQL"}, {"MYSQL", "MySQL"}, {"MARIADB", "MySQL"}, {"DB", "Datenbank"},
		{"DATABASE", "Datenbank"}, {"SQL", "Datenbank"}, {"MONGO", "MongoDB"}, {"REDIS", "Redis"}, {"SMTP", "SMTP"},
		{"MAIL", "SMTP"}, {"LDAP", "LDAP"}, {"AD_", "LDAP"}, {"ES_", "Elasticsearch"}, {"ELASTIC", "Elasticsearch"},
		{"OPENSEARCH", "OpenSearch"}, {"KAFKA", "Kafka"}, {"RABBIT", "AMQP"}, {"AMQP", "AMQP"}, {"MQTT", "MQTT"},
		{"S3", "S3"}, {"MINIO", "S3"}, {"PROXY", "Proxy"}, {"SYSLOG", "Syslog"}, {"NTP", "NTP"},
	} {
		if strings.HasPrefix(k, x.pre) || strings.Contains(k, "_"+x.pre) {
			return x.role
		}
	}
	return "Konfiguration"
}

// composeDeps: depends_on aus einer Compose-Datei („parsedmarc → elasticsearch“).
func (b *Brief) composeDeps(file, txt string) {
	svc, inDeps, inServices := "", false, false
	depIndent := 0
	for _, ln := range strings.Split(txt, "\n") {
		if strings.TrimSpace(ln) == "" || strings.HasPrefix(strings.TrimSpace(ln), "#") {
			continue
		}
		ind := len(ln) - len(strings.TrimLeft(ln, " "))
		t := strings.TrimSpace(ln)
		switch {
		case ind == 0:
			inServices = strings.HasPrefix(t, "services:")
			svc, inDeps = "", false
		case !inServices:
		case ind <= 2 && strings.HasSuffix(t, ":") && !strings.HasPrefix(t, "-"):
			svc, inDeps = strings.TrimSuffix(t, ":"), false
		case strings.HasPrefix(t, "depends_on:"):
			inDeps, depIndent = true, ind
			if rest := strings.TrimSpace(strings.TrimPrefix(t, "depends_on:")); strings.HasPrefix(rest, "[") {
				for _, d := range strings.Split(strings.Trim(rest, "[]"), ",") {
					b.addCompose(svc, d, file)
				}
				inDeps = false
			}
		case inDeps && ind > depIndent:
			if strings.HasPrefix(t, "- ") {
				b.addCompose(svc, strings.TrimPrefix(t, "- "), file)
			} else if strings.HasSuffix(t, ":") && ind == depIndent+2 { // Langform: dienst:\n  condition: …
				b.addCompose(svc, strings.TrimSuffix(t, ":"), file)
			}
		default:
			inDeps = false
		}
	}
}

func (b *Brief) addCompose(svc, dep, file string) {
	dep = strings.Trim(strings.TrimSpace(dep), `"'`)
	if svc == "" || dep == "" {
		return
	}
	b.ComposeDeps = addUniq(b.ComposeDeps, svc+" → "+dep)
}

// ---------------------------------------------------------------- Eingehend

// addInbound: Verbindung von außen auf einen eigenen, lauschenden Port.
func (b *Brief) addInbound(addr string, port int, now time.Time) {
	if addr == "" || strings.HasPrefix(addr, "127.") || addr == "::1" || strings.HasPrefix(addr, "172.17.") {
		return
	}
	for i := range b.Inbound {
		if b.Inbound[i].Addr == addr && b.Inbound[i].Port == port {
			b.Inbound[i].Count++
			return
		}
	}
	b.Inbound = append(b.Inbound, Peer{Addr: addr, Port: port, Count: 1, Seen: now})
}

// keepDays: so lange bleiben Verbindungen früherer Läufe im Steckbrief.
const keepDays = 30

// MergeHistory: Verbindungen (ein- und ausgehend), die frühere Läufe gesehen
// haben, bleiben 30 Tage stehen. So tauchen auch seltene Zugriffe auf, etwa
// das nächtliche Backup.
func MergeHistory(prev, cur *Brief, now time.Time) {
	if prev == nil {
		return
	}
	merge := func(old, cur []Peer) []Peer {
		for _, o := range old {
			if o.Seen.IsZero() {
				o.Seen = prev.At
			}
			if now.Sub(o.Seen) > keepDays*24*time.Hour {
				continue
			}
			found := false
			for i := range cur {
				if cur[i].Addr == o.Addr && cur[i].Port == o.Port {
					found = true
					cur[i].Runs = o.Runs + 1
				}
			}
			if !found {
				cur = append(cur, o)
			}
		}
		return cur
	}
	for i := range cur.Peers {
		if cur.Peers[i].Seen.IsZero() {
			cur.Peers[i].Seen = cur.At
		}
	}
	for i := range cur.Inbound {
		if cur.Inbound[i].Seen.IsZero() {
			cur.Inbound[i].Seen = cur.At
		}
	}
	cur.Peers = merge(prev.Peers, cur.Peers)
	cur.Inbound = merge(prev.Inbound, cur.Inbound)
}

// ---------------------------------------------------------------- Versionen

// appKey: erkannter Name → Schlüssel in appEOL.
var appKey = map[string]string{"nginx": "nginx", "postgresql": "postgresql", "postgres": "postgresql", "mysql": "mysql",
	"mariadb": "mariadb", "php": "php", "nodejs": "nodejs", "node": "nodejs", "python": "python", "redis": "redis",
	"mongodb": "mongodb", "mongo": "mongodb", "elasticsearch": "elasticsearch", "tomcat": "tomcat"}

// branchOf: Versionszweig wie bei endoflife.date.
func branchOf(product, ver string) string {
	p := strings.Split(ver, ".")
	switch product {
	case "nodejs":
		return p[0]
	case "postgresql":
		if n, _ := strconv.Atoi(p[0]); n >= 10 {
			return p[0]
		}
	case "elasticsearch":
		if p[0] == "7" || p[0] == "6" {
			return p[0]
		}
	}
	if len(p) >= 2 {
		return p[0] + "." + p[1]
	}
	return ver
}

// versions: Support-Ende je Anwendung, auch aus Container-Images.
func (b *Brief) versions() {
	for _, c := range b.Containers {
		if c.State != "running" {
			continue
		}
		img := strings.ToLower(c.Image)
		base := img[strings.LastIndexByte(img, '/')+1:]
		name, ver, ok := strings.Cut(base, ":")
		if !ok || ver == "" || ver == "latest" {
			continue
		}
		if key := appKey[name]; key != "" {
			if v := strings.TrimLeft(strings.Split(ver, "-")[0], "v"); v != "" && v[0] >= '0' && v[0] <= '9' {
				b.addVersion(AppVer{Name: key, Version: v, Pkg: "ct:" + c.Name, Running: true})
			}
		}
	}
	for i := range b.Versions {
		v := &b.Versions[i]
		v.Product = appKey[v.Name]
		if v.Product == "" {
			continue
		}
		v.Branch = branchOf(v.Product, v.Version)
		v.End = appEOL[v.Product][v.Branch]
	}
}

// markRunning: läuft die Anwendung (Dienst, Prozess oder Container)? Beim
// Auswerten bekannt, gespeichert ohne Prozessliste.
func (b *Brief) markRunning() {
	for i := range b.Versions {
		v := &b.Versions[i]
		if strings.HasPrefix(v.Pkg, "ct:") {
			v.Running = true
			continue
		}
		cands := map[string][]string{"nginx": {"nginx"}, "postgresql": {"postgres"}, "mysql": {"mysqld"}, "mariadb": {"mariadbd", "mysqld"},
			"php": {"php-fpm", "php"}, "nodejs": {"node"}, "python": {"python"}, "redis": {"redis-server"},
			"mongodb": {"mongod"}, "tomcat": {"java"}, "elasticsearch": {"java"}, "java": {"java"}, "apache": {"apache2", "httpd"},
			"haproxy": {"haproxy"}, "caddy": {"caddy"}, "mssql": {"sqlservr", "MSSQL"}}[v.Name]
		for _, x := range append(append([]string(nil), b.Procs...), b.Running...) {
			for _, c := range cands {
				if strings.HasPrefix(x, c) {
					v.Running = true
				}
			}
		}
	}
}
