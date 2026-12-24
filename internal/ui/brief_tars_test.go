package ui

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/brief"
	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/hostinfo"
)

// tarsOut: KI-Rechner (Dell Pro Max GB10) ohne root, Tailscale, Portainer.
const tarsOut = `os=Ubuntu 24.04.5 LTS
kernel=6.11.0-1016-nvidia
port=tcp|0.0.0.0:22|
port=tcp|[::]:22|
port=tcp|100.91.26.21:34419|
port=tcp|[fd7a:115c:a1e0::6701:1aec]%tailscale0:59309|
port=tcp|127.0.0.1:631|
port=tcp|0.0.0.0:4000|users:(("python3",pid=900,fd=3))
port=tcp|0.0.0.0:4100|users:(("uvicorn",pid=901,fd=3))
port=tcp|0.0.0.0:10200|users:(("python",pid=902,fd=3))
port=tcp|0.0.0.0:10300|users:(("python",pid=902,fd=4))
osid=ubuntu
osver=24.04
whoami=db
hostname=tars
ip=enP7s7|192.168.178.171
srcip=192.168.178.171
gw=192.168.178.1
rdns=tars.localdomain
virt=none
dmi_sys_vendor=Dell  Inc.
dmi_product_name=Dell Pro Max with GB10 FCM1253
cpus=20
mem=127900000 23000000 16000000 14100000
fs=ext4 3843000000 422000000 3226000000 /dev/nvme0n1p2 /
fs=vfat 1098000 22000 1076000 /dev/nvme0n1p1 /boot/efi
fs=exfat 60800000 9700000 51100000 /dev/sda1 /media/db/Ventoy
run=ssh.service
run=cups.service
run=tailscaled.service
run=docker.service
dns=192.168.178.1
dns=100.100.100.100
dns=fd7a:115c:a1e0::53
ntp=yes
ntpsrv=ntp.ubuntu.com
top=84000000 gb10_inference
est=192.168.178.171:51000|185.40.234.77:443
est=192.168.178.171:51001|192.200.0.102:443
est=192.168.178.171:51002|199.165.136.101:443
ct=portainer_edge_agent|portainer/agent:2.21.0|running|Up 2 hours||||
`

func tarsApp(t *testing.T) (*App, domain.Connection) {
	a := vulnTestApp(t)
	c, err := a.st.UpsertConnection(domain.Connection{Alias: "tars", Host: "192.168.178.171", Username: "db", Auth: domain.AuthPassword, Group: "Privat", Tags: []string{"scan"},
		Profile: &domain.SystemProfile{Family: "linux", OS: "Ubuntu 24.04.5 LTS", PkgMgr: "apt-get", Init: "systemd", Shell: "bash"}})
	if err != nil {
		t.Fatal(err)
	}
	s, _ := typedSession(c, "db@tars:~$ ", "")
	s.host.srv = &hostinfo.Server{CPUPct: 0, MemTotal: 100, MemFree: 18, Disks: []hostinfo.Disk{
		{Mount: "/", Total: 100, Used: 11}, {Mount: "/boot/efi", Total: 100, Used: 2}, {Mount: "/media/db/Ventoy", Total: 100, Used: 16}}}
	a.sessions = []*session{s}
	now := time.Now()
	b := brief.ParseLinux(tarsOut, now)
	b.Boot = now.Add(-3*time.Hour - 12*time.Minute)
	ai := &brief.AIResult{At: now, Purpose: "Betreibt eine lokale KI-Infrastruktur (Multimodal-Modelle) auf NVIDIA-Hardware, verwaltet via Portainer und überwacht Systemressourcen."}
	a.saveBrief(c.ID, b, ai)
	return a, c
}

// TestBriefManagerTars: rechte Spalte aufgeräumt, keine Dopplungen, keine rohen Adressen.
func TestBriefManagerTars(t *testing.T) {
	a, c := tarsApp(t)
	raw := a.mgrConnDetails(c, 92, time.Now().Add(-time.Hour))
	if f := os.Getenv("SSHTERMY_BRIEF_SNAP"); f != "" {
		_ = os.WriteFile(f, []byte(raw), 0o644)
	}
	det := ansi.Strip(raw)
	t.Log("\n" + det)
	for _, bad := range []string{"fd7a:115c:a1e0::6701:1aec]", "100.91.26.21:34419", "Dell  Inc.", " ?  "} {
		if strings.Contains(det, bad) {
			t.Errorf("enthält %q", bad)
		}
	}
	if n := strings.Count(det, "Ubuntu 24.04.5"); n != 1 {
		t.Errorf("OS %d-mal", n)
	}
	if strings.Count(det, "Ventoy") != 1 {
		t.Errorf("Platte doppelt")
	}
}

// TestBriefManagerDeep: tiefere Inventur in der Spalte (GPU, Sicherung,
// Genutzt von) und Namen statt Adressen.
func TestBriefManagerDeep(t *testing.T) {
	a, c := tarsApp(t)
	if _, err := a.st.UpsertConnection(domain.Connection{Alias: "nas", Host: "192.168.178.20", Username: "admin"}); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	out := tarsOut + `priv=sudo
gpu=NVIDIA GB10, 122000, 40000, 35, 580.95
nic=enP7s7|10000|up
bk=restic
bkt=restic-backup.timer|Mon 2026-12-21 02:00:01 CET
est=192.168.178.171:4000|192.168.178.50:51234
est=192.168.178.171:22|192.168.178.20:40222
fstab=nfs4|192.168.178.20:/volume1/models|/mnt/models
`
	b := brief.ParseLinux(out, now)
	a.saveBrief(c.ID, b, nil)
	raw := a.mgrConnDetails(c, 92, now)
	if f := os.Getenv("SSHTERMY_BRIEF_SNAP"); f != "" {
		_ = os.WriteFile(f, []byte(raw), 0o644)
	}
	det := ansi.Strip(raw)
	t.Log("\n" + det)
	for _, want := range []string{"GB10", "restic", "GENUTZT VON", "nas (192.168.178.20"} {
		if !strings.Contains(det, want) {
			t.Errorf("fehlt %q", want)
		}
	}
}
