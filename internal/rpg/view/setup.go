package view

import (
	"fmt"
	"strings"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Setup: Bildschirm „Neue Welt“ (Seed und Größe).
type Setup struct {
	Seed      string
	Size      world.Size
	Err       string
	Busy      bool // Welt entsteht gerade
	Forge     bool // Land für ein eigenes Abenteuer
	CanCancel bool // es gibt eine laufende Welt, Esc führt zurück
}

func sizeHint(s world.Size) string {
	switch s {
	case world.Small:
		return i18n.T("für ein paar Abende")
	case world.Large:
		return i18n.T("viel Platz für lange Reisen")
	case world.Epic:
		return i18n.T("für sehr lange Läufe")
	case world.Huge:
		return i18n.T("doppelte Fläche von Groß")
	}
	return i18n.T("empfohlen")
}

// RenderSetup: Bildschirm „Neue Welt“, mittig.
func RenderSetup(s Setup, w, h int, p Palette, o Options) string {
	st := styles(p)
	ww, wh := world.Dims(s.Size)
	sizes := make([]string, 0, len(world.Sizes))
	for i, z := range world.Sizes {
		if z == s.Size {
			sizes = append(sizes, st.gold.Render("‹ "+sizeName(z)+" ›"))
		} else {
			sizes = append(sizes, o.pick(st.muted.Render(sizeName(z)), NoTab, i))
		}
	}
	intro, title := i18n.T("Der Seed beschreibt die Welt. Gleicher Seed, gleiche Welt, auch auf Englisch."), i18n.T("Neue Welt · Deimelis")
	if s.Forge {
		intro, title = i18n.T("Aus dem Seed entsteht das Land. Danach malst du darüber und setzt eigene Orte."), i18n.T("Neues Abenteuer · Deimelis")
	}
	lines := []string{
		st.text.Render(intro),
		"",
		st.accent.Render(fmt.Sprintf("%-8s", i18n.T("Seed"))) + st.gold.Render(" "+s.Seed+"▏") + st.muted.Render("   ") + st.key.Render("Tab") + st.muted.Render(i18n.T(" würfelt neu")),
		"",
		st.accent.Render(fmt.Sprintf("%-8s", i18n.T("Größe"))) + " " + strings.Join(sizes, "  "),
		st.muted.Render(fmt.Sprintf("%-8s ", "") + fmt.Sprintf(i18n.T("%d × %d Felder, %s"), ww, wh, sizeHint(s.Size))),
		"",
	}
	switch {
	case s.Busy:
		lines = append(lines, st.gold.Render(i18n.T("Die Welt entsteht …")))
	case s.Err != "":
		lines = append(lines, st.danger.Render(s.Err))
	default:
		lines = append(lines, "")
	}
	keys := i18n.T("Enter erschaffen · ←→ Größe · Tab neuer Seed")
	if s.CanCancel {
		keys += i18n.T(" · Esc zurück")
	}
	lines = append(lines, "", st.keys(st.muted, keys))
	// feste Breite: Tippen am Seed oder eine Fehlermeldung verschiebt den
	// Kasten nicht
	iw := min(w-4, 84)
	if pic := spriteLines("x/titel", st.base); pic != nil && h >= 26 {
		lines = append(append(centered(pic, iw), ""), lines...)
	}
	return fit(center(frame(lines, iw, title, st, o), iw, w, h), w, h)
}
