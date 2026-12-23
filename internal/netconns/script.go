package netconns

import (
	"strconv"
	"strings"
)

// UnixScript: läuft auf Linux/BSD/macOS als lang laufendes sh-Skript und
// gibt alle every Sekunden eine Abfrage aus (zwischen @begin und @tick). Nur
// lesend. Geht sudo ohne Passwort, läuft die Schleife einmal als root (ein
// sudo-Aufruf statt einem je Abfrage, damit das auth-Log ruhig bleibt), dann
// sind die Prozesse aller Benutzer zu sehen.
func UnixScript(every int) string {
	if every < 1 {
		every = 2
	}
	return strings.ReplaceAll(unixScript, "@EVERY@", strconv.Itoa(every))
}

const unixScript = `BODY=$(cat <<'SSHTERMY_EOF'
export LC_ALL=C
ROOT=0
[ "$(id -u)" = 0 ] && ROOT=1
echo "@root $ROOT"
command -v rustnet >/dev/null 2>&1 && echo "@rustnet"
command -v tcpdump >/dev/null 2>&1 && echo "@tcpdump"
ctr() {
  for rt in docker podman; do
    command -v $rt >/dev/null 2>&1 || continue
    $rt ps --no-trunc --format '{{.ID}}|{{.Names}}' 2>/dev/null | sed 's/^/@ctr /'
  done
}
ctr
n=0
while :; do
  echo "@begin $(date +%s)"
  if command -v ss >/dev/null 2>&1; then
    echo "@ss"
    ss -tunapi 2>/dev/null
  elif command -v lsof >/dev/null 2>&1; then
    echo "@lsof"
    lsof -nP -iTCP -iUDP -FpcPnT 2>/dev/null
  else
    echo "@none"
  fi
  if [ -r /proc/net/snmp ]; then
    echo "@snmp"
    cat /proc/net/snmp /proc/net/netstat 2>/dev/null
  fi
  if [ -r /proc/net/dev ]; then
    echo "@dev"
    tail -n +3 /proc/net/dev
  fi
  if [ $((n % 5)) = 0 ] && [ -r /proc/self/cgroup ] && command -v ss >/dev/null 2>&1; then
    echo "@cg"
    for p in $(ss -tunapH 2>/dev/null | grep -o 'pid=[0-9]*' | cut -d= -f2 | sort -u); do
      c=$(grep -m1 -E 'docker|libpod|kubepods|containerd|lxc' /proc/$p/cgroup 2>/dev/null) && echo "$p $c"
    done
    if [ $n -gt 0 ] && [ $((n % 30)) = 0 ]; then ctr; fi
  fi
  echo "@tick"
  n=$((n+1))
  sleep @EVERY@
done
SSHTERMY_EOF
)
if [ "$(id -u)" != 0 ] && command -v sudo >/dev/null 2>&1 && sudo -n true 2>/dev/null; then
  exec sudo -n sh -c "$BODY"
fi
eval "$BODY"
`

// WindowsScript: eine Abfrage in PowerShell (über WinRM oder SSH zu einem
// Windows-Server; wird regelmäßig neu gestartet, weil WinRM nicht streamt).
const WindowsScript = `$ErrorActionPreference='SilentlyContinue'
$p=@{}; Get-Process | ForEach-Object { $p[[int]$_.Id]=$_.ProcessName }
$adm=([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
if($adm){'@root 1'}else{'@root 0'}
if(Get-Command rustnet -ErrorAction SilentlyContinue){'@rustnet'}
'@begin ' + [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
'@win'
Get-NetTCPConnection | ForEach-Object { 'T|'+$_.State+'|'+$_.LocalAddress+'|'+$_.LocalPort+'|'+$_.RemoteAddress+'|'+$_.RemotePort+'|'+$_.OwningProcess+'|'+$p[[int]$_.OwningProcess] }
Get-NetUDPEndpoint | ForEach-Object { 'U|Bound|'+$_.LocalAddress+'|'+$_.LocalPort+'|||'+$_.OwningProcess+'|'+$p[[int]$_.OwningProcess] }
foreach($t in @(Get-CimInstance Win32_PerfRawData_Tcpip_TCPv4) + @(Get-CimInstance Win32_PerfRawData_Tcpip_TCPv6)){ if($t){ '@wstat |'+$t.ConnectionFailures+'|'+$t.ConnectionsReset+'|'+$t.SegmentsRetransmittedPersec+'|'+$t.SegmentsSentPersec } }
Get-CimInstance Win32_PerfRawData_Tcpip_NetworkInterface | ForEach-Object { '@wif |'+$_.Name+'|'+$_.PacketsReceivedErrors+'|'+$_.PacketsReceivedDiscarded+'|'+$_.PacketsOutboundErrors+'|'+$_.PacketsOutboundDiscarded+'|'+$_.BytesReceivedPersec+'|'+$_.BytesSentPersec }
'@tick'
`

// WindowsLoopScript: wie WindowsScript, aber als Schleife für die lokale
// PowerShell (ein Prozess statt einer je Abfrage).
func WindowsLoopScript(every int) string {
	if every < 1 {
		every = 2
	}
	return "while($true){\n" + WindowsScript + "[Console]::Out.Flush()\nStart-Sleep -Seconds " + strconv.Itoa(every) + "\n}\n"
}
