package ui

import (
	"net"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// Netrix-Idee 7: Netz-Helfer (Subnetz, Cron, Port-Check), auch über F6 n.
func TestNetTools(t *testing.T) {
	a := dangerApp(t)
	a.openSubnetCalc()
	a.modal.onText("10.0.20.17/23")
	txt := ansi.Strip(strings.Join(a.modal.lines, "\n"))
	if !strings.Contains(txt, "10.0.21.255") || !strings.Contains(txt, "510") {
		t.Fatalf("Subnetz:\n%s", txt)
	}
	a.openCronPreview()
	a.modal.onText("0 3 * * * /usr/bin/backup")
	txt = ansi.Strip(strings.Join(a.modal.lines, "\n"))
	if strings.Count(txt, " 03:00 ") != 10 || !strings.Contains(txt, "/usr/bin/backup") {
		t.Fatalf("Cron:\n%s", txt)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	port := l.Addr().(*net.TCPAddr).Port
	a.openPortCheck()
	cmd := a.modal.onText("127.0.0.1 " + strconv.Itoa(port))
	a.portCheckMsgs(cmd())
	txt = ansi.Strip(strings.Join(a.modal.lines, "\n"))
	if !strings.Contains(txt, "1 offen") || !strings.Contains(txt, strconv.Itoa(port)) {
		t.Fatalf("Ports:\n%s", txt)
	}
	if m := a.netToolsMenu(); len(m.items) != 4 {
		t.Fatal("Menü")
	}
}
