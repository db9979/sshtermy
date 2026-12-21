//go:build windows || linux

package gui

func macWindowState() (active, key bool, occl uint64) { return true, true, 2 }
