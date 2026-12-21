package ui

// Tasten im Fließtext als Knöpfe; die Erkennung steht in internal/keytext.

import (
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/keytext"
)

// keyCapStyle: Grund und Farbe der Tasten-Knöpfe im Text. Wird mit dem
// Theme gesetzt (look.go), damit auch Funktionen ohne App ihn kennen.
var keyCapStyle = lipgloss.NewStyle().Bold(true).Padding(0, 1)

// keyText zeigt text in style und jede Taste darin als Knopf.
func keyText(style lipgloss.Style, text string) string {
	return keytext.Render(style, keyCapStyle, text)
}

// ktSpan/ktFindKeys: für Tests.
type ktSpan = keytext.Span

func ktFindKeys(s string) []keytext.Span { return keytext.Find(s) }

// keyLead: „/ suchen“, „# Tags“ – steht die Taste vorn, wird sie zum
// Knopf, auch wenn keyText sie im Fließtext nicht erkennen würde.
func keyLead(style lipgloss.Style, key, text string) string {
	if key != "" && strings.HasPrefix(text, key+" ") {
		return keyCapStyle.Render(key) + keyText(style, text[len(key)+1:])
	}
	return keyText(style, text)
}
