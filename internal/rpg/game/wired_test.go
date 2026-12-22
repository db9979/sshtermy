package game

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// TestTalentsWired: jede Wirkung, die ein Talent verspricht, liest auch eine
// Regel. Früher waren 100 von 168 Talenten nur Text.
func TestTalentsWired(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	var src strings.Builder
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src.Write(b)
	}
	code, c := src.String(), content.Get()
	for _, x := range c.Talents {
		if x.Spell == "" && len(x.Effects) == 0 {
			t.Errorf("%s hat keine Wirkung", x.ID)
		}
		if x.Spell != "" {
			if sp, ok := c.Spell(x.Spell); !ok || sp.Talent != x.ID {
				t.Errorf("%s: Kniff %q fehlt oder gehört woanders hin", x.ID, x.Spell)
			}
		}
		for k := range x.Effects {
			if !strings.Contains(code, `"`+k+`"`) {
				t.Errorf("%s: keine Regel liest %q", x.ID, k)
			}
		}
	}
}
