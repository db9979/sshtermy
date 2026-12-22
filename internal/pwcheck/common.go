package pwcheck

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"sync"
)

// common.txt.gz: Passwörter ab 12 Zeichen aus den je 300.000 häufigsten
// Einträgen zweier Leak-Listen (SecLists, Passwords/Common-Credentials:
// Pwdb_top-1000000.txt und xato-net-10-million-passwords-1000000.txt),
// kleingeschrieben, sortiert. Kürzere braucht es nicht, die scheitern schon
// an der Mindestlänge. Quelle: github.com/danielmiessler/SecLists, MIT-Lizenz
// (Copyright (c) 2018 Daniel Miessler).
//
//go:embed common.txt.gz
var commonGz []byte

var (
	commonOnce sync.Once
	commonSet  map[string]struct{}
)

func isCommon(norm string) bool {
	commonOnce.Do(func() {
		commonSet = map[string]struct{}{}
		zr, err := gzip.NewReader(bytes.NewReader(commonGz))
		if err != nil {
			return
		}
		sc := bufio.NewScanner(zr)
		for sc.Scan() {
			commonSet[sc.Text()] = struct{}{}
		}
	})
	_, ok := commonSet[norm]
	return ok
}
