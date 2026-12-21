//go:build windows || darwin || linux

package gui

import (
	"image/color"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestBarMode(t *testing.T) {
	if barMode(defaultBg) != ebiten.ColorModeDark {
		t.Error("dunkles Theme braucht dunkle Leiste")
	}
	if barMode(color.RGBA{0xFA, 0xF4, 0xED, 0xFF}) != ebiten.ColorModeLight {
		t.Error("helles Theme braucht helle Leiste")
	}
}
