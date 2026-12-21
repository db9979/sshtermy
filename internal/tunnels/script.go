package tunnels

import "strings"

// LinuxScript liest nur. Läuft es als root (sshTermy startet es wenn möglich
// über sudo), sieht es alle Prozesse samt Verbindungen; sonst nur die eigenen
// Verbindungen und keine fremden Datei-Deskriptoren.
//
// Ausgabe je Zeile „schlüssel=wert“, Felder mit „|“ getrennt (siehe Parse).
func LinuxScript() string {
	return strings.NewReplacer("@RE@", ProcRegex(), "@SH@", "^("+shellNames+")$", "@SUS@", SuspectPattern, "@M@", Marker).Replace(linuxScript)
}

const linuxScript = `# @M@ (sshTermy Tunnel-Suche, nur lesend)
export LC_ALL=C
[ "$(id -u)" = 0 ] && echo "root=1"
echo "self=$$ $PPID"
RE='@RE@'
SH='@SH@'
SUS='@SUS@'
PS="ps -wweo pid=,ppid=,user:32=,etimes=,args="
$PS >/dev/null 2>&1 || PS="ps -wweo pid=,ppid=,user=,etimes=,args="
$PS >/dev/null 2>&1 || PS="ps -eo pid=,ppid=,user=,args="
$PS 2>/dev/null | awk -v re="$RE" -v sus="$SUS" -v m="@M@" -v ps="$PS" '
index($0, m) == 0 {
  a = (ps ~ /etimes/) ? $5 : $4; n = split(a, q, "/"); b = q[n]; sub(/:$/, "", b)
  if (b ~ re || b == "sshd" || b == "sshd-session" || b ~ /^sshd:/ || $0 ~ sus) {
    if (ps ~ /etimes/) { printf "p=%s|%s|%s|%s|", $1, $2, $3, $4; s = 5 } else { printf "p=%s|%s|%s|-1|", $1, $2, $3; s = 4 }
    for (i = s; i <= NF; i++) printf "%s%s", $i, (i < NF ? " " : ""); print ""
  }
}'
# Shells, deren Ein- und Ausgabe ein Netzwerk-Socket ist (Reverse-Shell)
for d in /proc/[0-9]*; do
  c=$(cat "$d/comm" 2>/dev/null) || continue
  case "$c" in bash|sh|dash|zsh|ksh|ash|busybox|python*|perl*|php*|ruby*|lua*|node|nc|ncat|socat|telnet|pwsh) ;; *) continue;; esac
  f0=$(readlink "$d/fd/0" 2>/dev/null); f1=$(readlink "$d/fd/1" 2>/dev/null)
  case "$f0" in socket:*) ;; *) continue;; esac
  case "$f1" in socket:*) ;; *) continue;; esac
  p=${d#/proc/}
  a=$(tr '\0' ' ' < "$d/cmdline" 2>/dev/null)
  case "$a" in *@M@*) continue;; esac
  st=$(awk '{print $4"|"$22}' "$d/stat" 2>/dev/null)
  u=$(stat -c %U "$d" 2>/dev/null)
  echo "rs=$p|${st%%|*}|$u|-1|$a"
done
# Verbindungen und lauschende Ports der Kandidaten
if command -v ss >/dev/null 2>&1; then
  ss -tnp state established 2>/dev/null | awk -v re="$RE" -v sh="$SH" 'NR > 1 {
    u = $NF; n = u; sub(/^users:\(\("/, "", n); sub(/".*/, "", n)
    if (n ~ re || n ~ sh) { p = u; sub(/.*pid=/, "", p); sub(/[^0-9].*/, "", p); print "est=" p "|" $(NF-2) "|" $(NF-1) }
  }' | head -800
  ss -ltnp 2>/dev/null | awk -v re="$RE" 'NR > 1 {
    u = $NF; n = u; sub(/^users:\(\("/, "", n); sub(/".*/, "", n)
    if (n ~ re || n == "sshd" || n == "sshd-session") { p = u; sub(/.*pid=/, "", p); sub(/[^0-9].*/, "", p); print "lis=" p "|" $4 "|" }
  }' | head -400
else
  echo "noss=1"
fi
# Wie gestartet: cgroup → systemd-Unit oder Container
$PS 2>/dev/null | awk -v re="$RE" -v m="@M@" -v ps="$PS" 'index($0, m) == 0 { a = (ps ~ /etimes/) ? $5 : $4; n = split(a, q, "/"); if (q[n] ~ re) print $1 }' | while read -r p; do
  cg=$(grep -E '(\.service|\.scope|/docker/)' "/proc/$p/cgroup" 2>/dev/null | head -1)
  [ -n "$cg" ] && echo "cg=$p|$cg"
done > /tmp/.sshtermy-tun.$$ 2>/dev/null
cat /tmp/.sshtermy-tun.$$ 2>/dev/null
if command -v systemctl >/dev/null 2>&1; then
  for u in $(sed -n 's/.*\/\([^/]*\.service\).*/\1/p' /tmp/.sshtermy-tun.$$ 2>/dev/null | sort -u) $(ip -o link show 2>/dev/null | awk -F': ' '$2 ~ /^wg/ {sub(/@.*/, "", $2); print "wg-quick@" $2 ".service"}'); do
    case "$u" in user@*|cron.service|crond.service|ssh.service|sshd.service) continue;; esac
    e=$(systemctl is-enabled "$u" 2>/dev/null); [ -n "$e" ] || e=$(systemctl --global is-enabled "$u" 2>/dev/null)
    fp=$(systemctl show -p FragmentPath --value "$u" 2>/dev/null); rs=$(systemctl show -p Restart --value "$u" 2>/dev/null)
    echo "unit=$u|$e|$fp|$rs"
  done
fi
rm -f /tmp/.sshtermy-tun.$$
# Cron (auch @reboot)
for f in /etc/crontab /etc/cron.d/* /var/spool/cron/crontabs/* /var/spool/cron/*; do
  [ -f "$f" ] || continue
  grep -vE '^[[:space:]]*(#|$)' "$f" 2>/dev/null | awk -v re="$RE" -v f="$f" '{
    for (i = 1; i <= NF; i++) { n = split($i, q, "/"); if (q[n] ~ re && q[n] != "ssh" || q[n] == "ssh" && $0 ~ / -[a-zA-Z]*[NRLDw]/) { print "cron=" f "|" $0; break } }
  }'
done
# Container mit Tunnel-Images
if command -v docker >/dev/null 2>&1; then
  docker ps --no-trunc --format '{{.ID}}|{{.Names}}|{{.Image}}' 2>/dev/null | grep -Ei '\|[^|]*(cloudflared|ngrok|frp|chisel|tailscale|wireguard|zerotier|openvpn|rathole|bore|gost|autossh|inlets|netbird|nebula)[^|]*$' | head -30 | while IFS='|' read -r id n img; do
    r=$(docker inspect -f '{{.HostConfig.RestartPolicy.Name}}' "$id" 2>/dev/null)
    echo "ct=$id|$n|$img|${r:-no}"
  done
fi
# VPN-Schnittstellen
ip -o addr show 2>/dev/null | awk '$2 ~ /^(tun|tap|wg|tailscale|zt|nebula|wt|utun)/ {print "ifa=" $2 "|" $4}'
command -v wg >/dev/null 2>&1 && wg show all endpoints 2>/dev/null | awk '{print "wgep=" $1 "|" $3}'
# sshTermy-Anker: Vermittler aus der Einstellungsdatei (ohne Schlüssel)
for f in /etc/sshtermy-anker/anker.json /root/.config/sshtermy/anker.json /home/*/.config/sshtermy/anker.json /run/credentials/sshtermy-anker.service/anker.json $($PS 2>/dev/null | sed -n 's/.*anker start.*--datei[ =]\([^ ]*\).*/\1/p' | grep -v @M@); do
  [ -r "$f" ] || continue
  b=$(sed -n 's/.*"base" *: *"\([^"]*\)".*/\1/p' "$f" | head -1); fp=$(sed -n 's/.*"fp" *: *"\([^"]*\)".*/\1/p' "$f" | head -1)
  [ -n "$b" ] && echo "anchor=$f|$b|$fp"
done
# sshd: Weiterleitung erlaubt?
S=$(command -v sshd 2>/dev/null || echo /usr/sbin/sshd)
[ -x "$S" ] && $S -T 2>/dev/null | grep -Ei '^(port|allowtcpforwarding|gatewayports|permittunnel|allowstreamlocalforwarding|permitlisten|permitopen) ' | sed 's/^/sshd=/'
exit 0
`

// WindowsScript: dasselbe für Windows (PowerShell), nur lesend.
func WindowsScript() string {
	re := strings.TrimSuffix(strings.TrimPrefix(ProcRegex(), "^("), ")$")
	return strings.NewReplacer("@RE@", re, "@M@", Marker).Replace(windowsScript)
}

const windowsScript = `# @M@ (sshTermy Tunnel-Suche, nur lesend)
$ErrorActionPreference = 'SilentlyContinue'
"windows=1"
$adm = ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
if ($adm) { "root=1" }
"self=$PID"
$re = '^(@RE@)(\.exe)?$'
$pids = @{}
Get-CimInstance Win32_Process | Where-Object { ($_.Name -match $re -or $_.CommandLine -match 'Net\.Sockets\.TCPClient') -and $_.CommandLine -notmatch '@M@' } | ForEach-Object {
  $o = $_; $u = ''
  try { $u = (Invoke-CimMethod -InputObject $o -MethodName GetOwner).User } catch {}
  $age = -1; if ($o.CreationDate) { $age = [int]((Get-Date) - $o.CreationDate).TotalSeconds }
  $pids[[int]$o.ProcessId] = 1
  $cl = "$($o.CommandLine)" -replace '[\r\n|]', ' '
  if (-not $cl) { $cl = $o.Name }
  "p=$($o.ProcessId)|$($o.ParentProcessId)|$u|$age|$cl"
}
Get-NetTCPConnection -State Established | Where-Object { $pids.ContainsKey([int]$_.OwningProcess) } | Select-Object -First 800 | ForEach-Object { "est=$($_.OwningProcess)|$($_.LocalAddress):$($_.LocalPort)|$($_.RemoteAddress):$($_.RemotePort)" }
Get-NetTCPConnection -State Listen | Where-Object { $pids.ContainsKey([int]$_.OwningProcess) } | Select-Object -First 400 | ForEach-Object { "lis=$($_.OwningProcess)|$($_.LocalAddress):$($_.LocalPort)|" }
Get-CimInstance Win32_Service | Where-Object { $_.PathName -match '(cloudflared|ngrok|frpc|frps|chisel|tailscale|zerotier|openvpn|wireguard|nebula|netbird|\\ssh\.exe|plink|autossh|rathole|bore|gost|sshtermy)' } | ForEach-Object {
  "svc=$($_.Name)|$($_.State)|$($_.StartMode)|$($_.ProcessId)|$(($_.PathName) -replace '[\r\n|]', ' ')"
}
Get-ScheduledTask | Where-Object { $_.State -ne 'Disabled' } | ForEach-Object {
  $t = $_
  foreach ($a in $t.Actions) {
    $cmd = "$($a.Execute) $($a.Arguments)"
    if ($cmd -match '(cloudflared|ngrok|frpc|chisel|ssh\.exe|plink|autossh|rathole|bore|gost|socat|ncat|TCPClient)') { "task=$($t.TaskPath)$($t.TaskName)|$($t.State)|$($cmd -replace '[\r\n|]', ' ')" }
  }
}
Get-NetIPAddress | Where-Object { $_.InterfaceAlias -match '(?i)tailscale|wireguard|zerotier|^wg|openvpn|tap|tun|nebula|netbird' } | ForEach-Object { "ifa=$($_.InterfaceAlias)|$($_.IPAddress)/$($_.PrefixLength)" }
foreach ($f in @("$env:ProgramData\sshtermy-anker\anker.json", "$env:APPDATA\sshtermy\anker.json")) {
  if (Test-Path $f) { $j = Get-Content $f -Raw | ConvertFrom-Json; if ($j.base) { "anchor=$f|$($j.base)|$($j.fp)" } }
}
`
