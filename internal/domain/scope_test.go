package domain

import "testing"

func TestKeysNowLayers(t *testing.T) {
	old := ThisOS
	defer func() { ThisOS = old }()
	ThisOS = func() string { return "darwin" }
	s := Settings{
		Keys:     map[string]string{"goal": "ctrl+g", "tabs": "alt+t"},
		KeysOS:   map[string]map[string]string{"darwin": {"tabs": "ctrl+t", "palette": "f2"}, "windows": {"goal": "f8"}},
		KeysHere: map[string]string{"palette": "f3"},
	}
	k := s.KeysNow()
	if k["goal"] != "ctrl+g" || k["tabs"] != "ctrl+t" || k["palette"] != "f3" {
		t.Fatalf("%v", k)
	}
	s.EditorOS = map[string]string{"darwin": "code", "windows": "notepad++"}
	if s.EditorNow() != "code" {
		t.Fatal(s.EditorNow())
	}
	s.Editor = "subl"
	if s.EditorNow() != "subl" {
		t.Fatal(s.EditorNow())
	}
	if osKey("freebsd") != "linux" || OSLabel("darwin") != "macOS" {
		t.Fatal("osKey/OSLabel")
	}
}

// Rechnerprofil: Key-Pfad-ähnliches (Ordner, Syslog) nur für denselben
// Rechner, Audit wird nie abgeschaltet.
func TestApplyLocal(t *testing.T) {
	src := Settings{Editor: "code", FileMarks: []string{"/x"}, SyslogPort: 5514, PanelDock: "rechts", Audit: false}
	var dst Settings
	dst.Audit = true
	dst.ApplyLocal(src.LocalPart(), false)
	if dst.Editor != "code" || dst.PanelDock != "rechts" || dst.FileMarks != nil || dst.SyslogPort != 0 || !dst.Audit {
		t.Fatalf("%+v", dst)
	}
	dst.ApplyLocal(src.LocalPart(), true)
	if len(dst.FileMarks) != 1 || dst.SyslogPort != 5514 {
		t.Fatalf("%+v", dst)
	}
}
