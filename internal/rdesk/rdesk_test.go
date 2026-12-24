package rdesk

import (
	"errors"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	for in, want := range map[string]Spec{
		"":                {},
		"rdp":             {Kind: RDP},
		"VNC:5901":        {Kind: VNC, Port: 5901},
		"rdp:3390 direkt": {Kind: RDP, Port: 3390, Direct: true},
		"5902, direct":    {Port: 5902, Direct: true},
		"aus":             {Off: true},
	} {
		got, err := Parse(in)
		if err != nil || got != want {
			t.Errorf("Parse(%q) = %+v, %v; will %+v", in, got, err, want)
		}
		again, err := Parse(got.String())
		if err != nil || again != got {
			t.Errorf("Parse(String(%q)) = %+v, %v", in, again, err)
		}
	}
	for _, bad := range []string{"rdp:0", "vnc:99999", "spice:1", "abc"} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("Parse(%q) ohne Fehler", bad)
		}
	}
	if s := (Spec{Kind: RDP, Port: 3389}).String(); s != "rdp" {
		t.Errorf("Standardport mitgeschrieben: %q", s)
	}
}

func fakeEnv(goos string, have ...string) env {
	return env{goos: goos,
		look: func(n string) (string, error) {
			for _, h := range have {
				if h == n {
					return "/usr/bin/" + n, nil
				}
			}
			return "", errors.New("nicht da")
		},
		exists: func(p string) bool {
			for _, h := range have {
				if h == p {
					return true
				}
			}
			return false
		},
		getenv: func(k string) string {
			if k == "ProgramFiles" {
				return `C:\Program Files`
			}
			return ""
		}}
}

func TestPlans(t *testing.T) {
	tun := Target{Kind: RDP, Host: "127.0.0.2", Port: 50123, User: `FIRMA\admin`, Title: "Win Server", Tunneled: true}
	p, err := makePlan(fakeEnv("windows"), tun)
	if err != nil || p.argv[0] != "mstsc.exe" || p.argv[1] != placeholder {
		t.Fatalf("Windows RDP: %+v %v", p, err)
	}
	for _, w := range []string{"full address:s:127.0.0.2:50123", `username:s:FIRMA\admin`, "authentication level:i:2"} {
		if !strings.Contains(p.rdpFile, w) {
			t.Errorf(".rdp ohne %q:\n%s", w, p.rdpFile)
		}
	}
	if p, _ := makePlan(fakeEnv("darwin"), tun); p.argv[0] != "open" || !p.wait || p.rdpFile == "" {
		t.Errorf("Mac RDP: %+v", p)
	}
	p, _ = makePlan(fakeEnv("linux", "xfreerdp", "xdg-open"), tun)
	if j := strings.Join(p.argv, " "); !strings.Contains(j, "/v:127.0.0.2:50123") || !strings.Contains(j, "/cert:ignore") || !strings.Contains(j, `/u:FIRMA\admin`) {
		t.Errorf("Linux FreeRDP: %s", j)
	}
	if p, _ := makePlan(fakeEnv("linux", "remmina", "xfreerdp"), tun); !strings.HasSuffix(p.argv[0], "remmina") {
		t.Errorf("Remmina zuerst (fragt das Passwort im Fenster): %v", p.argv)
	}
	if _, err := makePlan(fakeEnv("linux"), tun); !errors.As(err, new(ErrNoClient)) {
		t.Errorf("ohne Programm: %v", err)
	}

	vnc := Target{Kind: VNC, Host: "127.0.0.1", Port: 40000}
	if p, _ := makePlan(fakeEnv("darwin"), vnc); strings.Join(p.argv, " ") != "open vnc://127.0.0.1:40000" {
		t.Errorf("Mac VNC: %v", p.argv)
	}
	if p, _ := makePlan(fakeEnv("linux", "vncviewer"), vnc); p.argv[1] != "127.0.0.1::40000" {
		t.Errorf("TigerVNC braucht host::port: %v", p.argv)
	}
	rv := `C:\Program Files\RealVNC\VNC Viewer\vncviewer.exe`
	if p, err := makePlan(fakeEnv("windows", rv), vnc); err != nil || p.argv[0] != rv {
		t.Errorf("Windows RealVNC: %v %v", p.argv, err)
	}
	if _, err := makePlan(fakeEnv("windows"), vnc); !errors.As(err, new(ErrNoClient)) {
		t.Errorf("Windows ohne VNC: %v", err)
	}
	if u := userAt(`a@b\c`); u != "a%40b%5Cc@" {
		t.Errorf("userAt: %q", u)
	}
}
