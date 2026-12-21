package brief

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/i18n"
)

// Ausgabe wie bei klebdmarc01 (Beispiel aus der Praxis, verfremdet).
const dmarcOut = `os=Ubuntu 20.04.6 LTS
kernel=5.4.0-200-generic
pkg=bash|5.0-6ubuntu1
pkg=openssh-server|1:8.2p1
user=rootadmin|1000|/bin/bash
admin=rootadmin|sudo
cron=/var/spool/cron/crontabs/root|0 0 * * * /home/rootadmin/dmarcreports.sh
cron=/var/spool/cron/crontabs/root|0 1 * * * /home/rootadmin/.ad_renewal.sh
port=tcp|0.0.0.0:22|users:(("sshd",pid=800,fd=3))
port=tcp|0.0.0.0:445|users:(("smbd",pid=900,fd=3))
port=tcp|0.0.0.0:139|users:(("smbd",pid=900,fd=4))
port=tcp|0.0.0.0:3000|users:(("docker-proxy",pid=1200,fd=4))
port=tcp|[::]:3000|users:(("docker-proxy",pid=1201,fd=4))
port=udp|127.0.0.53%lo:53|users:(("systemd-resolve",pid=500,fd=12))
svc=ssh.service
osid=ubuntu
osver=20.04
hostname=klebdmarc01
whoami=rootadmin
ip=ens3|172.31.2.121
ip=docker0|172.17.0.1
ip=br-1234|172.18.0.1
srcip=172.31.2.121
gw=172.31.0.1
rdnsvia=dig
rdns=
virt=kvm
dmi_sys_vendor=Nutanix
dmi_product_name=AHV
cpus=1
mem=1886000 300000 2000000 1165000
fs=ext4 41000000 17200000 21900000 /dev/sda2 /
fs=tmpfs 100000 0 100000 tmpfs /run
fs=squashfs 60000 60000 0 /dev/loop1 /snap/core/1
boot=1753171200
top=560000 java
top=90000 dockerd
proc=ninjarmm-agent
proc=sshd
optdir=/opt/NinjaRMMAgent
run=ssh.service
run=smbd.service
run=nmbd.service
run=winbind.service
run=docker.service
run=cron.service
run=systemd-journald.service
ntp=no
dns=127.0.0.53
dns=172.31.1.17
dns=172.31.1.18
wb_dom=KLEBCHEMIE
wb_dc=dc01.klebchemie.local
wb_dcip=172.31.1.17
smb_wg=KLEBCHEMIE
share=dmarc|/srv/dmarc
est=172.31.2.121:51234|172.31.1.17:389
est=172.31.2.121:51236|172.31.1.17:445
est=172.31.2.121:22|172.31.9.9:60000
est=172.31.2.121:51300|10.0.0.5:993
aptproxy=proxy.example.local:3128
pro=false
ct=dmarc-visualizer-grafana-1|grafana/grafana:9.1.0|running|Up 6 seconds|0.0.0.0:3000->3000/tcp, :::3000->3000/tcp|dmarc-visualizer|/home/rootadmin/dmarc-visualizer|grafana
ct=dmarc-visualizer-elasticsearch-1|docker.elastic.co/elasticsearch/elasticsearch:7.17.5|running|Up 5 months|9200/tcp, 9300/tcp|dmarc-visualizer|/home/rootadmin/dmarc-visualizer|elasticsearch
ct=dmarc-visualizer-parsedmarc-1|patschi/parsedmarc|running|Up 5 months||dmarc-visualizer|/home/rootadmin/dmarc-visualizer|parsedmarc
ct=old1|5e8816ee5207|exited|Exited (0) 17 months ago||||
ct=old2|5e8816ee5207|exited|Exited (0) 17 months ago||||
ci=/dmarc-visualizer-grafana-1|12|2026-12-18T09:59:54Z|2025-07-22T10:00:00Z|sha256:aaaaaaaaaaaabbbb
ci=/dmarc-visualizer-elasticsearch-1|0|2026-07-22T10:00:00Z|2025-07-22T10:00:00Z|sha256:bbbbbbbbbbbbcccc
ci=/old1|0|2025-07-01T10:00:00Z|2025-07-01T10:00:00Z|sha256:5e8816ee5207ffff
ci=/old2|0|2025-07-01T10:00:00Z|2025-07-01T10:00:00Z|sha256:5e8816ee5207ffff
cred=/etc/apt/apt.conf.d/90curtin-aptproxy|url
file=/home/rootadmin/dmarc-visualizer/docker-compose.yml
fx=/home/rootadmin/dmarc-visualizer/docker-compose.yml|services:
fx=/home/rootadmin/dmarc-visualizer/docker-compose.yml|  parsedmarc:
file=/home/rootadmin/dmarcreports.sh
fx=/home/rootadmin/dmarcreports.sh|#!/bin/sh
fx=/home/rootadmin/dmarcreports.sh|fetchmail -f /home/rootadmin/.fetchmailrc
`

var at = time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)

func dmarc(t *testing.T) *Brief {
	t.Helper()
	b := ParseLinux(dmarcOut, at)
	b.Alias = "klebdmarc01"
	return b
}

func TestParseLinuxDMARC(t *testing.T) {
	b := dmarc(t)
	if b.IP != "172.31.2.121" || len(b.IPs) != 0 {
		t.Errorf("IP %q, weitere %v (Docker-Netze dürfen nicht zählen)", b.IP, b.IPs)
	}
	if !b.DNSChecked || b.DNSName != "" {
		t.Error("kein DNS-Eintrag nicht erkannt")
	}
	if got := b.Platform(); got != "Nutanix-VM, 1 vCPU, 1,8 GB RAM, 39 GB Disk (44 %)" {
		t.Errorf("Plattform: %q", got)
	}
	if b.AD.Domain != "KLEBCHEMIE" || b.AD.DCIP != "172.31.1.17" || b.AD.Via != "winbind" {
		t.Errorf("AD: %+v", b.AD)
	}
	if len(b.Containers) != 5 || b.Containers[0].Restarts != 12 || b.Containers[3].ImageID != "5e8816ee5207" {
		t.Errorf("Container: %+v", b.Containers)
	}
	if b.AptProxy != "proxy.example.local:3128" || len(b.Creds) != 1 {
		t.Errorf("Proxy %q, Creds %v", b.AptProxy, b.Creds)
	}
	if len(b.Peers) != 3 {
		t.Errorf("eingehende SSH-Verbindung zählt nicht als Abhängigkeit: %+v", b.Peers)
	}
	if !strings.Contains(b.Excerpts["/home/rootadmin/dmarcreports.sh"], "fetchmail") {
		t.Error("Auszug fehlt")
	}
}

func TestFinishDMARC(t *testing.T) {
	b := dmarc(t)
	Finish(b, nil, nil, at)
	var names []string
	for _, s := range b.Services {
		names = append(names, s.Name+"="+s.Purpose+"@"+strings.Join(s.Ports, ","))
	}
	all := strings.Join(names, "\n")
	for _, want := range []string{"ssh=Administration@22", "nmbd / smbd / winbind=SMB-Freigabe, AD-Mitgliedschaft@139,445",
		"Docker-Compose dmarc-visualizer=Dashboards, Suchindex / Datenspeicher, DMARC-Berichte auswerten@3000 (Grafana, alle Schnittstellen),Elasticsearch, parsedmarc nur im Docker-Netz"} {
		if !strings.Contains(all, want) {
			t.Errorf("fehlt %q in\n%s", want, all)
		}
	}
	risks := ""
	for _, r := range b.Risks {
		risks += r.ID + " "
	}
	for _, id := range []string{"eol", "ram", "loop:dmarc-visualizer-grafana-1", "stale:5e8816ee5207", "ntp", "cred:/etc/apt/apt.conf.d/90curtin-aptproxy", "dns"} {
		if !b.HasRisk(id) {
			t.Errorf("Risiko %s fehlt (%s)", id, risks)
		}
	}
	if b.Risks[0].ID != "eol" || b.Risks[0].Level != LvHigh {
		t.Errorf("EOL zuerst und hoch: %+v", b.Risks[0])
	}
	if !strings.Contains(strings.Join(b.Manage, ", "), "NinjaOne, SSH rootadmin, Samba/winbind im AD (KLEBCHEMIE)") {
		t.Errorf("Verwaltung: %v", b.Manage)
	}
	deps := ""
	for _, d := range b.Deps {
		deps += d.Role + " " + d.Target + " (" + d.Detail + ")\n"
	}
	if !strings.Contains(deps, "AD/DC 172.31.1.17 (winbind)") || !strings.Contains(deps, "über DCs") || strings.Contains(deps, ":389") ||
		!strings.Contains(deps, "IMAPS 10.0.0.5:993") || !strings.Contains(deps, "Paket-Proxy proxy.example.local:3128") {
		t.Errorf("Abhängigkeiten:\n%s", deps)
	}
	if got := b.SupportText(at); got != "Standard-Support seit 05/2025 beendet, kein Ubuntu Pro" {
		t.Errorf("Support: %q", got)
	}
	keys := ""
	for _, o := range b.Open {
		keys += o.Key + " "
	}
	for _, k := range []string{"purpose", "share:dmarc", "cron:/home/rootadmin/dmarcreports.sh", "cred:/etc/apt/apt.conf.d/90curtin-aptproxy"} {
		if !strings.Contains(keys, k+" ") {
			t.Errorf("offener Punkt %s fehlt: %s", k, keys)
		}
	}
	// Bestätigungen schließen offene Punkte
	Finish(b, &AIResult{Purpose: "Wertet DMARC-Berichte aus.", Open: []string{"Quelle der Berichte?"}},
		map[string]string{"purpose": "Wertet DMARC-Berichte aus: parsedmarc → Elasticsearch → Grafana.", "share:dmarc": "Ablage"}, at)
	if b.PurpSrc != SrcFact || strings.Contains(keysOf(b), "purpose ") || strings.Contains(keysOf(b), "share:dmarc ") || !strings.Contains(keysOf(b), "q:") {
		t.Errorf("Fakten nicht angewandt: %s / %s", b.PurpSrc, keysOf(b))
	}
}

func keysOf(b *Brief) string {
	s := ""
	for _, o := range b.Open {
		s += o.Key + " "
	}
	return s
}

func TestDocumentFormats(t *testing.T) {
	b := dmarc(t)
	Finish(b, nil, map[string]string{"share:dmarc": "Ablage der Berichte"}, at)
	d := b.Document(at, Notes(b, map[string]string{"share:dmarc": "Ablage der Berichte"}))
	md := d.Markdown()
	for _, want := range []string{"# klebdmarc01", "Stand: 18.12.2026 (Inventur per Skript, nur lesend)", "| **IP** | 172.31.2.121 (kein DNS-Eintrag) |",
		"## Dienste und Ports", "## Abhängigkeiten", "## Risiken / Besonderheiten", "## Offene Punkte", "Cron: 00:00 /home/rootadmin/dmarcreports.sh (root)",
		"dmarc: Ablage der Berichte"} {
		if !strings.Contains(md, want) {
			t.Errorf("Markdown ohne %q:\n%s", want, md)
		}
	}
	h := HTML("klebdmarc01", d)
	if !strings.Contains(h, "background:#fff") || !strings.Contains(h, "<h2>Abhängigkeiten</h2>") || strings.Contains(h, "<script") {
		t.Error("HTML unvollständig")
	}
	pdf := PDF("klebdmarc01", d, d)
	if !bytes.HasPrefix(pdf, []byte("%PDF-1.4")) || !bytes.Contains(pdf, []byte("/Count ")) || !bytes.HasSuffix(pdf, []byte("%%EOF\n")) {
		t.Fatal("kein PDF")
	}
	if !bytes.Contains(pdf, []byte("Abh\xe4ngigkeiten")) {
		t.Error("Umlaute nicht in WinAnsi")
	}
	if exe, err := exec.LookPath("pdftotext"); err == nil {
		f := filepath.Join(t.TempDir(), "s.pdf")
		if err := os.WriteFile(f, pdf, 0o600); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(exe, f, "-").Output()
		if err != nil || !strings.Contains(string(out), "Risiken / Besonderheiten") {
			t.Errorf("pdftotext: %v %q", err, out)
		}
	}
}

func TestDiff(t *testing.T) {
	prev := dmarc(t)
	cur := dmarc(t)
	cur.Running = append(cur.Running, "nginx")
	cur.Containers[0].Image = "grafana/grafana:10.0.0"
	cur.Kernel = "5.4.0-210-generic"
	ch := strings.Join((&Brief{Delta: Diff(prev, cur)}).ChangeLines(), "\n")
	for _, want := range []string{"+ Dienst nginx", "grafana/grafana:9.1.0 → grafana/grafana:10.0.0", "Kernel: 5.4.0-200-generic → 5.4.0-210-generic"} {
		if !strings.Contains(ch, want) {
			t.Errorf("Diff ohne %q:\n%s", want, ch)
		}
	}
	if Diff(nil, cur) != nil {
		t.Error("erster Stand hat keine Änderungen")
	}
}

func TestSupport(t *testing.T) {
	if s := SupportFor("rocky", "9.4"); !s.Known || s.End.Year() != 2032 {
		t.Errorf("Rocky 9: %+v", s)
	}
	if s := SupportFor("debian", "12"); !s.Known || s.ExtEnd.Year() != 2028 {
		t.Errorf("Debian 12: %+v", s)
	}
	if s := SupportFor("alpine", "3.21.2"); !s.Known {
		t.Error("Alpine 3.21")
	}
	if s := SupportFor("windows", winVersion("Windows Server 2012 R2 Standard")); !s.Known || s.End.Year() != 2023 {
		t.Errorf("2012 R2: %+v", s)
	}
	if SupportFor("arch", "rolling").Known {
		t.Error("Arch hat kein Ende")
	}
}

func TestSwitch(t *testing.T) {
	cfg := `hostname "sw-core-01"
sntp server priority 1 10.0.0.10
ip default-gateway 10.0.0.1
logging 10.0.0.20
snmp-server community "public" unrestricted
trunk 49-50 trk1 lacp
interface 48
   name "Uplink Firewall"
   exit
interface 12
   name "Drucker"
   exit
vlan 1
   ip address 10.0.0.2 255.255.255.0
`
	b := FromSwitch(SwitchInput{Model: "Aruba 2930F", Firmware: "WC.16.10", VLANs: []string{"1 DEFAULT_VLAN", "10 Server"}, PortsUp: 20, PortsDown: 28, Config: cfg,
		BackupAt: at.Add(-200 * 24 * time.Hour)}, at)
	Finish(b, nil, nil, at)
	if b.Hostname != "sw-core-01" || b.IP != "10.0.0.2" || b.Gateway != "10.0.0.1" || b.NTPServer != "10.0.0.10" {
		t.Errorf("Konfiguration: %+v", b)
	}
	if len(b.Uplinks) != 2 || !strings.Contains(strings.Join(b.Uplinks, ";"), "48: Uplink Firewall") {
		t.Errorf("Uplinks: %v", b.Uplinks)
	}
	if !b.HasRisk("backup") || !b.HasRisk("cred:running-config") {
		t.Errorf("Risiken: %+v", b.Risks)
	}
	md := b.Document(at, nil).Markdown()
	if !strings.Contains(md, "20 von 48 aktiv") || !strings.Contains(md, "Syslog 10.0.0.20") {
		t.Errorf("Switch-Steckbrief:\n%s", md)
	}
}

func TestWindowsScriptShortEnough(t *testing.T) {
	// -EncodedCommand: UTF-16 + Base64, die Kommandozeile hat 8191 Zeichen.
	for _, s := range []string{WindowsScript, WindowsDeepScript} {
		if n := len(s) * 2 * 4 / 3; n > 7600 {
			t.Errorf("Windows-Skript zu lang: %d Zeichen kodiert", n)
		}
	}
}

func TestParseWindows(t *testing.T) {
	out := "os=Microsoft Windows Server 2019 Standard\r\nosver=10.0.17763\r\nhostname=APP01.firma.local\r\nboot=1700000000\r\ncpus=4\r\n" +
		"mem=8388608 2000000 0 0\r\ndmi_sys_vendor=VMware, Inc.\r\ndmi_product_name=VMware7,1\r\nwdom=firma.local|True\r\nwb_dc=dc01.firma.local\r\n" +
		"fs=NTFS 104857600 52428800 52428800 /dev/C: C:\r\nip=Ethernet0|10.1.1.5\r\ndns=10.1.1.1\r\nrole=Webserver (IIS)\r\nrun=W3SVC|World Wide Web Publishing\r\n" +
		"run=Spooler|Druck\r\nrun=MyAppSvc|Meine App\r\nport=tcp 0.0.0.0:443 System\r\nport=tcp 0.0.0.0:1433 sqlservr\r\ntask=\\Firma\\Backup|C:\\backup.cmd|SYSTEM\r\n" +
		"share=Daten|D:\\Daten\r\nntp=yes\r\nntpsrc=dc01.firma.local\r\nadmin=FIRMA\\Domänen-Admins|Administrators\r\n" +
		"priv=root\r\nsite=Shop|http *:80:shop.firma.local, https *:443:shop.firma.local|ShopPool|FIRMA\\svc-shop\r\nwcdep=sql01.firma.local|Shop\r\n" +
		"svcacct=MyAppSvc|FIRMA\\svc-app\r\nver=mssql|16.0.4135.4|\r\ndb=mssql|ShopDB|5368709120\r\ntaskdep=fs01\r\nbk=veeam\r\n" +
		"gpu=NVIDIA RTX A2000\r\ndmi_bios_version=VMW71.00V\r\ndmi_serial=VMware-42 1a\r\nnic=Ethernet0|10000|up\r\npdisk=VMware Virtual disk|Warning\r\n"
	b := ParseWindows(out, at)
	b.Alias = "app01"
	Finish(b, nil, nil, at)
	if b.OSVer != "2019" || b.Virt != "vmware" || b.AD.Domain != "firma.local" || b.IP != "10.1.1.5" {
		t.Errorf("Windows: %+v", b)
	}
	md := b.Document(at, nil).Markdown()
	for _, want := range []string{"VMware-VM, 4 vCPU, 8,0 GB RAM", "Support bis 01/2029", "Aufgabenplanung: \\Firma\\Backup: C:\\backup.cmd (SYSTEM)", "MyAppSvc", "Datenbank-Port 1433",
		"Shop: http *:80:shop.firma.local, https *:443:shop.firma.local (Pool ShopPool, FIRMA\\svc-shop)", "MyAppSvc (FIRMA\\svc-app)",
		"Datenbank sql01.firma.local (aus web.config Shop)", "SMB fs01", "mssql/ShopDB 5,0 GB", "SQL Server | 16.0.4135.4", "veeam (installiert)",
		"NVIDIA RTX A2000", "Ethernet0 10000 Mbit/s", "Platte VMware Virtual disk meldet Warning"} {
		if !strings.Contains(md, want) {
			t.Errorf("fehlt %q:\n%s", want, md)
		}
	}
}

func TestOverview(t *testing.T) {
	a := dmarc(t)
	Finish(a, nil, nil, at)
	b := dmarc(t)
	b.Alias, b.IP = "klebweb01", "172.31.2.122"
	Finish(b, nil, nil, at)
	md := Overview("Kleiberit", []*Brief{a, b}, map[string]string{"x": "braucht ein Passwort"}, at).Markdown()
	if !strings.Contains(md, "172.31.1.17 (AD/DC, DNS) – von 2 Maschinen genutzt") || !strings.Contains(md, "x: braucht ein Passwort") {
		t.Errorf("Übersicht:\n%s", md)
	}
}

// Das Skript läuft auf diesem Rechner (sh, ohne root) und liefert Grunddaten.
func TestLinuxScriptRunsLocally(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Skript ist für Linux")
	}
	out, err := exec.Command("sh", "-c", LinuxScript()).CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	b := ParseLinux(string(out), time.Now())
	if b.CPUs == 0 || b.MemKB == 0 || b.Hostname == "" {
		t.Errorf("Grunddaten fehlen: cpus=%d mem=%d host=%q", b.CPUs, b.MemKB, b.Hostname)
	}
	if strings.Contains(string(out), "syntax error") {
		t.Errorf("Skriptfehler:\n%s", out)
	}
}

func TestPurposesTranslated(t *testing.T) {
	for n, p := range known {
		if p.Purpose != "" && !i18n.Has(p.Purpose) {
			t.Errorf("%s: keine englische Fassung für %q", n, p.Purpose)
		}
	}
}
