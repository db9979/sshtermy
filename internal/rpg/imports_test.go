package rpg

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestImportBoundaries: Das Spiel bleibt in seinem Kasten. Kein Netz, keine
// Prozesse, kein Weg zu Sitzungen, Tresor, KI oder zur Oberfläche.
func TestImportBoundaries(t *testing.T) {
	banned := []string{
		"net", "net/http", "os/exec", "syscall", "unsafe", "plugin",
		"github.com/db9979/sshtermy/internal/sshx",
		"github.com/db9979/sshtermy/internal/telnet",
		"github.com/db9979/sshtermy/internal/psremote",
		"github.com/db9979/sshtermy/internal/localsh",
		"github.com/db9979/sshtermy/internal/serialx",
		"github.com/db9979/sshtermy/internal/store",
		"github.com/db9979/sshtermy/internal/vault",
		"github.com/db9979/sshtermy/internal/llm",
		"github.com/db9979/sshtermy/internal/agent",
		"github.com/db9979/sshtermy/internal/syncx",
		"github.com/db9979/sshtermy/internal/rpglink",
		"github.com/db9979/sshtermy/internal/ui",
	}
	files := 0
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		files++
		for _, im := range f.Imports {
			path, _ := strconv.Unquote(im.Path.Value)
			for _, b := range banned {
				if path == b || strings.HasPrefix(path, b+"/") {
					t.Errorf("%s importiert %s", p, path)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if files < 4 {
		t.Fatalf("nur %d Dateien geprüft", files)
	}
}
