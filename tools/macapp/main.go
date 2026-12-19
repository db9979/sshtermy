// macapp baut sshTermy.app (Universal: Apple Silicon + Intel) als Zip fürs
// Release, unter Linux, ohne Xcode:
//
//	go run ./tools/macapp -version 1.0.450 -icns assets/icon/sshtermy.icns \
//	    -out dist/sshtermy_macos_app.zip dist/sshtermy_darwin_arm64 dist/sshtermy_darwin_amd64
//
// Signieren (ad hoc oder mit Developer ID) und Notarisieren macht danach der
// Job „sign“ in .github/workflows/release.yml mit rcodesign.
package main

import (
	"archive/zip"
	"bytes"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/db9979/sshtermy/internal/macapp"
)

func main() {
	ver := flag.String("version", "", "Version (z. B. 1.0.450)")
	icns := flag.String("icns", "assets/icon/sshtermy.icns", "Mac-Icon")
	out := flag.String("out", "sshtermy_macos_app.zip", "Zip-Datei mit sshTermy.app")
	flag.Parse()
	if *ver == "" || flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "macapp: -version und mindestens eine darwin-Programmdatei angeben")
		os.Exit(2)
	}
	if err := run(*ver, *icns, *out, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "macapp:", err)
		os.Exit(1)
	}
}

func run(ver, icnsPath, out string, bins []string) error {
	var thins [][]byte
	for _, p := range bins {
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		thins = append(thins, b)
	}
	var fat bytes.Buffer
	if err := macapp.Fat(&fat, thins...); err != nil {
		return err
	}
	icns, err := os.ReadFile(icnsPath)
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "macapp")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	app, err := macapp.Build(tmp, ver, fat.Bytes(), icns)
	if err != nil {
		return err
	}
	if err := zipDir(app, out); err != nil {
		return err
	}
	fmt.Printf("%s: %s (%d Teile, %d MB)\n", out, macapp.AppName, len(thins), fat.Len()>>20)
	return nil
}

// zipDir packt dir (sshTermy.app) mit Unix-Rechten, damit das Programm
// nach dem Entpacken ausführbar ist.
func zipDir(dir, out string) error {
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(f)
	base := filepath.Dir(dir)
	stamp := time.Now().UTC()
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(base, p)
		info, err := d.Info()
		if err != nil {
			return err
		}
		h, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		h.Name = filepath.ToSlash(rel)
		h.Modified = stamp
		if d.IsDir() {
			h.Name += "/"
			_, err = zw.CreateHeader(h)
			return err
		}
		h.Method = zip.Deflate
		w, err := zw.CreateHeader(h)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		_, err = w.Write(b)
		return err
	})
	if cerr := zw.Close(); err == nil {
		err = cerr
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}
