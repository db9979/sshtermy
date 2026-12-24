package ui

// Bildschirm-Tests („Golden Files“): Jede Ansicht wird in fester Größe
// gezeichnet, ohne Farben in Text umgewandelt und mit der Datei unter
// testdata/golden/ verglichen. So fällt auf, wenn eine neue Funktion eine
// andere Ansicht verschiebt, abschneidet oder kaputtmacht.
//
// Absichtlich geänderte Ansichten neu schreiben:
//
//	make golden                     (oder)
//	go test ./internal/ui -run TestGolden -update
//
// Danach die Änderungen an testdata/golden/*.txt im Diff ansehen und mit
// committen. Bei einem Merge-Konflikt in diesen Dateien einfach nach dem
// Merge neu erzeugen, statt den Konflikt von Hand zu lösen.
//
// Jede Ansicht wird auf Deutsch und Englisch geprüft. Zusätzlich muss jedes
// Bild genau das Fenster füllen: keine Zeile breiter als das Fenster und
// genau so viele Zeilen wie das Fenster hoch ist.

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/agent"
	"github.com/db9979/sshtermy/internal/crash"
	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/hostinfo"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/llm"
	"github.com/db9979/sshtermy/internal/netscan"
	"github.com/db9979/sshtermy/internal/store"
	"github.com/db9979/sshtermy/internal/termemu"
)

var updateGolden = flag.Bool("update", os.Getenv("UPDATE_GOLDEN") != "", "Golden-Dateien in testdata/golden neu schreiben")

// gold ist eine App im Testaufbau: eigener Store-Ordner, feste Daten, keine
// Netzwerkzugriffe (Kommandos aus Update werden verworfen, nicht ausgeführt).
type gold struct {
	t   *testing.T
	a   *App
	dir string // Konfigordner (temporär), im Bild als ~/.config/sshtermy
}

// goldenConns: feste Beispielverbindungen (Ordner, Tags, Netzwerkgerät,
// Jump-Host), dieselben in jedem Test.
var goldenConns = []domain.Connection{
	{Alias: "web-01", Host: "10.0.0.11", Username: "deploy", Auth: domain.AuthAgent, Group: "Produktion / Web", Tags: []string{"prod", "nginx"}},
	{Alias: "web-02", Host: "10.0.0.12", Username: "deploy", Auth: domain.AuthAgent, Group: "Produktion / Web", Tags: []string{"prod", "nginx"}},
	{Alias: "db-01", Host: "10.0.1.5", Port: 2222, Username: "postgres", Auth: domain.AuthPassword, Password: "geheim-golden", Group: "Produktion", Tags: []string{"prod", "db"}},
	{Alias: "switch-core", Host: "192.168.1.2", Username: "manager", Auth: domain.AuthPassword, Password: "switch-golden", Group: "Netzwerk", Device: domain.DeviceNetwork},
	{Alias: "nas", Host: "nas.local", Username: "admin", Auth: domain.AuthAgent, Tags: []string{"home"}},
	{Alias: "spark", Host: "spark.lan", Username: "dominik", Auth: domain.AuthAgent},
}

// goldenHome: Home-Ordner im Test (muss nicht existieren).
const goldenHome = "/home/golden"

func newGold(t *testing.T, lang string, w, h int, seed bool) *gold {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("SSHTERMY_HOME", dir)
	t.Setenv("HOME", goldenHome) // fester Pfad, steht z. B. im Import-Bildschirm
	t.Setenv("SSHTERMY_DEBUG", "")
	t.Setenv("SSHTERMY_NO_ANIM", "1") // Ein-/Ausblenden hinge an der Uhr
	t.Setenv("USER", "golden")        // Vorbelegung im Netzwerk-Scan
	t.Setenv("USERNAME", "golden")
	dn := deviceName
	deviceName = func() string { return "golden-pc" } // Rechnername steht im Sync-Assistenten
	t.Cleanup(func() { deviceName = dn })
	osk := domain.ThisOS
	domain.ThisOS = func() string { return "darwin" } // Werte je Betriebssystem: überall gleiches Bild
	t.Cleanup(func() { domain.ThisOS = osk })
	subnets := netscan.LocalSubnets // eigene Netzwerkkarten, je Rechner anders
	netscan.LocalSubnets = func() []string { return []string{"192.168.1.0/24", "10.8.0.0/24"} }
	t.Cleanup(func() { netscan.LocalSubnets = subnets })
	prev := i18n.Lang()
	i18n.Set(lang)
	t.Cleanup(func() { i18n.Set(prev) })
	setFrames("") // der Rahmenstil gilt programmweit, ein früherer Test kann ihn geändert haben

	st, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	if seed {
		if err := st.Init([]byte("golden-test-pw"), false); err != nil {
			t.Fatal(err)
		}
		if err := st.UpdateSettings(func(s *domain.Settings) {
			s.TourDone, s.Language, s.ExplainKeys = true, lang, false
		}); err != nil {
			t.Fatal(err)
		}
		llm := st.LLM()
		llm.BaseURL, llm.Model = "http://spark.lan:8000/v1", "qwen3-coder"
		if err := st.SetLLM(llm); err != nil {
			t.Fatal(err)
		}
		ids := map[string]string{}
		for _, c := range goldenConns {
			if c.Alias == "db-01" {
				c.JumpHostID = ids["web-01"]
			}
			c.CreatedAt = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
			got, err := st.UpsertConnection(c)
			if err != nil {
				t.Fatal(err)
			}
			ids[c.Alias] = got.ID
		}
		if _, err := st.UpsertTunnel(domain.Tunnel{ConnectionID: ids["web-01"], Name: "Grafana", Kind: domain.TunnelLocal, BindHost: "127.0.0.1", BindPort: 3000, TargetHost: "localhost", TargetPort: 3000, WebScheme: "http"}); err != nil {
			t.Fatal(err)
		}
	}
	a, err := New(st)
	if err != nil {
		t.Fatal(err)
	}
	a.intro = nil
	g := &gold{t: t, a: a, dir: dir}
	g.send(tea.WindowSizeMsg{Width: w, Height: h})
	if seed {
		g.send(unlockedMsg{})
	}
	return g
}

// send gibt eine Nachricht an die App. Zurückgegebene Kommandos laufen nicht
// (sie würden SSH, KI oder GitHub ansprechen).
func (g *gold) send(m tea.Msg) *gold {
	g.t.Helper()
	g.a.Update(m)
	return g
}

// keys drückt Tasten nacheinander, z. B. "n", "tab", "ctrl+s", "f1".
func (g *gold) keys(ks ...string) *gold {
	g.t.Helper()
	for _, k := range ks {
		g.send(keyMsg(k))
	}
	return g
}

// typ tippt Text Zeichen für Zeichen.
func (g *gold) typ(s string) *gold {
	g.t.Helper()
	for _, r := range s {
		g.send(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	return g
}

var namedKeys = map[string]rune{
	"enter": tea.KeyEnter, "esc": tea.KeyEscape, "tab": tea.KeyTab, "space": tea.KeySpace,
	"backspace": tea.KeyBackspace, "up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft,
	"right": tea.KeyRight, "pgup": tea.KeyPgUp, "pgdown": tea.KeyPgDown, "home": tea.KeyHome, "end": tea.KeyEnd,
}

func keyMsg(s string) tea.KeyPressMsg {
	var mod tea.KeyMod
	for {
		switch {
		case strings.HasPrefix(s, "ctrl+") && len(s) > 5:
			mod |= tea.ModCtrl
			s = s[5:]
			continue
		case strings.HasPrefix(s, "shift+") && len(s) > 6:
			mod |= tea.ModShift
			s = s[6:]
			continue
		case strings.HasPrefix(s, "alt+") && len(s) > 4:
			mod |= tea.ModAlt
			s = s[4:]
			continue
		}
		break
	}
	if r, ok := namedKeys[s]; ok {
		return tea.KeyPressMsg{Code: r, Mod: mod}
	}
	var n int
	if _, err := fmt.Sscanf(s, "f%d", &n); err == nil && n >= 1 && n <= 20 && s == fmt.Sprintf("f%d", n) {
		return tea.KeyPressMsg{Code: tea.KeyF1 + rune(n-1), Mod: mod}
	}
	r := []rune(s)[0]
	k := tea.KeyPressMsg{Code: r, Mod: mod}
	if mod == 0 {
		k.Text = s
	}
	return k
}

// session öffnet eine Sitzung ohne echte SSH-Verbindung; out landet im
// Terminal-Emulator, als käme es vom Server.
func (g *gold) session(alias, out string) *session {
	g.t.Helper()
	a := g.a
	var conn domain.Connection
	for _, c := range a.st.Connections() {
		if c.Alias == alias {
			conn = c
		}
	}
	a.nextSID++
	s := &session{id: a.nextSID, conn: conn, state: stConnected, chipArmed: -1, quickArmed: -1}
	s.term = termemu.New(80, 24, discard{})
	a.sessions = append(a.sessions, s)
	a.cur = len(a.sessions) - 1
	a.scr = scrTerminal
	a.resize(s)
	_, _ = s.term.Write([]byte(strings.ReplaceAll(out, "\n", "\r\n")))
	return s
}

type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }

// goldLive: Sitzung „spark“ mit Kennzahlen und 160 Live-Punkten (feste Werte).
func goldLive(g *gold) *session {
	s := g.session("spark", "dominik@spark:~$ df -h /srv/data\nFilesystem  Size  Used Avail Use% Mounted on\n/dev/sda1   7.3T  6.8T  0.5T  92% /srv/data\ndominik@spark:~$ ")
	s.conn.Tags = []string{"lab"}
	at := time.Date(2026, 11, 2, 8, 15, 0, 0, time.UTC)
	s.host.srv = &hostinfo.Server{CPUs: 4, CPUPct: 27, Load: [3]float64{0.31, 0.95, 1.01}, HasLoad: true, MemTotal: 16 << 30, MemFree: 15 << 30,
		Uptime: 78 * time.Minute, UpdateTool: "apt", At: at,
		Disks: []hostinfo.Disk{{Mount: "/", Total: 100 << 30, Used: 35 << 30, Avail: 65 << 30}, {Mount: "/boot/efi", Total: 1 << 30, Used: 20 << 20, Avail: 1000 << 20},
			{Mount: "/srv/data", Total: 7300 << 30, Used: 6800 << 30, Avail: 500 << 30}}}
	for i := 0; i < 160; i++ {
		f := float64(i)
		s.host.live.add(hostinfo.LivePoint{At: at, CPU: 0.25 + 0.2*sinApprox(f/7), Mem: 0.06 + 0.01*sinApprox(f/13),
			NetRx: 4e4 + 3e4*sinApprox(f/5), NetTx: 6e3, Net: 4.6e4 + 3e4*sinApprox(f/5), Disk: 2e5 * (1 + sinApprox(f/3)), HasDisk: true})
	}
	return s
}

// screen zeichnet das aktuelle Bild als reinen Text (ohne Farben).
func (g *gold) screen() string {
	v := g.a.View()
	out := ansi.Strip(v.Content)
	out = strings.ReplaceAll(out, runtime.GOOS+"/"+runtime.GOARCH, "linux/amd64") // Über-Dialog
	if g.dir != "" {
		out = strings.ReplaceAll(out, g.dir, "~/.config/sshtermy")
	}
	lines := strings.Split(out, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.Join(lines, "\n") + "\n"
}

// check prüft die Fenstergröße und vergleicht mit der Golden-Datei.
func (g *gold) check(name string) {
	g.t.Helper()
	for i := range g.a.toasts {
		g.a.toasts[i].born = time.Time{} // Toasts fertig hereingeglitten, sonst hinge das Bild an der Uhr
	}
	v := g.a.View()
	if w, h := lipgloss.Width(v.Content), lipgloss.Height(v.Content); w > g.a.w || h != g.a.h {
		g.t.Errorf("%s: Bild ist %dx%d, Fenster %dx%d", name, w, h, g.a.w, g.a.h)
	}
	got := g.screen()
	path := filepath.Join("testdata", "golden", name+".txt")
	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			g.t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			g.t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		g.t.Errorf("%s fehlt (neu erzeugen: make golden)\n%s", path, got)
		return
	}
	if string(want) != got {
		writeActual(g.t, name, got)
		g.t.Errorf("%s weicht ab (gewollt? dann: make golden)\n%s", path, lineDiff(string(want), got))
	}
}

// writeActual legt das abweichende Bild unter testdata/golden-actual ab
// (die CI lädt den Ordner als Artefakt hoch).
func writeActual(t *testing.T, name, got string) {
	dir := filepath.Join("testdata", "golden-actual")
	if os.MkdirAll(dir, 0o755) == nil {
		_ = os.WriteFile(filepath.Join(dir, name+".txt"), []byte(got), 0o644)
	}
}

// lineDiff: knapper Zeilenvergleich (− erwartet, + jetzt).
func lineDiff(want, got string) string {
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	var b strings.Builder
	shown := 0
	for i := 0; i < max(len(w), len(g)) && shown < 20; i++ {
		var a, c string
		if i < len(w) {
			a = w[i]
		}
		if i < len(g) {
			c = g[i]
		}
		if a != c {
			fmt.Fprintf(&b, "Zeile %d\n  − %s\n  + %s\n", i+1, a, c)
			shown++
		}
	}
	return b.String()
}

// goldenCase: eine Ansicht. setup bringt die App dorthin, wie ein Mensch es
// täte (Tasten), oder setzt den Zustand direkt, wo es kein Netz geben soll.
type goldenCase struct {
	name  string
	w, h  int
	empty bool // ohne Store (Ersteinrichtung)
	setup func(g *gold)
}

const termOut = "Linux web-01 6.8.0-45-generic #45-Ubuntu SMP x86_64\n\n" +
	"deploy@web-01:~$ systemctl status nginx --no-pager | head -3\n" +
	"● nginx.service - A high performance web server and a reverse proxy server\n" +
	"     Loaded: loaded (/lib/systemd/system/nginx.service; enabled)\n" +
	"     Active: active (running) since Mon 2026-11-02 08:15:00 UTC\n" +
	"deploy@web-01:~$ "

var goldenCases = []goldenCase{
	{name: "unlock-setup", w: 100, h: 30, empty: true, setup: func(g *gold) {}},
	{name: "unlock", w: 100, h: 30, setup: func(g *gold) {
		g.a.st.Lock()
		g.a.unlock = newUnlock(g.a.st)
		g.a.scr = scrUnlock
	}},
	{name: "manager", w: 120, h: 32, setup: func(g *gold) {}},
	{name: "manager-narrow", w: 80, h: 24, setup: func(g *gold) {}},
	{name: "manager-small", w: 64, h: 22, setup: func(g *gold) {}},
	{name: "manager-detail", w: 120, h: 32, setup: func(g *gold) { g.keys("down", "down", "down", "down") }},
	{name: "manager-search", w: 120, h: 32, setup: func(g *gold) { g.keys("/").typ("web") }},
	{name: "manager-empty", w: 100, h: 30, setup: func(g *gold) {
		for _, c := range g.a.st.Connections() {
			_ = g.a.st.DeleteConnection(c.ID)
		}
		g.a.mgr = newManager()
	}},
	{name: "conn-form-new", w: 100, h: 32, setup: func(g *gold) { g.keys("n") }},
	{name: "conn-form-edit", w: 100, h: 32, setup: func(g *gold) { g.keys("down", "down", "down", "down", "e") }},
	{name: "settings", w: 110, h: 36, setup: func(g *gold) { g.keys("s") }},
	{name: "tunnel-form", w: 100, h: 30, setup: func(g *gold) { g.keys("down", "down", "down", "down", "t") }},
	{name: "quick-form", w: 100, h: 30, setup: func(g *gold) { g.keys("down", "down", "down", "down", "f9") }},
	{name: "import", w: 100, h: 30, setup: func(g *gold) { g.keys("i") }},
	{name: "keys", w: 110, h: 34, setup: func(g *gold) { g.keys("b") }},
	{name: "keys-here", w: 110, h: 34, setup: func(g *gold) { g.keys("b", "l", "l", "down", "down", "down", "down", "enter", "alt+m") }},
	{name: "keys-os", w: 110, h: 34, setup: func(g *gold) { g.keys("b", "l", "down", "down", "enter", "f18") }},
	{name: "themes", w: 120, h: 36, setup: func(g *gold) { g.keys("a", "down", "down") }},
	{name: "broadcast", w: 120, h: 32, setup: func(g *gold) { g.keys("m") }},
	{name: "scan", w: 100, h: 30, setup: func(g *gold) { g.keys("f") }},
	{name: "sync", w: 100, h: 30, setup: func(g *gold) { g.keys("y") }},
	{name: "sync-devices", w: 100, h: 40, setup: func(g *gold) {
		now := time.Now()
		cfg := domain.SyncConfig{Backend: domain.SyncFolder, Folder: "~/OneDrive/sshtermy", Key: "schluessel", Auto: true,
			Devices: map[string]time.Time{"golden-pc": now.Add(-90 * time.Second), "macbook": now.Add(-3*time.Minute - 10*time.Second), "uconsole": now.Add(-2*time.Hour - 5*time.Minute)}}
		_ = g.a.st.SetSyncConfig(cfg)
		g.keys("y")
	}},
	{name: "logs", w: 100, h: 30, setup: func(g *gold) { g.keys("l") }},
	{name: "help-manager", w: 120, h: 36, setup: func(g *gold) { g.keys("f1") }},
	{name: "about", w: 100, h: 30, setup: func(g *gold) { g.keys("f12") }},
	{name: "palette", w: 100, h: 30, setup: func(g *gold) { g.keys("ctrl+space") }},
	{name: "palette-filter", w: 100, h: 30, setup: func(g *gold) { g.keys("ctrl+space").typ("tunnel") }},
	{name: "cmdsets", w: 110, h: 34, setup: func(g *gold) { g.a.openCmdSets() }},
	{name: "cmdset-form", w: 110, h: 40, setup: func(g *gold) { g.a.openCmdSets(); g.keys("n") }},
	{name: "llm-status", w: 100, h: 30, setup: func(g *gold) { llm.ResetTaskStats(); g.a.openLLMStatus() }},
	{name: "tour", w: 100, h: 30, setup: func(g *gold) { g.a.modal = g.a.tourModal() }},
	{name: "hostkey", w: 100, h: 30, setup: func(g *gold) {
		g.session("web-01", "")
		g.a.modal = hostKeyModal(hostKeyAskMsg{host: "web-01 (10.0.0.11:22)", typ: "ssh-ed25519", fp: "SHA256:Golden0123456789abcdefGHIJKLMNOPqrstuvwxyz0"})
	}},
	{name: "crash-report", w: 100, h: 30, setup: func(g *gold) {
		g.a.modal = crashModal(&crash.Report{Title: "Crash: runtime error: index out of range [3] with length 3",
			Path: goldenHome + "/.config/sshtermy/crash/sshtermy-crash-20261106-071500.txt"})
	}},
	{name: "terminal", w: 100, h: 30, setup: func(g *gold) { g.session("web-01", termOut) }},
	{name: "terminal-narrow", w: 80, h: 24, setup: func(g *gold) { g.session("web-01", termOut) }},
	{name: "terminal-network", w: 100, h: 30, setup: func(g *gold) { g.session("switch-core", "switch-core# ") }},
	{name: "terminal-help", w: 120, h: 36, setup: func(g *gold) { g.session("web-01", termOut); g.keys("f1") }},
	{name: "terminal-help-small", w: 100, h: 30, setup: func(g *gold) { g.session("web-01", termOut); g.keys("f1") }},
	{name: "terminal-goal", w: 120, h: 32, setup: func(g *gold) { g.session("web-01", termOut); g.keys("f2") }},
	{name: "terminal-ask", w: 120, h: 32, setup: func(g *gold) { g.session("web-01", termOut); g.keys("f3") }},
	{name: "terminal-tunnels", w: 120, h: 32, setup: func(g *gold) { g.session("web-01", termOut); g.keys("f4") }},
	{name: "terminal-host", w: 120, h: 32, setup: func(g *gold) { g.session("web-01", termOut); g.keys("f6") }},
	// F6 mit Kennzahlen und Live-Kacheln, eine Platte über der Grenze
	// (Kopfzeile: getönte Warnmarke statt abgeschnittener Kennzahlen)
	{name: "terminal-host-live", w: 140, h: 40, setup: func(g *gold) {
		s := goldLive(g)
		s.host.alerts = []hostinfo.Alert{{Metric: hostinfo.MetricDisk, Pct: 92, Limit: 90, Mount: "/srv/data"}}
		g.keys("f6")
	}},
	// Begleiter + „Als Nächstes“ in einer Zeile, nichts läuft aus dem Bild
	{name: "terminal-companion", w: 120, h: 30, setup: func(g *gold) {
		_ = g.a.st.UpdateSettings(func(s *domain.Settings) { s.Companion.Level = domain.CompanionQuiet })
		s := g.session("web-01", termOut)
		s.chips = []agent.Suggestion{{Command: "journalctl -u nginx -n 50 --no-pager"}, {Command: "sudo ss -tlnp | grep :80"},
			{Command: "sudo nginx -t", Reason: "letzte Logzeilen ansehen"}, {Command: "systemctl restart nginx"}}
	}},
	{name: "terminal-companion-remark", w: 100, h: 30, setup: func(g *gold) {
		_ = g.a.st.UpdateSettings(func(s *domain.Settings) { s.Companion.Level = domain.CompanionQuiet })
		s := g.session("web-01", termOut)
		s.comp.remark = &compEntry{text: "Port 80 hält apache2 (PID 912), deshalb kann nginx nicht binden. Apache stoppen oder nginx auf einen anderen Port legen."}
		s.chips = []agent.Suggestion{{Command: "sudo systemctl disable --now apache2"}, {Command: "sudo systemctl restart nginx"}}
	}},
	// Manager: Überblick mit Ordner-Kacheln unter den Details
	{name: "manager-overview", w: 140, h: 40, setup: func(g *gold) {
		at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		if g.a.reach.res == nil {
			g.a.reach.res = map[string]reachResult{}
		}
		for _, c := range g.a.st.Connections() {
			switch c.Alias {
			case "web-01", "web-02", "nas":
				g.a.reach.res[c.ID] = reachResult{ok: true, at: at}
			case "db-01":
				g.a.reach.res[c.ID] = reachResult{ok: false, err: "timeout", at: at}
			}
		}
	}},
	{name: "terminal-quick", w: 100, h: 30, setup: func(g *gold) { g.session("web-01", termOut); g.keys("f9") }},
	{name: "terminal-search", w: 100, h: 30, setup: func(g *gold) { g.session("web-01", termOut); g.keys("ctrl+f").typ("nginx") }},
	{name: "terminal-explain-keys", w: 120, h: 30, setup: func(g *gold) { g.session("web-01", termOut); g.keys("shift+f9") }},
	{name: "terminal-split", w: 140, h: 36, setup: func(g *gold) {
		g.session("web-01", termOut)
		g.session("web-02", strings.ReplaceAll(termOut, "web-01", "web-02"))
		g.keys("ctrl+t", "2")
	}},
	{name: "terminal-layout", w: 120, h: 36, setup: func(g *gold) {
		g.session("web-01", termOut)
		g.session("web-02", strings.ReplaceAll(termOut, "web-01", "web-02"))
		g.keys("ctrl+t")
	}},
	{name: "terminal-split-main", w: 140, h: 36, setup: func(g *gold) {
		g.session("web-01", termOut)
		g.session("web-02", strings.ReplaceAll(termOut, "web-01", "web-02"))
		g.session("db-01", "")
		g.keys("ctrl+t", "4", "alt+shift+right", "alt+shift+right")
	}},
	{name: "terminal-split-zoom", w: 140, h: 36, setup: func(g *gold) {
		g.session("web-01", termOut)
		g.session("web-02", strings.ReplaceAll(termOut, "web-01", "web-02"))
		g.keys("ctrl+t", "2", "alt+z")
	}},
	{name: "terminal-closed", w: 100, h: 30, setup: func(g *gold) {
		s := g.session("db-01", "")
		s.state, s.err = stClosed, "dial tcp 10.0.1.5:2222: connect: connection refused"
	}},
}

func TestGolden(t *testing.T) {
	if runtime.GOOS != "linux" {
		// Pfade, DPAPI-Hinweis und Tastennamen unterscheiden sich je System;
		// die Bilder gelten für Linux (so läuft auch die CI).
		t.Skip("Golden-Bilder werden unter Linux geprüft")
	}
	for _, lang := range []string{i18n.DE, i18n.EN} {
		for _, c := range goldenCases {
			t.Run(c.name+"."+lang, func(t *testing.T) {
				g := newGold(t, lang, c.w, c.h, !c.empty)
				c.setup(g)
				g.check(c.name + "." + lang)
			})
		}
	}
}
