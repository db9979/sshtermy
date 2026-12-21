package ui

import (
	"testing"

	"github.com/db9979/sshtermy/internal/domain"
)

// Neu aufgesetzter Rechner: das Profil mit seinem Namen kommt zurück.
func TestRestoreOwnProfile(t *testing.T) {
	a := dangerApp(t)
	dn := deviceName
	defer func() { deviceName = dn }()
	deviceName = func() string { return "pc" }
	_ = a.st.Update(func(d *domain.Data) {
		d.Profiles = map[string]domain.MachineProfile{"pc": {OS: domain.ThisOS(),
			Settings:  domain.LocalSettings{KeysHere: map[string]string{"goal": "f19"}, PanelDock: "rechts"},
			LocalKeys: map[string]string{"c1": "/keys/id"}}}
	})
	a.restoreOwnProfile(false)
	if a.st.Settings().PanelDock != "" {
		t.Fatal("ohne ersten Abgleich übernommen")
	}
	a.restoreOwnProfile(true)
	d, _, _ := a.st.Snapshot()
	if d.Settings.PanelDock != "rechts" || d.Settings.KeysHere["goal"] != "f19" || d.LocalKeys["c1"] != "/keys/id" {
		t.Fatalf("%+v %+v", d.Settings.LocalPart(), d.LocalKeys)
	}
	// eigenes Profil ändert sich nur bei neuem Inhalt
	p1 := a.ownProfile(d)
	p2 := a.ownProfile(d)
	if !p1.At.Equal(p2.At) || p1.Settings.PanelDock != "rechts" {
		t.Fatalf("%v %v", p1.At, p2.At)
	}
}

// Profil eines anderen Rechners: ohne Key-Pfade und Schnittstellen.
func TestApplyOtherProfile(t *testing.T) {
	a := dangerApp(t)
	a.applyProfile(domain.MachineProfile{
		Settings:  domain.LocalSettings{Editor: "code"},
		ConnHere:  map[string]domain.ConnHere{"c1": {LocalShell: "zsh", SerialPort: "/dev/ttyUSB0"}, "c2": {SerialPort: "COM3"}},
		LocalKeys: map[string]string{"c1": "/x"},
	}, false)
	d, _, _ := a.st.Snapshot()
	if d.Settings.Editor != "code" || d.ConnHere["c1"].LocalShell != "zsh" || d.ConnHere["c1"].SerialPort != "" || len(d.LocalKeys) != 0 {
		t.Fatalf("%+v %+v", d.ConnHere, d.LocalKeys)
	}
	if _, ok := d.ConnHere["c2"]; ok {
		t.Fatal("leerer Eintrag übernommen")
	}
}
