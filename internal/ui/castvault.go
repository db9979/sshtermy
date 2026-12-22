package ui

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/store"
)

// Aufnahmen (.cast) enthalten alles, was auf dem Bildschirm stand, auch
// Konfigurationen und Ausgaben mit Geheimnissen. Seit Dezember 2026 legt
// sshTermy sie verschlüsselt im Datenordner ab (aufnahmen/*.cast.sta, mit
// dem Datenschlüssel versiegelt, aad = Dateiname). Als Klartext-.cast im
// Download-Ordner landen sie nur, wenn man sie im Player mit x exportiert.
// Ältere .cast-Dateien im Download-Ordner spielt der Player weiter ab.

const castSealedExt = ".sta"

func castDir(st *store.Store) string { return filepath.Join(st.Dir, "aufnahmen") }

// saveCast speichert eine Aufnahme verschlüsselt (name: sshtermy-….cast).
func saveCast(st *store.Store, name string, data []byte) (string, error) {
	if err := os.MkdirAll(castDir(st), 0o700); err != nil {
		return "", err
	}
	p := filepath.Join(castDir(st), name+castSealedExt)
	return p, st.WriteSealed(p, name, data)
}

// loadCastFile liest eine Aufnahme, verschlüsselt oder als Klartext.
func loadCastFile(st *store.Store, path string) ([]byte, error) {
	if strings.HasSuffix(path, ".cast"+castSealedExt) {
		return st.ReadSealed(path, strings.TrimSuffix(filepath.Base(path), castSealedExt))
	}
	return os.ReadFile(path)
}

type castFile struct {
	path, name string // name: sshtermy-….cast
	mod        time.Time
	size       int64
	sealed     bool
}

// castFiles: verschlüsselte Aufnahmen und .cast-Dateien im Download-Ordner,
// neueste zuerst. pattern begrenzt die Klartext-Dateien (z. B. "sshtermy-*.cast").
func castFiles(st *store.Store, pattern string) []castFile {
	var out []castFile
	seen := map[string]bool{}
	add := func(glob string, sealed bool) {
		ms, _ := filepath.Glob(glob)
		for _, p := range ms {
			fi, err := os.Stat(p)
			if err != nil || fi.IsDir() {
				continue
			}
			name := strings.TrimSuffix(filepath.Base(p), castSealedExt)
			if seen[name] {
				continue
			}
			seen[name] = true
			out = append(out, castFile{path: p, name: name, mod: fi.ModTime(), size: fi.Size(), sealed: sealed})
		}
	}
	if st != nil && st.Dir != "" {
		add(filepath.Join(castDir(st), "*.cast"+castSealedExt), true)
	}
	add(filepath.Join(exportDir(), pattern), false)
	sort.Slice(out, func(i, j int) bool { return out[i].mod.After(out[j].mod) })
	return out
}

// exportCast legt eine Klartext-Kopie in den Download-Ordner (nie überschreiben).
func exportCast(name string, data []byte) (string, error) {
	base := strings.TrimSuffix(filepath.Base(name), castSealedExt)
	if !strings.HasSuffix(base, ".cast") {
		base += ".cast"
	}
	stem := strings.TrimSuffix(base, ".cast")
	for i := 0; ; i++ {
		p := filepath.Join(exportDir(), base)
		if i > 0 {
			p = filepath.Join(exportDir(), stem+"-"+itoa(i)+".cast")
		}
		f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if os.IsExist(err) && i < 99 {
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = f.Write(data)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		return p, err
	}
}
