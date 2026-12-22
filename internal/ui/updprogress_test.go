package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/update"
)

// Das Update-Fenster zeigt MB, Prozent, Rate und Restzeit, damit ein
// langsamer Download (Mac-App, 60 MB) nicht wie ein Hänger aussieht.
func TestUpdateProgressText(t *testing.T) {
	if s := updateProgressText("1.0.607", update.ProgressInfo{}); !strings.Contains(s, "Signatur") {
		t.Fatalf("Anfang: %q", s)
	}
	s := updateProgressText("1.0.607", update.ProgressInfo{Phase: update.PhaseDownload,
		Done: 28 << 20, Total: 62 << 20, Rate: 340 << 10, Left: 100 * time.Second, Attempt: 2})
	for _, want := range []string{"28.0 MB", "62.0 MB", "45 %", "340 KB/s", "2 min", "Versuch 2", "█", "░"} {
		if !strings.Contains(s, want) {
			t.Errorf("fehlt %q in %q", want, s)
		}
	}
	if s := updateProgressText("1.0.607", update.ProgressInfo{Phase: update.PhaseDownload, Done: 5 << 20}); !strings.Contains(s, "5.0 MB") || strings.Contains(s, "%") {
		t.Fatalf("ohne Größe: %q", s)
	}
	if s := updateProgressText("1.0.607", update.ProgressInfo{Phase: update.PhaseInstall}); !strings.Contains(s, "Installiere") {
		t.Fatalf("Installieren: %q", s)
	}
	if leftText(20*time.Second) != "noch etwa 20 s" {
		t.Fatal(leftText(20 * time.Second))
	}
}
