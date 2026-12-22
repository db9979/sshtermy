package view

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Der Abgrund nach dem Sieg und die Salzgrade.

// moodName, moodText: Laune einer Ebene.
func moodName(m string) string {
	switch m {
	case game.MoodDark:
		return i18n.T("Finsternis")
	case game.MoodSalt:
		return i18n.T("Salzader")
	case game.MoodLead:
		return i18n.T("Heerlager")
	case game.MoodHush:
		return i18n.T("Stille")
	}
	return ""
}

func moodText(m string) string {
	switch m {
	case game.MoodDark:
		return i18n.T("Die Fackel reicht hier nur halb so weit.")
	case game.MoodSalt:
		return i18n.T("Die Truhe birgt viermal so viel Salz, aber mehr Gegner graben hier.")
	case game.MoodLead:
		return i18n.T("Anführer sammeln sich hier. Sie sind zäh und lassen mehr zurück.")
	case game.MoodHush:
		return i18n.T("Kaum ein Laut. Eine Gelegenheit zum Durchatmen.")
	}
	return ""
}

// abyssSide: Seitenspalte im Abgrund (Ort, Laune, nächster Herr, Bestmarke).
func abyssSide(g *game.Game, w int, st sty) []string {
	a, n := g.S.World.Abyss, g.AbyssFloor()
	t := func(s string) string { return ansi.Truncate(s, w, "…") }
	out := []string{st.gold.Render(t(i18n.T("Der Abgrund"))),
		st.text.Render(t(fmt.Sprintf(i18n.T("Ebene %d · Gegner Stufe %d"), n+1, game.AbyssLevel(n))))}
	if m := g.AbyssMood(n); m != "" {
		out = append(out, st.accent.Render(t(moodName(m))))
		for _, l := range wrap(moodText(m), w) {
			out = append(out, st.muted.Render(l))
		}
	}
	lord := n + game.AbyssRope - 1 - n%game.AbyssRope
	switch b, _ := g.AbyssLord(lord); {
	case g.AbyssLordDown(lord):
		out = append(out, st.ok.Render(t(fmt.Sprintf(i18n.T("%s ist besiegt"), b.Name.S()))))
	default:
		d := g.Danger(b.Level, true)
		for _, l := range wrap(fmt.Sprintf(i18n.T("Ebene %d: %s, Stufe %d"), lord+1, b.Name.S(), b.Level)+" · "+dangerName(d), w) {
			out = append(out, dangerStyle(d).Render(l))
		}
	}
	return append(out, st.muted.Render(t(fmt.Sprintf(i18n.T("Seil auf Ebene %d"), a.Rope+1))),
		st.muted.Render(t(fmt.Sprintf(i18n.T("Bestmarke: Ebene %d."), g.S.World.AbyssBest))))
}

// abyssEntry: Protokoll zum Abgrund.
func abyssEntry(e game.Entry) string {
	switch e.Kind {
	case game.EvAbyssOpen:
		return fmt.Sprintf(i18n.T("Unter %s ist der Boden weggebrochen. Ein Abgrund steht offen."), e.Arg)
	case game.EvAbyssIn:
		return fmt.Sprintf(i18n.T("Du lässt dich am Seil hinab. Ebene %s."), e.Arg)
	case game.EvAbyssFloor:
		s := fmt.Sprintf(i18n.T("Ebene %s des Abgrunds."), e.Arg)
		if m := moodName(e.Arg2); m != "" {
			s += " " + m + ". " + moodText(e.Arg2)
		}
		return s
	case game.EvAbyssLord:
		return fmt.Sprintf(i18n.T("%s versperrt keine Treppe mehr. Ab Ebene %s hängt ein Seil."), EnemyName(e.Arg), e.Arg2)
	case game.EvAbyssBest:
		return fmt.Sprintf(i18n.T("Ebene %s. So tief war in dieser Welt noch niemand."), e.Arg)
	}
	return ""
}

// abyssGoal: Hauptziel nach dem Sieg.
func abyssGoal(g *game.Game) string {
	s := fmt.Sprintf(i18n.T("Unter %s steht der Abgrund offen."), g.W.Places[g.S.World.Abyss.Place].Name)
	if b := g.S.World.AbyssBest; b > 0 {
		return s + " " + fmt.Sprintf(i18n.T("Bestmarke: Ebene %d."), b)
	}
	return s + " " + i18n.T("Wie tief kommst du?")
}

// gradeRule: was Salzgrad n dazubringt.
func gradeRule(n int) string {
	switch n {
	case 1:
		return i18n.T("Gegner zäher")
	case 2:
		return i18n.T("Preise höher")
	case 3:
		return i18n.T("mehr Anführer")
	case 4:
		return i18n.T("Heiltränke schwächer")
	case 5:
		return i18n.T("Herren stärker")
	case 6:
		return i18n.T("mehr Begegnungen")
	case 7:
		return i18n.T("Gegner schlagen härter")
	case 8:
		return i18n.T("vollere Grüfte")
	case 9:
		return i18n.T("Gegner treffen öfter")
	case 10:
		return i18n.T("Endgegner viel zäher")
	}
	return ""
}

// gradeDesc: alle Regeln bis Salzgrad n in einer Zeile.
func gradeDesc(n int) string {
	rs := make([]string, 0, n)
	for i := 1; i <= n; i++ {
		rs = append(rs, gradeRule(i))
	}
	return i18n.T("Wie Schwer, dazu: ") + strings.Join(rs, " · ") + ". " + fmt.Sprintf(i18n.T("Beute +%d %%, Salz +%d %%."), 2*n, 5*n)
}

// Hards: wählbare Schwierigkeiten in Reihenfolge; hinter „Schwer“ die
// Salzgrade, die schon frei sind.
func (t *Tales) Hards() []int {
	out := []int{game.HardTale, game.HardNormal, game.HardHard}
	for n := 1; n <= t.Grades; n++ {
		out = append(out, game.HardHard+n)
	}
	return out
}

// PickHard: Klick auf Zeile i. Die Zeile „Salzgrad“ schaltet weiter.
func (t *Tales) PickHard(i int) {
	switch {
	case i >= 0 && i < 3:
		t.Hard = game.HardTale + i
	case i == 3 && t.Grades > 0:
		n := game.GradeOf(t.Hard)%t.Grades + 1
		t.Hard = game.HardHard + n
	}
}
