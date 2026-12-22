package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/update"
)

// updateProgressBar: Breite des Balkens im Update-Fenster.
const updateProgressBar = 30

// updateProgressText: Inhalt des Update-Fensters, bei jedem Zeichnen neu
// (der Sekundentakt der App zeichnet ohnehin). Zeigt geladene MB, Rate und
// Restzeit, damit ein langsamer Download nicht wie ein Hänger aussieht.
func updateProgressText(ver string, p update.ProgressInfo) string {
	switch p.Phase {
	case update.PhaseInstall:
		return fmt.Sprintf(i18n.T("v%s ist geladen, Signatur und Prüfsumme stimmen."), ver) + "\n" +
			i18n.T("Installiere und starte die neue Version zur Probe …")
	case update.PhaseDownload:
	default:
		return fmt.Sprintf(i18n.T("Lade v%s: prüfe Signatur und Prüfsummen …"), ver)
	}
	var b strings.Builder
	if p.Total > 0 {
		pct := min(100, int(p.Done*100/p.Total))
		fmt.Fprintf(&b, i18n.T("Lade v%s: %s von %s (%d %%)"), ver, mbText(p.Done), mbText(p.Total), pct)
		fill := min(updateProgressBar, int(p.Done*updateProgressBar/p.Total))
		b.WriteString("\n" + strings.Repeat("█", fill) + strings.Repeat("░", updateProgressBar-fill))
	} else {
		fmt.Fprintf(&b, i18n.T("Lade v%s: %s"), ver, mbText(p.Done))
	}
	var tail []string
	if p.Rate > 0 {
		tail = append(tail, humanSize(int64(p.Rate))+"/s")
	}
	if p.Left > 0 {
		tail = append(tail, leftText(p.Left))
	}
	if p.Attempt > 1 {
		tail = append(tail, fmt.Sprintf(i18n.T("Versuch %d"), p.Attempt))
	}
	if len(tail) > 0 {
		b.WriteString("\n" + strings.Join(tail, " · "))
	}
	return b.String()
}

// mbText: Größe in MB mit einer Nachkommastelle.
func mbText(n int64) string { return fmt.Sprintf("%.1f MB", float64(n)/(1<<20)) }

// leftText: „noch etwa 40 s“ / „noch etwa 3 min“.
func leftText(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf(i18n.T("noch etwa %d s"), max(1, int(d.Seconds())))
	}
	return fmt.Sprintf(i18n.T("noch etwa %d min"), int((d+30*time.Second)/time.Minute))
}
