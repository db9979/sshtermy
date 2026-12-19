// Package macapp baut und pflegt sshTermy.app, die Mac-App: Info.plist,
// Universal-Programmdatei (arm64 + x86_64 in einer Datei) und den Umzug
// älterer Installationen auf den heutigen Aufbau.
//
// Aufbau der App:
//
//	sshTermy.app/Contents/Info.plist
//	sshTermy.app/Contents/MacOS/sshtermy        Programm (startet ohne Terminal im eigenen Fenster)
//	sshTermy.app/Contents/Resources/sshtermy.icns
//
// Früher (install.sh bis Dezember 2026) lag das Programm unter
// Contents/Resources/sshtermy, gestartet von einem Skript
// Contents/MacOS/sshTermy. macOS sah dann nicht die App, sondern ein
// Skript: kein richtiges Menü, kein sauberes Dock-Symbol. Migrate zieht so
// eine App beim nächsten Start um.
//
// Das Paket braucht keinen Mac und ist überall testbar; tools/macapp baut
// damit die App im Release unter Linux.
package macapp

import (
	"bytes"
	"debug/macho"
	"encoding/binary"
	"errors"
	"fmt"
	"html"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Feste Angaben der App.
const (
	BundleID   = "com.github.db9979.sshtermy"
	Executable = "sshtermy"
	AppName    = "sshTermy.app"
	MinMacOS   = "11.0"
)

// Plist: Info.plist für die angegebene Version.
func Plist(version string) []byte {
	v := html.EscapeString(version)
	return []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleName</key><string>sshTermy</string>
	<key>CFBundleDisplayName</key><string>sshTermy</string>
	<key>CFBundleIdentifier</key><string>` + BundleID + `</string>
	<key>CFBundleExecutable</key><string>` + Executable + `</string>
	<key>CFBundleIconFile</key><string>sshtermy</string>
	<key>CFBundlePackageType</key><string>APPL</string>
	<key>CFBundleInfoDictionaryVersion</key><string>6.0</string>
	<key>CFBundleShortVersionString</key><string>` + v + `</string>
	<key>CFBundleVersion</key><string>` + v + `</string>
	<key>CFBundleDevelopmentRegion</key><string>en</string>
	<key>CFBundleLocalizations</key><array><string>en</string><string>de</string></array>
	<key>LSApplicationCategoryType</key><string>public.app-category.developer-tools</string>
	<key>LSMinimumSystemVersion</key><string>` + MinMacOS + `</string>
	<key>NSHighResolutionCapable</key><true/>
	<key>NSSupportsAutomaticGraphicsSwitching</key><true/>
	<key>NSHumanReadableCopyright</key><string>MIT License · Idea: Dominik Bornhäußer</string>
	<key>NSLocalNetworkUsageDescription</key><string>sshTermy connects to servers, switches and other devices on your local network (SSH, Telnet, WinRM, network scan).</string>
</dict>
</plist>
`)
}

var versionRe = regexp.MustCompile(`(<key>(?:CFBundleShortVersionString|CFBundleVersion)</key>\s*<string>)[^<]*(</string>)`)

// PlistVersion: Version aus einer Info.plist ("" wenn keine).
func PlistVersion(b []byte) string {
	m := versionRe.FindSubmatch(b)
	if m == nil {
		return ""
	}
	s := string(m[0])
	s = s[strings.LastIndex(s, "<string>")+len("<string>"):]
	return strings.TrimSuffix(s, "</string>")
}

// Fat schreibt eine Universal-Programmdatei (wie lipo -create) aus
// einzelnen Mach-O-Dateien, z. B. darwin/arm64 und darwin/amd64.
func Fat(w io.Writer, thins ...[]byte) error {
	if len(thins) == 0 {
		return errors.New("macapp: keine Programmdatei")
	}
	type slice struct {
		cpu, sub uint32
		align    uint32
		data     []byte
	}
	var sl []slice
	for i, b := range thins {
		f, err := macho.NewFile(bytes.NewReader(b))
		if err != nil {
			return fmt.Errorf("macapp: Datei %d ist kein Mach-O: %w", i+1, err)
		}
		align := uint32(12) // 4 KiB
		if f.Cpu == macho.CpuArm64 {
			align = 14 // 16 KiB-Seiten
		}
		sl = append(sl, slice{uint32(f.Cpu), f.SubCpu, align, b})
		f.Close()
	}
	hdr := 8 + 20*len(sl)
	off := uint32(hdr)
	offs := make([]uint32, len(sl))
	for i, s := range sl {
		a := uint32(1) << s.align
		off = (off + a - 1) &^ (a - 1)
		offs[i] = off
		off += uint32(len(s.data))
	}
	var buf bytes.Buffer
	be := binary.BigEndian
	_ = binary.Write(&buf, be, uint32(macho.MagicFat))
	_ = binary.Write(&buf, be, uint32(len(sl)))
	for i, s := range sl {
		for _, v := range []uint32{s.cpu, s.sub, offs[i], uint32(len(s.data)), s.align} {
			_ = binary.Write(&buf, be, v)
		}
	}
	for i, s := range sl {
		if pad := int(offs[i]) - buf.Len(); pad > 0 {
			buf.Write(make([]byte, pad))
		}
		buf.Write(s.data)
	}
	_, err := w.Write(buf.Bytes())
	return err
}

// Build legt die App unter dir/sshTermy.app an. bin ist die (Universal-)
// Programmdatei, icns das Symbol.
func Build(dir, version string, bin, icns []byte) (string, error) {
	app := filepath.Join(dir, AppName)
	c := filepath.Join(app, "Contents")
	for _, d := range []string{filepath.Join(c, "MacOS"), filepath.Join(c, "Resources")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return "", err
		}
	}
	files := []struct {
		path string
		data []byte
		mode os.FileMode
	}{
		{filepath.Join(c, "Info.plist"), Plist(version), 0o644},
		{filepath.Join(c, "PkgInfo"), []byte("APPL????"), 0o644},
		{filepath.Join(c, "MacOS", Executable), bin, 0o755},
		{filepath.Join(c, "Resources", "sshtermy.icns"), icns, 0o644},
	}
	for _, f := range files {
		if err := os.WriteFile(f.path, f.data, f.mode); err != nil {
			return "", err
		}
	}
	return app, nil
}

// Layout: Wo liegt exe in einer App?
type Layout int

const (
	NoApp     Layout = iota // nicht in einer .app
	Current                 // Contents/MacOS/sshtermy
	OldScript               // Contents/Resources/sshtermy mit Starter-Skript
)

// Detect: Aufbau und Contents-Ordner der App, in der exe liegt.
func Detect(exe string) (Layout, string) {
	dir := filepath.Dir(exe)
	contents := filepath.Dir(dir)
	// nur die Programmdatei selbst, nicht etwa die Probe eines Updates
	// daneben (internal/update/guard.go)
	if filepath.Base(contents) != "Contents" || !strings.HasSuffix(filepath.Dir(contents), ".app") || !strings.EqualFold(filepath.Base(exe), Executable) {
		return NoApp, ""
	}
	switch filepath.Base(dir) {
	case "MacOS":
		return Current, contents
	case "Resources":
		return OldScript, contents
	}
	return NoApp, ""
}

// Refresh hält eine App im heutigen Aufbau aktuell, die nicht signiert ist
// (selbst gebaut, install.sh): Version in Info.plist und Symbol. Meldet, ob sich
// etwas geändert hat.
func Refresh(contents, version string, icns []byte) bool {
	// Signierte App aus dem Release (das Update tauscht sie als Ganzes):
	// nichts anfassen, jede Änderung bräche die Signatur, und macOS ordnet
	// die App dann z. B. für „Lokales Netzwerk“ nicht mehr sicher zu.
	if _, err := os.Stat(filepath.Join(contents, "_CodeSignature")); err == nil {
		return false
	}
	changed := false
	icon := filepath.Join(contents, "Resources", "sshtermy.icns")
	if old, err := os.ReadFile(icon); len(icns) > 0 && (err != nil || !bytes.Equal(old, icns)) {
		if os.MkdirAll(filepath.Dir(icon), 0o755) == nil && os.WriteFile(icon, icns, 0o644) == nil {
			changed = true
		}
	}
	plist := filepath.Join(contents, "Info.plist")
	b, err := os.ReadFile(plist)
	if version != "" && version != "dev" && (err != nil || PlistVersion(b) != version || !bytes.Contains(b, []byte("NSLocalNetworkUsageDescription"))) {
		if os.WriteFile(plist, Plist(version), 0o644) == nil {
			changed = true
		}
	}
	if changed { // Finder und Dock lesen die App neu
		now := time.Now()
		_ = os.Chtimes(filepath.Dir(contents), now, now)
	}
	return changed
}

// Migrate zieht eine App im alten Aufbau um: Programmdatei nach
// Contents/MacOS/sshtermy, Starter-Skript weg, neue Info.plist. Liefert den
// neuen Pfad der Programmdatei. Geht etwas schief, bleibt die App im alten
// Aufbau und startet weiter wie bisher.
func Migrate(exe, version string, icns []byte) (string, error) {
	lay, contents := Detect(exe)
	if lay != OldScript {
		return "", errors.New("macapp: kein alter Aufbau")
	}
	macos := filepath.Join(contents, "MacOS")
	if err := os.MkdirAll(macos, 0o755); err != nil {
		return "", err
	}
	dst := filepath.Join(macos, Executable)
	tmp := dst + ".new"
	if err := os.Rename(exe, tmp); err != nil {
		return "", err
	}
	// Starter-Skript: Contents/MacOS/sshTermy. Auf dem Mac (Groß/Klein egal)
	// ist das derselbe Name wie das Ziel, das Umbenennen ersetzt es also in
	// einem Schritt. Wo Groß/Klein zählt, bleibt es daneben stehen und geht
	// danach weg.
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Rename(tmp, exe) // zurück, alte App bleibt startfähig
		return "", err
	}
	entries, _ := os.ReadDir(macos)
	for _, e := range entries {
		n := e.Name()
		if n == Executable || !strings.EqualFold(n, Executable) {
			continue
		}
		p := filepath.Join(macos, n)
		if b, err := os.ReadFile(p); err == nil && bytes.HasPrefix(b, []byte("#!")) {
			_ = os.Remove(p)
		}
	}
	Refresh(contents, version, icns)
	return dst, nil
}

// FixLink: Zeigt der Befehl link (~/.local/bin/sshtermy) noch auf from,
// zeigt er danach auf to.
func FixLink(link, from, to string) {
	if t, err := os.Readlink(link); err == nil && t == from {
		tmp := link + ".new"
		_ = os.Remove(tmp)
		if os.Symlink(to, tmp) == nil {
			if os.Rename(tmp, link) != nil {
				_ = os.Remove(tmp)
			}
		}
	}
}
