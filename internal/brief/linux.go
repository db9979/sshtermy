package brief

import (
	"strconv"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/inventory"
)

// linuxExtra: was der Steckbrief über das Inventar hinaus liest. Nur
// lesend; Werte von Zugangsdaten verlassen den Server nie (nur Datei und
// Art), beim apt-Proxy nur Rechner und Port.
const linuxExtra = `T=""; command -v timeout >/dev/null 2>&1 && T="timeout 8"
. /etc/os-release 2>/dev/null; echo "osid=$ID"; echo "osver=$VERSION_ID"
echo "hostname=$(hostname -f 2>/dev/null || hostname 2>/dev/null)"
echo "whoami=$(id -un 2>/dev/null)"
if command -v ip >/dev/null 2>&1; then
  ip -4 -o addr show scope global 2>/dev/null | awk '{split($4,a,"/"); print "ip="$2"|"a[1]}'
  S=$(ip -4 route get 1.1.1.1 2>/dev/null | awk '{for(i=1;i<NF;i++) if($i=="src"){print $(i+1); exit}}')
  ip route show default 2>/dev/null | awk '{print "gw="$3; exit}'
else
  S=$(hostname -I 2>/dev/null | awk '{print $1}')
fi
echo "srcip=$S"
if [ -n "$S" ]; then
  R=""; V=""
  if command -v dig >/dev/null 2>&1; then V=dig; R=$($T dig +short +time=2 +tries=1 -x "$S" 2>/dev/null | grep -v '^;' | head -n 1)
  elif command -v host >/dev/null 2>&1; then V=host; R=$($T host -W 2 "$S" 2>/dev/null | awk '/pointer/{print $NF; exit}')
  elif command -v nslookup >/dev/null 2>&1; then V=nslookup; R=$($T nslookup "$S" 2>/dev/null | awk -F'= ' '/name = /{print $2; exit}')
  fi
  echo "rdnsvia=$V"; echo "rdns=$R"
fi
command -v systemd-detect-virt >/dev/null 2>&1 && echo "virt=$(systemd-detect-virt 2>/dev/null)"
for f in sys_vendor product_name; do [ -r /sys/class/dmi/id/$f ] && echo "dmi_$f=$(cat /sys/class/dmi/id/$f 2>/dev/null)"; done
echo "cpus=$(nproc 2>/dev/null || getconf _NPROCESSORS_ONLN 2>/dev/null)"
[ -r /proc/meminfo ] && awk '/^MemTotal:/{t=$2}/^MemAvailable:/{a=$2}/^SwapTotal:/{st=$2}/^SwapFree:/{sf=$2}END{print "mem="t" "a" "st" "sf}' /proc/meminfo
$T df -PkT 2>/dev/null | awk 'NR>1 && $3 ~ /^[0-9]+$/ {print "fs="$2" "$3" "$4" "$5" "$1" "$7}'
[ -r /proc/stat ] && awk '/^btime/{print "boot="$2}' /proc/stat
[ -f /var/run/reboot-required ] && echo "reboot=1"
ps -eo rss=,comm= --sort=-rss 2>/dev/null | head -n 6 | awk '{print "top="$1" "$2}'
ps -eo comm= 2>/dev/null | sort -u | head -n 300 | sed 's/^/proc=/'
for d in /opt/NinjaRMMAgent /opt/datto /opt/ltechagent /opt/connectwise /opt/teamviewer /opt/sentinelone /opt/CrowdStrike /var/ossec /opt/nutanix /usr/local/nutanix /opt/veeam /opt/zabbix /opt/checkmk /etc/check_mk /opt/Tanium /opt/microsoft/mdatp; do [ -d "$d" ] && echo "optdir=$d"; done
if command -v systemctl >/dev/null 2>&1; then
  systemctl list-units --type=service --state=running --no-legend --plain 2>/dev/null | awk '{print "run="$1}'
  systemctl list-units --type=service --state=failed --no-legend --plain 2>/dev/null | awk '{print "failed="$1}'
fi
if command -v timedatectl >/dev/null 2>&1; then
  N=$(timedatectl show -p NTPSynchronized --value 2>/dev/null)
  [ -z "$N" ] && N=$(timedatectl status 2>/dev/null | awk -F': ' '/synchronized:/{gsub(/ /,"",$2); print $2; exit}')
  echo "ntp=$N"
  echo "ntpsrv=$(timedatectl show-timesync -p ServerName --value 2>/dev/null)"
fi
command -v chronyc >/dev/null 2>&1 && $T chronyc -n sources 2>/dev/null | awk '/^\^\*/{print "ntpsrc="$2}'
command -v resolvectl >/dev/null 2>&1 && $T resolvectl dns 2>/dev/null | sed 's/^[^:]*://' | tr ' ' '\n' | grep -E '^[0-9a-fA-F.:]+$' | sed 's/^/dns=/'
[ -r /etc/resolv.conf ] && awk '/^nameserver/{print "dns="$2}' /etc/resolv.conf
command -v realm >/dev/null 2>&1 && $T realm list 2>/dev/null | awk '/^[^ \t]/{print "realm_dom="$1} /client-software:/{print "realm_sw="$2}'
if command -v wbinfo >/dev/null 2>&1; then
  echo "wb_dom=$($T wbinfo --own-domain 2>/dev/null)"
  W=$($T wbinfo --ping-dc 2>/dev/null | sed -n 's/.*connection to "\([^"]*\)".*/\1/p' | head -n 1)
  [ -n "$W" ] && echo "wb_dc=$W" && getent hosts "$W" 2>/dev/null | awk '{print "wb_dcip="$1; exit}'
fi
command -v net >/dev/null 2>&1 && [ -r /etc/samba/smb.conf ] && $T net ads info 2>/dev/null | awk -F': ' '/^LDAP server:/{print "ads_ldap="$2} /^LDAP server name:/{print "ads_name="$2} /^Realm:/{print "ads_realm="$2}'
[ -r /etc/sssd/sssd.conf ] || P2="$P"; $P2 grep -hE '^\s*(ad_domain|ad_server|krb5_realm)\s*=' /etc/sssd/sssd.conf 2>/dev/null | sed -E 's/^\s*([a-z0-9_]+)\s*=\s*/sssd_\1=/'
if command -v testparm >/dev/null 2>&1; then
  $T testparm -s 2>/dev/null | awk '/^\[/{s=$0; gsub(/[\[\]]/,"",s)} /^[ \t]*path = /{p=$0; sub(/^[ \t]*path = /,"",p); print "share="s"|"p} /^[ \t]*workgroup = /{print "smb_wg="$3} /^[ \t]*realm = /{print "smb_realm="$3}'
fi
[ -r /etc/exports ] && grep -vE '^\s*(#|$)' /etc/exports | awk '{print "nfsexp="$1}'
[ -r /proc/mounts ] && awk '$3 ~ /^(nfs|nfs4|cifs|smb3|smbfs|fuse\.sshfs|glusterfs|ceph)$/ {print "mnt="$3"|"$1"|"$2}' /proc/mounts
$P cat /etc/apt/apt.conf /etc/apt/apt.conf.d/* 2>/dev/null | grep -ioE 'Proxy[^"]*"[a-z]+://[^"]+"' | sed -E 's#.*://([^@/"]*@)?([^/"]+).*#aptproxy=\2#' | head -n 1
command -v postconf >/dev/null 2>&1 && echo "relay=$(postconf -h relayhost 2>/dev/null)"
command -v pro >/dev/null 2>&1 && $T pro status --format json 2>/dev/null | grep -o '"attached": *[a-z]*' | head -n 1 | sed 's/.*: */pro=/'
for d in /etc/nginx/sites-enabled /etc/nginx/conf.d; do [ -d "$d" ] && $P grep -rhoE '^\s*server_name\s+[^;]+' "$d" 2>/dev/null | awk '{for(i=2;i<=NF;i++) if($i!="_" && $i!="localhost") print "vhost="$i}'; done
for d in /etc/apache2/sites-enabled /etc/httpd/conf.d; do [ -d "$d" ] && $P grep -rhiE '^\s*Server(Name|Alias)\s' "$d" 2>/dev/null | awk '{for(i=2;i<=NF;i++) print "vhost="$i}'; done
FILES=""
D=""; if command -v docker >/dev/null 2>&1; then D=docker; elif command -v podman >/dev/null 2>&1; then D=podman; fi
if [ -n "$D" ]; then
  DK="$D"; if ! $D ps >/dev/null 2>&1 && [ -n "$P" ]; then DK="$P $D"; fi
  $T $DK ps -a --format '{{.Names}}|{{.Image}}|{{.State}}|{{.Status}}|{{.Ports}}|{{.Label "com.docker.compose.project"}}|{{.Label "com.docker.compose.project.working_dir"}}|{{.Label "com.docker.compose.service"}}' 2>/dev/null | head -n 80 | sed 's/^/ct=/'
  I=$($T $DK ps -aq 2>/dev/null | head -n 80)
  [ -n "$I" ] && $T $DK inspect --format '{{.Name}}|{{.RestartCount}}|{{.State.StartedAt}}|{{.Created}}|{{.Image}}' $I 2>/dev/null | sed 's/^/ci=/'
  for d in $($T $DK ps -a --format '{{.Label "com.docker.compose.project.working_dir"}}' 2>/dev/null | sort -u | head -n 8); do
    for f in "$d"/docker-compose.yml "$d"/docker-compose.yaml "$d"/compose.yml "$d"/compose.yaml; do $P test -f "$f" && FILES="$FILES $f"; done
    FILES="$FILES $($P find "$d" -maxdepth 2 -type f \( -name '*.ini' -o -name '*.conf' -o -name '.env' -o -name '*.env' -o -name '*.toml' \) -size -64k 2>/dev/null | head -n 6 | tr '\n' ' ')"
  done
fi
FILES="$FILES $(for d in /opt /srv; do $P find "$d" -maxdepth 3 -type f \( -name '.env' -o -name 'appsettings*.json' -o -name 'config.php' -o -name 'wp-config.php' -o -name '*.properties' \) -size -64k 2>/dev/null | head -n 6; done | tr '\n' ' ')"
CR=$(for f in /etc/crontab /etc/cron.d/* /var/spool/cron/crontabs/* /var/spool/cron/*; do [ -f "$f" ] && $P cat "$f" 2>/dev/null | grep -vE '^\s*(#|$|[A-Z_]+=)'; done | grep -oE '/[A-Za-z0-9._/@+-]+' | sort -u | head -n 40)
for f in $CR; do case "$f" in /dev/*|/proc/*|/bin/*|/sbin/*|/usr/bin/*|/usr/sbin/*|/usr/lib/*|/usr/share/*|/usr/libexec/*|/etc/cron*|/var/log/*|/tmp/*) continue;; esac; $P test -f "$f" && FILES="$FILES $f"; done
for f in /etc/apt/apt.conf /etc/apt/apt.conf.d/* /etc/environment /root/.netrc $FILES; do
  $P test -f "$f" 2>/dev/null || continue
  $P grep -qE '://[^/@: ]+:[^/@ ]+@' "$f" 2>/dev/null && echo "cred=$f|url"
  $P grep -qiE '^[^#;]*(pass(word|wd)?|secret|token|api[_-]?key)[A-Za-z_]*[ ]*[=:][ ]*[^ $<{]' "$f" 2>/dev/null && echo "cred=$f|key"
done
N=0
for f in $FILES; do
  N=$((N+1)); [ $N -gt 16 ] && break
  echo "file=$f"
  $P head -c 4000 "$f" 2>/dev/null | head -n 60 | sed "s|^|fx=$f\||"
done
`

// LinuxScript: Inventar (Pakete, Benutzer, Ports, Dienste, Cron) plus
// Steckbrief-Teil, in einem Lauf.
func LinuxScript() string {
	inv := strings.TrimSuffix(strings.TrimRight(inventory.Script, "\n"), "exit 0")
	return inv + linuxExtra + linuxDeep + "exit 0\n"
}

// ParseLinux liest die Ausgabe von LinuxScript.
func ParseLinux(out string, now time.Time) *Brief {
	snap := inventory.Parse(out, now)
	b := &Brief{At: now, Kind: KindLinux, OS: snap.OS, Kernel: snap.Kernel, Packages: len(snap.Packages),
		Listen: snap.Ports, Cron: snap.Cron, Admins: snap.Admins, Excerpts: map[string]string{}}
	cts := map[string]*Container{}
	var ctOrder []string
	var src string
	var deep [][2]string
	ipIf := map[string]string{}
	for _, ln := range strings.Split(out, "\n") {
		k, v, ok := strings.Cut(strings.TrimRight(ln, "\r"), "=")
		if !ok {
			continue
		}
		switch k {
		case "osid":
			b.OSID = strings.ToLower(strings.Trim(v, `"`))
		case "osver":
			b.OSVer = strings.Trim(v, `"`)
		case "hostname":
			b.Hostname = strings.TrimSpace(v)
		case "whoami":
			b.User = strings.TrimSpace(v)
		case "ip":
			if dev, addr, ok := strings.Cut(v, "|"); ok && !bridgeIf(dev) {
				ipIf[addr] = dev
				b.IPs = addUniq(b.IPs, addr)
			}
		case "srcip":
			src = strings.TrimSpace(v)
		case "gw":
			b.Gateway = strings.TrimSpace(v)
		case "rdnsvia":
			b.DNSChecked = strings.TrimSpace(v) != ""
		case "rdns":
			b.DNSName = strings.TrimSuffix(strings.TrimSpace(v), ".")
		case "virt":
			b.Virt = strings.TrimSpace(v)
		case "dmi_sys_vendor":
			b.Vendor = strings.TrimSpace(v)
		case "dmi_product_name":
			b.Product = strings.TrimSpace(v)
		case "cpus":
			b.CPUs, _ = strconv.Atoi(strings.TrimSpace(v))
		case "mem":
			f := strings.Fields(v)
			if len(f) == 4 {
				b.MemKB, b.MemFreeKB = num(f[0]), num(f[1])
				b.SwapKB = num(f[2])
				if sf := num(f[3]); sf <= b.SwapKB {
					b.SwapUseKB = b.SwapKB - sf
				}
			}
		case "fs":
			if d, ok := parseFS(v); ok {
				b.Disks = append(b.Disks, d)
			}
		case "boot":
			if s, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil && s > 0 {
				b.Boot = time.Unix(s, 0)
			}
		case "reboot":
			b.Reboot = true
		case "top":
			f := strings.Fields(v)
			if len(f) == 2 {
				b.TopMem = append(b.TopMem, Proc{Name: f[1], RSSKB: num(f[0])})
			}
		case "proc":
			b.Procs = addUniq(b.Procs, v)
		case "optdir":
			b.OptDirs = addUniq(b.OptDirs, v)
		case "run":
			b.Running = addUniq(b.Running, strings.TrimSuffix(v, ".service"))
		case "failed":
			b.Failed = addUniq(b.Failed, strings.TrimSuffix(v, ".service"))
		case "ntp":
			switch strings.ToLower(strings.TrimSpace(v)) {
			case "yes", "true":
				b.NTP = "yes"
			case "no", "false":
				b.NTP = "no"
			}
		case "ntpsrv", "ntpsrc":
			if v = strings.TrimSpace(v); v != "" && b.NTPServer == "" {
				b.NTPServer = v
			}
		case "dns":
			if v = strings.TrimSpace(v); v != "" && !strings.HasPrefix(v, "127.") && v != "::1" {
				b.DNSServers = addUniq(b.DNSServers, v)
			}
		case "realm_dom":
			if b.AD.Realm == "" {
				b.AD.Realm = strings.ToUpper(v)
			}
		case "realm_sw":
			b.AD.Via = strings.TrimSpace(v)
		case "wb_dom":
			if v = strings.TrimSpace(v); v != "" {
				b.AD.Domain, b.AD.Via = v, "winbind"
			}
		case "wb_dc":
			b.AD.DC = strings.TrimSpace(v)
		case "wb_dcip", "ads_ldap":
			if b.AD.DCIP == "" {
				b.AD.DCIP = strings.TrimSpace(v)
			}
		case "ads_name":
			if b.AD.DC == "" {
				b.AD.DC = strings.TrimSpace(v)
			}
		case "ads_realm", "smb_realm", "sssd_krb5_realm":
			if b.AD.Realm == "" {
				b.AD.Realm = strings.ToUpper(strings.TrimSpace(v))
			}
		case "smb_wg":
			if b.AD.Domain == "" && !strings.EqualFold(v, "WORKGROUP") {
				b.AD.Domain = strings.TrimSpace(v)
			}
		case "sssd_ad_domain":
			if b.AD.Realm == "" {
				b.AD.Realm = strings.ToUpper(strings.TrimSpace(v))
			}
			if b.AD.Via == "" {
				b.AD.Via = "sssd"
			}
		case "sssd_ad_server":
			if b.AD.DC == "" {
				b.AD.DC = strings.TrimSpace(strings.Split(v, ",")[0])
			}
		case "share":
			if n, p, ok := strings.Cut(v, "|"); ok && n != "global" && n != "printers" && n != "print$" && !strings.HasSuffix(n, "$") {
				b.Shares = append(b.Shares, Share{Name: n, Path: strings.TrimSpace(p)})
			}
		case "nfsexp":
			b.Exports = addUniq(b.Exports, v)
		case "mnt":
			p := strings.SplitN(v, "|", 3)
			if len(p) == 3 {
				b.Mounts = addUniq(b.Mounts, p[2]+" ← "+p[1]+" ("+p[0]+")")
			}
		case "est":
			if l, r, ok := strings.Cut(v, "|"); ok {
				b.addPeer(l, r)
			}
		case "aptproxy":
			if v = strings.TrimSpace(v); !strings.Contains(v, "@") {
				b.AptProxy = v
			}
		case "relay":
			b.Relay = strings.Trim(strings.TrimSpace(v), "[]")
		case "pro":
			b.Pro = strings.TrimSpace(v)
		case "vhost":
			b.VHosts = addUniq(b.VHosts, strings.TrimSpace(v))
		case "ct":
			p := strings.SplitN(v, "|", 8)
			if len(p) < 8 || p[0] == "" {
				continue
			}
			c := &Container{Name: p[0], Image: p[1], State: strings.ToLower(p[2]), Status: p[3], Ports: p[4], Project: p[5], Dir: p[6], Service: p[7]}
			cts[c.Name] = c
			ctOrder = append(ctOrder, c.Name)
		case "ci":
			p := strings.SplitN(v, "|", 5)
			if len(p) < 5 {
				continue
			}
			c := cts[strings.TrimPrefix(p[0], "/")]
			if c == nil {
				continue
			}
			c.Restarts, _ = strconv.Atoi(p[1])
			c.Started = parseTime(p[2])
			c.Created = parseTime(p[3])
			id := strings.TrimPrefix(p[4], "sha256:")
			if len(id) > 12 {
				id = id[:12]
			}
			c.ImageID = id
		case "cred":
			if f, kind, ok := strings.Cut(v, "|"); ok {
				b.addCred(f, kind)
			}
		case "file":
			b.Files = addUniq(b.Files, v)
		case "fx":
			if f, l, ok := strings.Cut(v, "|"); ok {
				if len(b.Excerpts[f]) < 4000 {
					b.Excerpts[f] += l + "\n"
				}
			}
		default:
			deep = append(deep, [2]string{k, v})
		}
	}
	for _, n := range ctOrder {
		b.Containers = append(b.Containers, *cts[n])
	}
	imgs := map[string]time.Time{}
	for _, kv := range deep {
		b.parseDeep(kv[0], kv[1], imgs)
	}
	for i := range b.Containers {
		if t, ok := imgs[b.Containers[i].ImageID]; ok {
			b.Containers[i].ImageAt = t
		}
	}
	b.excerptDeps()
	b.markRunning()
	if src != "" {
		b.IP = src
	} else if len(b.IPs) > 0 {
		b.IP = b.IPs[0]
	}
	var rest []string
	for _, x := range b.IPs {
		if x != b.IP {
			rest = append(rest, x)
		}
	}
	b.IPs = rest
	b.Running = sortedUniq(b.Running)
	return b
}

func (b *Brief) addCred(f, kind string) {
	for _, c := range b.Creds {
		if c.File == f && c.Kind == kind {
			return
		}
	}
	b.Creds = append(b.Creds, Cred{File: f, Kind: kind})
}

// addPeer: ausgehende Verbindung; eingehende (lokaler Port lauscht) und
// hohe Gegenports zählen nicht.
func (b *Brief) addPeer(local, remote string) {
	lp := portOf(local)
	rp := portOf(remote)
	addr := hostOf(remote)
	if lp > 0 && lp < 32768 && b.listens(lp) {
		b.addInbound(addr, lp, b.At)
		return
	}
	if rp <= 0 || rp >= 32768 || addr == "" || strings.HasPrefix(addr, "127.") || addr == "::1" {
		return
	}
	for i := range b.Peers {
		if b.Peers[i].Addr == addr && b.Peers[i].Port == rp {
			b.Peers[i].Count++
			return
		}
	}
	b.Peers = append(b.Peers, Peer{Addr: addr, Port: rp, Count: 1})
}

func (b *Brief) listens(port int) bool {
	suf := ":" + strconv.Itoa(port) + " "
	for _, l := range b.Listen {
		if strings.Contains(l+" ", suf) {
			return true
		}
	}
	return false
}

func portOf(a string) int {
	i := strings.LastIndexByte(a, ':')
	if i < 0 {
		return 0
	}
	n, _ := strconv.Atoi(a[i+1:])
	return n
}

func hostOf(a string) string {
	i := strings.LastIndexByte(a, ':')
	if i < 0 {
		return ""
	}
	h := strings.Trim(a[:i], "[]")
	return strings.TrimPrefix(h, "::ffff:")
}

func bridgeIf(dev string) bool {
	for _, p := range []string{"docker", "br-", "veth", "virbr", "cni", "flannel", "kube", "cali", "lxcbr", "lxdbr", "podman", "vxlan", "tunl", "weave"} {
		if strings.HasPrefix(dev, p) {
			return true
		}
	}
	return false
}

func num(s string) uint64 {
	n, _ := strconv.ParseUint(strings.TrimSpace(s), 10, 64)
	return n
}

var pseudoFS = map[string]bool{"tmpfs": true, "devtmpfs": true, "overlay": true, "squashfs": true, "proc": true,
	"sysfs": true, "efivarfs": true, "devfs": true, "autofs": true, "nsfs": true, "ramfs": true, "fuse.lxcfs": true}

func parseFS(v string) (Disk, bool) {
	f := strings.Fields(v)
	if len(f) < 6 || pseudoFS[f[0]] {
		return Disk{}, false
	}
	m := f[5]
	for _, p := range []string{"/snap/", "/var/lib/docker", "/var/lib/containers", "/run", "/boot/efi", "/dev"} {
		if strings.HasPrefix(m, p) {
			return Disk{}, false
		}
	}
	if !strings.HasPrefix(f[4], "/dev/") && f[0] != "zfs" && f[0] != "btrfs" {
		return Disk{}, false
	}
	d := Disk{Mount: m, TotalKB: num(f[1]), UsedKB: num(f[2]), AvailKB: num(f[3])}
	return d, d.TotalKB > 0
}

func parseTime(s string) time.Time {
	s = strings.TrimSpace(s)
	for _, l := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05.999999999 -0700 MST", "2006-01-02 15:04:05 -0700 MST"} {
		if t, err := time.Parse(l, s); err == nil && t.Year() > 1970 {
			return t
		}
	}
	return time.Time{}
}
