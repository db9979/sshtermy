package vault

import (
	"os"
	"time"
)

// Sperre zwischen Programmen
//
// Laufen mehrere sshTermy mit demselben Konfigurationsordner (zwei Fenster,
// Fenster + Terminal, Hintergrunddienst), dürfen sie nicht gleichzeitig
// lesen-ändern-schreiben, sonst gewinnt still der letzte. FileLock hält
// eine Sperrdatei neben der eigentlichen Datei. Die Sperre gilt pro
// geöffneter Datei: auch zwei Stores im selben Programm sperren sich
// gegenseitig, ein Store darf FileLock aber nicht verschachtelt aufrufen.

// lockWait: so lange wird auf die Sperre gewartet. Danach geht es ohne
// weiter (ein hängendes anderes Programm darf dieses nicht blockieren).
var lockWait = 5 * time.Second

// FileLock sperrt path exklusiv und liefert die Freigabe. Geht das nicht
// (Ordner schreibgeschützt, Netzlaufwerk ohne Sperren), läuft es ohne
// Sperre weiter wie bisher.
func FileLock(path string) (unlock func()) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return func() {}
	}
	deadline := time.Now().Add(lockWait)
	for {
		ok, final := tryLock(f)
		if ok {
			return func() { unlockFile(f); f.Close() }
		}
		if final || time.Now().After(deadline) {
			f.Close()
			return func() {}
		}
		time.Sleep(15 * time.Millisecond)
	}
}

// LockPath: Sperrdatei des Tresors.
func (v *Vault) LockPath() string { return v.path + ".lock" }
