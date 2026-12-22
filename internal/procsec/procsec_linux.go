//go:build linux

package procsec

import "golang.org/x/sys/unix"

func harden() bool { return unix.Prctl(unix.PR_SET_DUMPABLE, 0, 0, 0, 0) == nil }

// dumpable: aktueller Wert (Tests).
func dumpable() (int, error) { return unix.PrctlRetInt(unix.PR_GET_DUMPABLE, 0, 0, 0, 0) }
