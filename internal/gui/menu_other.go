//go:build windows || linux

package gui

import "github.com/db9979/sshtermy/internal/appmenu"

// Nur macOS hat eine Menüleiste am Bildschirmrand.
func storeMenu([]appmenu.Menu) {}
func applyMenu()               {}
