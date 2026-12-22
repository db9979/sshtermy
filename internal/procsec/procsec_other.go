//go:build !linux

package procsec

func harden() bool { return false }
