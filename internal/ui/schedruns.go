package ui

// Laufverlauf der Zeitpläne (Idee aus opencode-manager)
//
// Jeder Lauf eines Zeitplans landet mit Startzeit, Dauer, Ergebnis und
// Ausgabe (bei der KI-Prüfung mit der Antwort) im Verlauf (nur auf diesem
// Rechner). In den Zeitplänen zeigt Strg+L die Läufe des gewählten
// Zeitplans; „Was ist heute Nacht passiert?“ in der Palette listet alle
// Läufe der letzten 24 Stunden.

import (
	"errors"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/domain"
	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/vault"
)

// schedFinish: Ergebnis eines Laufs speichern (letztes Ergebnis + Verlauf).
func (a *App) schedFinish(id string, okN, failN int, text string) {
	sc, _ := a.scheduleByID(id)
	a.updateSchedule(id, func(x *domain.Schedule) { x.LastOK, x.LastFail, x.LastText = okN, failN, text })
	start := sc.LastRun
	if start.IsZero() {
		start = time.Now()
	}
	took := int(time.Since(start).Seconds())
	r := domain.SchedRun{SchedID: id, Name: sc.Name, At: start, Took: max(0, took), OK: okN, Fail: failN, Text: text}
	if _, err := a.st.AddSchedRun(r); err != nil && !errors.Is(err, vault.ErrLocked) {
		a.flashErr(i18n.T("Laufverlauf: ") + humanErr(err))
	}
	a.noteRecent(nil, "◷ "+orDefault(sc.Name, i18n.T("Zeitplan"))+" · "+fmt.Sprintf(i18n.T("%d ok, %d Fehler"), okN, failN), failN > 0)
}

func schedRunLabel(r domain.SchedRun) string {
	mark := "✓ "
	if r.Fail > 0 {
		mark = "× "
	}
	return mark + r.At.Format("02.01. 15:04")
}

func schedRunHint(r domain.SchedRun) string {
	return fmt.Sprintf(i18n.T("%d ok, %d Fehler · %s"), r.OK, r.Fail, fmtDur(time.Duration(r.Took)*time.Second))
}

// openSchedRuns: Läufe eines Zeitplans ("" = alle der letzten 24 Stunden).
func (a *App) openSchedRuns(schedID string) tea.Cmd {
	var items []pickItem
	now := time.Now()
	for _, r := range a.st.SchedRuns(schedID) {
		if schedID == "" && now.Sub(r.At) > recentShown {
			continue
		}
		it := pickItem{value: r.ID, label: schedRunLabel(r), hint: schedRunHint(r)}
		if schedID == "" {
			name := r.Name
			if sc, ok := a.scheduleByID(r.SchedID); ok {
				name = sc.Name
			}
			it.detail = name
		} else {
			it.detail = trunc(firstLine(strings.TrimSpace(r.Text)), 50)
		}
		items = append(items, it)
	}
	title := i18n.T("Was ist heute Nacht passiert? (letzte 24 h)")
	if sc, ok := a.scheduleByID(schedID); ok {
		title = i18n.T("Läufe: ") + sc.Name
	}
	if len(items) == 0 {
		if schedID == "" {
			a.flash(i18n.T("In den letzten 24 Stunden ist kein Zeitplan gelaufen"))
		} else {
			a.flash(i18n.T("Noch kein Lauf gespeichert · Strg+R führt ihn jetzt aus"))
		}
		return nil
	}
	p := newPicker(title, i18n.T("Datum, Name oder Ergebnis"), items, "\x00", func(it pickItem) tea.Cmd { return a.showSchedRun(it.value) })
	p.help = i18n.T("Jeder Lauf mit Start, Dauer, Ergebnis und Ausgabe, nur auf diesem Rechner. ⏎ zeigt die Ausgabe.")
	p.keys = [][2]string{{"⏎", i18n.T("Ausgabe")}, {"Esc", i18n.T("zurück")}}
	return a.openPicker(p)
}

// showSchedRun: Ausgabe eines Laufs.
func (a *App) showSchedRun(id string) tea.Cmd {
	for _, r := range a.st.SchedRuns("") {
		if r.ID != id {
			continue
		}
		name := r.Name
		if sc, ok := a.scheduleByID(r.SchedID); ok {
			name = sc.Name
		}
		title := fmt.Sprintf(i18n.T("%s · %s · %d ok, %d Fehler"), name, r.At.Format("02.01.2006 15:04"), r.OK, r.Fail)
		lines := append([]string{i18n.T("Dauer: ") + fmtDur(time.Duration(r.Took)*time.Second), ""}, strings.Split(r.Text, "\n")...)
		a.modal = textModal(title, lines)
		return nil
	}
	a.flash(i18n.T("Lauf nicht mehr im Verlauf"))
	return nil
}
