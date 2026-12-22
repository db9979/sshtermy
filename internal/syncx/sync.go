package syncx

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/db9979/sshtermy/internal/i18n"
)

// Run gleicht einmal ab:
//
//  1. Sync-Datei lesen (fehlt sie, wird sie angelegt)
//  2. Konfliktkopien des Cloud-Dienstes mit einarbeiten
//  3. lokal + entfernt pro Eintrag zusammenführen
//  4. nur wenn sich am Inhalt etwas ändert: mit Versionsprüfung zurückschreiben;
//     hat ein anderer Rechner gleichzeitig geschrieben, von vorn (max. 4 Mal)
//
// Das Ergebnis ist der neue Stand für den lokalen Store.
func Run(ctx context.Context, b Backend, k *Key, local *Payload, device string) (*Payload, Stats, error) {
	return RunSince(ctx, b, k, local, device, 0)
}

// RollbackError: die Sync-Datei hat einen kleineren Schreibzähler als der
// hier zuletzt gesehene. Jemand mit Zugriff auf den Speicherort könnte einen
// alten, gültig verschlüsselten Stand zurückgelegt haben (z. B. um einen
// ausgetauschten Host-Key oder eine gelöschte Verbindung wiederzubeleben).
type RollbackError struct{ Have, Seen uint64 }

func (e *RollbackError) Error() string {
	return fmt.Sprintf(i18n.T("Sync angehalten: die Sync-Datei ist älter als der hier zuletzt gesehene Stand (%d statt %d), vielleicht zurückgespielt. Wenn du sie selbst zurückgespielt hast: Sync-Assistent (y) öffnen und speichern"), e.Have, e.Seen)
}

// ErrRollback: errors.Is(err, ErrRollback) für *RollbackError.
var ErrRollback = errors.New("sync rollback")

func (e *RollbackError) Is(target error) bool { return target == ErrRollback }

// RunSince ist Run mit Rollback-Schutz: seen ist der höchste Schreibzähler,
// den dieser Rechner schon gesehen hat (0 = keine Prüfung).
func RunSince(ctx context.Context, b Backend, k *Key, local *Payload, device string, seen uint64) (*Payload, Stats, error) {
	var st Stats
	for attempt := 0; attempt < 4; attempt++ {
		raw, ver, err := b.Read(ctx)
		var remote *Payload
		switch {
		case errors.Is(err, ErrNotFound):
			remote, ver = &Payload{}, ""
		case err != nil:
			return nil, st, err
		default:
			if remote, err = Decode(k, raw); err != nil {
				return nil, st, err
			}
			// Gen 0 = von vor Sync-Format 18 (ältere Versionen lehnen 18 mit
			// ErrTooNew ab, schreiben also keine Datei ohne Zähler mehr).
			if remote.Gen > 0 && remote.Gen < seen {
				return nil, st, &RollbackError{Have: remote.Gen, Seen: seen}
			}
			if Adopt(k, raw) { // stärkerer Wrap von einem anderen Rechner
				st.KeyAdopted = true
			}
		}

		now := time.Now().UTC()
		merged := Merge(local, remote, now)
		merged.Gen = remote.Gen
		st.Gen = remote.Gen

		var retire []string
		if cc, ok := b.(ConflictCopies); ok {
			copies, _ := cc.Copies(ctx)
			for name, data := range copies {
				p, err := Decode(k, data)
				if err != nil {
					continue // fremde oder alte Datei: liegen lassen
				}
				merged = Merge(merged, p, now)
				retire = append(retire, name)
			}
		}

		st.Added, st.Changed, st.Gone = diff(local, merged)
		st.Connections, st.Tunnels, st.Merged = len(merged.Connections), len(merged.Tunnels), len(retire)

		if ver != "" && equalContent(merged, remote) && len(retire) == 0 {
			return merged, st, nil // nichts Neues für die anderen
		}
		if device != "" {
			if merged.Devices == nil {
				merged.Devices = map[string]time.Time{}
			}
			merged.Devices[device] = now
		}
		merged.Gen = max(remote.Gen, seen) + 1
		data, err := Encode(k, merged)
		if err != nil {
			return nil, st, err
		}
		err = b.Write(ctx, data, ver)
		if errors.Is(err, ErrConflict) {
			continue
		}
		if err != nil {
			return nil, st, err
		}
		st.Uploaded = true
		st.Gen = merged.Gen
		if cc, ok := b.(ConflictCopies); ok {
			for _, n := range retire {
				_ = cc.Retire(n)
			}
		}
		return merged, st, nil
	}
	return nil, st, errors.New(i18n.T("Sync-Datei wird gerade ständig von einem anderen Rechner geändert; später erneut versuchen"))
}
