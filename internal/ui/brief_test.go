package ui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/brief"
	"github.com/db9979/sshtermy/internal/domain"
)

const briefOut = `os=Ubuntu 20.04.6 LTS
kernel=5.4.0-200-generic
port=tcp|0.0.0.0:22|users:(("sshd",pid=800,fd=3))
port=tcp|0.0.0.0:3000|users:(("docker-proxy",pid=1200,fd=4))
osid=ubuntu
osver=20.04
whoami=rootadmin
ip=ens3|172.31.2.121
srcip=172.31.2.121
virt=kvm
dmi_sys_vendor=Nutanix
cpus=1
mem=1886000 300000 2000000 1165000
fs=ext4 41000000 17200000 21900000 /dev/sda2 /
run=ssh.service
ntp=no
dns=172.31.1.17
wb_dom=KLEBCHEMIE
wb_dcip=172.31.1.17
ct=dmarc-grafana-1|grafana/grafana:9.1.0|running|Up 5 months|0.0.0.0:3000->3000/tcp|dmarc|/home/rootadmin/dmarc|grafana
ct=dmarc-parsedmarc-1|patschi/parsedmarc|running|Up 5 months||dmarc|/home/rootadmin/dmarc|parsedmarc
`

func TestBriefFolderConfirmExport(t *testing.T) {
	a := vulnTestApp(t)
	for _, n := range []string{"klebdmarc01", "klebweb01"} {
		if _, err := a.st.UpsertConnection(domain.Connection{Alias: n, Host: n, Username: "rootadmin", Group: "Kleiberit"}); err != nil {
			t.Fatal(err)
		}
	}
	old := briefRunHost
	defer func() { briefRunHost = old }()
	briefRunHost = func(*App) func(context.Context, domain.Connection) (*brief.Brief, error) {
		return func(_ context.Context, c domain.Connection) (*brief.Brief, error) {
			return brief.ParseLinux(briefOut, time.Now()), nil
		}
	}
	a.w, a.h = 160, 50
	a.openBriefFolder()
	a.pickerChoose(pickItem{value: "Kleiberit"})
	pumpEvents(t, a, func() bool { return !a.brf.busy })
	txt := ansi.Strip(strings.Join(a.modal.lines, "\n"))
	for _, want := range []string{"Maschinen: Kleiberit", "Wer hängt von wem ab", "172.31.1.17 (AD/DC, DNS) – von 2 Maschinen genutzt", "Ubuntu 20.04.6 LTS ohne Support",
		"DMARC-Berichte auswerten", "3000 (Grafana, alle Schnittstellen)"} {
		if !strings.Contains(txt, want) {
			t.Fatalf("fehlt %q:\n%s", want, txt)
		}
	}
	// ein Host, offenen Punkt bestätigen
	if _, ok := a.briefKey("h"); !ok || a.pick == nil {
		t.Fatal("h öffnet keine Hostwahl")
	}
	a.pickerChoose(pickItem{value: "0"})
	if !a.brf.single || len(a.brf.hosts) != 1 {
		t.Fatal("nicht auf einen Host gewechselt")
	}
	a.briefKey("o")
	if a.pick == nil {
		t.Fatal("o zeigt keine offenen Punkte")
	}
	a.pickerChoose(pickItem{value: "purpose", label: "Zweck der Maschine bestätigen"})
	if a.modal == nil || a.modal.kind != mInput || !strings.Contains(a.modal.in.Value(), "DMARC") {
		t.Fatalf("Eingabe mit Vermutung erwartet: %+v", a.modal)
	}
	a.modal.onText("Wertet DMARC-Berichte aus: parsedmarc → Elasticsearch → Grafana.")
	c, _ := a.st.Connection(a.brf.hosts[0].conn.ID)
	if c.Facts["purpose"] == "" {
		t.Fatal("Bestätigung nicht an der Verbindung gespeichert")
	}
	txt = ansi.Strip(strings.Join(a.modal.lines, "\n"))
	if !strings.Contains(txt, "Grafana.") || strings.Contains(txt, "Zweck der Maschine bestätigen") {
		t.Fatalf("Bestätigung nicht übernommen:\n%s", txt)
	}
	// Export
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	a.briefKey("e")
	for _, ext := range []string{"md", "html", "pdf"} {
		files, _ := filepath.Glob(filepath.Join(exportDir(), "sshtermy-steckbrief-*."+ext))
		if len(files) != 1 {
			t.Fatalf("%s: %v", ext, files)
		}
		if raw, _ := os.ReadFile(files[0]); len(raw) < 500 {
			t.Fatalf("%s zu klein", ext)
		}
	}
	// Manager: rechte Spalte zeigt den Steckbrief
	det := ansi.Strip(a.mgrConnDetails(c, 100, time.Now()))
	for _, want := range []string{"Steckbrief", "Wertet DMARC", "Nutanix-VM", "Dienste", "Abhängig von", "Risiken", "Ubuntu 20.04.6 LTS ohne Support"} {
		if !strings.Contains(det, want) {
			t.Fatalf("Manager-Detail ohne %q:\n%s", want, det)
		}
	}
	if p := a.briefPurpose(c); !strings.HasPrefix(p, "Wertet DMARC") {
		t.Fatalf("Ordnerliste: %q", p)
	}
}

func TestBriefManagerEmpty(t *testing.T) {
	a := vulnTestApp(t)
	c, _ := a.st.UpsertConnection(domain.Connection{Alias: "neu", Host: "h", Username: "u"})
	det := ansi.Strip(a.mgrConnDetails(c, 100, time.Now()))
	if !strings.Contains(det, "p = Steckbrief erstellen") {
		t.Fatalf("Hinweis fehlt:\n%s", det)
	}
}

// F6 p im Switch-Tab zeigt die Ansicht (auch ohne Daten: mit Hinweis).
func TestBriefSwitchTabShows(t *testing.T) {
	a := vulnTestApp(t)
	s, _ := typedSession(domain.Connection{ID: "sw", Alias: "sw1", Host: "sw1", Device: domain.DeviceNetwork}, "sw1# ", "")
	a.sessions = []*session{s}
	a.openBrief(s)
	if a.modal == nil || !a.modal.brf {
		t.Fatalf("keine Steckbrief-Ansicht: %+v", a.modal)
	}
}

// Wechsel auf einen Host bricht die alte Erfassung ab und lässt keinen
// hängenden KI-Kreisel zurück (die alte Antwort käme nie an).
func TestBriefHostPickerResetsAI(t *testing.T) {
	a := vulnTestApp(t)
	b := brief.ParseLinux(briefOut, time.Now())
	cancelled := false
	a.brf = briefState{seq: 3, title: "Ordner", hosts: []briefHost{
		{conn: domain.Connection{ID: "a", Alias: "a"}, b: b, done: true, aiBusy: true, aiNote: "x"},
		{conn: domain.Connection{ID: "b", Alias: "b"}, b: b, done: true},
	}, cancel: func() { cancelled = true }}
	a.briefHostPicker()
	a.pickerChoose(pickItem{value: "0"})
	if !a.brf.single || len(a.brf.hosts) != 1 {
		t.Fatal("nicht auf einen Host gewechselt")
	}
	if x := a.brf.hosts[0]; x.aiBusy || x.aiNote != "" || !cancelled {
		t.Fatalf("aiBusy=%v note=%q cancel=%v", x.aiBusy, x.aiNote, cancelled)
	}
}

// Schlüssel/Wert-Tabelle: Werte stehen in einer Spalte, nichts läuft über die Breite
// (Label hat sonst feste Breite 20 und schob jeden Wert unterschiedlich weit).
func TestBriefTableAligned(t *testing.T) {
	st := NewStyles(Themes[0])
	rows := [][]string{nil, {"IP", "10.0.10.25"}, {"Plattform", "Container"}, {"Verwaltung", "SSH root"}}
	lines := tableLines(st, rows, 80)
	col := -1
	for _, l := range lines {
		p := ansi.Strip(l)
		if w := ansi.StringWidth(p); w > 80 {
			t.Fatalf("Zeile %d breit: %q", w, p)
		}
		f := strings.Fields(p)
		i := strings.Index(p, f[len(f)-1])
		if f[0] == "Verwaltung" {
			i = strings.Index(p, "SSH")
		}
		if col >= 0 && i != col {
			t.Fatalf("Wert nicht bündig: %q (Spalte %d statt %d)", p, i, col)
		}
		col = i
	}
}
