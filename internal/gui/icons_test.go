//go:build windows || darwin || linux

package gui

import "testing"

func TestIsIcon(t *testing.T) {
	for s, want := range map[string]bool{
		"\uf013": true, "\U000f06a9": true, // Zahnrad, Roboter (ui/icons.go)
		"\ue0b0": false, // Powerline-Trenner füllt genau eine Zelle
		"a":      false, "▶": false, "": false, "\uf013x": false,
	} {
		if isIcon(s) != want {
			t.Errorf("isIcon(%q) = %v", s, !want)
		}
	}
}
