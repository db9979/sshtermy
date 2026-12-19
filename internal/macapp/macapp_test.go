package macapp

import (
	"bytes"
	"debug/macho"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestPlistVersion(t *testing.T) {
	p := Plist("1.0.451")
	if v := PlistVersion(p); v != "1.0.451" {
		t.Fatalf("Version = %q", v)
	}
	for _, want := range []string{"<string>sshtermy</string>", BundleID, "NSHighResolutionCapable", "NSLocalNetworkUsageDescription"} {
		if !bytes.Contains(p, []byte(want)) {
			t.Errorf("Info.plist ohne %q", want)
		}
	}
	if PlistVersion([]byte("<plist/>")) != "" {
		t.Error("Version aus leerer plist")
	}
}

// Eine echte Universal-Datei aus zwei Mach-O-Dateien: debug/macho liest
// beide Teile wieder.
func TestFat(t *testing.T) {
	if testing.Short() {
		t.Skip("baut zwei Programme")
	}
	d := t.TempDir()
	src := filepath.Join(d, "main.go")
	if err := os.WriteFile(src, []byte("package main\nfunc main(){}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var thins [][]byte
	for _, arch := range []string{"amd64", "arm64"} {
		out := filepath.Join(d, arch)
		if err := goBuild(src, out, arch); err != nil {
			t.Skip("go build nicht möglich: ", err)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		thins = append(thins, b)
	}
	var buf bytes.Buffer
	if err := Fat(&buf, thins...); err != nil {
		t.Fatal(err)
	}
	f, err := macho.NewFatFile(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if len(f.Arches) != 2 || f.Arches[0].Cpu != macho.CpuAmd64 || f.Arches[1].Cpu != macho.CpuArm64 {
		t.Fatalf("Teile: %+v", f.Arches)
	}
	if f.Arches[1].Offset%(1<<14) != 0 {
		t.Errorf("arm64 nicht auf 16 KiB ausgerichtet: %d", f.Arches[1].Offset)
	}
	if runtime.GOOS == "darwin" {
		// Auf dem Mac: Die Universal-Datei muss wirklich starten.
		exe := filepath.Join(d, "universal")
		if err := os.WriteFile(exe, buf.Bytes(), 0o755); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command(exe).CombinedOutput(); err != nil {
			t.Fatalf("Universal-Datei startet nicht: %v %s", err, out)
		}
		if out, err := exec.Command("lipo", "-info", exe).CombinedOutput(); err == nil && !strings.Contains(string(out), "arm64") {
			t.Errorf("lipo: %s", out)
		}
	}
	if err := Fat(&buf, []byte("kein mach-o")); err == nil {
		t.Error("Unsinn angenommen")
	}
}

func TestBuildDetectRefresh(t *testing.T) {
	d := t.TempDir()
	app, err := Build(d, "1.0.1", []byte("BIN"), []byte("ICNS"))
	if err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(app, "Contents", "MacOS", Executable)
	lay, c := Detect(exe)
	if lay != Current || c != filepath.Join(app, "Contents") {
		t.Fatalf("Detect = %v %q", lay, c)
	}
	if Refresh(c, "1.0.1", []byte("ICNS")) {
		t.Error("nichts geändert, trotzdem Änderung gemeldet")
	}
	if !Refresh(c, "1.0.2", []byte("ICNS")) {
		t.Error("neue Version nicht eingetragen")
	}
	b, _ := os.ReadFile(filepath.Join(c, "Info.plist"))
	if PlistVersion(b) != "1.0.2" {
		t.Errorf("Info.plist: %s", b)
	}
	if l, _ := Detect("/usr/local/bin/sshtermy"); l != NoApp {
		t.Error("Programm ohne App erkannt")
	}
}

// Alte App von install.sh: Skript in MacOS, Programm in Resources.
func TestMigrate(t *testing.T) {
	d := t.TempDir()
	c := filepath.Join(d, "sshTermy.app", "Contents")
	for _, sub := range []string{"MacOS", "Resources"} {
		if err := os.MkdirAll(filepath.Join(c, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	script := filepath.Join(c, "MacOS", "sshTermy")
	_ = os.WriteFile(script, []byte("#!/bin/sh\nexec x -window\n"), 0o755)
	_ = os.WriteFile(filepath.Join(c, "Info.plist"), []byte("<plist><dict><key>CFBundleExecutable</key><string>sshTermy</string></dict></plist>"), 0o644)
	old := filepath.Join(c, "Resources", "sshtermy")
	_ = os.WriteFile(old, []byte("PROGRAMM"), 0o755)
	link := filepath.Join(d, "sshtermy-link")
	if runtime.GOOS != "windows" {
		_ = os.Symlink(old, link)
	}

	got, err := Migrate(old, "1.0.9", []byte("ICNS"))
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(c, "MacOS", Executable); got != want {
		t.Fatalf("neuer Pfad %q, will %q", got, want)
	}
	if b, _ := os.ReadFile(got); string(b) != "PROGRAMM" {
		t.Errorf("Programm: %q", b)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Error("Programm liegt noch unter Resources")
	}
	entries, _ := os.ReadDir(filepath.Join(c, "MacOS"))
	if len(entries) != 1 {
		t.Errorf("MacOS enthält %d Einträge (Skript noch da?)", len(entries))
	}
	b, _ := os.ReadFile(filepath.Join(c, "Info.plist"))
	if !strings.Contains(string(b), "<string>sshtermy</string>") || PlistVersion(b) != "1.0.9" {
		t.Errorf("Info.plist: %s", b)
	}
	if runtime.GOOS != "windows" {
		FixLink(link, old, got)
		if tgt, _ := os.Readlink(link); tgt != got {
			t.Errorf("Befehl zeigt auf %q", tgt)
		}
	}
	if _, err := Migrate(got, "1.0.9", nil); err == nil {
		t.Error("neuer Aufbau ein zweites Mal umgezogen")
	}
}

// Signierte App aus dem Release: Refresh fasst nichts an (Signatur bliebe
// sonst nicht gültig, macOS ordnet die App dann nicht mehr sicher zu).
func TestRefreshLeavesSignedApp(t *testing.T) {
	app, err := Build(t.TempDir(), "1.0.1", []byte("bin"), []byte("ICNS"))
	if err != nil {
		t.Fatal(err)
	}
	c := filepath.Join(app, "Contents")
	if err := os.MkdirAll(filepath.Join(c, "_CodeSignature"), 0o755); err != nil {
		t.Fatal(err)
	}
	if Refresh(c, "1.0.2", []byte("ANDERS")) {
		t.Fatal("signierte App verändert")
	}
	if b, _ := os.ReadFile(filepath.Join(c, "Info.plist")); PlistVersion(b) != "1.0.1" {
		t.Fatal("Info.plist geändert")
	}
}
