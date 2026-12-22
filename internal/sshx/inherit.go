package sshx

import (
	"sync/atomic"

	"github.com/db9979/sshtermy/internal/domain"
)

// Anmeldung aus dem Ordner (domain/creds.go): Die Oberfläche setzt beim Start
// SetInherit(store.WithFolderCreds). Jeder SSH-Aufbau (auch Jump-Hosts) und
// Telnet/Konsole/WinRM holen sich darüber Benutzer und Anmeldung des Ordners,
// soweit die Verbindung selbst nichts festlegt.

var inherit atomic.Pointer[func(domain.Connection) domain.Connection]

// SetInherit setzt die Quelle der Ordner-Anmeldung (nil = keine).
func SetInherit(f func(domain.Connection) domain.Connection) {
	if f == nil {
		inherit.Store(nil)
		return
	}
	inherit.Store(&f)
}

// Effective: die Verbindung, wie sie sich anmeldet (mit Ordner-Anmeldung).
func Effective(c domain.Connection) domain.Connection {
	if f := inherit.Load(); f != nil {
		return (*f)(c)
	}
	return c.WithCreds(domain.Creds{})
}
