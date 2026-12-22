package view

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Probespiel des Editors: links die Testspieler, rechts der Verlauf der
// Geschichte und was daran auffällt.

// TrialTab: Reiter-Kennung der Testspieler für die Maus.
const TrialTab = 9

// Trial: Bildschirm „Probespiel“. Runs folgt game.TrialClasses, nil heißt: es
// wird noch gespielt.
type Trial struct {
	Runs []*game.Trial
	Err  string
	Sel  int // 0: alle zusammen, sonst Testspieler Sel−1
}

// Done: so viele Läufe sind fertig.
func (t *Trial) Done() []game.Trial {
	var out []game.Trial
	for _, r := range t.Runs {
		if r != nil {
			out = append(out, *r)
		}
	}
	return out
}

// Ready: alle Läufe sind fertig.
func (t *Trial) Ready() bool { return len(t.Done()) == len(t.Runs) }

// trialAct: Titel eines Abschnitts.
func trialAct(e *adventure.Editor, act string) string {
	if n, ok := strings.CutPrefix(act, "eigen:"); ok && e.A.Story != nil {
		i, err := strconv.Atoi(n)
		switch {
		case err != nil:
			return i18n.T("Das Ende")
		case i >= len(e.A.Story.Steps):
			return e.A.Story.Final.Title
		case e.A.Story.Steps[i].Title == "":
			return fmt.Sprintf(i18n.T("Schritt %d"), i+1)
		}
		return e.A.Story.Steps[i].Title
	}
	if a, ok := content.Get().Act(act); ok {
		return a.Title.S()
	}
	return act
}

func trialNote(e *adventure.Editor, n game.TrialNote) string {
	act := trialAct(e, n.Act)
	switch n.Kind {
	case game.TrialStuck:
		return fmt.Sprintf(i18n.T("„%s“: Hier geht es nicht weiter (%s)."), act, n.Name)
	case game.TrialLong:
		return fmt.Sprintf(i18n.T("„%s“: Der Testspieler kam hier nicht zu Ende."), act)
	case game.TrialDeadly:
		s := fmt.Sprintf(i18n.T("„%s“ ist sehr hart: im Schnitt %s Tode."), act, decimal(n.Dead))
		if n.Name != "" {
			s += " " + fmt.Sprintf(i18n.T("Am häufigsten durch: %s."), EnemyName(n.Name))
		}
		return s
	case game.TrialGap:
		return fmt.Sprintf(i18n.T("„%s“: Helden kommen mit Stufe %d an, der Herr hat Stufe %d. Ein Schritt davor gäbe Zeit zum Wachsen."), act, n.Level, n.Need)
	}
	return i18n.T("Sehr leicht: Kaum ein Testspieler ist gestorben.")
}

// decimal: eine Nachkommastelle in der Sprache.
func decimal(f float64) string {
	s := strconv.FormatFloat(f, 'f', 1, 64)
	if !i18n.English() {
		s = strings.Replace(s, ".", ",", 1)
	}
	return s
}

func hardMarks(n int) string { return []string{"–", "◆◇◇", "◆◆◇", "◆◆◆"}[n&3] }

// RenderTrial: Probespiel im Fenster des Editors.
func RenderTrial(t *Trial, e *adventure.Editor, w, h int, p Palette, o Options) string {
	st := styles(p)
	st.o = o
	if w < 40 || h < 14 {
		return fit([]string{i18n.T("Fenster zu klein für Deimelis")}, w, h)
	}
	foot := st.keyRows(st.muted, i18n.T("↑↓ Testspieler wählen · d Schwierigkeit übernehmen · Esc zur Karte"), w-2)
	bh := h - len(foot)
	lw := min(40, w*2/5)
	rw := w - lw - 1
	left := frame(steady(trialList(t, lw-4, bh-2, st, o), nil, bh-2), lw-4, i18n.T("Testspieler"), st, o)
	right := frame(steady(trialBody(t, e, rw-4, bh-2, st, o), nil, bh-2), rw-4, i18n.T("Probespiel")+" · "+e.A.Title, st, o)
	lines := joinH(left, right, 1)
	for _, l := range foot {
		lines = append(lines, " "+l)
	}
	return fit(lines, w, h)
}

func trialList(t *Trial, w, h int, st sty, o Options) []string {
	row := func(i int, name, tail string) string {
		mark, style := "  ", st.text
		if i == t.Sel {
			mark, style = "▶ ", st.gold
			if o.Plain {
				mark = "> "
			}
		}
		room := max(1, w-3-ansi.StringWidth(tail))
		return st.pick(i == t.Sel, mark+style.Render(padCell(ansi.Truncate(name, room, "…"), room))+" "+st.muted.Render(tail), w, TrialTab, i)
	}
	done := t.Done()
	out := []string{row(0, i18n.T("Alle zusammen"), fmt.Sprintf(i18n.T("%d von %d"), len(done), len(t.Runs))), ""}
	for i, cl := range game.TrialClasses[:len(t.Runs)] {
		r, tail := t.Runs[i], i18n.T("spielt …")
		if r != nil {
			switch {
			case !r.Won:
				tail = i18n.T("! nicht zu Ende")
			case r.Deaths == 1:
				tail = i18n.T("✓ 1 Tod")
			default:
				tail = fmt.Sprintf(i18n.T("✓ %d Tode"), r.Deaths)
			}
		}
		out = append(out, row(i+1, ClassName(cl), tail))
	}
	out = append(out, "", st.muted.Render(padCell(i18n.T("Schwere"), 11))+st.gold.Render(trialHardText(t)))
	note := wrapStyled(st.muted, i18n.T("Jeder Testspieler spielt das ganze Abenteuer durch, so geduldig wie ein Mensch. Du kannst derweil weiterbauen und später zurückkommen."), w)
	if h-len(out)-1 >= len(note) {
		for len(out) < h-len(note) {
			out = append(out, "")
		}
		out = append(out, note...)
	}
	return out
}

func trialHardText(t *Trial) string {
	if !t.Ready() {
		return i18n.T("noch offen")
	}
	n := game.TrialHard(t.Done())
	return hardMarks(n) + " " + []string{"", i18n.T("leicht"), i18n.T("mittel"), i18n.T("schwer")}[n]
}

func trialBody(t *Trial, e *adventure.Editor, w, h int, st sty, o Options) []string {
	if t.Err != "" {
		return wrapStyled(st.danger, t.Err, w)
	}
	runs := t.Done()
	if t.Sel > 0 {
		if runs = nil; t.Runs[t.Sel-1] != nil {
			runs = []game.Trial{*t.Runs[t.Sel-1]}
		}
	}
	if len(runs) == 0 {
		return wrapStyled(st.muted, i18n.T("Der Testspieler ist noch unterwegs …"), w)
	}
	fights, days, level := 0, 0, 0
	for _, r := range runs {
		fights, days, level = fights+r.Fights, days+r.Days, level+r.Level
	}
	n := len(runs)
	out := wrapStyled(st.text, fmt.Sprintf(i18n.T("Am Ende Stufe %d, %d Kämpfe, %d Tage in der Welt"), (level+n/2)/n, (fights+n/2)/n, (days+n/2)/n), w)
	out = append(out, "", st.accent.Render(i18n.T("Verlauf"))+st.muted.Render(i18n.T(" · Tode je Abschnitt")))
	sums := game.TrialSums(runs)
	var rows []string
	worst, dead := "", 0.0
	lv := ansi.StringWidth(fmt.Sprintf(i18n.T("Stufe %d"), 10))
	bar := max(6, min(40, w/4))
	name := 8
	for _, s := range sums {
		name = max(name, ansi.StringWidth(trialAct(e, s.Act))+2)
	}
	name = max(8, min(name, w-bar-lv-8))
	for _, s := range sums {
		if s.Killer != "" && s.Dead > dead {
			worst, dead = s.Killer, s.Dead
		}
		k := min(bar, int(s.Dead*float64(bar)/6+0.5))
		style := st.ok
		if s.Dead >= 1.5 {
			style = st.danger
		} else if s.Dead >= 0.75 {
			style = st.gold
		}
		full, rest := "█", "░"
		if o.Plain {
			full, rest = "#", "-"
		}
		rows = append(rows, st.text.Render(padCell(ansi.Truncate(trialAct(e, s.Act), name, "…"), name))+" "+
			st.muted.Render(padCell(fmt.Sprintf(i18n.T("Stufe %d"), s.Level), lv))+" "+
			style.Render(strings.Repeat(full, k))+st.muted.Render(strings.Repeat(rest, bar-k))+" "+style.Render(decimal(s.Dead)))
	}
	notes := []string{"", st.accent.Render(i18n.T("Was auffällt"))}
	list := game.TrialNotes(runs)
	for _, x := range list {
		style := st.text
		if x.Kind == game.TrialStuck || x.Kind == game.TrialLong {
			style = st.danger
		}
		notes = append(notes, wrapStyled(style, "! "+trialNote(e, x), w)...)
	}
	if len(list) == 0 {
		notes = append(notes, wrapStyled(st.ok, i18n.T("Alles gut: Die Geschichte ist im Gleichgewicht."), w)...)
	}
	if most := max(3, h/2); len(notes) > most {
		notes = append(notes[:most-1], st.muted.Render("…"))
	}
	if room := max(1, h-len(out)-len(notes)); len(rows) > room {
		rows = append(rows[:room-1], st.muted.Render("…"))
	}
	out = append(append(out, rows...), notes...)
	if worst != "" { // der gefährlichste Gegner
		cap := []string{"", st.muted.Render(i18n.T("Der gefährlichste Gegner: ")) + st.gold.Render(EnemyName(worst))}
		art := Art{ID: worst}.huge(w, h-len(out)-len(cap), st)
		if len(art) > 0 {
			out = append(append(out, cap...), art...)
		}
	}
	return out
}
