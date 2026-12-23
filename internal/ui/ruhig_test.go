package ui

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/agent"
	"github.com/db9979/sshtermy/internal/domain"
)

// GUI 4 (2026-12-23): Begleiter und „Als Nächstes“ teilen sich eine Zeile,
// in keiner Breite läuft ein Vorschlag halb aus dem Bild.
func TestChipBarNeverCutsSuggestions(t *testing.T) {
	cmds := []string{"journalctl -u nginx -n 50 --no-pager", "sudo ss -tlnp | grep :80", "sudo nginx -t", "systemctl restart nginx"}
	for _, w := range []int{60, 80, 100, 140, 200} {
		g := newGold(t, "de", w, 30, true)
		_ = g.a.st.UpdateSettings(func(s *domain.Settings) { s.Companion.Level = domain.CompanionQuiet })
		s := g.session("web-01", termOut)
		for _, c := range cmds {
			s.chips = append(s.chips, agent.Suggestion{Command: c})
		}
		for _, remark := range []string{"", strings.Repeat("Port 80 hält apache2. ", 8)} {
			s.comp.remark = nil
			if remark != "" {
				s.comp.remark = &compEntry{text: remark}
			}
			bar := g.a.chipBar(s)
			if lipgloss.Width(bar) > w {
				t.Errorf("w=%d: Zeile %d breit", w, lipgloss.Width(bar))
			}
			plain := ansi.Strip(bar)
			for _, c := range cmds {
				// ein Vorschlag steht ganz da, gekürzt mit „…“ oder gar nicht
				if i := strings.Index(plain, c[:8]); i >= 0 && !strings.Contains(plain, c) && !strings.Contains(plain[i:], "…") {
					t.Errorf("w=%d: %q abgeschnitten: %q", w, c, plain)
				}
			}
		}
	}
	// Begleiter an: der Fußbereich hat trotzdem nur zwei Zeilen
	g := newGold(t, "de", 100, 30, true)
	g.session("web-01", termOut)
	off := g.a.termRect(g.a.current()).h
	_ = g.a.st.UpdateSettings(func(s *domain.Settings) { s.Companion.Level = domain.CompanionQuiet })
	if on := g.a.termRect(g.a.current()).h; on != off {
		t.Errorf("Begleiter an: Terminal %d statt %d Zeilen hoch", on, off)
	}
}

// GUI 2: kleine Anteile zoomen, die Skala wird genannt.
func TestZoomPct(t *testing.T) {
	if _, sc := zoomPct([]float64{0.05, 0.07}); sc != "bis 10 %" {
		t.Errorf("RAM 7 %%: %q", sc)
	}
	if _, sc := zoomPct([]float64{0.3, 0.6}); sc != "" {
		t.Errorf("60 %% soll nicht zoomen: %q", sc)
	}
	if v, _ := zoomPct([]float64{0.2}); v[0] != 0.8 {
		t.Errorf("20 %% von 25 %%: %v", v)
	}
}

// GUI 3: Karten und Abschnittsköpfe sind genau so breit wie verlangt.
func TestCardAndHeadWidth(t *testing.T) {
	a := dangerApp(t)
	for _, w := range []int{12, 22, 23, 46, 80} {
		c := a.card("Platten", a.sectionCount("3"), "/  ███░░ 35%", "−3 min  jetzt", w, false)
		for _, l := range strings.Split(c, "\n") {
			if lipgloss.Width(l) != w {
				t.Errorf("Karte w=%d: Zeile %d breit: %q", w, lipgloss.Width(l), ansi.Strip(l))
			}
		}
		if h := a.sectionHead("In diesem Ordner", a.sectionCount("12"), w, nil); lipgloss.Width(h) > w {
			t.Errorf("Kopf w=%d: %d breit", w, lipgloss.Width(h))
		}
	}
}
