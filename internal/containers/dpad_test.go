package containers

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestParseCompose(t *testing.T) {
	out := `docker|a1|shop-web-1|nginx:1.27|running|shop|web|/srv/shop/compose.yml|/srv/shop|0.0.0.0:8080->80/tcp|Up 3 hours (healthy)
docker|b2|shop-db-1|postgres:16|running|shop|db|/srv/shop/compose.yml|/srv/shop||Up 3 hours (unhealthy)
docker|c3|solo|redis:7|exited|<no value>|<no value>|<no value>|<no value>||Exited (0) 2 days ago
@done
`
	r := Parse(out)
	if len(r.List) != 3 {
		t.Fatalf("%+v", r)
	}
	web := r.List[0]
	if web.Project != "shop" || web.Service != "web" || web.Health() != "healthy" || !web.Published() || web.Status != "Up 3 hours (healthy)" {
		t.Errorf("%+v", web)
	}
	if r.List[2].Project != "" || r.List[2].Health() != "" {
		t.Errorf("%+v", r.List[2])
	}
	ps := Projects(r.List)
	if len(ps) != 1 || len(ps[0].Members) != 2 {
		t.Fatalf("%+v", ps)
	}
	run, tot, bad := ps[0].Counts(r.List)
	if run != 2 || tot != 2 || bad != 1 {
		t.Error(run, tot, bad)
	}
	if got := ps[0].UpdateCmd(); got != "docker compose -p shop -f /srv/shop/compose.yml pull && docker compose -p shop -f /srv/shop/compose.yml up -d" {
		t.Error(got)
	}
	if ps[0].StartStopCmd(r.List) != "docker compose -p shop stop" {
		t.Error(ps[0].StartStopCmd(r.List))
	}
	if c := ps[0].ConfigCheck("/srv/shop/compose.yml"); !strings.Contains(c, "--project-directory /srv/shop -f - config -q") {
		t.Error(c)
	}
}

func TestImageChanges(t *testing.T) {
	old := "services:\n  web:\n    image: nginx:1.25\n    ports:\n      - 80:80\n  db:\n    image: postgres:15 # alt\nvolumes:\n  x:\n"
	cur := "services:\n  web:\n    image: \"nginx:1.27\"\n  db:\n    image: postgres:15\n  cache:\n    image: redis:7\n"
	ch := ImageChanges(old, cur)
	if len(ch) != 2 || ch[0].Service != "cache" || ch[0].To != "redis:7" || ch[1].Service != "web" || ch[1].From != "nginx:1.25" || ch[1].To != "nginx:1.27" {
		t.Errorf("%+v", ch)
	}
}

func TestStats(t *testing.T) {
	s, ok := ParseStatLine("S|a1b2c3d4e5f6|12.50%|256MiB / 1GiB|25.00%|1.5MB / 300kB|10MB / 0B|17")
	if !ok || s.CPU != 12.5 || s.Mem != 256<<20 || s.MemLimit != 1<<30 || s.NetRX != 1.5e6 || s.NetTX != 3e5 || s.BlockR != 1e7 || s.PIDs != 17 {
		t.Fatalf("%+v", s)
	}
	if _, ok := ParseStatLine("S|Cannot connect to the Docker daemon"); ok {
		t.Error("Fehlermeldung ist keine Messung")
	}
	var l Live
	t0 := time.Now()
	l.Add(s, t0, 1)
	s2 := s
	s2.NetRX += 2e6
	l.Add(s2, t0.Add(2*time.Second), 2)
	if l.NetRate[0] != 1e6 || len(l.CPUHist) != 2 {
		t.Errorf("%+v", l)
	}
	if !MatchID("a1b2c3d4e5f6", "a1b2c3d4e5f6789") || MatchID("", "x") {
		t.Error("MatchID")
	}
}

func TestLogs(t *testing.T) {
	l, ok := ParseLogLine("web|2|2026-12-01T10:00:00.123456789Z level=error msg=\"boom\"")
	if !ok || l.Name != "web" || !l.Stderr || l.Level != LvlError || l.Text != "level=error msg=\"boom\"" || l.Time.IsZero() {
		t.Fatalf("%+v", l)
	}
	cases := map[string]Level{
		`{"level":"warn","msg":"x"}`:                          LvlWarn,
		`10.0.0.1 - - [x] "GET / HTTP/1.1" 502 12 "-" "curl"`: LvlError,
		`2026/12/01 [warn] 12#12: upstream slow`:              LvlWarn,
		`INFO started`:                                        LvlInfo,
		`nothing special`:                                     LvlNone,
	}
	for in, want := range cases {
		if got := LevelOf(in); got != want {
			t.Errorf("%q: %v, will %v", in, got, want)
		}
	}
	sc := FollowScript([]Container{{Runtime: "docker", Name: "web"}, {Runtime: "k8s", Namespace: "a", Name: "p"}}, 50, "")
	if !strings.Contains(sc, "f web docker logs -f --timestamps --tail 50 web &") || !strings.Contains(sc, "kubectl logs -f --timestamps --tail 50 -n a p") {
		t.Error(sc)
	}
}

// Die Präfixe für stdout/stderr müssen in einer schlichten sh stimmen.
func TestFollowScriptSh(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("kein sh")
	}
	script := strings.Replace(FollowScript([]Container{{Runtime: "docker", Name: "web"}}, 5, ""), "f web docker logs -f --timestamps --tail 5 web &",
		"f web sh -c 'echo out; echo err >&2' &", 1)
	out, err := exec.Command(sh, "-c", script).CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	got := string(out)
	if !strings.Contains(got, "web|1|out") || !strings.Contains(got, "web|2|err") {
		t.Fatalf("%q", got)
	}
}

func TestInspect(t *testing.T) {
	js := `[{"Id":"abcdef1234567890","Name":"/shop-web-1","State":{"Status":"running","Running":true,"StartedAt":"2026-12-01T08:00:00Z",
"Health":{"Status":"unhealthy","FailingStreak":3,"Log":[{"ExitCode":1,"Output":"curl: (7) refused"}]}},"RestartCount":2,
"Config":{"Image":"nginx:1.27","Env":["DB_PASSWORD=geheim","PATH=/usr/bin","DATABASE_URL=postgres://u:pw@db/x"],"Labels":{"com.docker.compose.project":"shop","com.docker.compose.service":"web"},
"Healthcheck":{"Test":["CMD","curl","-f","http://localhost"]}},"HostConfig":{"RestartPolicy":{"Name":"unless-stopped"}},
"NetworkSettings":{"Ports":{"80/tcp":[{"HostIp":"0.0.0.0","HostPort":"8080"}]},"Networks":{"shop_default":{"IPAddress":"172.18.0.3","Aliases":["web"],"DNSNames":["shop-web-1","web"]}}},
"Mounts":[{"Type":"volume","Name":"data","Destination":"/data","RW":true}]}]`
	d, err := ParseInspect(js, time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	var env Section
	titles := []string{}
	for _, s := range d.Sections {
		titles = append(titles, s.Title)
		if s.Title == "Umgebung" {
			env = s
		}
	}
	if strings.Join(titles, ",") != "Zustand,Health,Compose,Netze,Ports,Mounts,Umgebung,Labels" {
		t.Error(titles)
	}
	if len(env.Rows) != 3 || !env.Secret[0] || !env.Secret[1] || env.Secret[2] {
		t.Errorf("%+v", env) // sortiert: DATABASE_URL, DB_PASSWORD, PATH
	}
	if len(d.Networks) != 1 || strings.Join(d.Networks[0].Aliases, ",") != "web,shop-web-1" {
		t.Errorf("%+v", d.Networks)
	}
	if _, err := ParseInspect("Error: No such object: x", time.Now()); err == nil || !strings.Contains(err.Error(), "No such object") {
		t.Error(err)
	}
}

func TestPrune(t *testing.T) {
	out := `@containers
c1|old-job|busybox|Exited (0) 3 days ago
@images
i1|nginx:1.27|180MB|2 weeks ago
i2|<none>:<none>|90MB|3 weeks ago
i3|busybox:latest|4MB|1 month ago
i4|redis:6|100MB|1 year ago
@dangling
i2
@used
sha256:i1aaaa|shop_default bridge 
sha256:i3bbbb|bridge 
@volumes
0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
pgdata
@networks
n1|bridge|bridge
n2|shop_default|bridge
n3|old_net|bridge
@df
Images|400MB|190MB (47%)
Build Cache|1.2GB|1.2GB
@done
`
	p := ParsePrune(out, "docker", false)
	if !p.Done || len(p.Containers) != 1 || len(p.Dangling) != 1 || len(p.Unused) != 2 || len(p.Networks) != 1 || p.Networks[0].Name != "old_net" {
		t.Fatalf("%+v", p)
	}
	if len(p.Volumes) != 2 || p.Volumes[0].Named || !p.Volumes[1].Named {
		t.Errorf("%+v", p.Volumes)
	}
	if got := p.Command(PruneAll); got != "docker rm c1; docker rmi i2 i4; docker network rm old_net; docker builder prune -f" {
		t.Error(got)
	}
	if got := p.Command(PruneVolumes); got != "docker volume rm 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef pgdata" {
		t.Error(got)
	}
}

func TestEvents(t *testing.T) {
	ev, ok := ParseEvent(`{"status":"die","id":"x","from":"web:1","Type":"container","Action":"die","Actor":{"ID":"x","Attributes":{"name":"web","exitCode":"1","com.docker.compose.project":"shop"}},"time":1764583200,"timeNano":1764583200000000000}`)
	if !ok || ev.Name != "web" || ev.Action != "die" || ev.Exit != 1 || ev.Project != "shop" {
		t.Fatalf("%+v", ev)
	}
	if _, ok := ParseEvent(`{"Action":"exec_start: sh -c curl","Actor":{"Attributes":{"name":"web"}}}`); ok {
		t.Error("exec_* gehört nicht in die Zeitleiste")
	}
	h, ok := ParseEvent(`{"Action":"health_status: unhealthy","Actor":{"Attributes":{"name":"web"}}}`)
	if !ok || h.Action != "health" || h.Health != "unhealthy" {
		t.Errorf("%+v", h)
	}
	pm, ok := ParseEvent(`{"ID":"x","Image":"nginx","Name":"web","Status":"died","Time":"2026-12-01T10:00:00Z","Type":"container","ContainerExitCode":2}`)
	if !ok || pm.Action != "die" || pm.Exit != 2 {
		t.Errorf("%+v", pm)
	}
	var d Detector
	t0 := time.Now()
	die := func(s int) Alert {
		return d.Feed(Event{Name: "web", Action: "die", Time: t0.Add(time.Duration(s) * time.Second), Exit: 1})
	}
	if die(0).Kind != AlertNone || die(30).Kind != AlertNone {
		t.Error("zu früh")
	}
	if a := die(60); a.Kind != AlertCrashLoop || a.Count != 3 {
		t.Errorf("%+v", a)
	}
	if die(90).Kind != AlertNone {
		t.Error("nur einmal je 30 min")
	}
	// gewollt gestoppt zählt nicht
	var d2 Detector
	for i := 0; i < 4; i++ {
		at := t0.Add(time.Duration(i) * time.Minute)
		d2.Feed(Event{Name: "db", Action: "kill", Time: at})
		if a := d2.Feed(Event{Name: "db", Action: "die", Time: at.Add(time.Second)}); a.Kind != AlertNone {
			t.Error("stop ist kein Absturz")
		}
	}
	if d.Feed(Event{Name: "web", Action: "health", Health: "unhealthy", Time: t0}).Kind != AlertUnhealthy {
		t.Error("unhealthy")
	}
	if d.Feed(Event{Name: "web", Action: "health", Health: "unhealthy", Time: t0.Add(time.Minute)}).Kind != AlertNone {
		t.Error("nur beim Wechsel")
	}
	if d.Feed(Event{Name: "web", Action: "oom", Time: t0}).Kind != AlertOOM {
		t.Error("oom")
	}
}

func TestProxyMap(t *testing.T) {
	js := `[
{"Name":"/traefik","Config":{"Image":"traefik:v3","Labels":{}},"NetworkSettings":{"Ports":{"443/tcp":[{"HostPort":"443"}]},"Networks":{"edge":{"IPAddress":"172.20.0.2"}}}},
{"Name":"/shop-web-1","Config":{"Image":"shop/web","Labels":{"com.docker.compose.service":"web","traefik.http.routers.shop.rule":"Host(` + "`shop.example.com`" + `) || Host(` + "`www.example.com`" + `)","traefik.http.services.shop.loadbalancer.server.port":"80"}},
 "NetworkSettings":{"Ports":{"80/tcp":[{"HostPort":"8080"}]},"Networks":{"edge":{"IPAddress":"172.20.0.3"},"shop_default":{"IPAddress":"172.18.0.3","Aliases":["web"]}}}},
{"Name":"/caddy","Config":{"Image":"caddy:2","Labels":{}},"NetworkSettings":{"Networks":{"edge":{"IPAddress":"172.20.0.4"}}}},
{"Name":"/grafana","Config":{"Image":"grafana/grafana","Labels":{"com.docker.compose.service":"grafana"}},"NetworkSettings":{"Ports":{"3000/tcp":null},"Networks":{"edge":{"IPAddress":"172.20.0.5"}}}},
{"Name":"/blog","Config":{"Image":"ghost","Env":["VIRTUAL_HOST=blog.example.com","VIRTUAL_PORT=2368"],"Labels":{}},"NetworkSettings":{"Networks":{"edge":{}}}}
]`
	nodes, err := ParseMapNodes(js)
	if err != nil || len(nodes) != 5 {
		t.Fatal(err, nodes)
	}
	if !strings.Contains(ConfigScript("docker", false, nodes), "docker exec caddy sh -c") {
		t.Error(ConfigScript("docker", false, nodes))
	}
	caddy := "# Kommentar\n{\n  email a@b.c\n}\ngrafana.example.com {\n  reverse_proxy grafana:3000\n}\n(snip) {\n  header -Server\n}\nold.example.com, legacy.example.com {\n  handle /api/* {\n    reverse_proxy http://172.20.0.9:9000\n  }\n}\n"
	m := BuildMap(nodes, map[string]string{"caddy": caddy})
	var got []string
	for _, r := range m.Routes {
		got = append(got, r.Domain+">"+r.Proxy+">"+r.Target+":"+r.Port+"|"+r.Exposed)
	}
	want := "blog.example.com>>blog:2368|,grafana.example.com>caddy>grafana:3000|,legacy.example.com>caddy>:9000|,old.example.com>caddy>:9000|,shop.example.com>traefik>shop-web-1:80|8080,www.example.com>traefik>shop-web-1:80|8080"
	if strings.Join(got, ",") != want {
		t.Errorf("\n%s\n%s", strings.Join(got, ","), want)
	}
	if p := m.Peers("grafana"); len(p["edge"]) != 4 {
		t.Errorf("%v", p)
	}
}

func TestParseNginx(t *testing.T) {
	conf := `upstream app_up {
    server shop-web-1:80;
}
server {
    listen 443 ssl;
    server_name shop.example.com www.example.com;
    location / { proxy_pass http://app_up; }
    location /api/ {
        proxy_pass http://api:9000/;
    }
}
server {
  server_name _;
  return 444;
}
# Nginx Proxy Manager
server {
  set $forward_scheme http;
  set $server         "grafana";
  set $port           3000;
  server_name grafana.example.com;
  location / {
    proxy_pass       $forward_scheme://$server:$port$request_uri;
  }
}
`
	var got []string
	for _, r := range ParseNginx(conf) {
		got = append(got, r.Domain+">"+r.Upstream)
	}
	want := "shop.example.com>shop-web-1:80,www.example.com>shop-web-1:80,shop.example.com>api:9000,www.example.com>api:9000,grafana.example.com>grafana:3000"
	if strings.Join(got, ",") != want {
		t.Errorf("\n%s\n%s", strings.Join(got, ","), want)
	}
}
