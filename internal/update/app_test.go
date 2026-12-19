package update

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/db9979/sshtermy/internal/version"
)

func TestAppBundleOf(t *testing.T) {
	for _, c := range []struct{ exe, os, want string }{
		{"/Applications/sshTermy.app/Contents/MacOS/sshtermy", "darwin", "/Applications/sshTermy.app"},
		{"/Applications/sshTermy.app/Contents/MacOS/sshtermy", "linux", ""},
		{"/Applications/sshTermy.app/Contents/MacOS/sshtermy.new", "darwin", ""},
		{"/Applications/sshTermy.app/Contents/Resources/sshtermy", "darwin", ""},
		{"/usr/local/bin/sshtermy", "darwin", ""},
	} {
		want := c.want
		if want != "" {
			want = filepath.FromSlash(want)
		}
		if got := appBundleOf(filepath.FromSlash(c.exe), c.os); got != want {
			t.Errorf("appBundleOf(%q, %s) = %q, want %q", c.exe, c.os, got, want)
		}
	}
}

func TestStatePath(t *testing.T) {
	if got := statePath(filepath.FromSlash("/Applications/sshTermy.app"), ".pending"); got != filepath.FromSlash("/Applications/.sshTermy.app.pending") {
		t.Errorf("App: %s", got)
	}
	if got := statePath("/opt/sshtermy", ".pending"); got != "/opt/sshtermy.pending" {
		t.Errorf("Datei: %s", got)
	}
}

// appZip: App wie im Release (sshTermy.app/Contents/…), Programm mit text.
func appZip(t *testing.T, text string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name string, mode os.FileMode, body string) {
		h := &zip.FileHeader{Name: name, Method: zip.Deflate}
		h.SetMode(mode)
		w, err := zw.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(body))
	}
	add("sshTermy.app/Contents/Info.plist", 0o644, "<plist>"+text+"</plist>")
	add("sshTermy.app/Contents/MacOS/sshtermy", 0o755, text)
	add("sshTermy.app/Contents/_CodeSignature/CodeResources", 0o644, "sig")
	add("sshTermy.app/Contents/Resources/link", os.ModeSymlink|0o777, "../Info.plist")
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// fakeApp: installierte Mac-App mit Programm "alt" und Resten des früheren
// Updates (nur Programmdatei getauscht) in Contents/MacOS.
func fakeApp(t *testing.T, ver string) (app, exe string) {
	t.Helper()
	app = filepath.Join(t.TempDir(), "sshTermy.app")
	exe = filepath.Join(app, "Contents", "MacOS", "sshtermy")
	if err := os.MkdirAll(filepath.Dir(exe), 0o755); err != nil {
		t.Fatal(err)
	}
	for n, b := range map[string]string{"sshtermy": "alt", "sshtermy.old": "älter", "sshtermy.pending": "{}"} {
		if err := os.WriteFile(filepath.Join(filepath.Dir(exe), n), []byte(b), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	oldExe, oldVer, oldKey, oldTest, oldRestart, oldOS := exePath, version.Version, version.UpdatePubKey, selfTest, restart, goos
	exePath, version.Version, goos = exe, ver, "darwin"
	selfTest = func(string, string) error { return nil }
	t.Cleanup(func() {
		exePath, version.Version, version.UpdatePubKey, selfTest, restart, goos = oldExe, oldVer, oldKey, oldTest, oldRestart, oldOS
	})
	return app, exe
}

func TestApplyReplacesWholeApp(t *testing.T) {
	app, exe := fakeApp(t, "1.0.1")
	z := appZip(t, "neu")
	h := sha256.Sum256(z)
	thin := sha256.Sum256([]byte("dünn"))
	sums := SumsVersionLine("1.0.2") + "\n" + hex.EncodeToString(thin[:]) + "  " + AssetName() + "\n" + hex.EncodeToString(h[:]) + "  " + AppAsset + "\n"
	rel := fakeRelease(t, "1.0.2", []byte("dünn"), sums, true)
	// Das Zip kommt vom selben Testserver wie die Prüfsummen.
	rel.assets[AppAsset] = []string{strings.TrimSuffix(rel.assets["checksums.txt"][0], "/sums") + "/app"}
	appFile = z
	t.Cleanup(func() { appFile = nil })

	var tested string
	selfTest = func(p, v string) error { tested = p; return nil }
	if err := Apply(context.Background(), rel); err != nil {
		t.Fatal(err)
	}
	if content(t, exe) != "neu" || !strings.Contains(content(t, filepath.Join(app, "Contents", "Info.plist")), "neu") {
		t.Fatal("App nicht als Ganzes getauscht")
	}
	if !strings.HasSuffix(tested, filepath.Join("Contents", "MacOS", "sshtermy")) || !strings.Contains(tested, ".sshTermy.app.new") {
		t.Fatalf("Selbsttest lief auf %q", tested)
	}
	if st, err := os.Stat(exe); err != nil || (runtime.GOOS != "windows" && st.Mode().Perm()&0o100 == 0) {
		t.Fatal("Programm nicht ausführbar")
	}
	if l, err := os.Readlink(filepath.Join(app, "Contents", "Resources", "link")); err != nil || filepath.ToSlash(l) != "../Info.plist" {
		t.Fatalf("Verweis: %q %v", l, err)
	}
	old := statePath(app, ".old")
	if content(t, filepath.Join(old, "Contents", "MacOS", "sshtermy")) != "alt" {
		t.Fatal("alte App fehlt")
	}
	var p pendingInfo
	if !readJSON(pendingPath(app), &p) || p.Version != "1.0.2" || p.Old != old {
		t.Fatalf("Merker: %+v", p)
	}
	ents, _ := os.ReadDir(filepath.Join(app, "Contents", "MacOS"))
	if len(ents) != 1 {
		t.Fatalf("in der neuen App liegt mehr als das Programm: %v", ents)
	}
	if _, err := os.Stat(statePath(app, ".new")); err == nil {
		t.Fatal("Auspack-Ordner bleibt liegen")
	}

	// Bestätigt: alte App weg.
	version.Version = "1.0.2"
	Confirm()
	if _, err := os.Stat(old); err == nil {
		t.Fatal("alte App nach Bestätigung noch da")
	}
}

func TestAppRollback(t *testing.T) {
	app, exe := fakeApp(t, "1.0.1")
	if err := installApp(appZip(t, "neu"), app, "1.0.2"); err != nil {
		t.Fatal(err)
	}
	version.Version = "1.0.2"
	restarted := 0
	restart = func() error { restarted++; return nil }
	for i := 0; i < maxUnconfirmed; i++ {
		if Guard() {
			t.Fatal("zu früh zurückgenommen")
		}
	}
	if !Guard() || restarted != 1 {
		t.Fatal("kein Rückfall nach zwei Fehlstarts")
	}
	if content(t, exe) != "alt" || skipped() != "1.0.2" {
		t.Fatal("alte App nicht zurück")
	}
	// Die alten Reste in Contents/MacOS räumt der nächste Start weg.
	Cleanup()
	ents, _ := os.ReadDir(filepath.Join(app, "Contents", "MacOS"))
	if len(ents) != 1 {
		t.Fatalf("Reste in der App: %v", ents)
	}
	left, _ := os.ReadDir(filepath.Dir(app))
	for _, e := range left {
		if strings.HasSuffix(e.Name(), ".old") {
			t.Fatalf("alter Stand bleibt liegen: %s", e.Name())
		}
	}
}

func TestUnzipRejectsEscape(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("../böse")
	_, _ = w.Write([]byte("x"))
	_ = zw.Close()
	if err := unzipTo(buf.Bytes(), t.TempDir()); err == nil {
		t.Fatal("Pfad außerhalb angenommen")
	}
	buf.Reset()
	zw = zip.NewWriter(&buf)
	h := &zip.FileHeader{Name: "a/link"}
	h.SetMode(os.ModeSymlink | 0o777)
	w, _ = zw.CreateHeader(h)
	_, _ = w.Write([]byte("../../etc"))
	_ = zw.Close()
	if err := unzipTo(buf.Bytes(), t.TempDir()); err == nil {
		t.Fatal("Verweis nach außen angenommen")
	}
}
