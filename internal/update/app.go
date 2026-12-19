package update

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/version"
)

// Mac-App: ganze .app tauschen statt nur der Programmdatei.
//
// Früher tauschte das Update auch in sshTermy.app nur Contents/MacOS/sshtermy
// und legte .old/.pending daneben. Damit stimmte die Signatur der App nicht
// mehr (Programm, Info.plist und versiegelte Dateien passen nicht zusammen),
// und macOS ordnete die App für „Lokales Netzwerk“ (Datenschutz) nicht mehr
// sicher zu: Verbindungen ins eigene Netz scheiterten dann zeitweise mit „no
// route to host“. Jetzt kommt die fertig signierte App aus dem Release
// (sshtermy_macos_app.zip, in checksums.txt) und ersetzt die alte als
// Ganzes. Alte Stände und Merker liegen versteckt neben der App, nie darin.

// AppAsset: Release-Datei mit der signierten Mac-App.
const AppAsset = "sshtermy_macos_app.zip"

// windowed: läuft sshTermy im eigenen Fenster (nicht im Terminal)?
var windowed bool

// SetWindowed: main meldet, ob sshTermy im eigenen Fenster läuft.
func SetWindowed(w bool) { windowed = w }

// goos: Variable für Tests.
var goos = runtime.GOOS

// appBundleOf: Pfad der .app, wenn exe deren Programmdatei ist, sonst "".
func appBundleOf(exe, osName string) string {
	if osName != "darwin" {
		return ""
	}
	macos := filepath.Dir(exe)
	contents := filepath.Dir(macos)
	app := filepath.Dir(contents)
	if filepath.Base(exe) != "sshtermy" || filepath.Base(macos) != "MacOS" || filepath.Base(contents) != "Contents" || !strings.HasSuffix(app, ".app") {
		return ""
	}
	return app
}

// AppBundle: Läuft sshTermy als Mac-App? Dann der Pfad der .app, sonst "".
func AppBundle() string {
	exe, err := Executable()
	if err != nil {
		return ""
	}
	return appBundleOf(exe, goos)
}

// target: was ein Update austauscht, die Programmdatei oder die ganze App.
func target() (string, error) {
	exe, err := Executable()
	if err != nil {
		return "", err
	}
	if app := appBundleOf(exe, goos); app != "" {
		return app, nil
	}
	return exe, nil
}

// statePath: Merker und alte Stände neben dem Ziel. Bei einer App versteckt
// neben ihr (.sshTermy.app.pending), damit nichts in der versiegelten App
// landet und im Programme-Ordner nichts herumliegt.
func statePath(p, suffix string) string {
	if strings.HasSuffix(p, ".app") {
		return filepath.Join(filepath.Dir(p), "."+filepath.Base(p)+suffix)
	}
	return p + suffix
}

// applyApp lädt die signierte App aus dem Release und ersetzt die laufende.
func applyApp(ctx context.Context, rel *Release, app string) error {
	if _, ok := rel.assets[AppAsset]; !ok {
		// Release ohne App (gibt es nur vor Dezember 2026): wie früher.
		bin, err := FetchAsset(ctx, rel, AssetName())
		if err != nil {
			return err
		}
		return replaceSelf(bin, rel.Version)
	}
	z, err := FetchAsset(ctx, rel, AppAsset)
	if err != nil {
		return err
	}
	return installApp(z, app, rel.Version)
}

// installApp packt die App neben der laufenden aus, prüft sie und tauscht.
func installApp(z []byte, app, ver string) error {
	stage := statePath(app, ".new")
	_ = os.RemoveAll(stage)
	if err := unzipTo(z, stage); err != nil {
		os.RemoveAll(stage)
		return fmt.Errorf(i18n.T("update: keine Schreibrechte im Programmordner: %w"), err)
	}
	defer os.RemoveAll(stage)
	src, err := findApp(stage)
	if err != nil {
		return err
	}
	if err := selfTest(filepath.Join(src, "Contents", "MacOS", "sshtermy"), ver); err != nil {
		return err
	}
	return swapIn(app, src, ver)
}

// findApp: die eine .app im ausgepackten Ordner.
func findApp(dir string) (string, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	for _, e := range ents {
		if e.IsDir() && strings.HasSuffix(e.Name(), ".app") {
			return filepath.Join(dir, e.Name()), nil
		}
	}
	return "", errors.New(i18n.T("update: im Download steckt keine Mac-App"))
}

// unzipTo packt z nach dir aus: Rechte (ausführbar) und symbolische Links
// bleiben erhalten, Pfade außerhalb von dir werden abgelehnt.
func unzipTo(z []byte, dir string) error {
	r, err := zip.NewReader(bytes.NewReader(z), int64(len(z)))
	if err != nil {
		return err
	}
	root, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	for _, f := range r.File {
		p := filepath.Join(root, filepath.FromSlash(f.Name))
		if p != root && !strings.HasPrefix(p, root+string(filepath.Separator)) {
			return fmt.Errorf("update: Pfad %q im Archiv abgelehnt", f.Name)
		}
		mode := f.Mode()
		switch {
		case mode.IsDir():
			if err := os.MkdirAll(p, 0o755); err != nil {
				return err
			}
			continue
		case mode&os.ModeSymlink != 0:
			rc, err := f.Open()
			if err != nil {
				return err
			}
			t, err := io.ReadAll(io.LimitReader(rc, 4096))
			rc.Close()
			if err != nil {
				return err
			}
			to := string(t)
			if filepath.IsAbs(to) || !strings.HasPrefix(filepath.Join(filepath.Dir(p), to), root+string(filepath.Separator)) {
				return fmt.Errorf("update: Verweis %q im Archiv abgelehnt", f.Name)
			}
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return err
			}
			if err := os.Symlink(to, p); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		perm := os.FileMode(0o644)
		if mode&0o111 != 0 {
			perm = 0o755
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(out, io.LimitReader(rc, 400<<20))
		rc.Close()
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// swapIn ersetzt dst (Datei oder App-Ordner) durch src. Der alte Stand
// bleibt als .old liegen, bis die neue Version einmal sauber lief (guard.go).
func swapIn(dst, src, ver string) error {
	old := statePath(dst, ".old")
	if err := os.RemoveAll(old); err != nil {
		// Unter Windows läuft die .old evtl. noch (der Elternprozess eines
		// früheren Neustarts wartet darin). Dann eben ein eigener Name.
		old = uniqueOld(dst)
	}
	if err := os.Rename(dst, old); err != nil {
		os.RemoveAll(src)
		return err
	}
	if err := os.Rename(src, dst); err != nil {
		_ = os.Rename(old, dst) // zurückrollen
		return err
	}
	writeJSON(pendingPath(dst), pendingInfo{Version: ver, From: version.Version, Old: old})
	_ = os.Remove(skipPath(dst))
	return nil
}

// uniqueOld: eigener Name für einen alten Stand (räumt Cleanup weg).
func uniqueOld(dst string) string {
	return statePath(dst, fmt.Sprintf(".%d.old", nowNano()))
}

func nowNano() int64 { return now().UnixNano() }

// cleanupApp: Reste früherer Updates, die noch in der App liegen (bis
// v1.0.46x tauschte das Update nur die Programmdatei), und ein liegen
// gebliebener Auspack-Ordner.
func cleanupApp(app string) {
	_ = os.RemoveAll(statePath(app, ".new"))
	macos := filepath.Join(app, "Contents", "MacOS")
	ents, err := os.ReadDir(macos)
	if err != nil {
		return
	}
	for _, e := range ents {
		n := e.Name()
		if e.IsDir() || !strings.HasPrefix(n, "sshtermy.") {
			continue
		}
		if strings.HasSuffix(n, ".old") || n == "sshtermy.new" || n == "sshtermy.pending" || n == "sshtermy.skip" {
			_ = os.Remove(filepath.Join(macos, n))
		}
	}
}
