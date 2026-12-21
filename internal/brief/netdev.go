package brief

import (
	"regexp"
	"strings"
	"time"
)

// SwitchInput: was sshTermy über ein Netzwerkgerät schon weiß (F6-Übersicht,
// Systemprofil, letzte gesicherte Konfiguration). Für den Steckbrief wird
// nicht eigens verbunden.
type SwitchInput struct {
	Vendor, Model, Firmware, OS, Uptime string
	Name                                string
	PortsUp, PortsDown                  int
	VLANs                               []string // „10 Server“
	Config                              string   // letzte Sicherung, leer = keine
	BackupAt                            time.Time
	CPUPct, MemPct                      int // -1 = unbekannt
}

var (
	rxCfgHost    = regexp.MustCompile(`(?im)^\s*(?:hostname|sysname|system-name|set system host-name)\s+"?([^"\s]+)"?`)
	rxCfgIP      = regexp.MustCompile(`(?im)^\s*ip address\s+(\d+\.\d+\.\d+\.\d+)(?:[ /]\S+)?`)
	rxCfgGW      = regexp.MustCompile(`(?im)^\s*(?:ip default-gateway|ip route 0\.0\.0\.0 0\.0\.0\.0|ip route 0\.0\.0\.0/0)\s+(\S+)`)
	rxCfgNTP     = regexp.MustCompile(`(?im)^\s*(?:ntp server|sntp server(?: priority \d+)?|timesync ntp server|clock timezone-server)\s+(\S+)`)
	rxCfgLog     = regexp.MustCompile(`(?im)^\s*(?:logging(?: host)?|syslog-server|info-center loghost)\s+(\d+\.\d+\.\d+\.\d+|[a-z][\w.-]+\.[a-z]{2,})`)
	rxCfgSNMP    = regexp.MustCompile(`(?im)^\s*snmp-server host\s+(\S+)`)
	rxCfgAAA     = regexp.MustCompile(`(?im)^\s*(?:radius-server host|tacacs-server host|radius server)\s+(\S+)`)
	rxCfgDNS     = regexp.MustCompile(`(?im)^\s*(?:ip name-server|ip dns server-address|dns-server)\s+(\S+)`)
	rxCfgTrunk   = regexp.MustCompile(`(?im)^\s*trunk\s+(\S+)\s+(trk\d+|lag\s*\d+)`)
	rxCfgIface   = regexp.MustCompile(`(?im)^\s*interface\s+(\S+(?:\s\S+)?)\s*$`)
	rxCfgDescr   = regexp.MustCompile(`(?im)^\s*(?:description|name)\s+"?([^"\n]+?)"?\s*$`)
	rxCfgUplink  = regexp.MustCompile(`(?i)uplink|core|trunk|backbone|wan|firewall|router|isl|stack`)
	rxCfgSecrets = regexp.MustCompile(`(?im)^\s*(?:snmp-server community\s+"?(?:public|private)"?|password manager plaintext|no aaa authentication)`)
)

// FromSwitch: Steckbrief eines Netzwerkgeräts.
func FromSwitch(in SwitchInput, now time.Time) *Brief {
	b := &Brief{At: now, Kind: KindSwitch, Model: in.Model, Firmware: in.Firmware, OS: in.OS, Uptime: in.Uptime,
		Hostname: in.Name, PortsUp: in.PortsUp, PortsAll: in.PortsUp + in.PortsDown, VLANs: in.VLANs, LastBackup: in.BackupAt,
		Excerpts: map[string]string{}}
	cfg := in.Config
	if cfg == "" {
		return b
	}
	if m := rxCfgHost.FindStringSubmatch(cfg); m != nil && b.Hostname == "" {
		b.Hostname = m[1]
	}
	for _, m := range rxCfgIP.FindAllStringSubmatch(cfg, 8) {
		if b.IP == "" {
			b.IP = m[1]
		} else {
			b.IPs = addUniq(b.IPs, m[1])
		}
	}
	if m := rxCfgGW.FindStringSubmatch(cfg); m != nil {
		b.Gateway = m[1]
	}
	if m := rxCfgNTP.FindStringSubmatch(cfg); m != nil {
		b.NTPServer = m[1]
	}
	for _, m := range rxCfgDNS.FindAllStringSubmatch(cfg, 4) {
		b.DNSServers = addUniq(b.DNSServers, m[1])
	}
	add := func(role string, rx *regexp.Regexp) {
		for _, m := range rx.FindAllStringSubmatch(cfg, 6) {
			t := strings.Trim(m[1], `"`)
			dup := false
			for _, d := range b.NetDeps {
				if d.Role == role && d.Target == t {
					dup = true
				}
			}
			if !dup {
				b.NetDeps = append(b.NetDeps, Dep{Role: role, Target: t})
			}
		}
	}
	add("Syslog", rxCfgLog)
	add("SNMP", rxCfgSNMP)
	add("RADIUS/TACACS", rxCfgAAA)
	for _, m := range rxCfgTrunk.FindAllStringSubmatch(cfg, 12) {
		b.Uplinks = addUniq(b.Uplinks, strings.ToUpper(m[2])+": "+m[1])
	}
	// Schnittstellen mit sprechender Beschreibung (uplink, core …)
	blocks := rxCfgIface.FindAllStringSubmatchIndex(cfg, -1)
	for i, loc := range blocks {
		end := len(cfg)
		if i+1 < len(blocks) {
			end = blocks[i+1][0]
		}
		body := cfg[loc[1]:end]
		if j := strings.Index(body, "\nexit"); j >= 0 {
			body = body[:j]
		}
		if d := rxCfgDescr.FindStringSubmatch(body); d != nil && rxCfgUplink.MatchString(d[1]) {
			b.Uplinks = addUniq(b.Uplinks, cfg[loc[2]:loc[3]]+": "+strings.TrimSpace(d[1]))
		}
		if len(b.Uplinks) >= 10 {
			break
		}
	}
	if rxCfgSecrets.MatchString(cfg) {
		b.Creds = append(b.Creds, Cred{File: "running-config", Kind: "weak"})
	}
	return b
}
