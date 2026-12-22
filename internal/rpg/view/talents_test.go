package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Jedes Talent hat ein Bild und eine vollständige Beschreibung im Baum.
func TestTalentTree(t *testing.T) {
	c := content.Get()
	for _, cl := range c.Classes {
		g := lootGame()
		g.S.Hero.Class, g.S.Hero.Talents = cl.ID, nil
		g.S.UI.Screen = game.ScrTalents
		g.S.Hero.TalentPts = 3
		for tree := range 2 {
			for i := range talentSteps {
				g.S.UI.Tree, g.S.UI.Sel = tree, i
				x, ok := g.SelTalent()
				if !ok {
					t.Fatalf("%s: kein Talent %d/%d", cl.ID, tree, i)
				}
				if spriteLines(talentPic(x), rgb{}) == nil {
					t.Errorf("%s ohne Bild (%q)", x.ID, talentPic(x))
				}
				for _, size := range [][2]int{{132, 40}, {80, 24}} {
					out := ansi.Strip(Render(g, size[0], size[1], pal, Options{}))
					if !strings.Contains(out, x.Name.S()) {
						t.Errorf("%s fehlt bei %v", x.ID, size)
					}
					if size[0] < 100 {
						continue
					}
					words := strings.Fields(x.Desc.S())
					if last := words[len(words)-1]; !strings.Contains(out, last) {
						t.Errorf("%s: Beschreibung abgeschnitten", x.ID)
					}
					if x.Spell != "" && !strings.Contains(out, "“") {
						t.Errorf("%s: Kniff abgeschnitten\n%s", x.ID, out)
					}
				}
			}
		}
	}
}
