package ui

import (
	"context"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/containers"
	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/sshx"
)

const dkFixture = `docker|a1|shop-web-1|nginx:1.27|running|shop|web|/srv/shop/compose.yml|/srv/shop|0.0.0.0:8080->80/tcp|Up 3 hours (healthy)
docker|b2|shop-db-1|postgres:16|running|shop|db|/srv/shop/compose.yml|/srv/shop||Up 3 hours (unhealthy)
docker|c3|solo|redis:7|exited||||||Exited (1) 2 minutes ago
k8s|kube|api-7f9c||Running|true 2
@done
`

// dkTestApp: Container-Zentrale mit erfundener Liste, ohne echten Server.
func dkTestApp(t *testing.T) (*App, *session, *syncBuf) {
	t.Helper()
	a := dangerApp(t)
	a.w, a.h = 160, 40
	s, out := typedSession(domain.Connection{Alias: "docker01"}, "$ ", "")
	a.sessions = []*session{s}
	oldRun, oldStream := dkRun, dkStream
	t.Cleanup(func() { dkRun, dkStream = oldRun, oldStream })
	dkStream = func(_ *sshx.Client, ctx context.Context, _ string, _ func(string)) error {
		<-ctx.Done()
		return ctx.Err()
	}
	a.dk = dockerState{sid: s.id, host: "docker01", back: scrTerminal, collapsed: map[string]bool{}, marked: map[string]bool{}, live: map[string]*containers.Live{}, find: newInput("", false)}
	a.scr = scrDocker
	a.dockerMsg(dkListMsg{seq: a.dk.seq, res: containers.Parse(dkFixture)})
	t.Cleanup(a.stopDocker)
	return a, s, out
}

func dkKey(a *App, key string) tea.Cmd {
	var k tea.KeyPressMsg
	switch key {
	case "enter":
		k = tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		k = tea.KeyPressMsg{Code: tea.KeyEscape}
	case "down":
		k = tea.KeyPressMsg{Code: tea.KeyDown}
	case "space":
		k = tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	default:
		r := []rune(key)[0]
		k = tea.KeyPressMsg{Code: r, Text: key}
	}
	return a.updateDocker(k)
}

// dkDrain: Antworten eines Befehls (auch Batch) zurück in die Ansicht.
func dkDrain(a *App, cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	msg := cmd()
	if b, ok := msg.(tea.BatchMsg); ok {
		for _, c := range b {
			if c != nil {
				if _, ok := c().(dkRefreshMsg); !ok {
					dkDrain(a, c)
				}
			}
		}
		return
	}
	if _, ok := msg.(dkRefreshMsg); ok {
		return
	}
	a.dockerMsg(msg)
}

func TestDockerListGroupsAndStats(t *testing.T) {
	a, _, _ := dkTestApp(t)
	rows := a.dkRows()
	if len(rows) != 5 || rows[0].proj != 0 || !rows[1].in || !rows[2].in || rows[3].ctr < 0 {
		t.Fatalf("%+v", rows)
	}
	// solo ist gestoppt und steht nach dem laufenden Pod
	if a.dk.res.List[rows[3].ctr].Name != "api-7f9c" || a.dk.res.List[rows[4].ctr].Name != "solo" {
		t.Errorf("Reihenfolge: %+v", rows)
	}
	a.dockerMsg(dkStatsMsg{seq: a.dk.seq, runtime: "docker", at: time.Now(), stats: []containers.Stat{
		{ID: "a1", CPU: 12.5, Mem: 64 << 20, MemLimit: 1 << 30, MemPct: 6.25, NetRX: 1000, PIDs: 4},
		{ID: "b2", CPU: 91, Mem: 900 << 20, MemLimit: 1 << 30, MemPct: 88, PIDs: 30},
	}})
	view := ansi.Strip(a.viewDocker())
	for _, want := range []string{"Container auf docker01", "▾ shop", "2/2 läuft · 1 ungesund", "12.5%", "91.0%", "redis:7"} {
		if !strings.Contains(view, want) {
			t.Errorf("fehlt %q in\n%s", want, view)
		}
	}
	// nach CPU sortieren: db vor web
	dkKey(a, "s")
	rows = a.dkRows()
	if a.dk.res.List[rows[1].ctr].Name != "shop-db-1" {
		t.Errorf("CPU-Sortierung: %+v", rows)
	}
	// Gruppen zuklappen und flache Ansicht
	a.dk.sel = 0
	a.updateDocker(tea.KeyPressMsg{Code: tea.KeyLeft})
	if len(a.dkRows()) != 3 {
		t.Errorf("zugeklappt: %+v", a.dkRows())
	}
	dkKey(a, "v")
	if len(a.dkRows()) != 4 {
		t.Errorf("flach: %+v", a.dkRows())
	}
	// Kurven für den gewählten Container
	dkKey(a, "v")
	a.dk.sel = 0
	a.updateDocker(tea.KeyPressMsg{Code: tea.KeyRight})
	a.dk.sel = 1
	if g := a.dkGraphs(a.dk.res.List[a.dkRows()[1].ctr], 120); len(g) != 3 {
		t.Errorf("Kurven: %q", g)
	}
	// Suche
	dkKey(a, "/")
	for _, r := range "redis" {
		a.updateDocker(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	if rows := a.dkRows(); len(rows) != 1 || a.dk.res.List[rows[0].ctr].Name != "solo" {
		t.Errorf("Suche: %+v", rows)
	}
}

func TestDockerInsertsOnly(t *testing.T) {
	a, _, out := dkTestApp(t)
	a.dk.sel = 0 // Projektzeile
	dkKey(a, "R")
	if !out.has("docker compose -p shop restart") || strings.Contains(out.String(), "\r") || a.scr != scrTerminal {
		t.Fatalf("eingefügt: %q (scr %v)", out.String(), a.scr)
	}
	a, _, out = dkTestApp(t)
	a.dk.sel = 1 // Container im Projekt: u aktualisiert das Projekt
	dkKey(a, "u")
	if !out.has("docker compose -p shop -f /srv/shop/compose.yml pull && docker compose -p shop -f /srv/shop/compose.yml up -d") {
		t.Fatalf("Update: %q", out.String())
	}
	a, _, out = dkTestApp(t)
	a.dk.sel = 3 // Pod: Start/Stopp gibt es nicht
	dkKey(a, "o")
	if a.scr != scrDocker || out.String() != "" {
		t.Fatalf("Pod: %q", out.String())
	}
}

func TestDockerLogsStream(t *testing.T) {
	a, _, _ := dkTestApp(t)
	got := make(chan string, 1)
	dkStream = func(_ *sshx.Client, ctx context.Context, script string, line func(string)) error {
		if !strings.Contains(script, "logs -f --timestamps") {
			<-ctx.Done()
			return ctx.Err()
		}
		got <- script
		line("shop-web-1|1|2026-12-01T10:00:00.000000001Z GET / 200")
		line("shop-db-1|2|2026-12-01T10:00:01.000000001Z level=error msg=\"disk full\"")
		line("shop-web-1|1|2026-12-01T10:00:02.000000001Z \x1b[33mWARN\x1b[0m slow upstream")
		return nil
	}
	a.dk.sel = 0
	dkKey(a, "enter") // Projektzeile: Logs des ganzen Projekts
	if a.dk.mode != dmLogs || a.dk.logs.project != "docker/shop" {
		t.Fatalf("mode %v", a.dk.mode)
	}
	select {
	case sc := <-got:
		if !strings.Contains(sc, "shop-web-1") || !strings.Contains(sc, "shop-db-1") {
			t.Fatal(sc)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("kein Logstrom")
	}
	deadline := time.After(5 * time.Second)
	for len(a.dk.logs.lines) < 3 || a.dk.logs.ended == "" {
		select {
		case m := <-a.events:
			a.dockerMsg(m)
		case <-deadline:
			t.Fatalf("Zeilen: %d", len(a.dk.logs.lines))
		}
	}
	view := ansi.Strip(a.viewDocker())
	if !strings.Contains(view, "disk full") || !strings.Contains(view, "┃") || strings.Contains(view, "\x1b[33m") {
		t.Errorf("%s", view)
	}
	if a.dk.logs.lines[1].Level != containers.LvlError || a.dk.logs.lines[2].Level != containers.LvlWarn {
		t.Errorf("Stufen: %+v", a.dk.logs.lines)
	}
	dkKey(a, "/")
	for _, r := range "(?i)disk" {
		a.updateDocker(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	dkKey(a, "enter")
	if v := a.dk.logs.visible(); len(v) != 1 || v[0].Name != "shop-db-1" {
		t.Errorf("Filter: %+v", v)
	}
	// Fortsetzen: die letzte Zeile kommt nicht doppelt
	if a.dkLogsSince() != "2026-12-01T10:00:02.000000001Z" {
		t.Error(a.dkLogsSince())
	}
	n := len(a.dk.logs.lines)
	a.dockerMsg(dkLogBatchMsg{seq: a.dk.logs.seq, lines: []containers.LogLine{a.dk.logs.lines[n-1]}})
	if len(a.dk.logs.lines) != n {
		t.Error("doppelte Zeile")
	}
	dkKey(a, "esc") // Filter aus
	dkKey(a, "esc") // zurück zur Liste
	if a.dk.mode != dmList || a.dk.logs != nil {
		t.Error("nicht zurück")
	}
}

func TestDockerDetailMasksSecrets(t *testing.T) {
	a, _, _ := dkTestApp(t)
	dkRun = func(_ *sshx.Client, _ context.Context, script string) (string, error) {
		if !strings.Contains(script, " inspect ") {
			t.Errorf("Skript: %s", script)
		}
		return `[{"Id":"a1","Name":"/shop-web-1","State":{"Status":"running","Running":true},"Config":{"Image":"nginx","Env":["DB_PASSWORD=geheim123","TZ=Europe/Berlin"]},
"NetworkSettings":{"Networks":{"shop_default":{"IPAddress":"172.18.0.3","Aliases":["web"]}}}}]`, nil
	}
	a.dk.sel = 1
	dkDrain(a, dkKey(a, "d"))
	view := ansi.Strip(a.viewDocker())
	if !strings.Contains(view, "DB_PASSWORD") || strings.Contains(view, "geheim123") || !strings.Contains(view, "••••••") || !strings.Contains(view, "172.18.0.3") {
		t.Fatalf("%s", view)
	}
	dkKey(a, "s")
	if !strings.Contains(ansi.Strip(a.viewDocker()), "geheim123") {
		t.Fatal("s zeigt Geheimnisse")
	}
}

func TestDockerPrunePreview(t *testing.T) {
	a, _, out := dkTestApp(t)
	dkRun = func(_ *sshx.Client, _ context.Context, script string) (string, error) {
		return "@containers\nc3|solo|redis:7|Exited (1) 2 minutes ago\n@images\ni9|old:1|50MB|1 year ago\n@dangling\n@used\nsha256:a1|shop_default\n@volumes\npgdata\n@networks\n@df\n@done\n", nil
	}
	dkDrain(a, dkKey(a, "X"))
	if a.dk.mode != dmPrune || a.dk.prune.busy {
		t.Fatal("keine Vorschau")
	}
	view := ansi.Strip(a.viewDocker())
	if !strings.Contains(view, "solo") || !strings.Contains(view, "docker rm c3") {
		t.Fatalf("%s", view)
	}
	dkKey(a, "4") // Volumes
	if v := ansi.Strip(a.viewDocker()); !strings.Contains(v, "pgdata (benannt)") {
		t.Errorf("%s", v)
	}
	dkKey(a, "7")
	dkKey(a, "enter")
	if !out.has("docker rm c3; docker rmi i9") || strings.Contains(out.String(), "volume") || strings.Contains(out.String(), "\r") {
		t.Fatalf("eingefügt: %q", out.String())
	}
}

func TestDockerMapView(t *testing.T) {
	a, _, _ := dkTestApp(t)
	dkRun = func(_ *sshx.Client, _ context.Context, script string) (string, error) {
		if strings.Contains(script, "@@file") {
			return "@@file caddy\nshop.example.com {\n  reverse_proxy web:80\n}\n", nil
		}
		return `[{"Name":"/caddy","Config":{"Image":"caddy:2"},"NetworkSettings":{"Ports":{"443/tcp":[{"HostPort":"443"}]},"Networks":{"edge":{"IPAddress":"172.20.0.2"}}}},
{"Name":"/shop-web-1","Config":{"Image":"nginx","Labels":{"com.docker.compose.service":"web"}},"NetworkSettings":{"Ports":{"80/tcp":[{"HostPort":"8080"}]},"Networks":{"edge":{"IPAddress":"172.20.0.3"}}}}]`, nil
	}
	dkDrain(a, dkKey(a, "M"))
	view := ansi.Strip(a.viewDocker())
	if !strings.Contains(view, "shop.example.com") || !strings.Contains(view, "caddy") || !strings.Contains(view, "shop-web-1:80") || !strings.Contains(view, "8080") {
		t.Fatalf("%s", view)
	}
	dkKey(a, "t")
	if a.dk.mp.trace != "shop-web-1" {
		t.Error("verfolgen")
	}
	a.updateDocker(tea.KeyPressMsg{Code: tea.KeyTab})
	if v := ansi.Strip(a.viewDocker()); !strings.Contains(v, "edge") {
		t.Errorf("Netze: %s", v)
	}
}

func TestDockerWatchAlerts(t *testing.T) {
	a, s, _ := dkTestApp(t)
	wt := &dkWatch{client: s.client}
	a.dwatch.streams = map[int]*dkWatch{s.id: wt}
	t0 := time.Now()
	for i := 0; i < 3; i++ {
		a.dockerMsg(dkEventMsg{sid: s.id, client: s.client, ev: containers.Event{Name: "solo", Action: "die", Exit: 1, Time: t0.Add(time.Duration(i) * time.Minute)}})
	}
	if len(a.toasts) == 0 || !strings.Contains(a.toasts[len(a.toasts)-1].text, "solo stürzt immer wieder ab (3× in 10 min, Exit 1)") {
		t.Fatalf("%+v", a.toasts)
	}
	// Zeitleiste zeigt die Ereignisse (live), f nur Probleme
	dkStream = func(_ *sshx.Client, _ context.Context, _ string, line func(string)) error {
		line(`{"Action":"start","Actor":{"Attributes":{"name":"solo"}},"timeNano":1764583200000000000}`)
		return nil
	}
	dkDrain(a, dkKey(a, "E"))
	if v := ansi.Strip(a.viewDocker()); !strings.Contains(v, "start") || !strings.Contains(v, "die (Exit 1)") {
		t.Fatalf("%s", v)
	}
	dkKey(a, "f")
	if v := ansi.Strip(a.viewDocker()); strings.Contains(v, " start ") {
		t.Errorf("Filter: %s", v)
	}
	// ausgeschaltet: kein Strom
	a.toggleCtrWatch()
	if a.ctrWatchOn() {
		t.Fatal("aus")
	}
}

func TestDockerComposeReview(t *testing.T) {
	a, s, _ := dkTestApp(t)
	p := a.dk.projs[0]
	e := &remoteEdit{sid: s.id, remote: "/srv/shop/compose.yml", local: t.TempDir() + "/compose.yml",
		compose: &dkComposeHook{proj: p, file: "/srv/shop/compose.yml", orig: []byte("services:\n  web:\n    image: nginx:1.25\n")}}
	a.edits = []*remoteEdit{e}
	old := dkRunInput
	t.Cleanup(func() { dkRunInput = old })
	var gotIn string
	dkRunInput = func(_ *sshx.Client, _ context.Context, cmd string, in []byte) (string, error) {
		if !strings.Contains(cmd, "-f - config -q") {
			t.Errorf("Prüfung: %s", cmd)
		}
		gotIn = string(in)
		return "@ok\n", nil
	}
	data := []byte("services:\n  web:\n    image: nginx:1.27\n")
	dkDrain(a, a.dkComposeCheck(s, e, data, [32]byte{}))
	if gotIn != string(data) || a.dk.mode != dmReview {
		t.Fatalf("mode %v, stdin %q", a.dk.mode, gotIn)
	}
	view := ansi.Strip(a.viewDocker())
	for _, want := range []string{"gültig", "nginx:1.25 → nginx:1.27", "+     image: nginx:1.27"} {
		if !strings.Contains(view, want) {
			t.Errorf("fehlt %q in\n%s", want, view)
		}
	}
	// ungültig: j speichert nicht
	dkRunInput = func(_ *sshx.Client, _ context.Context, _ string, _ []byte) (string, error) {
		return "services.web Additional property imagee is not allowed", nil
	}
	dkDrain(a, a.dkComposeCheck(s, e, data, [32]byte{}))
	if a.dk.review.valid {
		t.Fatal("gültig?")
	}
	if dkKey(a, "j") != nil || a.dk.mode != dmReview {
		t.Fatal("ungültig gespeichert")
	}
	dkKey(a, "esc")
	if a.dk.mode != dmList {
		t.Fatal("Esc verwirft")
	}
}
