package brief

import (
	"strconv"
	"strings"
	"time"
)

// WindowsScript: Steckbrief eines Windows-Servers per PowerShell (WinRM
// oder OpenSSH). Nur lesend, kurz genug für die Kommandozeile (-EncodedCommand).
const WindowsScript = `$ErrorActionPreference='SilentlyContinue'
$o=Get-CimInstance Win32_OperatingSystem;$c=Get-CimInstance Win32_ComputerSystem
"os=$($o.Caption)";"osver=$($o.Version)";"hostname=$($c.DNSHostName).$($c.Domain)";"whoami=$env:USERNAME"
"boot=$([int64](($o.LastBootUpTime.ToUniversalTime())-[datetime]'1970-01-01').TotalSeconds)"
"cpus=$($c.NumberOfLogicalProcessors)";"mem=$($o.TotalVisibleMemorySize) $($o.FreePhysicalMemory) 0 0"
"dmi_sys_vendor=$($c.Manufacturer)";"dmi_product_name=$($c.Model)";"wdom=$($c.Domain)|$($c.PartOfDomain)"
Get-CimInstance Win32_LogicalDisk -Filter 'DriveType=3'|%{"fs=NTFS $([int64]($_.Size/1kb)) $([int64](($_.Size-$_.FreeSpace)/1kb)) $([int64]($_.FreeSpace/1kb)) /dev/$($_.DeviceID) $($_.DeviceID)"}
Get-NetIPAddress -AddressFamily IPv4|?{$_.IPAddress -notlike '127.*' -and $_.IPAddress -notlike '169.254*'}|%{"ip=$($_.InterfaceAlias)|$($_.IPAddress)"}
(Get-NetRoute -DestinationPrefix 0.0.0.0/0|Sort RouteMetric|Select -First 1)|%{"gw=$($_.NextHop)"}
(Get-DnsClientServerAddress -AddressFamily IPv4).ServerAddresses|%{"dns=$_"}
if($c.PartOfDomain){"wb_dc=$((nltest /dsgetdc:$($c.Domain) 2>$null|Select-String 'DC: ').ToString().Trim() -replace 'DC: \\\\','')"}
Get-WindowsFeature|?{$_.Installed -and $_.FeatureType -eq 'Role'}|%{"role=$($_.DisplayName)"}
Get-Service|?{$_.Status -eq 'Running' -and $_.StartType -eq 'Automatic'}|%{"run=$($_.Name)|$($_.DisplayName)"}
$p=@{};Get-Process|%{$p[$_.Id]=$_.ProcessName}
Get-NetTCPConnection -State Listen|%{"port=tcp $($_.LocalAddress):$($_.LocalPort) $($p[[int]$_.OwningProcess])"}
Get-NetTCPConnection -State Established|select -First 300|%{"est=$($_.LocalAddress):$($_.LocalPort)|$($_.RemoteAddress):$($_.RemotePort)"}
Get-ScheduledTask|?{$_.State -ne 'Disabled' -and $_.TaskPath -notlike '\Microsoft\*'}|%{"task=$($_.TaskPath)$($_.TaskName)|$((($_.Actions|%{$_.Execute+' '+$_.Arguments}) -join '; ').Trim())|$($_.Principal.UserId)"}
Get-SmbShare|?{$_.Name -notmatch '\$$'}|%{"share=$($_.Name)|$($_.Path)"}
Import-Module WebAdministration;Get-Website|%{"vhost=$($_.Name) ($(($_.bindings.Collection|%{$_.bindingInformation}) -join ', '))"}
"ntpsrc=$((w32tm /query /source) -join '')"
$s=(w32tm /query /status) -join ' ';if($s -match 'Local CMOS|Free-running'){'ntp=no'}elseif($s -match 'Source'){'ntp=yes'}
if(Test-Path 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\WindowsUpdate\Auto Update\RebootRequired'){'reboot=1'}
Get-Process|sort WS -Desc|select -First 5|%{"top=$([int64]($_.WS/1kb)) $($_.ProcessName)"}
Get-LocalGroupMember Administrators|%{"admin=$($_.Name)|Administrators"}
`

// ParseWindows liest die Ausgabe von WindowsScript.
func ParseWindows(out string, now time.Time) *Brief {
	b := &Brief{At: now, Kind: KindWindows, OSID: "windows", Excerpts: map[string]string{}}
	for _, ln := range strings.Split(out, "\n") {
		k, v, ok := strings.Cut(strings.TrimRight(ln, "\r"), "=")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		switch k {
		case "os":
			b.OS = strings.TrimPrefix(v, "Microsoft ")
		case "osver":
			b.Kernel = v
		case "hostname":
			b.Hostname = strings.TrimSuffix(v, ".WORKGROUP")
		case "whoami":
			b.User = v
		case "boot":
			if s, err := strconv.ParseInt(v, 10, 64); err == nil && s > 0 {
				b.Boot = time.Unix(s, 0)
			}
		case "cpus":
			b.CPUs, _ = strconv.Atoi(v)
		case "mem":
			if f := strings.Fields(v); len(f) >= 2 {
				b.MemKB, b.MemFreeKB = num(f[0]), num(f[1])
			}
		case "dmi_sys_vendor":
			b.Vendor = v
		case "dmi_product_name":
			b.Product = v
		case "wdom":
			if d, in, ok := strings.Cut(v, "|"); ok && strings.EqualFold(in, "true") {
				b.AD.Domain, b.AD.Via = d, "Windows"
			}
		case "wb_dc":
			b.AD.DC = strings.TrimPrefix(v, `\\`)
		case "fs":
			if d, ok := parseFS(v); ok {
				b.Disks = append(b.Disks, d)
			}
		case "ip":
			if dev, addr, ok := strings.Cut(v, "|"); ok && !strings.Contains(strings.ToLower(dev), "vethernet") && !strings.HasPrefix(strings.ToLower(dev), "loopback") {
				b.IPs = addUniq(b.IPs, addr)
			}
		case "gw":
			b.Gateway = v
		case "dns":
			if !strings.HasPrefix(v, "127.") {
				b.DNSServers = addUniq(b.DNSServers, v)
			}
		case "role":
			b.Roles = addUniq(b.Roles, v)
		case "run":
			n, _, _ := strings.Cut(v, "|")
			b.Running = addUniq(b.Running, n)
		case "port":
			f := strings.Fields(v)
			if len(f) >= 2 {
				addr := f[1]
				if i := strings.LastIndexByte(addr, ':'); i >= 0 {
					switch addr[:i] {
					case "0.0.0.0", "::", "[::]":
						addr = "*:" + addr[i+1:]
					}
				}
				line := "tcp " + addr
				if len(f) >= 3 {
					line += " " + f[2]
				}
				b.Listen = addUniq(b.Listen, line)
			}
		case "est":
			if l, r, ok := strings.Cut(v, "|"); ok {
				b.addPeer(l, r)
			}
		case "task":
			p := strings.SplitN(v, "|", 3)
			if len(p) == 3 {
				t := p[0] + ": " + p[1]
				if p[2] != "" {
					t += " (" + p[2] + ")"
				}
				b.Tasks = addUniq(b.Tasks, t)
			}
		case "share":
			if n, p, ok := strings.Cut(v, "|"); ok {
				b.Shares = append(b.Shares, Share{Name: n, Path: p})
			}
		case "vhost":
			b.VHosts = addUniq(b.VHosts, v)
		case "ntpsrc":
			if v != "" && !strings.Contains(v, "Local CMOS") && !strings.Contains(v, "Free-running") {
				b.NTPServer = strings.TrimSuffix(strings.Split(v, ",")[0], " ")
			}
		case "ntp":
			b.NTP = v
		case "reboot":
			b.Reboot = true
		case "top":
			if f := strings.Fields(v); len(f) == 2 {
				b.TopMem = append(b.TopMem, Proc{Name: f[1], RSSKB: num(f[0])})
			}
		case "admin":
			if n, g, ok := strings.Cut(v, "|"); ok {
				b.Admins = addUniq(b.Admins, n+" ("+g+")")
			}
		}
	}
	if len(b.IPs) > 0 {
		b.IP = b.IPs[0]
		b.IPs = b.IPs[1:]
	}
	if strings.Contains(strings.ToLower(b.Vendor+b.Product), "vmware") {
		b.Virt = "vmware"
	} else if strings.Contains(b.Product, "Virtual Machine") && strings.Contains(b.Vendor, "Microsoft") {
		b.Virt = "microsoft"
	}
	b.Running = sortedUniq(b.Running)
	b.OSVer = winVersion(b.OS)
	return b
}

// winVersion: „Windows Server 2019 Standard“ → „2019“.
func winVersion(os string) string {
	for _, f := range strings.Fields(os) {
		if len(f) == 4 && f[0] == '2' {
			if _, err := strconv.Atoi(f); err == nil {
				if strings.Contains(os, " R2") {
					return f + " R2"
				}
				return f
			}
		}
	}
	for _, f := range strings.Fields(os) {
		if f == "10" || f == "11" {
			return f
		}
	}
	return ""
}
