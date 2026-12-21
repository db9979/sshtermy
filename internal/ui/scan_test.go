package ui

import (
	"testing"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/netscan"
)

func TestScanConnection(t *testing.T) {
	c := scanConnection(netscan.Host{IP: "10.0.0.5", Port: 22, Name: "sw-core.lan", Network: true}, "admin", domain.AuthAgent, "", "Switches")
	if c.Alias != "sw-core" || c.Host != "10.0.0.5" || c.Device != domain.DeviceNetwork || c.Group != "Switches" || c.Username != "admin" {
		t.Fatalf("%+v", c)
	}
	c = scanConnection(netscan.Host{IP: "10.0.0.6", Port: 2222}, "root", domain.AuthKeyFile, "~/.ssh/id_ed25519", "")
	if c.Alias != "10.0.0.6" || c.Port != 2222 || c.Device != domain.DeviceAuto || c.KeyPath != "~/.ssh/id_ed25519" {
		t.Fatalf("%+v", c)
	}
	if !ipLess("10.0.0.9", "10.0.0.10") || ipLess("10.0.1.1", "10.0.0.200") {
		t.Fatal("ipLess sortiert falsch")
	}
}

func TestScanKnownSkipsSaved(t *testing.T) {
	known := map[string]string{
		hostKey("10.0.0.5", 22):  "web",
		hostKey("sw-core", 22):   "core",
		hostKey("nas.lan", 2222): "nas",
		hostKey("10.0.0.9", 23):  "alt-telnet",
	}
	for _, tc := range []struct {
		h    netscan.Host
		want string
	}{
		{netscan.Host{IP: "10.0.0.5", Port: 22}, "web"},
		{netscan.Host{IP: "10.0.0.7", Port: 22, Name: "SW-Core.lan."}, "core"},
		{netscan.Host{IP: "10.0.0.8", Port: 2222, Name: "nas.lan"}, "nas"},
		{netscan.Host{IP: "10.0.0.9", Port: 22}, ""},
		{netscan.Host{IP: "10.0.0.5", Port: 2222}, ""},
	} {
		got, ok := scanKnown(known, tc.h)
		if got != tc.want || ok != (tc.want != "") {
			t.Errorf("%+v: %q %v, will %q", tc.h, got, ok, tc.want)
		}
	}
	if p := scanPort(domain.Connection{Protocol: domain.ProtoTelnet}); p != 23 {
		t.Fatal(p)
	}
}

func TestScanFoundSkipsKnown(t *testing.T) {
	a := &App{scan: &scanState{seq: 1, picked: map[string]bool{}, known: map[string]string{hostKey("10.0.0.5", 22): "web"}}}
	a.scanMsg(scanFoundMsg{1, netscan.Host{IP: "10.0.0.5", Port: 22}})
	a.scanMsg(scanFoundMsg{1, netscan.Host{IP: "10.0.0.6", Port: 22}})
	a.scanMsg(scanSkipMsg{1, "web"})
	if len(a.scan.hosts) != 1 || a.scan.hosts[0].IP != "10.0.0.6" || !a.scan.picked[hostKey("10.0.0.6", 22)] || len(a.scan.skipped) != 1 {
		t.Fatalf("%+v", a.scan)
	}
}
