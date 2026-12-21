//go:build !unix && !windows

package vault

import "os"

func tryLock(*os.File) (ok, final bool) { return false, true }
func unlockFile(*os.File)               {}
