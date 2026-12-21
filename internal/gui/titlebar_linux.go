//go:build linux

package gui

import "image/color"

// Linux/X11: nur Hell/Dunkel (_GTK_THEME_VARIANT), das setzt Ebiten selbst.
func setTitleBarColor(_, _ color.RGBA, _ bool) bool { return true }
