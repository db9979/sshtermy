//go:build windows || darwin || linux

package gui

import (
	"bytes"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
)

// Ein Mac-Kürzel aus der Tastenbelegung kommt über das Menü genau so an
// wie direkt von der Tastatur (⌘ = Alt).
func TestMenuKeyPassThrough(t *testing.T) {
	for name, want := range map[string]uv.Key{
		"alt+n":     {Code: 'n', Mod: uv.ModAlt},
		"alt+w":     {Code: 'w', Mod: uv.ModAlt},
		"f10":       {Code: uv.KeyF10},
		"shift+f10": {Code: uv.KeyF10, Mod: uv.ModShift},
		"f1":        {Code: uv.KeyF1},
		"f12":       {Code: uv.KeyF12},
		"ctrl+q":    {Code: 'q', Mod: uv.ModCtrl},
	} {
		got, ok := keyFromName(name)
		if !ok {
			t.Fatalf("%s: nicht erkannt", name)
		}
		if !bytes.Equal(encodeKey(got), encodeKey(want)) {
			t.Errorf("%s: %q, will %q", name, encodeKey(got), encodeKey(want))
		}
	}
	if _, ok := keyFromName("ctrl+"); ok {
		t.Error("leere Taste erkannt")
	}
}
