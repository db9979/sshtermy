package sshx

import (
	"errors"
	"os"
	"strings"

	"golang.org/x/crypto/ssh"

	"github.com/db9979/sshtermy/internal/vault"
)

// KnownEntry: eine Zeile der known_hosts-Datei, lesbar aufbereitet für die
// Liste „Vertraute Host-Keys“.
type KnownEntry struct {
	Line        string   // Originalzeile (zum Löschen)
	Hosts       []string // Namen/Adressen; gehashte Einträge als „(verschlüsselt)“
	Hashed      bool
	Marker      string // @cert-authority / @revoked
	Type        string
	Fingerprint string
	Comment     string
}

// Entries liefert alle gültigen Einträge in Dateireihenfolge.
func (h *HostKeyStore) Entries() []KnownEntry {
	var out []KnownEntry
	for _, l := range h.Lines() {
		marker, hosts, key, comment, _, err := ssh.ParseKnownHosts([]byte(l))
		if err != nil {
			continue
		}
		e := KnownEntry{Line: l, Marker: marker, Type: key.Type(), Fingerprint: ssh.FingerprintSHA256(key), Comment: comment}
		for _, x := range hosts {
			if strings.HasPrefix(x, "|1|") {
				e.Hashed = true
				continue
			}
			e.Hosts = append(e.Hosts, x)
		}
		out = append(out, e)
	}
	return out
}

// Remove löscht genau diese Zeile aus der Datei.
func (h *HostKeyStore) Remove(line string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	b, err := os.ReadFile(h.path)
	if err != nil {
		return err
	}
	var keep []string
	found := false
	for _, l := range strings.Split(string(b), "\n") {
		if !found && strings.TrimSpace(l) == strings.TrimSpace(line) {
			found = true
			continue
		}
		keep = append(keep, l)
	}
	if !found {
		return errors.New("not found")
	}
	out := strings.TrimRight(strings.Join(keep, "\n"), "\n")
	if out != "" {
		out += "\n"
	}
	return vault.WriteDurable(h.path, []byte(out)) // atomar: nie halb geschrieben
}
