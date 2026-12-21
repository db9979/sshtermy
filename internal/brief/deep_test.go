package brief

import (
	"strings"
	"testing"
	"time"
)

const deepOut = `os=Ubuntu 22.04.5 LTS
osid=ubuntu
osver=22.04
port=tcp|0.0.0.0:22|users:(("sshd",pid=1,fd=3))
port=tcp|0.0.0.0:443|users:(("nginx",pid=2,fd=3))
port=tcp|0.0.0.0:5432|users:(("postgres",pid=3,fd=3))
run=nginx.service
run=postgresql@14-main.service
proc=nginx
proc=postgres
proc=node
whoami=root
priv=sudo
sudouser=deploy
virt=none
cfg=nginx|proxy_pass http://10.0.0.20:8080/api;
cfg=nginx|proxy_pass http://127.0.0.1:3000;
cfg=haproxy|server web1 10.0.0.21:80 check
fstab=nfs4|nas01.firma.local:/backup|/mnt/backup
hostsent=10.0.0.30|app01
est=10.0.0.5:443|10.0.0.99:51234
est=10.0.0.5:443|10.0.0.99:51235
est=10.0.0.5:5432|10.0.0.40:40000
est=10.0.0.5:40001|10.0.0.50:443
ver=nginx|1.18.0|dpkg
ver=nodejs|16.20.2|
ver=postgresql|14.15|dpkg
ver=python|3.10.12|dpkg
data=/var/lib/postgresql|52428800
data=/srv/app|1048576
db=postgresql|shop|1073741824
vol=/var/lib/docker/volumes/shop_data/_data|2097152
bk=restic
bkt=restic-backup.timer|Mon 2026-12-01 02:00:01 CET
bkc=pg_dump
ct=shop-web-1|node:16-alpine|running|Up 3 days||shop|/srv/shop|web
ct=shop-db-1|postgres:12|running|Up 3 days||shop|/srv/shop|db
ci=/shop-web-1|0|2026-12-18T10:00:00Z|2024-01-01T10:00:00Z|sha256:aaaaaaaaaaaa1111
cx=/shop-web-1|no|unhealthy|shop_default |volume:/var/lib/docker/volumes/shop_data/_data>/data;bind:/srv/shop/conf>/conf;
cenv=/shop-web-1|PATH NODE_VERSION DATABASE_URL SMTP_PASSWORD
img=sha256:aaaaaaaaaaaa1111ffff|2023-03-01T10:00:00Z
gpu=NVIDIA GB10, 122880, 40960, 35, 580.95
dmi_bios_version=1.2.3
dmi_bios_date=05/01/2026
dmi_serial=ABC1234
md=md0|active|[U_]
smart=/dev/sda|PASSED
nic=eno1|100|up
nic=eno2|-1|down
file=/srv/shop/.env
fx=/srv/shop/.env|DATABASE_URL=postgres://shop:Geheim123@db01.firma.local:5432/shop
fx=/srv/shop/.env|SMTP_HOST=mail.firma.local
fx=/srv/shop/.env|SMTP_PASSWORD=Geheim456
fx=/srv/shop/.env|REDIS_URL=redis://localhost:6379
file=/srv/shop/docker-compose.yml
fx=/srv/shop/docker-compose.yml|services:
fx=/srv/shop/docker-compose.yml|  web:
fx=/srv/shop/docker-compose.yml|    image: node:16-alpine
fx=/srv/shop/docker-compose.yml|    depends_on:
fx=/srv/shop/docker-compose.yml|      - db
fx=/srv/shop/docker-compose.yml|  db:
fx=/srv/shop/docker-compose.yml|    image: postgres:12
file=/usr/local/bin/sync.sh
fx=/usr/local/bin/sync.sh|rsync -a /srv/shop/ backup@nas01.firma.local:/backup/shop
fx=/usr/local/bin/sync.sh|pg_dump -h db02.firma.local shop > /tmp/x
`

func TestDeepLinux(t *testing.T) {
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	b := ParseLinux(deepOut, now)
	b.Names = map[string]string{"10.0.0.99": "lb01", "db01.firma.local": "db01"}
	Finish(b, nil, nil, now)
	if b.User != "deploy" || b.Priv != "sudo" {
		t.Errorf("user=%q priv=%q", b.User, b.Priv)
	}
	md := b.Document(now, nil).Markdown()
	t.Log(md)
	for _, bad := range []string{"Geheim", "shop:"} {
		if strings.Contains(md, bad) {
			t.Fatalf("Zugangsdaten im Steckbrief: %q", bad)
		}
	}
	for _, want := range []string{
		"Weiterleitung 10.0.0.20:8080", "Weiterleitung 10.0.0.21:80", "NFS nas01.firma.local:/backup",
		"PostgreSQL db01 (db01.firma.local:5432)", "SMTP mail.firma.local", "rsync nas01.firma.local", "pg_dump db02.firma.local",
		"lb01 (10.0.0.99) → HTTPS 443", "10.0.0.40 → PostgreSQL 5432",
		"web → db", "Node.js | 16.20.2", "Größte Ordner: /var/lib/postgresql 50 GB", "postgresql/shop 1,0 GB", "shop_data 2,0 GB",
		"restic-backup (Timer, zuletzt 01.12.2026)", "NVIDIA GB10, 120 GB, Treiber 580.95", "eno1 100 Mbit/s", "eno2 (down)",
		"| **BIOS** | 1.2.3 (05/01/2026)", "ABC1234", "DATABASE_URL SMTP_PASSWORD", "app01 → 10.0.0.30",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("fehlt: %q", want)
		}
	}
	for _, id := range []string{"ver:nodejs:16", "ver:postgresql:12", "backup:restic-backup", "unhealthy:shop-web-1", "norestart", "oldimg", "storage:RAID md0 beeinträchtigt [U_]", "nic:eno1"} {
		if !b.HasRisk(id) {
			t.Errorf("Risiko fehlt: %s", id)
		}
	}
	if b.HasRisk("ver:nginx:1.18") { // Paket von Ubuntu 22.04 (noch gepflegt)
		t.Error("nginx aus der Distribution als Risiko")
	}
	// Verlauf: Verbindungen früherer Läufe bleiben 30 Tage
	prev := ParseLinux(deepOut, now.Add(-10*24*time.Hour))
	prev.Inbound = append(prev.Inbound, Peer{Addr: "10.0.0.77", Port: 22, Count: 1, Seen: now.Add(-10 * 24 * time.Hour)})
	prev.Inbound = append(prev.Inbound, Peer{Addr: "10.0.0.78", Port: 22, Count: 1, Seen: now.Add(-40 * 24 * time.Hour)})
	cur := ParseLinux(deepOut, now)
	MergeHistory(prev, cur, now)
	us := cur.Users()
	var addrs []string
	for _, u := range us {
		addrs = append(addrs, u.Target+" "+u.Detail)
	}
	j := strings.Join(addrs, ";")
	if !strings.Contains(j, "10.0.0.77 zuletzt") || strings.Contains(j, "10.0.0.78") {
		t.Errorf("Verlauf: %s", j)
	}
}

func TestOverviewMap(t *testing.T) {
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	web := &Brief{At: now, Alias: "web01", Kind: KindLinux, IP: "10.0.0.4", CfgDeps: []CfgDep{{Role: "PostgreSQL", Target: "10.0.0.5:5432", Source: ".env"}}}
	db := &Brief{At: now, Alias: "db01", Kind: KindLinux, IP: "10.0.0.5", Inbound: []Peer{{Addr: "10.0.0.4", Port: 5432, Count: 3}, {Addr: "10.0.0.9", Port: 22, Count: 1}},
		Listen: []string{"tcp *:5432 postgres"}}
	lb := &Brief{At: now, Alias: "lb01", Kind: KindLinux, IP: "10.0.0.9"}
	for _, b := range []*Brief{web, db, lb} {
		b.Names = map[string]string{"10.0.0.4": "web01", "10.0.0.5": "db01", "10.0.0.9": "lb01"}
		Finish(b, nil, nil, now)
	}
	md := Overview("Shop", []*Brief{web, db, lb}, nil, now).Markdown()
	for _, want := range []string{"web01 → db01 (PostgreSQL)", "lb01 → db01 (SSH)", "```mermaid", `-->|PostgreSQL|`} {
		if !strings.Contains(md, want) {
			t.Errorf("fehlt %q:\n%s", want, md)
		}
	}
	if strings.Count(md, "web01 → db01") != 1 {
		t.Errorf("Kante doppelt:\n%s", md)
	}
}
